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

package v4

import (
	"context"
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admissionv4 "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apidefinition"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apiv4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// GKO-3493: GKO 4.12 wrote shared policy group steps as {"sharedPolicyGroupId": <crossId>, "hrid": ""}. The
// Automation API GET reads the step as {"hrid": ""} (without the APIM fix), which drift compared with the hrid GKO
// sends today. Drift now reads the crossId APIM stores.
var _ = Describe("GKO-3493: Validate drift on a shared policy group step GKO 4.12 wrote", labels.WithContext, func() {
	ctx := context.Background()
	admissionCtrl := admissionv4.NewAdmissionCtrl()

	It("should not drift when nobody changed the step in APIM", func() {
		fixtures := applyAPIWithSharedPolicyGroup()
		group := fixtures.SharedPolicyGroup
		groupHRID := refs.NewNamespacedNameFromObject(group).HRID()

		By("writing the step the way GKO 4.12 did")
		writeStepAsGKO412(ctx, fixtures, group, groupHRID)

		By("changing the API description")
		newAPI := fixtures.APIv4.DeepCopy()
		setDescription(newAPI, updatedDescription)

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.APIv4, newAPI)
		Expect(err).ToNot(HaveOccurred())

		By("applying the update, which the reconcile writes with the group hrid")
		Expect(manager.GetLatest(ctx, newAPI)).To(Succeed())
		setDescription(newAPI, updatedDescription)
		Expect(manager.Client().Update(ctx, newAPI)).To(Succeed())

		Eventually(func() error {
			return expectStepHRID(ctx, fixtures, groupHRID)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("should drift when the step was pointed at another group in APIM", func() {
		fixtures := applyAPIWithSharedPolicyGroup()

		By("creating a second shared policy group")
		other := fixtures.SharedPolicyGroup.DeepCopy()
		other.ObjectMeta = *fixtures.SharedPolicyGroup.ObjectMeta.DeepCopy()
		other.ResourceVersion = ""
		other.UID = ""
		other.Finalizers = nil
		other.Name += "-other"
		other.Spec.Name += "-other"
		other.Status = v1alpha1.SharedPolicyGroupSpecStatus{}
		Expect(manager.Client().Create(ctx, other)).To(Succeed())
		Eventually(func() error {
			if err := manager.GetLatest(ctx, other); err != nil {
				return err
			}
			return assert.SharedPolicyGroupCompleted(other)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())

		By("writing the step the way GKO 4.12 did, with the other group")
		otherHRID := refs.NewNamespacedNameFromObject(other).HRID()
		writeStepAsGKO412(ctx, fixtures, other, otherHRID)

		By("changing the API description")
		newAPI := fixtures.APIv4.DeepCopy()
		setDescription(newAPI, updatedDescription)

		// The drift names the group APIM holds, read from its crossId, and the step name 4.12 wrote for it.
		expected := fmt.Sprintf("flows[%d]:\n  request[0]:\n    configuration:\n      hrid: %q != %q\n    name: %q != %q",
			len(fixtures.APIv4.Spec.Flows)-1,
			refs.NewNamespacedNameFromObject(fixtures.SharedPolicyGroup).HRID(), otherHRID,
			fixtures.SharedPolicyGroup.Name, other.Name)
		Eventually(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.APIv4, newAPI)
			return assert.DriftDetected(expected, err)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})
})

// applyAPIWithSharedPolicyGroup applies a shared policy group and an API whose request flow runs it.
func applyAPIWithSharedPolicyGroup() *fixture.Objects {
	GinkgoHelper()
	fixtures := fixture.Builder().
		WithContext(constants.ContextWithCredentialsFile).
		WithSharedPolicyGroups(constants.SharedPolicyGroupsFile).
		WithAPIv4(constants.ApiV4WithContextFile).
		Build()
	fixtures.APIv4.Spec.Flows = append(fixtures.APIv4.Spec.Flows, &v4.Flow{
		Name:    new("Flow with SPG"),
		Enabled: true,
		Request: []*v4.FlowStep{{
			FlowStep: base.FlowStep{Enabled: true},
			SharedPolicyGroup: &refs.NamespacedName{
				Name:      fixtures.SharedPolicyGroup.Name,
				Namespace: fixtures.SharedPolicyGroup.Namespace,
			},
		}},
	})
	return fixtures.Apply()
}

// writeStepAsGKO412 writes the API's shared policy group step to APIM as GKO 4.12 did: the crossId of group and a
// blank hrid. It then checks the Automation API reads the step as {"hrid": ""}, and skips the spec when it reads the
// hrid of group (APIM with the GKO-3493 fix), where drift never reaches the stored flows this file is about.
func writeStepAsGKO412(ctx context.Context, fixtures *fixture.Objects, group *v1alpha1.SharedPolicyGroup, groupHRID string) {
	GinkgoHelper()
	Expect(group.Status.CrossID).ToNot(BeEmpty())

	outOfBand := fixtures.APIv4.DeepCopy()
	step := sharedPolicyGroupStep(outOfBand)
	step.SharedPolicyGroup = nil
	step.Policy = new(apidefinition.SharedPolicyGroupPolicy)
	step.Name = new(group.Name)
	step.Configuration = utils.ToGenericStringMap(map[string]any{
		apidefinition.SharedPolicyGroupHRIDKey: "",
		apidefinition.SharedPolicyGroupIDKey:   group.Status.CrossID,
	})
	outOfBand.PopulateIDs(fixtures.Context, true)
	Expect(apim.NewClient(ctx).UpsertAPIV4(ctx, outOfBand)).To(Succeed())

	hrid, err := remoteStepHRID(ctx, fixtures)
	Expect(err).ToNot(HaveOccurred())
	if hrid == groupHRID {
		Skip("APIM resolves the shared policy group hrid from the stored crossId (GKO-3493 APIM fix): " +
			"drift does not read the stored flows")
	}
	Expect(hrid).To(BeEmpty())
}

func sharedPolicyGroupStep(api *v1alpha1.ApiV4Definition) *v4.FlowStep {
	GinkgoHelper()
	flows := api.Spec.Flows
	Expect(flows).ToNot(BeEmpty())
	Expect(flows[len(flows)-1].Request).To(HaveLen(1))
	return flows[len(flows)-1].Request[0]
}

// remoteStepHRID reads the hrid of the API's shared policy group step through the Automation API.
func remoteStepHRID(ctx context.Context, fixtures *fixture.Objects) (string, error) {
	apimClient := apim.NewClient(ctx)
	dto, err := apiv4.ToDTO(fixtures.APIv4)
	if err != nil {
		return "", err
	}
	state, err := apiv4.GetState(ctx, &apiv4.Client{SDKClient: apimClient.SDK, APIM: apimClient.APIM}, dto)
	if err != nil {
		return "", err
	}
	if len(state.Flows) == 0 || len(state.Flows[len(state.Flows)-1].Request) != 1 {
		return "", fmt.Errorf("no shared policy group step in %v", state.Flows)
	}
	configuration := state.Flows[len(state.Flows)-1].Request[0].Configuration
	if configuration == nil {
		return "", fmt.Errorf("the shared policy group step has no configuration")
	}
	hrid, ok := configuration.Object[apidefinition.SharedPolicyGroupHRIDKey].(string)
	if !ok {
		return "", fmt.Errorf("the shared policy group step has no hrid: %v", configuration.Object)
	}
	return hrid, nil
}

func expectStepHRID(ctx context.Context, fixtures *fixture.Objects, expected string) error {
	hrid, err := remoteStepHRID(ctx, fixtures)
	if err != nil {
		return err
	}
	if hrid != expected {
		return fmt.Errorf("expected the step hrid %q, got %q", expected, hrid)
	}
	return nil
}
