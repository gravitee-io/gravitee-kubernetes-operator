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
	"cmp"
	"slices"
	"strings"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/mapper"
)

// DriftDTO applies the normalisations the drift comparison needs, to the CR and the remote side alike. Drift
// path only: the payload sent to APIM keeps the values as they are (AGENTS.md, Drift detection).
//
//   - plans and pages are compared in hrid order (the plan order is compared through PlanOrder);
//   - portal navigation visibility is resolved from the closest declared ancestor, as APIM does;
//   - listener paths lose overrideAccess, which APIM does not store as sent;
//   - KAFKA entrypoints lose their qos, which APIM does not store for a native entrypoint;
//   - listeners are then compared unstructured (DriftListeners), as GKO always compared them;
//   - an empty methods, entrypoints or operations list of a flow selector reads as left out;
//   - a boolean left out reads as false, as in GKO's former payload model.
//
// It never mutates the slices or maps of dto (a remote DTO shares them with the fetched state).
// DriftSpecs returns the specs drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. That answer holds APIM's rewrites, so nothing normalises APIM's form; the
// rules left say what not to compare, as the tags of the SDK say it for the previous version of the resource:
//   - plans and pages are ordered by hrid on every side, so that they pair by identity;
//   - properties marked dynamic are left out: APIM's dynamic properties service writes them on its own schedule;
//   - metadata APIM adds on its own is left out: only the names the resource declares are compared;
//   - members, categories and groups only the resource lists are left out: APIM drops those it does not know;
//   - groups are compared without the namespace prefix, as sets.
func DriftSpecs(stored, newer, remote DTO, namespace string) (sdk.ApiV4, sdk.ApiV4, sdk.ApiV4) {
	s, n, r := ordered(stored.ApiV4), ordered(newer.ApiV4), ordered(remote.ApiV4)

	declared := names(n.Metadata, func(m sdk.Metadata) string { return m.Name })
	s.Metadata = keepNamed(s.Metadata, declared, func(m sdk.Metadata) string { return m.Name })
	r.Metadata = keepNamed(r.Metadata, declared, func(m sdk.Metadata) string { return m.Name })

	inAPIM := names(r.Members, sdk.Member.Identity)
	n.Members = keepNamed(n.Members, inAPIM, sdk.Member.Identity)
	n.Categories = keepNamed(n.Categories, names(r.Categories, identity), identity)

	s.Groups, n.Groups, r.Groups = comparableGroups(s.Groups, n.Groups, r.Groups, namespace)
	if s.ConsoleNotification != nil && n.ConsoleNotification != nil && r.ConsoleNotification != nil {
		sc, nc, rc := *s.ConsoleNotification, *n.ConsoleNotification, *r.ConsoleNotification
		sc.Groups, nc.Groups, rc.Groups = comparableGroups(sc.Groups, nc.Groups, rc.Groups, namespace)
		s.ConsoleNotification, n.ConsoleNotification, r.ConsoleNotification = &sc, &nc, &rc
	}
	return s, n, r
}

// ordered returns a copy of spec with plans and pages ordered by hrid, members by identity, categories, labels, tags,
// metadata and properties sorted, and without dynamic properties. The slices are new: spec's are shared with the DTO.
func ordered(spec sdk.ApiV4) sdk.ApiV4 {
	spec.Plans = slices.SortedStableFunc(slices.Values(spec.Plans), func(a, b sdk.PlanV4) int {
		return cmp.Compare(a.Hrid, b.Hrid)
	})
	spec.Pages = slices.SortedStableFunc(slices.Values(spec.Pages), func(a, b sdk.PageV4) int {
		return cmp.Compare(a.Hrid, b.Hrid)
	})
	spec.Members = slices.SortedStableFunc(slices.Values(spec.Members), func(a, b sdk.Member) int {
		return cmp.Compare(a.Identity(), b.Identity())
	})
	spec.Categories = slices.Sorted(slices.Values(spec.Categories))
	spec.Labels = slices.Sorted(slices.Values(spec.Labels))
	spec.Tags = slices.Sorted(slices.Values(spec.Tags))
	spec.Metadata = slices.SortedStableFunc(slices.Values(spec.Metadata), func(a, b sdk.Metadata) int {
		return cmp.Compare(a.Name, b.Name)
	})
	spec.Properties = slices.SortedStableFunc(slices.Values(spec.Properties), func(a, b sdk.Property) int {
		return cmp.Compare(a.Key, b.Key)
	})
	spec.Properties = slices.DeleteFunc(spec.Properties, func(p sdk.Property) bool {
		return p.Dynamic != nil && *p.Dynamic
	})
	return spec
}

// comparableGroups strips the namespace prefix, leaves out the groups only the resource lists, and sorts.
func comparableGroups(stored, newer, remote []string, namespace string) ([]string, []string, []string) {
	strip := func(groups []string) []string {
		out := make([]string, len(groups))
		for i, g := range groups {
			out[i] = strings.TrimPrefix(g, namespace+"-")
		}
		return slices.Sorted(slices.Values(out))
	}
	s, n, r := strip(stored), strip(newer), strip(remote)
	return s, keepNamed(n, names(r, identity), identity), r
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

func DriftDTO(dto DTO) DTO {
	dto.Plans = slices.SortedStableFunc(slices.Values(dto.Plans), func(a, b sdk.PlanV4) int {
		return cmp.Compare(a.Hrid, b.Hrid)
	})
	for i := range dto.Plans {
		dto.Plans[i].Flows = withSelectorListsUnsetWhenEmpty(dto.Plans[i].Flows)
	}
	dto.Flows = withSelectorListsUnsetWhenEmpty(dto.Flows)
	dto.Pages = slices.SortedStableFunc(slices.Values(dto.Pages), func(a, b sdk.PageV4) int {
		return cmp.Compare(a.Hrid, b.Hrid)
	})
	dto.PortalNavigation = withResolvedVisibility(dto.PortalNavigation)
	dto.DriftListeners = unstructuredListeners(withNormalisedListeners(dto.Listeners))
	dto.Listeners = nil
	return withFalseWhenUnset(dto)
}

// unstructuredListeners maps the listeners to the free-form maps GKO's former payload model held them in, so
// that drift reports their values as it always did.
func unstructuredListeners(listeners []sdk.Listener) []*model.APIV4GenericListenerDTO {
	if listeners == nil {
		return nil
	}
	generic, err := mapper.MapViaJSON[[]*model.APIV4GenericListenerDTO](listeners)
	if err != nil {
		// unreachable: a listener the SDK decoded or mapped encodes back to JSON
		return nil
	}
	return generic
}

// withFalseWhenUnset sets to false the booleans the SDK leaves nil when absent and GKO's former payload model read
// as false: notifyMembers, flowExecution.matchRequired, and each page's homepage and published.
func withFalseWhenUnset(dto DTO) DTO {
	dto.NotifyMembers = falseWhenUnset(dto.NotifyMembers)
	if dto.FlowExecution != nil {
		flowExecution := *dto.FlowExecution
		flowExecution.MatchRequired = falseWhenUnset(flowExecution.MatchRequired)
		dto.FlowExecution = &flowExecution
	}
	if dto.Pages != nil {
		pages := make([]sdk.PageV4, len(dto.Pages))
		for i, page := range dto.Pages {
			page.Homepage = falseWhenUnset(page.Homepage)
			page.Published = falseWhenUnset(page.Published)
			pages[i] = page
		}
		dto.Pages = pages
	}
	return dto
}

func falseWhenUnset(value *bool) *bool {
	if value != nil {
		return value
	}
	return new(false)
}

// withResolvedVisibility resolves the visibility of each page navigation entry as APIM does, with the rule
// the portal navigation resources share.
func withResolvedVisibility(paths []sdk.NavigationPath) []sdk.NavigationPath {
	if len(paths) == 0 {
		return paths
	}
	declared := make(map[string]sdk.PortalVisibility, len(paths))
	for _, entry := range paths {
		if entry.Visibility != nil {
			declared[navigation.NormalizePath(entry.Path)] = *entry.Visibility
		}
	}
	resolved := make([]sdk.NavigationPath, len(paths))
	for i, entry := range paths {
		visibility := navigation.ResolveVisibility(entry.Path, declared)
		entry.Visibility = &visibility
		resolved[i] = entry
	}
	return resolved
}

func withNormalisedListeners(listeners []sdk.Listener) []sdk.Listener {
	if len(listeners) == 0 {
		return listeners
	}
	normalised := make([]sdk.Listener, len(listeners))
	for i, listener := range listeners {
		if listener.Http != nil {
			http := *listener.Http
			http.Paths = withoutOverrideAccess(http.Paths)
			listener.Http = &http
		}
		if listener.Kafka != nil {
			kafka := *listener.Kafka
			kafka.Entrypoints = withoutQos(kafka.Entrypoints)
			listener.Kafka = &kafka
		}
		normalised[i] = listener
	}
	return normalised
}

func withoutOverrideAccess(paths []sdk.PathV4) []sdk.PathV4 {
	if paths == nil {
		return nil
	}
	result := make([]sdk.PathV4, len(paths))
	for i, path := range paths {
		path.OverrideAccess = nil
		result[i] = path
	}
	return result
}

func withoutQos(entrypoints []sdk.Entrypoint) []sdk.Entrypoint {
	if entrypoints == nil {
		return nil
	}
	result := make([]sdk.Entrypoint, len(entrypoints))
	for i, entrypoint := range entrypoints {
		entrypoint.Qos = nil
		result[i] = entrypoint
	}
	return result
}

// withSelectorListsUnsetWhenEmpty reads an empty methods, entrypoints or operations list of a flow selector as left
// out: APIM returns [] for a list the CR leaves out, and both mean "any". A selector is a union in a list item, so
// Merge reports a field the CR leaves out there (see internal/drift/union.go).
func withSelectorListsUnsetWhenEmpty(flows []sdk.FlowV4) []sdk.FlowV4 {
	if flows == nil {
		return nil
	}
	result := make([]sdk.FlowV4, len(flows))
	for i, flow := range flows {
		if flow.Selectors != nil {
			selectors := make([]sdk.Selector, len(flow.Selectors))
			for j, selector := range flow.Selectors {
				selectors[j] = selectorListsUnsetWhenEmpty(selector)
			}
			flow.Selectors = selectors
		}
		result[i] = flow
	}
	return result
}

func selectorListsUnsetWhenEmpty(selector sdk.Selector) sdk.Selector {
	if selector.Http != nil {
		http := *selector.Http
		http.Methods = unsetWhenEmpty(http.Methods)
		selector.Http = &http
	}
	if selector.Channel != nil {
		channel := *selector.Channel
		channel.Entrypoints = unsetWhenEmpty(channel.Entrypoints)
		channel.Operations = unsetWhenEmpty(channel.Operations)
		selector.Channel = &channel
	}
	return selector
}

func unsetWhenEmpty[T any](items []T) []T {
	if len(items) == 0 {
		return nil
	}
	return items
}
