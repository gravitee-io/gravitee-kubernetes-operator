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
