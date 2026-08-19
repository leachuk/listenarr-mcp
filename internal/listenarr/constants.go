package listenarr

// DefaultAPIVersion is the URL segment version Listenarr serves its REST API
// under. Every controller is registered as `api/v{version:apiVersion}/...` with
// a default of 1.0, which the URL-segment reader renders as `v1`.
const DefaultAPIVersion = "v1"

// DefaultBaseURL matches the port Listenarr's container listens on.
const DefaultBaseURL = "http://listenarr:4545"

// Size unit divisors.
const (
	BytesPerMB int64 = 1_048_576
	BytesPerGB int64 = 1_073_741_824
)

// LowStorageThreshold is the free-space threshold (20 GB) below which a root
// folder is flagged as low in health summaries. Audiobooks are small relative
// to video, so this sits well under a video server's equivalent.
const LowStorageThreshold int64 = 21_474_836_480

// Truncation lengths for Listenarr datetime strings ("2026-08-19T14:05:00Z").
const (
	DateOnlyLen = 10 // "2006-01-02"
	DateTimeLen = 19 // "2006-01-02T15:04:05"
)

// Content truncation limits.
const (
	DescriptionMaxLen = 300 // book descriptions in compact list output
	SummaryMaxLen     = 150 // compact list entries (history messages, log lines)
	ErrorBodyMaxLen   = 500
)

// Pagination and result caps.
const (
	DefaultPageSize = 100
	DefaultMaxItems = 2000
)

// MaxLimitCap is the upper bound applied to user-supplied limit parameters to
// prevent excessive memory allocation or API abuse.
const MaxLimitCap = 500

// MaxResponseBodyBytes caps the amount of data read from a single Listenarr API
// response to prevent unbounded memory allocation (50 MB).
const MaxResponseBodyBytes int64 = 50 * 1024 * 1024

// HealthCheckMaxIssues caps the number of recent log issues shown in health output.
const HealthCheckMaxIssues = 5

// Token masking thresholds.
const (
	TokenMaskMinLen  = 12 // tokens this short or shorter are shown in full
	TokenRevealChars = 4  // number of chars to show at start/end of masked tokens
)

// DefaultRegion is the Audible marketplace Listenarr falls back to.
const DefaultRegion = "us"
