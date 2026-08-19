BINARY  := listenarr-mcp
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# The local k8s registry this image is published to, and the platform the
# cluster nodes run (checked against the registry: linux/amd64).
REGISTRY  ?= 192.168.0.129:30050
NAMESPACE ?= mcp

# The ToolHive manifests are owned by the helm-media repo, not this one - one
# cluster resource, one file. See k8s/README.md. Override if it lives elsewhere.
MANIFESTS ?= $(CURDIR)/../helm-media/mcp-listenarr
MCPSERVER := $(MANIFESTS)/mcp-listenarr-mcpserver.yaml
NODEPORT  := $(MANIFESTS)/mcp-listenarr-nodeport.yaml
IMAGE    := $(REGISTRY)/$(BINARY)
PLATFORM ?= linux/amd64
TARBALL  := build/$(BINARY)-$(VERSION).tar

GO_BUILD_FLAGS := -trimpath -ldflags="-s -w -X listenarr-mcp/internal/server.version=$(VERSION)"

.PHONY: build test vet fmt check clean run docker-build docker-push deploy \
        k8s-apply k8s-secret k8s-delete k8s-status k8s-logs registry-tags help

## help: Show available targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'

## build: Compile the binary for this machine
build:
	mkdir -p build
	go build $(GO_BUILD_FLAGS) -o build/$(BINARY) .

## test: Run all tests
test:
	go test ./...

## vet: Static analysis
vet:
	go vet ./...

## fmt: Format all Go sources
fmt:
	gofmt -w .

## check: Run fmt check, vet, and tests together
check:
	@test -z "$$(gofmt -l .)" || (echo "unformatted files:"; gofmt -l .; exit 1)
	go vet ./...
	go test ./...

## run: Run locally over stdio (reads LISTENARR_* from .env if present)
run: build
	@set -a; [ -f .env ] && . ./.env; set +a; ./build/$(BINARY)

## docker-build: Build the image for the cluster's platform
docker-build:
	docker buildx build \
		--platform $(PLATFORM) \
		--build-arg VERSION=$(VERSION) \
		--build-arg REVISION=$$(git rev-parse HEAD 2>/dev/null || echo unknown) \
		-t $(IMAGE):$(VERSION) \
		-t $(IMAGE):latest \
		--load .

## docker-push: Push both tags to the local registry
# Pushed with skopeo rather than `docker push`: the registry serves plain HTTP,
# and Docker Desktop's VM cannot route to the LAN address the registry lives on.
# skopeo runs natively on the host, which can, and --dest-tls-verify=false stops
# it from insisting on HTTPS.
docker-push:
	@mkdir -p build
	docker save $(IMAGE):$(VERSION) -o $(TARBALL)
	skopeo copy --dest-tls-verify=false docker-archive:$(TARBALL) docker://$(IMAGE):$(VERSION)
	skopeo copy --dest-tls-verify=false docker-archive:$(TARBALL) docker://$(IMAGE):latest
	rm -f $(TARBALL)

## deploy: Build, push, bump the manifest's image tag, and apply it
# Rewrites `image:` in the helm-media manifest and applies THAT, rather than
# patching the live object directly - patching left the file claiming an old tag
# while the cluster ran a new one, with no way to tell from either repo.
deploy: docker-build docker-push
	@test -f $(MCPSERVER) || { echo "not found: $(MCPSERVER)"; echo "set MANIFESTS=/path/to/helm-media/mcp-listenarr"; exit 1; }
	sed -i '' -E 's|^([[:space:]]*image:[[:space:]]*).*$$|\1$(IMAGE):$(VERSION)|' $(MCPSERVER)
	kubectl apply -f $(MCPSERVER)
	kubectl -n $(NAMESPACE) rollout status deployment/mcp-listenarr --timeout=120s
	@echo "manifest updated to $(IMAGE):$(VERSION) - commit it in the helm-media repo"

## k8s-apply: Create the MCPServer (the api-key secret must exist first)
k8s-apply:
	@test -f $(MCPSERVER) || { echo "not found: $(MCPSERVER)"; echo "set MANIFESTS=/path/to/helm-media/mcp-listenarr"; exit 1; }
	kubectl apply -f $(MCPSERVER)
	kubectl apply -f $(NODEPORT)

## k8s-secret: Create the API key secret interactively
k8s-secret:
	@read -r -s -p "Listenarr API key: " key; echo; \
	kubectl -n $(NAMESPACE) create secret generic mcp-listenarr-apikey \
		--from-literal=api-key="$$key" --dry-run=client -o yaml | kubectl apply -f -

## k8s-delete: Remove the MCPServer and its nodeport
k8s-delete:
	kubectl delete -f $(NODEPORT) --ignore-not-found
	kubectl delete -f $(MCPSERVER) --ignore-not-found

## k8s-status: Show the MCPServer's state and endpoint
k8s-status:
	kubectl -n $(NAMESPACE) get mcpserver mcp-listenarr

## registry-tags: List the tags currently in the local registry
registry-tags:
	@curl -s http://$(REGISTRY)/v2/$(BINARY)/tags/list; echo

## k8s-logs: Tail the server's logs
k8s-logs:
	kubectl -n $(NAMESPACE) logs -f -l toolhive-name=mcp-listenarr --tail=100

## clean: Remove build artifacts
clean:
	rm -rf build/
