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

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimapp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

var _ = Describe("apimapp.StoredAnswer", func() {
	It("keeps APIM's answer to the upsert as received, with no call after the PUT", func() {
		ctx := context.Background()
		fake := newFakeAutomationAPI()
		fake.response = applicationState
		DeferCleanup(fake.Close)
		client, err := apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
		Expect(err).ToNot(HaveOccurred())

		resp, err := apimapp.Upsert(ctx, client, appDTO(newApplication("", "", false)))
		Expect(err).ToNot(HaveOccurred())

		answer, ok := apimapp.StoredAnswer(resp)

		Expect(ok).To(BeTrue())
		Expect(answer).To(MatchJSON(applicationState))
		Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
	})

	It("has no answer to keep from a response without one", func() {
		_, ok := apimapp.StoredAnswer(apimapp.Response{})

		Expect(ok).To(BeFalse())
	})
})

var _ = Describe("apimapp.StoredRemote", func() {
	storedState := `{"id": "8f1e2d3c-0000-0000-0000-000000000001", "hrid": "default-app", "name": "app",
		"groups": ["default-developers"], "status": "ACTIVE",
		"members": [{"source": "memory", "sourceId": "console-added", "role": "USER"}],
		"errors": {"warning": ["warning one"]}}`

	withStoredAnswer := func(app *v1alpha1.Application) *v1alpha1.Application {
		GinkgoHelper()
		payload, err := remote.Encode([]byte(storedState))
		Expect(err).ToNot(HaveOccurred())
		app.SetRemotePayload(payload)
		return app
	}

	It("maps the stored answer as a fetched remote is mapped", func() {
		dto := appDTO(newApplication("", "", true))

		stored, ok, err := apimapp.StoredRemote(withStoredAnswer(newApplication("", "", true)), dto)

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		var state sdk.ApplicationState
		Expect(json.Unmarshal([]byte(storedState), &state)).To(Succeed())
		Expect(stored).To(Equal(apimapp.RemoteDTO(dto, state)))
		Expect(stored.Members).To(ConsistOf(HaveField("SourceId", "console-added")))
		Expect(stored.Groups).To(Equal([]string{"default-developers"}))
	})

	It("leaves the stored groups out under ignore-groups, as a fetched remote does", func() {
		edited := newApplication("", "", true)
		edited.Annotations = map[string]string{core.IgnoreGroupsAnnotation: "true"}

		stored, ok, err := apimapp.StoredRemote(withStoredAnswer(newApplication("", "", true)), appDTO(edited))

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(stored.Groups).To(BeNil())
	})

	DescribeTable("has nothing to compare with",
		func(payload string) {
			old := newApplication("", "", true)
			old.SetRemotePayload(payload)

			_, ok, err := apimapp.StoredRemote(old, appDTO(newApplication("", "", true)))

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeFalse())
		},
		Entry("when no answer is stored", ""),
		Entry("when the answer was stored by another version", "v0:H4sI"),
		Entry("when the answer was stored before the version prefix", "H4sI"),
	)

	It("fails on a stored answer it cannot read", func() {
		old := newApplication("", "", true)
		old.SetRemotePayload("v1:not a payload")

		_, _, err := apimapp.StoredRemote(old, appDTO(newApplication("", "", true)))

		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("apimapp.DriftSpecs", func() {
	compare := func(stored, newer, inAPIM apimapp.DTO) plain.Report {
		GinkgoHelper()
		s, n, r := apimapp.DriftSpecs(stored, newer, inAPIM, "default")
		report, err := plain.Compare(s, n, r, apimapp.DriftKeys...)
		Expect(err).ToNot(HaveOccurred())
		return report
	}
	app := func(edit func(a *sdk.Application)) apimapp.DTO {
		a := sdk.Application{Hrid: "default-app", Name: "app"}
		edit(&a)
		return apimapp.DTO{Application: a}
	}

	Describe("members", func() {
		member := func(sourceID string) sdk.Member {
			return sdk.Member{Source: "memory", SourceId: sourceID, Role: "USER"}
		}
		withMembers := func(members ...sdk.Member) apimapp.DTO {
			return app(func(a *sdk.Application) { a.Members = members })
		}

		It("pairs members by identity: APIM answers them in no set order", func() {
			stored := withMembers(member("a"), member("b"))
			inAPIM := withMembers(member("b"), member("a"))

			Expect(compare(stored, stored, inAPIM).Drifted()).To(BeFalse())
		})

		It("admits a resource that adds a member added in the console, though it lists one APIM dropped", func() {
			stored := withMembers(member("known"))
			inAPIM := withMembers(member("known"), member("console-added"))
			newer := withMembers(member("known"), member("dropped-by-apim"), member("console-added"))

			Expect(compare(stored, newer, inAPIM).Drifted()).To(BeFalse())
		})

		It("refuses a member removed in the console that the resource still lists", func() {
			stored := withMembers(member("a"), member("b"))
			inAPIM := withMembers(member("a"))

			report := compare(stored, stored, inAPIM)

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("-members[memory:b].sourceId: b\n"))
		})

		DescribeTable("refuses a member added in the console when the resource sets none: APIM's write clears them",
			func(members []sdk.Member) {
				stored := app(func(a *sdk.Application) { a.Description = "before" })
				inAPIM := app(func(a *sdk.Application) { a.Description = "before"; a.Members = []sdk.Member{member("ops")} })
				newer := app(func(a *sdk.Application) { a.Description = "after"; a.Members = members })

				Expect(compare(stored, newer, inAPIM).String()).To(ContainSubstring("+members[memory:ops].sourceId: ops\n"))
			},
			Entry("resource without members", nil),
			Entry("resource with an empty list", []sdk.Member{}),
		)

		DescribeTable("admits a resource that sets no members when the console added none",
			func(members []sdk.Member) {
				stored := app(func(a *sdk.Application) { a.Description = "before" })
				newer := app(func(a *sdk.Application) { a.Description = "after"; a.Members = members })

				Expect(compare(stored, newer, stored).Drifted()).To(BeFalse())
			},
			Entry("resource without members", nil),
			Entry("resource with an empty list", []sdk.Member{}),
		)

		It("names the member whose role the console changed", func() {
			admin := member("bob")
			admin.Role = "ADMIN"
			stored := withMembers(member("alice"), member("bob"))
			inAPIM := withMembers(member("alice"), admin)

			Expect(compare(stored, stored, inAPIM).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-members[memory:bob].role: USER\n+members[memory:bob].role: ADMIN\n"))
			Expect(compare(stored, withMembers(member("alice"), admin), inAPIM).Drifted()).To(BeFalse())
		})
	})

	Describe("groups", func() {
		withGroups := func(groups ...string) apimapp.DTO {
			return app(func(a *sdk.Application) { a.Groups = groups })
		}

		It("compares groups without the namespace prefix and in no set order", func() {
			stored := withGroups("default-developers", "default-testers")
			inAPIM := withGroups("default-testers", "default-developers")

			Expect(compare(stored, withGroups("testers", "developers"), inAPIM).Drifted()).To(BeFalse())
		})

		It("admits a resource that adds a group added in the console, though it lists one APIM does not know", func() {
			stored := withGroups("default-developers")
			inAPIM := withGroups("default-developers", "default-ops")

			Expect(compare(stored, withGroups("developers", "unknown", "ops"), inAPIM).Drifted()).To(BeFalse())
		})

		It("refuses a group added in the console when the resource sets an empty list", func() {
			newer := withGroups()
			newer.Groups = []string{}

			report := compare(withGroups(), newer, withGroups("default-ops"))

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n-groups:\n-[]\n+groups:\n+- ops\n"))
		})

		It("refuses a group added in the console when the resource lists only groups APIM does not know", func() {
			report := compare(withGroups(), withGroups("unknown"), withGroups("default-ops"))

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n-groups:\n-[]\n+groups:\n+- ops\n"))
		})

		It("admits a resource that sets an empty list after the console removed every group", func() {
			stored := withGroups("default-dev")

			Expect(compare(stored, withGroups("unknown"), withGroups()).Drifted()).To(BeFalse())
		})

		It("refuses a group added in the console that the resource does not list", func() {
			stored := withGroups("default-developers")
			inAPIM := withGroups("default-developers", "default-ops")

			report := compare(stored, withGroups("developers"), inAPIM)

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("ops"))
		})

		It("refuses a group added in the console when the resource sets none: APIM's write clears them", func() {
			stored := app(func(a *sdk.Application) { a.Description = "before" })
			inAPIM := app(func(a *sdk.Application) { a.Description = "before"; a.Groups = []string{"default-ops"} })
			newer := app(func(a *sdk.Application) { a.Description = "after" })

			Expect(compare(stored, newer, inAPIM).String()).To(Equal("--- GKO\n+++ Remote\n@@\n-groups:\n-[]\n+groups:\n+- ops\n"))
		})

		It("admits a resource that sets no groups when the console added none", func() {
			stored := app(func(a *sdk.Application) { a.Description = "before" })
			newer := app(func(a *sdk.Application) { a.Description = "after" })

			Expect(compare(stored, newer, stored).Drifted()).To(BeFalse())
		})

		DescribeTable("compares a resource without groups after the console added one, through the stored answer and "+
			"the fetched remote",
			func(annotations map[string]string, drifted bool) {
				// stateWith is APIM's state of the application, holding groups.
				stateWith := func(groups ...string) sdk.ApplicationState {
					return sdk.ApplicationState{Hrid: "default-app", Name: "app", Description: "before", Groups: groups}
				}
				old := newApplication("", "", true)
				old.Annotations = annotations
				answer, err := json.Marshal(stateWith("default-dev"))
				Expect(err).ToNot(HaveOccurred())
				payload, err := remote.Encode(answer)
				Expect(err).ToNot(HaveOccurred())
				old.SetRemotePayload(payload)
				edited := old.DeepCopy()
				edited.Spec.Description = "after"
				newer := appDTO(edited)

				stored, ok, err := apimapp.StoredRemote(old, newer)
				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeTrue())
				report := compare(stored, newer, apimapp.RemoteDTO(newer, stateWith("default-dev", "default-ops")))

				Expect(report.Drifted()).To(Equal(drifted), report.String())
			},
			Entry("admits it under gravitee.io/ignore-groups: APIM owns the groups",
				map[string]string{core.IgnoreGroupsAnnotation: "true"}, false),
			Entry("refuses it without the annotation: the next sync would clear the group", nil, true),
		)
	})

	Describe("OAuth settings", func() {
		withOAuth := func(grantTypes []sdk.ApplicationOAuthClientSettingsGrantTypes, softwareID string) apimapp.DTO {
			return app(func(a *sdk.Application) {
				a.Settings = &sdk.ApplicationSettings{Oauth: &sdk.ApplicationOAuthClientSettings{
					ApplicationType:          "web",
					GrantTypes:               grantTypes,
					AdditionalClientMetadata: map[string]string{"software_id": softwareID},
				}}
			})
		}
		codeAndRefresh := []sdk.ApplicationOAuthClientSettingsGrantTypes{"authorization_code", "refresh_token"}
		refreshAndCode := []sdk.ApplicationOAuthClientSettingsGrantTypes{"refresh_token", "authorization_code"}

		It("compares grant types in no set order", func() {
			stored := withOAuth(codeAndRefresh, "template")

			Expect(compare(stored, stored, withOAuth(refreshAndCode, "template")).Drifted()).To(BeFalse())
		})

		It("refuses a grant type removed in the console", func() {
			stored := withOAuth(codeAndRefresh, "template")
			inAPIM := withOAuth([]sdk.ApplicationOAuthClientSettingsGrantTypes{"authorization_code"}, "template")

			Expect(compare(stored, stored, inAPIM).Drifted()).To(BeTrue())
		})

		It("refuses a console change of the additional client metadata", func() {
			stored := withOAuth(codeAndRefresh, "crd-template")

			report := compare(stored, stored, withOAuth(codeAndRefresh, "console-template"))

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-settings.oauth.additionalClientMetadata.software_id: crd-template\n" +
				"+settings.oauth.additionalClientMetadata.software_id: console-template\n"))
		})
	})

	Describe("metadata", func() {
		withMetadata := func(metadata ...sdk.Metadata) apimapp.DTO {
			return app(func(a *sdk.Application) { a.Metadata = metadata })
		}
		entry := func(name, value string) sdk.Metadata {
			return sdk.Metadata{Name: name, Value: new(value), Format: "STRING"}
		}
		inAPIMForm := func(m sdk.Metadata) sdk.Metadata {
			m.Key = new(m.Name)
			return m
		}

		It("pairs metadata by name and leaves out the key APIM adds", func() {
			stored := withMetadata(inAPIMForm(entry("team", "orders")), inAPIMForm(entry("tier", "gold")))
			inAPIM := withMetadata(inAPIMForm(entry("tier", "gold")), inAPIMForm(entry("team", "orders")))

			Expect(compare(stored, withMetadata(entry("team", "orders"), entry("tier", "gold")), inAPIM).Drifted()).
				To(BeFalse())
		})

		It("names the metadata whose value the console changed", func() {
			stored := withMetadata(inAPIMForm(entry("team", "orders")), inAPIMForm(entry("tier", "gold")))
			inAPIM := withMetadata(inAPIMForm(entry("tier", "silver")), inAPIMForm(entry("team", "orders")))

			report := compare(stored, withMetadata(entry("team", "orders"), entry("tier", "gold")), inAPIM)

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-metadata[tier].value: gold\n+metadata[tier].value: silver\n"))
		})
	})

	Describe("client certificates", func() {
		withCertificates := func(certs ...sdk.ClientCertificate) apimapp.DTO {
			return app(func(a *sdk.Application) {
				a.Settings = &sdk.ApplicationSettings{Tls: &sdk.ApplicationTLSSettings{ClientCertificates: certs}}
			})
		}
		active := sdk.ClientCertificate{Name: "active", Content: "CERT-A", EndsAt: new("2099-01-01T00:00:00Z")}
		expired := sdk.ClientCertificate{Name: "expired", Content: "CERT-B", EndsAt: new("2000-01-01T00:00:00Z")}
		scheduled := sdk.ClientCertificate{Name: "scheduled", Content: "CERT-C", StartsAt: new("2099-01-01T00:00:00Z")}

		It("admits a resource that lists a certificate that expired since the last write", func() {
			stored := withCertificates(active, expired)

			Expect(compare(stored, stored, withCertificates(active)).Drifted()).To(BeFalse())
		})

		It("admits a resource that lists a certificate not active yet", func() {
			stored := withCertificates(active)

			Expect(compare(stored, withCertificates(active, scheduled), stored).Drifted()).To(BeFalse())
		})

		It("admits a certificate that became active since the last write, in APIM's form", func() {
			startedSince := sdk.ClientCertificate{
				Name: "started", Content: "CERT-D\n",
				StartsAt: new("2023-07-25T02:43:16+03:00"), EndsAt: new("2099-07-25T20:43:16-03:00"),
			}
			inAPIMForm := sdk.ClientCertificate{
				Name: "started", Content: "CERT-D",
				StartsAt: new("2023-07-24T23:43:16Z"), EndsAt: new("2099-07-25T23:43:16.000Z"),
			}
			stored := withCertificates(active)

			Expect(compare(stored, withCertificates(active, startedSince), withCertificates(active, inAPIMForm)).Drifted()).
				To(BeFalse())
		})

		It("names the certificate whose content the console changed, whatever their order", func() {
			other := sdk.ClientCertificate{Name: "other", Content: "CERT-E"}
			changed := active
			changed.Content = "CERT-CONSOLE"
			stored := withCertificates(active, other)

			report := compare(stored, stored, withCertificates(other, changed))

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-settings.tls.clientCertificates[active].content: CERT-A\n" +
				"+settings.tls.clientCertificates[active].content: CERT-CONSOLE\n"))
		})

		It("refuses a certificate added in the console that the resource does not list", func() {
			added := sdk.ClientCertificate{Name: "added", Content: "CERT-F"}
			stored := withCertificates(active)

			report := compare(stored, stored, withCertificates(active, added))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("clientCertificates[added]"))
		})
	})

	DescribeTable("compares the resource equal to APIM's answer for the same application",
		func(resource, answer string) {
			var app v1alpha1.Application
			Expect(json.Unmarshal([]byte(resource), &app)).To(Succeed())
			app.ObjectMeta = metav1.ObjectMeta{Name: "app", Namespace: "default"}
			var state sdk.ApplicationState
			Expect(json.Unmarshal([]byte(answer), &state)).To(Succeed())
			newer := appDTO(&app)

			// Nothing stored: every path APIM answers is compared, so each field the resource sets must be in APIM's form.
			report := compare(apimapp.DTO{}, newer, apimapp.RemoteDTO(newer, state))

			Expect(report.Drifted()).To(BeFalse(), report.String())
		},
		Entry("a simple application with client certificates", simpleApplicationResource, simpleApplicationAnswer),
		Entry("an OAuth application", oauthApplicationResource, oauthApplicationAnswer),
	)
})

var _ = Describe("apimapp.ToDTO", func() {
	It("leaves the groups out of the payload under ignore-groups, as RemoteDTO leaves APIM's", func() {
		app := newApplication("", "", true)
		app.Annotations = map[string]string{core.IgnoreGroupsAnnotation: "true"}
		app.Spec.Groups = []string{"developers"}

		Expect(appDTO(app).Groups).To(BeNil())
	})
})

func appDTO(app *v1alpha1.Application) apimapp.DTO {
	GinkgoHelper()
	dto, err := apimapp.ToDTO(app)
	Expect(err).ToNot(HaveOccurred())
	return dto
}

// The resources below and APIM's answers to them, as its GET builds them: members without the primary owner, groups
// by hrid, metadata with their key, the client certificates' dates in UTC.
const (
	simpleApplicationResource = `{"spec": {
		"name": "My Application",
		"description": "This is my application",
		"domain": "gravitee.io",
		"background": "None",
		"pictureUrl": "None",
		"notifyMembers": true,
		"groups": ["developers"],
		"settings": {
			"app": {"type": "Web", "clientId": "my-client"},
			"tls": {"clientCertificates": [{
				"name": "Foo", "content": "CERTIFICATE\n", "encoded": true,
				"startsAt": "2023-07-25T20:43:16-03:00", "endsAt": "2099-07-25T20:43:16-03:00",
				"ref": {"kind": "secrets", "name": "foo", "key": "bar", "namespace": "default"}
			}]}
		},
		"metadata": [{"name": "Foo", "value": "Bar", "defaultValue": "nil", "format": "STRING", "hidden": true}],
		"members": [
			{"source": "memory", "sourceId": "admin", "role": "ADMIN"},
			{"source": "memory", "sourceId": "unknown", "role": "USER"}
		],
		"contextRef": {"name": "apim", "namespace": "default"}
	}}`
	simpleApplicationAnswer = `{
		"id": "8f1e2d3c-0000-0000-0000-000000000001", "hrid": "default-app",
		"organizationId": "DEFAULT", "environmentId": "DEFAULT", "status": "ACTIVE",
		"primaryOwner": {"id": "a8d5f2e1-0000-0000-0000-000000000001", "displayName": "admin", "type": "USER"},
		"name": "My Application",
		"description": "This is my application",
		"domain": "gravitee.io",
		"background": "None",
		"pictureUrl": "None",
		"notifyMembers": true,
		"groups": ["default-developers"],
		"settings": {
			"app": {"type": "Web", "clientId": "my-client"},
			"tls": {"clientCertificates": [{
				"name": "Foo", "content": "CERTIFICATE",
				"startsAt": "2023-07-25T23:43:16Z", "endsAt": "2099-07-25T23:43:16Z"
			}]}
		},
		"metadata": [{"key": "foo", "name": "Foo", "value": "Bar", "defaultValue": "nil", "format": "STRING"}],
		"members": [{"source": "memory", "sourceId": "admin", "role": "ADMIN"}]
	}`
	oauthApplicationResource = `{"spec": {
		"name": "My OAuth Application",
		"description": "An OAuth application",
		"settings": {"oauth": {
			"applicationType": "web",
			"grantTypes": ["refresh_token", "authorization_code"],
			"redirectUris": ["https://my-app/callback"],
			"additionalClientMetadata": {"software_id": "3d5a2f0e-1c4b-4c8a-9f7e-2b6d8e0a1c34"}
		}},
		"contextRef": {"name": "apim", "namespace": "default"}
	}}`
	oauthApplicationAnswer = `{
		"id": "8f1e2d3c-0000-0000-0000-000000000002", "hrid": "default-app", "status": "ACTIVE",
		"name": "My OAuth Application",
		"description": "An OAuth application",
		"notifyMembers": true,
		"settings": {"oauth": {
			"applicationType": "web",
			"grantTypes": ["authorization_code", "refresh_token"],
			"redirectUris": ["https://my-app/callback"],
			"additionalClientMetadata": {"software_id": "3d5a2f0e-1c4b-4c8a-9f7e-2b6d8e0a1c34"}
		}},
		"metadata": []
	}`
)
