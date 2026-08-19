package tools

import (
	"strings"
	"testing"
)

func sampleSearchResponse() map[string]any {
	return map[string]any{
		"metadataResults": []any{
			map[string]any{
				"title": "Project Hail Mary", "author": "Andy Weir", "asin": "B08G9PRS1K",
				"narrator": "Ray Porter", "publishYear": "2021", "runtime": 970,
				"description": "A lone astronaut.", "isEnriched": true, "metadataSource": "Audible",
			},
		},
		"indexerResults": []any{
			map[string]any{
				"title": "Project.Hail.Mary.2021.M4B", "size": 524288000,
				"seeders": 42, "leechers": 3, "protocol": "torrent",
				"indexer": "MAM", "indexerId": 1, "fileType": "m4b",
				"downloadReference": "ref-abc-123",
			},
		},
	}
}

func TestSearch_MetadataActionReturnsOnlyCatalogueResults(t *testing.T) {
	mc := newMockClient().on("GET /search", sampleSearchResponse())

	text := resultText(t, callTool(t, mc, "", "listenarr_search", map[string]any{
		"action": "metadata", "query": "Project Hail Mary",
	}))

	if !strings.Contains(text, "CATALOGUE") {
		t.Errorf("expected a catalogue section, got: %s", text)
	}
	if strings.Contains(text, "INDEXER RELEASES") {
		t.Errorf("action=metadata should not return indexer releases, got: %s", text)
	}
	// The result has to tell the model what the ASIN is for.
	if !strings.Contains(text, "listenarr_library_add") {
		t.Errorf("expected a pointer to the add tool, got: %s", text)
	}
}

func TestSearch_IndexersActionReturnsOnlyReleases(t *testing.T) {
	mc := newMockClient().on("GET /search", sampleSearchResponse())

	text := resultText(t, callTool(t, mc, "", "listenarr_search", map[string]any{
		"action": "indexers", "query": "Project Hail Mary",
	}))

	if !strings.Contains(text, "INDEXER RELEASES") {
		t.Errorf("expected an indexer section, got: %s", text)
	}
	if strings.Contains(text, "CATALOGUE") {
		t.Errorf("action=indexers should not return catalogue results, got: %s", text)
	}
	// The download_reference is the whole point of an indexer result.
	if !strings.Contains(text, "ref-abc-123") {
		t.Errorf("expected the download_reference to survive extraction, got: %s", text)
	}
	if !strings.Contains(text, "listenarr_download_grab") {
		t.Errorf("expected a pointer to the grab tool, got: %s", text)
	}
}

func TestSearch_AllActionReturnsBoth(t *testing.T) {
	mc := newMockClient().on("GET /search", sampleSearchResponse())

	text := resultText(t, callTool(t, mc, "", "listenarr_search", map[string]any{
		"action": "all", "query": "Project Hail Mary",
	}))

	if !containsAll(text, "CATALOGUE", "INDEXER RELEASES") {
		t.Errorf("expected both sections, got: %s", text)
	}
}

func TestSearch_EmptyResultsSuggestARecovery(t *testing.T) {
	mc := newMockClient().on("GET /search", map[string]any{
		"metadataResults": []any{}, "indexerResults": []any{},
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_search", map[string]any{
		"action": "all", "query": "nonexistent",
	}))

	if !strings.Contains(text, "Nothing found") {
		t.Errorf("expected an empty-result message, got: %s", text)
	}
	if !containsAll(text, "fuzzy_threshold", "listenarr_indexers") {
		t.Errorf("an empty result should suggest what to try next, got: %s", text)
	}
}

func TestSearch_IntelligentPassesTuningParameters(t *testing.T) {
	mc := newMockClient().on("GET /search/intelligent", []any{
		map[string]any{"title": "Project Hail Mary", "asin": "B08G9PRS1K", "score": 95},
	})

	text := resultText(t, callTool(t, mc, "", "listenarr_search", map[string]any{
		"action": "intelligent", "query": "hail mary weir",
		"fuzzy_threshold": 0.5, "strict": true, "limit": 10,
	}))

	params := mc.lastCall().Params
	if got := params.Get("fuzzyThreshold"); got != "0.50" {
		t.Errorf("expected fuzzyThreshold to be forwarded, got %q", got)
	}
	if got := params.Get("containmentMode"); got != "Strict" {
		t.Errorf("expected strict to map to containmentMode=Strict, got %q", got)
	}
	if got := params.Get("returnLimit"); got != "10" {
		t.Errorf("expected returnLimit=10, got %q", got)
	}
	if !strings.Contains(text, "match_score") {
		t.Errorf("expected the ranking score to be surfaced, got: %s", text)
	}
}

func TestSearch_EmptyQueryIsRejectedWithoutAnAPICall(t *testing.T) {
	mc := newMockClient()
	result := callTool(t, mc, "", "listenarr_search", map[string]any{
		"action": "metadata", "query": "   ",
	})

	if !result.IsError {
		t.Error("expected an error for a blank query")
	}
	if len(mc.calls) != 0 {
		t.Error("a blank query must not reach the API")
	}
}

func TestSearch_RegionDefaultsToUS(t *testing.T) {
	mc := newMockClient().on("GET /search", sampleSearchResponse())

	callTool(t, mc, "", "listenarr_search", map[string]any{
		"action": "metadata", "query": "test",
	})

	if got := mc.lastCall().Params.Get("region"); got != "us" {
		t.Errorf("expected region to default to us, got %q", got)
	}
}

func TestMetadata_SeriesBooksUnwrapsAnEnvelope(t *testing.T) {
	// The endpoint returns a bare array in some versions and an envelope in
	// others; both must flatten to the same book list.
	for _, payload := range []any{
		[]any{map[string]any{"title": "Leviathan Wakes", "asin": "B0055CPMTG"}},
		map[string]any{"books": []any{map[string]any{"title": "Leviathan Wakes", "asin": "B0055CPMTG"}}},
	} {
		mc := newMockClient().on("GET /metadata/series/books", payload)

		text := resultText(t, callTool(t, mc, "", "listenarr_metadata", map[string]any{
			"action": "series_books", "name": "The Expanse",
		}))

		if !strings.Contains(text, "Leviathan Wakes") {
			t.Errorf("expected the book list to be unwrapped from %T, got: %s", payload, text)
		}
		if !strings.Contains(text, "1 books for series") {
			t.Errorf("expected a count, got: %s", text)
		}
	}
}

func TestMetadata_RefreshUsesThePostEndpoint(t *testing.T) {
	mc := newMockClient().on("POST /metadata/author/refresh", map[string]any{"name": "Andy Weir"})

	callTool(t, mc, "", "listenarr_metadata", map[string]any{
		"action": "author", "name": "Andy Weir", "refresh": true,
	})

	if !mc.calledWith("POST", "/metadata/author/refresh") {
		t.Error("refresh=true should hit the refresh endpoint rather than the cached read")
	}
}

func TestMetadata_MissingNameIsRejected(t *testing.T) {
	mc := newMockClient()
	result := callTool(t, mc, "", "listenarr_metadata", map[string]any{"action": "series_books"})

	if !result.IsError {
		t.Error("expected an error when name is missing")
	}
	if len(mc.calls) != 0 {
		t.Error("a missing name must not reach the API")
	}
}
