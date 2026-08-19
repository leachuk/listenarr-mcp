package listenarr

// FlattenAudibleMetadata converts the document returned by
// GET /metadata/audible/{asin} (an AudibleBookResponse, where authors,
// narrators, genres, and series are lists of objects) into the flat
// AudibleBookMetadata shape that POST /library/add binds its `metadata` field
// to (plain string lists). Posting the raw response verbatim fails model
// binding with: "The JSON value could not be converted to System.String.
// Path: $.metadata.authors".
//
// Listenarr's own frontend only ever posts the flat form, so this mirrors the
// conversion its search flow performs. Fields that already arrive flat (from a
// server version that returns AudibleBookMetadata directly) pass through
// unchanged.
func FlattenAudibleMetadata(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	out := map[string]any{"source": "Audible"}

	for _, key := range []string{
		"asin", "title", "subtitle", "imageUrl", "publisher",
		"language", "description", "region", "edition", "version",
	} {
		if v := GetString(m, key); v != "" {
			out[key] = v
		}
	}

	if names := namesFromObjectsOrStrings(m["authors"]); len(names) > 0 {
		out["authors"] = names
	}
	if names := namesFromObjectsOrStrings(m["narrators"]); len(names) > 0 {
		out["narrators"] = names
	}
	if names := namesFromObjectsOrStrings(m["genres"]); len(names) > 0 {
		out["genres"] = names
	}

	// series: AudibleBookResponse carries [{asin, name, position}]; the flat
	// form wants series + seriesNumber strings, with the full list preserved
	// as seriesMemberships.
	switch series := m["series"].(type) {
	case string:
		if series != "" {
			out["series"] = series
			if num := GetString(m, "seriesNumber"); num != "" {
				out["seriesNumber"] = num
			}
		}
	case []any:
		memberships := make([]map[string]any, 0, len(series))
		for i, raw := range series {
			sm := ToMap(raw)
			if sm == nil {
				continue
			}
			name := GetString(sm, "name")
			if name == "" {
				continue
			}
			position := GetString(sm, "position")
			if i == 0 || len(memberships) == 0 {
				out["series"] = name
				if position != "" {
					out["seriesNumber"] = position
				}
			}
			entry := map[string]any{
				"seriesName": name,
				"isPrimary":  len(memberships) == 0,
				"sortOrder":  len(memberships),
			}
			if position != "" {
				entry["seriesNumber"] = position
			}
			if sa := GetString(sm, "asin"); sa != "" {
				entry["seriesAsin"] = sa
			}
			memberships = append(memberships, entry)
		}
		if len(memberships) > 0 {
			out["seriesMemberships"] = memberships
		}
	}

	// runtime: the response calls it lengthMinutes.
	if rt := GetInt(m, "runtime"); rt > 0 {
		out["runtime"] = rt
	} else if lm := GetInt(m, "lengthMinutes"); lm > 0 {
		out["runtime"] = lm
	}

	// publishedDate / publishYear: the response offers releaseDate and/or
	// publishDate instead.
	date := GetString(m, "publishedDate")
	if date == "" {
		date = GetString(m, "releaseDate")
	}
	if date == "" {
		date = GetString(m, "publishDate")
	}
	if date != "" {
		out["publishedDate"] = Truncate(date, DateOnlyLen)
	}
	if year := GetString(m, "publishYear"); year != "" {
		out["publishYear"] = year
	} else if len(date) >= 4 {
		out["publishYear"] = date[:4]
	}

	// isbn: single string in the response, List<string> in the flat form.
	switch isbn := m["isbn"].(type) {
	case string:
		if isbn != "" {
			out["isbn"] = []string{isbn}
		}
	case []any:
		if list := ToStringSlice(isbn); len(list) > 0 {
			out["isbn"] = list
		}
	}

	if GetBool(m, "explicit") {
		out["explicit"] = true
	}
	if GetBool(m, "abridged") {
		out["abridged"] = true
	}
	if olid := GetString(m, "openLibraryId"); olid != "" {
		out["openLibraryId"] = olid
	}

	return out
}

// namesFromObjectsOrStrings flattens a list that is either ["Andy Weir"] or
// [{"name": "Andy Weir", "asin": "..."}] into a plain name list.
func namesFromObjectsOrStrings(v any) []string {
	items := ToSlice(v)
	if items == nil {
		return ToStringSlice(v)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		switch t := item.(type) {
		case string:
			if t != "" {
				out = append(out, t)
			}
		case map[string]any:
			if name := GetString(t, "name"); name != "" {
				out = append(out, name)
			}
		}
	}
	return out
}
