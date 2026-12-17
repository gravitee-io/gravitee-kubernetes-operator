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


package am_test

import (
	"github.com/gravitee-io/gravitee-automation-sdk/common/pkg/unstructured"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	amsdk "github.com/gravitee-io/gravitee-automation-sdk/am-sdk/v2/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/certificate"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/clientsecret"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/identityprovider"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/reporter"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am/securitydomain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// compareSinceLastWrite compares as admission does: AM's answer at the last write, the resource's spec and AM's
// current one.
func compareSinceLastWrite[D any](
	specs func(stored, newer, remote D, namespace string) (any, any, any), keys []plain.ListKey, stored, newer, remote D,
) plain.Report {
	GinkgoHelper()
	s, n, r := specs(stored, newer, remote, "default")
	report, err := plain.Compare(s, n, r, keys...)
	Expect(err).ToNot(HaveOccurred())
	return report
}

var _ = Describe("AMSecurityDomain DriftSpecs", func() {
	domain := func(change func(*amsdk.Domain)) amsdk.Domain {
		d := amsdk.Domain{Key: "default-cs", Name: "cs", Description: new("before")}
		change(&d)
		return d
	}
	described := func(description string, change func(*amsdk.Domain)) amsdk.Domain {
		return domain(func(d *amsdk.Domain) {
			change(d)
			d.Description = new(description)
		})
	}
	compare := func(stored, newer, remote amsdk.Domain) plain.Report {
		GinkgoHelper()
		return compareSinceLastWrite(securitydomain.DriftSpecs, securitydomain.DriftKeys, stored, newer, remote)
	}
	noChange := func(*amsdk.Domain) {}
	tags := func(tags ...string) func(*amsdk.Domain) {
		return func(d *amsdk.Domain) { d.Tags = tags }
	}
	methods := func(methods ...string) func(*amsdk.Domain) {
		return func(d *amsdk.Domain) { d.CorsSettings = &amsdk.CorsSettings{AllowedMethods: methods} }
	}
	algorithms := func(algorithms ...string) func(*amsdk.Domain) {
		return func(d *amsdk.Domain) {
			d.Oidc = &amsdk.AutomationOidcSettings{
				WorkloadIdentitySettings: &amsdk.SpiffeDomainSettings{DefaultAllowedAlgorithms: algorithms},
			}
		}
	}

	It("admits tags and CORS methods AM answers in another order, with a console change elsewhere", func() {
		stored := domain(func(d *amsdk.Domain) { tags("a", "b")(d); methods("GET", "PUT")(d) })
		remote := described("console", func(d *amsdk.Domain) { tags("b", "a")(d); methods("PUT", "GET")(d) })

		Expect(compare(stored, described("console", func(d *amsdk.Domain) {
			tags("a", "b")(d)
			methods("GET", "PUT")(d)
		}), remote).Drifted()).To(BeFalse())
	})

	It("refuses a tag added in the console to a domain that leaves tags out", func() {
		report := compare(domain(noChange), described("after", noChange), domain(tags("eu-gw")))

		Expect(report.String()).To(ContainSubstring("eu-gw"))
	})

	It("admits a domain that leaves tags out when AM holds none", func() {
		Expect(compare(domain(tags()), described("after", noChange), described("console", tags())).String()).
			ToNot(ContainSubstring("tags"))
	})

	It("refuses a CORS method the console removed that the resource still lists", func() {
		stored := domain(methods("GET", "PUT"))

		Expect(compare(stored, stored, domain(methods("GET"))).Drifted()).To(BeTrue())
	})

	It("admits a domain that copies the CORS method the console removed", func() {
		Expect(compare(domain(methods("GET", "PUT")), domain(methods("GET")), domain(methods("GET"))).Drifted()).
			To(BeFalse())
	})

	It("admits a default allowed algorithm AM added to the ones the resource declares", func() {
		Expect(compare(domain(algorithms("RS256")), domain(algorithms("RS256")), domain(algorithms("RS256", "ES256"))).
			Drifted()).To(BeFalse())
	})

	It("refuses a declared default allowed algorithm the console removed", func() {
		stored := domain(algorithms("RS256", "ES256"))

		Expect(compare(stored, stored, domain(algorithms("RS256"))).String()).To(ContainSubstring("defaultAllowedAlgorithms"))
	})

	It("pairs virtual hosts by host and path", func() {
		vhost := func(host string) amsdk.VirtualHost {
			return amsdk.VirtualHost{Host: new(host), Path: new("/"), OverrideEntrypoint: new(false)}
		}
		stored := domain(func(d *amsdk.Domain) { d.Vhosts = []amsdk.VirtualHost{vhost("a"), vhost("b")} })
		remote := domain(func(d *amsdk.Domain) {
			d.Vhosts = []amsdk.VirtualHost{vhost("b"), vhost("a")}
			d.Vhosts[0].OverrideEntrypoint = new(true)
		})

		Expect(compare(stored, stored, remote).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-vhosts[b:/].overrideEntrypoint: false\n+vhosts[b:/].overrideEntrypoint: true\n"))
	})

	It("refuses a field the resource sets that the console changed", func() {
		Expect(compare(domain(noChange), described("mine", noChange), described("console", noChange)).String()).
			To(Equal("--- GKO\n+++ Remote\n@@\n-description: mine\n+description: console\n"))
	})
})

var _ = Describe("AMApplication DriftSpecs", func() {
	app := func(change func(*amsdk.Application)) application.Application {
		a := amsdk.Application{Key: "default-app", Name: "App", Settings: &amsdk.AutomationApplicationSettings{
			Oauth: &amsdk.AutomationApplicationOAuthSettings{
				LightweightJwtSettings: &amsdk.ApplicationLightweightJwtSettings{
					AllowedAccessTokenClaims: []string{"aud", "sub"},
				},
			},
		}}
		change(&a)
		return application.Application{Application: a, DomainKey: "default-domain"}
	}
	compare := func(stored, newer, remote application.Application) plain.Report {
		GinkgoHelper()
		return compareSinceLastWrite(application.DriftSpecs, application.DriftKeys, stored, newer, remote)
	}
	idps := func(idps ...amsdk.ApplicationIdentityProvider) func(*amsdk.Application) {
		return func(a *amsdk.Application) { a.IdentityProviders = idps }
	}
	idp := func(identity string, priority int32) amsdk.ApplicationIdentityProvider {
		return amsdk.ApplicationIdentityProvider{Identity: identity, Priority: new(priority)}
	}

	It("admits lightweight JWT claims AM answers in another order, with a console change elsewhere", func() {
		remote := app(func(a *amsdk.Application) {
			a.Name = "Renamed"
			a.Settings.Oauth.LightweightJwtSettings.AllowedAccessTokenClaims = []string{"sub", "aud"}
		})

		Expect(compare(app(func(*amsdk.Application) {}), app(func(a *amsdk.Application) { a.Name = "Renamed" }), remote).
			Drifted()).To(BeFalse())
	})

	It("refuses a lightweight JWT claim added in the console", func() {
		stored := app(func(*amsdk.Application) {})
		remote := app(func(a *amsdk.Application) {
			jwt := a.Settings.Oauth.LightweightJwtSettings
			jwt.AllowedAccessTokenClaims = append(jwt.AllowedAccessTokenClaims, "email")
		})

		Expect(compare(stored, stored, remote).String()).To(ContainSubstring("allowedAccessTokenClaims"))
	})

	It("pairs identity providers by identity: AM orders them by priority", func() {
		stored := app(idps(idp("b", 2), idp("a", 1)))
		remote := app(idps(idp("a", 1), idp("b", 5)))

		Expect(compare(stored, stored, remote).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-identityProviders[b].priority: 2\n+identityProviders[b].priority: 5\n"))
	})

	It("admits OAuth settings AM computed and the console changed, when the resource leaves them out", func() {
		stored := app(func(a *amsdk.Application) { a.Settings.Oauth.GrantTypes = []string{"authorization_code"} })
		remote := app(func(a *amsdk.Application) { a.Settings.Oauth.GrantTypes = []string{"client_credentials"} })

		Expect(compare(stored, app(func(*amsdk.Application) {}), remote).Drifted()).To(BeFalse())
	})

	It("refuses declared OAuth settings the console changed", func() {
		stored := app(func(a *amsdk.Application) { a.Settings.Oauth.GrantTypes = []string{"authorization_code"} })
		remote := app(func(a *amsdk.Application) { a.Settings.Oauth.GrantTypes = []string{"client_credentials"} })

		Expect(compare(stored, stored, remote).String()).To(ContainSubstring("grantTypes"))
	})
})

// withConfiguration is the given plugin configuration as AM carries it, a JSON string.
func withConfiguration(configuration map[string]any) *unstructured.Stringified {
	return unstructured.StringifiedFrom(configuration)
}

var _ = Describe("Plugin configuration DriftSpecs", func() {
	users := func(email, password string) *unstructured.Stringified {
		return withConfiguration(map[string]any{"users": []any{map[string]any{
			"username": "jdoe", "email": email, "password": password,
		}}})
	}
	idp := func(configuration *unstructured.Stringified) identityprovider.IdentityProvider {
		return identityprovider.IdentityProvider{IdentityProvider: amsdk.IdentityProvider{
			Key: "default-users", Name: new("Users"), Configuration: configuration,
		}}
	}
	compare := func(stored, newer, remote identityprovider.IdentityProvider) plain.Report {
		GinkgoHelper()
		return compareSinceLastWrite(identityprovider.DriftSpecs, nil, stored, newer, remote)
	}
	masked := "********"

	It("compares the configuration field by field, never showing a password AM masks", func() {
		stored := idp(users("john@example.com", masked))

		report := compare(stored, idp(users("john@example.com", "s3cr3t")), idp(users("jane@example.com", masked)))

		Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-configuration.users[0].email: john@example.com\n+configuration.users[0].email: jane@example.com\n"))
	})

	It("admits a resource that copies the console change, its password AM masks", func() {
		stored := idp(users("john@example.com", masked))

		Expect(compare(stored, idp(users("jane@example.com", "s3cr3t")), idp(users("jane@example.com", masked))).
			Drifted()).To(BeFalse())
	})

	It("takes the resource's value for the one AM masks in a user the console added", func() {
		stored := idp(withConfiguration(map[string]any{"users": []any{}}))
		remote := idp(users("jane@example.com", masked))

		report := compare(stored, idp(users("jane@example.com", "s3cr3t")), remote)

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("refuses an object the resource sets where AM answers a masked value", func() {
		stored := idp(withConfiguration(map[string]any{"password": masked, "host": "a"}))
		remote := idp(withConfiguration(map[string]any{"password": masked, "host": "b"}))
		newer := idp(withConfiguration(map[string]any{"password": map[string]any{"value": "x"}, "host": "b"}))

		Expect(compare(stored, newer, remote).Drifted()).To(BeFalse(), "only the path the console changed is compared")
		Expect(compare(idp(withConfiguration(map[string]any{"host": "a"})), newer, remote).String()).
			To(ContainSubstring("configuration.password"))
	})

	It("matches an empty domain whitelist with AM leaving it out", func() {
		stored := idp(nil)
		stored.DomainWhitelist = []string{"example.com"}
		remote := idp(nil)
		newer := idp(nil)
		newer.DomainWhitelist = []string{}

		Expect(compare(stored, newer, remote).Drifted()).To(BeFalse())
		Expect(compare(stored, stored, remote).String()).To(ContainSubstring("domainWhitelist"))
	})

	It("compares a certificate configuration the same way", func() {
		cert := func(alias string) certificate.Certificate {
			return certificate.Certificate{Certificate: amsdk.Certificate{Key: "default-signing",
				Configuration: withConfiguration(map[string]any{"alias": alias, "storepass": masked})}}
		}
		newer := cert("signing")
		newer.Configuration = withConfiguration(map[string]any{"alias": "signing", "storepass": "changeme"})

		report := compareSinceLastWrite(certificate.DriftSpecs, nil, cert("signing"), newer, cert("console"))

		Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-configuration.alias: signing\n+configuration.alias: console\n"))
	})
})

var _ = Describe("AMReporter DriftSpecs", func() {
	withEvents := func(events ...string) reporter.Reporter {
		return reporter.Reporter{Reporter: amsdk.Reporter{Key: "default-audit", AttributeMappingEventTypes: events}}
	}
	mapping := func(name, expression string) amsdk.ReporterAttributeMapping {
		return amsdk.ReporterAttributeMapping{ExportedName: new(name), Expression: new(expression)}
	}

	It("admits event types AM collapsed and reordered, with a console change elsewhere", func() {
		stored := withEvents("USER_LOGOUT", "USER_LOGIN")
		remote := withEvents("USER_LOGIN", "USER_LOGOUT")
		remote.Enabled = new(false)

		report := compareSinceLastWrite(reporter.DriftSpecs, reporter.DriftKeys,
			stored, withEvents("USER_LOGOUT", "USER_LOGIN", "USER_LOGIN"), remote)

		Expect(report.Drifted()).To(BeFalse())
	})

	It("refuses an event type added in the console", func() {
		stored := withEvents("USER_LOGIN")

		report := compareSinceLastWrite(reporter.DriftSpecs, reporter.DriftKeys,
			stored, stored, withEvents("USER_LOGIN", "USER_LOGOUT"))

		Expect(report.String()).To(ContainSubstring("attributeMappingEventTypes"))
	})

	It("pairs attribute mappings by exported name", func() {
		stored := withEvents()
		stored.AttributeMappings = []amsdk.ReporterAttributeMapping{mapping("a", "x"), mapping("b", "y")}
		remote := withEvents()
		remote.AttributeMappings = []amsdk.ReporterAttributeMapping{mapping("b", "z"), mapping("a", "x")}

		report := compareSinceLastWrite(reporter.DriftSpecs, reporter.DriftKeys, stored, stored, remote)

		Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-attributeMappings[b].expression: \"y\"\n+attributeMappings[b].expression: z\n"))
	})
})

var _ = Describe("AMClientSecret DriftSpecs", func() {
	It("never compares nor shows the secret's value, which AM never answers", func() {
		answer := clientsecret.ClientSecret{ClientSecret: amsdk.ClientSecret{Key: "default-ci"}}
		newer := clientsecret.ClientSecret{ClientSecret: amsdk.ClientSecret{Key: "default-ci", Value: new("s3cr3t")}}

		_, n, _ := clientsecret.DriftSpecs(answer, newer, answer, "default")

		Expect(n).To(Equal(map[string]any{"key": "default-ci"}))
	})
})
