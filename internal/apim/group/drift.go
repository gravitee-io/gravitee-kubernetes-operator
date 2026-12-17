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

package group

import (
	"slices"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// DriftKeys pairs members by identity, so that a change in APIM is compared with the same member of the resource
// whatever their positions: APIM answers them in no set order.
var DriftKeys = []plain.ListKey{{Path: "members", Key: plain.Fields("source", "sourceId")}}

// DriftSpec is what drift compares: the group and, on the resource's, the lists it sets to nothing.
type DriftSpec struct {
	sdk.Group
	emptyLists []string
}

// EmptyLists names the lists the resource sets to nothing, which its JSON leaves out.
func (s DriftSpec) EmptyLists() []string {
	return s.emptyLists
}

// DriftSpecs returns the specs drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. Members neither APIM nor the stored answer holds are left out: APIM drops those
// its identity providers do not know, while one the console removed since the last write is still in the stored
// answer. Members are compared even when the resource leaves them out or sets none: APIM's write replaces them whole,
// so one added in the console since is drift.
func DriftSpecs(stored, newer, remote DTO, _ string) (DriftSpec, DriftSpec, DriftSpec) {
	s, n, r := stored.Group, newer.Group, remote.Group
	known := make(map[string]bool, len(s.Members)+len(r.Members))
	for _, m := range slices.Concat(s.Members, r.Members) {
		known[m.Identity()] = true
	}
	// A copy: the members are shared with the DTO.
	n.Members = slices.DeleteFunc(slices.Clone(n.Members), func(m sdk.GroupMember) bool { return !known[m.Identity()] })
	newSpec := DriftSpec{Group: n}
	if len(n.Members) == 0 {
		newSpec.emptyLists = []string{"members"}
	}
	return DriftSpec{Group: s}, newSpec, DriftSpec{Group: r}
}
