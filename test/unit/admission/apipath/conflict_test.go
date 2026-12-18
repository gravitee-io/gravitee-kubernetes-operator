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

package apipath_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/api/base"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

const conflictMessage = "invalid API context path [%s]. API [%s] is already defined with the same path"

var _ = Describe("ValidateNoConflictingPath", func() {
	ctx := context.Background()

	ownedByHTTPRoute := func(meta *metav1.ObjectMeta) {
		meta.OwnerReferences = []metav1.OwnerReference{{
			APIVersion: k8s.GwAPIv1APIVersion,
			Kind:       k8s.GwAPIv1HTTPRouteKind,
			Name:       "route",
			UID:        "route-uid",
		}}
	}

	It("reports an ApiDefinition of the namespace holding the path", func() {
		cluster(v2API("ns", "existing", virtualHost("", "/a")))

		err := base.ValidateNoConflictingPath(ctx, v4API("ns", "api", httpListener(listenerPath("", "/a"))))

		Expect(err).To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/existing")))
	})

	It("reports an ApiV4Definition of the namespace holding the path", func() {
		cluster(v4API("ns", "existing", httpListener(listenerPath("", "/a"))))

		err := base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/a")))

		Expect(err).To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/existing")))
	})

	It("compares cleaned paths and reports the existing path as written", func() {
		cluster(
			v2API("ns", "slash", virtualHost("", "/a")),
			v4API("ns", "double", httpListener(listenerPath("", "/b//c"))),
		)

		Expect(base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/a/")))).
			To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/slash")))
		Expect(base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/b/c")))).
			To(Equal(errors.NewSeveref(conflictMessage, "/b//c", "ns/double")))
	})

	It("does not report a path with a host against the same path without one", func() {
		cluster(v2API("ns", "existing", virtualHost("", "/a")))

		api := v4API("ns", "api", httpListener(listenerPath("api.example.com", "/a")))

		Expect(base.ValidateNoConflictingPath(ctx, api)).To(BeNil())
	})

	It("does not report the API itself", func() {
		stored := v4API("ns", "api", httpListener(listenerPath("", "/a")))
		cluster(stored)

		updated := v4API("ns", "api", httpListener(listenerPath("", "/a"), listenerPath("", "/b")))

		Expect(base.ValidateNoConflictingPath(ctx, updated)).To(BeNil())
	})

	It("checks the API's namespace only by default", func() {
		cluster(v2API("other", "existing", virtualHost("", "/a")))

		Expect(base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/a")))).To(BeNil())
	})

	It("checks every namespace when the cluster-wide check is on", func() {
		previous := env.Config.CheckApiContextPathConflictInCluster
		env.Config.CheckApiContextPathConflictInCluster = true
		DeferCleanup(func() { env.Config.CheckApiContextPathConflictInCluster = previous })

		cluster(
			v2API("team", "existing", virtualHost("", "/a")),
			v2API("team-a", "existing", virtualHost("", "/a")),
		)

		// "team-a/existing" sorts before "team/existing": '-' is before '/'
		Expect(base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/a")))).
			To(Equal(errors.NewSeveref(conflictMessage, "/a", "team-a/existing")))
	})

	It("reports an API of the same name in another namespace when the cluster-wide check is on", func() {
		previous := env.Config.CheckApiContextPathConflictInCluster
		env.Config.CheckApiContextPathConflictInCluster = true
		DeferCleanup(func() { env.Config.CheckApiContextPathConflictInCluster = previous })

		cluster(v4API("other", "api", httpListener(listenerPath("", "/a"))))

		Expect(base.ValidateNoConflictingPath(ctx, v4API("ns", "api", httpListener(listenerPath("", "/a"))))).
			To(Equal(errors.NewSeveref(conflictMessage, "/a", "other/api")))
	})

	It("skips an API owned by an HTTPRoute", func() {
		cluster(v2API("ns", "existing", virtualHost("", "/a")))

		api := v4API("ns", "api", httpListener(listenerPath("", "/a")))
		ownedByHTTPRoute(&api.ObjectMeta)

		Expect(base.ValidateNoConflictingPath(ctx, api)).To(BeNil())
	})

	It("reports an existing API owned by an HTTPRoute", func() {
		existing := v4API("ns", "existing", httpListener(listenerPath("", "/a")))
		ownedByHTTPRoute(&existing.ObjectMeta)
		cluster(existing)

		err := base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/a")))

		Expect(err).To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/existing")))
	})

	When("the API merges the HTTPRoutes of a Gateway", func() {
		merged := func(name, gatewayOwner string) *v1alpha1.ApiV4Definition {
			api := v4API("ns", name, httpListener(listenerPath("", "/a")))
			api.Labels = map[string]string{"managed-by": "gravitee.io", "gateway-owner": gatewayOwner}
			return api
		}

		It("skips the merged API of the same Gateway, which it replaces", func() {
			cluster(merged("gw-route-gw-before", "gw"))

			Expect(base.ValidateNoConflictingPath(ctx, merged("gw-route-gw-after", "gw"))).To(BeNil())
		})

		It("reports the merged API of another Gateway", func() {
			cluster(merged("gw-route-other-gw-before", "other-gw"))

			Expect(base.ValidateNoConflictingPath(ctx, merged("gw-route-gw-after", "gw"))).
				To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/gw-route-other-gw-before")))
		})

		It("reports the merged API to a copy of it under another name", func() {
			cluster(merged("gw-route-gw-before", "gw"))

			Expect(base.ValidateNoConflictingPath(ctx, merged("copy", "gw"))).
				To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/gw-route-gw-before")))
		})

		It("reports a copy of the merged API under another name", func() {
			cluster(merged("copy", "gw"))

			Expect(base.ValidateNoConflictingPath(ctx, merged("gw-route-gw-after", "gw"))).
				To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/copy")))
		})

		It("reports the merged API to one that only carries its gateway-owner label", func() {
			cluster(merged("gw-route-gw-before", "gw"))
			api := merged("gw-route-gw-after", "gw")
			delete(api.Labels, "managed-by")

			Expect(base.ValidateNoConflictingPath(ctx, api)).
				To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/gw-route-gw-before")))
		})

		It("reports any other API, after the one it replaces", func() {
			cluster(merged("gw-route-gw-before", "gw"), v4API("ns", "existing", httpListener(listenerPath("", "/a"))))

			Expect(base.ValidateNoConflictingPath(ctx, merged("gw-route-gw-after", "gw"))).
				To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/existing")))
		})
	})

	It("reports the first ApiDefinition by namespace and name, before any ApiV4Definition", func() {
		cluster(
			v4API("ns", "a-v4", httpListener(listenerPath("", "/a"))),
			v2API("ns", "c-v2", virtualHost("", "/a")),
			v2API("ns", "b-v2", virtualHost("", "/a")),
		)

		err := base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/a")))

		Expect(err).To(Equal(errors.NewSeveref(conflictMessage, "/a", "ns/b-v2")))
	})

	It("reports the first conflicting path of the API", func() {
		cluster(
			v2API("ns", "first", virtualHost("", "/b")),
			v2API("ns", "second", virtualHost("", "/a")),
		)

		api := v4API("ns", "api", httpListener(listenerPath("", "/b"), listenerPath("", "/a")))

		Expect(base.ValidateNoConflictingPath(ctx, api)).
			To(Equal(errors.NewSeveref(conflictMessage, "/b", "ns/first")))
	})

	It("refuses a path that is not a valid URL", func() {
		cluster()

		err := base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/a%zz")))

		Expect(err).To(Equal(errors.NewSevere("path [/a%zz] is invalid")))
	})

	When("the cache trails the API server", func() {
		incoming := func() *v1alpha1.ApiDefinition { return v2API("ns", "api", virtualHost("", "/v1")) }

		It("admits a path the other API has left", func() {
			cluster(v4API("ns", "existing", httpListener(listenerPath("", "/v1"))))
			stored(v4API("ns", "existing", httpListener(listenerPath("", "/v2"))))

			Expect(base.ValidateNoConflictingPath(ctx, incoming())).To(BeNil())
		})

		It("admits the path of a deleted API", func() {
			cluster(v2API("ns", "existing", virtualHost("", "/v1")))
			stored()

			Expect(base.ValidateNoConflictingPath(ctx, incoming())).To(BeNil())
		})

		It("reports the next API still holding the path", func() {
			cluster(
				v2API("ns", "a-moved", virtualHost("", "/v1")),
				v2API("ns", "b-holds", virtualHost("", "/v1")),
			)
			stored(
				v2API("ns", "a-moved", virtualHost("", "/v2")),
				v2API("ns", "b-holds", virtualHost("", "/v1")),
			)

			Expect(base.ValidateNoConflictingPath(ctx, incoming())).
				To(Equal(errors.NewSeveref(conflictMessage, "/v1", "ns/b-holds")))
		})

		It("refuses the API when the conflict cannot be checked", func() {
			cluster(v2API("ns", "existing", virtualHost("", "/v1")))
			server.fail()

			err := base.ValidateNoConflictingPath(ctx, incoming())

			Expect(err).ToNot(BeNil())
			Expect(err.Severity).To(Equal(errors.Severe))
			Expect(err.Error()).To(ContainSubstring("cannot check context path [/v1] against API [ns/existing]"))
		})
	})

	It("reads the API server once per conflict, and not at all without one", func() {
		cluster(
			v2API("ns", "existing", virtualHost("", "/a")),
			v2API("ns", "unrelated", virtualHost("", "/b")),
		)

		Expect(base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/c")))).To(BeNil())
		Expect(server.readPaths()).To(BeEmpty())

		Expect(base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/a")))).ToNot(BeNil())
		Expect(server.readPaths()).To(ConsistOf("/apis/gravitee.io/v1alpha1/namespaces/ns/apidefinitions/existing"))
	})

	It("returns a severe error when the index is missing", func() {
		k8s.RegisterClient(fake.NewClientBuilder().
			WithScheme(newScheme()).
			WithObjects(v2API("ns", "existing", virtualHost("", "/a"))).
			Build())

		err := base.ValidateNoConflictingPath(ctx, v2API("ns", "api", virtualHost("", "/a")))

		Expect(err).ToNot(BeNil())
		Expect(err.Severity).To(Equal(errors.Severe))
	})
})
