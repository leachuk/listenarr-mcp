package listenarr

type NoInput struct{}

// --- Library ---

type LibraryInput struct {
	Action string `json:"action" jsonschema:"Action: list (all audiobooks, compact), get (full record for one id), by_asin (look up by Audible ASIN), by_isbn (look up by ISBN), identifiers (external IDs for one id), files (files on disk for one id)"`
	ID     *int   `json:"id,omitempty" jsonschema:"Audiobook ID — required for get, identifiers, and files. Get IDs from action=list"`
	Asin   string `json:"asin,omitempty" jsonschema:"Audible ASIN — required for by_asin (e.g. B0BQZL8ZM9)"`
	Isbn   string `json:"isbn,omitempty" jsonschema:"ISBN-10 or ISBN-13 — required for by_isbn"`
	Query  string `json:"query,omitempty" jsonschema:"For action=list: case-insensitive filter on title, author, narrator, or series name"`
	Series string `json:"series,omitempty" jsonschema:"For action=list: return only books in this series (exact, case-insensitive)"`
	Author string `json:"author,omitempty" jsonschema:"For action=list: return only books by this author (case-insensitive substring)"`
	Status string `json:"status,omitempty" jsonschema:"For action=list: filter by library status, e.g. Downloaded, Missing, Wanted"`
	// Monitored and Wanted are pointers so 'not specified' is distinguishable
	// from 'explicitly false' — the difference between "all books" and "only
	// unmonitored books".
	Monitored *bool `json:"monitored,omitempty" jsonschema:"For action=list: true returns only monitored books, false only unmonitored"`
	Wanted    *bool `json:"wanted,omitempty" jsonschema:"For action=list: true returns only books flagged as wanted (missing a file)"`
	Limit     int   `json:"limit,omitempty" jsonschema:"For action=list: maximum results (default 100)"`
}

type LibraryAddInput struct {
	Asin             string `json:"asin" jsonschema:"Audible ASIN of the book to add. Get this from listenarr_search action=metadata or action=intelligent"`
	Region           string `json:"region,omitempty" jsonschema:"Audible marketplace region for the metadata lookup: us, uk, de, fr, ca, au, in, it, es, jp, br (default us)"`
	Monitored        *bool  `json:"monitored,omitempty" jsonschema:"Whether Listenarr should keep searching for this book (default true)"`
	QualityProfileID *int   `json:"quality_profile_id,omitempty" jsonschema:"Quality profile ID. Get IDs from listenarr_config action=quality_profiles. Omit to use the default profile"`
	AutoSearch       *bool  `json:"auto_search,omitempty" jsonschema:"Immediately search indexers and grab the best match after adding (default false)"`
	DestinationPath  string `json:"destination_path,omitempty" jsonschema:"Override the root folder for this book. Omit to use naming settings"`
}

type LibraryEditInput struct {
	Action string `json:"action" jsonschema:"Action: update (change fields on one book), monitor, unmonitor, bulk_monitor, bulk_unmonitor, rescan_metadata (re-fetch from Audible), scan (re-read files from disk), rename_preview (show what renaming would do), rename (apply the rename), move (relocate files to another path)"`
	ID     *int   `json:"id,omitempty" jsonschema:"Audiobook ID — required for every action except the bulk_ variants"`
	IDs    []int  `json:"ids,omitempty" jsonschema:"Audiobook IDs — required for bulk_monitor and bulk_unmonitor"`

	Title            string `json:"title,omitempty" jsonschema:"For action=update: new title"`
	Series           string `json:"series,omitempty" jsonschema:"For action=update: new series name"`
	SeriesNumber     string `json:"series_number,omitempty" jsonschema:"For action=update: position within the series, e.g. 3 or 2.5"`
	QualityProfileID *int   `json:"quality_profile_id,omitempty" jsonschema:"For action=update: reassign the quality profile"`

	DestinationPath   string `json:"destination_path,omitempty" jsonschema:"For action=move: target directory"`
	DeleteEmptySource *bool  `json:"delete_empty_source,omitempty" jsonschema:"For action=move: remove the source directory if it ends up empty (default true)"`
	ScanPath          string `json:"scan_path,omitempty" jsonschema:"For action=scan: override the directory to scan"`
	Confirm           *bool  `json:"confirm,omitempty" jsonschema:"Set to true to confirm a rename or move — both rewrite files on disk"`
}

type LibraryDeleteInput struct {
	ID          *int  `json:"id,omitempty" jsonschema:"Audiobook ID to delete"`
	IDs         []int `json:"ids,omitempty" jsonschema:"Audiobook IDs to delete in bulk. Use instead of id"`
	DeleteFiles *bool `json:"delete_files,omitempty" jsonschema:"Also delete the audio files from disk (default false — the library entry is removed but files are kept)"`
	Confirm     *bool `json:"confirm,omitempty" jsonschema:"Set to true to confirm. Required — deletion cannot be undone"`
}

// --- Search & Metadata ---

type SearchInput struct {
	Action string `json:"action" jsonschema:"Action: metadata (Audible/Audnexus catalogue lookup — use this to find books to ADD), intelligent (catalogue lookup with fuzzy ranking and match scores), indexers (search configured torrent/NZB indexers for downloadable releases), all (both catalogue and indexer results)"`
	Query  string `json:"query" jsonschema:"Search text — a title, an author, or both"`
	Region string `json:"region,omitempty" jsonschema:"Audible marketplace region: us, uk, de, fr, ca, au, in, it, es, jp, br (default us)"`
	Limit  int    `json:"limit,omitempty" jsonschema:"Maximum results (default 25)"`

	Category       string   `json:"category,omitempty" jsonschema:"For action=indexers or all: category filter"`
	IndexerIDs     []string `json:"indexer_ids,omitempty" jsonschema:"For action=indexers: restrict to these configured API/indexer IDs"`
	SortBy         string   `json:"sort_by,omitempty" jsonschema:"For action=indexers: Seeders, Size, PublishDate, or Title (default Seeders)"`
	SortDirection  string   `json:"sort_direction,omitempty" jsonschema:"For action=indexers: Ascending or Descending (default Descending)"`
	EnrichedOnly   *bool    `json:"enriched_only,omitempty" jsonschema:"Return only catalogue results with full enriched metadata"`
	FuzzyThreshold *float64 `json:"fuzzy_threshold,omitempty" jsonschema:"For action=intelligent: minimum match score 0.0-1.0 (default 0.7). Lower it to widen a search that returned nothing"`
	Strict         *bool    `json:"strict,omitempty" jsonschema:"For action=intelligent: require strict title containment rather than relaxed matching"`
}

type MetadataInput struct {
	Action  string `json:"action" jsonschema:"Action: book (full metadata for an ASIN), author (author profile by name), author_books (an author's catalogue), series (series profile by name), series_books (every book in a series, in order), asin_from_isbn (resolve an ISBN to an ASIN)"`
	Asin    string `json:"asin,omitempty" jsonschema:"ASIN — required for action=book, optional to disambiguate author or series"`
	Isbn    string `json:"isbn,omitempty" jsonschema:"ISBN — required for action=asin_from_isbn"`
	Name    string `json:"name,omitempty" jsonschema:"Author or series name — required for author, author_books, series, and series_books"`
	Region  string `json:"region,omitempty" jsonschema:"Audible marketplace region (default us)"`
	Limit   int    `json:"limit,omitempty" jsonschema:"Maximum books returned by author_books or series_books (default 100)"`
	Refresh *bool  `json:"refresh,omitempty" jsonschema:"Bypass Listenarr's metadata cache and re-fetch from the source"`
}

// --- Downloads ---

type DownloadsInput struct {
	Action string `json:"action" jsonschema:"Action: list (download records, optionally filtered by status), get (one record by id), active (in-flight downloads only), queue (live queue straight from the download clients), stats (processing counters), activity (recent processing activity)"`
	ID     string `json:"id,omitempty" jsonschema:"Download ID (a GUID string) — required for action=get"`
	Status string `json:"status,omitempty" jsonschema:"For action=list: filter by status — Queued, Downloading, Paused, Completed, Failed, Processing, Ready, Moved, ImportBlocked, ImportPending"`
	Limit  int    `json:"limit,omitempty" jsonschema:"Maximum results (default 50)"`
}

type DownloadGrabInput struct {
	Action string `json:"action" jsonschema:"Action: auto (let Listenarr search every enabled indexer for an audiobook already in the library and grab the best match), send (grab one specific release you picked from listenarr_search action=indexers)"`

	AudiobookID *int `json:"audiobook_id,omitempty" jsonschema:"Library audiobook ID — required for action=auto, optional for action=send to link the grab to a library entry"`

	DownloadReference string `json:"download_reference,omitempty" jsonschema:"For action=send: the download_reference from a listenarr_search indexer result, passed back verbatim. These expire, so search again if it is rejected"`
	DownloadClientID  string `json:"download_client_id,omitempty" jsonschema:"For action=send: target a specific download client. Omit to use the default"`

	Confirm *bool `json:"confirm,omitempty" jsonschema:"Set to true to confirm. Grabbing starts a real download on a real client"`
}

type DownloadManageInput struct {
	Action  string   `json:"action" jsonschema:"Action: remove (delete a download record), remove_from_queue (cancel an in-flight download at the client), retry_import (re-run import for a completed-but-unimported download), reprocess (re-run processing for one download), reprocess_all (re-run every stuck download), clear_completed (purge completed records), clear_failed (purge failed records)"`
	ID      string   `json:"id,omitempty" jsonschema:"Download ID — required for remove, remove_from_queue, retry_import, and reprocess"`
	IDs     []string `json:"ids,omitempty" jsonschema:"Download IDs for bulk reprocessing"`
	Confirm *bool    `json:"confirm,omitempty" jsonschema:"Set to true to confirm. Removals cannot be undone"`
}

// --- Monitoring ---

type MonitoringInput struct {
	Action   string `json:"action" jsonschema:"Action: author_status (is this author monitored, and what is in the library), series_status (same for a series), monitor_author (auto-add future releases by this author), monitor_series (auto-add future books in this series), unmonitor_author, unmonitor_series"`
	Name     string `json:"name,omitempty" jsonschema:"Author or series name — required for the status and monitor_ actions"`
	ID       *int   `json:"id,omitempty" jsonschema:"Monitored author or series ID — required for the unmonitor_ actions. Get it from the matching status action"`
	Asin     string `json:"asin,omitempty" jsonschema:"Author or series ASIN, to disambiguate a name that matches several entries"`
	Region   string `json:"region,omitempty" jsonschema:"Audible marketplace region (default us)"`
	Language string `json:"language,omitempty" jsonschema:"Language filter for the catalogue lookup (default all)"`

	QualityProfileID *int  `json:"quality_profile_id,omitempty" jsonschema:"For the monitor_ actions: quality profile to apply to books added automatically"`
	MonitorExisting  *bool `json:"monitor_existing,omitempty" jsonschema:"For the monitor_ actions: also add the back catalogue, not just future releases"`
	Confirm          *bool `json:"confirm,omitempty" jsonschema:"Set to true to confirm. Monitoring an author or series can queue many downloads at once"`
}

// --- Indexers ---

type IndexersInput struct {
	Action  string `json:"action" jsonschema:"Action: list (all configured indexers), enabled (enabled ones only), get (one by id), test (verify one indexer's connectivity and credentials), toggle (enable/disable one), delete (remove one)"`
	ID      *int   `json:"id,omitempty" jsonschema:"Indexer ID — required for get, test, toggle, and delete"`
	Confirm *bool  `json:"confirm,omitempty" jsonschema:"Set to true to confirm action=delete"`
}

// --- Configuration ---

type ConfigInput struct {
	Action       string `json:"action" jsonschema:"Action: root_folders (library paths and free space), quality_profiles (all profiles), quality_profile_default, download_clients (configured clients, credentials masked), settings (application settings), api_sources (configured metadata APIs), unmatched (files in a root folder Listenarr could not match — needs root_folder_id)"`
	ID           *int   `json:"id,omitempty" jsonschema:"Root folder, quality profile, or download client ID to fetch a single record"`
	RootFolderID *int   `json:"root_folder_id,omitempty" jsonschema:"Root folder ID — required for action=unmatched"`
}

// --- System & History ---

type SystemInput struct {
	Action string `json:"action" jsonschema:"Action: ping (verify the MCP server can reach Listenarr and the API key works — start troubleshooting here), info (OS, runtime, memory, CPU), health (status of download clients and external APIs), storage (disk usage for the data directory and every root folder), logs (recent log entries), ffmpeg (ffmpeg availability and version)"`
	Limit  int    `json:"limit,omitempty" jsonschema:"For action=logs: maximum entries (default 100)"`
	Level  string `json:"level,omitempty" jsonschema:"For action=logs: return only entries at this level or worse — Error, Warning, Information, Debug"`
}

type HistoryInput struct {
	Action      string `json:"action" jsonschema:"Action: list (filterable activity history), recent (latest events), details (one event plus every attempt in the same workflow), by_audiobook (history for one book), by_type (history for one event type)"`
	ID          *int   `json:"id,omitempty" jsonschema:"History entry ID — required for action=details"`
	AudiobookID *int   `json:"audiobook_id,omitempty" jsonschema:"Audiobook ID — required for action=by_audiobook"`
	EventType   string `json:"event_type,omitempty" jsonschema:"Event type — required for action=by_type, optional filter for action=list"`
	Outcome     string `json:"outcome,omitempty" jsonschema:"For action=list: filter by outcome, e.g. Success or Failure"`
	DownloadID  string `json:"download_id,omitempty" jsonschema:"For action=list: filter to one download"`
	From        string `json:"from,omitempty" jsonschema:"For action=list: inclusive UTC start date (ISO 8601, e.g. 2026-08-01)"`
	To          string `json:"to,omitempty" jsonschema:"For action=list: inclusive UTC end date (ISO 8601)"`
	Limit       int    `json:"limit,omitempty" jsonschema:"Maximum entries (default 50)"`
	Offset      int    `json:"offset,omitempty" jsonschema:"Number of entries to skip, for paging through action=list"`
}
