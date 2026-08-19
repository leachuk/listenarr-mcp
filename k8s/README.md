# Kubernetes manifests

Two ways to run this. **The ToolHive manifests do not live here** — see below.

## ToolHive (what mcp-jellyfin and mcp-arr use) — manifests live in helm-media

The `MCPServer` that actually runs on this cluster is owned by the homelab
cluster repo, not this one:

```
/Users/stewart.leach/projects/personal/helm-media/mcp-listenarr/
  mcp-listenarr-mcpserver.yaml
  mcp-listenarr-nodeport.yaml
  mcp-listenarr-secret.example.yaml
  README.md
```

That directory is the **single source of truth** for the live object. It sits
alongside `mcp-arr/` and `mcp-jellyfin/`, which are deployed the same way, so
all three MCP servers are described in one place.

This repo used to carry a second copy of those manifests. Two files describing
one cluster resource meant whichever was applied last silently won, and they had
already drifted apart on `apiVersion` (`v1alpha1` here vs `v1beta1` there — the
cluster's storage version is `v1beta1`). They were removed rather than kept in
sync by hand.

Build and publish the image from here; deploy from helm-media:

```bash
make docker-build docker-push   # this repo: build + skopeo push to the registry
make k8s-apply                  # applies the helm-media manifests
make k8s-status
```

The `k8s-*` targets in the Makefile drive the helm-media directory via the
`MANIFESTS` variable — override it if that repo lives somewhere else:

```bash
make k8s-apply MANIFESTS=/path/to/helm-media/mcp-listenarr
```

`make deploy` builds, pushes, rewrites `image:` in the helm-media manifest, and
applies it — so the file and the cluster cannot drift.

Endpoint once ready:

```
http://mcp-mcp-listenarr-proxy.mcp.svc.cluster.local:8080/mcp
```

## Plain Kubernetes (`plain/`) — manifests do live here

For running without ToolHive. This is a genuinely different deployment (the
server serves streamable HTTP itself and does its own bearer-token auth), it is
not deployed on this cluster, and nothing in helm-media duplicates it — so it
stays here.

```bash
kubectl -n mcp create secret generic listenarr-mcp \
  --from-literal=LISTENARR_API_KEY='<listenarr api key>' \
  --from-literal=HTTP_TOKEN="$(openssl rand -hex 32)"

kubectl apply -f k8s/plain/
```

Clients then send `Authorization: Bearer <HTTP_TOKEN>` to `/mcp`. `/health` is
unauthenticated so probes can reach it.

Note this is the one place a version tag still has to be bumped by hand
(`plain/deployment.yaml`); `make deploy` only touches the ToolHive manifest.

## Cluster-specific values

| Thing | Value | Why |
|---|---|---|
| Listenarr URL | `http://listenarr.books.svc.cluster.local:4545` | Listenarr runs in the `books` namespace, not `media` |
| Namespace | `mcp` | Where ToolHive runs MCP servers here |
| Registry | `192.168.0.129:30050` | The node-local registry, `linux/amd64` |
| NodePort | `30802` | 30800 and 30801 are taken by mcp-arr and mcp-jellyfin |

The image tag is deliberately not listed here any more — it would be a fourth
place to forget to update. `make k8s-status` reports what is actually running.

`LISTENARR_URL` must be the in-cluster Service DNS name. Inside the MCP pod,
`localhost` is the MCP pod — not Listenarr. The NodePort (`30545`) works too but
routes out and back through the node for no reason.

## Health probes

`/health` reports only that the HTTP listener is up. It deliberately does *not*
check Listenarr connectivity: a Listenarr outage should surface as a tool error
the assistant can explain, not as a restart loop on this pod.

To check the Listenarr side, call the `listenarr_system` tool with
`action="ping"` — it distinguishes "cannot reach Listenarr" from "reached it but
the API key was rejected".
