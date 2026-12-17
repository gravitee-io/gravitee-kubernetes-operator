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

package predicate_test

import (
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/sharedpolicygroups"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/predicate"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

func withAnnotation(obj client.Object, key, value string) client.Object {
	if value != "" {
		obj.SetAnnotations(map[string]string{key: value})
	}
	return obj
}

func apiV4(key, value string) client.Object {
	return withAnnotation(&v1alpha1.ApiV4Definition{ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default"}}, key, value)
}

func application(key, value string) client.Object {
	return withAnnotation(&v1alpha1.Application{ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "default"}}, key, value)
}

func prtl(key, value string) client.Object {
	return withAnnotation(&v1alpha1.Portal{ObjectMeta: metav1.ObjectMeta{Name: "portal", Namespace: "default"}}, key, value)
}

func link(key, value string) client.Object {
	return withAnnotation(&v1alpha1.PortalLink{ObjectMeta: metav1.ObjectMeta{Name: "link", Namespace: "default"}}, key, value)
}

func listing(key, value string) client.Object {
	return withAnnotation(&v1alpha1.PortalListing{ObjectMeta: metav1.ObjectMeta{Name: "listing", Namespace: "default"}}, key, value)
}

func theme(key, value string) client.Object {
	return withAnnotation(&v1alpha1.PortalTheme{ObjectMeta: metav1.ObjectMeta{Name: "theme", Namespace: "default"}}, key, value)
}

func page(key, value string) client.Object {
	return withAnnotation(&v1alpha1.Documentation{ObjectMeta: metav1.ObjectMeta{Name: "page", Namespace: "default"}}, key, value)
}

func dict(key, value string) client.Object {
	return withAnnotation(&v1alpha1.Dictionary{ObjectMeta: metav1.ObjectMeta{Name: "dict", Namespace: "default"}}, key, value)
}

func sub(key, value string) client.Object {
	return withAnnotation(&v1alpha1.Subscription{ObjectMeta: metav1.ObjectMeta{Name: "sub", Namespace: "default"}}, key, value)
}

func grp(key, value string) client.Object {
	return withAnnotation(&v1alpha1.Group{
		ObjectMeta: metav1.ObjectMeta{Name: "grp", Namespace: "default"},
		Spec:       v1alpha1.GroupSpec{Type: &group.Type{Name: "developers"}},
	}, key, value)
}

func sharedPolicyGroup(key, value string) client.Object {
	return withAnnotation(&v1alpha1.SharedPolicyGroup{
		ObjectMeta: metav1.ObjectMeta{Name: "spg", Namespace: "default"},
		Spec:       v1alpha1.SharedPolicyGroupSpec{SharedPolicyGroup: &sharedpolicygroups.SharedPolicyGroup{Name: "limits"}},
	}, key, value)
}

func amKind(obj client.Object) func(string, string) client.Object {
	return func(key, value string) client.Object {
		return withAnnotation(obj.DeepCopyObject().(client.Object), key, value)
	}
}

var (
	amDomain           = amKind(&v1alpha1.AMSecurityDomain{ObjectMeta: metav1.ObjectMeta{Name: "d", Namespace: "default"}})
	amApplication      = amKind(&v1alpha1.AMApplication{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "default"}})
	amCertificate      = amKind(&v1alpha1.AMCertificate{ObjectMeta: metav1.ObjectMeta{Name: "c", Namespace: "default"}})
	amClientSecret     = amKind(&v1alpha1.AMClientSecret{ObjectMeta: metav1.ObjectMeta{Name: "s", Namespace: "default"}})
	amIdentityProvider = amKind(&v1alpha1.AMIdentityProvider{ObjectMeta: metav1.ObjectMeta{Name: "i", Namespace: "default"}})
	amReporter         = amKind(&v1alpha1.AMReporter{ObjectMeta: metav1.ObjectMeta{Name: "r", Namespace: "default"}})
)

// annotated builds a resource of an empty spec with the annotation.
func annotated(empty func() client.Object) func(key, value string) client.Object {
	return func(key, value string) client.Object {
		obj := empty()
		obj.SetName("obj")
		obj.SetNamespace("default")
		return withAnnotation(obj, key, value)
	}
}

var _ = Describe("LastSpecHashPredicate ignore annotations", func() {
	p := predicate.LastSpecHashPredicate{}

	DescribeTable("reconciles an update that only changes the annotation",
		func(build func(string, string) client.Object, key, oldValue, newValue string) {
			Expect(p.Update(event.UpdateEvent{ObjectOld: build(key, oldValue), ObjectNew: build(key, newValue)})).To(BeTrue())
		},
		Entry("ApiV4Definition ignore-groups added", apiV4, core.IgnoreGroupsAnnotation, "", "true"),
		Entry("ApiV4Definition ignore-groups removed", apiV4, core.IgnoreGroupsAnnotation, "true", ""),
		Entry("ApiV4Definition drift detection turned off", apiV4, core.DriftDetectionAnnotation, "", "false"),
		Entry("ApiV4Definition drift detection turned back on", apiV4, core.DriftDetectionAnnotation, "false", ""),
		Entry("Portal drift detection turned off", prtl, core.DriftDetectionAnnotation, "", "false"),
		Entry("Portal drift detection turned back on", prtl, core.DriftDetectionAnnotation, "false", ""),
		Entry("PortalLink drift detection turned off", link, core.DriftDetectionAnnotation, "", "false"),
		Entry("PortalListing drift detection turned off", listing, core.DriftDetectionAnnotation, "", "false"),
		Entry("PortalTheme drift detection turned off", theme, core.DriftDetectionAnnotation, "", "false"),
		Entry("Documentation drift detection turned off", page, core.DriftDetectionAnnotation, "", "false"),
		Entry("Application ignore-groups added", application, core.IgnoreGroupsAnnotation, "", "true"),
		Entry("Application drift detection turned off", application, core.DriftDetectionAnnotation, "", "false"),
		Entry("Application drift detection turned back on", application, core.DriftDetectionAnnotation, "false", ""),
		Entry("Group ignore-members flipped", grp, core.IgnoreMembersAnnotation, "true", "false"),
		Entry("Group drift detection turned off", grp, core.DriftDetectionAnnotation, "", "false"),
		Entry("Group drift detection turned back on", grp, core.DriftDetectionAnnotation, "false", ""),
		Entry("Dictionary drift detection turned off", dict, core.DriftDetectionAnnotation, "", "false"),
		Entry("Dictionary drift detection turned back on", dict, core.DriftDetectionAnnotation, "false", ""),
		Entry("SharedPolicyGroup drift detection turned off", sharedPolicyGroup, core.DriftDetectionAnnotation, "", "false"),
		Entry("SharedPolicyGroup drift detection turned back on", sharedPolicyGroup, core.DriftDetectionAnnotation, "false", ""),
		Entry("AMSecurityDomain drift detection turned off", amDomain, core.DriftDetectionAnnotation, "", "false"),
		Entry("AMApplication drift detection turned off", amApplication, core.DriftDetectionAnnotation, "", "false"),
		Entry("AMCertificate drift detection turned off", amCertificate, core.DriftDetectionAnnotation, "", "false"),
		Entry("AMClientSecret drift detection turned off", amClientSecret, core.DriftDetectionAnnotation, "", "false"),
		Entry("AMIdentityProvider drift detection turned on", amIdentityProvider, core.DriftDetectionAnnotation,
			"false", ""),
		Entry("AMReporter drift detection turned on", amReporter, core.DriftDetectionAnnotation, "false", ""),
		Entry("Subscription drift detection turned off", sub, core.DriftDetectionAnnotation, "", "false"),
		Entry("Subscription drift detection turned back on", sub, core.DriftDetectionAnnotation, "false", ""),
		Entry("AuthzEntity drift detection turned off", annotated(func() client.Object { return &v1alpha1.AuthzEntity{} }),
			core.DriftDetectionAnnotation, "", "false"),
		Entry("AuthzPdp drift detection turned off", annotated(func() client.Object { return &v1alpha1.AuthzPdp{} }),
			core.DriftDetectionAnnotation, "", "false"),
		Entry("AuthzPolicy drift detection turned off", annotated(func() client.Object { return &v1alpha1.AuthzPolicy{} }),
			core.DriftDetectionAnnotation, "", "false"),
		Entry("AuthzSchema drift detection turned off", annotated(func() client.Object { return &v1alpha1.AuthzSchema{} }),
			core.DriftDetectionAnnotation, "", "false"),
		Entry("CatalogMcpServer drift detection turned off", annotated(func() client.Object { return &v1alpha1.CatalogMcpServer{} }),
			core.DriftDetectionAnnotation, "", "false"),
		Entry("McpProxy drift detection turned off", annotated(func() client.Object { return &v1alpha1.McpProxy{} }),
			core.DriftDetectionAnnotation, "", "false"),
	)

	DescribeTable("skips an update when neither spec nor annotation changes",
		func(build func(string, string) client.Object, key string) {
			Expect(p.Update(event.UpdateEvent{ObjectOld: build(key, "true"), ObjectNew: build(key, "true")})).To(BeFalse())
		},
		Entry("ApiV4Definition", apiV4, core.IgnoreGroupsAnnotation),
		Entry("Application", application, core.IgnoreGroupsAnnotation),
		Entry("Group", grp, core.IgnoreMembersAnnotation),
		Entry("Dictionary", dict, core.DriftDetectionAnnotation),
		Entry("SharedPolicyGroup", sharedPolicyGroup, core.DriftDetectionAnnotation),
		Entry("AMSecurityDomain", amDomain, core.DriftDetectionAnnotation),
	)

	It("ignores an unrelated annotation", func() {
		Expect(p.Update(event.UpdateEvent{ObjectOld: apiV4("other", ""), ObjectNew: apiV4("other", "x")})).To(BeFalse())
	})
})

var _ = DescribeTable("k8s.HasTrueAnnotation",
	func(value string, expected bool) {
		Expect(k8s.HasTrueAnnotation(apiV4(core.IgnoreGroupsAnnotation, value), core.IgnoreGroupsAnnotation)).To(Equal(expected))
	},
	Entry("true", "true", true),
	Entry("false", "false", false),
	Entry("absent", "", false),
	Entry("not a boolean", "yes", false),
)
