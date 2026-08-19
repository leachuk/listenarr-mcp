package tools

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// callTool registers the full tool set against a mock client and invokes one
// tool over an in-memory MCP transport, so tests exercise the real
// registration, schema validation, and dispatch path.
func callTool(t *testing.T, mc *mockClient, toolsets, toolName string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0.1"}, nil)
	RegisterTools(srv, mc, BuildToolFilter(toolsets, false, false))

	ct, st := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(t.Context(), st, nil); err != nil {
		t.Fatal("server connect:", err)
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1"}, nil)
	cs, err := client.Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal("client connect:", err)
	}
	t.Cleanup(func() { _ = cs.Close() })

	result, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: toolName, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", toolName, err)
	}
	return result
}

// resultText extracts the text content from a CallToolResult.
func resultText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) == 0 {
		t.Fatal("no content in result")
	}
	tc, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Content[0])
	}
	return tc.Text
}

// listToolNames returns every tool name registered under the given filter.
func listToolNames(t *testing.T, toolsets string, readOnly, disableDestructive bool) map[string]bool {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0.1"}, nil)
	RegisterTools(srv, newMockClient(), BuildToolFilter(toolsets, readOnly, disableDestructive))

	ct, st := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(t.Context(), st, nil); err != nil {
		t.Fatal("server connect:", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1"}, nil)
	cs, err := client.Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal("client connect:", err)
	}
	t.Cleanup(func() { _ = cs.Close() })

	res, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal("ListTools:", err)
	}
	names := map[string]bool{}
	for _, tool := range res.Tools {
		names[tool.Name] = true
	}
	return names
}

func TestToolsetMapNamesMatchRegisteredTools(t *testing.T) {
	registered := listToolNames(t, "", false, false)

	declared := map[string]bool{}
	for toolset, names := range ToolsetMap {
		for _, name := range names {
			if declared[name] {
				t.Errorf("tool %q appears in more than one toolset", name)
			}
			declared[name] = true
			if !registered[name] {
				t.Errorf("toolset %q declares %q, which is never registered", toolset, name)
			}
		}
	}
	for name := range registered {
		if !declared[name] {
			t.Errorf("tool %q is registered but missing from ToolsetMap, so --toolsets can never select it", name)
		}
	}
}

func TestBuildToolFilter_ToolsetSelection(t *testing.T) {
	names := listToolNames(t, "library,system", false, false)

	for _, want := range []string{"listenarr_library", "listenarr_library_add", "listenarr_system", "listenarr_history"} {
		if !names[want] {
			t.Errorf("expected %q to be registered", want)
		}
	}
	for _, notWant := range []string{"listenarr_search", "listenarr_indexers", "listenarr_download_grab"} {
		if names[notWant] {
			t.Errorf("%q should not be registered for toolsets=library,system", notWant)
		}
	}
}

func TestBuildToolFilter_ReadOnlyDropsEveryWriteTool(t *testing.T) {
	names := listToolNames(t, "", true, false)

	for _, want := range []string{"listenarr_library", "listenarr_search", "listenarr_downloads", "listenarr_config", "listenarr_system"} {
		if !names[want] {
			t.Errorf("read-only mode should keep %q", want)
		}
	}
	// Anything that can change state must be gone — a tool that is not
	// registered cannot be called no matter what the model attempts.
	for _, notWant := range []string{
		"listenarr_library_add", "listenarr_library_edit", "listenarr_library_delete",
		"listenarr_download_grab", "listenarr_download_manage", "listenarr_monitoring", "listenarr_indexers",
	} {
		if names[notWant] {
			t.Errorf("read-only mode must drop %q", notWant)
		}
	}
}

func TestBuildToolFilter_DisableDestructiveKeepsNonDestructiveWrites(t *testing.T) {
	names := listToolNames(t, "", false, true)

	if !names["listenarr_library_add"] {
		t.Error("disable-destructive should keep listenarr_library_add")
	}
	if !names["listenarr_library_edit"] {
		t.Error("disable-destructive should keep listenarr_library_edit")
	}
	for _, notWant := range []string{"listenarr_library_delete", "listenarr_download_manage"} {
		if names[notWant] {
			t.Errorf("disable-destructive must drop %q", notWant)
		}
	}
}

func TestBuildToolFilter_UnknownToolsetRegistersNothing(t *testing.T) {
	names := listToolNames(t, "not-a-toolset", false, false)
	if len(names) != 0 {
		t.Errorf("an unknown toolset should select no tools, got %d", len(names))
	}
}

func TestUnknownActionIsReportedAsError(t *testing.T) {
	mc := newMockClient()
	result := callTool(t, mc, "", "listenarr_library", map[string]any{"action": "teleport"})

	if !result.IsError {
		t.Error("expected IsError for an unknown action")
	}
	text := resultText(t, result)
	if !strings.Contains(text, "teleport") || !strings.Contains(text, "list") {
		t.Errorf("error should name the bad action and the valid ones, got: %s", text)
	}
	if len(mc.calls) != 0 {
		t.Errorf("an unknown action must not reach the Listenarr API, got %d calls", len(mc.calls))
	}
}
