package tools

import (
	"fmt"
	"strings"
	"testing"

	la "listenarr-mcp/internal/listenarr"
)

func TestLibraryList_ReturnsCompactBooks(t *testing.T) {
	mc := newMockClient().on("GET /library", sampleLibrary())

	text := resultText(t, callTool(t, mc, "", "listenarr_library", map[string]any{"action": "list"}))

	if !containsAll(text, "Project Hail Mary", "Leviathan Wakes", "Caliban's War") {
		t.Errorf("expected all three books, got: %s", text)
	}
	// Runtime should be rendered in the form a listener thinks in, not raw minutes.
	if !strings.Contains(text, "16h 10m") {
		t.Errorf("expected runtime formatted as hours and minutes, got: %s", text)
	}
	if !strings.Contains(text, "3 audiobooks match") {
		t.Errorf("expected a match count, got: %s", text)
	}
}

func TestLibraryList_FiltersAreAppliedClientSide(t *testing.T) {
	cases := []struct {
		name     string
		args     map[string]any
		expect   []string
		excluded []string
	}{
		{
			name:     "by series",
			args:     map[string]any{"action": "list", "series": "The Expanse"},
			expect:   []string{"Leviathan Wakes", "Caliban's War"},
			excluded: []string{"Project Hail Mary"},
		},
		{
			name:     "by author is case-insensitive",
			args:     map[string]any{"action": "list", "author": "andy weir"},
			expect:   []string{"Project Hail Mary"},
			excluded: []string{"Leviathan Wakes"},
		},
		{
			name:     "by wanted",
			args:     map[string]any{"action": "list", "wanted": true},
			expect:   []string{"Leviathan Wakes"},
			excluded: []string{"Project Hail Mary", "Caliban's War"},
		},
		{
			name:     "monitored=false selects only unmonitored",
			args:     map[string]any{"action": "list", "monitored": false},
			expect:   []string{"Caliban's War"},
			excluded: []string{"Project Hail Mary", "Leviathan Wakes"},
		},
		{
			name:     "query matches the narrator too",
			args:     map[string]any{"action": "list", "query": "Ray Porter"},
			expect:   []string{"Project Hail Mary"},
			excluded: []string{"Leviathan Wakes"},
		},
		{
			name:     "by status",
			args:     map[string]any{"action": "list", "status": "Missing"},
			expect:   []string{"Leviathan Wakes"},
			excluded: []string{"Project Hail Mary"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mc := newMockClient().on("GET /library", sampleLibrary())
			text := resultText(t, callTool(t, mc, "", "listenarr_library", tc.args))

			for _, want := range tc.expect {
				if !strings.Contains(text, want) {
					t.Errorf("expected %q in results, got: %s", want, text)
				}
			}
			for _, notWant := range tc.excluded {
				if strings.Contains(text, notWant) {
					t.Errorf("did not expect %q in results, got: %s", notWant, text)
				}
			}
		})
	}
}

func TestLibraryList_LimitCapsResultsButReportsTheTotal(t *testing.T) {
	mc := newMockClient().on("GET /library", sampleLibrary())

	text := resultText(t, callTool(t, mc, "", "listenarr_library", map[string]any{
		"action": "list", "limit": 1,
	}))

	if !strings.Contains(text, "3 audiobooks match (showing 1") {
		t.Errorf("expected the total to survive the limit, got: %s", text)
	}
	if !strings.Contains(text, "2 more match") {
		t.Errorf("expected a hint about the remaining results, got: %s", text)
	}
}

func TestLibraryGet_RequiresID(t *testing.T) {
	mc := newMockClient()
	result := callTool(t, mc, "", "listenarr_library", map[string]any{"action": "get"})

	if !result.IsError {
		t.Error("expected an error when id is missing")
	}
	if len(mc.calls) != 0 {
		t.Error("a missing id must not produce an API call")
	}
}

func TestLibraryGet_ReturnsDetailFieldsAbsentFromTheCompactView(t *testing.T) {
	mc := newMockClient().on("GET /library/1", map[string]any{
		"id": 1, "title": "Project Hail Mary",
		"authors": []any{"Andy Weir"}, "asin": "B08G9PRS1K",
		"description": "A lone astronaut must save the earth.",
		"genres":      []any{"Science Fiction"},
		"isbn":        []any{"9780593135204"},
		"monitored":   true,
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_library", map[string]any{
		"action": "get", "id": 1,
	}))

	if !containsAll(text, "A lone astronaut", "Science Fiction", "9780593135204") {
		t.Errorf("expected detail-only fields, got: %s", text)
	}
	// The detail view should hand the user somewhere to click through to.
	if !containsAll(text, "external_urls", "audible.com/pd/B08G9PRS1K") {
		t.Errorf("expected external links built from the ASIN, got: %s", text)
	}
}

func TestLibraryAdd_ResolvesTheASINBeforeAdding(t *testing.T) {
	// The metadata endpoint returns AudibleBookResponse: authors, narrators,
	// genres, and series are OBJECT lists, and runtime is lengthMinutes.
	// /library/add binds string lists — posting this shape verbatim fails with
	// "The JSON value could not be converted to System.String. Path: $.metadata.authors".
	mc := newMockClient().
		on("GET /metadata/audible/B08G9PRS1K", map[string]any{
			"title": "Project Hail Mary", "asin": "B08G9PRS1K",
			"authors":       []any{map[string]any{"name": "Andy Weir", "asin": "B00G0WYW92"}},
			"narrators":     []any{map[string]any{"name": "Ray Porter"}},
			"genres":        []any{map[string]any{"name": "Science Fiction", "type": "genre"}},
			"series":        []any{map[string]any{"name": "Hail Mary", "position": "1", "asin": "B0SERIES"}},
			"lengthMinutes": float64(970),
			"releaseDate":   "2021-05-04T00:00:00Z",
			"isbn":          "9780593135204",
		}).
		on("POST /library/add", map[string]any{"id": 7, "title": "Project Hail Mary", "monitored": true})

	text := resultText(t, callTool(t, mc, "", "listenarr_library_add", map[string]any{
		"asin": "B08G9PRS1K",
	}))

	if !mc.calledWith("GET", "/metadata/audible/B08G9PRS1K") {
		t.Error("expected the ASIN to be resolved through the catalogue first")
	}
	if !mc.calledWith("POST", "/library/add") {
		t.Error("expected the book to be added")
	}
	// The resolved metadata document must be what gets posted.
	body, ok := mc.lastCall().Body.(map[string]any)
	if !ok {
		t.Fatalf("expected a map body, got %T", mc.lastCall().Body)
	}
	meta, ok := body["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("expected flattened metadata in the add request, got %T", body["metadata"])
	}
	// Object lists must arrive as plain string lists or binding fails.
	if authors := la.ToStringSlice(meta["authors"]); len(authors) != 1 || authors[0] != "Andy Weir" {
		t.Errorf("authors must be flattened to name strings, got %v", meta["authors"])
	}
	if narrators := la.ToStringSlice(meta["narrators"]); len(narrators) != 1 || narrators[0] != "Ray Porter" {
		t.Errorf("narrators must be flattened, got %v", meta["narrators"])
	}
	if meta["series"] != "Hail Mary" || meta["seriesNumber"] != "1" {
		t.Errorf("series objects must map to series/seriesNumber strings, got %v / %v", meta["series"], meta["seriesNumber"])
	}
	if fmt.Sprint(meta["runtime"]) != "970" {
		t.Errorf("lengthMinutes must map to runtime, got %v", meta["runtime"])
	}
	if meta["publishedDate"] != "2021-05-04" || meta["publishYear"] != "2021" {
		t.Errorf("releaseDate must map to publishedDate/publishYear, got %v / %v", meta["publishedDate"], meta["publishYear"])
	}
	if isbn := la.ToStringSlice(meta["isbn"]); len(isbn) != 1 || isbn[0] != "9780593135204" {
		t.Errorf("a single isbn string must become a list, got %v", meta["isbn"])
	}
	if body["monitored"] != true {
		t.Errorf("expected monitored to default to true, got %v", body["monitored"])
	}
	if !strings.Contains(text, "Added to library") {
		t.Errorf("expected a success message, got: %s", text)
	}
}

func TestLibraryAdd_BadASINFailsBeforeAnythingIsCreated(t *testing.T) {
	mc := newMockClient().fail("GET /metadata/audible/NOPE", fmt.Errorf("API error 404: not found"))

	result := callTool(t, mc, "", "listenarr_library_add", map[string]any{"asin": "NOPE"})

	if !result.IsError {
		t.Error("expected an error for an unresolvable ASIN")
	}
	if mc.calledWith("POST", "/library/add") {
		t.Error("nothing should be added when the ASIN cannot be resolved")
	}
	if !strings.Contains(resultText(t, result), "listenarr_search") {
		t.Error("the error should point at how to find a valid ASIN")
	}
}

func TestLibraryDelete_WithoutConfirmChangesNothing(t *testing.T) {
	mc := newMockClient()

	text := resultText(t, callTool(t, mc, "", "listenarr_library_delete", map[string]any{
		"id": 1, "delete_files": true,
	}))

	if len(mc.calls) != 0 {
		t.Errorf("an unconfirmed delete must not call the API, got %d calls", len(mc.calls))
	}
	if !strings.Contains(text, "CONFIRMATION REQUIRED") {
		t.Errorf("expected a confirmation prompt, got: %s", text)
	}
	// The warning has to say that files are going, not just the entry.
	if !strings.Contains(text, "audio files on disk") {
		t.Errorf("the warning should spell out that files will be erased, got: %s", text)
	}
}

func TestLibraryDelete_ConfirmedSingleDeleteUsesTheSingleEndpoint(t *testing.T) {
	mc := newMockClient().on("DELETE /library/1", nil)

	resultText(t, callTool(t, mc, "", "listenarr_library_delete", map[string]any{
		"id": 1, "confirm": true,
	}))

	if !mc.calledWith("DELETE", "/library/1") {
		t.Error("expected a single-book delete")
	}
	if got := mc.lastCall().Params.Get("deleteFiles"); got != "false" {
		t.Errorf("delete_files should default to false, got %q", got)
	}
}

func TestLibraryDelete_ConfirmedBulkDeleteUsesTheBulkEndpoint(t *testing.T) {
	mc := newMockClient().on("POST /library/delete-bulk", map[string]any{"deleted": 2})

	resultText(t, callTool(t, mc, "", "listenarr_library_delete", map[string]any{
		"ids": []any{1, 2}, "confirm": true, "delete_files": true,
	}))

	if !mc.calledWith("POST", "/library/delete-bulk") {
		t.Error("expected the bulk delete endpoint for multiple ids")
	}
	body := mc.lastCall().Body.(map[string]any)
	if body["deleteFiles"] != true {
		t.Errorf("expected deleteFiles to be passed through, got %v", body["deleteFiles"])
	}
}

func TestLibraryEdit_RenameRequiresConfirmation(t *testing.T) {
	mc := newMockClient()

	text := resultText(t, callTool(t, mc, "", "listenarr_library_edit", map[string]any{
		"action": "rename", "id": 1,
	}))

	if len(mc.calls) != 0 {
		t.Error("an unconfirmed rename must not touch the API")
	}
	if !strings.Contains(text, "CONFIRMATION REQUIRED") {
		t.Errorf("expected a confirmation prompt, got: %s", text)
	}
}

func TestLibraryEdit_RenamePreviewIsSafeAndNeedsNoConfirmation(t *testing.T) {
	mc := newMockClient().on("POST /library/1/rename/preview", map[string]any{
		"from": "/books/old.m4b", "to": "/books/new.m4b",
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_library_edit", map[string]any{
		"action": "rename_preview", "id": 1,
	}))

	if !mc.calledWith("POST", "/library/1/rename/preview") {
		t.Error("expected the preview endpoint to be called without confirmation")
	}
	if !strings.Contains(text, "nothing has changed on disk yet") {
		t.Errorf("the preview should say it changed nothing, got: %s", text)
	}
}

func TestLibraryEdit_UpdateWithNoFieldsIsRejected(t *testing.T) {
	mc := newMockClient()

	result := callTool(t, mc, "", "listenarr_library_edit", map[string]any{
		"action": "update", "id": 1,
	})

	if !result.IsError {
		t.Error("expected an error when update has nothing to change")
	}
	if len(mc.calls) != 0 {
		t.Error("an empty update must not reach the API")
	}
}

func TestLibraryEdit_MonitorSendsTheRightFlag(t *testing.T) {
	mc := newMockClient().on("PUT /library/3", map[string]any{"id": 3, "monitored": true})

	resultText(t, callTool(t, mc, "", "listenarr_library_edit", map[string]any{
		"action": "monitor", "id": 3,
	}))

	body := mc.lastCall().Body.(map[string]any)
	if body["monitored"] != true {
		t.Errorf("expected monitored=true, got %v", body["monitored"])
	}
}
