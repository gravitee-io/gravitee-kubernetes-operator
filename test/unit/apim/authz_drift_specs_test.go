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


package apim_test

import (
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimauthzentity "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authzentity"
	apimauthzpdp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authzpdp"
	apimauthzpolicy "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authzpolicy"
	apimauthzschema "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authzschema"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

var _ = Describe("apimauthzentity.DriftSpecs", func() {
	// entity is a Group entity with the fields of body, which starts with a comma.
	entity := func(body string) sdk.AuthzEntity {
		GinkgoHelper()
		return fromJSON[sdk.AuthzEntity](`{"hrid": "default-agents", "entityId": "agents", "kind": "PRINCIPAL",
			"entityType": "Group", "active": true` + body + `}`)
	}
	compare := func(stored, newer, inAPIM sdk.AuthzEntity) plain.Report {
		GinkgoHelper()
		s, n, r := apimauthzentity.DriftSpecs(stored, newer, inAPIM, "default")
		return compareSinceLastWrite(s, n, r, apimauthzentity.DriftKeys...)
	}

	Describe("targets", func() {
		stored := entity(`, "targets": ["default", "orders@eu"]`)

		It("admits a resource that adds the target added in the console, in its own order", func() {
			inAPIM := entity(`, "targets": ["default", "hotels@eu", "orders@eu"]`)
			newer := entity(`, "targets": ["orders@eu", "hotels@eu", "default"]`)

			Expect(compare(stored, newer, inAPIM).Drifted()).To(BeFalse())
		})

		It("refuses a target removed in the console that the resource still lists", func() {
			inAPIM := entity(`, "targets": ["default"]`)

			report := compare(stored, entity(`, "targets": ["orders@eu", "default"]`), inAPIM)

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-targets:\n-- default\n-- orders@eu\n+targets:\n+- default\n"))
		})

		It("leaves APIM the targets of a resource that sets none", func() {
			inAPIM := entity(`, "targets": ["default", "hotels@eu", "orders@eu"]`)

			Expect(compare(stored, entity(""), inAPIM).Drifted()).To(BeFalse())
		})
	})

	Describe("parents", func() {
		stored := entity(`, "parents": [{"entityType": "Group", "entityId": "all"}, {"entityType": "Group", "entityId": "eu"}]`)

		It("pairs parents by identity: APIM answers them sorted", func() {
			newer := entity(`, "parents": [{"entityType": "Group", "entityId": "eu"}, {"entityType": "Group", "entityId": "all"}]`)
			inAPIM := entity(`, "parents": [{"entityType": "Group", "entityId": "all"}, {"entityType": "Group", "entityId": "eu"},
				{"entityType": "Group", "entityId": "paris"}]`)

			report := compare(stored, newer, inAPIM)

			Expect(report.Changes).To(ConsistOf(
				HaveField("Path", "parents[Group:paris].entityId"), HaveField("Path", "parents[Group:paris].entityType")))
		})

		It("admits a resource that adds the parent added in the console", func() {
			newer := entity(`, "parents": [{"entityType": "Group", "entityId": "paris"}, {"entityType": "Group", "entityId": "eu"},
				{"entityType": "Group", "entityId": "all"}]`)
			inAPIM := entity(`, "parents": [{"entityType": "Group", "entityId": "all"}, {"entityType": "Group", "entityId": "eu"},
				{"entityType": "Group", "entityId": "paris"}]`)

			Expect(compare(stored, newer, inAPIM).Drifted()).To(BeFalse())
		})
	})

	It("names the attribute the console changed", func() {
		stored := entity(`, "attributes": {"department": "travel", "address": {"city": "Paris"}}`)
		inAPIM := entity(`, "attributes": {"department": "travel", "address": {"city": "Lyon"}}`)

		Expect(compare(stored, stored, inAPIM).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-attributes.address.city: Paris\n+attributes.address.city: Lyon\n"))
	})

	It("refuses an entity the console deactivated", func() {
		stored := entity("")
		inAPIM := entity(`, "active": false`)

		Expect(compare(stored, stored, inAPIM).Drifted()).To(BeTrue())
	})

	It("compares the resource equal to APIM's answer for the same entity", func() {
		resource := fromJSON[v1alpha1.AuthzEntity](`{
			"metadata": {"name": "agents", "namespace": "default"},
			"spec": {"contextRef": {"name": "dev"}, "entityId": "agents", "kind": "PRINCIPAL", "entityType": "Group",
				"attributes": {"department": "travel"}, "parents": [{"entityType": "Group", "entityId": "all"}],
				"targets": [{"scope": "orders@eu"}, {"scope": "default"}]}
		}`)
		newer, err := apimauthzentity.ToDTO(&resource)
		Expect(err).ToNot(HaveOccurred())

		// Nothing stored: every path APIM answers is compared, so each field the resource sets must be in APIM's form.
		report := compare(sdk.AuthzEntity{}, newer, fromJSON[sdk.AuthzEntityState](authzEntityAnswer).Spec())

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("compares a minimal resource equal to APIM's answer, which reads what it leaves out as empty", func() {
		resource := fromJSON[v1alpha1.AuthzEntity](`{
			"metadata": {"name": "drift-minimal", "namespace": "default"},
			"spec": {"contextRef": {"name": "dev"}, "entityId": "drift-minimal", "kind": "PRINCIPAL", "entityType": "User"}
		}`)
		newer, err := apimauthzentity.ToDTO(&resource)
		Expect(err).ToNot(HaveOccurred())
		answer := fromJSON[sdk.AuthzEntity](`{"hrid": "default-drift-minimal", "entityId": "drift-minimal",
			"kind": "PRINCIPAL", "entityType": "User", "attributes": {}, "parents": [], "active": true, "targets": []}`)

		Expect(compare(sdk.AuthzEntity{}, newer, answer).Drifted()).To(BeFalse())
	})
})

var _ = Describe("apimauthzpolicy.DriftSpecs", func() {
	policy := func(body string) sdk.AuthzPolicy {
		GinkgoHelper()
		return fromJSON[sdk.AuthzPolicy](`{"hrid": "default-read", "entityId": "policy.read", "name": "Read",
			"policyType": "CUSTOM", ` + body + `}`)
	}
	compare := func(stored, newer, inAPIM sdk.AuthzPolicy) plain.Report {
		GinkgoHelper()
		s, n, r := apimauthzpolicy.DriftSpecs(stored, newer, inAPIM, "default")
		return compareSinceLastWrite(s, n, r)
	}
	const text = `"policyText": "permit(principal, action, resource);"`

	It("admits a resource that adds the target added in the console, in its own order", func() {
		stored := policy(text + `, "targets": ["default"]`)
		inAPIM := policy(text + `, "targets": ["default", "orders@eu"]`)
		newer := policy(text + `, "targets": ["orders@eu", "default"]`)

		Expect(compare(stored, newer, inAPIM).Drifted()).To(BeFalse())
	})

	It("refuses a target added in the console that the resource does not list", func() {
		stored := policy(text + `, "targets": ["default"]`)
		inAPIM := policy(text + `, "targets": ["default", "orders@eu"]`)

		Expect(compare(stored, stored, inAPIM).Drifted()).To(BeTrue())
	})

	It("admits a text APIM stored in its own form and nobody changed since", func() {
		stored := policy(`"policyText": "permit(principal, action, resource);"`)
		newer := policy(`"policyText": "permit(principal, action, resource);\n"`)

		Expect(compare(stored, newer, stored).Drifted()).To(BeFalse())
	})

	It("refuses a text the console changed", func() {
		stored := policy(text)
		inAPIM := policy(`"policyText": "forbid(principal, action, resource);"`)

		Expect(compare(stored, stored, inAPIM).String()).To(ContainSubstring("+policyText: forbid(principal, action, resource);"))
	})

	It("compares the resource equal to APIM's answer for the same policy", func() {
		resource := fromJSON[v1alpha1.AuthzPolicy](`{
			"metadata": {"name": "read", "namespace": "default"},
			"spec": {"contextRef": {"name": "dev"}, "entityId": "policy.read", "name": "Read", "policyType": "CUSTOM",
				"policyText": "permit(principal, action, resource);", "targets": [{"scope": "default"}]}
		}`)
		newer, err := apimauthzpolicy.ToDTO(&resource)
		Expect(err).ToNot(HaveOccurred())

		report := compare(sdk.AuthzPolicy{}, newer, fromJSON[sdk.AuthzPolicyState](authzPolicyAnswer).Spec())

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})
})

var _ = Describe("AuthzPdp drift since the last write", func() {
	answer := func() sdk.AuthzPdp { return fromJSON[sdk.AuthzPdpState](authzPdpAnswer).Spec() }
	resource := func() *v1alpha1.AuthzPdp {
		pdp := fromJSON[v1alpha1.AuthzPdp](`{
			"metadata": {"name": "orders-eu", "namespace": "default"},
			"spec": {"contextRef": {"name": "dev"}, "name": "Orders EU", "targetPdpId": "orders", "tag": "eu",
				"strict": true, "endpoint": {"path": "/authz/orders"}}
		}`)
		return &pdp
	}

	It("compares the resource equal to APIM's answer for the same PDP", func() {
		newer, err := apimauthzpdp.ToDTO(resource())
		Expect(err).ToNot(HaveOccurred())

		report := compareSinceLastWrite(sdk.AuthzPdp{}, newer, answer())

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("refuses strict switched off by a sibling of the same targetPdpId", func() {
		newer, err := apimauthzpdp.ToDTO(resource())
		Expect(err).ToNot(HaveOccurred())
		inAPIM := answer()
		inAPIM.Strict = new(false)

		Expect(compareSinceLastWrite(answer(), newer, inAPIM).String()).To(ContainSubstring("+strict: false"))
	})

	It("leaves APIM the endpoint of a resource that sets none", func() {
		pdp := resource()
		pdp.Spec.Endpoint = nil
		newer, err := apimauthzpdp.ToDTO(pdp)
		Expect(err).ToNot(HaveOccurred())
		inAPIM := answer()
		inAPIM.Endpoint = &sdk.AuthzPdpEndpoint{Path: "/authz/console"}

		Expect(compareSinceLastWrite(answer(), newer, inAPIM).Drifted()).To(BeFalse())
	})
})

var _ = Describe("AuthzSchema drift since the last write", func() {
	answer := func() sdk.AuthzSchema { return fromJSON[sdk.AuthzSchemaState](authzSchemaAnswer).Spec() }
	resource := func() sdk.AuthzSchema {
		GinkgoHelper()
		schema := fromJSON[v1alpha1.AuthzSchema](`{
			"metadata": {"name": "travel", "namespace": "default"},
			"spec": {"contextRef": {"name": "dev"}, "name": "Travel", "schema": "entity User;\n",
				"target": {"scope": "orders@eu"}}
		}`)
		dto, err := apimauthzschema.ToDTO(&schema)
		Expect(err).ToNot(HaveOccurred())
		return dto
	}

	It("compares the resource equal to APIM's answer for the same schema", func() {
		report := compareSinceLastWrite(sdk.AuthzSchema{}, resource(), answer())

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("refuses a schema moved to another gateway in the console", func() {
		inAPIM := answer()
		inAPIM.Target = new(sdk.AuthzRoutingScope("default"))

		Expect(compareSinceLastWrite(answer(), resource(), inAPIM).Drifted()).To(BeTrue())
	})

	It("admits a document APIM stored in its own form and nobody changed since", func() {
		stored := answer()
		stored.Schema = "entity User;"

		Expect(compareSinceLastWrite(stored, resource(), stored).Drifted()).To(BeFalse())
	})
})
