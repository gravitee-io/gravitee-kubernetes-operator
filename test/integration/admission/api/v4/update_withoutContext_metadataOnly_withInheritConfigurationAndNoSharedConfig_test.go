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

package v4

import (
	"context"

	apiV4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Validate update", labels.WithoutContext, func() {
	ctx := context.Background()
	admissionCtrl := v4.NewAdmissionCtrl()

	// An API stored before the webhook refused an endpoint inheriting a missing shared configuration.
	storedBeforeTheCheck := func() *v1alpha1.ApiV4Definition {
		fixtures := fixture.
			Builder().
			WithAPIv4(constants.ApiV4).
			Build()

		group := apiV4.NewHttpEndpointGroup("default-group")
		endpoint := apiV4.NewHttpEndpoint("default")
		endpoint.Inherit = true
		group.Endpoints = []*apiV4.Endpoint{endpoint}
		fixtures.APIv4.Spec.EndpointGroups = []*apiV4.EndpointGroup{group}
		return fixtures.APIv4
	}

	It("should admit the finalizer and spec hash saves of an API that a newer check refuses", func() {
		oldAPI := storedBeforeTheCheck()
		newAPI := oldAPI.DeepCopy()
		newAPI.Finalizers = append(newAPI.Finalizers, core.ApiDefinitionFinalizer)
		newAPI.Annotations = map[string]string{core.LastSpecHashAnnotation: hash.Calculate(&newAPI.Spec)}

		_, err := admissionCtrl.ValidateUpdate(ctx, oldAPI, newAPI)

		Expect(err).ToNot(HaveOccurred())
	})

	It("should still refuse a description change of that API", func() {
		oldAPI := storedBeforeTheCheck()
		newAPI := oldAPI.DeepCopy()
		description := "changed"
		newAPI.Spec.Description = &description

		_, err := admissionCtrl.ValidateUpdate(ctx, oldAPI, newAPI)

		Expect(err).To(Equal(
			errors.NewSeveref(
				"Endpoint [%s] in EndpointGroup [%s] of API [%s] has inheritConfiguration set to true "+
					"but the EndpointGroup does not define a sharedConfiguration to inherit from",
				"default", "default-group", oldAPI.Name,
			),
		))
	})
})
