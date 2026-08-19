package tools

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

func RegisterDownloadTools(server *mcp.Server, client la.Client, enabled func(string, *mcp.ToolAnnotations) bool) {

	// --- listenarr_downloads ---
	if enabled("listenarr_downloads", AnnotReadOnly) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_downloads",
			Title: "Downloads",
			Description: "Inspect downloads. action='active' is the everyday \"what's downloading right now?\" view; action='queue' asks the download clients themselves, which is the ground truth when Listenarr's records look stale. " +
				"action='list' with status='ImportBlocked' or status='Failed' is how you find work that stalled. " +
				"When a download is stuck, import_block_reason and import_block_messages carry the explanation — read them before guessing.",
			Annotations: AnnotReadOnly,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.DownloadsInput) (*mcp.CallToolResult, *la.DownloadListOutput, error) {
			limit := la.ClampInt(args.Limit, 50, la.MaxLimitCap)

			switch args.Action {
			case "list", "active":
				endpoint := "/downloads"
				params := url.Values{}
				if args.Action == "active" {
					endpoint = "/downloads/active"
				} else {
					la.SetIfPresent(params, "status", args.Status)
				}
				items, err := la.GetList(ctx, client, endpoint, params)
				if err != nil {
					return la.ErrResultWithHint("Verify connectivity with listenarr_system action='ping'.",
						"Listenarr API error: %v", err), nil, nil
				}
				total := len(items)
				if len(items) > limit {
					items = items[:limit]
				}
				extracted := la.MapExtractTyped(items, la.ExtractDownload)
				label := "downloads"
				if args.Action == "active" {
					label = "active downloads"
				}
				msg := fmt.Sprintf("%d %s (showing %d):\n\n%s", total, label, len(extracted), la.FormatJSON(extracted))
				if total == 0 && args.Action == "active" {
					msg = "No downloads are active right now. Use action='list' to see completed and failed records."
				}
				return la.TextResult(msg), &la.DownloadListOutput{
					TotalCount: total, Shown: len(extracted), Downloads: la.ToDownloads(extracted),
				}, nil

			case "get":
				if args.ID == "" {
					return la.ErrResult("action=get requires id. Get download IDs from action='list'."), nil, nil
				}
				var raw map[string]any
				if err := client.Get(ctx, "/downloads/"+la.SanitizeID(args.ID), nil, &raw); err != nil {
					return la.ErrResult("Listenarr API error fetching download %s: %v", args.ID, err), nil, nil
				}
				return la.TextResult(la.FormatJSON(la.ExtractDownload(raw))), nil, nil

			case "queue":
				var raw any
				if err := client.Get(ctx, "/download/queue", nil, &raw); err != nil {
					return la.ErrResultWithHint("Check the clients themselves with listenarr_config action='download_clients'.",
						"Listenarr API error reading the client queue: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Live queue reported by the download clients:\n\n%s", la.FormatJSON(raw))), nil, nil

			case "stats":
				var raw any
				if err := client.Get(ctx, "/download/processing/stats", nil, &raw); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(la.FormatJSON(raw)), nil, nil

			case "activity":
				var raw any
				if err := client.Get(ctx, "/download/processing/activity", nil, &raw); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(la.FormatJSON(raw)), nil, nil

			default:
				return la.ErrUnknownAction(args.Action, "list", "get", "active", "queue", "stats", "activity"), nil, nil
			}
		})
	}

	// --- listenarr_download_grab ---
	if enabled("listenarr_download_grab", AnnotWriteCreate) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_download_grab",
			Title: "Grab Release",
			Description: "Start a download. This sends a real release to a real download client and consumes bandwidth and tracker ratio, so it requires confirm=true.\n" +
				"- action='auto': give it an audiobook_id already in the library and Listenarr searches every enabled indexer and grabs the best match itself. This is the usual path.\n" +
				"- action='send': grab one specific release the user chose. Pass the download_reference from a listenarr_search action='indexers' result, verbatim. These references expire after a short window — if one is rejected as expired, search again and use the fresh reference.\n" +
				"Present the release (title, size, seeders, indexer) to the user and get their agreement before confirming.",
			Annotations: AnnotWriteCreate,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.DownloadGrabInput) (*mcp.CallToolResult, *la.ActionOutput, error) {
			switch args.Action {
			case "auto":
				if args.AudiobookID == nil {
					return la.ErrResult("action=auto requires audiobook_id. Find it with listenarr_library action='list'."), nil, nil
				}
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					fmt.Sprintf("Search all enabled indexers for audiobook %d and send the best match to a download client.", *args.AudiobookID)); gate != nil {
					return gate, nil, nil
				}
				body := map[string]any{"audiobookId": *args.AudiobookID}
				var result map[string]any
				if err := client.Post(ctx, "/download/search-and-download", nil, body, &result); err != nil {
					return la.ErrResultWithHint(
						"Check that indexers are enabled (listenarr_indexers action='enabled') and a download client is configured (listenarr_config action='download_clients').",
						"Listenarr API error: %v", err), nil, nil
				}
				success := la.GetBool(result, "success")
				msg := fmt.Sprintf("Search-and-download for audiobook %d:\n\n%s", *args.AudiobookID, la.FormatJSON(result))
				if !success {
					msg += "\n\nListenarr reported no successful grab — the message field above says why. " +
						"Try listenarr_search action='indexers' to see what releases exist at all."
				}
				return la.TextResult(msg), &la.ActionOutput{
					Success: success, Action: "auto", Message: la.GetString(result, "message"), Details: result,
				}, nil

			case "send":
				if strings.TrimSpace(args.DownloadReference) == "" {
					return la.ErrResult("action=send requires download_reference — the value from a listenarr_search action='indexers' result."), nil, nil
				}
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					"Send the selected release to a download client. This starts a real download."); gate != nil {
					return gate, nil, nil
				}
				body := map[string]any{"downloadReference": args.DownloadReference}
				if args.DownloadClientID != "" {
					body["downloadClientId"] = args.DownloadClientID
				}
				if args.AudiobookID != nil {
					body["audiobookId"] = *args.AudiobookID
				}
				var result map[string]any
				if err := client.Post(ctx, "/download/send", nil, body, &result); err != nil {
					return la.ErrResultWithHint(
						"A 410 means the download_reference expired — re-run listenarr_search action='indexers' and use the new reference. "+
							"A 409 means a download for this audiobook is already active.",
						"Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Sent to download client:\n\n%s\n\nTrack it with listenarr_downloads action='active'.",
						la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: "send", Message: la.GetString(result, "message"), Details: result}, nil

			default:
				return la.ErrUnknownAction(args.Action, "auto", "send"), nil, nil
			}
		})
	}

	// --- listenarr_download_manage ---
	if enabled("listenarr_download_manage", AnnotDestructive) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_download_manage",
			Title: "Manage Downloads",
			Description: "Act on existing downloads: cancel them, purge records, or re-run a failed import. " +
				"retry_import and reprocess are the repair actions for a download that finished but never landed in the library — try those before deleting anything. " +
				"remove and remove_from_queue destroy records and cancel transfers, so they require confirm=true.",
			Annotations: AnnotDestructive,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.DownloadManageInput) (*mcp.CallToolResult, *la.ActionOutput, error) {
			needsID := map[string]bool{"remove": true, "remove_from_queue": true, "retry_import": true, "reprocess": true}
			if needsID[args.Action] && args.ID == "" {
				return la.ErrResult("action=%s requires id. Get download IDs from listenarr_downloads action='list'.", args.Action), nil, nil
			}
			id := la.SanitizeID(args.ID)

			switch args.Action {
			case "retry_import":
				var result map[string]any
				if err := client.Post(ctx, "/downloads/"+id+"/retry-import", nil, map[string]any{}, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Import retry queued for download %s:\n\n%s", args.ID, la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Import retry queued", Details: result}, nil

			case "reprocess":
				var result map[string]any
				if err := client.Post(ctx, "/download/reprocess/"+id, nil, map[string]any{}, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Reprocess queued for download %s:\n\n%s", args.ID, la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Reprocess queued", Details: result}, nil

			case "reprocess_bulk":
				if len(args.IDs) == 0 {
					return la.ErrResult("action=reprocess_bulk requires ids."), nil, nil
				}
				var result map[string]any
				if err := client.Post(ctx, "/download/reprocess/bulk", nil, map[string]any{"downloadIds": args.IDs}, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Reprocess queued for %d downloads:\n\n%s", len(args.IDs), la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Bulk reprocess queued", Details: result}, nil

			case "reprocess_all":
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					"Re-run processing for EVERY download awaiting import. On a large backlog this can generate a lot of file activity at once."); gate != nil {
					return gate, nil, nil
				}
				var result map[string]any
				if err := client.Post(ctx, "/download/reprocess/all", nil, map[string]any{}, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Reprocess queued for all pending downloads:\n\n%s", la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Reprocess-all queued", Details: result}, nil

			case "remove":
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					fmt.Sprintf("Delete the download record %s from Listenarr. This does not remove any imported audio files.", args.ID)); gate != nil {
					return gate, nil, nil
				}
				if err := client.Del(ctx, "/downloads/"+id, nil); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Deleted download record %s.", args.ID)),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Download record deleted"}, nil

			case "remove_from_queue":
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					fmt.Sprintf("Cancel download %s at the download client and remove it from the queue. Any partial data is discarded.", args.ID)); gate != nil {
					return gate, nil, nil
				}
				if err := client.Del(ctx, "/download/queue/"+id, nil); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Removed download %s from the client queue.", args.ID)),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Removed from queue"}, nil

			case "clear_completed", "clear_failed":
				kind := strings.TrimPrefix(args.Action, "clear_")
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					fmt.Sprintf("Purge every %s download record. History entries are kept, but the download records go.", kind)); gate != nil {
					return gate, nil, nil
				}
				if err := client.Del(ctx, "/downloads/"+kind, nil); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Cleared all %s download records.", kind)),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Records cleared"}, nil

			default:
				return la.ErrUnknownAction(args.Action, "remove", "remove_from_queue", "retry_import",
					"reprocess", "reprocess_bulk", "reprocess_all", "clear_completed", "clear_failed"), nil, nil
			}
		})
	}
}
