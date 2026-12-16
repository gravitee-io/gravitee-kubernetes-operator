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

package mcpproxy

import "github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"

// DriftKeys pairs the lists of the proxy by identity, so that a change in APIM is reported on the item it changed,
// named, and the comparison does not depend on the order APIM answers them in.
var DriftKeys = []plain.ListKey{
	{Path: "plans", Key: plain.Fields("name")},
	{Path: "identityProviders", Key: plain.Fields("name")},
	{Path: "studio.tools", Key: plain.Fields("server", "tool")},
	{Path: "studio.upstreamAuth", Key: plain.Fields("server")},
}
