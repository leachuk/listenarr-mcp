package listenarr

import "testing"

func TestFormatRuntime(t *testing.T) {
	cases := map[int]string{
		0:    "",
		-5:   "",
		45:   "45m",
		60:   "1h 0m",
		970:  "16h 10m",
		1247: "20h 47m",
	}
	for minutes, want := range cases {
		if got := FormatRuntime(minutes); got != want {
			t.Errorf("FormatRuntime(%d) = %q, want %q", minutes, got, want)
		}
	}
}

func TestFormatSize(t *testing.T) {
	cases := map[int64]string{
		0:            "",
		512:          "512 bytes",
		5 * 1048576:  "5.0 MB",
		2147483648:   "2.00 GB",
		214748364800: "200.0 GB",
	}
	for bytes, want := range cases {
		if got := FormatSize(bytes); got != want {
			t.Errorf("FormatSize(%d) = %q, want %q", bytes, got, want)
		}
	}
}

func TestMaskToken(t *testing.T) {
	// Short tokens are not worth masking — showing 4+4 of an 8-char secret
	// would reveal all of it, so they pass through instead.
	if got := MaskToken("short"); got != "short" {
		t.Errorf("MaskToken(short) = %q, want it unchanged", got)
	}
	got := MaskToken("abcdefghijklmnopqrstuvwxyz")
	if got != "abcd...wxyz" {
		t.Errorf("MaskToken = %q, want abcd...wxyz", got)
	}
}

func TestClampInt(t *testing.T) {
	cases := []struct{ v, def, max, want int }{
		{0, 50, 500, 50},     // unset falls back to the default
		{-1, 50, 500, 50},    // negative is treated as unset
		{25, 50, 500, 25},    // in-range value is kept
		{9000, 50, 500, 500}, // over the cap is clamped
	}
	for _, c := range cases {
		if got := ClampInt(c.v, c.def, c.max); got != c.want {
			t.Errorf("ClampInt(%d,%d,%d) = %d, want %d", c.v, c.def, c.max, got, c.want)
		}
	}
}

func TestBuildExternalLinks(t *testing.T) {
	links := BuildExternalLinks("B08G9PRS1K", "OL123M", []string{"9780593135204"})
	for key, want := range map[string]string{
		"Audible":     "https://www.audible.com/pd/B08G9PRS1K",
		"Amazon":      "https://www.amazon.com/dp/B08G9PRS1K",
		"OpenLibrary": "https://openlibrary.org/books/OL123M",
		"ISBN":        "https://openlibrary.org/isbn/9780593135204",
	} {
		if links[key] != want {
			t.Errorf("links[%s] = %q, want %q", key, links[key], want)
		}
	}

	if len(BuildExternalLinks("", "", nil)) != 0 {
		t.Error("no identifiers should produce no links rather than broken ones")
	}
}

func TestToStringSliceHandlesJSONAndNativeForms(t *testing.T) {
	if got := ToStringSlice([]any{"a", "b"}); len(got) != 2 || got[0] != "a" {
		t.Errorf("unmarshaled JSON array not handled: %v", got)
	}
	if got := ToStringSlice([]string{"a"}); len(got) != 1 {
		t.Errorf("native slice not handled: %v", got)
	}
	if got := ToStringSlice(nil); got != nil {
		t.Errorf("nil should stay nil, got %v", got)
	}
	// A mixed array yields only the strings, not a panic.
	if got := ToStringSlice([]any{"a", 42, nil}); len(got) != 1 || got[0] != "a" {
		t.Errorf("mixed array not handled: %v", got)
	}
}

func TestIsProblemLevel(t *testing.T) {
	for _, level := range []string{"Error", "error", "FATAL", "Warning", "warn"} {
		if !IsProblemLevel(level) {
			t.Errorf("%q should be treated as a problem", level)
		}
	}
	for _, level := range []string{"Information", "Debug", "Verbose", ""} {
		if IsProblemLevel(level) {
			t.Errorf("%q should not be treated as a problem", level)
		}
	}
}
