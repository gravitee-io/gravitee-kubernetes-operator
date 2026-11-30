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

package apim_test

import (
	"encoding/json"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/mapper"
)

var _ = Describe("MissingSharedConfiguration", func() {
	const missing = "Endpoint [default] in EndpointGroup [default-group] of API [my-api] has inheritConfiguration set " +
		"to true but the EndpointGroup does not define a sharedConfiguration to inherit from"

	// sent maps an API with one endpoint group as the PUT does: ToAPIV4DTO, then the SDK payload.
	sent := func(sharedConfig *utils.GenericStringMap, inherit bool) sdk.ApiV4 {
		group := v4.NewHttpEndpointGroup("default-group")
		group.SharedConfig = sharedConfig
		endpoint := v4.NewHttpEndpoint("default")
		endpoint.Inherit = inherit
		group.Endpoints = []*v4.Endpoint{endpoint}
		api := v4.Api{V4BaseApi: &v4.V4BaseApi{
			ApiBase:        &base.ApiBase{Name: "my-api", Version: "1.0"},
			Type:           "PROXY",
			EndpointGroups: []*v4.EndpointGroup{group},
		}}
		payload, err := mapper.MapViaJSON[sdk.ApiV4](model.ToAPIV4DTO(&api))
		Expect(err).ToNot(HaveOccurred())
		return payload
	}

	It("reports an inheriting endpoint in a group with no shared configuration", func() {
		api := sent(nil, true)

		Expect(model.MissingSharedConfiguration(api.Name, api.EndpointGroups)).To(ConsistOf(missing))
	})

	It("follows the wire for an empty shared configuration: reported only if the payload drops it", func() {
		api := sent(utils.ToGenericStringMap(map[string]interface{}{}), true)
		raw, err := json.Marshal(api.EndpointGroups)
		Expect(err).ToNot(HaveOccurred())
		var groups []map[string]any
		Expect(json.Unmarshal(raw, &groups)).To(Succeed())

		msgs := model.MissingSharedConfiguration(api.Name, api.EndpointGroups)

		if groups[0]["sharedConfiguration"] == nil {
			Expect(msgs).To(ConsistOf(missing))
		} else {
			Expect(msgs).To(BeEmpty())
		}
	})

	It("reports nothing for an endpoint that does not inherit", func() {
		api := sent(nil, false)

		Expect(model.MissingSharedConfiguration(api.Name, api.EndpointGroups)).To(BeEmpty())
	})

	It("reports nothing when the group has a shared configuration", func() {
		api := sent(utils.ToGenericStringMap(map[string]interface{}{"target": "https://api.gravitee.io/echo"}), true)

		Expect(model.MissingSharedConfiguration(api.Name, api.EndpointGroups)).To(BeEmpty())
	})
})
