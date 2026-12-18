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

package lifecycle

import (
	"context"
	"fmt"
	"reflect"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
)

// answerTooLargeMessage is the condition, log and admission message of a resource whose answer was not stored.
var answerTooLargeMessage = fmt.Sprintf("drift detection is off for this resource: the answer to its last "+
	"write is larger than %d KiB once compressed, too large to keep in the status", remote.MaxEncodedSize/1024)

const secretWithDriftMessage = "secret templates are not allowed when drift detection is enabled: " +
	"use an APIM secret reference {#secrets.get(...)}, or set gravitee.io/drift-detection: \"false\" on this resource"

// secretWithDrift tells whether obj resolved a secret template of its own while drift detection is on for it and it
// syncs with a remote, through its own management context or another resource's (a subscription through its API's):
// drift detection compares with the stored answer, which would hold the secret's value. A resource that reaches no
// remote stores nothing. A secret template of a resource obj refers to (its management context, the API of a
// subscription) is not obj's: it is never recorded.
func secretWithDrift(obj core.ContextAwareObject, resolvedSecrets []string, reachesRemote bool) bool {
	return len(resolvedSecrets) > 0 && reachesRemote && drift.IsDriftEnabled(obj)
}

// reachesRemote tells whether client, built by a ClientFactory, reaches a remote: it is nil for a resource with no
// management context, its own or another resource's.
func reachesRemote[C any](client C) bool {
	v := reflect.ValueOf(any(client))
	return v.IsValid() && !(v.Kind() == reflect.Pointer && v.IsNil())
}

// storeAnswer keeps APIM's answer in the status, whether drift detection is on or off: turning it on later must
// find the answer of the last write. An answer over the size limit is not kept: a condition and a log say drift
// detection is off for the resource, until a write whose answer fits. The reconcile resets the conditions first.
// The time of the write is kept whenever it reached a remote, its answer stored or not.
func (l ResourceLifecycle[T, D, C, R]) storeAnswer(ctx context.Context, dc T, resp R, resolvedSecret bool) error {
	aware, ok := any(dc).(core.RemotePayloadAware)
	if l.StoredAnswer == nil || !ok {
		return nil
	}
	answer, reachedRemote := l.StoredAnswer(resp)
	if reachedRemote {
		aware.SetLastAppliedAt(metav1.Now())
	}
	// The answer of a resource that resolved a secret holds the secret's value.
	if !reachedRemote || resolvedSecret {
		aware.SetRemotePayload("")
		return nil
	}
	payload, err := remote.Encode(answer)
	if err != nil {
		return err
	}
	if len(payload) > remote.MaxEncodedSize {
		payload = ""
		k8s.SetCondition(asConditionAware(dc), k8s.NewConditionBuilder(k8s.ConditionDriftDetection).
			ObservedGeneration(dc.GetGeneration()).
			Status(k8s.ConditionStatusFalse).
			Reason(k8s.ReasonAnswerTooLarge).
			Message(answerTooLargeMessage).
			Build())
		log.Info(ctx, "Not storing the answer, too large to keep in the status: drift detection is off for this resource",
			log.KeyValues(dc,
				"kind", dc.GetObjectKind().GroupVersionKind().GroupKind().String(),
				"severity", "warning",
				"limitKiB", remote.MaxEncodedSize/1024,
			)...)
	}
	aware.SetRemotePayload(payload)
	return nil
}

// answerTooLarge tells whether obj's last write did not store APIM's answer because it was over the size limit.
func answerTooLarge[T core.ContextAwareObject](obj T) bool {
	c := k8s.GetCondition(asConditionAware(obj), k8s.ConditionDriftDetection)
	return c != nil && c.Reason == k8s.ReasonAnswerTooLarge
}
