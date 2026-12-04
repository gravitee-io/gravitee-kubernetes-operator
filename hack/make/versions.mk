##@ 📌 Versions

# Kubernetes version of the envtest control plane and of the kubectl CI installs.
# The integration cluster (make start-cluster) is created by gck, whose embedded kind decides its
# node image: kindest/node:v1.37.0 for the GCK_VERSION below. A kind.nodeImage in the gck config pins another.
# KIND_VERSION is the kind CLI of make start-bare-cluster: it must ship a kindest/node image for K8S_VERSION.
# The Gateway API conformance cluster keeps its own versions (.circleci/config.yml).
K8S_VERSION ?= 1.37.0
KIND_VERSION ?= v0.33.0

# gck creates the integration cluster. The registry contexts are read from the same module version,
# so a bump moves the binary and the APIM, AM and backend definitions together.
# v1.7.0 is the first whose APIM contexts set the jwtSecret the 4.15 chart requires and restore the
# user, api1 and application1 in-memory users it dropped.
GCK_VERSION ?= v1.7.0

.PHONY: print-k8s-version
print-k8s-version: ## Print the Kubernetes version of envtest and kubectl
	@echo $(K8S_VERSION)

.PHONY: print-kind-version
print-kind-version: ## Print the kind CLI version
	@echo $(KIND_VERSION)

.PHONY: print-gck-version
print-gck-version: ## Print the gck version that creates the integration cluster
	@echo $(GCK_VERSION)
