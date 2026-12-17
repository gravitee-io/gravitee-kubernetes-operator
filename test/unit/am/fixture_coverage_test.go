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
	"reflect"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-automation-sdk/common/pkg/unstructured"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/certificate"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/identityprovider"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/reporter"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/securitydomain"
)

// The model alignment specs compare only what the fixtures set: a field the SDK adds stays unchecked until a fixture
// sets it. These specs fail on such a field. Left out: the fields AM fills on its own.
var _ = Describe("AM fixtures", func() {
	filledByAM := []string{"CreatedAt", "UpdatedAt", "DryRunErrors"}

	DescribeTable("set every field of the SDK spec a resource maps to",
		func(mapped func() (any, error), alsoFilledByAM ...string) {
			spec, err := mapped()
			Expect(err).ToNot(HaveOccurred())
			Expect(unsetFields(reflect.ValueOf(spec), "")).To(ConsistOf(append(filledByAM, alsoFilledByAM...)))
		},
		Entry("AMSecurityDomain", func() (any, error) {
			crd := fromJSON[v1alpha1.AMSecurityDomain](recorded("securitydomain_crd.json"))
			return securitydomain.ToDomainDTO(&crd)
		}),
		// AM computes the OAuth client name and types from the application: read-only in the SDK.
		Entry("AMApplication", func() (any, error) {
			crd := fromJSON[v1alpha1.AMApplication](recorded("application_crd.json"))
			return application.ToApplicationDTO(&crd)
		}, "Settings.Oauth.ApplicationType", "Settings.Oauth.ClientName", "Settings.Oauth.ClientType"),
		// system is false on a resource GKO manages: AM sets it on the plugins it creates itself.
		Entry("AMCertificate", func() (any, error) {
			crd := fromJSON[v1alpha1.AMCertificate](recorded("certificate_crd.json"))
			return certificate.ToCertificateDTOForDrift(&crd)
		}, "ExpiresAt", "System"),
		Entry("AMIdentityProvider", func() (any, error) {
			crd := fromJSON[v1alpha1.AMIdentityProvider](recorded("identityprovider_crd.json"))
			return identityprovider.ToIdentityProviderDTOForDrift(&crd)
		}, "System"),
		Entry("AMReporter", func() (any, error) {
			crd := fromJSON[v1alpha1.AMReporter](recorded("reporter_crd.json"))
			return reporter.ToReporterDTOForDrift(&crd)
		}, "DataType", "System"),
	)
})

// unsetFields lists the paths of the fields left at their zero value, nested structs and list items included.
func unsetFields(v reflect.Value, at string) []string {
	if v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return []string{at}
		}
		v = v.Elem()
	}
	switch {
	case v.Type() == reflect.TypeFor[unstructured.Stringified]():
		if v.Interface().(unstructured.Stringified).Object == nil {
			return []string{at}
		}
		return nil
	case v.Kind() == reflect.Struct:
		var unset []string
		for i := range v.NumField() {
			field := v.Type().Field(i)
			if !field.IsExported() {
				continue
			}
			path := field.Name
			if field.Anonymous {
				path = at
			} else if at != "" {
				path = at + "." + field.Name
			}
			unset = append(unset, unsetFields(v.Field(i), path)...)
		}
		return unset
	case v.Kind() == reflect.Slice:
		if v.Len() == 0 {
			return []string{at}
		}
		var unset []string
		for i := range v.Len() {
			unset = append(unset, unsetFields(v.Index(i), at)...)
		}
		return unset
	case v.Kind() == reflect.Map:
		if v.Len() == 0 {
			return []string{at}
		}
		return nil
	default:
		if v.IsZero() {
			return []string{at}
		}
		return nil
	}
}
