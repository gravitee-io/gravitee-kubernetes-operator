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

// ManagementFlowStepV4 is a flow step as the Management API v2 returns it: the configuration as APIM stores it.
type ManagementFlowStepV4 struct {
	Policy        string         `json:"policy"`
	Configuration map[string]any `json:"configuration,omitempty"`
}

// ManagementFlowV4 is a flow as the Management API v2 returns it, reduced to its steps.
type ManagementFlowV4 struct {
	Request           []ManagementFlowStepV4 `json:"request,omitempty"`
	Response          []ManagementFlowStepV4 `json:"response,omitempty"`
	Publish           []ManagementFlowStepV4 `json:"publish,omitempty"`
	Subscribe         []ManagementFlowStepV4 `json:"subscribe,omitempty"`
	EntrypointConnect []ManagementFlowStepV4 `json:"entrypointConnect,omitempty"`
	Interact          []ManagementFlowStepV4 `json:"interact,omitempty"`
}

// ManagementAPIV4Flows is a v4 API as the Management API v2 returns it, reduced to its flows.
type ManagementAPIV4Flows struct {
	Flows []ManagementFlowV4 `json:"flows"`
}

// ManagementPlanV4Flows is a v4 plan as the Management API v2 returns it, reduced to its ID and flows.
type ManagementPlanV4Flows struct {
	ID    string             `json:"id"`
	Flows []ManagementFlowV4 `json:"flows"`
}

// ManagementPlansV4Page is a page of the Management API v2 plan list.
type ManagementPlansV4Page struct {
	Data []ManagementPlanV4Flows `json:"data"`
}
