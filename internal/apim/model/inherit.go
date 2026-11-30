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

package model

import (
	"encoding/json"
	"fmt"
)

// MissingSharedConfiguration lists the endpoints APIM refuses because they inherit the configuration of an endpoint
// group that has none: inheritConfiguration set to true in a group whose sharedConfiguration is null. It reads the
// endpoint groups as they are sent, marshalled to JSON, and not as the CR declares them: APIM refuses a null
// sharedConfiguration only. One message per endpoint, in the admission webhook's wording. A payload that cannot be
// read reports nothing, and APIM answers it as before.
func MissingSharedConfiguration(apiName string, endpointGroups any) []string {
	raw, err := json.Marshal(endpointGroups)
	if err != nil {
		return nil
	}
	var groups []struct {
		Name                string          `json:"name"`
		SharedConfiguration json.RawMessage `json:"sharedConfiguration"`
		Endpoints           []struct {
			Name                 string `json:"name"`
			InheritConfiguration bool   `json:"inheritConfiguration"`
		} `json:"endpoints"`
	}
	if err := json.Unmarshal(raw, &groups); err != nil {
		return nil
	}
	var msgs []string
	for _, group := range groups {
		if len(group.SharedConfiguration) > 0 && string(group.SharedConfiguration) != "null" {
			continue
		}
		for _, endpoint := range group.Endpoints {
			if endpoint.InheritConfiguration {
				msgs = append(msgs, fmt.Sprintf(
					"Endpoint [%s] in EndpointGroup [%s] of API [%s] has inheritConfiguration set to true "+
						"but the EndpointGroup does not define a sharedConfiguration to inherit from",
					endpoint.Name, group.Name, apiName,
				))
			}
		}
	}
	return msgs
}
