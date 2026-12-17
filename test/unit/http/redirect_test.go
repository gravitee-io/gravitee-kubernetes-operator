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
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	gkohttp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/http"
)

var _ = Describe("Redirects of an authenticated client", func() {
	const token = "Bearer token"

	saved := env.Config

	BeforeEach(func() {
		env.Config.HTTPClientTimeoutSeconds = 5
		env.Config.HTTPClientInsecureSkipVerify = true
	})

	AfterEach(func() {
		env.Config = saved
	})

	newClient := func() *gkohttp.Client {
		cli, err := gkohttp.NewClient(context.Background(), &gkohttp.Auth{Token: "token"})
		Expect(err).ToNot(HaveOccurred())
		return cli
	}

	// target answers with the Authorization headers it got, and counts the requests.
	target := func(requests *int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			*requests++
			_ = json.NewEncoder(w).Encode(r.Header.Values("Authorization"))
		}
	}

	serve := func(handler http.Handler) *httptest.Server {
		server := httptest.NewServer(handler)
		DeferCleanup(server.Close)
		return server
	}

	serveTLS := func(handler http.Handler) *httptest.Server {
		server := httptest.NewTLSServer(handler)
		DeferCleanup(server.Close)
		return server
	}

	redirectTo := func(location string) http.Handler {
		return http.RedirectHandler(location, http.StatusTemporaryRedirect)
	}

	It("sends nothing to another host and names both hosts", func() {
		requests := 0
		other := serve(target(&requests))
		// 127.0.0.1 and localhost reach the same machine under two host names
		location := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
		configured := serve(redirectTo(location))

		for _, call := range []func(string) error{
			func(url string) error { return newClient().Get(url, nil) },
			func(url string) error { return newClient().Put(url, map[string]string{"a": "b"}, nil) },
		} {
			Expect(call(configured.URL)).To(MatchError(And(
				ContainSubstring("127.0.0.1"), ContainSubstring("localhost"), ContainSubstring("baseUrl"))))
		}
		Expect(requests).To(BeZero())
	})

	It("compares each redirect with the configured host", func() {
		requests := 0
		other := serve(target(&requests))
		location := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
		second := serve(redirectTo(location))
		first := serve(redirectTo(second.URL))

		Expect(newClient().Get(first.URL, nil)).ToNot(Succeed())
		Expect(requests).To(BeZero())
	})

	It("follows a redirect to another port or path of the same host, with the credentials", func() {
		requests := 0
		final := serve(target(&requests))
		configured := serve(redirectTo(final.URL + "/final"))

		var got []string
		Expect(newClient().Get(configured.URL, &got)).To(Succeed())
		Expect(got).To(Equal([]string{token}))
		Expect(requests).To(Equal(1))
	})

	It("follows a redirect from http to https on the same host", func() {
		requests := 0
		final := serveTLS(target(&requests))
		configured := serve(redirectTo(final.URL))

		var got []string
		Expect(newClient().Get(configured.URL, &got)).To(Succeed())
		Expect(got).To(Equal([]string{token}))
	})

	It("refuses a redirect from https to http", func() {
		requests := 0
		final := serve(target(&requests))
		configured := serveTLS(redirectTo(final.URL))

		Expect(newClient().Get(configured.URL, nil)).To(MatchError(ContainSubstring("https")))
		Expect(requests).To(BeZero())
	})

	It("stops after 10 redirects", func() {
		hops := 0
		server := serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hops++
			http.Redirect(w, r, fmt.Sprintf("/%d", hops), http.StatusFound)
		}))

		Expect(newClient().Get(server.URL, nil)).To(MatchError(ContainSubstring("stopped after 10 redirects")))
		Expect(hops).To(Equal(10))
	})
})
