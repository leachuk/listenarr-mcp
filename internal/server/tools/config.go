package tools

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

func RegisterConfigTools(server *mcp.Server, client la.Client, enabled func(string, *mcp.ToolAnnotations) bool) {

	// --- listenarr_config ---
	if enabled("listenarr_config", AnnotReadOnly) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_config",
			Title: "Configuration",
			Description: "Read Listenarr's configuration: root folders and their free space, quality profiles, download clients, application settings, and metadata API sources. " +
				"Fetch quality_profiles before adding a book if the user cares which profile it gets, and root_folders when disk space or library paths are in question. " +
				"Credentials (API keys, passwords) are masked. This tool is read-only — configuration changes belong in Listenarr's own web UI.",
			Annotations: AnnotReadOnly,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.ConfigInput) (*mcp.CallToolResult, *la.ConfigOutput, error) {
			switch args.Action {
			case "root_folders":
				if args.ID != nil {
					var raw map[string]any
					if err := client.Get(ctx, "/rootfolders/"+la.SanitizeIntID(*args.ID), nil, &raw); err != nil {
						return la.ErrResult("Listenarr API error: %v", err), nil, nil
					}
					item := la.ExtractRootFolder(raw)
					return la.TextResult(la.FormatJSON(item)), &la.ConfigOutput{
						RootFolders: la.ToRootFolders([]map[string]any{item}),
					}, nil
				}
				raw, err := la.GetList(ctx, client, "/rootfolders", nil)
				if err != nil {
					return la.ErrResultWithHint("Verify connectivity with listenarr_system action='ping'.",
						"Listenarr API error: %v", err), nil, nil
				}
				items := la.MapExtractTyped(raw, la.ExtractRootFolder)
				msg := fmt.Sprintf("%d root folders:\n\n%s", len(items), la.FormatJSON(items))
				for _, f := range items {
					if la.GetBool(f, "low_space") {
						msg += fmt.Sprintf("\n\nWarning: %s has only %s free.",
							la.GetString(f, "path"), la.GetString(f, "free_space"))
					}
				}
				return la.TextResult(msg), &la.ConfigOutput{RootFolders: la.ToRootFolders(items)}, nil

			case "quality_profiles", "quality_profile_default":
				endpoint := "/qualityprofile"
				if args.Action == "quality_profile_default" {
					endpoint = "/qualityprofile/default"
				} else if args.ID != nil {
					endpoint = "/qualityprofile/" + la.SanitizeIntID(*args.ID)
				}
				if endpoint != "/qualityprofile" {
					var raw map[string]any
					if err := client.Get(ctx, endpoint, nil, &raw); err != nil {
						return la.ErrResult("Listenarr API error: %v", err), nil, nil
					}
					item := la.ExtractQualityProfile(raw)
					return la.TextResult(la.FormatJSON(item)), &la.ConfigOutput{
						QualityProfiles: la.ToQualityProfiles([]map[string]any{item}),
					}, nil
				}
				raw, err := la.GetList(ctx, client, endpoint, nil)
				if err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				items := la.MapExtractTyped(raw, la.ExtractQualityProfile)
				return la.TextResult(fmt.Sprintf("%d quality profiles:\n\n%s", len(items), la.FormatJSON(items))),
					&la.ConfigOutput{QualityProfiles: la.ToQualityProfiles(items)}, nil

			case "download_clients":
				raw, err := la.GetList(ctx, client, "/download-clients", nil)
				if err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				items := la.MapExtractTyped(raw, la.ExtractDownloadClient)
				msg := fmt.Sprintf("%d download clients:\n\n%s", len(items), la.FormatJSON(items))
				anyEnabled := false
				for _, c := range items {
					if la.GetBool(c, "enabled") {
						anyEnabled = true
					}
				}
				if !anyEnabled {
					msg += "\n\nNo download client is enabled — grabs will fail until one is turned on in Listenarr's settings."
				}
				return la.TextResult(msg), &la.ConfigOutput{DownloadClients: la.ToDownloadClients(items)}, nil

			case "settings":
				var raw map[string]any
				if err := client.Get(ctx, "/configuration/settings", nil, &raw); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				redactSecrets(raw)
				return la.TextResult(la.FormatJSON(raw)), &la.ConfigOutput{Settings: raw}, nil

			case "api_sources":
				var raw any
				if err := client.Get(ctx, "/configuration/apis", nil, &raw); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(la.FormatJSON(raw)), nil, nil

			case "unmatched":
				if args.RootFolderID == nil {
					return la.ErrResult("action=unmatched requires root_folder_id. Get IDs from action='root_folders'."), nil, nil
				}
				var raw any
				if err := client.Get(ctx, "/rootfolders/"+la.SanitizeIntID(*args.RootFolderID)+"/unmatched", nil, &raw); err != nil {
					return la.ErrResult("Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(fmt.Sprintf("Files in root folder %d that Listenarr could not match to a library entry:\n\n%s",
					*args.RootFolderID, la.FormatJSON(raw))), nil, nil

			default:
				return la.ErrUnknownAction(args.Action, "root_folders", "quality_profiles", "quality_profile_default",
					"download_clients", "settings", "api_sources", "unmatched"), nil, nil
			}
		})
	}
}

// redactSecrets masks credential-looking values in a settings document before
// it reaches the model. Listenarr's settings blob carries the instance API key
// and download-client passwords alongside ordinary preferences.
func redactSecrets(m map[string]any) {
	secretKeys := map[string]bool{
		"apiKey": true, "apikey": true, "password": true, "passwd": true,
		"token": true, "secret": true, "clientSecret": true, "webhookUrl": true,
		"botToken": true, "sessionKey": true,
	}
	for k, v := range m {
		if secretKeys[k] {
			if s, ok := v.(string); ok && s != "" {
				m[k] = la.MaskToken(s)
			}
			continue
		}
		switch child := v.(type) {
		case map[string]any:
			redactSecrets(child)
		case []any:
			for _, item := range child {
				if cm, ok := item.(map[string]any); ok {
					redactSecrets(cm)
				}
			}
		}
	}
}
