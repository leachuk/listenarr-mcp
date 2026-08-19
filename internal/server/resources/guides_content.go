package resources

const guideGettingStarted = `# Listenarr: how the pieces fit

Listenarr automates an audiobook collection. Five moving parts:

1. **The catalogue** (Audible / Audnexus) — the source of metadata. Every book is
   identified by an **ASIN**. Searching the catalogue costs nothing and changes
   nothing.
2. **The library** — the books Listenarr is managing for you. A library entry can
   exist with no file yet ("wanted"), which is how Listenarr knows to keep looking.
3. **Indexers** — torrent and NZB trackers Listenarr searches for actual
   downloadable releases. Nothing can be downloaded if no indexer is enabled.
4. **Download clients** — qBittorrent, Transmission, SABnzbd, NZBGet. Listenarr
   hands releases to these; they do the transferring.
5. **Root folders** — where finished audiobooks land on disk.

## The order things happen in

    catalogue search  →  add to library  →  indexer search  →  download client  →  import  →  root folder
    (find the ASIN)      (create entry)     (find a release)   (transfer)         (organise)  (final home)

Each stage can fail independently, which is why troubleshooting means finding
*which* stage stalled. See the troubleshooting guide.

## What "monitored" means

A monitored book is one Listenarr will keep searching for until it has a file.
Unmonitoring does not delete anything — it just stops the searching. Monitoring
an **author** or a **series** is a standing subscription: new releases get added
automatically as they appear in the catalogue.
`

const guideAddingBooks = `# Adding a book, end to end

## 1. Find it in the catalogue

    listenarr_search action="intelligent" query="Project Hail Mary Andy Weir"

Use ` + "`intelligent`" + ` when the user's phrasing is loose — it fuzzy-matches and
returns a ` + "`match_score`" + `. Use ` + "`metadata`" + ` for a straightforward lookup.

Show the candidates to the user. Do not guess which one they meant: editions,
abridgements, and regional releases all look similar and have different ASINs.

## 2. Add it

    listenarr_library_add asin="B08G9PRS1K" monitored=true

Listenarr fetches the full metadata itself; the ASIN is all it needs. Pass
` + "`quality_profile_id`" + ` if the user cares about format — list the options with
` + "`listenarr_config action=\"quality_profiles\"`" + ` first.

## 3. Get a file for it

Two routes:

**Automatic** — let Listenarr pick:

    listenarr_download_grab action="auto" audiobook_id=42 confirm=true

**Manual** — let the user pick the release:

    listenarr_search action="indexers" query="Project Hail Mary"
    listenarr_download_grab action="send" download_reference="<from the result>" confirm=true

The ` + "`download_reference`" + ` is opaque and short-lived. Pass it back verbatim; if
it is rejected as expired, search again and use the fresh one.

Setting ` + "`auto_search=true`" + ` on ` + "`listenarr_library_add`" + ` collapses steps 2 and 3,
but it starts a real download without showing the user what was picked — prefer
the explicit route unless they asked for it.

## 4. Watch it land

    listenarr_downloads action="active"

Once the transfer completes Listenarr imports the files into a root folder. If a
download sits at Completed but never becomes a library file, see the
troubleshooting guide — that is the import stage failing, not the download.

## Filling a series

    listenarr_metadata action="series_books" name="The Expanse"
    listenarr_library action="list" series="The Expanse"

The difference between those two lists is what is missing.
`

const guideTroubleshooting = `# Troubleshooting

Work the pipeline in order. Each stage has its own failure mode.

## Nothing responds at all

    listenarr_system action="ping"

This separates the two very different failures:

- **Cannot reach Listenarr** — ` + "`LISTENARR_URL`" + ` is wrong or the service is down.
  In Kubernetes this must be the in-cluster Service DNS name
  (` + "`http://listenarr.<namespace>.svc.cluster.local:4545`" + `), never ` + "`localhost`" + ` —
  localhost inside the MCP pod is the MCP pod.
- **Reached it, key rejected** — ` + "`LISTENARR_API_KEY`" + ` is wrong. Read the current
  key from Listenarr's Settings → General.

## A catalogue search finds nothing

- Try ` + "`action=\"intelligent\"`" + ` with ` + "`fuzzy_threshold=0.5`" + ` — the default 0.7 is
  strict about title containment.
- Check the ` + "`region`" + `. A book listed only on Audible UK will not appear in a
  ` + "`us`" + ` search.

## An indexer search finds nothing

    listenarr_indexers action="enabled"

If that list is empty, nothing is being searched at all. If it is not empty:

    listenarr_indexers action="test" id=<id>

A failing test means a bad URL, a bad API key, or a tracker that is down. Test
each one — a single broken indexer can quietly cut your results in half.

## A download never starts

    listenarr_config action="download_clients"

At least one must be enabled. If the grab itself was rejected, the error text
distinguishes the cases: a 409 means a download for that book is already active,
and a 410 means the ` + "`download_reference`" + ` expired.

## A download completes but the book never appears

This is the import stage, and it is the most common real failure.

    listenarr_downloads action="list" status="ImportBlocked"

Read ` + "`import_block_reason`" + ` and ` + "`import_block_messages`" + ` — they say exactly what
stopped it. Usual causes:

- **Path mapping** — Listenarr and the download client disagree about where the
  finished files are. Common when they run in separate containers with different
  volume mounts.
- **Permissions** — Listenarr cannot write to the root folder. Check ` + "`PUID`" + `/
  ` + "`PGID`" + `/` + "`UMASK`" + ` on the Listenarr container.
- **Disk full** — ` + "`listenarr_system action=\"storage\"`" + `.
- **Unsupported format** — the release is not audio Listenarr can import.

Once the cause is fixed, retry rather than re-download:

    listenarr_download_manage action="retry_import" id="<download id>"

## Finding out what actually happened

    listenarr_history action="by_audiobook" audiobook_id=42
    listenarr_history action="details" id=<history id>

` + "`details`" + ` expands one event into every attempt in the same workflow. The real
error is usually in there rather than in the summary.

    listenarr_system action="logs" level="Error"
`

const guideKubernetes = `# Running this MCP server in Kubernetes

## Transport

Use HTTP mode. stdio requires a process the client can spawn, which does not fit
a long-lived pod:

    listenarr-mcp --http --addr 0.0.0.0:8080 --http-token <secret>

The MCP endpoint is ` + "`POST /mcp`" + `; ` + "`/health`" + ` is unauthenticated and is what your
liveness and readiness probes should hit.

A bearer token is **required** when binding anything other than localhost — the
server refuses to start without one. Anyone who can reach the endpoint can drive
every enabled tool.

## Reaching Listenarr

Point ` + "`LISTENARR_URL`" + ` at the in-cluster Service:

    LISTENARR_URL=http://listenarr.media.svc.cluster.local:4545

Not ` + "`localhost`" + `, and not the NodePort you use from your laptop — inside the
cluster the Service DNS name is both shorter-lived-IP-proof and correct.

## Credentials

Both secrets belong in a Secret, never in the Deployment spec:

- ` + "`LISTENARR_API_KEY`" + ` — Listenarr's own API key
- ` + "`HTTP_TOKEN`" + ` — the bearer token clients present to this server

## Limiting what the AI can do

Two flags worth knowing:

- ` + "`--read-only`" + ` registers only tools that cannot change anything. Good default
  for a shared or experimental deployment.
- ` + "`--disable-destructive`" + ` allows writes but drops deletes and cancellations.
- ` + "`--toolsets library,search,system`" + ` registers only the groups named.

These are enforced at registration time: a tool that is not registered cannot be
called, regardless of what the model tries.
`
