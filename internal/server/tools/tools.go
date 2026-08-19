package tools

import (
	"log"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

// ToolsetMap maps toolset names to the tool names they contain.
// Used with --toolsets flag to enable groups of related tools.
var ToolsetMap = map[string][]string{
	"library": {
		"listenarr_library",
		"listenarr_library_add",
		"listenarr_library_edit",
		"listenarr_library_delete",
	},
	"search": {
		"listenarr_search",
		"listenarr_metadata",
	},
	"downloads": {
		"listenarr_downloads",
		"listenarr_download_grab",
		"listenarr_download_manage",
	},
	"monitoring": {
		"listenarr_monitoring",
	},
	"indexers": {
		"listenarr_indexers",
	},
	"config": {
		"listenarr_config",
	},
	"system": {
		"listenarr_system",
		"listenarr_history",
	},
}

// Shared tool annotation presets used by all register*Tools functions.
var (
	AnnotReadOnly    = &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: la.BoolPtr(false)}
	AnnotWriteOp     = &mcp.ToolAnnotations{ReadOnlyHint: false, IdempotentHint: true, OpenWorldHint: la.BoolPtr(false)}
	AnnotWriteCreate = &mcp.ToolAnnotations{ReadOnlyHint: false, IdempotentHint: false, OpenWorldHint: la.BoolPtr(false)}
	AnnotDestructive = &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: la.BoolPtr(true), OpenWorldHint: la.BoolPtr(false)}
)

// BuildToolFilter creates the enabled() callback used by all register*Tools functions.
// It supports three filtering dimensions:
//   - toolsets: comma-separated toolset names (e.g. "library,search,downloads")
//   - readOnly: when true, only tools with ReadOnlyHint=true are registered
//   - disableDestructive: when true, tools with DestructiveHint=true are skipped
func BuildToolFilter(toolsets string, readOnly, disableDestructive bool) func(string, *mcp.ToolAnnotations) bool {
	// Build the set of allowed tool names from toolsets
	var allowed map[string]bool
	if toolsets != "" {
		allowed = make(map[string]bool)
		for _, ts := range strings.Split(toolsets, ",") {
			ts = strings.TrimSpace(ts)
			if ts == "" {
				continue
			}
			tools, ok := ToolsetMap[ts]
			if !ok {
				valid := make([]string, 0, len(ToolsetMap))
				for name := range ToolsetMap {
					valid = append(valid, name)
				}
				log.Printf("WARNING: unknown toolset %q (valid: %s)", ts, strings.Join(valid, ", "))
				continue
			}
			for _, t := range tools {
				allowed[t] = true
			}
		}
	}

	return func(name string, annotations *mcp.ToolAnnotations) bool {
		// Toolset filter: if toolsets specified, tool must be in an enabled set
		if allowed != nil && !allowed[name] {
			return false
		}

		// Annotation-based filters
		if annotations == nil {
			// Tools with no annotations are not read-only and not destructive
			return !readOnly
		}
		if readOnly && !annotations.ReadOnlyHint {
			return false
		}
		if disableDestructive && annotations.DestructiveHint != nil && *annotations.DestructiveHint {
			return false
		}

		return true
	}
}

func RegisterTools(server *mcp.Server, client la.Client, enabled func(string, *mcp.ToolAnnotations) bool) {
	RegisterLibraryTools(server, client, enabled)
	RegisterSearchTools(server, client, enabled)
	RegisterDownloadTools(server, client, enabled)
	RegisterMonitoringTools(server, client, enabled)
	RegisterIndexerTools(server, client, enabled)
	RegisterConfigTools(server, client, enabled)
	RegisterSystemTools(server, client, enabled)
}
