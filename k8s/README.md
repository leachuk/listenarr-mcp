# Kubernetes manifests

Two ways to run this, matching the two things that exist on this cluster.

## ToolHive (what mcp-jellyfin and mcp-arr use)

`mcpserver.yaml` creates a `toolhive.stacklok.dev/v1alpha1` MCPServer in the
`mcp` namespace. ToolHive runs the container over **stdio** and puts its own
streamable-HTTP proxy in front on port 8080.

That is why `spec.args` does **not** include `--http`. Setting `args` replaces
the image's `CMD` (`--http --addr 0.0.0.0:8080`), which leaves the server on its
default stdio transport — exactly what ToolHive expects. Adding `--http` here
would give you two HTTP servers arguing over the same role.

```bash
# The secret must exist before the MCPServer.
kubectl -n mcp create secret generic mcp-listenarr-apikey \
  --from-literal=api-key='<listenarr api key>'

kubectl apply -f k8s/mcpserver.yaml
kubectl apply -f k8s/nodeport.yaml      # optional, NodePort 30802

kubectl -n mcp get mcpserver mcp-listenarr
```

Endpoint once ready:

```
http://mcp-mcp-listenarr-proxy.mcp.svc.cluster.local:8080/mcp
```

## Plain Kubernetes (`plain/`)

For running without ToolHive. Here the server serves streamable HTTP itself and
does its own bearer-token auth.

```bash
kubectl -n mcp create secret generic listenarr-mcp \
  --from-literal=LISTENARR_API_KEY='<listenarr api key>' \
  --from-literal=HTTP_TOKEN="$(openssl rand -hex 32)"

kubectl apply -f k8s/plain/
```

Clients then send `Authorization: Bearer <HTTP_TOKEN>` to `/mcp`. `/health` is
unauthenticated so probes can reach it.

## Cluster-specific values baked into these manifests

| Thing | Value | Why |
|---|---|---|
| Listenarr URL | `http://listenarr.books.svc.cluster.local:4545` | Listenarr runs in the `books` namespace, not `media` |
| Namespace | `mcp` | Where ToolHive runs MCP servers here |
| Image | `192.168.0.129:30050/listenarr-mcp:0.1.0` | The node-local registry, `linux/amd64` |
| NodePort | `30802` | 30800 and 30801 are taken by mcp-arr and mcp-jellyfin |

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
