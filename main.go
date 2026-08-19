package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"listenarr-mcp/internal/server"
)

func main() {
	var cfg server.Config

	rootCmd := &cobra.Command{
		Use:   "listenarr-mcp",
		Short: "Listenarr MCP Server",
		Long:  "Model Context Protocol server for Listenarr audiobook collection management.",
		Run: func(_ *cobra.Command, _ []string) {
			server.Run(cfg)
		},
	}

	flags := rootCmd.Flags()
	flags.StringVar(&cfg.Toolsets, "toolsets", "", "comma-separated toolset groups to enable (default: all)")
	flags.BoolVar(&cfg.ReadOnly, "read-only", false, "only register read-only tools (no writes, grabs, or deletions)")
	flags.BoolVar(&cfg.DisableDestructive, "disable-destructive", false, "skip destructive tools (delete, cancel, purge) while allowing other writes")
	flags.BoolVar(&cfg.HTTPMode, "http", false, "run as HTTP server instead of stdio")
	flags.StringVar(&cfg.HTTPAddr, "addr", "127.0.0.1:8080", "HTTP listen address (only used with --http)")
	flags.StringVar(&cfg.HTTPToken, "http-token", "", "bearer token for HTTP authentication (only used with --http)")

	rootCmd.SetUsageTemplate(usageTemplate())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func usageTemplate() string {
	var sb strings.Builder

	sb.WriteString(`Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}

Environment variables:
  LISTENARR_URL              Server URL (default: http://listenarr:4545)
  LISTENARR_API_KEY          API key (required) — Listenarr Settings → General
  LISTENARR_API_VERSION      API version segment (default: v1)
  LISTENARR_TIMEOUT_SECONDS  HTTP timeout for Listenarr calls (default: 60)

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}

Toolsets:
`)

	tsMap := server.ToolsetNames()
	names := make([]string, 0, len(tsMap))
	for name := range tsMap {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Fprintf(&sb, "  %-12s %s\n", name, strings.Join(tsMap[name], ", "))
	}

	sb.WriteString(`
Examples:
  listenarr-mcp                                            # stdio (default)
  listenarr-mcp --http                                     # HTTP on 127.0.0.1:8080
  listenarr-mcp --http --http-token secret                 # HTTP with auth
  listenarr-mcp --http --addr 0.0.0.0:8080 --http-token s  # HTTP for Kubernetes
  listenarr-mcp --read-only                                # nothing can be changed
  listenarr-mcp --toolsets library,search,system           # limited tool surface
`)

	return sb.String()
}
