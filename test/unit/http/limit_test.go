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

package http_test

import (
	"context"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	gkohttp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/http"
)

var _ = Describe("Response size", func() {
	saved := env.Config

	var server *httptest.Server

	serve := func(status int, body string) {
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		}))
	}

	get := func() *http.Response {
		transport := &gkohttp.LimitedTransport{Next: http.DefaultTransport, Max: env.Config.HTTPClientMaxResponseBytes}
		resp, err := (&http.Client{Transport: transport}).Get(server.URL)
		Expect(err).ToNot(HaveOccurred())
		return resp
	}

	AfterEach(func() {
		env.Config = saved
		if server != nil {
			server.Close()
		}
	})

	It("reads a body up to the limit", func() {
		env.Config.HTTPClientMaxResponseBytes = 16
		serve(http.StatusOK, strings.Repeat("a", 16))

		body, err := io.ReadAll(get().Body)

		Expect(err).ToNot(HaveOccurred())
		Expect(body).To(HaveLen(16))
	})

	It("reads a body under the highest limit the setting accepts", func() {
		env.Config.HTTPClientMaxResponseBytes = math.MaxInt64
		serve(http.StatusOK, "a")

		body, err := io.ReadAll(get().Body)

		Expect(err).ToNot(HaveOccurred())
		Expect(string(body)).To(Equal("a"))
	})

	It("fails the read of a body over the limit", func() {
		env.Config.HTTPClientMaxResponseBytes = 16
		serve(http.StatusOK, strings.Repeat("a", 17))

		_, err := io.ReadAll(get().Body)

		Expect(err).To(MatchError(gkohttp.ErrResponseTooLarge))
	})

	It("applies to the APIM client, with and without credentials", func() {
		env.Config.HTTPClientTimeoutSeconds = 5
		env.Config.HTTPClientMaxResponseBytes = 16
		serve(http.StatusOK, `"`+strings.Repeat("a", 16)+`"`)

		for _, auth := range []*gkohttp.Auth{nil, {Token: "token"}} {
			c, err := gkohttp.NewClient(context.Background(), auth)
			Expect(err).ToNot(HaveOccurred())
			var target string
			Expect(c.Get(server.URL, &target)).To(MatchError(gkohttp.ErrResponseTooLarge))
		}
	})

	It("reads any body when the transport has no limit", func() {
		env.Config.HTTPClientMaxResponseBytes = 0
		serve(http.StatusOK, strings.Repeat("a", 1<<20))

		body, err := io.ReadAll(get().Body)

		Expect(err).ToNot(HaveOccurred())
		Expect(body).To(HaveLen(1 << 20))
	})

	It("keeps the message of an APIM error", func() {
		env.Config.HTTPClientMaxResponseBytes = 64 << 20
		serve(http.StatusBadRequest, `{"message":"name must not be blank","http_status":400}`)

		err := gerrors.FromResponse(get())

		Expect(err).To(MatchError(ContainSubstring("(name must not be blank)")))
	})

	It("keeps an error body larger than 1 MiB whole", func() {
		env.Config.HTTPClientMaxResponseBytes = 64 << 20
		refusal := `{"message":"refused","state":"` + strings.Repeat("a", 2<<20) + `"}`
		serve(http.StatusBadRequest, refusal)

		err := gerrors.NewServerError(get())

		Expect(err.Message).To(Equal("refused"))
		Expect(err.Body).To(HaveLen(len(refusal)))
	})

	It("reads an error body up to the response limit", func() {
		env.Config.HTTPClientMaxResponseBytes = 64
		req := httptest.NewRequest(http.MethodGet, "http://apim.example/management", nil)
		resp := &http.Response{
			StatusCode: http.StatusBadGateway,
			Request:    req,
			Body:       io.NopCloser(strings.NewReader(strings.Repeat("a", 100))),
		}

		Expect(gerrors.NewServerError(resp).Body).To(HaveLen(64))
	})

	It("repeats at most 1 KiB of a raw error body", func() {
		env.Config.HTTPClientMaxResponseBytes = 64 << 20
		serve(http.StatusBadGateway, strings.Repeat("é", 1<<20))

		err := gerrors.FromResponse(get())

		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(HaveSuffix("… (truncated)"))
		Expect(len(err.Error())).To(BeNumerically("<", 1200+len(server.URL)))
		Expect(strings.ToValidUTF8(err.Error(), "?")).To(Equal(err.Error()))
	})
})

var _ = DescribeTable("Response limit setting",
	func(value string, expected int64) {
		Expect(env.MaxResponseBytes(value)).To(Equal(expected))
	},
	Entry("unset", "", int64(64<<20)),
	Entry("zero", "0", int64(64<<20)),
	Entry("negative", "-1", int64(64<<20)),
	Entry("not a number", "64MiB", int64(64<<20)),
	Entry("a number of bytes", "1048576", int64(1<<20)),
)
