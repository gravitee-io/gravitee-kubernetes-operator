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


package plain

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

type cors struct {
	AllowHeaders []string `json:"allowHeaders,omitempty"`
}

type plan struct {
	Hrid   string `json:"hrid"`
	Name   string `json:"name"`
	ID     string `json:"id,omitempty"`
	Status string `json:"status,omitempty"`
}

type api struct {
	Description string `json:"description,omitempty"`
	Path        string `json:"path,omitempty"`
	Cors        *cors  `json:"cors,omitempty"`
	Plans       []plan `json:"plans,omitempty"`
	// Metadata is a Go map: its keys are entries, not fields.
	Metadata map[string]string `json:"metadata,omitempty"`
}

// atLastWrite is APIM's answer at the operator's last write: path and CORS header as APIM rewrote them.
func atLastWrite() api {
	return api{
		Description: "Orders v1",
		Path:        "/orders/",
		Cors:        &cors{AllowHeaders: []string{"content-type"}},
		Plans:       []plan{{Hrid: "keyless", Name: "Free"}},
	}
}

// inTheCR is the resource as written: path and CORS header in the user's form.
func inTheCR() api {
	return api{
		Description: "Orders v1",
		Path:        "orders",
		Cors:        &cors{AllowHeaders: []string{"Content-Type"}},
		Plans:       []plan{{Hrid: "keyless", Name: "Free"}},
	}
}

var _ = Describe("Plain drift", func() {
	It("finds none when APIM still holds its answer at the last write", func() {
		report, err := plain.Compare(atLastWrite(), inTheCR(), atLastWrite())

		Expect(err).ToNot(HaveOccurred())
		Expect(report.Drifted()).To(BeFalse())
	})

	It("finds none on values APIM rewrote, though the resource holds them in another form", func() {
		cr := inTheCR()
		cr.Description = "Orders v2"

		report, err := plain.Compare(atLastWrite(), cr, atLastWrite())

		Expect(err).ToNot(HaveOccurred())
		Expect(report.Drifted()).To(BeFalse())
	})

	It("reports a value changed in APIM that the resource does not hold, as a diff of the resource and APIM", func() {
		inAPIM := atLastWrite()
		inAPIM.Description = "Changed in the console"

		report, err := plain.Compare(atLastWrite(), inTheCR(), inAPIM)

		Expect(err).ToNot(HaveOccurred())
		Expect(report.Drifted()).To(BeTrue())
		Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n-description: Orders v1\n+description: Changed in the console\n"))
	})

	It("finds none when the resource already holds the value changed in APIM", func() {
		inAPIM := atLastWrite()
		inAPIM.Description = "Changed in the console"
		cr := inTheCR()
		cr.Description = "Changed in the console"

		report, err := plain.Compare(atLastWrite(), cr, inAPIM)

		Expect(err).ToNot(HaveOccurred())
		Expect(report.Drifted()).To(BeFalse())
	})

	It("names a value inside a list of objects by its position", func() {
		inAPIM := atLastWrite()
		inAPIM.Plans = []plan{{Hrid: "keyless", Name: "Renamed"}}

		report, err := plain.Compare(atLastWrite(), inTheCR(), inAPIM)

		Expect(err).ToNot(HaveOccurred())
		Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n-plans[0].name: Free\n+plans[0].name: Renamed\n"))
	})

	It("reports an item added in APIM that the resource does not declare, with no line on the resource side", func() {
		inAPIM := atLastWrite()
		inAPIM.Plans = append(inAPIM.Plans, plan{Hrid: "added", Name: "Added in the console"})

		report, err := plain.Compare(atLastWrite(), inTheCR(), inAPIM)

		Expect(err).ToNot(HaveOccurred())
		Expect(report.String()).To(Equal(
			"--- GKO\n+++ Remote\n@@\n+plans[1].hrid: added\n@@\n+plans[1].name: Added in the console\n",
		))
	})

	It("finds none when the resource declares the item added in APIM, without the ids and defaults APIM gave it", func() {
		inAPIM := atLastWrite()
		inAPIM.Plans = append(inAPIM.Plans, plan{Hrid: "added", Name: "Added", ID: "uuid", Status: "PUBLISHED"})
		cr := inTheCR()
		cr.Plans = append(cr.Plans, plan{Hrid: "added", Name: "Added"})

		report, err := plain.Compare(atLastWrite(), cr, inAPIM)

		Expect(err).ToNot(HaveOccurred())
		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("finds none on a field the resource leaves out: it belongs to APIM", func() {
		inAPIM := atLastWrite()
		inAPIM.Description = "Changed in the console"
		cr := inTheCR()
		cr.Description = ""

		report, err := plain.Compare(atLastWrite(), cr, inAPIM)

		Expect(err).ToNot(HaveOccurred())
		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	Describe("a map the resource sets", func() {
		withMetadata := func(spec api, entries map[string]string) api {
			spec.Metadata = entries
			return spec
		}

		It("reports a key added in APIM that the resource does not list, as an item missing from a list", func() {
			report, err := plain.Compare(
				withMetadata(atLastWrite(), map[string]string{"team": "orders"}),
				withMetadata(inTheCR(), map[string]string{"team": "orders"}),
				withMetadata(atLastWrite(), map[string]string{"team": "orders", "owner": "ops"}),
			)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n+metadata.owner: ops\n"))
		})

		It("finds none on a key APIM added at the last write: its answer holds it", func() {
			report, err := plain.Compare(
				withMetadata(atLastWrite(), map[string]string{"team": "orders", "default": "yes"}),
				withMetadata(inTheCR(), map[string]string{"team": "orders"}),
				withMetadata(atLastWrite(), map[string]string{"team": "orders", "default": "yes"}),
			)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.Drifted()).To(BeFalse(), report.String())
		})

		It("finds none on a key added in APIM to a map the resource leaves out: the map belongs to APIM", func() {
			report, err := plain.Compare(
				atLastWrite(),
				inTheCR(),
				withMetadata(atLastWrite(), map[string]string{"owner": "ops"}),
			)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.Drifted()).To(BeFalse(), report.String())
		})

		It("keeps the keys of a free-form object as fields: a key the resource leaves out belongs to APIM", func() {
			stored := map[string]any{"configuration": map[string]any{"timeout": 10}}
			inAPIM := map[string]any{"configuration": map[string]any{"timeout": 10, "retries": 3}}

			report, err := plain.Compare(stored, stored, inAPIM)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.Drifted()).To(BeFalse(), report.String())
		})

		It("reports an entry added in APIM to a map nested in a list item", func() {
			type endpoint struct {
				Name    string            `json:"name"`
				Headers map[string]string `json:"headers,omitempty"`
			}
			type spec struct {
				Endpoints []endpoint `json:"endpoints"`
			}
			stored := spec{Endpoints: []endpoint{{Name: "a", Headers: map[string]string{"x": "1"}}}}
			inAPIM := spec{Endpoints: []endpoint{{Name: "a", Headers: map[string]string{"x": "1", "y": "2"}}}}

			report, err := plain.Compare(stored, stored, inAPIM)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.String()).To(ContainSubstring("+endpoints[0].headers.y: \"2\""))
		})
	})

	It("compares a list of values as a whole", func() {
		inAPIM := atLastWrite()
		inAPIM.Cors = &cors{AllowHeaders: []string{"content-type", "x-added"}}

		report, err := plain.Compare(atLastWrite(), inTheCR(), inAPIM)

		Expect(err).ToNot(HaveOccurred())
		Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-cors.allowHeaders:\n-- Content-Type\n" +
			"+cors.allowHeaders:\n+- content-type\n+- x-added\n"))
	})

	It("never prints a value holding a secret", func() {
		inAPIM := atLastWrite()
		inAPIM.Description = "token s3cr3t"

		report, err := plain.Compare(atLastWrite(), inTheCR(), inAPIM)
		Expect(err).ToNot(HaveOccurred())

		Expect(report.Redact([]string{"s3cr3t"}).String()).ToNot(ContainSubstring("s3cr3t"))
	})

	Describe("a list paired by identity", func() {
		byHrid := plain.ListKey{Path: "plans", Key: plain.Fields("hrid")}
		free := plan{Hrid: "a-free", Name: "Free"}
		gold := plan{Hrid: "c-gold", Name: "Gold"}
		renamed := plan{Hrid: "c-gold", Name: "Renamed in the console"}
		silver := plan{Hrid: "b-silver", Name: "Silver"}
		withPlans := func(plans ...plan) api { return api{Plans: plans} }

		It("names a value inside the list by the identity of its item", func() {
			report, err := plain.Compare(withPlans(free, gold), withPlans(free, gold), withPlans(free, renamed), byHrid)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-plans[c-gold].name: Gold\n+plans[c-gold].name: Renamed in the console\n"))
		})

		It("compares the item APIM changed though the resource added one before it", func() {
			report, err := plain.Compare(withPlans(free, gold), withPlans(free, silver, gold), withPlans(free, renamed), byHrid)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.String()).To(ContainSubstring("+plans[c-gold].name: Renamed in the console"))
		})

		It("finds none when the resource holds the change and removed another item", func() {
			report, err := plain.Compare(withPlans(free, gold), withPlans(renamed), withPlans(free, renamed), byHrid)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.Drifted()).To(BeFalse())
		})

		It("reports an item APIM gained that the resource does not list", func() {
			report, err := plain.Compare(withPlans(free), withPlans(free), withPlans(free, gold), byHrid)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.String()).To(ContainSubstring("+plans[c-gold].name: Gold"))
		})

		It("pairs by position when two items share an identity", func() {
			twin := plan{Hrid: "a-free", Name: "Twin"}

			report, err := plain.Compare(withPlans(free, twin), withPlans(free, twin), withPlans(free, renamed), byHrid)

			Expect(err).ToNot(HaveOccurred())
			Expect(report.String()).To(ContainSubstring("plans[1].name"))
		})
	})
})
