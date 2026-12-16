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

package apim

import (
	"context"

	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/service"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
)

type APIM struct {
	*apim.APIM

	Applications  *Applications
	Subscriptions *Subscriptions
	Pages         *service.Pages
	Org           *service.Org
	Export        *Export
	Notification  *Notification
	SDK           *apim.SDKClient

	SharedPolicyGroup *SharedPolicyGroups
	Dictionaries      *Dictionaries
}

func NewClient(ctx context.Context) *APIM {
	context := fixture.Builder().
		WithContext(constants.ContextWithCredentialsFile).
		Build().
		Context

	sdkClient, err := apim.NewSDKClient(ctx, context)
	Expect(err).ToNot(HaveOccurred())

	apim, err := apim.FromContext(ctx, context, context.GetNamespace())
	Expect(err).ToNot(HaveOccurred())

	subscriptions := &Subscriptions{Subscriptions: service.NewSubscriptions(apim.APIs.Client), sdk: sdkClient}
	pages := service.NewPages(apim.APIs.Client)
	org := service.NewOrg(apim.APIs.Client)
	export := NewExport(apim.APIs.Client)
	notification := NewNotification(apim.APIs.Client)

	return &APIM{
		APIM:          apim,
		Applications:  NewApplications(ctx, sdkClient, apim.APIs.Client),
		Subscriptions: subscriptions,
		Pages:         pages,
		Org:           org,
		Export:        export,
		Notification:  notification,
		SDK:           sdkClient,

		SharedPolicyGroup: &SharedPolicyGroups{sdk: sdkClient},
		Dictionaries:      &Dictionaries{sdk: sdkClient},
	}
}
