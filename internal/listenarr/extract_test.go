package listenarr

import "testing"

func TestExtractAudiobook_OmitsEmptyFieldsButKeepsMonitored(t *testing.T) {
	item := ExtractAudiobook(map[string]any{
		"id": float64(1), "title": "Project Hail Mary",
		"authors": []any{"Andy Weir"}, "runtime": float64(970),
		"monitored": false, "series": "", "asin": "",
	})

	if item["title"] != "Project Hail Mary" {
		t.Errorf("title = %v", item["title"])
	}
	if item["runtime"] != "16h 10m" {
		t.Errorf("runtime = %v, want 16h 10m", item["runtime"])
	}
	// Empty optional fields should be absent, not present-and-blank.
	for _, key := range []string{"series", "asin", "quality"} {
		if _, ok := item[key]; ok {
			t.Errorf("expected %q to be omitted when empty", key)
		}
	}
	// monitored=false is meaningful, so it must always be present.
	if v, ok := item["monitored"]; !ok || v != false {
		t.Errorf("monitored should always be present, got %v (present=%v)", v, ok)
	}
}

func TestExtractAudiobookDetail_AddsFieldsTheCompactViewDrops(t *testing.T) {
	raw := map[string]any{
		"id": float64(1), "title": "Project Hail Mary", "monitored": true,
		"description": "A lone astronaut.", "genres": []any{"Science Fiction"},
		"isbn": []any{"9780593135204"}, "asin": "B08G9PRS1K",
		"publishedDate": "2021-05-04T00:00:00Z",
		"files":         []any{map[string]any{"id": float64(9), "path": "/books/phm.m4b", "size": float64(524288000)}},
	}

	compact := ExtractAudiobook(raw)
	if _, ok := compact["description"]; ok {
		t.Error("the compact view must not carry the description")
	}

	detail := ExtractAudiobookDetail(raw)
	if detail["description"] != "A lone astronaut." {
		t.Errorf("description = %v", detail["description"])
	}
	// Dates are truncated to the day — the time component is noise here.
	if detail["published_date"] != "2021-05-04" {
		t.Errorf("published_date = %v, want 2021-05-04", detail["published_date"])
	}
	links, ok := detail["external_urls"].(map[string]string)
	if !ok || links["Audible"] == "" {
		t.Errorf("expected external_urls built from the ASIN, got %v", detail["external_urls"])
	}
	files, ok := detail["files"].([]map[string]any)
	if !ok || len(files) != 1 || files[0]["size"] != "500.0 MB" {
		t.Errorf("expected one file with a formatted size, got %v", detail["files"])
	}
}

func TestExtractDownload_NormalisesProgressAndKeepsBlockDetail(t *testing.T) {
	item := ExtractDownload(map[string]any{
		"id": "dl-2", "title": "Leviathan Wakes", "status": "ImportBlocked",
		"progress": float64(100), "importBlockReason": "PathNotFound",
		"importBlockMessages": []any{"source path missing"},
		"importAttempts":      float64(3),
	})

	if item["progress"] != "100%" {
		t.Errorf("progress = %v, want 100%%", item["progress"])
	}
	if item["import_block_reason"] != "PathNotFound" {
		t.Errorf("import_block_reason = %v", item["import_block_reason"])
	}
	if msgs, ok := item["import_block_messages"].([]string); !ok || len(msgs) != 1 {
		t.Errorf("expected the block messages to survive, got %v", item["import_block_messages"])
	}
}

func TestExtractDownload_HandlesFractionalProgress(t *testing.T) {
	// Some download clients round-trip progress as 0.0-1.0 rather than 0-100.
	item := ExtractDownload(map[string]any{"id": "x", "progress": float64(0.5)})
	if item["progress"] != "50%" {
		t.Errorf("progress = %v, want 50%%", item["progress"])
	}
}

func TestExtractIndexerResult_PreservesTheDownloadReference(t *testing.T) {
	item := ExtractIndexerResult(map[string]any{
		"title": "PHM.M4B", "size": float64(524288000),
		"seeders": float64(42), "downloadReference": "ref-abc-123", "protocol": "torrent",
	})

	// This is the one field the grab tool cannot work without.
	if item["download_reference"] != "ref-abc-123" {
		t.Errorf("download_reference = %v", item["download_reference"])
	}
	if item["size"] != "500.0 MB" {
		t.Errorf("size = %v", item["size"])
	}
}

func TestExtractMetadataResult_FallsBackFromAuthorToArtist(t *testing.T) {
	// BaseSearchResult exposes Author as an alias of Artist, so payloads carry
	// one, the other, or both.
	withAuthor := ExtractMetadataResult(map[string]any{"title": "x", "author": "Andy Weir"})
	if withAuthor["author"] != "Andy Weir" {
		t.Errorf("author = %v", withAuthor["author"])
	}
	withArtist := ExtractMetadataResult(map[string]any{"title": "x", "artist": "Andy Weir"})
	if withArtist["author"] != "Andy Weir" {
		t.Errorf("expected artist to fill in for author, got %v", withArtist["author"])
	}
}

func TestExtractIndexer_MasksTheAPIKey(t *testing.T) {
	item := ExtractIndexer(map[string]any{
		"id": float64(1), "name": "MAM", "isEnabled": true,
		"apiKey": "abcdefghijklmnopqrstuvwxyz",
	})

	if item["api_key"] == "abcdefghijklmnopqrstuvwxyz" {
		t.Error("an indexer's API key must never be returned in full")
	}
	if item["api_key"] != "abcd...wxyz" {
		t.Errorf("api_key = %v, want a masked value", item["api_key"])
	}
}

func TestExtractRootFolder_FlagsLowSpace(t *testing.T) {
	low := ExtractRootFolder(map[string]any{"id": float64(1), "path": "/a", "freeSpace": float64(5368709120)})
	if low["low_space"] != true {
		t.Error("5 GB free should be flagged as low")
	}

	plenty := ExtractRootFolder(map[string]any{"id": float64(2), "path": "/b", "freeSpace": float64(2199023255552)})
	if _, ok := plenty["low_space"]; ok {
		t.Error("2 TB free should not be flagged")
	}
}

func TestExtractorsTolerateNilInput(t *testing.T) {
	// Listenarr omits null properties entirely, so extractors routinely see
	// sparse maps; a nil map must not panic.
	for name, fn := range map[string]func(map[string]any) map[string]any{
		"audiobook":       ExtractAudiobook,
		"audiobookDetail": ExtractAudiobookDetail,
		"download":        ExtractDownload,
		"indexerResult":   ExtractIndexerResult,
		"metadataResult":  ExtractMetadataResult,
		"history":         ExtractHistoryEntry,
		"indexer":         ExtractIndexer,
		"rootFolder":      ExtractRootFolder,
		"qualityProfile":  ExtractQualityProfile,
		"downloadClient":  ExtractDownloadClient,
		"logEntry":        ExtractLogEntry,
	} {
		if got := fn(nil); got == nil {
			t.Errorf("%s(nil) returned nil, want an empty map", name)
		}
	}
}
