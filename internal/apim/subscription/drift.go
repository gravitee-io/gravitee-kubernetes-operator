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

package subscription

import (
	"time"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// DriftKeys pairs the headers of a push subscription by name, so that a header the console adds before another is
// compared with the same header of the resource.
var DriftKeys = []plain.ListKey{
	{Path: "consumerConfiguration.entrypointConfiguration.headers", Key: plain.Fields("name")},
}

// DriftSpecs returns the specs drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. That answer holds APIM's rewrites, so nothing normalises APIM's form; the rules
// left say what not to compare:
//   - API keys are left out: APIM's read answers none, while an answer built from the request (a caller who cannot
//     read subscriptions, or an APIM that answers the request back) holds the resource's;
//   - the end date is compared as an instant: the resource may write it with another offset than APIM.
func DriftSpecs(stored, newer, remote DTO) (sdk.Subscription, sdk.Subscription, sdk.Subscription) {
	return comparedSpec(stored.Subscription), comparedSpec(newer.Subscription), comparedSpec(remote.Subscription)
}

func comparedSpec(spec sdk.Subscription) sdk.Subscription {
	spec.ApiKeys = nil
	spec.EndingAt = inUTC(spec.EndingAt)
	return spec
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
