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

package webhook

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"slices"
)

// RequireClientCert returns a TLS option accepting only callers that present a certificate signed by
// the CA in caFile and, when commonNames is not empty, issued to one of them.
func RequireClientCert(caFile string, commonNames []string) (func(*tls.Config), error) {
	ca, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read the webhook client CA: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		return nil, fmt.Errorf("no PEM certificate found in the webhook client CA file [%s]", caFile)
	}

	return func(config *tls.Config) {
		config.ClientAuth = tls.RequireAndVerifyClientCert
		config.ClientCAs = pool
		if len(commonNames) == 0 {
			return
		}
		config.VerifyConnection = func(state tls.ConnectionState) error {
			name := state.PeerCertificates[0].Subject.CommonName
			if !slices.Contains(commonNames, name) {
				return fmt.Errorf("webhook client certificate common name [%s] is not allowed", name)
			}
			return nil
		}
	}, nil
}
