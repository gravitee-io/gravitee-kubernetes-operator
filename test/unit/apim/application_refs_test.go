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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimapp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/application"
)

var _ = Describe("Application ResolveRefs", func() {
	withCertificateFromMissingSecret := func() *v1alpha1.Application {
		app := newApplication("", "", true)
		app.Spec.Settings = &application.Setting{
			TLS: &application.TLSSettings{
				ClientCertificates: []application.ClientCertificate{
					{Ref: &application.CertificateRef{Name: "deleted-cert"}},
				},
			},
		}
		return app
	}

	BeforeEach(func() {
		registerGraviteeK8s()
	})

	It("refuses an application whose certificate Secret is missing", func() {
		app := withCertificateFromMissingSecret()

		Expect(apimapp.ResolveRefs(context.Background(), app, app.Namespace)).To(HaveOccurred())
	})

	It("lets a deleted application go without its certificate Secret, so the delete still reaches APIM", func() {
		app := withCertificateFromMissingSecret()
		now := metav1.Now()
		app.DeletionTimestamp = &now

		Expect(apimapp.ResolveRefs(context.Background(), app, app.Namespace)).To(Succeed())
	})
})
