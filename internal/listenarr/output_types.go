package listenarr

// Structured output types. Every tool returns both a human-readable text
// result and one of these, so clients that consume structured content get a
// stable schema instead of re-parsing prose.

// --- Library ---

type Audiobook struct {
	ID               int      `json:"id"`
	Title            string   `json:"title"`
	Authors          []string `json:"authors,omitempty"`
	Narrators        []string `json:"narrators,omitempty"`
	PublishYear      string   `json:"publish_year,omitempty"`
	Series           string   `json:"series,omitempty"`
	SeriesNumber     string   `json:"series_number,omitempty"`
	Asin             string   `json:"asin,omitempty"`
	Runtime          string   `json:"runtime,omitempty"`
	RuntimeMinutes   int      `json:"runtime_minutes,omitempty"`
	Status           string   `json:"status,omitempty"`
	Monitored        bool     `json:"monitored"`
	Wanted           bool     `json:"wanted,omitempty"`
	FileCount        int      `json:"file_count,omitempty"`
	FileSize         string   `json:"file_size,omitempty"`
	Quality          string   `json:"quality,omitempty"`
	QualityProfileID int      `json:"quality_profile_id,omitempty"`
}

type AudiobookListOutput struct {
	TotalCount int         `json:"total_count"`
	Shown      int         `json:"shown"`
	Books      []Audiobook `json:"books"`
}

type AudiobookDetailOutput struct {
	Book map[string]any `json:"book"`
}

// --- Search ---

type MetadataResult struct {
	Title          string   `json:"title"`
	Author         string   `json:"author,omitempty"`
	Asin           string   `json:"asin,omitempty"`
	Subtitle       string   `json:"subtitle,omitempty"`
	Narrator       string   `json:"narrator,omitempty"`
	Series         string   `json:"series,omitempty"`
	SeriesNumber   string   `json:"series_number,omitempty"`
	PublishYear    string   `json:"publish_year,omitempty"`
	Publisher      string   `json:"publisher,omitempty"`
	Language       string   `json:"language,omitempty"`
	Runtime        string   `json:"runtime,omitempty"`
	RuntimeMinutes int      `json:"runtime_minutes,omitempty"`
	Description    string   `json:"description,omitempty"`
	Genres         []string `json:"genres,omitempty"`
	MatchScore     int      `json:"match_score,omitempty"`
	Enriched       bool     `json:"enriched,omitempty"`
	MetadataSource string   `json:"metadata_source,omitempty"`
	ProductURL     string   `json:"product_url,omitempty"`
}

type IndexerResult struct {
	Title             string  `json:"title"`
	Size              string  `json:"size,omitempty"`
	Seeders           int     `json:"seeders,omitempty"`
	Leechers          int     `json:"leechers,omitempty"`
	Grabs             int     `json:"grabs,omitempty"`
	Files             int     `json:"files,omitempty"`
	Protocol          string  `json:"protocol,omitempty"`
	Indexer           string  `json:"indexer,omitempty"`
	IndexerID         int     `json:"indexer_id,omitempty"`
	Published         string  `json:"published,omitempty"`
	AgeHours          float64 `json:"age_hours,omitempty"`
	FileType          string  `json:"file_type,omitempty"`
	Language          string  `json:"language,omitempty"`
	InfoURL           string  `json:"info_url,omitempty"`
	DownloadReference string  `json:"download_reference,omitempty"`
}

type SearchOutput struct {
	Query           string           `json:"query"`
	MetadataResults []MetadataResult `json:"metadata_results,omitempty"`
	IndexerResults  []IndexerResult  `json:"indexer_results,omitempty"`
	TotalCount      int              `json:"total_count"`
}

// --- Downloads ---

type Download struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Status            string   `json:"status"`
	AudiobookID       int      `json:"audiobook_id,omitempty"`
	Author            string   `json:"author,omitempty"`
	Progress          string   `json:"progress,omitempty"`
	TotalSize         string   `json:"total_size,omitempty"`
	DownloadedSize    string   `json:"downloaded_size,omitempty"`
	DownloadClient    string   `json:"download_client,omitempty"`
	StartedAt         string   `json:"started_at,omitempty"`
	CompletedAt       string   `json:"completed_at,omitempty"`
	Error             string   `json:"error,omitempty"`
	ImportBlockReason string   `json:"import_block_reason,omitempty"`
	ImportBlockMsgs   []string `json:"import_block_messages,omitempty"`
	ImportAttempts    int      `json:"import_attempts,omitempty"`
	FinalPath         string   `json:"final_path,omitempty"`
}

type DownloadListOutput struct {
	TotalCount int        `json:"total_count"`
	Shown      int        `json:"shown"`
	Downloads  []Download `json:"downloads"`
}

type ActionOutput struct {
	Success bool           `json:"success"`
	Action  string         `json:"action"`
	Message string         `json:"message,omitempty"`
	Details map[string]any `json:"details,omitempty"`
}

// --- Configuration ---

type RootFolder struct {
	ID             int    `json:"id"`
	Path           string `json:"path"`
	Name           string `json:"name,omitempty"`
	FreeSpace      string `json:"free_space,omitempty"`
	FreeSpaceBytes int64  `json:"free_space_bytes,omitempty"`
	LowSpace       bool   `json:"low_space,omitempty"`
	Default        bool   `json:"default,omitempty"`
	Accessible     bool   `json:"accessible,omitempty"`
}

type QualityProfile struct {
	ID             int      `json:"id"`
	Name           string   `json:"name"`
	Default        bool     `json:"default,omitempty"`
	AllowedFormats []string `json:"allowed_formats,omitempty"`
	Cutoff         string   `json:"cutoff,omitempty"`
}

type DownloadClient struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Enabled  bool   `json:"enabled"`
	Type     string `json:"type,omitempty"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	Category string `json:"category,omitempty"`
}

type ConfigOutput struct {
	RootFolders     []RootFolder     `json:"root_folders,omitempty"`
	QualityProfiles []QualityProfile `json:"quality_profiles,omitempty"`
	DownloadClients []DownloadClient `json:"download_clients,omitempty"`
	Settings        map[string]any   `json:"settings,omitempty"`
	Raw             any              `json:"raw,omitempty"`
}

// --- Indexers ---

type Indexer struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Enabled        bool   `json:"enabled"`
	Implementation string `json:"implementation,omitempty"`
	Protocol       string `json:"protocol,omitempty"`
	BaseURL        string `json:"base_url,omitempty"`
	Priority       int    `json:"priority,omitempty"`
}

type IndexerListOutput struct {
	Count    int       `json:"count"`
	Indexers []Indexer `json:"indexers"`
}

// --- System ---

type SystemOutput struct {
	Reachable bool           `json:"reachable"`
	BaseURL   string         `json:"base_url,omitempty"`
	Info      map[string]any `json:"info,omitempty"`
	Health    map[string]any `json:"health,omitempty"`
	Storage   map[string]any `json:"storage,omitempty"`
	Logs      []LogEntry     `json:"logs,omitempty"`
	Issues    []string       `json:"issues,omitempty"`
}

type LogEntry struct {
	Timestamp string `json:"timestamp,omitempty"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	Source    string `json:"source,omitempty"`
	Exception string `json:"exception,omitempty"`
}

// --- History ---

type HistoryEntry struct {
	ID            int    `json:"id"`
	EventType     string `json:"event_type"`
	Outcome       string `json:"outcome,omitempty"`
	Timestamp     string `json:"timestamp,omitempty"`
	Source        string `json:"source,omitempty"`
	Message       string `json:"message,omitempty"`
	Title         string `json:"title,omitempty"`
	AudiobookID   int    `json:"audiobook_id,omitempty"`
	DownloadID    string `json:"download_id,omitempty"`
	CorrelationID string `json:"correlation_id,omitempty"`
}

type HistoryOutput struct {
	TotalCount int            `json:"total_count"`
	Shown      int            `json:"shown"`
	Entries    []HistoryEntry `json:"entries"`
	Details    map[string]any `json:"details,omitempty"`
}

// --- Converters from the extracted map form to the typed form ---

func ToAudiobooks(items []map[string]any) []Audiobook {
	out := make([]Audiobook, 0, len(items))
	for _, m := range items {
		out = append(out, Audiobook{
			ID:               GetNum[int](m, "id"),
			Title:            GetString(m, "title"),
			Authors:          ToStringSlice(m["authors"]),
			Narrators:        ToStringSlice(m["narrators"]),
			PublishYear:      GetString(m, "publish_year"),
			Series:           GetString(m, "series"),
			SeriesNumber:     GetString(m, "series_number"),
			Asin:             GetString(m, "asin"),
			Runtime:          GetString(m, "runtime"),
			RuntimeMinutes:   GetNum[int](m, "runtime_minutes"),
			Status:           GetString(m, "status"),
			Monitored:        GetBool(m, "monitored"),
			Wanted:           GetBool(m, "wanted"),
			FileCount:        GetNum[int](m, "file_count"),
			FileSize:         GetString(m, "file_size"),
			Quality:          GetString(m, "quality"),
			QualityProfileID: GetNum[int](m, "quality_profile_id"),
		})
	}
	return out
}

func ToMetadataResults(items []map[string]any) []MetadataResult {
	out := make([]MetadataResult, 0, len(items))
	for _, m := range items {
		out = append(out, MetadataResult{
			Title:          GetString(m, "title"),
			Author:         GetString(m, "author"),
			Asin:           GetString(m, "asin"),
			Subtitle:       GetString(m, "subtitle"),
			Narrator:       GetString(m, "narrator"),
			Series:         GetString(m, "series"),
			SeriesNumber:   GetString(m, "series_number"),
			PublishYear:    GetString(m, "publish_year"),
			Publisher:      GetString(m, "publisher"),
			Language:       GetString(m, "language"),
			Runtime:        GetString(m, "runtime"),
			RuntimeMinutes: GetNum[int](m, "runtime_minutes"),
			Description:    GetString(m, "description"),
			Genres:         ToStringSlice(m["genres"]),
			MatchScore:     GetNum[int](m, "match_score"),
			Enriched:       GetBool(m, "enriched"),
			MetadataSource: GetString(m, "metadata_source"),
			ProductURL:     GetString(m, "product_url"),
		})
	}
	return out
}

func ToIndexerResults(items []map[string]any) []IndexerResult {
	out := make([]IndexerResult, 0, len(items))
	for _, m := range items {
		out = append(out, IndexerResult{
			Title:             GetString(m, "title"),
			Size:              GetString(m, "size"),
			Seeders:           GetNum[int](m, "seeders"),
			Leechers:          GetNum[int](m, "leechers"),
			Grabs:             GetNum[int](m, "grabs"),
			Files:             GetNum[int](m, "files"),
			Protocol:          GetString(m, "protocol"),
			Indexer:           GetString(m, "indexer"),
			IndexerID:         GetNum[int](m, "indexer_id"),
			Published:         GetString(m, "published"),
			AgeHours:          GetNum[float64](m, "age_hours"),
			FileType:          GetString(m, "file_type"),
			Language:          GetString(m, "language"),
			InfoURL:           GetString(m, "info_url"),
			DownloadReference: GetString(m, "download_reference"),
		})
	}
	return out
}

func ToDownloads(items []map[string]any) []Download {
	out := make([]Download, 0, len(items))
	for _, m := range items {
		out = append(out, Download{
			ID:                GetString(m, "id"),
			Title:             GetString(m, "title"),
			Status:            GetString(m, "status"),
			AudiobookID:       GetNum[int](m, "audiobook_id"),
			Author:            GetString(m, "author"),
			Progress:          GetString(m, "progress"),
			TotalSize:         GetString(m, "total_size"),
			DownloadedSize:    GetString(m, "downloaded_size"),
			DownloadClient:    GetString(m, "download_client"),
			StartedAt:         GetString(m, "started_at"),
			CompletedAt:       GetString(m, "completed_at"),
			Error:             GetString(m, "error"),
			ImportBlockReason: GetString(m, "import_block_reason"),
			ImportBlockMsgs:   ToStringSlice(m["import_block_messages"]),
			ImportAttempts:    GetNum[int](m, "import_attempts"),
			FinalPath:         GetString(m, "final_path"),
		})
	}
	return out
}

func ToRootFolders(items []map[string]any) []RootFolder {
	out := make([]RootFolder, 0, len(items))
	for _, m := range items {
		out = append(out, RootFolder{
			ID:             GetNum[int](m, "id"),
			Path:           GetString(m, "path"),
			Name:           GetString(m, "name"),
			FreeSpace:      GetString(m, "free_space"),
			FreeSpaceBytes: GetNum[int64](m, "free_space_bytes"),
			LowSpace:       GetBool(m, "low_space"),
			Default:        GetBool(m, "default"),
			Accessible:     GetBool(m, "accessible"),
		})
	}
	return out
}

func ToQualityProfiles(items []map[string]any) []QualityProfile {
	out := make([]QualityProfile, 0, len(items))
	for _, m := range items {
		out = append(out, QualityProfile{
			ID:             GetNum[int](m, "id"),
			Name:           GetString(m, "name"),
			Default:        GetBool(m, "default"),
			AllowedFormats: ToStringSlice(m["allowed_formats"]),
			Cutoff:         GetString(m, "cutoff"),
		})
	}
	return out
}

func ToDownloadClients(items []map[string]any) []DownloadClient {
	out := make([]DownloadClient, 0, len(items))
	for _, m := range items {
		out = append(out, DownloadClient{
			ID:       GetString(m, "id"),
			Name:     GetString(m, "name"),
			Enabled:  GetBool(m, "enabled"),
			Type:     GetString(m, "type"),
			Host:     GetString(m, "host"),
			Port:     GetNum[int](m, "port"),
			Username: GetString(m, "username"),
			Category: GetString(m, "category"),
		})
	}
	return out
}

func ToIndexers(items []map[string]any) []Indexer {
	out := make([]Indexer, 0, len(items))
	for _, m := range items {
		out = append(out, Indexer{
			ID:             GetNum[int](m, "id"),
			Name:           GetString(m, "name"),
			Enabled:        GetBool(m, "enabled"),
			Implementation: GetString(m, "implementation"),
			Protocol:       GetString(m, "protocol"),
			BaseURL:        GetString(m, "base_url"),
			Priority:       GetNum[int](m, "priority"),
		})
	}
	return out
}

func ToLogEntries(items []map[string]any) []LogEntry {
	out := make([]LogEntry, 0, len(items))
	for _, m := range items {
		out = append(out, LogEntry{
			Timestamp: GetString(m, "timestamp"),
			Level:     GetString(m, "level"),
			Message:   GetString(m, "message"),
			Source:    GetString(m, "source"),
			Exception: GetString(m, "exception"),
		})
	}
	return out
}

func ToHistoryEntries(items []map[string]any) []HistoryEntry {
	out := make([]HistoryEntry, 0, len(items))
	for _, m := range items {
		out = append(out, HistoryEntry{
			ID:            GetNum[int](m, "id"),
			EventType:     GetString(m, "event_type"),
			Outcome:       GetString(m, "outcome"),
			Timestamp:     GetString(m, "timestamp"),
			Source:        GetString(m, "source"),
			Message:       GetString(m, "message"),
			Title:         GetString(m, "title"),
			AudiobookID:   GetNum[int](m, "audiobook_id"),
			DownloadID:    GetString(m, "download_id"),
			CorrelationID: GetString(m, "correlation_id"),
		})
	}
	return out
}
