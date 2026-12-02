##@ 💻 Development

# gck runs from its module at GCK_VERSION unless GCK names another binary (e.g. GCK=gck).
GCK ?= go run github.com/gravitee-io-labs/gck@$(GCK_VERSION)
LICENSE_FILE ?= $(HOME)/opt/gravitee/license.key

.PHONY: start-cluster
start-cluster: ## Create the integration kind cluster with gck: APIM, AM as DCR provider, test backends (DBLESS=true: DB-less gateway only)
	@GCK="$(GCK)" GCK_VERSION=$(GCK_VERSION) LICENSE_FILE=$(LICENSE_FILE) npx zx ./hack/scripts/start-cluster.mjs

.PHONY: start-cluster-ui
start-cluster-ui: ## Same as start-cluster, with the APIM and AM consoles
	@APIM_UI=true GCK="$(GCK)" GCK_VERSION=$(GCK_VERSION) LICENSE_FILE=$(LICENSE_FILE) npx zx ./hack/scripts/start-cluster.mjs

.PHONY: start-bare-cluster
start-bare-cluster: ## Start a plain kind cluster (no Gravitee pods)
	kind create cluster --name gravitee --image kindest/node:v$(K8S_VERSION)

.PHONY: start-conformance-cluster
start-conformance-cluster: ## Init and start a local cluster for gateway-api conformance tests
	kind create cluster --config hack/kind/kind.conformance.yaml

.PHONY: delete-cluster
delete-cluster: ## Delete the local gravitee cluster, with the gck mirrors and preload registry
	@$(GCK) delete gravitee

.PHONY: use-cluster
use-cluster: ## Switch current kubectl context to local cluster
	@kubectl config use-context kind-gravitee

.PHONY: cluster-admin
cluster-admin: ## Gain a kubernetes context with admin role on the local cluster
	@kubectl config use-context kind-gravitee
	@npx zx ./hack/scripts/create-cluster-admin-sa.mjs
ifndef ignore-not-found
  ignore-not-found = false
endif

.PHONY: install
install: ## Install CRDs into the current cluster
	@kubectl apply -f crds/gravitee.io

.PHONY: install-std-gateway-api
install-gateway-api: ## Install gateway-api CRDs into the current cluster
	@kubectl apply -f crds/kubernetes.io/gateway-api/standard

.PHONY: uninstall
uninstall: ## Uninstall CRDs from the current cluster
	@kubectl delete -f crds/gravitee.io

.PHONY: install-std-gateway-api
uninstall-gateway-api: ## Install gateway-api CRDs into the current cluster
	@kubectl delete -f crds/kubernetes.io/gateway-api/standard

.PHONY: run
run: ## Run a controller from your host
	@APPLY_CRDS=true APPLY_GATEWAY_API_CRDS=true ENABLE_GATEWAY_API=true GATEWAY_API_MATCH_ACROSS_ROUTES=true GATEWAY_API_SKIP_API_DEFINITION=true go run ./main.go

.PHONY: cloud-provider-kind
cloud-lb: ## Run a local cloud load balancer service (cloud-provider-kind)
ifeq ($(shell uname),Darwin)
	@sudo go tool cloud-provider-kind
else
	NET_MODE=host docker compose -f hack/kind/cloud-provider/compose.yaml up -d
endif

.PHONY: metallb
metallb: ## Install MetalLB load balancer in the kind cluster
	@npx zx ./hack/scripts/install-metallb.mjs

.PHONY: kind-load-gateway
kind-load-gateway: ## Load the gateway image into the kind cluster
	@npx zx ./hack/scripts/kind-load-gateway.mjs