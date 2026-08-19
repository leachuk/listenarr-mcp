package tools

import (
	"fmt"
	"strings"
	"testing"
)

func sampleDownloads() []any {
	return []any{
		map[string]any{
			"id": "dl-1", "title": "Project Hail Mary", "artist": "Andy Weir",
			"status": "Downloading", "progress": 45.5, "totalSize": 524288000,
			"downloadedSize": 238551040, "downloadClientId": "qbit", "startedAt": "2026-08-19T10:00:00Z",
		},
		map[string]any{
			"id": "dl-2", "title": "Leviathan Wakes", "status": "ImportBlocked",
			"progress": 100, "totalSize": 629145600, "completedAt": "2026-08-18T22:14:00Z",
			"importBlockReason":   "PathNotFound",
			"importBlockMessages": []any{"Source path /downloads/complete/lw does not exist inside the Listenarr container"},
			"importAttempts":      3,
		},
	}
}

func TestDownloads_ListSurfacesImportBlockDetail(t *testing.T) {
	mc := newMockClient().on("GET /downloads", sampleDownloads())

	text := resultText(t, callTool(t, mc, "", "listenarr_downloads", map[string]any{"action": "list"}))

	// The block reason and message are the whole diagnostic value of this view.
	if !containsAll(text, "PathNotFound", "does not exist inside the Listenarr container") {
		t.Errorf("expected the import block explanation, got: %s", text)
	}
	if !strings.Contains(text, "45.5%") {
		t.Errorf("expected progress rendered as a percentage, got: %s", text)
	}
}

func TestDownloads_StatusFilterIsForwarded(t *testing.T) {
	mc := newMockClient().on("GET /downloads", sampleDownloads())

	callTool(t, mc, "", "listenarr_downloads", map[string]any{
		"action": "list", "status": "ImportBlocked",
	})

	if got := mc.lastCall().Params.Get("status"); got != "ImportBlocked" {
		t.Errorf("expected the status filter to reach Listenarr, got %q", got)
	}
}

func TestDownloads_ActiveUsesItsOwnEndpoint(t *testing.T) {
	mc := newMockClient().on("GET /downloads/active", []any{})

	text := resultText(t, callTool(t, mc, "", "listenarr_downloads", map[string]any{"action": "active"}))

	if !mc.calledWith("GET", "/downloads/active") {
		t.Error("expected the active endpoint")
	}
	if !strings.Contains(text, "No downloads are active") {
		t.Errorf("expected a plain-language empty message, got: %s", text)
	}
}

func TestDownloadGrab_AutoRequiresConfirmation(t *testing.T) {
	mc := newMockClient()

	text := resultText(t, callTool(t, mc, "", "listenarr_download_grab", map[string]any{
		"action": "auto", "audiobook_id": 42,
	}))

	if len(mc.calls) != 0 {
		t.Errorf("an unconfirmed grab must not start a download, got %d calls", len(mc.calls))
	}
	if !strings.Contains(text, "CONFIRMATION REQUIRED") {
		t.Errorf("expected a confirmation prompt, got: %s", text)
	}
}

func TestDownloadGrab_ConfirmedAutoCallsSearchAndDownload(t *testing.T) {
	mc := newMockClient().on("POST /download/search-and-download", map[string]any{
		"success": true, "message": "Grabbed", "downloadId": "dl-9", "indexerUsed": "MAM",
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_download_grab", map[string]any{
		"action": "auto", "audiobook_id": 42, "confirm": true,
	}))

	if !mc.calledWith("POST", "/download/search-and-download") {
		t.Error("expected the search-and-download endpoint")
	}
	body := mc.lastCall().Body.(map[string]any)
	if fmt.Sprint(body["audiobookId"]) != "42" {
		t.Errorf("expected audiobookId=42 in the body, got %v", body["audiobookId"])
	}
	if !strings.Contains(text, "dl-9") {
		t.Errorf("expected the new download id in the output, got: %s", text)
	}
}

func TestDownloadGrab_UnsuccessfulAutoExplainsWhatToTryNext(t *testing.T) {
	mc := newMockClient().on("POST /download/search-and-download", map[string]any{
		"success": false, "message": "No releases found",
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_download_grab", map[string]any{
		"action": "auto", "audiobook_id": 42, "confirm": true,
	}))

	if !strings.Contains(text, "no successful grab") {
		t.Errorf("expected the failure to be called out, got: %s", text)
	}
	if !strings.Contains(text, "listenarr_search") {
		t.Errorf("expected a suggested next step, got: %s", text)
	}
}

func TestDownloadGrab_SendRequiresAReference(t *testing.T) {
	mc := newMockClient()
	result := callTool(t, mc, "", "listenarr_download_grab", map[string]any{
		"action": "send", "confirm": true,
	})

	if !result.IsError {
		t.Error("expected an error when download_reference is missing")
	}
	if len(mc.calls) != 0 {
		t.Error("a missing reference must not reach the API")
	}
}

func TestDownloadGrab_SendForwardsTheReferenceVerbatim(t *testing.T) {
	mc := newMockClient().on("POST /download/send", map[string]any{
		"downloadId": "dl-10", "message": "Sent to download client successfully",
	})

	resultText(t, callTool(t, mc, "", "listenarr_download_grab", map[string]any{
		"action": "send", "download_reference": "ref-abc-123",
		"download_client_id": "qbit", "audiobook_id": 42, "confirm": true,
	}))

	body := mc.lastCall().Body.(map[string]any)
	if body["downloadReference"] != "ref-abc-123" {
		t.Errorf("the reference must be passed through untouched, got %v", body["downloadReference"])
	}
	if body["downloadClientId"] != "qbit" {
		t.Errorf("expected the client override to be forwarded, got %v", body["downloadClientId"])
	}
}

func TestDownloadGrab_ExpiredReferenceGivesAnActionableError(t *testing.T) {
	mc := newMockClient().fail("POST /download/send", fmt.Errorf("API error 410: reference expired"))

	result := callTool(t, mc, "", "listenarr_download_grab", map[string]any{
		"action": "send", "download_reference": "stale", "confirm": true,
	})

	if !result.IsError {
		t.Error("expected an error result")
	}
	text := resultText(t, result)
	if !strings.Contains(text, "expired") || !strings.Contains(text, "listenarr_search") {
		t.Errorf("the error should explain that references expire and how to get a fresh one, got: %s", text)
	}
}

func TestDownloadManage_RetryImportNeedsNoConfirmation(t *testing.T) {
	// Retrying an import is the repair action — gating it behind a confirmation
	// would push users toward deleting instead.
	mc := newMockClient().on("POST /downloads/dl-2/retry-import", map[string]any{"queued": true})

	resultText(t, callTool(t, mc, "", "listenarr_download_manage", map[string]any{
		"action": "retry_import", "id": "dl-2",
	}))

	if !mc.calledWith("POST", "/downloads/dl-2/retry-import") {
		t.Error("expected retry-import to run without a confirmation step")
	}
}

func TestDownloadManage_DestructiveActionsRequireConfirmation(t *testing.T) {
	for _, action := range []string{"remove", "remove_from_queue", "clear_completed", "clear_failed", "reprocess_all"} {
		t.Run(action, func(t *testing.T) {
			mc := newMockClient()
			text := resultText(t, callTool(t, mc, "", "listenarr_download_manage", map[string]any{
				"action": action, "id": "dl-1",
			}))

			if len(mc.calls) != 0 {
				t.Errorf("%s must not act without confirmation, got %d calls", action, len(mc.calls))
			}
			if !strings.Contains(text, "CONFIRMATION REQUIRED") {
				t.Errorf("expected a confirmation prompt for %s, got: %s", action, text)
			}
		})
	}
}

func TestDownloadManage_ConfirmedRemoveFromQueueCancelsAtTheClient(t *testing.T) {
	mc := newMockClient().on("DELETE /download/queue/dl-1", nil)

	resultText(t, callTool(t, mc, "", "listenarr_download_manage", map[string]any{
		"action": "remove_from_queue", "id": "dl-1", "confirm": true,
	}))

	if !mc.calledWith("DELETE", "/download/queue/dl-1") {
		t.Error("expected the queue endpoint, not the record endpoint")
	}
}

func TestDownloadManage_MissingIDIsRejected(t *testing.T) {
	mc := newMockClient()
	result := callTool(t, mc, "", "listenarr_download_manage", map[string]any{
		"action": "remove", "confirm": true,
	})

	if !result.IsError {
		t.Error("expected an error when id is missing")
	}
	if len(mc.calls) != 0 {
		t.Error("a missing id must not reach the API")
	}
}
