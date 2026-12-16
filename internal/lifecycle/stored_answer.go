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
	"reflect"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

const secretWithDriftMessage = "secret templates are not allowed when drift detection is enabled: " +
	"use an APIM secret reference {#secrets.get(...)}, or set gravitee.io/drift-detection: \"false\" on this resource"

// secretWithDrift tells whether obj resolved a secret template of its own while drift detection is on for it and it
// syncs with a remote, through its own management context or another resource's (a subscription through its API's):
// drift detection compares with the stored answer, which would hold the secret's value. A resource that reaches no
// remote stores nothing. A management context's own secret template is not obj's: it is never recorded.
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
// find the answer of the last write.
func (l ResourceLifecycle[T, D, C, R]) storeAnswer(dc T, resp R, resolvedSecret bool) error {
	aware, ok := any(dc).(core.RemotePayloadAware)
	if l.StoredAnswer == nil || !ok {
		return nil
	}
	answer, reachedRemote := l.StoredAnswer(resp)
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
	}
	aware.SetRemotePayload(payload)
	return nil
}
