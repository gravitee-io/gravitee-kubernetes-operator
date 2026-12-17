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
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	amsdk "github.com/gravitee-io/gravitee-automation-sdk/am-sdk/v2/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/certificate"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/identityprovider"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/reporter"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/securitydomain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// Every field the resource sets must compare equal to the one AM answers for the same object, or a resource that
// copies a console change would never be admitted. The answer at the last write holds only the key here, so that every
// field of AM's answer counts as changed since and is compared with the resource.
var _ = Describe("AM model alignment", func() {
	alignment := func(specs func() (any, any, any), keys []plain.ListKey) plain.Report {
		GinkgoHelper()
		s, n, r := specs()
		report, err := plain.Compare(s, n, r, keys...)
		Expect(err).ToNot(HaveOccurred())
		return report
	}

	It("maps an AMSecurityDomain as AM answers it", func() {
		crd := fromJSON[v1alpha1.AMSecurityDomain](recorded("securitydomain_crd.json"))
		dto, err := securitydomain.ToDomainDTO(&crd)
		Expect(err).ToNot(HaveOccurred())
		answer := fromJSON[amsdk.Domain](recorded("securitydomain_dto.json"))

		report := alignment(func() (any, any, any) {
			return securitydomain.DriftSpecs(amsdk.Domain{Key: answer.Key}, dto, answer, "default")
		}, securitydomain.DriftKeys)

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("maps an AMApplication as AM answers it", func() {
		crd := fromJSON[v1alpha1.AMApplication](recorded("application_crd.json"))
		dto, err := application.ToApplicationDTO(&crd)
		Expect(err).ToNot(HaveOccurred())
		answer := application.Application{Application: fromJSON[amsdk.Application](recorded("application_dto.json"))}

		report := alignment(func() (any, any, any) {
			return application.DriftSpecs(application.Application{Application: amsdk.Application{Key: answer.Key}},
				dto, answer, "default")
		}, application.DriftKeys)

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("maps an AMCertificate as AM answers it, its secrets masked", func() {
		crd := fromJSON[v1alpha1.AMCertificate](recorded("certificate_crd.json"))
		dto, err := certificate.ToCertificateDTOForDrift(&crd)
		Expect(err).ToNot(HaveOccurred())
		answer := certificate.Certificate{Certificate: fromJSON[amsdk.Certificate](recorded("certificate_dto.json"))}

		report := alignment(func() (any, any, any) {
			return certificate.DriftSpecs(certificate.Certificate{Certificate: amsdk.Certificate{Key: answer.Key}},
				dto, answer, "default")
		}, nil)

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("maps an AMIdentityProvider as AM answers it, its passwords masked", func() {
		crd := fromJSON[v1alpha1.AMIdentityProvider](recorded("identityprovider_crd.json"))
		dto, err := identityprovider.ToIdentityProviderDTOForDrift(&crd)
		Expect(err).ToNot(HaveOccurred())
		answer := identityprovider.IdentityProvider{
			IdentityProvider: fromJSON[amsdk.IdentityProvider](recorded("identityprovider_dto.json")),
		}

		report := alignment(func() (any, any, any) {
			return identityprovider.DriftSpecs(
				identityprovider.IdentityProvider{IdentityProvider: amsdk.IdentityProvider{Key: answer.Key}},
				dto, answer, "default")
		}, nil)

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("maps an AMReporter as AM answers it, its password masked and its event types collapsed", func() {
		crd := fromJSON[v1alpha1.AMReporter](recorded("reporter_crd.json"))
		dto, err := reporter.ToReporterDTOForDrift(&crd)
		Expect(err).ToNot(HaveOccurred())
		answer := reporter.Reporter{Reporter: fromJSON[amsdk.Reporter](recorded("reporter_dto.json"))}

		report := alignment(func() (any, any, any) {
			return reporter.DriftSpecs(reporter.Reporter{Reporter: amsdk.Reporter{Key: answer.Key}},
				dto, answer, "default")
		}, reporter.DriftKeys)

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	// Bodies recorded from AM (gravitee-am master, 2026-12-16): the request of an update and AM's answer to it, which a
	// GET answered the same. The resource is built from the request, as a CR declares it.
	Describe("against bodies recorded from AM", func() {
		fromRequest := func(name string) []byte {
			GinkgoHelper()
			spec := fromJSON[map[string]any](recorded("recorded/" + name + "_request.json"))
			delete(spec, "key")
			if configuration, ok := spec["configuration"].(string); ok {
				spec["configuration"] = fromJSON[map[string]any]([]byte(configuration))
			}
			cr, err := json.Marshal(map[string]any{
				"metadata": map[string]any{"name": "recorded", "namespace": "default"},
				"spec":     spec,
			})
			Expect(err).ToNot(HaveOccurred())
			return cr
		}
		answer := func(name string) []byte {
			return recorded("recorded/" + name + "_answer.json")
		}

		It("maps an AMSecurityDomain as AM answers it", func() {
			crd := fromJSON[v1alpha1.AMSecurityDomain](fromRequest("securitydomain"))
			dto, err := securitydomain.ToDomainDTO(&crd)
			Expect(err).ToNot(HaveOccurred())
			remote := fromJSON[amsdk.Domain](answer("securitydomain"))

			report := alignment(func() (any, any, any) {
				return securitydomain.DriftSpecs(amsdk.Domain{Key: remote.Key}, dto, remote, "default")
			}, securitydomain.DriftKeys)

			Expect(report.Drifted()).To(BeFalse(), report.String())
		})

		It("maps an AMApplication as AM answers it", func() {
			crd := fromJSON[v1alpha1.AMApplication](fromRequest("application"))
			dto, err := application.ToApplicationDTO(&crd)
			Expect(err).ToNot(HaveOccurred())
			remote := application.Application{Application: fromJSON[amsdk.Application](answer("application"))}

			report := alignment(func() (any, any, any) {
				return application.DriftSpecs(application.Application{Application: amsdk.Application{Key: remote.Key}},
					dto, remote, "default")
			}, application.DriftKeys)

			Expect(report.Drifted()).To(BeFalse(), report.String())
		})

		It("maps an AMCertificate as AM answers it, its keystore and passwords masked", func() {
			crd := fromJSON[v1alpha1.AMCertificate](fromRequest("certificate"))
			dto, err := certificate.ToCertificateDTOForDrift(&crd)
			Expect(err).ToNot(HaveOccurred())
			remote := certificate.Certificate{Certificate: fromJSON[amsdk.Certificate](answer("certificate"))}

			report := alignment(func() (any, any, any) {
				return certificate.DriftSpecs(certificate.Certificate{Certificate: amsdk.Certificate{Key: remote.Key}},
					dto, remote, "default")
			}, nil)

			Expect(report.Drifted()).To(BeFalse(), report.String())
		})

		It("maps an AMIdentityProvider as AM answers it, its password masked", func() {
			crd := fromJSON[v1alpha1.AMIdentityProvider](fromRequest("identityprovider"))
			dto, err := identityprovider.ToIdentityProviderDTOForDrift(&crd)
			Expect(err).ToNot(HaveOccurred())
			remote := identityprovider.IdentityProvider{
				IdentityProvider: fromJSON[amsdk.IdentityProvider](answer("identityprovider")),
			}

			report := alignment(func() (any, any, any) {
				return identityprovider.DriftSpecs(
					identityprovider.IdentityProvider{IdentityProvider: amsdk.IdentityProvider{Key: remote.Key}},
					dto, remote, "default")
			}, nil)

			Expect(report.Drifted()).To(BeFalse(), report.String())
		})

		It("maps an AMReporter as AM answers it, its event types collapsed", func() {
			crd := fromJSON[v1alpha1.AMReporter](fromRequest("reporter"))
			dto, err := reporter.ToReporterDTOForDrift(&crd)
			Expect(err).ToNot(HaveOccurred())
			remote := reporter.Reporter{Reporter: fromJSON[amsdk.Reporter](answer("reporter"))}

			report := alignment(func() (any, any, any) {
				return reporter.DriftSpecs(reporter.Reporter{Reporter: amsdk.Reporter{Key: remote.Key}},
					dto, remote, "default")
			}, reporter.DriftKeys)

			Expect(report.Drifted()).To(BeFalse(), report.String())
		})

		It("keeps no client secret value: AM answers the key only", func() {
			Expect(fromJSON[map[string]any](recorded("recorded/clientsecret_answer.json"))).
				To(Equal(map[string]any{"key": "gko3504-cs"}))
		})
	})
})
