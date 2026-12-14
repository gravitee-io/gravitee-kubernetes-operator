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
	"context"
	"encoding/json"
	"net/http"
	"strings"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	nav "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portal"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimportal "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portal"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

// portalAnswer is what APIM answers for a portal declared with the deprecated navigation /projects/alpha and
// /projects/beta: it resolves the visibility, and answers the entries both as the
// top navbar and as the deprecated navigation (GKO-3413).
const portalAnswer = `{
	"id": "7a1c", "hrid": "default-dev", "organizationId": "DEFAULT", "environmentId": "DEV",
	"name": "Dev",
	"navigation": [
		{"path": "/projects/alpha", "displayName": "Alpha", "visibility": "PUBLIC"},
		{"path": "/projects/beta", "visibility": "PUBLIC"}
	],
	"structure": {"topNavbar": [
		{"path": "/projects/alpha", "displayName": "Alpha", "visibility": "PUBLIC"},
		{"path": "/projects/beta", "visibility": "PUBLIC"}
	]}
}`

func portalOnDeprecatedNavigation() *v1alpha1.Portal {
	return &v1alpha1.Portal{
		ObjectMeta: metav1.ObjectMeta{Name: "dev", Namespace: "default"},
		Spec: v1alpha1.PortalSpec{Type: portal.Type{
			Name: "Dev",
			Navigation: []*nav.NavigationPath{
				{Path: "/projects/alpha", DisplayName: new("Alpha"), Order: new(int32(1))},
				{Path: "/projects/beta"},
			},
		}},
	}
}

func portalDTO(prtl *v1alpha1.Portal) sdk.Portal {
	GinkgoHelper()
	dto, err := apimportal.ToDTO(prtl)
	Expect(err).ToNot(HaveOccurred())
	return dto
}

// portalWithStoredAnswer returns a portal whose status keeps answer as the answer of its last write.
func portalWithStoredAnswer(answer string) *v1alpha1.Portal {
	GinkgoHelper()
	var state sdk.PortalState
	Expect(json.Unmarshal([]byte(answer), &state)).To(Succeed())
	payload, err := remote.Encode([]byte(answer))
	Expect(err).ToNot(HaveOccurred())
	hash, err := remote.Hash(state.Spec())
	Expect(err).ToNot(HaveOccurred())
	prtl := portalOnDeprecatedNavigation()
	prtl.SetRemotePayload(payload, hash)
	return prtl
}

func portalSpecOf(answer string) sdk.Portal {
	GinkgoHelper()
	var state sdk.PortalState
	Expect(json.Unmarshal([]byte(answer), &state)).To(Succeed())
	return state.Spec()
}

var _ = Describe("Portal stored answer", func() {
	Describe("StoredAnswer", func() {
		var (
			ctx    context.Context
			fake   *fakeAutomationAPI
			client *apim.SDKClient
		)

		BeforeEach(func() {
			ctx = context.Background()
			fake = newFakeAutomationAPI()
			DeferCleanup(fake.Close)
			fake.response = portalAnswer
			var err error
			client, err = apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
			Expect(err).ToNot(HaveOccurred())
		})

		It("keeps APIM's answer as received, with no call to APIM after the PUT", func() {
			resp, err := apimportal.Upsert(ctx, client, portalDTO(portalOnDeprecatedNavigation()))
			Expect(err).ToNot(HaveOccurred())

			answer, spec, ok := apimportal.StoredAnswer(resp)

			Expect(ok).To(BeTrue())
			Expect(answer).To(MatchJSON(portalAnswer))
			Expect(spec).To(Equal(resp.State.Spec()))
			Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
		})

		It("has no answer to keep from an upsert that reached no remote", func() {
			_, _, ok := apimportal.StoredAnswer(apimportal.Response{})

			Expect(ok).To(BeFalse())
		})
	})

	Describe("StoredRemote", func() {
		It("maps the stored answer as a fetched remote is mapped", func() {
			stored, ok, err := apimportal.StoredRemote(portalWithStoredAnswer(portalAnswer), sdk.Portal{})

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeTrue())
			Expect(stored).To(Equal(portalSpecOf(portalAnswer)))
		})

		DescribeTable("has nothing to compare with",
			func(payload, hash string) {
				old := portalOnDeprecatedNavigation()
				old.SetRemotePayload(payload, hash)

				_, ok, err := apimportal.StoredRemote(old, sdk.Portal{})

				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeFalse())
			},
			Entry("when no answer is stored", "", ""),
			Entry("when only the hash is stored", "", "v1:sha256:00"),
			Entry("when the answer was stored by another version", "H4sI", "v0:sha256:00"),
		)

		It("fails on a stored answer it cannot read", func() {
			old := portalOnDeprecatedNavigation()
			old.SetRemotePayload("not a payload", "v1:sha256:00")

			_, _, err := apimportal.StoredRemote(old, sdk.Portal{})

			Expect(err).To(HaveOccurred())
		})
	})

	Describe("drift against the stored answer", func() {
		compare := func(newer *v1alpha1.Portal, remoteAnswer string) plain.Report {
			GinkgoHelper()
			stored, newDTO, remoteDTO := apimportal.DriftSpecs(
				portalSpecOf(portalAnswer), portalDTO(newer), portalSpecOf(remoteAnswer), "default",
			)
			report, err := plain.Compare(stored, newDTO, remoteDTO)
			Expect(err).ToNot(HaveOccurred())
			return report
		}

		// The resource's deprecated navigation is compared with the top navbar APIM converted it to: APIM changed an
		// entry since the last write, and the resource holds that change.
		It("admits an update of a portal whose navigation APIM converted, once the resource holds the console change (GKO-3413)", func() {
			changed := strings.ReplaceAll(portalAnswer, `"displayName": "Alpha"`, `"displayName": "Console"`)
			holding := portalOnDeprecatedNavigation()
			holding.Spec.Navigation[0].DisplayName = new("Console")

			Expect(compare(holding, changed).Drifted()).To(BeFalse())
		})

		It("refuses an update when the portal was renamed in the console", func() {
			report := compare(portalOnDeprecatedNavigation(), strings.Replace(portalAnswer, `"Dev"`, `"Console"`, 1))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("+name: Console"))
		})

		It("refuses an update when a declared entry was changed in the console", func() {
			changed := strings.ReplaceAll(portalAnswer, `"displayName": "Alpha"`, `"displayName": "Console"`)

			report := compare(portalOnDeprecatedNavigation(), changed)

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("displayName: Console"))
		})

		It("refuses an update when the console changed the visibility of an entry the resource leaves unset", func() {
			private := strings.Replace(portalAnswer,
				`{"path": "/projects/alpha", "displayName": "Alpha", "visibility": "PUBLIC"}`,
				`{"path": "/projects/alpha", "displayName": "Alpha", "visibility": "PRIVATE"}`, 1)

			report := compare(portalOnDeprecatedNavigation(), private)

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("+navigation[0].visibility: PRIVATE"))
		})

		It("refuses an update when the console changed the visibility of a top navbar entry the resource leaves unset", func() {
			onStructure := portalOnDeprecatedNavigation()
			onStructure.Spec.Navigation = nil
			onStructure.Spec.Structure = &portal.NavigationStructure{TopNavbar: []*portal.NavigationEntry{
				{Path: "/projects/alpha", DisplayName: new("Alpha")},
				{Path: "/projects/beta"},
			}}
			private := strings.ReplaceAll(portalAnswer,
				`{"path": "/projects/alpha", "displayName": "Alpha", "visibility": "PUBLIC"}`,
				`{"path": "/projects/alpha", "displayName": "Alpha", "visibility": "PRIVATE"}`)

			report := compare(onStructure, private)

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("+structure.topNavbar[0].visibility: PRIVATE"))
		})

		It("refuses an update when an entry was added in the console", func() {
			added := strings.ReplaceAll(portalAnswer, `{"path": "/projects/beta", "visibility": "PUBLIC"}`,
				`{"path": "/projects/beta", "visibility": "PUBLIC"}, {"path": "/console", "visibility": "PUBLIC"}`)

			report := compare(portalOnDeprecatedNavigation(), added)

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("path: /console"))
		})

		It("admits an update that declares the entry added in the console", func() {
			added := strings.ReplaceAll(portalAnswer, `{"path": "/projects/beta", "visibility": "PUBLIC"}`,
				`{"path": "/projects/beta", "visibility": "PUBLIC"}, {"path": "/console", "visibility": "PUBLIC"}`)
			realigned := portalOnDeprecatedNavigation()
			realigned.Spec.Navigation = append(realigned.Spec.Navigation, &nav.NavigationPath{Path: "/console"})

			Expect(compare(realigned, added).Drifted()).To(BeFalse())
		})
	})
})

var _ = Describe("apimportal.RemoteUnchanged", func() {
	// fetched returns APIM's current state of the portal, as the webhook maps it.
	fetched := func(edit func(*sdk.PortalState)) sdk.Portal {
		GinkgoHelper()
		var state sdk.PortalState
		Expect(json.Unmarshal([]byte(portalAnswer), &state)).To(Succeed())
		if edit != nil {
			edit(&state)
		}
		return state.Spec()
	}
	// withHashOnly returns the portal with only the hash of APIM's answer to its last write in its status.
	withHashOnly := func() *v1alpha1.Portal {
		GinkgoHelper()
		hash, err := remote.Hash(fetched(nil))
		Expect(err).ToNot(HaveOccurred())
		prtl := portalOnDeprecatedNavigation()
		prtl.SetRemotePayload("", hash)
		return prtl
	}

	It("is true when APIM holds what it answered at the last write", func() {
		Expect(apimportal.RemoteUnchanged(withHashOnly(), fetched(nil))).To(BeTrue())
	})

	It("is false when APIM changed since the last write", func() {
		changed := fetched(func(s *sdk.PortalState) { s.Name = "Changed in the console" })

		Expect(apimportal.RemoteUnchanged(withHashOnly(), changed)).To(BeFalse())
	})

	It("is false when the status keeps no hash", func() {
		Expect(apimportal.RemoteUnchanged(portalOnDeprecatedNavigation(), fetched(nil))).To(BeFalse())
	})
})
