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

package am_test

import (
	"context"
	"embed"
	"encoding/json"
	"net/http"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	amsdk "github.com/gravitee-io/gravitee-automation-sdk/am-sdk/v2/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/certificate"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/clientsecret"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/identityprovider"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/reporter"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/securitydomain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

//go:embed testdata
var testdata embed.FS

// recorded is the body of an AM answer kept in testdata.
func recorded(name string) []byte {
	GinkgoHelper()
	body, err := testdata.ReadFile("testdata/" + name)
	Expect(err).ToNot(HaveOccurred())
	return body
}

func fromJSON[T any](body []byte) T {
	GinkgoHelper()
	var value T
	Expect(json.Unmarshal(body, &value)).To(Succeed())
	return value
}

// clientSecretAnswer is AM's answer to a client secret write: its key and expiry, never its value.
const clientSecretAnswer = `{"key": "default-ci", "expiresAt": "2027-10-05T10:00:00Z"}`

// upsertAnswer is the answer an upsert of each kind keeps for the status, AM answering body.
type upsertAnswer func(ctx context.Context, client *am.Client) ([]byte, bool, error)

func answerOf[R interface{ StoredAnswer() ([]byte, bool) }](resp R, err error) ([]byte, bool, error) {
	answer, ok := resp.StoredAnswer()
	return answer, ok, err
}

var _ = Describe("AM StoredAnswer", func() {
	ctx := context.Background()

	DescribeTable("keeps AM's answer to the upsert as received",
		func(body string, upsert upsertAnswer) {
			s := newAMServer(http.StatusOK, "application/json", body)

			answer, ok, err := upsert(ctx, clientFor(s))

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeTrue())
			Expect(answer).To(MatchJSON(body))
		},
		Entry("AMSecurityDomain", string(recorded("securitydomain_dto.json")),
			upsertAnswer(func(ctx context.Context, c *am.Client) ([]byte, bool, error) {
				return answerOf(securitydomain.Upsert(ctx, c, amsdk.Domain{Key: "default-comprehensive"}))
			})),
		Entry("AMApplication", string(recorded("application_dto.json")),
			upsertAnswer(func(ctx context.Context, c *am.Client) ([]byte, bool, error) {
				return answerOf(application.Upsert(ctx, c, application.Application{DomainKey: "default-basic-domain"}))
			})),
		Entry("AMCertificate", string(recorded("certificate_dto.json")),
			upsertAnswer(func(ctx context.Context, c *am.Client) ([]byte, bool, error) {
				return answerOf(certificate.Upsert(ctx, c, certificate.Certificate{DomainKey: "default-basic-domain"}))
			})),
		Entry("AMIdentityProvider", string(recorded("identityprovider_dto.json")),
			upsertAnswer(func(ctx context.Context, c *am.Client) ([]byte, bool, error) {
				return answerOf(identityprovider.Upsert(ctx, c,
					identityprovider.IdentityProvider{DomainKey: "default-basic-domain"}))
			})),
		Entry("AMReporter", string(recorded("reporter_dto.json")),
			upsertAnswer(func(ctx context.Context, c *am.Client) ([]byte, bool, error) {
				return answerOf(reporter.Upsert(ctx, c, reporter.Reporter{DomainKey: "default-basic-domain"}))
			})),
		Entry("AMClientSecret", clientSecretAnswer,
			upsertAnswer(func(ctx context.Context, c *am.Client) ([]byte, bool, error) {
				return answerOf(clientsecret.Upsert(ctx, c, clientsecret.ClientSecret{
					ClientSecret: amsdk.ClientSecret{Key: "default-ci", Value: new("s3cr3t")},
				}))
			})),
	)

	It("keeps nothing for an upsert that reached no remote", func() {
		_, ok := am.BaseResponse{}.StoredAnswer()

		Expect(ok).To(BeFalse())
	})
})

// storedRemote reads, from the status of a resource of each kind holding payload, the remote as of the last write.
// It returns the SDK spec of that remote.
type storedRemote func(payload string) (any, bool, error)

func withPayload[T core.RemotePayloadAware](obj T, payload string) T {
	obj.SetRemotePayload(payload)
	return obj
}

func specOf[D any](spec func(D) any) func(D, bool, error) (any, bool, error) {
	return func(dto D, ok bool, err error) (any, bool, error) {
		return spec(dto), ok, err
	}
}

var storedRemotes = []struct {
	kind string
	read storedRemote
}{
	{"AMSecurityDomain", func(payload string) (any, bool, error) {
		return specOf(func(d amsdk.Domain) any { return d })(securitydomain.StoredRemote(
			withPayload(&v1alpha1.AMSecurityDomain{}, payload), amsdk.Domain{}))
	}},
	{"AMApplication", func(payload string) (any, bool, error) {
		return specOf(func(d application.Application) any { return d.Application })(application.StoredRemote(
			withPayload(&v1alpha1.AMApplication{}, payload), application.Application{}))
	}},
	{"AMCertificate", func(payload string) (any, bool, error) {
		return specOf(func(d certificate.Certificate) any { return d.Certificate })(certificate.StoredRemote(
			withPayload(&v1alpha1.AMCertificate{}, payload), certificate.Certificate{}))
	}},
	{"AMIdentityProvider", func(payload string) (any, bool, error) {
		return specOf(func(d identityprovider.IdentityProvider) any { return d.IdentityProvider })(
			identityprovider.StoredRemote(withPayload(&v1alpha1.AMIdentityProvider{}, payload),
				identityprovider.IdentityProvider{}))
	}},
	{"AMReporter", func(payload string) (any, bool, error) {
		return specOf(func(d reporter.Reporter) any { return d.Reporter })(reporter.StoredRemote(
			withPayload(&v1alpha1.AMReporter{}, payload), reporter.Reporter{}))
	}},
	{"AMClientSecret", func(payload string) (any, bool, error) {
		return specOf(func(d clientsecret.ClientSecret) any { return d.ClientSecret })(clientsecret.StoredRemote(
			withPayload(&v1alpha1.AMClientSecret{}, payload), clientsecret.ClientSecret{}))
	}},
}

var _ = Describe("AM StoredRemote", func() {
	answers := map[string]struct {
		body []byte
		spec func([]byte) any
	}{
		"AMSecurityDomain": {recorded("securitydomain_dto.json"), func(b []byte) any { return fromJSON[amsdk.Domain](b) }},
		"AMApplication":    {recorded("application_dto.json"), func(b []byte) any { return fromJSON[amsdk.Application](b) }},
		"AMCertificate":    {recorded("certificate_dto.json"), func(b []byte) any { return fromJSON[amsdk.Certificate](b) }},
		"AMIdentityProvider": {recorded("identityprovider_dto.json"),
			func(b []byte) any { return fromJSON[amsdk.IdentityProvider](b) }},
		"AMReporter":     {recorded("reporter_dto.json"), func(b []byte) any { return fromJSON[amsdk.Reporter](b) }},
		"AMClientSecret": {[]byte(clientSecretAnswer), func(b []byte) any { return fromJSON[amsdk.ClientSecret](b) }},
	}

	for _, kindRead := range storedRemotes {
		kind, read := kindRead.kind, kindRead.read
		It("decodes the answer the status of an "+kind+" keeps, as a fetched remote", func() {
			answer := answers[kind]
			payload, err := remote.Encode(answer.body)
			Expect(err).ToNot(HaveOccurred())

			spec, ok, err := read(payload)

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeTrue())
			Expect(spec).To(Equal(answer.spec(answer.body)))
		})

		DescribeTable("has nothing to compare an "+kind+" with",
			func(payload string) {
				_, ok, err := read(payload)

				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeFalse())
			},
			Entry("when no answer is stored", ""),
			Entry("when the answer was stored by another version", "v0:H4sI"),
			Entry("when the answer was stored without a version", "H4sI"),
		)

		It("fails on an answer the status of an "+kind+" keeps that it cannot read", func() {
			_, _, err := read("v1:not a payload")

			Expect(err).To(HaveOccurred())
		})
	}
})
