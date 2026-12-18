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
	"reflect"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-automation-sdk/common/pkg/unstructured"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/subscription"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimsubscription "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/subscription"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

// A webhook subscription as APIM answers it: APIM saves the entrypoint configuration with the defaults the resource
// leaves out (ssl.trustAll).
const webhookSubscriptionState = `{
	"id": "828be2ec-78e7-3306-8f70-a4a8fc94b384",
	"hrid": "default-sub",
	"apiHrid": "default-e2e-v4-jwt-api",
	"applicationHrid": "default-e2e-app-simple",
	"planHrid": "jwt",
	"startingAt": "2026-11-23T15:50:02.969Z",
	"endingAt": "2040-12-25T09:12:28Z",
	"metadata": {"team": "orders"},
	"consumerConfiguration": {
		"entrypointId": "webhook",
		"channel": "orders",
		"entrypointConfiguration": {
			"callbackUrl": "https://example.com/hook",
			"headers": [{"name": "X-Team", "value": "orders"}, {"name": "X-Env", "value": "dev"}],
			"ssl": {"hostnameVerifier": true, "trustAll": false}
		}
	}
}`

// The subscription of a resource created before the Automation API: APIM answers no hrid, and the plan hrid it
// derived from the plan name, where the resource addresses the plan by its UUID.
const legacySubscriptionState = `{
	"id": "sub-uuid",
	"apiHrid": "d1912aa8-3051-3e80-bbd4-c0097781bb97",
	"applicationHrid": "e2e-app-simple",
	"planHrid": "jwt",
	"startingAt": "2026-01-01T00:00:00Z",
	"endingAt": "2070-01-01T00:00:00Z"
}`

func withStoredSubscription(sub *v1alpha1.Subscription, state string) *v1alpha1.Subscription {
	GinkgoHelper()
	payload, err := remote.Encode([]byte(state))
	Expect(err).ToNot(HaveOccurred())
	sub.SetRemotePayload(payload)
	return sub
}

func subscriptionStateOf(body string) sdk.SubscriptionState {
	GinkgoHelper()
	var state sdk.SubscriptionState
	Expect(json.Unmarshal([]byte(body), &state)).To(Succeed())
	return state
}

// resolvedSub is a subscription resolved as the lifecycle resolves it before ToDTO.
func resolvedSub(edit func(sub *v1alpha1.Subscription)) *v1alpha1.Subscription {
	sub := newSub("sub", "", true)
	if edit != nil {
		edit(sub)
	}
	apimsubscription.RecordRefs(sub, newAPI(true), newApp(true))
	return sub
}

// legacySub is a subscription created before the Automation API, on an API and application created before it too.
func legacySub(endingAt string) *v1alpha1.Subscription {
	sub := newSub("sub", "sub-uuid", false)
	sub.Spec.EndingAt = &endingAt
	apimsubscription.RecordRefs(sub, newAPIWithPlan(false, "plan-uuid"), newApp(false))
	return sub
}

func subDTO(sub *v1alpha1.Subscription) apimsubscription.DTO {
	GinkgoHelper()
	dto, err := apimsubscription.ToDTO(sub)
	Expect(err).ToNot(HaveOccurred())
	return dto
}

var _ = Describe("apimsubscription.StoredAnswer", func() {
	It("keeps APIM's answer to the upsert as received, with no call after the PUT", func() {
		ctx := context.Background()
		fake := newFakeAutomationAPI()
		fake.response = webhookSubscriptionState
		DeferCleanup(fake.Close)
		client, err := apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
		Expect(err).ToNot(HaveOccurred())

		resp, err := apimsubscription.Upsert(ctx, client, subDTO(resolvedSub(nil)))
		Expect(err).ToNot(HaveOccurred())

		answer, ok := apimsubscription.StoredAnswer(resp)

		Expect(ok).To(BeTrue())
		Expect(answer).To(MatchJSON(webhookSubscriptionState))
		Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
	})

	It("has no answer to keep from a response without one", func() {
		_, ok := apimsubscription.StoredAnswer(apimsubscription.Response{})

		Expect(ok).To(BeFalse())
	})
})

var _ = Describe("apimsubscription.StoredRemote", func() {
	It("maps the stored answer as a fetched remote is mapped", func() {
		dto := subDTO(resolvedSub(nil))

		stored, ok, err := apimsubscription.StoredRemote(withStoredSubscription(resolvedSub(nil), webhookSubscriptionState), dto)

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(stored).To(Equal(apimsubscription.FromState(subscriptionStateOf(webhookSubscriptionState), dto)))
		Expect(stored.ConsumerConfiguration.EntrypointId).To(Equal("webhook"))
	})

	It("maps the legacy identities of a subscription created before the Automation API", func() {
		dto := subDTO(legacySub("2070-01-01T00:00:00Z"))

		stored, ok, err := apimsubscription.StoredRemote(
			withStoredSubscription(legacySub("2070-01-01T00:00:00Z"), legacySubscriptionState), dto,
		)

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(stored.Hrid).To(Equal("sub-uuid"), "APIM answers no hrid: the subscription is addressed by its UUID")
		Expect(stored.PlanHrid).To(Equal("plan-uuid"), "the plan hrid APIM derived from the plan name is its UUID")
	})

	DescribeTable("has nothing to compare with",
		func(payload string) {
			old := resolvedSub(nil)
			old.SetRemotePayload(payload)

			_, ok, err := apimsubscription.StoredRemote(old, subDTO(resolvedSub(nil)))

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeFalse())
		},
		Entry("when no answer is stored", ""),
		Entry("when the answer was stored by another version", "v0:H4sI"),
		Entry("when the answer was stored before the version prefix", "H4sI"),
	)

	It("fails on a stored answer it cannot read", func() {
		old := resolvedSub(nil)
		old.SetRemotePayload("v1:not a payload")

		_, _, err := apimsubscription.StoredRemote(old, subDTO(resolvedSub(nil)))

		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("apimsubscription.DriftSpecs", func() {
	compare := func(stored, newer, inAPIM apimsubscription.DTO) plain.Report {
		GinkgoHelper()
		s, n, r := apimsubscription.DriftSpecs(stored, newer, inAPIM)
		report, err := plain.Compare(s, n, r, apimsubscription.DriftKeys...)
		Expect(err).ToNot(HaveOccurred())
		return report
	}
	sub := func(edit func(s *sdk.Subscription)) apimsubscription.DTO {
		s := sdk.Subscription{Hrid: "default-sub", ApplicationHrid: "default-app", PlanHrid: "jwt"}
		edit(&s)
		return apimsubscription.DTO{Subscription: s}
	}

	Describe("API keys", func() {
		withKeys := func(keys ...sdk.ApiKey) apimsubscription.DTO {
			return sub(func(s *sdk.Subscription) { s.ApiKeys = keys })
		}
		key := func(value string) sdk.ApiKey { return sdk.ApiKey{Key: value, ExpireAt: new("2030-01-01T00:00:00Z")} }

		It("admits the resource's keys though APIM's read answers none and the stored answer echoed them", func() {
			stored := withKeys(key("custom"))
			inAPIM := withKeys()

			Expect(compare(stored, withKeys(key("custom")), inAPIM).Drifted()).To(BeFalse())
		})

		It("leaves out the keys only APIM has", func() {
			inAPIM := withKeys(key("custom"), key("generated-by-apim"))

			Expect(compare(withKeys(), withKeys(key("custom")), inAPIM).Drifted()).To(BeFalse())
		})
	})

	Describe("end date", func() {
		endingAt := func(date string) apimsubscription.DTO {
			return sub(func(s *sdk.Subscription) { s.EndingAt = &date })
		}

		It("refuses an end date the console changed that the resource does not hold", func() {
			stored := endingAt("2070-01-01T00:00:00Z")
			inAPIM := endingAt("2071-06-01T12:00:00Z")

			Expect(compare(stored, endingAt("2060-12-25T09:12:28Z"), inAPIM).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-endingAt: \"2060-12-25T09:12:28Z\"\n+endingAt: \"2071-06-01T12:00:00Z\"\n"))
		})

		It("admits the console's end date written with another offset", func() {
			stored := endingAt("2070-01-01T00:00:00Z")
			inAPIM := endingAt("2071-06-01T12:00:00Z")

			Expect(compare(stored, endingAt("2071-06-01T14:00:00+02:00"), inAPIM).Drifted()).To(BeFalse())
		})

		It("admits a new end date when APIM kept the one of the last write", func() {
			stored := endingAt("2070-01-01T00:00:00Z")

			Expect(compare(stored, endingAt("2080-01-01T00:00:00Z"), stored).Drifted()).To(BeFalse())
		})
	})

	It("admits an update of a subscription APIM closed or expired since: its read answers the same subscription", func() {
		stored := subDTO(resolvedSub(nil))
		stored.EndingAt = new("2020-01-01T00:00:00Z")
		newer := subDTO(resolvedSub(func(s *v1alpha1.Subscription) { s.Spec.EndingAt = new("2080-01-01T00:00:00Z") }))

		Expect(compare(stored, newer, stored).Drifted()).To(BeFalse())
	})

	It("refuses a plan the console moved the subscription to", func() {
		stored := sub(func(*sdk.Subscription) {})
		inAPIM := sub(func(s *sdk.Subscription) { s.PlanHrid = "gold" })

		report := compare(stored, stored, inAPIM)

		Expect(report.String()).To(ContainSubstring("-planHrid: jwt\n+planHrid: gold\n"))
	})

	It("refuses a metadata value the console changed", func() {
		withTeam := func(team string) apimsubscription.DTO {
			return sub(func(s *sdk.Subscription) { s.Metadata = map[string]string{"team": team} })
		}

		Expect(compare(withTeam("orders"), withTeam("orders"), withTeam("billing")).Drifted()).To(BeTrue())
		Expect(compare(withTeam("orders"), withTeam("billing"), withTeam("billing")).Drifted()).To(BeFalse())
	})

	Describe("webhook headers", func() {
		header := func(name, value string) map[string]any { return map[string]any{"name": name, "value": value} }
		withHeaders := func(headers ...map[string]any) apimsubscription.DTO {
			return sub(func(s *sdk.Subscription) {
				items := make([]any, len(headers))
				for i, h := range headers {
					items[i] = h
				}
				s.ConsumerConfiguration = &sdk.SubscriptionConsumerConfiguration{
					EntrypointId:            "webhook",
					EntrypointConfiguration: unstructured.From(map[string]any{"headers": items}),
				}
			})
		}

		It("pairs headers by name: the console moving one is not drift", func() {
			stored := withHeaders(header("X-Team", "orders"), header("X-Env", "dev"))
			inAPIM := withHeaders(header("X-Env", "dev"), header("X-Team", "orders"))

			Expect(compare(stored, stored, inAPIM).Drifted()).To(BeFalse())
		})

		It("names the header whose value the console changed", func() {
			stored := withHeaders(header("X-Team", "orders"), header("X-Env", "dev"))
			inAPIM := withHeaders(header("X-Team", "orders"), header("X-Env", "prod"))

			Expect(compare(stored, stored, inAPIM).String()).To(ContainSubstring(
				"-consumerConfiguration.entrypointConfiguration.headers[X-Env].value: dev\n" +
					"+consumerConfiguration.entrypointConfiguration.headers[X-Env].value: prod\n"))
		})
	})

	// The defaults APIM saves (ssl.trustAll false) are on both APIM sides: model alignment covers them.
	It("admits a console change to an entrypoint setting the resource leaves out", func() {
		stored := apimsubscription.FromState(subscriptionStateOf(webhookSubscriptionState), apimsubscription.DTO{})
		inAPIM := apimsubscription.FromState(subscriptionStateOf(webhookSubscriptionState), apimsubscription.DTO{})
		inAPIM.ConsumerConfiguration.EntrypointConfiguration.Object["ssl"] = map[string]any{
			"hostnameVerifier": true, "trustAll": true,
		}
		newer := subDTO(webhookSub())

		Expect(compare(stored, newer, inAPIM).Drifted()).To(BeFalse())
	})

	Describe("a subscription created before the Automation API", func() {
		legacyRemote := func(endingAt string) apimsubscription.DTO {
			state := subscriptionStateOf(legacySubscriptionState)
			state.EndingAt = &endingAt
			return apimsubscription.FromState(state, subDTO(legacySub(endingAt)))
		}

		It("admits an end date change when nothing changed in APIM", func() {
			stored := legacyRemote("2070-01-01T00:00:00Z")

			Expect(compare(stored, subDTO(legacySub("2071-01-01T00:00:00Z")), stored).Drifted()).To(BeFalse())
		})

		It("refuses an end date the console changed", func() {
			stored := legacyRemote("2070-01-01T00:00:00Z")
			inAPIM := legacyRemote("2075-01-01T00:00:00Z")

			Expect(compare(stored, subDTO(legacySub("2071-01-01T00:00:00Z")), inAPIM).Drifted()).To(BeTrue())
		})
	})
})

var _ = Describe("Subscription model alignment", func() {
	It("maps the resource to the spec APIM answers for the same subscription", func() {
		newer := subDTO(webhookSub())
		answered := apimsubscription.FromState(subscriptionStateOf(webhookSubscriptionState), newer)

		// The resource leaves out the default APIM saves.
		answered.ConsumerConfiguration.EntrypointConfiguration.Object["ssl"] = map[string]any{"hostnameVerifier": true}

		s, n, _ := apimsubscription.DriftSpecs(answered, newer, answered)

		Expect(json.Marshal(n)).To(MatchJSON(mustMarshal(s)))
	})

	It("fills every field of the spec, so that a field the SDK adds fails here until the resource maps it", func() {
		Expect(zeroFields(reflect.ValueOf(subDTO(webhookSub()).Subscription), "spec")).To(BeEmpty())
	})
})

// zeroFields lists the paths of the fields of a struct left at their zero value, nested structs included.
func zeroFields(v reflect.Value, at string) []string {
	if v.Kind() == reflect.Pointer && !v.IsNil() {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		if v.IsZero() || (v.Kind() == reflect.Slice || v.Kind() == reflect.Map) && v.Len() == 0 {
			return []string{at}
		}
		return nil
	}
	var zero []string
	for i := range v.NumField() {
		zero = append(zero, zeroFields(v.Field(i), at+"."+v.Type().Field(i).Name)...)
	}
	return zero
}

func mustMarshal(v any) []byte {
	GinkgoHelper()
	b, err := json.Marshal(v)
	Expect(err).ToNot(HaveOccurred())
	return b
}

// webhookSub is the resource APIM answered webhookSubscriptionState for.
func webhookSub() *v1alpha1.Subscription {
	return resolvedSub(func(sub *v1alpha1.Subscription) {
		sub.Spec.EndingAt = new("2040-12-25T09:12:28Z")
		sub.Spec.Metadata = map[string]string{"team": "orders"}
		sub.Spec.ApiKeys = []subscription.ApiKeySpec{{Key: "a-custom-key-of-at-least-32-characters", ExpireAt: new("2040-01-01T00:00:00Z")}}
		config := utils.NewGenericStringMap()
		config.Put("callbackUrl", "https://example.com/hook")
		config.Put("headers", []any{
			map[string]any{"name": "X-Team", "value": "orders"},
			map[string]any{"name": "X-Env", "value": "dev"},
		})
		config.Put("ssl", map[string]any{"hostnameVerifier": true})
		sub.Spec.ConsumerConfiguration = &subscription.ConsumerConfiguration{
			EntrypointID:            "webhook",
			Channel:                 "orders",
			EntrypointConfiguration: config,
		}
	})
}
