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

package webhook_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	wk "github.com/gravitee-io/gravitee-kubernetes-operator/internal/webhook"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	admissionV1 "k8s.io/api/admission/v1"
	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

const secretValue = `p<a"ss&`

func readSecret(r *http.Request) {
	readSecretValues(r, secretValue)
}

func readSecretValues(r *http.Request, values ...string) {
	data := map[string][]byte{}
	for i, value := range values {
		data[fmt.Sprintf("key-%d", i)] = []byte(value)
	}
	k8s.RecordSecret(r.Context(), &coreV1.Secret{Data: data})
}

func review(message string, patch []byte) admissionV1.AdmissionReview {
	return admissionV1.AdmissionReview{
		Response: &admissionV1.AdmissionResponse{
			UID:              "1",
			Allowed:          false,
			Warnings:         []string{"unable to reach APIM, [https://" + message + "] is not available"},
			AuditAnnotations: map[string]string{"gko/reason": "rejected " + message},
			Result: &metaV1.Status{
				Message: "denied: " + message,
				Reason:  metaV1.StatusReason("reason " + message),
				Details: &metaV1.StatusDetails{
					Name:   "name " + message,
					Causes: []metaV1.StatusCause{{Field: "spec." + message, Message: "invalid " + message}},
				},
			},
			Patch: patch,
		},
	}
}

func serve(handler http.Handler) *httptest.ResponseRecorder {
	server := wk.NewMaskingServer(webhook.NewServer(webhook.Options{}))
	server.Register("/validate", handler)
	recorder := httptest.NewRecorder()
	server.WebhookMux().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/validate", nil))
	return recorder
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	Expect(json.NewEncoder(w).Encode(v)).To(Succeed())
}

var _ = Describe("Masking Secret values in webhook responses", func() {
	It("masks every Secret value read during the request in warnings and status", func() {
		patch := []byte(`[{"op":"add","path":"/x","value":"` + secretValue + `"}]`)

		response := serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			readSecret(r)
			writeJSON(w, review(secretValue, patch))
		}))

		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Header().Get("Content-Type")).To(Equal("application/json"))
		Expect(response.Body.String()).NotTo(ContainSubstring("ss&"))
		Expect(response.Body.String()).NotTo(ContainSubstring(`ss\u0026`))

		var masked admissionV1.AdmissionReview
		Expect(json.Unmarshal(response.Body.Bytes(), &masked)).To(Succeed())
		Expect(masked.Response.Warnings).To(ConsistOf("unable to reach APIM, [https://" + wk.Masked + "] is not available"))
		Expect(masked.Response.Result.Message).To(Equal("denied: " + wk.Masked))
		Expect(masked.Response.Result.Details.Causes).To(ConsistOf(metaV1.StatusCause{
			Field: "spec." + wk.Masked, Message: "invalid " + wk.Masked,
		}))
		Expect(masked.Response.Result.Reason).To(BeEquivalentTo("reason " + wk.Masked))
		Expect(masked.Response.Result.Details.Name).To(Equal("name " + wk.Masked))
		Expect(masked.Response.AuditAnnotations).To(HaveKeyWithValue("gko/reason", "rejected "+wk.Masked))
		Expect(masked.Response.UID).To(BeEquivalentTo("1"))
		Expect(masked.Response.Patch).To(Equal(patch))
	})

	DescribeTable("masks a Secret value in the forms errors and URLs print it in",
		func(value string, message func(string) string, part string) {
			response := serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				readSecretValues(r, value)
				writeJSON(w, review(message(value), nil))
			}))

			var masked admissionV1.AdmissionReview
			Expect(json.Unmarshal(response.Body.Bytes(), &masked)).To(Succeed())
			Expect(masked.Response.Result.Message).To(ContainSubstring(wk.Masked))
			Expect(masked.Response.Result.Message).NotTo(ContainSubstring(part))
		},
		Entry("quoted with a trailing newline", "s3cret\n",
			func(v string) string { return fmt.Sprintf("parse %q", v) }, "s3cret"),
		Entry("quoted with quotes and backslashes", `s3"qz\et`,
			func(v string) string { return fmt.Sprintf("%q", v) }, "qz"),
		Entry("trimmed", "  s3cret\n",
			func(v string) string { return "token " + strings.TrimSpace(v) }, "s3cret"),
		Entry("in a URL path", "p ss/word",
			func(v string) string { return (&url.URL{Path: "/" + v}).String() }, "word"),
		Entry("in a URL query", "p ss&word",
			func(v string) string { return "?token=" + url.QueryEscape(v) }, "word"),
		Entry("in an HTTP client error", "p ss\"word",
			func(v string) string {
				target := url.URL{Scheme: "http", Host: "apim", Path: "/" + v}
				return (&url.Error{Op: "Get", URL: target.String(), Err: fmt.Errorf("refused")}).Error()
			}, "word"),
	)

	It("masks a value containing another one whole", func() {
		response := serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			readSecretValues(r, "s3cret", "s3cret-long")
			writeJSON(w, review("s3cret-long", nil))
		}))

		var masked admissionV1.AdmissionReview
		Expect(json.Unmarshal(response.Body.Bytes(), &masked)).To(Succeed())
		Expect(masked.Response.Result.Message).To(Equal("denied: " + wk.Masked))
	})

	It("leaves the response untouched when no Secret is read", func() {
		var written bytes.Buffer

		response := serve(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			Expect(json.NewEncoder(&written).Encode(review(secretValue, nil))).To(Succeed())
			_, _ = w.Write(written.Bytes())
		}))

		Expect(response.Body.Bytes()).To(Equal(written.Bytes()))
	})

	It("answers with an error instead of a response it cannot mask", func() {
		response := serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			readSecret(r)
			_, _ = w.Write([]byte("not an admission review " + secretValue))
		}))

		Expect(response.Code).To(Equal(http.StatusInternalServerError))
		Expect(response.Body.String()).NotTo(ContainSubstring(secretValue))
	})
})
