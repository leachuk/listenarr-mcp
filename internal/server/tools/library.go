package tools

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

func RegisterLibraryTools(server *mcp.Server, client la.Client, enabled func(string, *mcp.ToolAnnotations) bool) {

	// --- listenarr_library ---
	if enabled("listenarr_library", AnnotReadOnly) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_library",
			Title: "Browse Library",
			Description: "Read the audiobook library — every book Listenarr manages, with its monitoring state, files on disk, and identifiers. " +
				"Use action=list to browse and filter (title/author/series/status), then action=get with the returned id for the full record. " +
				"action=list returns a compact view: title, authors, narrators, series, year, ASIN, runtime, status, file count and size. " +
				"Description, genres, tags, ISBNs, per-file details, and external links come only from action=get. " +
				"This is the user's OWN collection — for books they do NOT have yet, use listenarr_search action=metadata instead.",
			Annotations: AnnotReadOnly,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.LibraryInput) (*mcp.CallToolResult, *la.AudiobookListOutput, error) {
			switch args.Action {
			case "list":
				books, err := la.GetList(ctx, client, "/library", nil)
				if err != nil {
					return la.ErrResultWithHint("Verify connectivity with listenarr_system action='ping'.", "Listenarr API error: %v", err), nil, nil
				}
				filtered := filterLibrary(books, args)
				total := len(filtered)
				limit := la.ClampInt(args.Limit, 100, la.MaxLimitCap)
				if len(filtered) > limit {
					filtered = filtered[:limit]
				}
				items := la.MapExtractTyped(filtered, la.ExtractAudiobook)
				msg := fmt.Sprintf("%d audiobooks match (showing %d of %d in library):\n\n%s",
					total, len(items), len(books), la.FormatJSON(items))
				if total > len(items) {
					msg += fmt.Sprintf("\n\n%d more match. Narrow with query/series/author/status, or raise limit.", total-len(items))
				}
				return la.TextResult(msg), &la.AudiobookListOutput{
					TotalCount: total, Shown: len(items), Books: la.ToAudiobooks(items),
				}, nil

			case "get", "identifiers", "files":
				if args.ID == nil {
					return la.ErrResult("action=%s requires id. Use action='list' to find audiobook IDs.", args.Action), nil, nil
				}
				endpoint := "/library/" + la.SanitizeIntID(*args.ID)
				switch args.Action {
				case "identifiers":
					endpoint += "/identifiers"
				case "files":
					endpoint += "/files-debug"
				}
				var raw any
				if err := client.Get(ctx, endpoint, nil, &raw); err != nil {
					return la.ErrResultWithHint("Confirm the ID exists with listenarr_library action='list'.",
						"Listenarr API error fetching audiobook %d: %v", *args.ID, err), nil, nil
				}
				if args.Action == "get" {
					if m := la.ToMap(raw); m != nil {
						detail := la.ExtractAudiobookDetail(m)
						return la.TextResult(la.FormatJSON(detail)), nil, nil
					}
				}
				return la.TextResult(la.FormatJSON(raw)), nil, nil

			case "by_asin", "by_isbn":
				key, endpoint := args.Asin, "/library/by-asin/"
				if args.Action == "by_isbn" {
					key, endpoint = args.Isbn, "/library/by-isbn/"
				}
				if key == "" {
					return la.ErrResult("action=%s requires %s.", args.Action, strings.TrimPrefix(args.Action, "by_")), nil, nil
				}
				var raw any
				if err := client.Get(ctx, endpoint+la.SanitizeID(key), nil, &raw); err != nil {
					return la.ErrResultWithHint(
						"A 404 here means the book is not in the library yet — search for it with listenarr_search action='metadata'.",
						"Listenarr API error: %v", err), nil, nil
				}
				if m := la.ToMap(raw); m != nil {
					return la.TextResult(la.FormatJSON(la.ExtractAudiobookDetail(m))), nil, nil
				}
				return la.TextResult(la.FormatJSON(raw)), nil, nil

			default:
				return la.ErrUnknownAction(args.Action, "list", "get", "by_asin", "by_isbn", "identifiers", "files"), nil, nil
			}
		})
	}

	// --- listenarr_library_add ---
	if enabled("listenarr_library_add", AnnotWriteCreate) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_library_add",
			Title: "Add Audiobook",
			Description: "Add an audiobook to the library by its Audible ASIN. Listenarr fetches the full metadata itself, so the ASIN is the only required input. " +
				"WORKFLOW: run listenarr_search action='metadata' (or 'intelligent') first, show the user the candidates, and add the ASIN they choose — do not guess an ASIN. " +
				"With auto_search=true Listenarr immediately searches indexers and grabs the best match, which starts a real download; describe that to the user before setting it.",
			Annotations: AnnotWriteCreate,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.LibraryAddInput) (*mcp.CallToolResult, *la.ActionOutput, error) {
			if strings.TrimSpace(args.Asin) == "" {
				return la.ErrResult("asin is required. Find it with listenarr_search action='metadata'."), nil, nil
			}
			region := la.DefaultString(args.Region, la.DefaultRegion)

			// Listenarr's add endpoint takes the metadata document itself, so
			// resolve the ASIN through the catalogue first. This also fails
			// early and clearly on a bad ASIN.
			var meta map[string]any
			params := url.Values{"region": {region}}
			if err := client.Get(ctx, "/metadata/audible/"+la.SanitizeID(args.Asin), params, &meta); err != nil {
				return la.ErrResultWithHint(
					"Check the ASIN with listenarr_search action='metadata', and confirm the region matches the marketplace the book is listed in.",
					"Could not resolve ASIN %s: %v", args.Asin, err), nil, nil
			}

			// The metadata endpoint returns authors/narrators/genres/series as
			// object lists; /library/add binds them as string lists. Flatten to
			// the shape the add endpoint (and Listenarr's own frontend) uses.
			body := map[string]any{
				"metadata":   la.FlattenAudibleMetadata(meta),
				"monitored":  args.Monitored == nil || *args.Monitored,
				"autoSearch": args.AutoSearch != nil && *args.AutoSearch,
			}
			if args.QualityProfileID != nil {
				body["qualityProfileId"] = *args.QualityProfileID
			}
			if args.DestinationPath != "" {
				body["destinationPath"] = args.DestinationPath
			}

			var result map[string]any
			if err := client.Post(ctx, "/library/add", nil, body, &result); err != nil {
				return la.ErrResultWithHint(
					"A 409 means the book is already in the library — look it up with listenarr_library action='by_asin'.",
					"Listenarr API error adding %s: %v", args.Asin, err), nil, nil
			}

			added := la.ExtractAudiobookDetail(result)
			msg := fmt.Sprintf("Added to library:\n\n%s", la.FormatJSON(added))
			if args.AutoSearch != nil && *args.AutoSearch {
				msg += "\n\nauto_search was on — Listenarr is searching indexers now. Check listenarr_downloads action='active'."
			}
			return la.TextResult(msg), &la.ActionOutput{
				Success: true, Action: "add", Message: "Audiobook added", Details: added,
			}, nil
		})
	}

	// --- listenarr_library_edit ---
	if enabled("listenarr_library_edit", AnnotWriteOp) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_library_edit",
			Title: "Edit Library Entry",
			Description: "Change an existing library entry: monitoring state, metadata fields, quality profile, or the files on disk. " +
				"Monitoring actions are cheap and reversible. rescan_metadata re-fetches from Audible and overwrites local edits. " +
				"scan re-reads files from disk. rename and move rewrite files on disk and require confirm=true — always run rename_preview first and show the user the result.",
			Annotations: AnnotWriteOp,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.LibraryEditInput) (*mcp.CallToolResult, *la.ActionOutput, error) {
			switch args.Action {
			case "bulk_monitor", "bulk_unmonitor":
				if len(args.IDs) == 0 {
					return la.ErrResult("action=%s requires ids.", args.Action), nil, nil
				}
				monitored := args.Action == "bulk_monitor"
				body := map[string]any{
					"ids":     args.IDs,
					"updates": map[string]any{"monitored": monitored},
				}
				var result map[string]any
				if err := client.Post(ctx, "/library/bulk-update", nil, body, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				verb := "Monitored"
				if !monitored {
					verb = "Unmonitored"
				}
				return la.TextResult(fmt.Sprintf("%s %d audiobooks.\n\n%s", verb, len(args.IDs), la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: args.Action, Message: fmt.Sprintf("%s %d books", verb, len(args.IDs)), Details: result}, nil
			}

			if args.ID == nil {
				return la.ErrResult("action=%s requires id. Use listenarr_library action='list' to find IDs.", args.Action), nil, nil
			}
			id := la.SanitizeIntID(*args.ID)

			switch args.Action {
			case "monitor", "unmonitor", "update":
				updates := map[string]any{}
				switch args.Action {
				case "monitor":
					updates["monitored"] = true
				case "unmonitor":
					updates["monitored"] = false
				default:
					if args.Title != "" {
						updates["title"] = args.Title
					}
					if args.Series != "" {
						updates["series"] = args.Series
					}
					if args.SeriesNumber != "" {
						updates["seriesNumber"] = args.SeriesNumber
					}
					if args.QualityProfileID != nil {
						updates["qualityProfileId"] = *args.QualityProfileID
					}
					if len(updates) == 0 {
						return la.ErrResult("action=update needs at least one field to change (title, series, series_number, or quality_profile_id)."), nil, nil
					}
				}
				var result map[string]any
				if err := client.Put(ctx, "/library/"+id, nil, updates, &result); err != nil {
					return la.ErrResult("Listenarr API error updating audiobook %s: %v", id, err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Updated audiobook %s:\n\n%s", id, la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Audiobook updated", Details: result}, nil

			case "rescan_metadata":
				var result map[string]any
				if err := client.Post(ctx, "/library/"+id+"/rescan-metadata", nil, nil, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Metadata rescan queued for audiobook %s:\n\n%s", id, la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Metadata rescan queued", Details: result}, nil

			case "scan":
				body := map[string]any{}
				if args.ScanPath != "" {
					body["path"] = args.ScanPath
				}
				var result map[string]any
				if err := client.Post(ctx, "/library/"+id+"/scan", nil, body, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("File scan queued for audiobook %s:\n\n%s", id, la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Scan queued", Details: result}, nil

			case "rename_preview":
				var result any
				if err := client.Post(ctx, "/library/"+id+"/rename/preview", nil, nil, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Rename preview for audiobook %s — nothing has changed on disk yet:\n\n%s",
					id, la.FormatJSON(result))), nil, nil

			case "rename":
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					fmt.Sprintf("Rename the files of audiobook %s on disk to match the current naming settings. Run rename_preview first to see the exact changes.", id)); gate != nil {
					return gate, nil, nil
				}
				var result any
				if err := client.Post(ctx, "/library/"+id+"/rename", nil, map[string]any{}, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Renamed audiobook %s:\n\n%s", id, la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: "rename", Message: "Files renamed"}, nil

			case "move":
				if args.DestinationPath == "" {
					return la.ErrResult("action=move requires destination_path."), nil, nil
				}
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					fmt.Sprintf("Move the files of audiobook %s to %q. This relocates data on disk.", id, args.DestinationPath)); gate != nil {
					return gate, nil, nil
				}
				body := map[string]any{"destinationPath": args.DestinationPath}
				if args.DeleteEmptySource != nil {
					body["deleteEmptySource"] = *args.DeleteEmptySource
				}
				var result map[string]any
				if err := client.Post(ctx, "/library/"+id+"/move", nil, body, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Move queued for audiobook %s:\n\n%s", id, la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: "move", Message: "Move queued", Details: result}, nil

			default:
				return la.ErrUnknownAction(args.Action, "update", "monitor", "unmonitor", "bulk_monitor",
					"bulk_unmonitor", "rescan_metadata", "scan", "rename_preview", "rename", "move"), nil, nil
			}
		})
	}

	// --- listenarr_library_delete ---
	if enabled("listenarr_library_delete", AnnotDestructive) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_library_delete",
			Title: "Delete From Library",
			Description: "Remove one or more audiobooks from the library. Requires confirm=true. " +
				"By default only the library entry is removed and the audio files stay on disk; delete_files=true also erases the files permanently. " +
				"Always tell the user exactly which titles will go, and whether files are included, before confirming.",
			Annotations: AnnotDestructive,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.LibraryDeleteInput) (*mcp.CallToolResult, *la.ActionOutput, error) {
			ids := args.IDs
			if args.ID != nil {
				ids = append(ids, *args.ID)
			}
			if len(ids) == 0 {
				return la.ErrResult("Provide id or ids."), nil, nil
			}
			deleteFiles := args.DeleteFiles != nil && *args.DeleteFiles

			scope := "the library entries only (files stay on disk)"
			if deleteFiles {
				scope = "the library entries AND the audio files on disk — this cannot be undone"
			}
			if gate := la.ConfirmationGate(ctx, req, args.Confirm,
				fmt.Sprintf("Delete %d audiobook(s) — IDs %v. This removes %s.", len(ids), ids, scope)); gate != nil {
				return gate, nil, nil
			}

			params := url.Values{"deleteFiles": {fmt.Sprintf("%v", deleteFiles)}}

			if len(ids) == 1 {
				if err := client.Del(ctx, "/library/"+la.SanitizeIntID(ids[0]), params); err != nil {
					return la.ErrResult("Listenarr API error deleting audiobook %d: %v", ids[0], err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Deleted audiobook %d (files deleted: %v).", ids[0], deleteFiles)),
					&la.ActionOutput{Success: true, Action: "delete", Message: "Audiobook deleted"}, nil
			}

			body := map[string]any{"ids": ids, "deleteFiles": deleteFiles}
			var result map[string]any
			if err := client.Post(ctx, "/library/delete-bulk", params, body, &result); err != nil {
				return la.ErrResult("Listenarr API error during bulk delete: %v", err), nil, nil
			}
			return la.TextResult(fmt.Sprintf("Deleted %d audiobooks (files deleted: %v):\n\n%s",
					len(ids), deleteFiles, la.FormatJSON(result))),
				&la.ActionOutput{Success: true, Action: "bulk_delete", Message: fmt.Sprintf("Deleted %d books", len(ids)), Details: result}, nil
		})
	}
}

// filterLibrary applies the client-side filters exposed by listenarr_library
// action=list. Listenarr's /library endpoint returns the whole collection with
// no query parameters, so the filtering has to happen here.
func filterLibrary(books []map[string]any, args la.LibraryInput) []map[string]any {
	query := strings.ToLower(strings.TrimSpace(args.Query))
	author := strings.ToLower(strings.TrimSpace(args.Author))
	series := strings.ToLower(strings.TrimSpace(args.Series))
	status := strings.ToLower(strings.TrimSpace(args.Status))

	out := make([]map[string]any, 0, len(books))
	for _, b := range books {
		if args.Monitored != nil && la.GetBool(b, "monitored") != *args.Monitored {
			continue
		}
		if args.Wanted != nil && la.GetBool(b, "wanted") != *args.Wanted {
			continue
		}
		if status != "" && strings.ToLower(la.GetString(b, "status")) != status {
			continue
		}
		if series != "" && strings.ToLower(la.GetString(b, "series")) != series {
			continue
		}
		if author != "" && !strings.Contains(strings.ToLower(la.JoinNames(b["authors"])), author) {
			continue
		}
		if query != "" {
			haystack := strings.ToLower(strings.Join([]string{
				la.GetString(b, "title"),
				la.JoinNames(b["authors"]),
				la.JoinNames(b["narrators"]),
				la.GetString(b, "series"),
			}, " "))
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		out = append(out, b)
	}
	return out
}
