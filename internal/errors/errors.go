// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package errors

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"unicode/utf8"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	kErrors "k8s.io/apimachinery/pkg/util/errors"
)

type ErrorType string

const (
	CompileTemplateError ErrorType = "CompileTemplateError"
	ControlPlaneError    ErrorType = "ControlPlaneError"
	ResolveRefError      ErrorType = "ResolveRefError"
	IllegalStateError    ErrorType = "IllegalStateError"
)

type ReconcileError struct {
	error
	Type ErrorType
}

// Unwrap exposes the wrapped error so the standard errors.Is/errors.As machinery
// (and helpers built on it, such as apierrors.IsNotFound) can inspect the
// underlying cause through the ReconcileError envelope.
func (err ReconcileError) Unwrap() error {
	return err.error
}

func NewCompileTemplateError(err error) error {
	return ReconcileError{err, CompileTemplateError}
}

func NewControlPlaneError(err error) error {
	return ReconcileError{err, ControlPlaneError}
}

func NewResolveRefError(err error) error {
	return ReconcileError{err, ResolveRefError}
}

// IsRefNotFound reports whether resolving a reference failed because the referenced object does not exist.
func IsRefNotFound(err error) bool {
	var e ReconcileError
	return errors.As(err, &e) && e.Type == ResolveRefError && apierrors.IsNotFound(e.error)
}

func NewIllegalStateError(err error) error {
	return ReconcileError{err, IllegalStateError}
}

type ServerError struct {
	StatusCode int    `json:"status"`
	URL        string `json:"url"`
	Method     string `json:"method"`
	Message    string `json:"message"`
	Body       string `json:"body"`
}

type UnrecoverableError struct {
	message string
}

func (err UnrecoverableError) Error() string {
	return err.message
}

func NewUnrecoverableError(message string) error {
	return UnrecoverableError{message}
}

var unRecoverableStatusCodes = []int{http.StatusBadRequest, http.StatusUnauthorized}

// maxReportedBody bounds the raw body an error message repeats.
const maxReportedBody = 1 << 10

func (err ServerError) Error() string {
	message := err.Message
	if message == "" {
		message = http.StatusText(err.StatusCode)
	}
	return fmt.Sprintf(
		"request [%s] %s failed with status %d (%s): %s",
		err.Method, err.URL, err.StatusCode, message, truncate(err.Body, maxReportedBody),
	)
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	for limit > 0 && !utf8.RuneStart(value[limit]) {
		limit--
	}
	return value[:limit] + "… (truncated)"
}

func NewServerError(resp *http.Response) ServerError {
	statusCode := resp.StatusCode
	url := resp.Request.URL
	method := resp.Request.Method

	serverError := ServerError{StatusCode: statusCode, URL: url.String(), Method: method}

	if resp.Body == nil {
		return serverError
	}

	defer resp.Body.Close()

	// An error body is read up to the response limit, like any other: a gamma module's refusal
	// carries the resource state (model.AutomationRefusal), which a smaller bound would cut.
	var reader io.Reader = resp.Body
	if limit := env.Config.HTTPClientMaxResponseBytes; limit > 0 {
		reader = io.LimitReader(resp.Body, limit)
	}
	body, err := io.ReadAll(reader)

	if err != nil {
		return serverError
	}

	serverError.Body = string(body)

	if err = json.Unmarshal(body, &serverError); err != nil {
		return serverError
	}

	return serverError
}

func IsServerError(err error) bool {
	return errors.As(err, &ServerError{})
}

func (err ServerError) IsRecoverable() bool {
	for _, code := range unRecoverableStatusCodes {
		if err.StatusCode == code {
			return false
		}
	}
	return true
}

func FromResponse(resp *http.Response) error {
	if resp.StatusCode < http.StatusBadRequest {
		return nil
	}
	return NewServerError(resp)
}

func FromDoRequestError(req *http.Request, err error) error {
	return fmt.Errorf(
		"unable to perform request [%s] %s: (%w)",
		req.Method, req.URL, err,
	)
}

func FromNewRequestError(method, url string, err error) error {
	return fmt.Errorf(
		"unable to create request [%s] %s: (%w)",
		method, url, err,
	)
}

func NewNotFoundError() error {
	return ServerError{StatusCode: http.StatusNotFound}
}

func IsNotFound(err error) bool {
	serverError := &ServerError{}
	if errors.As(err, serverError) {
		return serverError.StatusCode == http.StatusNotFound
	}
	return false
}

func IsBadRequest(err error) bool {
	serverError := &ServerError{}
	if errors.As(err, serverError) {
		return serverError.StatusCode == http.StatusBadRequest
	}
	return false
}

func IsNetworkError(err error) bool {
	opErr := new(net.OpError)
	return errors.As(err, &opErr)
}

func IsUnauthorized(err error) bool {
	serverError := &ServerError{}
	if errors.As(err, serverError) {
		return serverError.StatusCode == http.StatusUnauthorized
	}
	return false
}

func IgnoreNotFound(err error) error {
	if IsNotFound(err) {
		return nil
	}

	return err
}

// IsIllegalState reports whether the outermost ReconcileError of err is an IllegalStateError: a state only a
// spec change can fix.
func IsIllegalState(err error) bool {
	e := &ReconcileError{}
	return errors.As(err, e) && e.Type == IllegalStateError
}

func IsRecoverable(err error) bool {
	errs := make([]error, 0)

	if agg, ok := err.(kErrors.Aggregate); ok {
		errs = kErrors.Flatten(agg).Errors()
	} else {
		errs = append(errs, err)
	}

	for _, e := range errs {
		if isRecoverable(e) {
			return true
		}
	}

	return false
}

// ShouldRetry reports whether a failed reconcile is requeued. A deletion always is: no spec change will
// reconcile a terminating object again, and a refusal such as AM's "certificate still in use" clears
// once its blocker goes.
func ShouldRetry(err error, deleting bool) bool {
	return deleting || IsRecoverable(err)
}

func isRecoverable(err error) bool {
	e := &ReconcileError{}
	if errors.As(err, e) {
		switch e.Type {
		case IllegalStateError, CompileTemplateError:
			return false
		case ControlPlaneError:
			serverError := &ServerError{}
			if errors.As(e.error, serverError) {
				return serverError.IsRecoverable()
			}
		case ResolveRefError:
			return true
		}
	}

	return true
}
