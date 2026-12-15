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


package am

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

// masked is the value AM answers in place of a sensitive plugin configuration value.
const masked = "********"

// StoredState decodes AM's answer at the operator's last write, which the status of obj keeps. False when the status
// keeps no answer of the current version.
func StoredState[S any](obj core.RemotePayloadAware) (S, bool, error) {
	var state S
	payload := obj.GetRemotePayload()
	if !remote.IsCurrentVersion(payload) {
		return state, false, nil
	}
	if err := remote.Decode(payload, &state); err != nil {
		return state, false, err
	}
	return state, true, nil
}

// Tree is a resource as JSON, the shape drift compares.
type Tree = map[string]any

// Rule changes what drift compares: AM's answer at the last write, the resource's spec and AM's current one.
type Rule func(stored, newer, remote Tree)

// DriftSpecs returns the specs drift compares, as JSON trees changed by rules. A spec that cannot be read as JSON is
// returned as is: the comparison reports the same error.
func DriftSpecs(stored, newer, remote any, rules ...Rule) (any, any, any) {
	s, errS := toTree(stored)
	n, errN := toTree(newer)
	r, errR := toTree(remote)
	if errS != nil || errN != nil || errR != nil {
		return stored, newer, remote
	}
	for _, rule := range rules {
		rule(s, n, r)
	}
	return s, n, r
}

// Configuration compares a plugin configuration, which AM carries as a JSON string, field by field. A value AM answers
// masked is never compared: the resource's value there, its secret, is taken as the masked one.
func Configuration(stored, newer, remote Tree) {
	for _, t := range []Tree{stored, newer, remote} {
		if raw, ok := t["configuration"].(string); ok {
			var decoded any
			if decodeJSON([]byte(raw), &decoded) == nil {
				t["configuration"] = decoded
			}
		}
	}
	if configuration, set := newer["configuration"]; set {
		newer["configuration"] = maskLike(configuration, remote["configuration"])
	}
}

func maskLike(value, remoteValue any) any {
	switch r := remoteValue.(type) {
	case string:
		if _, isString := value.(string); isString && r == masked {
			return masked
		}
	case map[string]any:
		if v, ok := value.(map[string]any); ok {
			for key, item := range v {
				v[key] = maskLike(item, r[key])
			}
		}
	case []any:
		if v, ok := value.([]any); ok {
			for i := range min(len(v), len(r)) {
				v[i] = maskLike(v[i], r[i])
			}
		}
	}
	return value
}

// Set compares the list of scalars at path as a set: AM keeps it in no set order and collapses duplicates.
func Set(path string) Rule {
	return func(stored, newer, remote Tree) {
		for _, t := range []Tree{stored, newer, remote} {
			if parent, key := parentAt(t, path); parent != nil {
				if items, isList := parent[key].([]any); isList {
					parent[key] = asSet(items)
				}
			}
		}
	}
}

// OmittedIsEmpty compares the list at path with an empty one when the resource leaves it out: the next write clears
// what AM holds there.
func OmittedIsEmpty(path string) Rule {
	return func(_, newer, _ Tree) {
		parent, key := parentAt(newer, path)
		if parent == nil {
			return
		}
		if _, set := parent[key]; !set {
			parent[key] = nil
		}
	}
}

// OnlyDeclared leaves out the items of the list at path that the resource does not declare: AM adds its defaults to
// it. Applies only when the resource declares the list.
func OnlyDeclared(path string) Rule {
	return func(stored, newer, remote Tree) {
		parent, key := parentAt(newer, path)
		if parent == nil {
			return
		}
		declared, ok := parent[key].([]any)
		if !ok {
			return
		}
		for _, t := range []Tree{stored, remote} {
			if p, k := parentAt(t, path); p != nil {
				if items, isList := p[k].([]any); isList {
					p[k] = slices.DeleteFunc(slices.Clone(items), func(item any) bool { return !slices.Contains(declared, item) })
				}
			}
		}
	}
}

// LeftOut leaves out of the resource's spec the field at path, which AM never answers.
func LeftOut(path string) Rule {
	return func(_, newer, _ Tree) {
		if parent, key := parentAt(newer, path); parent != nil {
			delete(parent, key)
		}
	}
}

// parentAt returns the object holding the last key of the dotted path, and that key. Nil when an object on the way is
// missing.
func parentAt(t Tree, path string) (Tree, string) {
	keys := strings.Split(path, ".")
	parent := t
	for _, key := range keys[:len(keys)-1] {
		next, ok := parent[key].(map[string]any)
		if !ok {
			return nil, ""
		}
		parent = next
	}
	return parent, keys[len(keys)-1]
}

// asSet sorts a list of scalars and drops its duplicates.
func asSet(items []any) []any {
	set := slices.Clone(items)
	slices.SortFunc(set, func(a, b any) int { return strings.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
	return slices.CompactFunc(set, func(a, b any) bool { return fmt.Sprint(a) == fmt.Sprint(b) })
}

func toTree(value any) (Tree, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var t Tree
	if err = decodeJSON(raw, &t); err != nil {
		return nil, err
	}
	if t == nil {
		t = Tree{}
	}
	return t, nil
}

func decodeJSON(raw []byte, into any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return dec.Decode(into)
}
