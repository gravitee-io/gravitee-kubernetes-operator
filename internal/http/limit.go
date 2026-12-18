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

package http

import (
	"errors"
	"io"
	"net/http"
)

// ErrResponseTooLarge is returned by a response body read past the operator's response size limit.
var ErrResponseTooLarge = errors.New("response body exceeds the HTTP client limit (HTTP_CLIENT_MAX_RESPONSE_BYTES)")

// LimitedTransport fails the read of any response body longer than Max bytes. A Max of zero or less
// sets no limit.
type LimitedTransport struct {
	Next http.RoundTripper
	Max  int64
}

func (t *LimitedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.Next.RoundTrip(req)
	if err != nil || resp.Body == nil || t.Max <= 0 {
		return resp, err
	}
	resp.Body = &limitedBody{rc: resp.Body, remaining: t.Max}
	return resp, nil
}

// Unwrap returns the transport the limit applies to.
func (t *LimitedTransport) Unwrap() http.RoundTripper {
	return t.Next
}

// CloseIdleConnections lets http.Client.CloseIdleConnections reach the wrapped transport.
func (t *LimitedTransport) CloseIdleConnections() {
	if closer, ok := t.Next.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}

type limitedBody struct {
	rc        io.ReadCloser
	remaining int64
}

func (b *limitedBody) Read(p []byte) (int, error) {
	if b.remaining < 0 {
		return 0, ErrResponseTooLarge
	}
	// read one byte past the limit to tell a body of exactly the limit from a longer one
	if int64(len(p))-1 > b.remaining {
		p = p[:b.remaining+1]
	}
	n, err := b.rc.Read(p)
	if int64(n) <= b.remaining {
		b.remaining -= int64(n)
		return n, err
	}
	n = int(b.remaining)
	b.remaining = -1
	return n, ErrResponseTooLarge
}

func (b *limitedBody) Close() error {
	return b.rc.Close()
}
