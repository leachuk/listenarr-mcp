package resources

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// guide describes one static reference document exposed as a resource. These
// cost no API calls and answer the setup and troubleshooting questions that
// come up repeatedly.
type guide struct {
	slug        string
	name        string
	title       string
	description string
	body        string
}

var guides = []guide{
	{
		slug:        "getting-started",
		name:        "Guide: Getting Started",
		title:       "Getting Started",
		description: "How Listenarr's pieces fit together and the order to do things in",
		body:        guideGettingStarted,
	},
	{
		slug:        "adding-books",
		name:        "Guide: Adding Books",
		title:       "Adding Books",
		description: "The catalogue → library → indexer → download client pipeline, end to end",
		body:        guideAddingBooks,
	},
	{
		slug:        "troubleshooting",
		name:        "Guide: Troubleshooting",
		title:       "Troubleshooting",
		description: "Diagnosing failed searches, stuck downloads, and blocked imports",
		body:        guideTroubleshooting,
	},
	{
		slug:        "kubernetes",
		name:        "Guide: Kubernetes",
		title:       "Kubernetes",
		description: "Running this MCP server next to Listenarr in a cluster",
		body:        guideKubernetes,
	},
}

func RegisterGuides(server *mcp.Server) {
	for _, g := range guides {
		g := g
		uri := "listenarr://guides/" + g.slug
		server.AddResource(&mcp.Resource{
			URI:         uri,
			Name:        g.name,
			Title:       g.title,
			Description: g.description,
			MIMEType:    "text/markdown",
			Annotations: &mcp.Annotations{Audience: []mcp.Role{"assistant"}, Priority: 0.2},
		}, func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{
					URI:      uri,
					MIMEType: "text/markdown",
					Text:     g.body,
				}},
			}, nil
		})
	}
}

// GuideURIs lists every registered guide URI, for the server instructions.
func GuideURIs() []string {
	out := make([]string, 0, len(guides))
	for _, g := range guides {
		out = append(out, fmt.Sprintf("listenarr://guides/%s", g.slug))
	}
	return out
}
