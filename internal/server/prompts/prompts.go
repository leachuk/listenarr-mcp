package prompts

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

func RegisterPrompts(server *mcp.Server, _ la.Client) {

	// --- find-and-add ---
	server.AddPrompt(&mcp.Prompt{
		Name:        "find-and-add",
		Description: "Find an audiobook in the catalogue and add it to the library",
		Arguments: []*mcp.PromptArgument{
			{Name: "title", Description: "Book title, author, or both", Required: true},
			{Name: "download", Description: "Also search indexers and grab it: yes or no"},
		},
	}, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		title := req.Params.Arguments["title"]
		download := strings.EqualFold(req.Params.Arguments["download"], "yes")

		instruction := fmt.Sprintf(
			"Help me add %q to my audiobook library. Follow these steps:\n"+
				"1. Check whether it is already there — listenarr_library action=\"list\" query=%q\n"+
				"2. If not, search the catalogue — listenarr_search action=\"intelligent\" query=%q\n"+
				"3. Show me the candidates with their author, narrator, year, runtime, and ASIN. "+
				"Editions and abridgements look alike, so let me pick rather than choosing for me\n"+
				"4. Add the one I choose — listenarr_library_add with its asin",
			title, title, title)

		if download {
			instruction += "\n5. Then search indexers for it — listenarr_search action=\"indexers\"\n" +
				"6. Show me the releases with size, seeders, format, and indexer, and let me pick\n" +
				"7. Grab the one I choose — listenarr_download_grab action=\"send\" with its download_reference and confirm=true\n" +
				"8. Confirm it started — listenarr_downloads action=\"active\""
		} else {
			instruction += "\n5. Tell me it was added and offer to search for a download, but do not grab anything yet"
		}

		return &mcp.GetPromptResult{
			Description: "Find and add an audiobook",
			Messages: []*mcp.PromptMessage{{
				Role:    "user",
				Content: &mcp.TextContent{Text: instruction},
			}},
		}, nil
	})

	// --- whats-downloading ---
	server.AddPrompt(&mcp.Prompt{
		Name:        "whats-downloading",
		Description: "Status of everything currently in flight, and anything that stalled",
	}, func(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		instruction := "Show me what my audiobook downloader is doing right now. Gather in parallel:\n" +
			"- listenarr_downloads action=\"active\" — transfers in progress\n" +
			"- listenarr_downloads action=\"list\" status=\"ImportBlocked\" — finished but not imported\n" +
			"- listenarr_downloads action=\"list\" status=\"Failed\" — outright failures\n\n" +
			"Then present:\n" +
			"1. What is downloading, with progress and size\n" +
			"2. Anything blocked or failed, with the import_block_reason or error explaining why\n" +
			"3. For each stuck item, what would unstick it — but do not act without asking me first\n" +
			"If nothing is in any of those states, just say everything is quiet."

		return &mcp.GetPromptResult{
			Description: "Download status",
			Messages: []*mcp.PromptMessage{{
				Role:    "user",
				Content: &mcp.TextContent{Text: instruction},
			}},
		}, nil
	})

	// --- finish-series ---
	server.AddPrompt(&mcp.Prompt{
		Name:        "finish-series",
		Description: "Work out which books in a series are missing from the library",
		Arguments: []*mcp.PromptArgument{
			{Name: "series", Description: "Series name", Required: true},
		},
	}, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		series := req.Params.Arguments["series"]
		instruction := fmt.Sprintf(
			"Work out what I am missing from the %q series. Steps:\n"+
				"1. Get the full series from the catalogue — listenarr_metadata action=\"series_books\" name=%q\n"+
				"2. Get what I already have — listenarr_library action=\"list\" series=%q\n"+
				"3. Compare by ASIN where possible, falling back to title and series number. "+
				"Note that a book can be in my library under a slightly different title\n"+
				"4. Present the series in reading order, marking each book: have it, wanted (in the library but no file), or missing entirely\n"+
				"5. Offer to add the missing ones — but list exactly what you would add and wait for me to agree first",
			series, series, series)

		return &mcp.GetPromptResult{
			Description: "Find gaps in a series",
			Messages: []*mcp.PromptMessage{{
				Role:    "user",
				Content: &mcp.TextContent{Text: instruction},
			}},
		}, nil
	})

	// --- library-health ---
	server.AddPrompt(&mcp.Prompt{
		Name:        "library-health",
		Description: "Overall check: connectivity, indexers, clients, disk space, and recent failures",
	}, func(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		instruction := "Give my Listenarr instance a health check. Gather:\n" +
			"1. listenarr_system action=\"ping\" first — if that fails, stop and report it, everything else will fail too\n" +
			"Then in parallel:\n" +
			"- listenarr_system action=\"health\" — download clients and external APIs\n" +
			"- listenarr_system action=\"storage\" — free space per root folder\n" +
			"- listenarr_indexers action=\"list\" — how many exist and how many are enabled\n" +
			"- listenarr_config action=\"download_clients\" — how many are enabled\n" +
			"- listenarr_downloads action=\"list\" status=\"ImportBlocked\" — stuck imports\n" +
			"- listenarr_system action=\"logs\" level=\"Error\" limit=50 — recent errors\n\n" +
			"Report as: what is healthy, what needs attention, and what is broken. " +
			"Call out specifically: zero enabled indexers, zero enabled download clients, a root folder under 20 GB free, " +
			"and any download blocked for more than a day. Recommend fixes, do not apply them."

		return &mcp.GetPromptResult{
			Description: "Health check",
			Messages: []*mcp.PromptMessage{{
				Role:    "user",
				Content: &mcp.TextContent{Text: instruction},
			}},
		}, nil
	})

	// --- follow-author ---
	server.AddPrompt(&mcp.Prompt{
		Name:        "follow-author",
		Description: "Subscribe to an author so new releases are added automatically",
		Arguments: []*mcp.PromptArgument{
			{Name: "author", Description: "Author name", Required: true},
			{Name: "backfill", Description: "Also add their existing back catalogue: yes or no"},
		},
	}, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		author := req.Params.Arguments["author"]
		backfill := strings.EqualFold(req.Params.Arguments["backfill"], "yes")

		instruction := fmt.Sprintf(
			"Set up monitoring for %q. Steps:\n"+
				"1. Check the current state — listenarr_monitoring action=\"author_status\" name=%q. "+
				"If they are already monitored, say so and stop\n"+
				"2. Show me their catalogue — listenarr_metadata action=\"author_books\" name=%q — "+
				"and tell me how many books that is and how many I already have\n",
			author, author, author)

		if backfill {
			instruction += "3. Tell me explicitly how many books would be added and downloaded if I backfill the whole catalogue. " +
				"That can be a lot of downloads at once — make sure I understand the scale before I agree\n" +
				"4. Only once I have agreed, call listenarr_monitoring action=\"monitor_author\" with monitor_existing=true and confirm=true"
		} else {
			instruction += "3. Ask me to confirm, then call listenarr_monitoring action=\"monitor_author\" with confirm=true. " +
				"Leave monitor_existing off so only future releases are added"
		}

		return &mcp.GetPromptResult{
			Description: "Follow an author",
			Messages: []*mcp.PromptMessage{{
				Role:    "user",
				Content: &mcp.TextContent{Text: instruction},
			}},
		}, nil
	})

	// --- diagnose-stuck-download ---
	server.AddPrompt(&mcp.Prompt{
		Name:        "diagnose-stuck-download",
		Description: "Find out why a download finished but never made it into the library",
		Arguments: []*mcp.PromptArgument{
			{Name: "title", Description: "Title of the book that is stuck"},
		},
	}, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		title := req.Params.Arguments["title"]
		target := "the stuck downloads"
		if title != "" {
			target = fmt.Sprintf("%q", title)
		}

		instruction := fmt.Sprintf(
			"Work out why %s never landed in my library. Steps:\n"+
				"1. listenarr_downloads action=\"list\" status=\"ImportBlocked\", then again with status=\"Failed\" — find the record\n"+
				"2. Read its import_block_reason and import_block_messages. That is usually the whole answer\n"+
				"3. listenarr_history action=\"by_audiobook\" with its audiobook_id, then listenarr_history action=\"details\" "+
				"on the relevant event — the real error is often only in the per-attempt detail\n"+
				"4. Check the usual causes: listenarr_system action=\"storage\" for a full disk, "+
				"listenarr_system action=\"logs\" level=\"Error\" for permission and path errors\n"+
				"5. Explain in plain terms what went wrong and what would fix it. "+
				"If a retry is the right answer, tell me so and let me decide — do not call "+
				"listenarr_download_manage yourself without asking",
			target)

		return &mcp.GetPromptResult{
			Description: "Diagnose a stuck download",
			Messages: []*mcp.PromptMessage{{
				Role:    "user",
				Content: &mcp.TextContent{Text: instruction},
			}},
		}, nil
	})
}
