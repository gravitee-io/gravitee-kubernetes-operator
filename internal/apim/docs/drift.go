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


package docs

import (
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
)

// DriftSpecs returns the pages drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. One rule: an area the resource leaves unset is the TOP_NAVBAR APIM stores for
// it, so a page moved to the homepage in the console is drift, as the next write moves it back.
func DriftSpecs(stored, newer, remote DTO, _ string) (DTO, DTO, DTO) {
	if newer.Area == nil {
		newer.Area = new(sdk.TOPNAVBAR)
	}
	return stored, newer, remote
}
