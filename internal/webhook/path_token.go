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

package webhook

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// Operation is the admission a webhook performs, as it appears in the webhook path.
type Operation string

const (
	Validate Operation = "validate"
	Mutate   Operation = "mutate"
)

// Paths gives the path of each webhook under the path token.
type Paths struct {
	token string
	kinds map[schema.GroupVersionResource]string
}

func NewPaths(scheme *runtime.Scheme, token string) Paths {
	kinds := map[schema.GroupVersionResource]string{}
	for gvk := range scheme.AllKnownTypes() {
		plural, _ := meta.UnsafeGuessKindToResource(gvk)
		kinds[plural] = gvk.Kind
	}
	return Paths{token: token, kinds: kinds}
}

// For returns the path controller-runtime registers for the webhook of gvr, under the token.
func (p Paths) For(operation Operation, gvr schema.GroupVersionResource) (string, error) {
	kind, ok := p.kinds[gvr]
	if !ok {
		return "", fmt.Errorf("no webhook is served for resource [%s]", gvr)
	}
	group := strings.ReplaceAll(gvr.Group, ".", "-")
	return "/" + p.token + "/" + string(operation) + "-" + group + "-" + gvr.Version + "-" + strings.ToLower(kind), nil
}

// NewPathTokenServer returns a server that serves each webhook only under the path token.
func NewPathTokenServer(server webhook.Server, token string) webhook.Server {
	return &pathTokenServer{Server: server, token: token}
}

type pathTokenServer struct {
	webhook.Server
	token string
	route sync.Once
}

type tokenRouteKey struct{}

// Register keeps the path as given, which controller-runtime logs and uses as a metrics label,
// and makes it reachable only through the token route.
func (s *pathTokenServer) Register(path string, hook http.Handler) {
	s.Server.Register(path, requireTokenRoute(hook))
	s.route.Do(func() {
		mux := s.Server.WebhookMux()
		prefix := "/" + s.token
		mux.Handle(prefix+"/", http.StripPrefix(prefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), tokenRouteKey{}, true)))
		})))
	})
}

func requireTokenRoute(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Value(tokenRouteKey{}) == nil {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
