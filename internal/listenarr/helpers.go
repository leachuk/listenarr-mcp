package listenarr

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TextResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}
}

func ErrResult(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}},
		IsError: true,
	}
}

// ErrResultWithHint returns an error result with an actionable recovery hint appended.
func ErrResultWithHint(hint string, format string, args ...any) *mcp.CallToolResult {
	msg := fmt.Sprintf(format, args...)
	if hint != "" {
		msg += "\n\nHint: " + hint
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
		IsError: true,
	}
}

// ErrUnknownAction is the standard response for an unrecognised action value.
func ErrUnknownAction(action string, valid ...string) *mcp.CallToolResult {
	return ErrResult("Unknown action %q. Valid actions: %s", action, strings.Join(valid, ", "))
}

// ReportProgress sends a progress notification if the request includes a progress token.
func ReportProgress(ctx context.Context, req *mcp.CallToolRequest, progress, total float64, message string) {
	token := req.Params.GetProgressToken()
	if token != nil {
		if err := req.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{
			ProgressToken: token,
			Progress:      progress,
			Total:         total,
			Message:       message,
		}); err != nil {
			log.Printf("progress notification failed: %v", err)
		}
	}
}

func SanitizeID(id string) string {
	return url.PathEscape(id)
}

// SanitizeIntID renders an integer path segment. Listenarr's library, indexer,
// root folder, and quality profile IDs are all ints.
func SanitizeIntID(id int) string {
	return strconv.Itoa(id)
}

func FormatJSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("[json error: %v]", err)
	}
	return string(b)
}

func GetString(m map[string]any, key string) string {
	if v, ok := m[key]; ok && v != nil {
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprintf("%v", v)
	}
	return ""
}

func GetInt(m map[string]any, key string) int {
	if v, ok := m[key]; ok && v != nil {
		if f, ok := v.(float64); ok {
			return int(f)
		}
	}
	return 0
}

func GetIntPtr(m map[string]any, key string) *int {
	if v, ok := m[key]; ok && v != nil {
		if f, ok := v.(float64); ok {
			i := int(f)
			return &i
		}
	}
	return nil
}

func GetInt64(m map[string]any, key string) int64 {
	if v, ok := m[key]; ok && v != nil {
		if f, ok := v.(float64); ok {
			return int64(f)
		}
	}
	return 0
}

func GetFloat(m map[string]any, key string) float64 {
	if v, ok := m[key]; ok && v != nil {
		if f, ok := v.(float64); ok {
			return f
		}
	}
	return 0
}

func GetBool(m map[string]any, key string) bool {
	if v, ok := m[key]; ok && v != nil {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

// GetNum extracts a numeric value from a map, handling the int/int64/float64
// type variations that arise from JSON unmarshaling and internal map building.
func GetNum[T int | int64 | float64](m map[string]any, key string) T {
	if v, ok := m[key]; ok && v != nil {
		switch n := v.(type) {
		case int:
			return T(n)
		case int64:
			return T(n)
		case float64:
			return T(n)
		case T:
			return n
		}
	}
	var zero T
	return zero
}

func Truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}

func ToSlice(v any) []any {
	if v == nil {
		return nil
	}
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func ToMap(v any) map[string]any {
	if v == nil {
		return nil
	}
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func MapExtract(items []any, fn func(map[string]any) map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, raw := range items {
		if m := ToMap(raw); m != nil {
			out = append(out, fn(m))
		}
	}
	return out
}

// MapExtractTyped applies an extractor to an already-typed slice of maps.
func MapExtractTyped(items []map[string]any, fn func(map[string]any) map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, m := range items {
		out = append(out, fn(m))
	}
	return out
}

func ToStringSlice(v any) []string {
	switch val := v.(type) {
	case []string:
		return val
	case []any:
		out := make([]string, 0, len(val))
		for _, item := range val {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

// JoinNames renders a string list as a readable comma-separated string.
func JoinNames(v any) string {
	return strings.Join(ToStringSlice(v), ", ")
}

func DefaultInt(v, def int) int {
	if v <= 0 {
		return def
	}
	return v
}

// ClampInt returns v if positive, otherwise def, and caps the result at max.
func ClampInt(v, def, max int) int {
	n := DefaultInt(v, def)
	if n > max {
		return max
	}
	return n
}

// DefaultString returns v when non-empty, otherwise def.
func DefaultString(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func BoolPtr(b bool) *bool {
	return &b
}

func FormatGB(bytes int64) string {
	gb := float64(bytes) / float64(BytesPerGB)
	if gb >= 100 {
		return fmt.Sprintf("%.1f GB", gb)
	}
	return fmt.Sprintf("%.2f GB", gb)
}

// FormatSize renders a byte count in the largest sensible unit.
func FormatSize(bytes int64) string {
	switch {
	case bytes <= 0:
		return ""
	case bytes >= BytesPerGB:
		return FormatGB(bytes)
	case bytes >= BytesPerMB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(BytesPerMB))
	default:
		return fmt.Sprintf("%d bytes", bytes)
	}
}

// FormatRuntime renders a minute count as "12h 34m", the form audiobook
// listeners actually think in. Listenarr stores runtimes in whole minutes.
func FormatRuntime(minutes int) string {
	if minutes <= 0 {
		return ""
	}
	h, m := minutes/60, minutes%60
	if h == 0 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

// MaskToken reveals only the first/last 4 characters; returns the full string
// if it's too short for masking to be meaningful.
func MaskToken(token string) string {
	if len(token) <= TokenMaskMinLen {
		return token
	}
	return token[:TokenRevealChars] + "..." + token[len(token)-TokenRevealChars:]
}

// ConfirmationGate returns a warning result if confirm is not true.
// Returns nil if confirmed, allowing the caller to proceed.
// When the client supports elicitation, it prompts the user directly
// before falling back to the legacy confirm=true pattern.
func ConfirmationGate(ctx context.Context, req *mcp.CallToolRequest, confirm *bool, warning string) *mcp.CallToolResult {
	if confirm != nil && *confirm {
		return nil
	}
	// Try elicitation if the client supports it
	if sess := req.Session; sess != nil {
		if caps := sess.InitializeParams(); caps != nil && caps.Capabilities.Elicitation != nil {
			result, err := sess.Elicit(ctx, &mcp.ElicitParams{
				Message: warning,
				RequestedSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"confirm": map[string]any{
							"type":        "boolean",
							"description": "Set to true to confirm this destructive operation",
							"default":     false,
						},
					},
					"required": []string{"confirm"},
				},
			})
			if err == nil && result != nil {
				switch result.Action {
				case "accept":
					if v, ok := result.Content["confirm"].(bool); ok && v {
						return nil
					}
					return TextResult("Operation cancelled by user.")
				case "decline", "cancel":
					return TextResult("Operation cancelled by user.")
				}
			}
			// Elicitation failed — fall through to legacy prompt
		}
	}
	return TextResult("⚠️ CONFIRMATION REQUIRED\n\n" + warning +
		"\n\nTo proceed, call this tool again with confirm=true.")
}

// FilterPrefix returns items whose lowercase form starts with the given prefix.
func FilterPrefix(items []string, prefix string) []string {
	if prefix == "" {
		return items
	}
	lower := strings.ToLower(prefix)
	var out []string
	for _, item := range items {
		if strings.HasPrefix(strings.ToLower(item), lower) {
			out = append(out, item)
		}
	}
	return out
}

// BuildExternalLinks converts an audiobook's identifiers into clickable URLs
// for the catalogues Listenarr enriches from.
func BuildExternalLinks(asin, openLibraryID string, isbns []string) map[string]string {
	links := make(map[string]string)
	if asin != "" {
		links["Audible"] = "https://www.audible.com/pd/" + asin
		links["Amazon"] = "https://www.amazon.com/dp/" + asin
	}
	if openLibraryID != "" {
		links["OpenLibrary"] = "https://openlibrary.org/books/" + openLibraryID
	}
	if len(isbns) > 0 && isbns[0] != "" {
		links["ISBN"] = "https://openlibrary.org/isbn/" + isbns[0]
	}
	return links
}

// SetIfPresent copies a non-empty string into a params bag.
func SetIfPresent(params url.Values, key, value string) {
	if strings.TrimSpace(value) != "" {
		params.Set(key, value)
	}
}

// SetBoolIfPresent copies a non-nil bool into a params bag.
func SetBoolIfPresent(params url.Values, key string, value *bool) {
	if value != nil {
		params.Set(key, strconv.FormatBool(*value))
	}
}

// SetIntIfPresent copies a non-nil int into a params bag.
func SetIntIfPresent(params url.Values, key string, value *int) {
	if value != nil {
		params.Set(key, strconv.Itoa(*value))
	}
}
