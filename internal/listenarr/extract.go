package listenarr

import (
	"strconv"
	"strings"
)

// Listenarr serialises with ASP.NET Core's web defaults, so every property
// arrives camelCased. Enums arrive as their declared string names
// ("Downloading", "ImportBlocked") via JsonStringEnumConverter, and null
// properties are omitted entirely (DefaultIgnoreCondition=WhenWritingNull).

// ExtractAudiobook flattens a library list item or full audiobook record into
// the compact shape used by list-returning tools.
func ExtractAudiobook(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	item := map[string]any{
		"id":    GetInt(m, "id"),
		"title": GetString(m, "title"),
	}
	if authors := ToStringSlice(m["authors"]); len(authors) > 0 {
		item["authors"] = authors
	}
	if narrators := ToStringSlice(m["narrators"]); len(narrators) > 0 {
		item["narrators"] = narrators
	}
	if year := GetString(m, "publishYear"); year != "" {
		item["publish_year"] = year
	}
	if series := GetString(m, "series"); series != "" {
		item["series"] = series
		if num := GetString(m, "seriesNumber"); num != "" {
			item["series_number"] = num
		}
	}
	if asin := GetString(m, "asin"); asin != "" {
		item["asin"] = asin
	}
	if rt := GetInt(m, "runtime"); rt > 0 {
		item["runtime"] = FormatRuntime(rt)
		item["runtime_minutes"] = rt
	}
	if status := GetString(m, "status"); status != "" {
		item["status"] = status
	}
	item["monitored"] = GetBool(m, "monitored")
	if GetBool(m, "wanted") {
		item["wanted"] = true
	}
	if n := GetInt(m, "fileCount"); n > 0 {
		item["file_count"] = n
	}
	if size := GetInt64(m, "fileSize"); size > 0 {
		item["file_size"] = FormatSize(size)
	}
	if q := GetString(m, "quality"); q != "" {
		item["quality"] = q
	}
	if pid := GetIntPtr(m, "qualityProfileId"); pid != nil {
		item["quality_profile_id"] = *pid
	}
	return item
}

// ExtractAudiobookDetail returns the full record, including the fields the
// compact view deliberately omits (description, genres, identifiers, files).
func ExtractAudiobookDetail(m map[string]any) map[string]any {
	item := ExtractAudiobook(m)
	if m == nil {
		return item
	}

	if sub := GetString(m, "subtitle"); sub != "" {
		item["subtitle"] = sub
	}
	if desc := GetString(m, "description"); desc != "" {
		item["description"] = desc
	}
	if pub := GetString(m, "publisher"); pub != "" {
		item["publisher"] = pub
	}
	if lang := GetString(m, "language"); lang != "" {
		item["language"] = lang
	}
	if d := GetString(m, "publishedDate"); d != "" {
		item["published_date"] = Truncate(d, DateOnlyLen)
	}
	if genres := ToStringSlice(m["genres"]); len(genres) > 0 {
		item["genres"] = genres
	}
	if tags := ToStringSlice(m["tags"]); len(tags) > 0 {
		item["tags"] = tags
	}
	if ed := GetString(m, "edition"); ed != "" {
		item["edition"] = ed
	}
	if GetBool(m, "abridged") {
		item["abridged"] = true
	}
	if GetBool(m, "explicit") {
		item["explicit"] = true
	}

	// Identifiers and the external pages they resolve to.
	isbns := ToStringSlice(m["isbn"])
	if len(isbns) > 0 {
		item["isbn"] = isbns
	}
	asin := GetString(m, "asin")
	olid := GetString(m, "openLibraryId")
	if olid != "" {
		item["open_library_id"] = olid
	}
	if links := BuildExternalLinks(asin, olid, isbns); len(links) > 0 {
		item["external_urls"] = links
	}

	// Paths and files on disk.
	if bp := GetString(m, "basePath"); bp != "" {
		item["base_path"] = bp
	}
	if fp := GetString(m, "filePath"); fp != "" {
		item["file_path"] = fp
	}
	if files := ToSlice(m["files"]); len(files) > 0 {
		item["files"] = MapExtract(files, ExtractAudiobookFile)
	}
	if memberships := ToSlice(m["seriesMemberships"]); len(memberships) > 0 {
		item["series_memberships"] = MapExtract(memberships, func(sm map[string]any) map[string]any {
			return map[string]any{
				"series": GetString(sm, "series"),
				"number": GetString(sm, "seriesNumber"),
			}
		})
	}
	if lst := GetString(m, "lastSearchTime"); lst != "" {
		item["last_search_time"] = Truncate(lst, DateTimeLen)
	}
	return item
}

// ExtractAudiobookFile summarises one file belonging to an audiobook.
func ExtractAudiobookFile(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	file := map[string]any{}
	if id := GetInt(m, "id"); id > 0 {
		file["id"] = id
	}
	if p := GetString(m, "path"); p != "" {
		file["path"] = p
	}
	if size := GetInt64(m, "size"); size > 0 {
		file["size"] = FormatSize(size)
	}
	if q := GetString(m, "quality"); q != "" {
		file["quality"] = q
	}
	if f := GetString(m, "format"); f != "" {
		file["format"] = f
	}
	if d := GetInt(m, "duration"); d > 0 {
		file["duration"] = FormatRuntime(d)
	}
	return file
}

// ExtractDownload flattens a Download record. Progress is a decimal 0-100 in
// Listenarr, and importBlockReason is the field that explains a stuck import.
func ExtractDownload(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	item := map[string]any{
		"id":     GetString(m, "id"),
		"title":  GetString(m, "title"),
		"status": GetString(m, "status"),
	}
	if aid := GetIntPtr(m, "audiobookId"); aid != nil {
		item["audiobook_id"] = *aid
	}
	if a := GetString(m, "artist"); a != "" {
		item["author"] = a
	}
	if pct := GetFloat(m, "progress"); pct > 0 {
		item["progress"] = formatPercent(pct)
	}
	if total := GetInt64(m, "totalSize"); total > 0 {
		item["total_size"] = FormatSize(total)
	}
	if done := GetInt64(m, "downloadedSize"); done > 0 {
		item["downloaded_size"] = FormatSize(done)
	}
	if c := GetString(m, "downloadClientId"); c != "" {
		item["download_client_id"] = c
	}
	if name := GetString(m, "downloadClientName"); name != "" {
		item["download_client"] = name
	}
	if s := GetString(m, "series"); s != "" {
		item["series"] = s
		if n := GetString(m, "seriesNumber"); n != "" {
			item["series_number"] = n
		}
	}
	if t := GetString(m, "startedAt"); t != "" {
		item["started_at"] = Truncate(t, DateTimeLen)
	}
	if t := GetString(m, "completedAt"); t != "" {
		item["completed_at"] = Truncate(t, DateTimeLen)
	}
	if e := GetString(m, "errorMessage"); e != "" {
		item["error"] = Truncate(e, SummaryMaxLen)
	}
	// Import blocking is the most common "why is this stuck?" answer.
	if r := GetString(m, "importBlockReason"); r != "" {
		item["import_block_reason"] = r
	}
	if msgs := ToStringSlice(m["importBlockMessages"]); len(msgs) > 0 {
		item["import_block_messages"] = msgs
	}
	if n := GetInt(m, "importAttempts"); n > 0 {
		item["import_attempts"] = n
	}
	if p := GetString(m, "finalPath"); p != "" {
		item["final_path"] = p
	}
	return item
}

// ExtractIndexerResult flattens one indexer (torrent/NZB) search hit. The
// download_reference is the opaque handle that listenarr_download_grab needs —
// it must be passed back verbatim and expires after a short window.
func ExtractIndexerResult(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	item := map[string]any{
		"title": GetString(m, "title"),
	}
	if size := GetInt64(m, "size"); size > 0 {
		item["size"] = FormatSize(size)
	}
	if s := GetIntPtr(m, "seeders"); s != nil {
		item["seeders"] = *s
	}
	if l := GetIntPtr(m, "leechers"); l != nil {
		item["leechers"] = *l
	}
	if g := GetInt(m, "grabs"); g > 0 {
		item["grabs"] = g
	}
	if f := GetInt(m, "files"); f > 0 {
		item["files"] = f
	}
	if p := GetString(m, "protocol"); p != "" {
		item["protocol"] = p
	}
	if idx := GetString(m, "indexer"); idx != "" {
		item["indexer"] = idx
	}
	if id := GetIntPtr(m, "indexerId"); id != nil {
		item["indexer_id"] = *id
	}
	if d := GetString(m, "publishDate"); d != "" {
		item["published"] = Truncate(d, DateOnlyLen)
	}
	if a := GetFloat(m, "ageHours"); a > 0 {
		item["age_hours"] = a
	}
	if ft := GetString(m, "fileType"); ft != "" {
		item["file_type"] = ft
	}
	if lang := GetString(m, "language"); lang != "" {
		item["language"] = lang
	}
	if u := GetString(m, "infoUrl"); u != "" {
		item["info_url"] = u
	}
	if ref := GetString(m, "downloadReference"); ref != "" {
		item["download_reference"] = ref
	}
	return item
}

// ExtractMetadataResult flattens one catalogue (Audible/Audnexus) search hit.
// These are the candidates for listenarr_library_add — the asin is the key.
func ExtractMetadataResult(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	item := map[string]any{
		"title": GetString(m, "title"),
	}
	// BaseSearchResult exposes Author as an alias of Artist; prefer whichever
	// the payload actually carries.
	if a := GetString(m, "author"); a != "" {
		item["author"] = a
	} else if a := GetString(m, "artist"); a != "" {
		item["author"] = a
	}
	if asin := GetString(m, "asin"); asin != "" {
		item["asin"] = asin
	}
	if sub := GetString(m, "subtitle"); sub != "" {
		item["subtitle"] = sub
	}
	if n := GetString(m, "narrator"); n != "" {
		item["narrator"] = n
	}
	if s := GetString(m, "series"); s != "" {
		item["series"] = s
		if num := GetString(m, "seriesNumber"); num != "" {
			item["series_number"] = num
		}
	}
	if y := GetString(m, "publishYear"); y != "" {
		item["publish_year"] = y
	}
	if p := GetString(m, "publisher"); p != "" {
		item["publisher"] = p
	}
	if lang := GetString(m, "language"); lang != "" {
		item["language"] = lang
	}
	if rt := GetInt(m, "runtime"); rt > 0 {
		item["runtime"] = FormatRuntime(rt)
		item["runtime_minutes"] = rt
	}
	if d := GetString(m, "description"); d != "" {
		item["description"] = Truncate(d, DescriptionMaxLen)
	}
	if genres := ToStringSlice(m["genres"]); len(genres) > 0 {
		item["genres"] = genres
	}
	if isbns := ToStringSlice(m["isbn"]); len(isbns) > 0 {
		item["isbn"] = isbns
	}
	if score := GetInt(m, "score"); score > 0 {
		item["match_score"] = score
	}
	if GetBool(m, "isEnriched") {
		item["enriched"] = true
	}
	if src := GetString(m, "metadataSource"); src != "" {
		item["metadata_source"] = src
	}
	if u := GetString(m, "productUrl"); u != "" {
		item["product_url"] = u
	}
	return item
}

// ExtractHistoryEntry flattens one activity-history record.
func ExtractHistoryEntry(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	item := map[string]any{
		"id":         GetInt(m, "id"),
		"event_type": GetString(m, "eventType"),
	}
	if o := GetString(m, "outcome"); o != "" {
		item["outcome"] = o
	}
	if t := GetString(m, "timestamp"); t != "" {
		item["timestamp"] = Truncate(t, DateTimeLen)
	}
	if s := GetString(m, "source"); s != "" {
		item["source"] = s
	}
	if msg := GetString(m, "message"); msg != "" {
		item["message"] = Truncate(msg, SummaryMaxLen)
	}
	if t := GetString(m, "title"); t != "" {
		item["title"] = t
	}
	if aid := GetIntPtr(m, "audiobookId"); aid != nil {
		item["audiobook_id"] = *aid
	}
	if d := GetString(m, "downloadId"); d != "" {
		item["download_id"] = d
	}
	if c := GetString(m, "correlationId"); c != "" {
		item["correlation_id"] = c
	}
	return item
}

// ExtractIndexer flattens one configured indexer.
func ExtractIndexer(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	item := map[string]any{
		"id":      GetInt(m, "id"),
		"name":    GetString(m, "name"),
		"enabled": GetBool(m, "isEnabled") || GetBool(m, "enabled"),
	}
	if impl := GetString(m, "implementation"); impl != "" {
		item["implementation"] = impl
	}
	if p := GetString(m, "protocol"); p != "" {
		item["protocol"] = p
	}
	if u := GetString(m, "baseUrl"); u != "" {
		item["base_url"] = u
	}
	if pri := GetIntPtr(m, "priority"); pri != nil {
		item["priority"] = *pri
	}
	// Never echo an indexer's own API key back to the model.
	if k := GetString(m, "apiKey"); k != "" {
		item["api_key"] = MaskToken(k)
	}
	return item
}

// ExtractRootFolder flattens one configured root folder, including free space.
func ExtractRootFolder(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	item := map[string]any{
		"id":   GetInt(m, "id"),
		"path": GetString(m, "path"),
	}
	if n := GetString(m, "name"); n != "" {
		item["name"] = n
	}
	if free := GetInt64(m, "freeSpace"); free > 0 {
		item["free_space"] = FormatSize(free)
		item["free_space_bytes"] = free
		if free < LowStorageThreshold {
			item["low_space"] = true
		}
	}
	if GetBool(m, "isDefault") {
		item["default"] = true
	}
	if a := GetBool(m, "accessible"); a {
		item["accessible"] = true
	}
	return item
}

// ExtractQualityProfile flattens one quality profile.
func ExtractQualityProfile(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	item := map[string]any{
		"id":   GetInt(m, "id"),
		"name": GetString(m, "name"),
	}
	if GetBool(m, "isDefault") {
		item["default"] = true
	}
	if formats := ToStringSlice(m["allowedFormats"]); len(formats) > 0 {
		item["allowed_formats"] = formats
	}
	if c := GetString(m, "cutoff"); c != "" {
		item["cutoff"] = c
	}
	return item
}

// ExtractDownloadClient flattens one download client configuration, masking
// the credentials Listenarr stores alongside it.
func ExtractDownloadClient(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	item := map[string]any{
		"id":      GetString(m, "id"),
		"name":    GetString(m, "name"),
		"enabled": GetBool(m, "isEnabled"),
	}
	if t := GetString(m, "type"); t != "" {
		item["type"] = t
	}
	if h := GetString(m, "host"); h != "" {
		item["host"] = h
	}
	if p := GetInt(m, "port"); p > 0 {
		item["port"] = p
	}
	if u := GetString(m, "username"); u != "" {
		item["username"] = u
	}
	if k := GetString(m, "apiKey"); k != "" {
		item["api_key"] = MaskToken(k)
	}
	if c := GetString(m, "category"); c != "" {
		item["category"] = c
	}
	return item
}

// ExtractLogEntry flattens one log line.
func ExtractLogEntry(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	entry := map[string]any{
		"level":   GetString(m, "level"),
		"message": GetString(m, "message"),
	}
	if t := GetString(m, "timestamp"); t != "" {
		entry["timestamp"] = Truncate(t, DateTimeLen)
	}
	if s := GetString(m, "source"); s != "" {
		entry["source"] = s
	}
	if e := GetString(m, "exception"); e != "" {
		entry["exception"] = Truncate(e, SummaryMaxLen)
	}
	return entry
}

// IsProblemLevel reports whether a log level warrants surfacing in a health summary.
func IsProblemLevel(level string) bool {
	switch strings.ToLower(level) {
	case "error", "fatal", "critical", "warning", "warn":
		return true
	}
	return false
}

func formatPercent(pct float64) string {
	// Listenarr reports Progress as a decimal 0-100; some download clients
	// round-trip it as 0.0-1.0, so normalise anything at or below 1.
	if pct > 0 && pct <= 1 {
		pct *= 100
	}
	return strconv.FormatFloat(pct, 'f', -1, 64) + "%"
}
