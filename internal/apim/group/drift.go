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
	"cmp"
	"slices"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
)

// DriftSpecs returns the specs drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. The rules say what not to compare:
//   - members are ordered by identity on every side, so that they pair by identity: APIM answers them in no set order;
//   - members neither APIM nor the stored answer holds are left out: APIM drops those its identity providers do not
//     know, while one the console removed since the last write is still in the stored answer.
func DriftSpecs(stored, newer, remote DTO, _ string) (sdk.Group, sdk.Group, sdk.Group) {
	s, n, r := stored.Group, newer.Group, remote.Group
	s.Members, r.Members = byIdentity(s.Members), byIdentity(r.Members)
	known := make(map[string]bool, len(s.Members)+len(r.Members))
	for _, m := range slices.Concat(s.Members, r.Members) {
		known[m.Identity()] = true
	}
	n.Members = slices.DeleteFunc(byIdentity(n.Members), func(m sdk.GroupMember) bool { return !known[m.Identity()] })
	return s, n, r
}

// byIdentity returns a sorted copy: members is shared with the DTO.
func byIdentity(members []sdk.GroupMember) []sdk.GroupMember {
	return slices.SortedStableFunc(slices.Values(members), func(a, b sdk.GroupMember) int {
		return cmp.Compare(a.Identity(), b.Identity())
	})
}
