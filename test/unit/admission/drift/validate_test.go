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

package drift

import (
	"context"
	"errors"
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admdrift "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/drift"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("Drift detection when the previous version does not resolve", func() {
	validate := func(failure error) *gerrors.AdmissionErrors {
		app := func(name string) *v1alpha1.Application {
			return &v1alpha1.Application{ObjectMeta: metav1.ObjectMeta{
				Name: name, Annotations: map[string]string{"gravitee.io/drift-detection": "true"},
			}}
		}
		return admdrift.ValidateDriftWithContext(context.Background(), app("old"), app("new"),
			func(context.Context) (*apim.APIM, error) { return nil, errors.New("the context is not needed") },
			func(_ context.Context, obj *v1alpha1.Application) error {
				if obj.Name == "old" {
					return failure
				}
				return nil
			}, nil, nil)
	}

	It("skips it with a warning for a reference to another namespace, denied since", func() {
		errs := validate(gerrors.NewResolveRefError(
			fmt.Errorf("Secret [platform/cert] %w [default]", dynamic.ErrRefInOtherNamespace)))

		Expect(errs.Severe).To(BeEmpty())
		Expect(errs.Warning).To(ConsistOf(HaveField("Message",
			ContainSubstring("drift detection skipped, the previous version no longer resolves"))))
	})

	It("skips it with a warning for a template form no longer supported", func() {
		old := &v1alpha1.Application{Spec: v1alpha1.ApplicationSpec{}}
		old.Spec.Application.Name = "[[ printf `%s` `name` ]]"

		errs := validate(template.Compile(context.Background(), old, false))

		Expect(errs.Severe).To(BeEmpty())
		Expect(errs.Warning).To(ConsistOf(HaveField("Message", And(
			ContainSubstring("drift detection skipped, the previous version no longer resolves"),
			ContainSubstring("is not supported")))))
	})

	It("refuses the update for any other failure", func() {
		errs := validate(errors.New("the API server did not answer in time"))

		Expect(errs.Warning).To(BeEmpty())
		Expect(errs.Severe).To(ConsistOf(HaveField("Message",
			ContainSubstring("could not resolve references for 'old' CRD"))))
	})
})
