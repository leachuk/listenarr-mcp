package resources

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

func RegisterResources(server *mcp.Server, client la.Client) {

	// --- listenarr://system/info ---
	addJSONResource(server, client, resourceSpec{
		URI:         "listenarr://system/info",
		Name:        "Listenarr System Info",
		Title:       "System Info",
		Description: "Listenarr version, OS, runtime, memory, and CPU",
		Priority:    0.3,
		Endpoint:    "/system/info",
	})

	// --- listenarr://system/health ---
	addJSONResource(server, client, resourceSpec{
		URI:         "listenarr://system/health",
		Name:        "Service Health",
		Title:       "Health",
		Description: "Status of download clients and external metadata APIs",
		Priority:    0.6,
		Endpoint:    "/system/health",
	})

	// --- listenarr://system/storage ---
	addJSONResource(server, client, resourceSpec{
		URI:         "listenarr://system/storage",
		Name:        "Storage",
		Title:       "Storage",
		Description: "Disk usage for the data directory and every configured root folder",
		Priority:    0.4,
		Endpoint:    "/system/storage",
	})

	// --- listenarr://library ---
	server.AddResource(&mcp.Resource{
		URI:         "listenarr://library",
		Name:        "Audiobook Library",
		Title:       "Library",
		Description: "Every audiobook Listenarr manages, in compact form",
		MIMEType:    "application/json",
		Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: 0.9},
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		books, err := la.GetList(ctx, client, "/library", nil)
		if err != nil {
			return nil, fmt.Errorf("failed to get library: %w", err)
		}
		return jsonContents("listenarr://library", la.MapExtractTyped(books, la.ExtractAudiobook)), nil
	})

	// --- listenarr://library/wanted ---
	server.AddResource(&mcp.Resource{
		URI:         "listenarr://library/wanted",
		Name:        "Wanted Audiobooks",
		Title:       "Wanted",
		Description: "Monitored books with no file yet — the library's outstanding gaps",
		MIMEType:    "application/json",
		Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: 0.7},
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		books, err := la.GetList(ctx, client, "/library", nil)
		if err != nil {
			return nil, fmt.Errorf("failed to get library: %w", err)
		}
		wanted := make([]map[string]any, 0)
		for _, b := range books {
			if la.GetBool(b, "wanted") || (la.GetBool(b, "monitored") && la.GetInt(b, "fileCount") == 0) {
				wanted = append(wanted, la.ExtractAudiobook(b))
			}
		}
		return jsonContents("listenarr://library/wanted", wanted), nil
	})

	// --- listenarr://downloads/active ---
	server.AddResource(&mcp.Resource{
		URI:         "listenarr://downloads/active",
		Name:        "Active Downloads",
		Title:       "Active Downloads",
		Description: "Downloads currently in flight, with progress and any import blocks",
		MIMEType:    "application/json",
		Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: 0.8},
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		items, err := la.GetList(ctx, client, "/downloads/active", nil)
		if err != nil {
			return nil, fmt.Errorf("failed to get active downloads: %w", err)
		}
		return jsonContents("listenarr://downloads/active", la.MapExtractTyped(items, la.ExtractDownload)), nil
	})

	// --- listenarr://queue ---
	addJSONResource(server, client, resourceSpec{
		URI:         "listenarr://queue",
		Name:        "Download Client Queue",
		Title:       "Queue",
		Description: "The live queue as reported by the download clients themselves",
		Priority:    0.7,
		Endpoint:    "/download/queue",
	})

	// --- listenarr://rootfolders ---
	server.AddResource(&mcp.Resource{
		URI:         "listenarr://rootfolders",
		Name:        "Root Folders",
		Title:       "Root Folders",
		Description: "Configured library paths and their free space",
		MIMEType:    "application/json",
		Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: 0.5},
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		items, err := la.GetList(ctx, client, "/rootfolders", nil)
		if err != nil {
			return nil, fmt.Errorf("failed to get root folders: %w", err)
		}
		return jsonContents("listenarr://rootfolders", la.MapExtractTyped(items, la.ExtractRootFolder)), nil
	})

	// --- listenarr://qualityprofiles ---
	server.AddResource(&mcp.Resource{
		URI:         "listenarr://qualityprofiles",
		Name:        "Quality Profiles",
		Title:       "Quality Profiles",
		Description: "Quality profiles available when adding a book",
		MIMEType:    "application/json",
		Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: 0.5},
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		items, err := la.GetList(ctx, client, "/qualityprofile", nil)
		if err != nil {
			return nil, fmt.Errorf("failed to get quality profiles: %w", err)
		}
		return jsonContents("listenarr://qualityprofiles", la.MapExtractTyped(items, la.ExtractQualityProfile)), nil
	})

	// --- listenarr://indexers ---
	server.AddResource(&mcp.Resource{
		URI:         "listenarr://indexers",
		Name:        "Indexers",
		Title:       "Indexers",
		Description: "Configured torrent/NZB indexers and whether they are enabled",
		MIMEType:    "application/json",
		Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: 0.5},
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		items, err := la.GetList(ctx, client, "/indexers", nil)
		if err != nil {
			return nil, fmt.Errorf("failed to get indexers: %w", err)
		}
		return jsonContents("listenarr://indexers", la.MapExtractTyped(items, la.ExtractIndexer)), nil
	})

	// --- listenarr://history/recent ---
	server.AddResource(&mcp.Resource{
		URI:         "listenarr://history/recent",
		Name:        "Recent Activity",
		Title:       "Recent Activity",
		Description: "The most recent grabs, imports, and failures",
		MIMEType:    "application/json",
		Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: 0.6},
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		var result any
		if err := client.Get(ctx, "/history/recent", url.Values{"limit": {"25"}}, &result); err != nil {
			return nil, fmt.Errorf("failed to get recent history: %w", err)
		}
		records := la.ToSlice(result)
		if records == nil {
			if m := la.ToMap(result); m != nil {
				records = la.ToSlice(m["history"])
			}
		}
		return jsonContents("listenarr://history/recent", la.MapExtract(records, la.ExtractHistoryEntry)), nil
	})

	// --- listenarr://audiobooks/{id} (template) ---
	server.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "listenarr://audiobooks/{id}",
		Name:        "Audiobook Detail",
		Title:       "Audiobook",
		Description: "Full record for one audiobook by its library ID",
		MIMEType:    "application/json",
		Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: 0.6},
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		id := strings.TrimPrefix(req.Params.URI, "listenarr://audiobooks/")
		if id == "" {
			return nil, fmt.Errorf("audiobook ID missing from URI %q", req.Params.URI)
		}
		var raw map[string]any
		if err := client.Get(ctx, "/library/"+la.SanitizeID(id), nil, &raw); err != nil {
			return nil, fmt.Errorf("failed to get audiobook %s: %w", id, err)
		}
		return jsonContents(req.Params.URI, la.ExtractAudiobookDetail(raw)), nil
	})

	RegisterGuides(server)
}

type resourceSpec struct {
	URI         string
	Name        string
	Title       string
	Description string
	Priority    float64
	Endpoint    string
}

// addJSONResource registers a resource that is a straight pass-through of one
// Listenarr endpoint's JSON.
func addJSONResource(server *mcp.Server, client la.Client, spec resourceSpec) {
	server.AddResource(&mcp.Resource{
		URI:         spec.URI,
		Name:        spec.Name,
		Title:       spec.Title,
		Description: spec.Description,
		MIMEType:    "application/json",
		Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: spec.Priority},
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		var raw any
		if err := client.Get(ctx, spec.Endpoint, nil, &raw); err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", spec.Endpoint, err)
		}
		return jsonContents(spec.URI, raw), nil
	})
}

func jsonContents(uri string, payload any) *mcp.ReadResourceResult {
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{{
			URI:      uri,
			MIMEType: "application/json",
			Text:     la.FormatJSON(payload),
		}},
	}
}
