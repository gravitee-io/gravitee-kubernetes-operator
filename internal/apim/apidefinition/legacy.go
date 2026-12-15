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

package apidefinition

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
)

// AdoptLegacyID re-attaches an API that GKO 4.11 created to its CR when the CR comes back without status,
// for example after a delete and re-apply during an upgrade. GKO 4.11 derived the API id from the cross id,
// organization and environment; APIM only keeps that id when the API is written with hridContainsUUID.
// When APIM holds an API with that id and this CR's cross id, the spec gets the id, so that PopulateIDs takes the
// legacy branch and the PUT goes by UUID. Callers pass the copy being synced, which is never saved: the status gets
// the id from APIM's answer once the PUT succeeds, so a failed PUT leaves no id for a delete to follow to the 4.11
// API. Otherwise the API is new and is synced by HRID, as before.
func AdoptLegacyID(ctx context.Context, apimClient *apim.APIM, api *v1alpha1.ApiV4Definition) error {
	if !MayHaveLegacyID(api) {
		return nil
	}

	id := api.LegacyID(apimClient.Context)
	remote, err := apimClient.APIs.GetV4WithUUID(id)
	if err != nil {
		var serverErr gerrors.ServerError
		if errors.As(err, &serverErr) && leavesCRToHRIDSync(serverErr.StatusCode) {
			return nil
		}
		return fmt.Errorf("looking up the API GKO 4.11 created with id %s: %w", id, err)
	}

	if remote.V4BaseApi == nil || remote.ApiBase == nil || remote.CrossID != api.LegacyCrossID() {
		return nil
	}

	api.Spec.ID = id
	log.Info(ctx, "Re-attached API created before GKO 4.12", log.KeyValues(api, "id", id)...)
	return nil
}

// MayHaveLegacyID reports whether the CR may belong to an API GKO 4.11 created: it has no status id, no spec id,
// and was never synced by HRID. A CR being deleted is left out: its delete must not reach the API it would have
// re-attached to.
func MayHaveLegacyID(api *v1alpha1.ApiV4Definition) bool {
	return api.Status.ID == "" && api.Spec.ID == "" && !k8s.IsAutomationAPIManaged(api) && !api.IsBeingDeleted()
}

// ErrAPINotSynced is returned for an API GKO has not synced since its CR was applied: it may be an API created
// before the Automation API, whose id only its own reconcile re-attaches. APIM accepts a page for an hrid
// that names no API, so one sent by hrid meanwhile would land under an API that does not exist.
var ErrAPINotSynced = errors.New("API not synced")

// CheckAPISynced returns ErrAPINotSynced while api may have been created before the Automation API and has not been
// synced since its CR was applied: the reconcile runs again once the API has its id or is synced by hrid.
func CheckAPISynced(api core.ApiDefinitionObject) error {
	if v4, ok := api.(*v1alpha1.ApiV4Definition); ok && MayHaveLegacyID(v4) {
		return fmt.Errorf("%w: [%s/%s]", ErrAPINotSynced, api.GetNamespace(), api.GetName())
	}
	return nil
}

// leavesCRToHRIDSync reports whether a lookup that answered status leaves the CR to the HRID sync. APIM answers an
// unknown id with 404 to an organization admin and with 403 to other users. The PUT that follows reports any other
// 4xx as GKO does today. A 408, a 429 or a 5xx may not last, so it fails the lookup: the reconcile is retried, and
// the admission refuses the CR, which synced by HRID would collide with the API GKO 4.11 created for it.
func leavesCRToHRIDSync(status int) bool {
	if status == http.StatusRequestTimeout || status == http.StatusTooManyRequests {
		return false
	}
	return status < http.StatusInternalServerError
}
