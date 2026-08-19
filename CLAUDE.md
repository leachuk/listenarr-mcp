# CLAUDE.md

Guidance for Claude Code working in this repository.

## What this is

An MCP server, in Go, that exposes a [Listenarr](https://github.com/Listenarrs/Listenarr)
audiobook manager to AI assistants. It is deployed to the user's home Kubernetes
cluster and consumed from their Onyx AI chat.

The architecture deliberately mirrors
[jellyfin-mcp](https://github.com/jaredtrent/jellyfin-mcp) — same package layout,
same toolset-filter and confirmation-gate patterns, same dual stdio/HTTP
transport. **When adding anything, match that structure rather than inventing a
new one.** If you need to see the reference, clone it to a scratch dir; do not
vendor it.

## Commands

```bash
make check        # gofmt check + go vet + go test — run before any commit
make build        # binary into build/
make run          # stdio locally, sourcing .env

make docker-build # linux/amd64 image (the cluster's arch)
make docker-push  # publish to the local registry (see the skopeo note below)
make deploy       # build + push + patch the MCPServer onto the new tag

make k8s-status   # is the MCPServer Ready?
make k8s-logs     # tail the server container
```

Go is at `/opt/homebrew/bin/go` (brew, installed for this project). `skopeo` too.

## Layout

```
main.go                        cobra CLI, flag definitions, usage template
internal/listenarr/            everything that knows about Listenarr's HTTP API
  client.go                    HTTP client, /api/v1 prefixing, X-Api-Key auth
  client_interface.go          Client interface — mock against this, not the struct
  extract.go                   Listenarr JSON → compact map form
  metadata_add.go              the add-endpoint shape converter (see gotchas)
  types.go                     tool INPUT structs (jsonschema tags = tool docs)
  output_types.go              structured OUTPUT structs + converters
  helpers.go                   result builders, confirmation gate, formatters
internal/server/               transport, middleware, subscriptions, completions
  server.go                    server instructions live here — they matter a lot
internal/server/tools/         the 15 tools, one file per toolset
internal/server/resources/     resources + the four reference guides
internal/server/prompts/       guided workflow prompts
k8s/                           ToolHive MCPServer (primary) + plain/ alternative
```

## Listenarr API facts

Learned by reading the C# source; not documented anywhere convenient.

- **Routes** are `/api/v{version}/...`, default `v1`. The client prefixes this
  automatically — pass endpoints like `/library/1`, not `/api/v1/library/1`.
  Anything already starting with `/api/` passes through untouched.
- **Auth** is the `X-Api-Key` header (`Authorization: ApiKey <key>` also works).
- **Serialization** is ASP.NET Core web defaults: **camelCase** properties,
  enums as their **declared string names** (`"ImportBlocked"`, not an int), and
  **null properties omitted entirely**. Extractors must tolerate sparse maps.
- **List endpoints return bare JSON arrays**, not a `{items, total}` envelope —
  use `la.GetList`. The exception is `GET /history`, which returns
  `{history, total, limit, offset}`; `unwrapHistory` handles both shapes.
- **`GET /library` takes no query parameters** and returns the whole collection.
  All filtering in `listenarr_library action=list` is therefore client-side, in
  `filterLibrary`.
- **`BaseSearchResult.Author` is a C# alias of `Artist`**, so payloads may carry
  either or both. `ExtractMetadataResult` prefers `author`, falls back to `artist`.

## Gotchas that have already bitten

### 1. The add-endpoint shape mismatch

`GET /metadata/audible/{asin}` returns an `AudibleBookResponse`, where
`authors`, `narrators`, `genres`, and `series` are **object lists**
(`[{"name": "Andy Weir", "asin": "..."}]`). `POST /library/add` binds its
`metadata` field to `AudibleBookMetadata`, which wants **plain string lists**.

Posting the fetched document verbatim fails with:

```
API error 400: The JSON value could not be converted to System.String. Path: $.metadata.authors
```

`la.FlattenAudibleMetadata` does the conversion (Listenarr's own frontend does
the equivalent). It also maps `lengthMinutes`→`runtime`,
`releaseDate`→`publishedDate`/`publishYear`, and a single `isbn` string→a list.
It tolerates already-flat input. **Any new tool that posts metadata to Listenarr
must run it through this.**

### 2. Pushing images needs skopeo, not `docker push`

The registry at `192.168.0.129:30050` serves plain HTTP, and Docker Desktop's
Linux VM cannot route to that LAN address at all (`no route to host`, even with
`--network host`). The Mac itself reaches it fine. So the working path is
`docker save` → `skopeo copy --dest-tls-verify=false`, which is what
`make docker-push` does. Don't "fix" it back to `docker push`.

### 3. ToolHive replaces CMD, and runs the container over stdio

The MCPServer CR uses `transport: stdio` with a `streamable-http` proxy in
front. Setting `spec.args` **replaces** the image's
`CMD ["--http", "--addr", "0.0.0.0:8080"]` — which is what makes the server fall
back to stdio, exactly as ToolHive expects. **Never add `--http` to
`spec.args`**; you would end up with two HTTP servers fighting over the role.

## Cluster topology

| Thing | Where |
|---|---|
| kubectl context | `geekomk8s` — single Ubuntu node `geekom`, 192.168.0.129, **linux/amd64** |
| Registry | `192.168.0.129:30050` (plain HTTP NodePort) |
| Listenarr | **`books`** namespace — `http://listenarr.books.svc.cluster.local:4545` (NodePort 30545) |
| This server | `mcp` namespace, ToolHive `MCPServer/mcp-listenarr`, NodePort 30802 |
| Siblings | `mcp-jellyfin` (30801), `mcp-arr` (30800) — mirror their conventions |
| Secret | `mcp-listenarr-apikey`, single `api-key` entry |

Listenarr is **not** in `media` — that namespace holds the video *arr stack.
Validate manifests with `kubectl apply --dry-run=server` before claiming they work.

## Conventions to follow

**Tools dispatch on an `action` string** rather than proliferating tool names.
Unknown actions return `la.ErrUnknownAction(action, valid...)` and must not
reach the API.

**Descriptions are the product.** The model only sees tool/parameter
descriptions and the server instructions in `server.go`. The single most
important thing they convey is the three-way distinction that assistants
otherwise get wrong:

```
listenarr_library  action=list      → what the user ALREADY HAS
listenarr_search   action=metadata  → the Audible CATALOGUE → yields an ASIN
listenarr_search   action=indexers  → downloadable RELEASES → yields a download_reference
```

Preserve that framing when editing descriptions.

**Three safety layers, all of which must keep working:**

1. Registration filters — `--read-only` / `--disable-destructive` / `--toolsets`.
   A tool that is never registered cannot be called. New tools **must** be added
   to `ToolsetMap` and given correct annotations; `TestToolsetMapNamesMatchRegisteredTools`
   enforces the mapping.
2. Tool annotations — `AnnotReadOnly` / `AnnotWriteOp` / `AnnotWriteCreate` /
   `AnnotDestructive`.
3. `la.ConfirmationGate` — required for anything that starts a download,
   destroys data, or subscribes to a back catalogue. It tries MCP elicitation
   first and falls back to `confirm=true`.

**Credentials are masked on the way out** — indexer/download-client API keys via
`la.MaskToken`, and the settings blob via `redactSecrets` in `config.go`. Never
return a raw secret to the model.

**Errors should be actionable.** Use `la.ErrResultWithHint` and name the tool
that would resolve the situation (e.g. an expired `download_reference` → re-run
`listenarr_search action='indexers'`).

**Extractors return compact maps; list tools use them.** Detail-only fields
(description, genres, ISBNs, files, external links) belong in the `*Detail`
extractor so compact output stays small.

## Testing

The user asked explicitly: **don't go overboard on unit tests.** Cover real
behaviour and known regressions; skip exhaustive permutations.

Tests live in `package tools` and use:
- `newMockClient()` — records calls, replays canned JSON keyed `"METHOD /endpoint"`
- `callTool(t, mc, toolsets, name, args)` — drives a real MCP client/server over
  an in-memory transport, so registration, schema validation, and dispatch are
  all exercised

Note the mock does **not** JSON round-trip recorded request bodies, so a
`[]string` built in Go stays `[]string` there — assert with `la.ToStringSlice`
rather than `.([]any)`.

For end-to-end verification, run the binary against a throwaway fake Listenarr
HTTP server and drive it with raw JSON-RPC over stdio. That has caught more than
the unit tests have.

## Releasing

Bump the tag, build, push, patch the CR:

```bash
make deploy VERSION=0.1.2
```

Then update the image tag in `k8s/mcpserver.yaml`, `k8s/plain/deployment.yaml`,
and the table in `k8s/README.md` so the manifests match what is actually running.
