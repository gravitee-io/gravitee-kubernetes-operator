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

// Package plain detects drift from APIM's answer at the operator's last write, without equivalences.
//
// That answer and APIM's current state are both in APIM's form, so a path where they differ was changed in APIM
// since the write: values APIM rewrote at the write are on both sides and never differ. Such a path is drift
// unless the resource already holds APIM's current value there, or leaves the field out: a field the resource
// leaves out belongs to APIM (GKO-3454). An item missing from a list the resource sets is not left out: it is drift.
//
// The three values are compared as their JSON, path by path: objects by key, lists of objects by position, other
// lists and values as a whole. Rules the comparison must not see (items APIM owns, list order) are the caller's:
// it applies them to the three values before calling Compare.
package plain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"sigs.k8s.io/yaml"
)

const redacted = "[redacted]"

// Change is a path changed in APIM since the last write that the resource does not hold.
type Change struct {
	Path   string
	New    any
	Remote any
}

// Report holds the drift found by Compare.
type Report struct {
	Changes []Change
}

// Compare returns the paths where remote differs from stored and newer differs from remote.
func Compare(stored, newer, remote any) (Report, error) {
	s, err := tree(stored)
	if err != nil {
		return Report{}, err
	}
	n, err := tree(newer)
	if err != nil {
		return Report{}, err
	}
	r, err := tree(remote)
	if err != nil {
		return Report{}, err
	}
	var report Report
	for _, at := range changedPaths(path{}, s, r) {
		newValue, set := at.lookupSet(n)
		if !set {
			continue
		}
		remoteValue := at.lookup(r)
		if !reflect.DeepEqual(newValue, remoteValue) {
			report.Changes = append(report.Changes, Change{Path: at.String(), New: newValue, Remote: remoteValue})
		}
	}
	return report, nil
}

// Drifted tells whether Compare found drift.
func (r Report) Drifted() bool {
	return len(r.Changes) > 0
}

// Redact replaces every value holding one of secrets.
func (r Report) Redact(secrets []string) Report {
	if len(secrets) == 0 {
		return r
	}
	changes := make([]Change, len(r.Changes))
	for i, c := range r.Changes {
		changes[i] = Change{Path: c.Path, New: redact(c.New, secrets), Remote: redact(c.Remote, secrets)}
	}
	return Report{Changes: changes}
}

// String renders the report as a diff of the resource (GKO) and APIM (Remote), one hunk per path.
func (r Report) String() string {
	var b strings.Builder
	b.WriteString("--- GKO\n+++ Remote\n")
	for _, c := range r.Changes {
		b.WriteString("@@\n")
		writeSide(&b, "-", c.Path, c.New)
		writeSide(&b, "+", c.Path, c.Remote)
	}
	return b.String()
}

func writeSide(b *strings.Builder, sign, at string, value any) {
	if value == nil {
		return
	}
	for _, line := range strings.Split(strings.TrimSuffix(render(at, value), "\n"), "\n") {
		b.WriteString(sign + line + "\n")
	}
}

// render writes value as YAML under its path; a list stays at the key's indentation, as YAML writes it.
func render(at string, value any) string {
	body, err := yaml.Marshal(value)
	if err != nil {
		body = []byte(fmt.Sprint(value))
	}
	switch value.(type) {
	case map[string]any:
		return at + ":\n" + indent(string(body), "  ")
	case []any:
		return at + ":\n" + string(body)
	default:
		return at + ": " + string(body)
	}
}

func indent(text, prefix string) string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n") + "\n"
}

func redact(value any, secrets []string) any {
	switch v := value.(type) {
	case string:
		for _, secret := range secrets {
			if secret != "" && strings.Contains(v, secret) {
				return redacted
			}
		}
		return v
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = redact(item, secrets)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = redact(item, secrets)
		}
		return out
	default:
		return v
	}
}

func tree(value any) (any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var t any
	if err = dec.Decode(&t); err != nil {
		return nil, err
	}
	return t, nil
}

// changedPaths lists the paths where a and b differ: objects by key, lists of objects by position. An object or a
// list of objects present on one side only is walked into, so that each of its fields is a path of its own.
func changedPaths(at path, a, b any) []path {
	a, b = sameShape(a, b), sameShape(b, a)
	am, aIsMap := a.(map[string]any)
	bm, bIsMap := b.(map[string]any)
	if aIsMap && bIsMap {
		var changed []path
		for _, key := range sortedKeys(am, bm) {
			changed = append(changed, changedPaths(at.key(key), am[key], bm[key])...)
		}
		return changed
	}
	al, aIsList := a.([]any)
	bl, bIsList := b.([]any)
	if aIsList && bIsList && allObjects(al) && allObjects(bl) {
		var changed []path
		for i := range max(len(al), len(bl)) {
			changed = append(changed, changedPaths(at.index(i), itemAt(al, i), itemAt(bl, i))...)
		}
		return changed
	}
	if reflect.DeepEqual(a, b) {
		return nil
	}
	return []path{at}
}

// sameShape returns an empty object or list in place of an absent value when other is one.
func sameShape(value, other any) any {
	if value != nil {
		return value
	}
	switch o := other.(type) {
	case map[string]any:
		return map[string]any{}
	case []any:
		if allObjects(o) {
			return []any{}
		}
	}
	return value
}

func sortedKeys(a, b map[string]any) []string {
	keys := make([]string, 0, len(a)+len(b))
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

func allObjects(items []any) bool {
	for _, item := range items {
		if _, ok := item.(map[string]any); !ok {
			return false
		}
	}
	return true
}

func itemAt(items []any, i int) any {
	if i < len(items) {
		return items[i]
	}
	return nil
}

// path is a list of object keys and list positions.
type path []segment

type segment struct {
	key   string
	index int
	isKey bool
}

func (p path) key(k string) path { return append(slices.Clone(p), segment{key: k, isKey: true}) }
func (p path) index(i int) path  { return append(slices.Clone(p), segment{index: i}) }

// lookupSet returns the value at p, and false when an object along p leaves the key out: the resource does not set
// that field. A position past the end of a list is set, to nothing.
func (p path) lookupSet(value any) (any, bool) {
	for _, seg := range p {
		if seg.isKey {
			obj, _ := value.(map[string]any)
			v, ok := obj[seg.key]
			if !ok {
				return nil, false
			}
			value = v
		} else {
			items, _ := value.([]any)
			if seg.index >= len(items) {
				return nil, true
			}
			value = items[seg.index]
		}
	}
	return value, true
}

func (p path) lookup(value any) any {
	for _, seg := range p {
		if seg.isKey {
			obj, _ := value.(map[string]any)
			value = obj[seg.key]
		} else {
			items, _ := value.([]any)
			value = itemAt(items, seg.index)
		}
		if value == nil {
			return nil
		}
	}
	return value
}

func (p path) String() string {
	var b strings.Builder
	for i, seg := range p {
		if !seg.isKey {
			b.WriteString("[" + strconv.Itoa(seg.index) + "]")
			continue
		}
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(seg.key)
	}
	return b.String()
}
