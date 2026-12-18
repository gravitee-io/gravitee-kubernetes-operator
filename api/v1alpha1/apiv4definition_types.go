/*
 * Copyright (C) 2015 The Gravitee team (http://gravitee.io)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *         http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package v1alpha1

import (
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hrid"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/uuid"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const separator = "/"

// ApiV4DefinitionSpec defines the desired state of ApiDefinition.
// +kubebuilder:object:generate=true
type ApiV4DefinitionSpec struct {
	v4.Api  `json:",inline"`
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

// ApiV4DefinitionStatus defines the observed state of API Definition.
type ApiV4DefinitionStatus struct {
	base.Status `json:",inline"`
	// The spec APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.
	// Drift detection compares the resource only on the paths APIM changed since.
	// Left empty when the payload is too large.
	// +kubebuilder:validation:Optional
	LastRemotePayload string `json:"lastRemotePayload,omitempty"`
	// When the operator last applied the resource successfully.
	// +kubebuilder:validation:Optional
	LastAppliedAt *metav1.Time `json:"lastAppliedAt,omitempty"`
}

var _ core.ApiDefinitionObject = &ApiV4Definition{}
var _ core.SubscribableStatus = &ApiV4DefinitionStatus{}
var _ core.ConditionAware = &ApiV4Definition{}
var _ core.RemotePayloadAware = &ApiV4Definition{}
var _ core.Spec = &ApiDefinitionV2Spec{}

// ApiV4Definition is the Schema for the v4 apidefinitions API.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=`.spec.state`,description="State"
// +kubebuilder:printcolumn:name="Lifecycle State",type=string,JSONPath=`.spec.lifecycleState`,description="Lifecycle State"
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.spec.version`,description="API version."
// +kubebuilder:resource:shortName=graviteev4apis
// +kubebuilder:storageversion
type ApiV4Definition struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ApiV4DefinitionSpec   `json:"spec,omitempty"`
	Status ApiV4DefinitionStatus `json:"status,omitempty"`
}

func (api *ApiV4Definition) GetRemotePayload() string {
	return api.Status.LastRemotePayload
}

func (api *ApiV4Definition) SetRemotePayload(payload string) {
	api.Status.LastRemotePayload = payload
}

func (api *ApiV4Definition) GetLastAppliedAt() *metav1.Time {
	return api.Status.LastAppliedAt
}

func (api *ApiV4Definition) SetLastAppliedAt(at metav1.Time) {
	api.Status.LastAppliedAt = &at
}

func (api *ApiV4Definition) GetType() string {
	return string(api.Spec.Type)
}

func (api *ApiV4Definition) ToGatewayDefinition() v4.GatewayDefinitionApi {
	cp := api.DeepCopy()
	return cp.Spec.Api.ToGatewayDefinition()
}

func (api *ApiV4Definition) IsBeingDeleted() bool {
	return !api.ObjectMeta.DeletionTimestamp.IsZero()
}

func (api *ApiV4Definition) GetResources() []core.ObjectOrRef[core.ResourceModel] {
	return api.Spec.GetResources()
}

func (api *ApiV4Definition) GetState() string {
	return api.Spec.GetState()
}

func (api *ApiV4Definition) HasPlans() bool {
	return api.Spec.HasPlans()
}

func (api *ApiV4Definition) GetPlan(name string) core.PlanModel {
	return api.Spec.GetPlan(name)
}

func (api *ApiV4Definition) IsStopped() bool {
	return api.Spec.IsStopped()
}

func (api *ApiV4Definition) GetTags() []string {
	return api.Spec.Tags
}

func (api *ApiV4Definition) IsSyncFromManagement() bool {
	defCtx := api.Spec.DefinitionContext
	return defCtx == nil || defCtx.SyncFrom == v4.OriginManagement
}

func (api *ApiV4Definition) PopulateIDs(mgmtContext core.ContextModel, automationAPIManaged bool) {
	api.PopulateIDsWithContext(mgmtContext != nil, automationAPIManaged)
}

// PopulateIDsWithContext is PopulateIDs for a caller that knows whether the API has a management context
// without holding it (the APIM SDK mapping resolves the context later, in the client factory).
func (api *ApiV4Definition) PopulateIDsWithContext(hasContext bool, automationAPIManaged bool) {
	if api.GetID() == "" || automationAPIManaged {
		// with a management context and no spec.id, the plan ids sent are the ones APIM gave back
		useStatusPlanIDs := hasContext && api.Spec.ID == ""
		api.Spec.HRID = api.GetNamespacedName().HRID()
		api.Spec.Pages = api.pickPageHRIDs()
		api.Spec.Plans = api.pickPlanHRIDs(useStatusPlanIDs)
		// without management context => we still need an ID
		// for the API definition that is required for the sync process
		if !hasContext {
			api.Spec.ID = uuid.FromStrings(api.Spec.HRID)
			api.Spec.Plans = api.pickPlanIDs()
		}
		return
	}

	// Legacy mode => managed by UUIDs
	// Generated GKO side
	api.Spec.ID = api.pickID()
	api.Spec.CrossID = api.pickCrossID()
	api.Spec.Pages = api.pickPageIDs()
	api.Spec.Plans = api.pickPlanIDs()
}

// KeepGatewayID replaces the API id PopulateIDs derived from the HRID, and the plan ids derived from it, with the
// id the gateway already knows the API by. GKO 4.10 and 4.11 used the resource UID for an API without a management
// context. Under a second id, the gateway would serve the API twice and never remove the first one.
// An id that comes from the spec or the status is left unchanged.
func (api *ApiV4Definition) KeepGatewayID(id string) {
	derived := uuid.FromStrings(api.GetNamespacedName().HRID())
	if id == "" || id == derived || api.Spec.ID != derived {
		return
	}

	api.Spec.ID = id
	if !api.HasPlans() {
		return
	}
	for key, plan := range *api.Spec.Plans {
		if plan.ID == uuid.FromStrings(derived, key) {
			plan.ID = uuid.FromStrings(id, key)
		}
	}
}

func (api *ApiV4Definition) GetNotificationRefs() []core.ObjectRef {
	result := make([]core.ObjectRef, 0)
	for _, ref := range api.Spec.NotificationsRefs {
		r := ref
		result = append(result, &r)
	}
	return result
}

func (api *ApiV4Definition) SetConsoleNotification(consoleNotification core.ConsoleNotificationSettingsObject) {
	if consoleNotification == nil {
		api.Spec.ConsoleNotification = nil
	} else if impl, ok := consoleNotification.(*v4.AutomationConsoleNotification); ok {
		api.Spec.ConsoleNotification = impl
	}
}

func (api *ApiV4Definition) pickPlanHRIDs(useStatusPlanIDs bool) *map[string]*v4.Plan {
	if !api.HasPlans() {
		return nil
	}

	plans := make(map[string]*v4.Plan, len(*api.Spec.Plans))
	for key, plan := range *api.Spec.Plans {
		p := plan.DeepCopy()
		p.HRID = hrid.NameToValidHRID(key)
		if useStatusPlanIDs && p.Plan != nil {
			p.ID = api.Status.Plans[p.HRID]
		}
		if p.GeneralConditions != nil {
			p.GeneralConditionsHRID = hrid.NameToValidHRIDPointer(p.GeneralConditions)
			p.GeneralConditions = nil
		}
		plans[key] = p
	}
	return &plans
}

func (api *ApiV4Definition) pickPageHRIDs() *map[string]*v4.Page {
	if api.Spec.Pages == nil {
		return nil
	}
	pages := make(map[string]*v4.Page, len(*api.Spec.Pages))
	for key, page := range *api.Spec.Pages {
		p := page.DeepCopy()

		p.API = &api.Spec.HRID
		p.HRID = hrid.NameToValidHRID(key)
		p.ParentHRID = hrid.NameToValidHRIDPointer(page.Parent)

		pages[p.HRID] = p
	}
	return &pages
}

func (api *ApiV4Definition) pickID() string {
	return api.GetID()
}

func (api *ApiV4Definition) pickCrossID() string {
	if api.Status.CrossID != "" {
		return api.Status.CrossID
	}

	if api.Spec.CrossID != "" {
		return api.Spec.CrossID
	}

	namespacedName := api.GetNamespacedName()
	return uuid.FromStrings(namespacedName.String())
}

// LegacyID is the id GKO 4.11 gave an API it created through a management context.
func (api *ApiV4Definition) LegacyID(mCtx core.ContextModel) string {
	return uuid.FromStrings(api.pickCrossID(), mCtx.GetOrgID(), mCtx.GetEnvID())
}

// LegacyCrossID is the cross id GKO 4.11 gave the same API.
func (api *ApiV4Definition) LegacyCrossID() string {
	return api.pickCrossID()
}

func (api *ApiV4Definition) pickPlanIDs() *map[string]*v4.Plan {
	if !api.HasPlans() {
		return nil
	}

	plans := make(map[string]*v4.Plan, len(*api.Spec.Plans))
	for key, plan := range *api.Spec.Plans {
		p := plan.DeepCopy()
		// comply to automation API constraints
		p.HRID = hrid.NameToValidHRID(key)
		if id, ok := api.Status.Plans[key]; ok {
			p.ID = id
		} else if p.ID == "" {
			p.ID = uuid.FromStrings(api.pickID(), key)
		}
		// The Automation API reads general conditions by page HRID only, as pickPlanHRIDs sends them.
		if p.GeneralConditions != nil {
			p.GeneralConditionsHRID = hrid.NameToValidHRIDPointer(p.GeneralConditions)
		}

		plans[key] = p
	}
	return &plans
}

func (api *ApiV4Definition) pickPageIDs() *map[string]*v4.Page {
	if api.Spec.Pages == nil {
		return nil
	}

	pages := make(map[string]*v4.Page, len(*api.Spec.Pages))
	for name, page := range *api.Spec.Pages {
		p := page.DeepCopy()

		p.API = &api.Spec.ID
		apiName := api.GetNamespacedName().String()
		// comply to automation API constraints
		p.HRID = hrid.NameToValidHRID(name)
		if page.ID == "" {
			p.ID = uuid.FromStrings(api.Spec.ID, separator, name)
		}
		if page.CrossID == "" {
			p.CrossID = uuid.FromStrings(apiName, separator, name)
		}
		if page.Parent != nil {
			pID := uuid.FromStrings(api.Spec.ID, separator, *page.Parent)
			p.ParentID = &pID
			// The Automation API reads the parent by page HRID only, as pickPageHRIDs sends it.
			p.ParentHRID = hrid.NameToValidHRIDPointer(page.Parent)
		}

		pages[name] = p
	}
	return &pages
}

// GetEnvID implements custom.ApiDefinition.
func (api *ApiV4Definition) GetEnvID() string {
	return api.Status.EnvID
}

// GetID implements custom.ApiDefinition.
func (api *ApiV4Definition) GetID() string {
	if api.Spec.ID != "" {
		return api.Spec.ID
	}
	return api.Status.ID
}

// GetOrgID implements custom.ApiDefinition.
func (api *ApiV4Definition) GetOrgID() string {
	return api.Status.OrgID
}

func (api *ApiV4Definition) GetSpec() core.Spec {
	return &api.Spec
}

func (api *ApiV4Definition) GetStatus() core.Status {
	return &api.Status
}

func (api *ApiV4Definition) DeepCopyResource() core.Object {
	return api.DeepCopy()
}

func (api *ApiV4Definition) ContextRef() core.ObjectRef {
	return api.Spec.Context
}

func (api *ApiV4Definition) HasContext() bool {
	return api.Spec.Context != nil
}

func (api *ApiV4Definition) Version() core.ApiDefinitionVersion {
	return core.ApiV4
}

func (api *ApiV4Definition) GetNamespacedName() *refs.NamespacedName {
	return &refs.NamespacedName{Namespace: api.Namespace, Name: api.Name}
}

func (api *ApiV4Definition) GetObjectMeta() *metav1.ObjectMeta {
	return &api.ObjectMeta
}

func (api *ApiV4Definition) GetContextPaths() []string {
	return api.Spec.GetContextPaths()
}

func (api *ApiV4Definition) GetRef() core.ObjectRef {
	return &refs.NamespacedName{
		Name:      api.Name,
		Namespace: api.Namespace,
	}
}

func (api *ApiV4Definition) GetDefinitionVersion() core.ApiDefinitionVersion {
	return core.ApiV4
}

func (api *ApiV4Definition) GetDefinitionContext() core.DefinitionContext {
	return api.Spec.GetDefinitionContext()
}

func (api *ApiV4Definition) SetDefinitionContext(ctx core.DefinitionContext) {
	api.Spec.SetDefinitionContext(ctx)
}

func (api *ApiV4Definition) GetDefinition() core.ApiDefinitionModel {
	return &api.Spec.Api
}

func (api *ApiV4Definition) GetGroupRefs() []core.ObjectRef {
	return api.Spec.GetGroupRefs()
}

func (api *ApiV4Definition) GetGroups() []string {
	return api.Spec.Groups
}

func (api *ApiV4Definition) SetGroups(groups []string) {
	api.Spec.Groups = groups
}

func (api *ApiV4Definition) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(api.Status.Conditions)
}

func (api *ApiV4Definition) SetConditions(conditions []metav1.Condition) {
	api.Status.Conditions = conditions
}

func (spec *ApiV4DefinitionSpec) Hash() string {
	return hash.Calculate(spec)
}

func (spec *ApiV4DefinitionSpec) GetManagementContext() *refs.NamespacedName {
	return spec.Context
}

func (s *ApiV4DefinitionStatus) SetProcessingStatus(status core.ProcessingStatus) {
	s.ProcessingStatus = status
}

func (s *ApiV4DefinitionStatus) IsFailed() bool {
	return s.ProcessingStatus == core.ProcessingStatusFailed
}

func (s *ApiV4DefinitionStatus) DeepCopyFrom(api client.Object) error {
	switch t := api.(type) {
	case *ApiV4Definition:
		subscriptionCount := s.Status.SubscriptionCount
		t.Status.DeepCopyInto(s)
		s.Status.SubscriptionCount = subscriptionCount
	default:
		return fmt.Errorf("unknown type %T", t)
	}

	return nil
}

func (s *ApiV4DefinitionStatus) DeepCopyTo(api client.Object) error {
	switch t := api.(type) {
	case *ApiV4Definition:
		subscriptionCount := t.Status.SubscriptionCount
		s.DeepCopyInto(&t.Status)
		t.Status.SubscriptionCount = subscriptionCount
	default:
		return fmt.Errorf("unknown type %T", t)
	}

	return nil
}

// GetSubscriptionCount implements core.SubscribableStatus.
func (s *ApiV4DefinitionStatus) GetSubscriptionCount() uint {
	return s.SubscriptionCount
}

// SetSubscriptionCount implements core.SubscribableStatus.
func (s *ApiV4DefinitionStatus) SetSubscriptionCount(count uint) {
	s.SubscriptionCount = count
}

// ApiV4DefinitionList contains a list of ApiV4Definition.
// +kubebuilder:object:root=true
type ApiV4DefinitionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ApiV4Definition `json:"items"`
}
