package tools

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

func RegisterMonitoringTools(server *mcp.Server, client la.Client, enabled func(string, *mcp.ToolAnnotations) bool) {

	// --- listenarr_monitoring ---
	if enabled("listenarr_monitoring", AnnotWriteCreate) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_monitoring",
			Title: "Author & Series Monitoring",
			Description: "Standing subscriptions to an author or a series: Listenarr watches the catalogue and adds new releases automatically. " +
				"The status actions are read-only and show whether something is already monitored plus how much of it is in the library — always check status before subscribing. " +
				"monitor_author and monitor_series require confirm=true because with monitor_existing=true they can add and download an entire back catalogue in one go. " +
				"Tell the user how many books that involves (listenarr_metadata action='author_books' or 'series_books' will tell you) before confirming.",
			Annotations: AnnotWriteCreate,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.MonitoringInput) (*mcp.CallToolResult, *la.ActionOutput, error) {
			region := la.DefaultString(args.Region, la.DefaultRegion)
			language := la.DefaultString(args.Language, "all")

			switch args.Action {
			case "author_status", "series_status":
				if args.Name == "" {
					return la.ErrResult("action=%s requires name.", args.Action), nil, nil
				}
				kind := strings.TrimSuffix(args.Action, "_status")
				params := url.Values{"name": {args.Name}, "region": {region}, "language": {language}}
				la.SetIfPresent(params, "asin", args.Asin)

				var raw any
				if err := client.Get(ctx, monitoringEndpoint(kind)+"/status", params, &raw); err != nil {
					return la.ErrResult("Listenarr API error checking %s %q: %v", kind, args.Name, err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Monitoring status for %s %q:\n\n%s", kind, args.Name, la.FormatJSON(raw))), nil, nil

			case "monitor_author", "monitor_series":
				if args.Name == "" {
					return la.ErrResult("action=%s requires name.", args.Action), nil, nil
				}
				kind := strings.TrimPrefix(args.Action, "monitor_")
				scope := "new releases from now on"
				if args.MonitorExisting != nil && *args.MonitorExisting {
					scope = "new releases AND the entire existing back catalogue, which may queue many downloads at once"
				}
				if gate := la.ConfirmationGate(ctx, req, args.Confirm,
					fmt.Sprintf("Monitor %s %q. Listenarr will automatically add %s.", kind, args.Name, scope)); gate != nil {
					return gate, nil, nil
				}

				body := map[string]any{"name": args.Name, "region": region, "language": language}
				if args.Asin != "" {
					body["asin"] = args.Asin
				}
				if args.QualityProfileID != nil {
					body["qualityProfileId"] = *args.QualityProfileID
				}
				if args.MonitorExisting != nil {
					body["monitorExisting"] = *args.MonitorExisting
				}

				var result map[string]any
				if err := client.Post(ctx, monitoringEndpoint(kind), nil, body, &result); err != nil {
					return la.ErrResultWithHint("Confirm the exact catalogue name first with action='"+kind+"_status'.",
						"Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Now monitoring %s %q:\n\n%s", kind, args.Name, la.FormatJSON(result))),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Monitoring enabled", Details: result}, nil

			case "unmonitor_author", "unmonitor_series":
				if args.ID == nil {
					return la.ErrResult("action=%s requires id — the monitored entry's ID, from action='%s_status'.",
						args.Action, strings.TrimPrefix(args.Action, "unmonitor_")), nil, nil
				}
				kind := strings.TrimPrefix(args.Action, "unmonitor_")
				if err := client.Del(ctx, monitoringEndpoint(kind)+"/"+la.SanitizeIntID(*args.ID), nil); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Stopped monitoring %s %d. Books already in the library are untouched.", kind, *args.ID)),
					&la.ActionOutput{Success: true, Action: args.Action, Message: "Monitoring removed"}, nil

			default:
				return la.ErrUnknownAction(args.Action, "author_status", "series_status", "monitor_author",
					"monitor_series", "unmonitor_author", "unmonitor_series"), nil, nil
			}
		})
	}
}

// monitoringEndpoint maps "author"/"series" to their controller routes, which
// are pluralised differently on the Listenarr side.
func monitoringEndpoint(kind string) string {
	if kind == "author" {
		return "/authors/monitoring"
	}
	return "/series/monitoring"
}
