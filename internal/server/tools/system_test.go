package tools

import (
	"fmt"
	"strings"
	"testing"
)

func TestSystemPing_DistinguishesUnreachableFromRejected(t *testing.T) {
	mc := newMockClient()
	mc.pingErr = fmt.Errorf("cannot reach Listenarr at http://listenarr.test:4545: connection refused")

	result := callTool(t, mc, "", "listenarr_system", map[string]any{"action": "ping"})

	if !result.IsError {
		t.Error("expected an error when Listenarr is unreachable")
	}
	text := resultText(t, result)
	// The hint has to name the Kubernetes-specific trap, which is the one that
	// actually bites: localhost inside the MCP pod is the MCP pod.
	if !containsAll(text, "LISTENARR_URL", "Service DNS name") {
		t.Errorf("expected a URL-focused hint, got: %s", text)
	}
	if !strings.Contains(text, "LISTENARR_API_KEY") {
		t.Errorf("expected the auth failure mode to be mentioned too, got: %s", text)
	}
}

func TestSystemPing_SuccessReportsTheURLItReached(t *testing.T) {
	mc := newMockClient()
	mc.pingInfo = map[string]any{"version": "1.4.0", "os": "linux"}

	text := resultText(t, callTool(t, mc, "", "listenarr_system", map[string]any{"action": "ping"}))

	if !containsAll(text, "Connected to Listenarr", "http://listenarr.test:4545", "1.4.0") {
		t.Errorf("expected the reachable URL and version, got: %s", text)
	}
}

func TestSystemLogs_FiltersByLevelAndSummarisesProblems(t *testing.T) {
	mc := newMockClient().on("GET /system/logs", []any{
		map[string]any{"level": "Error", "message": "Import failed: permission denied", "timestamp": "2026-08-19T10:00:00Z"},
		map[string]any{"level": "Information", "message": "Scan complete", "timestamp": "2026-08-19T10:01:00Z"},
		map[string]any{"level": "Error", "message": "Indexer timeout", "timestamp": "2026-08-19T10:02:00Z"},
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_system", map[string]any{
		"action": "logs", "level": "Error",
	}))

	if strings.Contains(text, "Scan complete") {
		t.Errorf("level=Error should exclude Information entries, got: %s", text)
	}
	if !containsAll(text, "permission denied", "Indexer timeout") {
		t.Errorf("expected both errors, got: %s", text)
	}
	if !strings.Contains(text, "Problems worth surfacing") {
		t.Errorf("expected a problem summary, got: %s", text)
	}
}

func TestHistory_ListUnwrapsThePagedEnvelope(t *testing.T) {
	mc := newMockClient().on("GET /history", map[string]any{
		"history": []any{
			map[string]any{"id": 1, "eventType": "Grabbed", "outcome": "Success", "title": "Project Hail Mary"},
			map[string]any{"id": 2, "eventType": "ImportFailed", "outcome": "Failure", "message": "path not found"},
		},
		"total": 57, "limit": 50, "offset": 0,
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_history", map[string]any{"action": "list"}))

	// The envelope's total must survive, not be replaced by the page size.
	if !strings.Contains(text, "57 history entries (showing 2)") {
		t.Errorf("expected the envelope total to be preserved, got: %s", text)
	}
	if !containsAll(text, "Grabbed", "ImportFailed") {
		t.Errorf("expected both entries, got: %s", text)
	}
}

func TestHistory_BareArrayEndpointsAlsoWork(t *testing.T) {
	mc := newMockClient().on("GET /history/audiobook/42", []any{
		map[string]any{"id": 3, "eventType": "Imported", "outcome": "Success"},
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_history", map[string]any{
		"action": "by_audiobook", "audiobook_id": 42,
	}))

	if !strings.Contains(text, "1 history entries") {
		t.Errorf("expected a bare array to be counted correctly, got: %s", text)
	}
}

func TestHistory_ListForwardsItsFilters(t *testing.T) {
	mc := newMockClient().on("GET /history", map[string]any{"history": []any{}, "total": 0})

	callTool(t, mc, "", "listenarr_history", map[string]any{
		"action": "list", "outcome": "Failure", "event_type": "ImportFailed",
		"from": "2026-08-01", "limit": 10, "offset": 20,
	})

	params := mc.lastCall().Params
	for key, want := range map[string]string{
		"outcome": "Failure", "eventType": "ImportFailed", "from": "2026-08-01",
		"limit": "10", "offset": "20",
	} {
		if got := params.Get(key); got != want {
			t.Errorf("expected %s=%s, got %q", key, want, got)
		}
	}
}

func TestConfig_RootFoldersWarnOnLowSpace(t *testing.T) {
	mc := newMockClient().on("GET /rootfolders", []any{
		// 5 GB free — well under the 20 GB threshold.
		map[string]any{"id": 1, "path": "/audiobooks", "freeSpace": 5368709120},
		map[string]any{"id": 2, "path": "/archive", "freeSpace": 2199023255552},
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_config", map[string]any{"action": "root_folders"}))

	if !strings.Contains(text, "Warning") || !strings.Contains(text, "/audiobooks") {
		t.Errorf("expected a low-space warning for /audiobooks, got: %s", text)
	}
	if strings.Contains(text, "Warning: /archive") {
		t.Errorf("/archive has plenty of space and should not be flagged, got: %s", text)
	}
}

func TestConfig_SettingsRedactsSecrets(t *testing.T) {
	mc := newMockClient().on("GET /configuration/settings", map[string]any{
		"apiKey":         "super-secret-api-key-value",
		"defaultRegion":  "us",
		"downloadClient": map[string]any{"password": "hunter2-and-then-some", "host": "qbit"},
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_config", map[string]any{"action": "settings"}))

	if strings.Contains(text, "super-secret-api-key-value") {
		t.Error("the instance API key must not be echoed back in full")
	}
	if strings.Contains(text, "hunter2-and-then-some") {
		t.Error("nested credentials must be redacted too")
	}
	// Non-secret settings should still be readable.
	if !strings.Contains(text, "us") {
		t.Errorf("expected ordinary settings to survive redaction, got: %s", text)
	}
}

func TestConfig_DownloadClientsWarnWhenNoneAreEnabled(t *testing.T) {
	mc := newMockClient().on("GET /download-clients", []any{
		map[string]any{"id": "qbit", "name": "qBittorrent", "isEnabled": false, "apiKey": "abcdefghijklmnop"},
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_config", map[string]any{"action": "download_clients"}))

	if !strings.Contains(text, "No download client is enabled") {
		t.Errorf("expected a warning that grabs will fail, got: %s", text)
	}
	if strings.Contains(text, "abcdefghijklmnop") {
		t.Error("download client credentials must be masked")
	}
}

func TestIndexers_EmptyListExplainsTheConsequence(t *testing.T) {
	mc := newMockClient().on("GET /indexers/enabled", []any{})

	text := resultText(t, callTool(t, mc, "", "listenarr_indexers", map[string]any{"action": "enabled"}))

	if !strings.Contains(text, "No indexers are configured and enabled") {
		t.Errorf("expected an explanation of the empty state, got: %s", text)
	}
}

func TestIndexers_DeleteRequiresConfirmation(t *testing.T) {
	mc := newMockClient()

	text := resultText(t, callTool(t, mc, "", "listenarr_indexers", map[string]any{
		"action": "delete", "id": 1,
	}))

	if len(mc.calls) != 0 {
		t.Error("an unconfirmed indexer delete must not reach the API")
	}
	if !strings.Contains(text, "CONFIRMATION REQUIRED") {
		t.Errorf("expected a confirmation prompt, got: %s", text)
	}
}

func TestMonitoring_MonitorAuthorRequiresConfirmationAndStatesTheScope(t *testing.T) {
	mc := newMockClient()

	text := resultText(t, callTool(t, mc, "", "listenarr_monitoring", map[string]any{
		"action": "monitor_author", "name": "Andy Weir", "monitor_existing": true,
	}))

	if len(mc.calls) != 0 {
		t.Error("an unconfirmed subscription must not reach the API")
	}
	// Backfilling a whole catalogue is the expensive case; the warning must say so.
	if !strings.Contains(text, "back catalogue") {
		t.Errorf("expected the warning to spell out the backfill scope, got: %s", text)
	}
}

func TestMonitoring_StatusIsReadOnlyAndNeedsNoConfirmation(t *testing.T) {
	mc := newMockClient().on("GET /authors/monitoring/status", map[string]any{
		"monitored": false, "booksInLibrary": 2, "booksInCatalogue": 9,
	})

	resultText(t, callTool(t, mc, "", "listenarr_monitoring", map[string]any{
		"action": "author_status", "name": "Andy Weir",
	}))

	if !mc.calledWith("GET", "/authors/monitoring/status") {
		t.Error("expected the status check to run without confirmation")
	}
}

func TestMonitoring_SeriesRoutesToTheSeriesController(t *testing.T) {
	mc := newMockClient().on("GET /series/monitoring/status", map[string]any{"monitored": true})

	callTool(t, mc, "", "listenarr_monitoring", map[string]any{
		"action": "series_status", "name": "The Expanse",
	})

	if !mc.calledWith("GET", "/series/monitoring/status") {
		t.Errorf("series must route to /series/monitoring, calls were: %+v", mc.calls)
	}
}
