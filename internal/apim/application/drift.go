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

package application

import (
	"slices"
	"strings"
	"time"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// DriftKeys pairs members by identity, metadata and client certificates by name, so that a change in APIM is compared
// with the same item of the resource whatever their positions: APIM answers members in no set order.
var DriftKeys = []plain.ListKey{
	{Path: "members", Key: plain.Fields("source", "sourceId")},
	{Path: "metadata", Key: plain.Fields("name")},
	{Path: "settings.tls.clientCertificates", Key: plain.Fields("name")},
}

// DriftSpec is what drift compares: the application and, on the resource's, the lists it sets to nothing.
type DriftSpec struct {
	sdk.Application
	emptyLists []string
}

// EmptyLists names the lists the resource sets to nothing, which its JSON leaves out.
func (s DriftSpec) EmptyLists() []string {
	return s.emptyLists
}

// DriftSpecs returns the specs drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. That answer holds APIM's rewrites, so nothing normalises APIM's form; the rules
// left say what not to compare:
//   - groups that neither the stored answer nor APIM holds are left out: APIM drops those it does not know at the
//     write, while one the console removed since is still in the stored answer. Members need no such rule: paired by
//     identity, a member APIM dropped (unknown, or the primary owner) is on no path APIM changed;
//   - members and groups are compared even when the resource leaves them out or sets none: APIM's write replaces
//     them whole, so one added in the console since is drift;
//   - groups are compared without the namespace prefix; groups and grant types as sets;
//   - client certificates are compared only while active: APIM answers no certificate before its start or after its
//     end, so one enters and leaves APIM's answer with time, not with the console. One that became active since the
//     last write is in APIM's form only, so their dates are compared as instants and their contents trimmed.
//
// Lists of objects pair by identity through DriftKeys.
func DriftSpecs(stored, newer, remote DTO, namespace string) (DriftSpec, DriftSpec, DriftSpec) {
	s, n, r := comparedSpec(stored.Application), comparedSpec(newer.Application), comparedSpec(remote.Application)

	s.Groups, n.Groups, r.Groups = withoutNamespace(s.Groups, namespace), withoutNamespace(n.Groups, namespace),
		withoutNamespace(r.Groups, namespace)
	n.Groups = keepKnown(n.Groups, slices.Concat(s.Groups, r.Groups))
	newSpec := DriftSpec{Application: n}
	if len(n.Members) == 0 {
		newSpec.emptyLists = append(newSpec.emptyLists, "members")
	}
	if len(n.Groups) == 0 {
		newSpec.emptyLists = append(newSpec.emptyLists, "groups")
	}
	return DriftSpec{Application: s}, newSpec, DriftSpec{Application: r}
}

// comparedSpec returns a copy of spec with its grant types sorted and only its active client certificates. The
// settings are new: spec's are shared with the DTO.
func comparedSpec(spec sdk.Application) sdk.Application {
	if spec.Settings == nil {
		return spec
	}
	settings := *spec.Settings
	if settings.Oauth != nil {
		oauth := *settings.Oauth
		oauth.GrantTypes = slices.Sorted(slices.Values(oauth.GrantTypes))
		settings.Oauth = &oauth
	}
	if settings.Tls != nil {
		tls := *settings.Tls
		tls.ClientCertificates = activeCertificates(tls.ClientCertificates)
		settings.Tls = &tls
	}
	spec.Settings = &settings
	return spec
}

func activeCertificates(certs []sdk.ClientCertificate) []sdk.ClientCertificate {
	var active []sdk.ClientCertificate
	for _, cert := range certs {
		if cert.Expired() || cert.Scheduled() {
			continue
		}
		cert.Content = strings.TrimSpace(cert.Content)
		cert.StartsAt, cert.EndsAt = inUTC(cert.StartsAt), inUTC(cert.EndsAt)
		active = append(active, cert)
	}
	return active
}

// inUTC writes an RFC 3339 date in UTC, and leaves any other value as it is.
func inUTC(date *string) *string {
	if date == nil {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, *date)
	if err != nil {
		return date
	}
	return new(t.UTC().Format(time.RFC3339Nano))
}

// withoutNamespace returns the groups without the namespace prefix, sorted.
func withoutNamespace(groups []string, namespace string) []string {
	out := make([]string, 0, len(groups))
	for _, g := range groups {
		out = append(out, strings.TrimPrefix(g, namespace+"-"))
	}
	if len(out) == 0 {
		return nil
	}
	return slices.Sorted(slices.Values(out))
}

// keepKnown returns the groups one of known holds, in a new slice: groups is shared with the DTO.
func keepKnown(groups, known []string) []string {
	return slices.DeleteFunc(slices.Clone(groups), func(g string) bool { return !slices.Contains(known, g) })
}
