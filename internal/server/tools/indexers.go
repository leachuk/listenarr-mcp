package tools

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

func RegisterIndexerTools(server *mcp.Server, client la.Client, enabled func(string, *mcp.ToolAnnotations) bool) {

	// --- listenarr_indexers ---
	if enabled("listenarr_indexers", AnnotWriteOp) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_indexers",
			Title: "Indexers",
			Description: "Inspect and manage the torrent/NZB indexers Listenarr searches. " +
				"When a search returns nothing, start here: action='enabled' shows what is actually being queried, and action='test' verifies one indexer's URL and credentials against the live tracker. " +
				"Indexer API keys are masked in the output. action='delete' requires confirm=true.",
			Annotations: AnnotWriteOp,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.IndexersInput) (*mcp.CallToolResult, *la.IndexerListOutput, error) {
			switch args.Action {
			case "list", "enabled":
				endpoint := "/indexers"
				if args.Action == "enabled" {
					endpoint = "/indexers/enabled"
				}
				raw, err := la.GetList(ctx, client, endpoint, nil)
				if err != nil {
					return la.ErrResultWithHint("Verify connectivity with listenarr_system action='ping'.",
						"Listenarr API error: %v", err), nil, nil
				}
				items := la.MapExtractTyped(raw, la.ExtractIndexer)
				msg := fmt.Sprintf("%d indexers:\n\n%s", len(items), la.FormatJSON(items))
				if len(items) == 0 {
					msg = "No indexers are configured" +
						map[bool]string{true: " and enabled", false: ""}[args.Action == "enabled"] +
						". Indexer searches and auto-grabs will find nothing until at least one is added in Listenarr's settings."
				}
				return la.TextResult(msg), &la.IndexerListOutput{Count: len(items), Indexers: la.ToIndexers(items)}, nil

			case "get":
				if args.ID == nil {
					return la.ErrResult("action=get requires id. Get IDs from action='list'."), nil, nil
				}
				var raw map[string]any
				if err := client.Get(ctx, "/indexers/"+la.SanitizeIntID(*args.ID), nil, &raw); err != nil {
					return la.ErrResult("Listenarr API error fetching indexer %d: %v", *args.ID, err), nil, nil
				}
				return la.TextResult(la.FormatJSON(la.ExtractIndexer(raw))), nil, nil

			case "test":
				if args.ID == nil {
					return la.ErrResult("action=test requires id. Get IDs from action='list'."), nil, nil
				}
				var result any
				if err := client.Post(ctx, "/indexers/"+la.SanitizeIntID(*args.ID)+"/test", nil, map[string]any{}, &result); err != nil {
					return la.ErrResult("Indexer %d failed its test: %v", *args.ID, err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Indexer %d test result:\n\n%s", *args.ID, la.FormatJSON(result))), nil, nil

			case "toggle":
				if args.ID == nil {
					return la.ErrResult("action=toggle requires id."), nil, nil
				}
				var result map[string]any
				if err := client.Put(ctx, "/indexers/"+la.SanitizeIntID(*args.ID)+"/toggle", nil, map[string]any{}, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Toggled indexer %d:\n\n%s", *args.ID, la.FormatJSON(result))), nil, nil

			case "delete":
				if args.ID == nil {
					return la.ErrResult("action=delete requires id."), nil, nil
				}
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					fmt.Sprintf("Delete indexer %d from Listenarr. Its configuration and credentials are removed and would have to be re-entered by hand.", *args.ID)); gate != nil {
					return gate, nil, nil
				}
				if err := client.Del(ctx, "/indexers/"+la.SanitizeIntID(*args.ID), nil); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Deleted indexer %d.", *args.ID)), nil, nil

			default:
				return la.ErrUnknownAction(args.Action, "list", "enabled", "get", "test", "toggle", "delete"), nil, nil
			}
		})
	}
}
