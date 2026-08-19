package server

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
	"listenarr-mcp/internal/server/prompts"
	"listenarr-mcp/internal/server/resources"
	"listenarr-mcp/internal/server/tools"
)

// version is set at build time via -ldflags.
var version = "dev"

// Config holds the CLI configuration passed from main.
type Config struct {
	Toolsets           string
	ReadOnly           bool
	DisableDestructive bool
	HTTPMode           bool
	HTTPAddr           string
	HTTPToken          string
}

// ToolsetNames returns the available toolset names and their tools.
// Used by the CLI usage printer.
func ToolsetNames() map[string][]string {
	return tools.ToolsetMap
}

// Run initialises the MCP server and starts the selected transport.
func Run(cfg Config) {
	client := la.NewListenarrClient()

	tracker := &subscriptionTracker{}
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "listenarr",
		Title:   "Listenarr Audiobook Manager",
		Version: version,
	}, &mcp.ServerOptions{
		Instructions:       serverInstructions(),
		CompletionHandler:  completionHandler(client),
		SubscribeHandler:   subscribeHandler(tracker),
		UnsubscribeHandler: unsubscribeHandler(tracker),
	})

	// Add middleware for timing and MCP log notifications
	srv.AddReceivingMiddleware(timingAndLoggingMiddleware())

	// Build tool filter from CLI flags
	enabled := tools.BuildToolFilter(cfg.Toolsets, cfg.ReadOnly, cfg.DisableDestructive)

	// Register all components
	resources.RegisterResources(srv, client)
	prompts.RegisterPrompts(srv, client)
	tools.RegisterTools(srv, client, enabled)

	// Start resource subscription poller
	pollerCtx, pollerCancel := context.WithCancel(context.Background())
	defer pollerCancel()
	startResourcePoller(pollerCtx, srv, client, tracker)

	// Run via selected transport
	if cfg.HTTPMode {
		runHTTP(srv, cfg.HTTPAddr, cfg.HTTPToken)
	} else {
		runStdio(srv)
	}
}

func serverInstructions() string {
	now := time.Now()
	return fmt.Sprintf(`Current server date/time: %s (use this as "today" for any date calculations).

You are connected to a live Listenarr server — the user's automated audiobook collection manager (the audiobook equivalent of Sonarr/Radarr). This IS their library. When they ask what audiobooks they have, what is downloading, what is missing from a series, or ask you to find and get a book, USE THESE TOOLS. Never say you lack access or ask for credentials. Even if the user never says "Listenarr", any request about their audiobooks, downloads, or listening backlog goes through these tools.

THE MOST IMPORTANT DISTINCTION — two different kinds of "search":
- listenarr_search action="metadata"/"intelligent" searches the Audible CATALOGUE. This is how you find a book the user does not have yet. Results carry an ASIN, which listenarr_library_add consumes.
- listenarr_search action="indexers" searches torrent/NZB INDEXERS for downloadable releases. Results carry a download_reference, which listenarr_download_grab consumes.
- listenarr_library action="list" reads what the user ALREADY HAS. Use this before searching anywhere — a book they own does not need to be found again.
Confusing these three wastes calls and confuses the user. Pick deliberately.

The pipeline, in order:
    catalogue search → listenarr_library_add → indexer search → listenarr_download_grab → import → root folder

IMPORTANT — safety rules for write operations:
- Before any tool that changes data (adding books, grabbing downloads, editing or deleting library entries, monitoring an author or series), describe the intended action and get explicit confirmation from the user first.
- Tools that start downloads or destroy data require confirm=true. Without it they return a warning — show that warning to the user rather than silently retrying with confirm=true.
- listenarr_download_grab starts a REAL download consuming bandwidth and tracker ratio. Show the user the release (title, size, seeders, indexer) before confirming.
- listenarr_monitoring monitor_author/monitor_series with monitor_existing=true can queue an entire back catalogue at once. Say how many books that is before confirming.
- listenarr_library_delete with delete_files=true permanently erases audio files. Name the exact titles before confirming.

Key conventions:
- Audiobook IDs are integers from listenarr_library. ASINs are Audible's catalogue identifiers. Download IDs are GUID strings. They are not interchangeable.
- Compact vs. detailed: list-style results omit description, genres, tags, ISBNs, per-file details, and external links. Those come only from listenarr_library action="get". Do not conclude metadata is missing from a compact result.
- download_reference values are opaque and expire quickly. Pass them back verbatim and re-search if one is rejected.
- Troubleshoot in pipeline order: listenarr_system action="ping" → health → the stage that failed. A stuck import is diagnosed by import_block_reason, not by guessing.
- Regions matter for catalogue lookups. A book listed only on Audible UK will not appear in a "us" search.

Resources (quick lookups with no tool call):
- listenarr://library, listenarr://library/wanted, listenarr://audiobooks/{id}
- listenarr://downloads/active, listenarr://queue, listenarr://history/recent
- listenarr://system/info, listenarr://system/health, listenarr://system/storage
- listenarr://rootfolders, listenarr://qualityprofiles, listenarr://indexers
- Guides: %s

External links: when showing a book's details from listenarr_library action="get", include the external_urls (Audible, Amazon, OpenLibrary) so the user can open the catalogue page.`,
		now.Format("2006-01-02 15:04 MST"),
		strings.Join(resources.GuideURIs(), ", "))
}

// runStdio runs the server over stdin/stdout — the transport used when a client
// spawns this binary as a subprocess.
func runStdio(server *mcp.Server) {
	transport := &mcp.StdioTransport{}
	if err := server.Run(context.Background(), transport); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// runHTTP runs the server as a Streamable HTTP endpoint. This is the transport
// to use in Kubernetes, where there is no client to spawn a subprocess.
func runHTTP(server *mcp.Server, addr, token string) {
	handler := mcp.NewStreamableHTTPHandler(
		func(r *http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{
			SessionTimeout: 30 * time.Minute,
			Logger:         slog.Default(),
		},
	)

	// Defense-in-depth against cross-site tool execution: reject browser
	// cross-site POSTs by checking Origin / Sec-Fetch-Site. Non-browser clients
	// send neither header and pass through unaffected.
	crossOrigin := http.NewCrossOriginProtection()

	mux := http.NewServeMux()
	mux.Handle("/mcp", bearerAuth(crossOrigin.Handler(handler), token))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	srv := &http.Server{Addr: addr, Handler: mux}

	// Signal handling for graceful shutdown (HTTP-only — stdio must never have this)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP shutdown error: %v", err)
		}
	}()

	if token == "" && !strings.HasPrefix(addr, "127.0.0.1") && !strings.HasPrefix(addr, "localhost") {
		log.Fatalf("FATAL: --http-token is required when listening on non-localhost address %s", addr)
	}
	if token == "" {
		log.Printf("WARNING: HTTP mode without --http-token — MCP endpoint has no authentication (localhost only)")
	}
	log.Printf("Listenarr MCP server listening on %s (HTTP)", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		stop()
		log.Fatalf("server error: %v", err)
	}
	stop()
}

// bearerAuth wraps an http.Handler with bearer token authentication.
// If token is empty, the handler is returned unwrapped (no auth).
func bearerAuth(next http.Handler, token string) http.Handler {
	if token == "" {
		return next
	}
	expected := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actual := []byte(r.Header.Get("Authorization"))
		if subtle.ConstantTimeCompare(actual, expected) != 1 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// completionHandler provides auto-completion for prompt arguments and resource
// template URIs. Series and author names come from the live library, so the
// suggestions are things the user actually has.
func completionHandler(client la.Client) func(context.Context, *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
	promptCompletions := map[string]map[string][]string{
		"find-and-add":  {"download": {"yes", "no"}},
		"follow-author": {"backfill": {"yes", "no"}},
	}

	return func(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
		ref := req.Params.Ref
		if ref == nil {
			return &mcp.CompleteResult{}, nil
		}

		var values []string

		switch ref.Type {
		case "ref/prompt":
			if argMap, ok := promptCompletions[ref.Name]; ok {
				if candidates, ok := argMap[req.Params.Argument.Name]; ok {
					values = candidates
				}
			}
			// Series and author arguments complete from the live library.
			switch req.Params.Argument.Name {
			case "series":
				values = libraryFieldValues(ctx, client, "series")
			case "author":
				values = libraryAuthors(ctx, client)
			case "title":
				values = libraryFieldValues(ctx, client, "title")
			}

		case "ref/resource":
			if strings.HasPrefix(ref.URI, "listenarr://audiobooks/") {
				books, err := la.GetList(ctx, client, "/library", nil)
				if err != nil {
					return &mcp.CompleteResult{}, nil
				}
				for _, b := range books {
					if id := la.GetInt(b, "id"); id > 0 {
						values = append(values, la.SanitizeIntID(id))
					}
				}
			}
		}

		filtered := la.FilterPrefix(values, req.Params.Argument.Value)
		// Ensure non-nil slice so JSON marshals to [] instead of null
		if filtered == nil {
			filtered = []string{}
		}

		return &mcp.CompleteResult{
			Completion: mcp.CompletionResultDetails{
				Values:  filtered,
				HasMore: false,
				Total:   len(filtered),
			},
		}, nil
	}
}

// libraryFieldValues returns the distinct non-empty values of one string field
// across the library.
func libraryFieldValues(ctx context.Context, client la.Client, field string) []string {
	books, err := la.GetList(ctx, client, "/library", nil)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, b := range books {
		if v := la.GetString(b, field); v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// libraryAuthors returns the distinct authors across the library. Authors is a
// list per book, so it needs its own flattening rather than libraryFieldValues.
func libraryAuthors(ctx context.Context, client la.Client) []string {
	books, err := la.GetList(ctx, client, "/library", nil)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, b := range books {
		for _, a := range la.ToStringSlice(b["authors"]) {
			if a != "" && !seen[a] {
				seen[a] = true
				out = append(out, a)
			}
		}
	}
	return out
}
