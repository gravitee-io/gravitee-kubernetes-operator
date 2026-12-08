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

package webhook_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"time"

	wk "github.com/gravitee-io/gravitee-kubernetes-operator/internal/webhook"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type authority struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func newAuthority() authority {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	Expect(err).NotTo(HaveOccurred())
	cert, err := x509.ParseCertificate(der)
	Expect(err).NotTo(HaveOccurred())
	return authority{cert: cert, key: key}
}

func (a authority) pem() []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: a.cert.Raw})
}

func (a authority) issue(commonName string) tls.Certificate {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	template := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, a.cert, &key.PublicKey, a.key)
	Expect(err).NotTo(HaveOccurred())
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func writeFile(content []byte) string {
	path := filepath.Join(GinkgoT().TempDir(), "ca.crt")
	Expect(os.WriteFile(path, content, 0o600)).To(Succeed())
	return path
}

func call(server *httptest.Server, certs ...tls.Certificate) error {
	cli := server.Client()
	transport := cli.Transport.(*http.Transport).Clone()
	transport.TLSClientConfig.Certificates = certs
	cli.Transport = transport
	response, err := cli.Get(server.URL)
	if err != nil {
		return err
	}
	return response.Body.Close()
}

var _ = Describe("Requiring a client certificate on the webhook server", func() {
	var trusted, other authority

	BeforeEach(func() {
		trusted, other = newAuthority(), newAuthority()
	})

	start := func(commonNames ...string) *httptest.Server {
		requireClientCert, err := wk.RequireClientCert(writeFile(trusted.pem()), commonNames)
		Expect(err).NotTo(HaveOccurred())
		server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		server.TLS = &tls.Config{}
		requireClientCert(server.TLS)
		server.StartTLS()
		DeferCleanup(server.Close)
		return server
	}

	It("accepts a certificate signed by the CA with an allowed common name", func() {
		Expect(call(start("kube-apiserver"), trusted.issue("kube-apiserver"))).To(Succeed())
	})

	It("accepts any certificate signed by the CA when no common name is set", func() {
		Expect(call(start(), trusted.issue("anyone"))).To(Succeed())
	})

	It("refuses a caller without a certificate", func() {
		Expect(call(start("kube-apiserver"))).NotTo(Succeed())
	})

	It("refuses a certificate signed by another CA", func() {
		Expect(call(start("kube-apiserver"), other.issue("kube-apiserver"))).NotTo(Succeed())
	})

	It("refuses a certificate with another common name", func() {
		Expect(call(start("kube-apiserver"), trusted.issue("someone-else"))).NotTo(Succeed())
	})

	It("fails when the CA file cannot be read", func() {
		_, err := wk.RequireClientCert(filepath.Join(GinkgoT().TempDir(), "missing.crt"), nil)
		Expect(err).To(HaveOccurred())
	})

	It("fails when the CA file holds no certificate", func() {
		_, err := wk.RequireClientCert(writeFile([]byte("not a certificate")), nil)
		Expect(err).To(HaveOccurred())
	})
})
