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

package apiv4

import (
	"slices"
	"strings"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// DriftKeys pairs plans and pages by hrid, metadata by name, members by identity and properties by key, so that a
// change in APIM is compared with the same item of the resource whatever their positions.
var DriftKeys = []plain.ListKey{
	{Path: "plans", Key: plain.Fields("hrid")},
	{Path: "pages", Key: plain.Fields("hrid")},
	{Path: "metadata", Key: plain.Fields("name")},
	{Path: "members", Key: plain.Fields("source", "sourceId")},
	{Path: "properties", Key: plain.Fields("key")},
}

// DriftSpec is what drift compares: the spec and, when the resource gives every plan an order, the hrids of the plans
// it declares, in the order APIM holds them. Pairing plans by hrid leaves their positions out.
type DriftSpec struct {
	sdk.ApiV4
	PlanOrder  []string `json:"planOrder,omitempty"`
	emptyLists []string
}

// EmptyLists names the lists the resource sets to nothing, which its JSON leaves out.
func (s DriftSpec) EmptyLists() []string {
	return s.emptyLists
}

// DriftSpecs returns the specs drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. That answer holds APIM's rewrites, so nothing normalises APIM's form; the
// rules left say what not to compare:
//   - properties marked dynamic are left out: APIM's dynamic properties service writes them on its own schedule;
//   - metadata APIM adds on its own is left out: only the names the resource declares are compared;
//   - members, categories and groups that neither the stored answer nor APIM holds are left out: APIM drops those it
//     does not know at the write, while one the console removed since is still in the stored answer;
//   - members, categories and groups are compared even when the resource leaves them out or sets none: APIM's write
//     replaces them whole, so one added in the console since is drift;
//   - groups are compared without the namespace prefix; categories, groups, labels and tags as sets;
//   - the plan order is compared over the plans the resource declares, only when it gives each one an order.
//
// Lists of objects pair by identity through DriftKeys.
func DriftSpecs(stored, newer, remote DTO, namespace string) (DriftSpec, DriftSpec, DriftSpec) {
	s, n, r := comparedSpec(stored.ApiV4), comparedSpec(newer.ApiV4), comparedSpec(remote.ApiV4)

	declared := names(n.Metadata, func(m sdk.Metadata) string { return m.Name })
	s.Metadata = keepNamed(s.Metadata, declared, func(m sdk.Metadata) string { return m.Name })
	r.Metadata = keepNamed(r.Metadata, declared, func(m sdk.Metadata) string { return m.Name })

	n.Members = keepNamed(n.Members, names(slices.Concat(s.Members, r.Members), sdk.Member.Identity), sdk.Member.Identity)
	n.Categories = keepNamed(n.Categories, names(slices.Concat(s.Categories, r.Categories), identity), identity)

	s.Groups, n.Groups, r.Groups = comparableGroups(s.Groups, n.Groups, r.Groups, namespace)
	empty := slices.Concat(
		unset("members", n.Members),
		unset("categories", n.Categories),
		unset("groups", n.Groups),
	)
	if s.ConsoleNotification != nil && n.ConsoleNotification != nil && r.ConsoleNotification != nil {
		sc, nc, rc := *s.ConsoleNotification, *n.ConsoleNotification, *r.ConsoleNotification
		sc.Groups, nc.Groups, rc.Groups = comparableGroups(sc.Groups, nc.Groups, rc.Groups, namespace)
		empty = append(empty, emptied("consoleNotification.groups", n.ConsoleNotification.Groups, nc.Groups)...)
		s.ConsoleNotification, n.ConsoleNotification, r.ConsoleNotification = &sc, &nc, &rc
	}
	newSpec := withPlanOrder(n, newer.Plans, newer.PlanOrder)
	newSpec.emptyLists = empty
	return withPlanOrder(s, stored.Plans, newer.PlanOrder), newSpec, withPlanOrder(r, remote.Plans, newer.PlanOrder)
}

// unset returns path when the resource, once the rules applied, holds no item in the list.
func unset[T any](path string, compared []T) []string {
	if len(compared) == 0 {
		return []string{path}
	}
	return nil
}

// emptied returns path when the rules left none of the items the resource sets in a list.
func emptied[T any](path string, declared, compared []T) []string {
	if len(declared) > 0 && len(compared) == 0 {
		return []string{path}
	}
	return nil
}

// withPlanOrder keeps, in the order of plans, the hrids of declared: a plan only APIM holds has no order to compare.
func withPlanOrder(spec sdk.ApiV4, plans []sdk.PlanV4, declared []string) DriftSpec {
	if declared == nil {
		return DriftSpec{ApiV4: spec}
	}
	order := make([]string, 0, len(declared))
	for _, plan := range plans {
		if slices.Contains(declared, plan.Hrid) {
			order = append(order, plan.Hrid)
		}
	}
	return DriftSpec{ApiV4: spec, PlanOrder: order}
}

// comparedSpec returns a copy of spec with categories, labels and tags sorted, and without dynamic properties. The
// slices are new: spec's are shared with the DTO.
func comparedSpec(spec sdk.ApiV4) sdk.ApiV4 {
	spec.Categories = slices.Sorted(slices.Values(spec.Categories))
	spec.Labels = slices.Sorted(slices.Values(spec.Labels))
	spec.Tags = slices.Sorted(slices.Values(spec.Tags))
	spec.Properties = slices.DeleteFunc(slices.Clone(spec.Properties), func(p sdk.Property) bool {
		return p.Dynamic != nil && *p.Dynamic
	})
	return spec
}

// comparableGroups strips the namespace prefix, leaves out the groups that neither the stored answer nor APIM
// holds, and sorts.
func comparableGroups(stored, newer, remote []string, namespace string) ([]string, []string, []string) {
	strip := func(groups []string) []string {
		out := make([]string, len(groups))
		for i, g := range groups {
			out[i] = strings.TrimPrefix(g, namespace+"-")
		}
		return slices.Sorted(slices.Values(out))
	}
	s, n, r := strip(stored), strip(newer), strip(remote)
	return s, keepNamed(n, names(slices.Concat(s, r), identity), identity), r
}

func identity(s string) string { return s }

func names[T any](items []T, name func(T) string) map[string]bool {
	out := make(map[string]bool, len(items))
	for _, item := range items {
		out[name(item)] = true
	}
	return out
}

func keepNamed[T any](items []T, kept map[string]bool, name func(T) string) []T {
	return slices.DeleteFunc(slices.Clone(items), func(item T) bool { return !kept[name(item)] })
}
