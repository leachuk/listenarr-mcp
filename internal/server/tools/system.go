package tools

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

func RegisterSystemTools(server *mcp.Server, client la.Client, enabled func(string, *mcp.ToolAnnotations) bool) {

	// --- listenarr_system ---
	if enabled("listenarr_system", AnnotReadOnly) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_system",
			Title: "System Status",
			Description: "Server-side diagnostics. Start any troubleshooting with action='ping' — it distinguishes \"cannot reach Listenarr\" from \"reached it but the API key was rejected\", which need completely different fixes. " +
				"Then action='health' for download-client and external-API status, action='storage' for disk space per root folder, and action='logs' for recent errors. " +
				"Triage order: ping → health → logs.",
			Annotations: AnnotReadOnly,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.SystemInput) (*mcp.CallToolResult, *la.SystemOutput, error) {
			switch args.Action {
			case "ping":
				info, err := client.Ping(ctx)
				if err != nil {
					return la.ErrResultWithHint(
						"If unreachable: check LISTENARR_URL ("+client.BaseURL()+") — inside Kubernetes this must be the in-cluster Service DNS name, not localhost. "+
							"If the key was rejected: check LISTENARR_API_KEY against Listenarr's Settings → General.",
						"%v", err), &la.SystemOutput{Reachable: false, BaseURL: client.BaseURL()}, nil
				}
				return la.TextResult(fmt.Sprintf("Connected to Listenarr at %s.\n\n%s", client.BaseURL(), la.FormatJSON(info))),
					&la.SystemOutput{Reachable: true, BaseURL: client.BaseURL(), Info: info}, nil

			case "info":
				var info map[string]any
				if err := client.Get(ctx, "/system/info", nil, &info); err != nil {
					return la.ErrResultWithHint("Run action='ping' to separate a connectivity problem from an auth problem.",
						"Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(la.FormatJSON(info)), &la.SystemOutput{Reachable: true, BaseURL: client.BaseURL(), Info: info}, nil

			case "health":
				var health map[string]any
				if err := client.Get(ctx, "/system/health", nil, &health); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Service health:\n\n%s", la.FormatJSON(health))),
					&la.SystemOutput{Reachable: true, BaseURL: client.BaseURL(), Health: health}, nil

			case "storage":
				var storage map[string]any
				if err := client.Get(ctx, "/system/storage", nil, &storage); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Storage:\n\n%s", la.FormatJSON(storage))),
					&la.SystemOutput{Reachable: true, BaseURL: client.BaseURL(), Storage: storage}, nil

			case "logs":
				limit := la.ClampInt(args.Limit, 100, la.MaxLimitCap)
				params := url.Values{"limit": {strconv.Itoa(limit)}}
				var raw []any
				if err := client.Get(ctx, "/system/logs", params, &raw); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				entries := la.MapExtract(raw, la.ExtractLogEntry)
				if args.Level != "" {
					want := strings.ToLower(args.Level)
					filtered := make([]map[string]any, 0, len(entries))
					for _, e := range entries {
						if strings.ToLower(la.GetString(e, "level")) == want {
							filtered = append(filtered, e)
						}
					}
					entries = filtered
				}
				var issues []string
				for _, e := range entries {
					if la.IsProblemLevel(la.GetString(e, "level")) {
						issues = append(issues, la.GetString(e, "level")+": "+la.GetString(e, "message"))
					}
					if len(issues) >= la.HealthCheckMaxIssues {
						break
					}
				}
				msg := fmt.Sprintf("%d log entries:\n\n%s", len(entries), la.FormatJSON(entries))
				if len(issues) > 0 {
					msg += "\n\nProblems worth surfacing:\n- " + strings.Join(issues, "\n- ")
				}
				return la.TextResult(msg), &la.SystemOutput{
					Reachable: true, BaseURL: client.BaseURL(), Logs: la.ToLogEntries(entries), Issues: issues,
				}, nil

			case "ffmpeg":
				var raw any
				if err := client.Get(ctx, "/ffmpeg/info", nil, &raw); err != nil {
					return la.ErrResultWithHint("Listenarr needs ffmpeg to read tags and transcode; a failure here explains missing metadata on imported files.",
						"Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(la.FormatJSON(raw)), nil, nil

			default:
				return la.ErrUnknownAction(args.Action, "ping", "info", "health", "storage", "logs", "ffmpeg"), nil, nil
			}
		})
	}

	// --- listenarr_history ---
	if enabled("listenarr_history", AnnotReadOnly) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_history",
			Title: "Activity History",
			Description: "The audit trail of what Listenarr actually did: grabs, imports, renames, failures, and why. " +
				"action='by_audiobook' answers \"what happened to this book?\"; action='details' expands one event into every attempt in the same workflow, which is where the real failure reason usually is. " +
				"Filter action='list' by outcome='Failure' to find what has been going wrong.",
			Annotations: AnnotReadOnly,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.HistoryInput) (*mcp.CallToolResult, *la.HistoryOutput, error) {
			limit := la.ClampInt(args.Limit, 50, la.MaxLimitCap)

			switch args.Action {
			case "list", "recent":
				params := url.Values{"limit": {strconv.Itoa(limit)}}
				if args.Offset > 0 {
					params.Set("offset", strconv.Itoa(args.Offset))
				}
				endpoint := "/history"
				if args.Action == "recent" {
					endpoint = "/history/recent"
				} else {
					la.SetIfPresent(params, "eventType", args.EventType)
					la.SetIfPresent(params, "outcome", args.Outcome)
					la.SetIfPresent(params, "downloadId", args.DownloadID)
					la.SetIfPresent(params, "from", args.From)
					la.SetIfPresent(params, "to", args.To)
					la.SetIntIfPresent(params, "audiobookId", args.AudiobookID)
				}

				var result any
				if err := client.Get(ctx, endpoint, params, &result); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				records, total := unwrapHistory(result)
				entries := la.MapExtract(records, la.ExtractHistoryEntry)
				return la.TextResult(fmt.Sprintf("%d history entries (showing %d):\n\n%s",
						total, len(entries), la.FormatJSON(entries))),
					&la.HistoryOutput{TotalCount: total, Shown: len(entries), Entries: la.ToHistoryEntries(entries)}, nil

			case "details":
				if args.ID == nil {
					return la.ErrResult("action=details requires id. Get IDs from action='list'."), nil, nil
				}
				var raw map[string]any
				if err := client.Get(ctx, "/history/"+la.SanitizeIntID(*args.ID)+"/details", nil, &raw); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(la.FormatJSON(raw)), &la.HistoryOutput{Details: raw}, nil

			case "by_audiobook":
				if args.AudiobookID == nil {
					return la.ErrResult("action=by_audiobook requires audiobook_id."), nil, nil
				}
				return historyList(ctx, client, "/history/audiobook/"+la.SanitizeIntID(*args.AudiobookID), limit)

			case "by_type":
				if args.EventType == "" {
					return la.ErrResult("action=by_type requires event_type."), nil, nil
				}
				return historyList(ctx, client, "/history/type/"+la.SanitizeID(args.EventType), limit)

			default:
				return la.ErrUnknownAction(args.Action, "list", "recent", "details", "by_audiobook", "by_type"), nil, nil
			}
		})
	}
}

func historyList(ctx context.Context, client la.Client, endpoint string, limit int) (*mcp.CallToolResult, *la.HistoryOutput, error) {
	params := url.Values{"limit": {strconv.Itoa(limit)}}
	var result any
	if err := client.Get(ctx, endpoint, params, &result); err != nil {
		return la.ErrResult("Listenarr API error: %v", err), nil, nil
	}
	records, total := unwrapHistory(result)
	entries := la.MapExtract(records, la.ExtractHistoryEntry)
	return la.TextResult(fmt.Sprintf("%d history entries (showing %d):\n\n%s",
			total, len(entries), la.FormatJSON(entries))),
		&la.HistoryOutput{TotalCount: total, Shown: len(entries), Entries: la.ToHistoryEntries(entries)}, nil
}

// unwrapHistory normalises the two shapes Listenarr's history endpoints return:
// the paged {history, total, limit, offset} envelope from GET /history, and the
// bare arrays returned by the /recent, /audiobook, and /type routes.
func unwrapHistory(result any) ([]any, int) {
	if arr := la.ToSlice(result); arr != nil {
		return arr, len(arr)
	}
	m := la.ToMap(result)
	if m == nil {
		return nil, 0
	}
	records := la.ToSlice(m["history"])
	total := la.GetInt(m, "total")
	if total == 0 {
		total = len(records)
	}
	return records, total
}
