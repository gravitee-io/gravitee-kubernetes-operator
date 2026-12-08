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

package webhook

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	admissionV1 "k8s.io/api/admission/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// Masked replaces a Secret value in a webhook response.
const Masked = "(secret value, not shown)"

// NewMaskingServer returns a server whose webhooks answer with every value of the Secrets read
// while handling the request replaced by Masked.
func NewMaskingServer(server webhook.Server) webhook.Server {
	return &maskingServer{Server: server}
}

type maskingServer struct {
	webhook.Server
}

func (s *maskingServer) Register(path string, hook http.Handler) {
	s.Server.Register(path, maskSecrets(hook))
}

func maskSecrets(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, reads := k8s.WithSecretReads(r.Context())
		response := &bufferedResponse{header: w.Header(), status: http.StatusOK}
		next.ServeHTTP(response, r.WithContext(ctx))

		body := response.body.Bytes()
		if secrets := reads(); len(secrets) > 0 {
			masked, err := mask(body, secrets)
			if err != nil {
				http.Error(w, "unable to write the admission response", http.StatusInternalServerError)
				return
			}
			body = masked
			w.Header().Del("Content-Length")
		}
		w.WriteHeader(response.status)
		_, _ = w.Write(body)
	})
}

type bufferedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (b *bufferedResponse) Header() http.Header { return b.header }

func (b *bufferedResponse) Write(p []byte) (int, error) { return b.body.Write(p) }

func (b *bufferedResponse) WriteHeader(status int) { b.status = status }

func mask(body []byte, secrets []string) ([]byte, error) {
	review := admissionV1.AdmissionReview{}
	if err := json.Unmarshal(body, &review); err != nil {
		return nil, err
	}
	if review.Response != nil {
		maskResponse(review.Response, newMasker(secrets))
	}
	return json.Marshal(review)
}

func maskResponse(response *admissionV1.AdmissionResponse, masker *strings.Replacer) {
	for i, warning := range response.Warnings {
		response.Warnings[i] = masker.Replace(warning)
	}
	for key, value := range response.AuditAnnotations {
		response.AuditAnnotations[key] = masker.Replace(value)
	}
	if response.Result != nil {
		maskStatus(response.Result, masker)
	}
}

func maskStatus(status *metaV1.Status, masker *strings.Replacer) {
	status.Message = masker.Replace(status.Message)
	status.Reason = metaV1.StatusReason(masker.Replace(string(status.Reason)))
	if status.Details == nil {
		return
	}
	status.Details.Name = masker.Replace(status.Details.Name)
	for i, cause := range status.Details.Causes {
		status.Details.Causes[i].Message = masker.Replace(cause.Message)
		status.Details.Causes[i].Field = masker.Replace(cause.Field)
	}
}

// Longest values first: a value containing another one is masked whole.
func newMasker(secrets []string) *strings.Replacer {
	unique := map[string]struct{}{}
	for _, secret := range secrets {
		for _, form := range printedForms(secret) {
			if strings.TrimSpace(form) != "" {
				unique[form] = struct{}{}
			}
		}
	}
	sorted := make([]string, 0, len(unique))
	for form := range unique {
		sorted = append(sorted, form)
	}
	sort.Slice(sorted, func(i, j int) bool {
		if len(sorted[i]) != len(sorted[j]) {
			return len(sorted[i]) > len(sorted[j])
		}
		return sorted[i] < sorted[j]
	})
	pairs := make([]string, 0, 2*len(sorted))
	for _, form := range sorted {
		pairs = append(pairs, form, Masked)
	}
	return strings.NewReplacer(pairs...)
}

// Errors quote values with %q or JSON, and URLs escape them: each of these forms is masked,
// for the value as stored and trimmed, since a template or a header may trim it.
func printedForms(secret string) []string {
	var forms []string
	for _, value := range []string{secret, strings.TrimSpace(secret)} {
		quoted := strconv.Quote(value)
		forms = append(forms,
			value,
			quoted[1:len(quoted)-1],
			jsonString(value),
			(&url.URL{Path: value}).EscapedPath(),
			url.QueryEscape(value),
			url.PathEscape(value),
		)
	}
	return forms
}

func jsonString(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return value
	}
	return string(encoded[1 : len(encoded)-1])
}
