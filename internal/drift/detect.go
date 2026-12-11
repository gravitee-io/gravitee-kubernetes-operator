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

package drift

import (
	"log"
	"reflect"
	"strings"
	"unicode"
)

type valuePair struct {
	Value     reflect.Value
	Interface any
}

type driftFunc struct {
	Name string
	Args []string
}

// DetectWithNamespace detects the drift between two structs.
// Goes recursively through the structs and detects the drift.
// Namespace is added to the context that is passed to drift.EquivalenceFunc.
// They are used to determine if the two values are equivalent.
// Each field is tagged with a drift.EquivalenceFunc name to determine which EquivalenceFunc to use.
// By default, the EquivalenceFunc is reflect.DeepEqual.
// The result is a tree of Result. It can be printed in a pseudo-yaml format.
func DetectWithNamespace(crd any, remote any, namespace string) Result {
	res := NewRootResult(namespace)
	if crd != nil || remote != nil {
		assertRootIsStruct(crd, remote)
		detectStruct(crd, remote, &res, false)
	}
	return res
}

// DetectPlainWithNamespace detects the drift between two structs as DetectWithNamespace does, without the
// equivalences: two values of APIM's own form, such as its answer at the last write and its current state,
// need none.
func DetectPlainWithNamespace(crd any, remote any, namespace string) Result {
	res := NewRootResult(namespace)
	res.context.Plain = true
	if crd != nil || remote != nil {
		assertRootIsStruct(crd, remote)
		detectStruct(crd, remote, &res, false)
	}
	return res
}

func keptWhenPlain(name string) bool {
	return name == ignoreName || name == "ignore-only" || name == maskedName
}

func assertRootIsStruct(crd any, remote any) {
	if crd != nil {
		if reflect.TypeOf(crd).Kind() != reflect.Struct {
			log.Panicf("detect drift only supports structs, crd was '%T'.", crd)
		}
	}
	if remote != nil {
		if reflect.TypeOf(remote).Kind() != reflect.Struct {
			log.Panicf("detect drift only supports structs, remote was '%T'.", remote)
		}
	}
}

func derefIfPointer(v any) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer {
		return v
	}
	if rv.IsNil() {
		return nil
	}
	return rv.Elem().Interface()
}

func detectStruct(crd any, remote any, this *Result, ordered bool) {
	crd = derefIfPointer(crd)
	remote = derefIfPointer(remote)
	t, bothNil := getTypeOrSkip(crd, remote)
	if bothNil {
		return
	}
	t, crd, remote, compared := asWireShape(t, crd, remote)

	for i := 0; i < t.NumField(); i++ {
		if !compared(i) {
			continue
		}
		// get info to find an Equivalence func
		field := t.Field(i)
		if !field.IsExported() {
			log.Panicf("detect drift does not support unexported fields, '%s.%s' is unexported.", t, field.Name)
		}
		driftFunc := getDriftFunc(field.Tag.Get("drift"))
		if this.context.Plain && !keptWhenPlain(driftFunc.Name) {
			driftFunc = getDriftFunc("")
		}
		// use json tag or infer the name of the field
		property := getProperty(field)

		// remove pointer type if present
		fieldType := dereferenced(field.Type)

		// get the value of the field
		crdPair := valuePairFromField(crd, i, fieldType)
		remotePair := valuePairFromField(remote, i, fieldType)

		switch {
		case fieldType.Kind() == reflect.Slice:
			equivalenceFunc := equivalenceRegistry.Get(driftFunc.Name, fieldType.Kind())
			this.context.applyDriftFunc(driftFunc, fieldType.Kind())
			equivalent := equivalenceFunc(crdPair.Interface, remotePair.Interface, this.context)
			if equivalent.Skip {
				if equivalent.Equivalent == Inequivalent {
					child := this.AppendChild(&Result{
						Property:    property,
						Equivalence: equivalent,
						CRDValue:    crdPair.Interface,
						RemoteValue: remotePair.Interface,
					}, ordered)
					if equivalent.PostFunc != nil {
						equivalent.PostFunc(child)
					}
				}

				continue
			}
			crdPairToDetect := crdPair
			if equivalent.CRDItemsFilterFunc != nil {
				filtered := equivalent.CRDItemsFilterFunc(crdPair.Interface)
				crdPairToDetect = valuePair{
					Value:     reflect.ValueOf(filtered),
					Interface: filtered,
				}
			}
			remotePairToDetect := remotePair
			if equivalent.RemoteItemsFilterFunc != nil {
				filtered := equivalent.RemoteItemsFilterFunc(remotePair.Interface)
				remotePairToDetect = valuePair{
					Value:     reflect.ValueOf(filtered),
					Interface: filtered,
				}
			}
			detectItems(property, crdPairToDetect.Value, remotePairToDetect.Value, this, ordered, equivalent.PostFunc)
		case fieldType.Kind() == reflect.Map:
			equivalenceFunc := equivalenceRegistry.Get(driftFunc.Name, fieldType.Kind())
			this.context.applyDriftFunc(driftFunc, fieldType.Kind())
			equivalent := equivalenceFunc(crdPair.Interface, remotePair.Interface, this.context)
			if !equivalent.Skip {
				detectMapItems(property, driftFunc, crdPair.Value, remotePair.Value, this)
			}
		case fieldType.Kind() == reflect.Struct:
			handleStructField(property, driftFunc, field, crdPair.Interface, remotePair.Interface, this)
		default:
			equivalenceFunc := equivalenceRegistry.Get(driftFunc.Name, fieldType.Kind())
			this.context.applyDriftFunc(driftFunc, fieldType.Kind())
			equivalent := equivalenceFunc(crdPair.Interface, remotePair.Interface, this.context)
			this.AppendChild(&Result{
				Property:    property,
				Equivalence: equivalent,
				CRDValue:    crdPair.Interface,
				RemoteValue: remotePair.Interface,
			}, ordered)
		}
	}
}

func getDriftFunc(tag string) driftFunc {
	// tag is syntax name:arg1,arg2,arg3
	driftFunc := driftFunc{}
	if tag == "" {
		return driftFunc
	}
	split := strings.Split(tag, ":")
	driftFunc.Name = split[0]
	if len(split) > 1 {
		driftFunc.Args = strings.Split(split[1], ",")
		// trim args
		for i, arg := range driftFunc.Args {
			driftFunc.Args[i] = strings.TrimSpace(arg)
		}
	}
	return driftFunc
}

// getTypeOrSkip returns the type of the crd or remote, and whether the type is nil.
func getTypeOrSkip(crd any, remote any) (reflect.Type, bool) {
	t := reflect.TypeOf(crd)
	if t == nil {
		t = reflect.TypeOf(remote)
	}
	if crd == nil && remote == nil {
		return nil, true
	}
	return t, false
}

func getProperty(field reflect.StructField) string {
	jsonProperty := field.Tag.Get("json")
	// a field kept out of JSON (json:"-") is still named after the field
	if jsonProperty == "" || jsonProperty == "-" {
		// infer the name of the field by lowercasing the first letter
		runes := []rune(field.Name)
		runes[0] = unicode.ToLower(runes[0])
		jsonProperty = string(runes)
	} else {
		// json can have after the name (inline, omitempty) remove it
		jsonProperty = strings.Split(jsonProperty, ",")[0]
	}
	return jsonProperty
}

// dereferenced returns the type of the field, removing the pointer type if present.
func dereferenced(fieldType reflect.Type) reflect.Type {
	if fieldType.Kind() == reflect.Pointer {
		fieldType = fieldType.Elem()
	}
	return fieldType
}

func valuePairFromField(v any, i int, t reflect.Type) valuePair {
	if v == nil {
		return valuePair{
			Value: reflect.Zero(t),
		}
	}
	valueOf := reflect.ValueOf(v)
	if valueOf.Kind() == reflect.Pointer {
		valueOf = valueOf.Elem()
	}
	value := valueOf.Field(i)
	return valuePair{
		Value:     value,
		Interface: asInterface(value),
	}
}

// asInterface returns the actual value of the reflect.Value.
func asInterface(v reflect.Value) any {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		return v.Elem().Interface()
	}
	return v.Interface()
}

func detectItems(property string, crdItems reflect.Value, remoteItems reflect.Value, parent *Result, ordered bool, postFunc PostEquivalenceFunc) {
	crdSize := crdItems.Len()
	remoteSize := remoteItems.Len()

	if crdSize == remoteSize {
		if crdSize > 0 || remoteSize > 0 {
			detectSymmetrical(property, crdItems, remoteItems, parent, ordered, postFunc)
		} else {
			detectZeroLengthSlices(property, crdItems, remoteItems, parent, ordered)
		}
	} else {
		detectAsymmetrical(property, crdItems, remoteItems, crdSize > remoteSize, parent, ordered, postFunc)
	}
}

func detectZeroLengthSlices(property string, crdItems reflect.Value, remoteItems reflect.Value, parent *Result, ordered bool) {
	if crdItems.IsNil() && !remoteItems.IsNil() {
		parent.AppendChild(&Result{
			Property:    property,
			Index:       new(0),
			CRDValue:    nil,
			RemoteValue: reflect.Zero(crdItems.Type().Elem()).Interface(),
			Equivalence: Equivalence{Equivalent: Inequivalent},
		}, ordered)
	} else if !crdItems.IsNil() && remoteItems.IsNil() {
		parent.AppendChild(&Result{
			Property:    property,
			Index:       new(0),
			CRDValue:    reflect.Zero(remoteItems.Type().Elem()).Interface(),
			RemoteValue: nil,
			Equivalence: Equivalence{Equivalent: Inequivalent},
		}, ordered)
	}
}

func detectSymmetrical(property string, crdItems reflect.Value, remoteItems reflect.Value, parent *Result, ordered bool, postFunc PostEquivalenceFunc) {
	for i := 0; i < crdItems.Len(); i++ {
		crdItem := crdItems.Index(i)
		remoteItem := remoteItems.Index(i)
		detectItem(property, i, crdItem, remoteItem, parent, ordered, postFunc)
	}
}

func detectAsymmetrical(property string, crdItems reflect.Value, remoteItems reflect.Value, crdIsLarger bool, parent *Result, ordered bool, postFunc PostEquivalenceFunc) {
	// In order to compare the items, we the one that has more items as the leader
	// The follower items will be empty if the leader has more items
	var leader reflect.Value
	var follower reflect.Value
	if crdIsLarger {
		leader = crdItems
		follower = remoteItems
	} else {
		leader = remoteItems
		follower = crdItems
	}
	followerSize := follower.Len()
	for i := 0; i < leader.Len(); i++ {
		leaderItem := leader.Index(i)
		var followerItem reflect.Value
		// get the counter part or zero
		if followerSize > i {
			followerItem = follower.Index(i)
		} else {
			// Create an empty item
			followerItem = reflect.Zero(leaderItem.Type())
		}
		// detect the item and pass it the right order, crd then remote
		if crdIsLarger {
			detectItem(property, i, leaderItem, followerItem, parent, ordered, postFunc)
		} else {
			detectItem(property, i, followerItem, leaderItem, parent, ordered, postFunc)
		}
	}
}

func detectItem(property string, i int, crdItem reflect.Value, remoteItem reflect.Value, parent *Result, ordered bool, postFunc PostEquivalenceFunc) {
	dereferencedItem := dereferenced(crdItem.Type())
	switch {
	case dereferencedItem.Kind() == reflect.Struct:
		child := parent.AppendChild(&Result{Property: property, children: []*Result{}, Index: &i}, ordered)
		detectStruct(asInterface(crdItem), asInterface(remoteItem), child, false)
		if postFunc != nil {
			postFunc(child)
		}
	case dereferencedItem.Kind() == reflect.Map:
		detectIndexedMapItems(property, &i, driftFunc{}, crdItem, remoteItem, parent)
	default:
		runEquivalence := true
		// An item only the remote has is compared whole. Introspected, a map item would lose its index
		// and read like keys missing from an item the CRD declares.
		remoteOnly := crdItem.Kind() == reflect.Interface && crdItem.IsNil() && !remoteItem.IsNil()
		if crdItem.Kind() == reflect.Interface && !remoteOnly {
			// if we are dealing with an interface, we need to introspect first
			runEquivalence = detectAny(property, driftFunc{},
				valuePair{crdItem, asInterface(crdItem)},
				valuePair{remoteItem, asInterface(remoteItem)},
				parent)
		}
		// detectAny might have done all the detection,
		// so we need to check if we need to run the equivalence on the whole item or not
		if runEquivalence {
			crdValue := asInterface(crdItem)
			remoteValue := asInterface(remoteItem)
			equivalenceFunc := equivalenceRegistry.Get("", crdItem.Kind())
			equivalence := equivalenceFunc(crdValue, remoteValue, parent.context)
			parent.AppendChild(&Result{
				Property:    property,
				Index:       &i,
				CRDValue:    crdValue,
				RemoteValue: remoteValue,
				Equivalence: equivalence,
			}, ordered)
		}
	}
}

func detectMapItems(property string, driftFunc driftFunc, crdEntries reflect.Value, remoteEntries reflect.Value, parent *Result) {
	detectIndexedMapItems(property, nil, driftFunc, crdEntries, remoteEntries, parent)
}

func detectIndexedMapItems(
	property string,
	i *int,
	driftFunc driftFunc,
	crdEntries reflect.Value,
	remoteEntries reflect.Value,
	parent *Result) {
	// get keys
	if crdEntries.Kind() != reflect.Map || remoteEntries.Kind() != reflect.Map {
		parent.AppendChild(&Result{
			Equivalence: Equivalence{Equivalent: Inequivalent, Skip: true},
			Property:    property,
			Index:       i,
			CRDValue:    asInterface(crdEntries),
			RemoteValue: asInterface(remoteEntries),
		}, false)
		return
	}
	crdKeyValues := crdEntries.MapKeys()
	remoteKeyValues := remoteEntries.MapKeys()
	if len(crdKeyValues) == 0 && len(remoteKeyValues) == 0 {
		return
	}

	// create the result for the whole map
	child := parent.AppendChild(&Result{Property: property, Index: i, children: []*Result{}}, false)

	// collect all keys into a map so we can check which map
	// contains which entry so we can find gaps in both directions
	all := make(map[string]reflect.Value)
	collectKeys(crdKeyValues, all)
	collectKeys(remoteKeyValues, all)

	for key, keyValue := range all {
		var typ reflect.Type

		// get the value and kind if the entry exists, or nil if not
		crdValue, crdInterface, ok := getEntryValue(crdEntries, keyValue)
		if ok {
			typ = dereferenced(crdValue.Type())
		}
		remoteValue, remoteInterface, ok := getEntryValue(remoteEntries, keyValue)
		if ok {
			typ = dereferenced(remoteValue.Type())
		}

		// both are nil, skip
		if crdInterface == nil && remoteInterface == nil {
			continue
		}

		detectEntry(key, driftFunc, typ, valuePair{crdValue, crdInterface}, valuePair{remoteValue, remoteInterface}, child)
	}
}

func collectKeys(keyValues []reflect.Value, recipient map[string]reflect.Value) {
	for _, keyValue := range keyValues {
		if keyValue.Kind() == reflect.String {
			recipient[keyValue.String()] = keyValue
			continue
		}
		log.Panicf("map key must be of type string, got %T", asInterface(keyValue))
	}
}

func getEntryValue(crdEntries reflect.Value, keyValue reflect.Value) (reflect.Value, any, bool) {
	if value := crdEntries.MapIndex(keyValue); value.IsValid() {
		return value, asInterface(value), true
	}
	return reflect.Value{}, nil, false
}

func detectEntry(key string, driftFunc driftFunc, typ reflect.Type, crd, remote valuePair, parent *Result) {
	switch {
	case typ.Kind() == reflect.Struct:
		crd.setZeroIfNilValue(typ)
		remote.setZeroIfNilValue(typ)
		child := parent.AppendChild(&Result{Property: key, children: []*Result{}}, true)
		detectStruct(crd.Interface, remote.Interface, child, true)
	case typ.Kind() == reflect.Slice:
		crd.setEmptySliceIfNilValue(typ)
		remote.setEmptySliceIfNilValue(typ)
		detectItems(key, crd.Value, remote.Value, parent, true, nil)
	case typ.Kind() == reflect.Map:
		crd.setEmptyMapIfNilValue(typ)
		remote.setEmptyMapIfNilValue(typ)
		detectMapItems(key, driftFunc, crd.Value, remote.Value, parent)
	default:
		runEquivalence := true
		// we can't infer the type of the interface, so we need to introspect it
		if typ.Kind() == reflect.Interface {
			runEquivalence = detectAny(key, driftFunc, crd, remote, parent)
		}
		// detectAny might have done all the detection,
		// so we need to check if we need to run the equivalence on the whole item or not
		if runEquivalence {
			equivalenceFunc := equivalenceRegistry.Get(driftFunc.Name, typ.Kind())
			parent.context.applyDriftFunc(driftFunc, typ.Kind())
			equivalent := equivalenceFunc(crd.Interface, remote.Interface, parent.context)
			parent.AppendChild(&Result{
				Property:    key,
				Equivalence: equivalent,
				CRDValue:    crd.Interface,
				RemoteValue: remote.Interface,
			}, true)
		}
	}
}

func detectAny(key string, driftFunc driftFunc, crd valuePair, remote valuePair, parent *Result) bool {
	crdElem := reflect.ValueOf(crd.Interface)
	remoteElem := reflect.ValueOf(remote.Interface)
	if crdElem.Kind() == reflect.Struct || remoteElem.Kind() == reflect.Struct {
		// create a zero struct with the same type so it can be introspected
		if remoteElem.Kind() == reflect.Invalid {
			remote.setZeroIfNilValue(crdElem.Type())
		} else if crdElem.Kind() == reflect.Invalid {
			crd.setZeroIfNilValue(remoteElem.Type())
		}
		child := parent.AppendChild(&Result{Property: key, children: []*Result{}}, true)
		detectStruct(crd.Interface, remote.Interface, child, true)
		return false
	}
	if crdElem.Kind() == reflect.Map || remoteElem.Kind() == reflect.Map {
		// create a map with the same type so it can be introspected
		if remoteElem.Kind() == reflect.Invalid {
			remoteElem = reflect.MakeMap(crdElem.Type())
		} else if crdElem.Kind() == reflect.Invalid {
			crdElem = reflect.MakeMap(remoteElem.Type())
		}
		detectMapItems(key, driftFunc, crdElem, remoteElem, parent)
		return false
	}
	if crdElem.Kind() == reflect.Slice || remoteElem.Kind() == reflect.Slice {
		// A list only the remote has is compared whole, under its key: item by item, it would read like
		// items added to a list the CRD declares.
		if crdElem.Kind() == reflect.Invalid && remoteElem.Len() > 0 {
			parent.AppendChild(&Result{
				Equivalence: Equivalence{Equivalent: Inequivalent},
				Property:    key,
				RemoteValue: remote.Interface,
			}, true)
			return false
		}
		// create a slice with the same type so it can be introspected
		if remoteElem.Kind() == reflect.Invalid {
			remoteElem = reflect.MakeSlice(crdElem.Type(), 0, 0)
		} else if crdElem.Kind() == reflect.Invalid {
			crdElem = reflect.MakeSlice(remoteElem.Type(), 0, 0)
		}
		if crdElem.Kind() != remoteElem.Kind() {
			// a slice against a scalar: compare the values as a whole, not the scalar's bytes as items
			parent.AppendChild(&Result{
				Equivalence: Equivalence{Equivalent: Inequivalent, Skip: true},
				Property:    key,
				CRDValue:    crd.Interface,
				RemoteValue: remote.Interface,
			}, true)
			return false
		}
		detectItems(key, crdElem, remoteElem, parent, true, nil)
		return false
	}
	return true
}

func (p *valuePair) setZeroIfNilValue(typ reflect.Type) {
	if p.Interface == nil {
		zero := reflect.Zero(typ)
		p.Interface = asInterface(zero)
	}
}

func (p *valuePair) setEmptyMapIfNilValue(typ reflect.Type) {
	if p.Interface == nil {
		p.Value = reflect.MakeMap(typ)
		p.Interface = asInterface(p.Value)
	}
}

func (p *valuePair) setEmptySliceIfNilValue(typ reflect.Type) {
	if p.Interface == nil {
		p.Value = reflect.MakeSlice(typ, 0, 0)
		p.Interface = asInterface(p.Value)
	}
}

func handleStructField(property string, driftFunc driftFunc, field reflect.StructField, crd any, remote any, this *Result) {
	if isEmbeddedStruct(field) {
		// no child creation we want fields to be flattened as it is embedded
		this.context.applyDriftFunc(driftFunc, reflect.Struct)
		detectStruct(crd, remote, this, false)
		return
	}

	equivalenceFunc := equivalenceRegistry.Get(driftFunc.Name, reflect.Struct)
	this.context.applyDriftFunc(driftFunc, reflect.Struct)
	equivalence := equivalenceFunc(crd, remote, this.context)
	if equivalence.Skip {
		this.AppendChild(&Result{
			Property:    property,
			Equivalence: equivalence,
			CRDValue:    crd,
			RemoteValue: remote,
		}, false)
		return
	}

	child := this.AppendChild(&Result{
		Property:    property,
		Equivalence: equivalence,
		children:    []*Result{},
	}, false)
	detectStruct(crd, remote, child, false)
	if equivalence.PostFunc != nil {
		equivalence.PostFunc(child)
	}
}

func isEmbeddedStruct(field reflect.StructField) bool {
	if !field.Anonymous {
		return false
	}
	if field.Type.Kind() == reflect.Struct {
		return true
	}
	if field.Type.Kind() == reflect.Pointer && field.Type.Elem().Kind() == reflect.Struct {
		return true
	}
	return false
}

// applyDriftFunc carries the tag's arguments into the context, and marks the field redacted when the
// tag is one whose values must not be printed.
//
// Only a string field is ever redacted. A container tagged this way would hide every value beneath
// it, non-secret ones included, so the kind is checked here rather than relying on the equivalence
// registry holding no entry for the other kinds.
func (c *DriftContext) applyDriftFunc(f driftFunc, kind reflect.Kind) {
	c.FuncArgs = f.Args
	c.Redacted = f.Name == maskedName && kind == reflect.String
}
