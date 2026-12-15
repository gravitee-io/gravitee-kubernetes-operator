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

package apipath_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/search"
)

func TestAPIPathAdmission(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "API context path admission suite")
}

// recordingCache keeps the index functions InitCache registers. Only IndexField is used.
type recordingCache struct {
	cache.Cache
	indexers map[string]client.IndexerFunc
}

func (c *recordingCache) IndexField(_ context.Context, _ client.Object, field string, f client.IndexerFunc) error {
	c.indexers[field] = f
	return nil
}

// indexers returns the index functions InitCache registers, by field.
func indexers() map[string]client.IndexerFunc {
	c := &recordingCache{indexers: map[string]client.IndexerFunc{}}
	Expect(search.InitCache(context.Background(), c)).To(Succeed())
	return c.indexers
}

func newScheme() *runtime.Scheme {
	scheme := runtime.NewScheme()
	Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
	return scheme
}

// apiServer answers the reads that bypass the cache. KUBECONFIG points the operator's uncached client at it.
type apiServer struct {
	mu      sync.Mutex
	objects map[string]client.Object
	failing bool
	reads   []string
}

var server = &apiServer{}

var _ = BeforeSuite(func() {
	listener := httptest.NewServer(server)
	DeferCleanup(listener.Close)

	kubeconfig := filepath.Join(GinkgoT().TempDir(), "kubeconfig")
	Expect(os.WriteFile(kubeconfig, []byte(fmt.Sprintf(`
apiVersion: v1
kind: Config
current-context: unit
clusters: [{name: unit, cluster: {server: %q}}]
contexts: [{name: unit, context: {cluster: unit}}]
`, listener.URL)), 0o600)).To(Succeed())
	GinkgoT().Setenv("KUBECONFIG", kubeconfig)

	// The client is built once, on first use: build it while KUBECONFIG is set.
	dynamic.GetClient()
})

func resourcePath(obj client.Object) string {
	resource := "apidefinitions"
	if _, ok := obj.(*v1alpha1.ApiV4Definition); ok {
		resource = "apiv4definitions"
	}
	return fmt.Sprintf("/apis/gravitee.io/v1alpha1/namespaces/%s/%s/%s", obj.GetNamespace(), resource, obj.GetName())
}

func (s *apiServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reads = append(s.reads, r.URL.Path)

	w.Header().Set("Content-Type", "application/json")
	if s.failing {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"kind":"Status","apiVersion":"v1","status":"Failure","message":"etcd is down","code":500}`))
		return
	}
	obj, ok := s.objects[r.URL.Path]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"kind":"Status","apiVersion":"v1","status":"Failure","reason":"NotFound","code":404}`))
		return
	}

	b, _ := json.Marshal(obj)
	body := map[string]any{}
	_ = json.Unmarshal(b, &body)
	body["apiVersion"], body["kind"] = "gravitee.io/v1alpha1", "Any"
	_ = json.NewEncoder(w).Encode(body)
}

// fail makes every read of the API server return a 500, until the next call to stored or cluster.
func (s *apiServer) fail() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failing = true
}

// readPaths returns the paths read since the last call to stored or cluster.
func (s *apiServer) readPaths() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.reads)
}

// stored makes objects what the API server holds, where it differs from the cache.
func stored(objects ...client.Object) {
	server.mu.Lock()
	defer server.mu.Unlock()
	server.failing, server.reads = false, nil
	server.objects = map[string]client.Object{}
	for _, obj := range objects {
		server.objects[resourcePath(obj)] = obj
	}
}

// cluster makes objects what both the API server and the cache hold. The cache is a fake client indexed by
// context path with the index functions InitCache registers.
func cluster(objects ...client.Object) {
	stored(objects...)
	idx := indexers()
	v2Field := search.ApiContextPathField.String()
	v4Field := search.ApiV4ContextPathField.String()
	k8s.RegisterClient(fake.NewClientBuilder().
		WithScheme(newScheme()).
		WithObjects(objects...).
		WithIndex(&v1alpha1.ApiDefinition{}, v2Field, idx[v2Field]).
		WithIndex(&v1alpha1.ApiV4Definition{}, v4Field, idx[v4Field]).
		Build())
}

// virtualHost is a v2 virtual host, as JSON.
func virtualHost(host, path string) string {
	return fmt.Sprintf(`{"host":%q,"path":%q}`, host, path)
}

// v2API builds an ApiDefinition from JSON, as the API server stores it.
func v2API(namespace, name string, virtualHosts ...string) *v1alpha1.ApiDefinition {
	proxy := ""
	if len(virtualHosts) > 0 {
		proxy = fmt.Sprintf(`,"proxy":{"virtual_hosts":[%s]}`, join(virtualHosts))
	}
	api := new(v1alpha1.ApiDefinition)
	raw := fmt.Sprintf(
		`{"metadata":{"name":%q,"namespace":%q},"spec":{"name":%q,"version":"1.0"%s}}`,
		name, namespace, name, proxy,
	)
	Expect(json.Unmarshal([]byte(raw), api)).To(Succeed())
	return api
}

// httpListener is a v4 HTTP listener with the given paths, each a JSON object with path and host.
func httpListener(paths ...string) string {
	return fmt.Sprintf(
		`{"type":"HTTP","paths":[%s],"entrypoints":[{"type":"http-proxy"}]}`,
		join(paths),
	)
}

// listenerPath is a v4 HTTP listener path, as JSON.
func listenerPath(host, path string) string {
	return fmt.Sprintf(`{"host":%q,"path":%q}`, host, path)
}

// tcpListener is a v4 TCP listener with the given hosts.
func tcpListener(hosts ...string) string {
	quoted := make([]string, 0, len(hosts))
	for _, h := range hosts {
		quoted = append(quoted, fmt.Sprintf("%q", h))
	}
	return fmt.Sprintf(`{"type":"TCP","hosts":[%s],"entrypoints":[{"type":"tcp-proxy"}]}`, join(quoted))
}

// v4API builds an ApiV4Definition from JSON, as the API server stores it.
func v4API(namespace, name string, listeners ...string) *v1alpha1.ApiV4Definition {
	api := new(v1alpha1.ApiV4Definition)
	raw := fmt.Sprintf(
		`{"metadata":{"name":%q,"namespace":%q},"spec":{"name":%q,"version":"1.0","type":"PROXY","listeners":[%s]}}`,
		name, namespace, name, join(listeners),
	)
	Expect(json.Unmarshal([]byte(raw), api)).To(Succeed())
	return api
}

func join(items []string) string {
	out := ""
	for i, item := range items {
		if i > 0 {
			out += ","
		}
		out += item
	}
	return out
}
