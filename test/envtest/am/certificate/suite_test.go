// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package amcertificate

import (
	"context"
	"testing"
	"time"

	amsdk "github.com/gravitee-io/gravitee-automation-sdk/am-sdk/v2/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	internal "github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/certificate"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"

	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/envtest"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/am"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"

	"github.com/onsi/gomega/gexec"
	"k8s.io/client-go/rest"
	k8sEnvtest "sigs.k8s.io/controller-runtime/pkg/envtest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	mockServer *am.MockServer
	testEnv    *k8sEnvtest.Environment
)

func TestResources(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "AM Certificate Suite")
}

var _ = SynchronizedBeforeSuite(func() {
	// NOSONAR mandatory noop
}, func() {
	var cfg *rest.Config
	testEnv, cfg = envtest.Start()
	manager.UseConfig(cfg)
	mockServer = am.Start(false)
})

var _ = SynchronizedAfterSuite(func() {
	By("Tearing down the test environment")
	if mockServer != nil {
		mockServer.Stop()
	}
	manager.Stop()
	if testEnv != nil {
		envtest.Stop(testEnv)
	}
	gexec.KillAndWait(5 * time.Second)
}, func() {
	// NOSONAR mandatory noop
})

// remoteCertificate fetches the certificate from the mock AM, under its domain.
func remoteCertificate(ctx context.Context, cert *v1alpha1.AMCertificate) (int, *amsdk.Certificate) {
	dto, err := internal.ToCertificateDTO(cert)
	Expect(err).ToNot(HaveOccurred())
	resp, err := am.NewSDKClient().GetCertificateWithResponse(ctx, dto.DomainKey, dto.Key)
	Expect(err).ToNot(HaveOccurred())
	return resp.StatusCode(), resp.JSON200
}

// fixtures builds an AMContext, a domain and a certificate with an inline keystore under it, applied by the caller.
func fixtures() *fixture.Objects {
	return fixture.Builder().
		AddSecret(constants.AMContextSecretFile).
		WithAMContext(constants.AMContextFile).
		WithAMSecurityDomain(constants.AMSecurityDomainBasicFile).
		WithAMCertificate(constants.AMCertificateInlineFile).
		Build()
}

// secretFixtures builds the same objects with a certificate taking its keystore and passwords from a Secret.
// Drift detection is off on it: with drift on, a secret template is refused (see "Secret templates with drift").
func secretFixtures() *fixture.Objects {
	fixtures := fixture.Builder().
		AddSecret(constants.AMContextSecretFile).
		AddSecret(constants.AMCertificateKeystoreFile).
		WithAMContext(constants.AMContextFile).
		WithAMSecurityDomain(constants.AMSecurityDomainBasicFile).
		WithAMCertificate(constants.AMCertificateSecretFile).
		Build()
	fixtures.AMCertificate.SetAnnotations(map[string]string{core.DriftDetectionAnnotation: "false"})
	return fixtures
}
