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
// leaves out belongs to APIM (GKO-3454). An item missing from a list the resource sets is not left out: it is drift,
// and so is an entry missing from a Go map of typed values the resource sets (metadata). A free-form JSON object
// (map[string]any, an unstructured plugin configuration) keeps its keys as fields.
//
// The three values are compared as their JSON, path by path: objects by key, lists of objects by position or, for
// the lists the caller names (ListKey), by identity, other lists and values as a whole. Rules the comparison must not
// see (items APIM owns, the order of a set) are the caller's: it applies them to the three values before calling
// Compare.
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

// ListKey pairs the items of the list at Path (object keys from the root, joined by dots) by the identity Key gives
// each item, instead of by position. A list where an item has no identity, or shares one, stays paired by position on
// every side.
type ListKey struct {
	Path string
	Key  func(item map[string]any) string
}

// Fields returns an identity made of the string values of fields, joined by ":". It is empty when one is missing.
func Fields(fields ...string) func(item map[string]any) string {
	return func(item map[string]any) string {
		values := make([]string, len(fields))
		for i, field := range fields {
			value, _ := item[field].(string)
			if value == "" {
				return ""
			}
			values[i] = value
		}
		return strings.Join(values, ":")
	}
}

// EmptyLists is implemented by a value that sets lists to nothing: the JSON of an SDK struct leaves an empty list
// out, where it would read as a list the resource leaves to APIM.
type EmptyLists interface {
	// EmptyLists returns the paths of those lists, object keys from the root joined by dots.
	EmptyLists() []string
}

// Compare returns the paths where remote differs from stored and newer differs from remote. When newer implements
// EmptyLists, each of its lists is an empty list on every side that leaves it out.
func Compare(stored, newer, remote any, keys ...ListKey) (Report, error) {
	trees := make([]any, 3)
	for i, value := range []any{stored, newer, remote} {
		t, err := tree(value)
		if err != nil {
			return Report{}, err
		}
		trees[i] = t
	}
	if lists, ok := newer.(EmptyLists); ok {
		for _, at := range lists.EmptyLists() {
			for _, t := range trees {
				setEmptyList(t, strings.Split(at, "."))
			}
		}
	}
	for _, k := range keys {
		pairByIdentity(trees, strings.Split(k.Path, "."), k.Key)
	}
	s, n, r := trees[0], trees[1], trees[2]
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
	case map[string]any, mapEntries:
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
	case mapEntries:
		out := make(mapEntries, len(v))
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
	return markMaps(t, reflect.ValueOf(value)), nil
}

// mapEntries is a JSON object made from a Go map: its keys are entries, not fields. An entry missing from a map the
// resource sets is set, to nothing, as an item missing from a list: an entry added in APIM is drift.
type mapEntries map[string]any

var marshalerType = reflect.TypeFor[json.Marshaler]()

// markMaps turns, in t, the objects that v holds as Go maps of typed values into mapEntries. A map of untyped values
// (map[string]any) is a free-form JSON object, as is a value with its own JSON encoding (an unstructured plugin
// configuration): their keys stay fields, which the resource may leave to the server.
func markMaps(t any, v reflect.Value) any {
	for v.IsValid() && (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) {
		if v.IsNil() {
			return t
		}
		v = v.Elem()
	}
	if !v.IsValid() || v.Type().Implements(marshalerType) || reflect.PointerTo(v.Type()).Implements(marshalerType) {
		return t
	}
	switch v.Kind() {
	case reflect.Map:
		obj, ok := t.(map[string]any)
		if !ok || v.Type().Elem().Kind() == reflect.Interface {
			return t
		}
		entries := make(mapEntries, len(obj))
		for k, item := range obj {
			entries[k] = item
		}
		for iter := v.MapRange(); iter.Next(); {
			k := fmt.Sprint(iter.Key().Interface())
			if item, ok := obj[k]; ok {
				entries[k] = markMaps(item, iter.Value())
			}
		}
		return entries
	case reflect.Struct:
		if obj, ok := t.(map[string]any); ok {
			markFields(obj, v)
		}
	case reflect.Slice, reflect.Array:
		if items, ok := t.([]any); ok {
			for i := range min(len(items), v.Len()) {
				items[i] = markMaps(items[i], v.Index(i))
			}
		}
	}
	return t
}

// markFields marks the maps the fields of struct v hold in obj, the fields of an embedded struct included.
func markFields(obj map[string]any, v reflect.Value) {
	for i := range v.NumField() {
		field := v.Type().Field(i)
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if !field.IsExported() || name == "-" {
			continue
		}
		value := v.Field(i)
		if field.Anonymous && name == "" {
			if embedded := reflect.Indirect(value); embedded.IsValid() && embedded.Kind() == reflect.Struct {
				markFields(obj, embedded)
				continue
			}
		}
		if name == "" {
			name = field.Name
		}
		if item, ok := obj[name]; ok {
			obj[name] = markMaps(item, value)
		}
	}
}

// asObject returns v as an object, whether it holds fields or map entries.
func asObject(v any) (map[string]any, bool) {
	switch o := v.(type) {
	case map[string]any:
		return o, true
	case mapEntries:
		return o, true
	}
	return nil, false
}

// keyedList is a list of objects paired by identity: each item under its identity.
type keyedList map[string]any

// pairByIdentity replaces the list at the given keys by a keyedList in every tree, or in none: when one side has an
// item without an identity, or two items sharing one, every side keeps the list.
func pairByIdentity(trees []any, at []string, key func(map[string]any) string) {
	parents := make([]map[string]any, len(trees))
	keyed := make([]keyedList, len(trees))
	for i, t := range trees {
		parent, items := listAt(t, at)
		if parent == nil {
			continue
		}
		byID, ok := identities(items, key)
		if !ok {
			return
		}
		parents[i], keyed[i] = parent, byID
	}
	last := at[len(at)-1]
	for i, parent := range parents {
		if parent != nil {
			parent[last] = keyed[i]
		}
	}
}

// setEmptyList puts an empty list at the given keys when the object holding them leaves the last one out.
func setEmptyList(t any, at []string) {
	parent, _ := asObject(t)
	for _, key := range at[:len(at)-1] {
		parent, _ = asObject(parent[key])
	}
	if _, set := parent[at[len(at)-1]]; parent != nil && !set {
		parent[at[len(at)-1]] = []any{}
	}
}

// listAt returns the list of objects at the given keys and the object holding it, or nil when there is none.
func listAt(t any, at []string) (map[string]any, []any) {
	parent, _ := asObject(t)
	for _, key := range at[:len(at)-1] {
		parent, _ = asObject(parent[key])
	}
	items, ok := parent[at[len(at)-1]].([]any)
	if !ok || !allObjects(items) {
		return nil, nil
	}
	return parent, items
}

func identities(items []any, key func(map[string]any) string) (keyedList, bool) {
	byID := make(keyedList, len(items))
	for _, item := range items {
		obj, _ := asObject(item)
		id := key(obj)
		if _, taken := byID[id]; id == "" || taken {
			return nil, false
		}
		byID[id] = item
	}
	return byID, true
}

// changedPaths lists the paths where a and b differ: objects by key, lists of objects by position or by identity. An
// object or a list of objects present on one side only is walked into, so that each of its fields is a path of its
// own.
func changedPaths(at path, a, b any) []path {
	a, b = sameShape(a, b), sameShape(b, a)
	ak, aIsKeyed := a.(keyedList)
	bk, bIsKeyed := b.(keyedList)
	if aIsKeyed && bIsKeyed {
		var changed []path
		for _, id := range sortedKeys(ak, bk) {
			changed = append(changed, changedPaths(at.id(id), ak[id], bk[id])...)
		}
		return changed
	}
	am, aIsMap := asObject(a)
	bm, bIsMap := asObject(b)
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
	case keyedList:
		return keyedList{}
	case mapEntries:
		return mapEntries{}
	case map[string]any:
		return map[string]any{}
	case []any:
		if allObjects(o) {
			return []any{}
		}
	}
	return value
}

func sortedKeys[M ~map[string]any](a, b M) []string {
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
		if _, ok := asObject(item); !ok {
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

// path is a list of object keys, list positions and list identities.
type path []segment

type segment struct {
	key   string
	index int
	isKey bool
	isID  bool
}

func (p path) key(k string) path { return append(slices.Clone(p), segment{key: k, isKey: true}) }
func (p path) index(i int) path  { return append(slices.Clone(p), segment{index: i}) }
func (p path) id(id string) path { return append(slices.Clone(p), segment{key: id, isID: true}) }

// lookupSet returns the value at p, and false when an object along p leaves the key out: the resource does not set
// that field. A position past the end of a list, an identity the list does not hold, or an entry a map does not hold,
// is set, to nothing.
func (p path) lookupSet(value any) (any, bool) {
	for _, seg := range p {
		if seg.isID {
			items, _ := value.(keyedList)
			v, ok := items[seg.key]
			if !ok {
				return nil, true
			}
			value = v
		} else if seg.isKey {
			obj, _ := asObject(value)
			v, ok := obj[seg.key]
			if !ok {
				_, isEntry := value.(mapEntries)
				return nil, isEntry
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
		if seg.isID {
			items, _ := value.(keyedList)
			value = items[seg.key]
		} else if seg.isKey {
			obj, _ := asObject(value)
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
		if seg.isID {
			b.WriteString("[" + seg.key + "]")
			continue
		}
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
