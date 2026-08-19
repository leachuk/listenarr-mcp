package tools

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

func RegisterSearchTools(server *mcp.Server, client la.Client, enabled func(string, *mcp.ToolAnnotations) bool) {

	// --- listenarr_search ---
	if enabled("listenarr_search", AnnotReadOnly) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_search",
			Title: "Search",
			Description: "Search for audiobooks. Two different things can be searched, and picking the right one matters:\n" +
				"- action='metadata' or 'intelligent' searches the Audible/Audnexus CATALOGUE. Use this to find a book the user wants to ADD. Results carry an ASIN, which is what listenarr_library_add needs. 'intelligent' adds fuzzy ranking and a match_score — prefer it when the user's phrasing is loose.\n" +
				"- action='indexers' searches the configured torrent/NZB INDEXERS for actual downloadable releases of a book. Results carry a download_reference, which is what listenarr_download_grab action='send' needs.\n" +
				"- action='all' returns both.\n" +
				"Searching the catalogue does not add anything and searching indexers does not download anything — both are read-only.",
			Annotations: AnnotReadOnly,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.SearchInput) (*mcp.CallToolResult, *la.SearchOutput, error) {
			if strings.TrimSpace(args.Query) == "" {
				return la.ErrResult("query is required."), nil, nil
			}
			limit := la.ClampInt(args.Limit, 25, la.MaxLimitCap)
			region := la.DefaultString(args.Region, la.DefaultRegion)

			switch args.Action {
			case "intelligent":
				params := url.Values{
					"query":          {args.Query},
					"region":         {region},
					"returnLimit":    {strconv.Itoa(limit)},
					"candidateLimit": {strconv.Itoa(limit * 2)},
				}
				if args.Strict != nil && *args.Strict {
					params.Set("containmentMode", "Strict")
				}
				if args.FuzzyThreshold != nil {
					params.Set("fuzzyThreshold", strconv.FormatFloat(*args.FuzzyThreshold, 'f', 2, 64))
				}
				la.SetIfPresent(params, "category", args.Category)

				var raw []any
				if err := client.Get(ctx, "/search/intelligent", params, &raw); err != nil {
					return la.ErrResultWithHint("Verify connectivity with listenarr_system action='ping'.",
						"Listenarr API error: %v", err), nil, nil
				}
				items := la.MapExtract(raw, la.ExtractMetadataResult)
				msg := fmt.Sprintf("%d catalogue matches for %q (ranked by match_score):\n\n%s",
					len(items), args.Query, la.FormatJSON(items))
				if len(items) == 0 {
					msg += "\n\nNo matches. Try a looser query, drop fuzzy_threshold below 0.7, or switch to action='metadata'."
				} else {
					msg += "\n\nTo add one of these, pass its asin to listenarr_library_add."
				}
				return la.TextResult(msg), &la.SearchOutput{
					Query: args.Query, MetadataResults: la.ToMetadataResults(items), TotalCount: len(items),
				}, nil

			case "metadata", "indexers", "all":
				params := url.Values{"query": {args.Query}, "region": {region}}
				la.SetIfPresent(params, "category", args.Category)
				la.SetBoolIfPresent(params, "enrichedOnly", args.EnrichedOnly)
				la.SetIfPresent(params, "sortBy", args.SortBy)
				la.SetIfPresent(params, "sortDirection", args.SortDirection)
				for _, id := range args.IndexerIDs {
					params.Add("apiIds", id)
				}

				var result map[string]any
				if err := client.Get(ctx, "/search", params, &result); err != nil {
					return la.ErrResultWithHint(
						"If this is an indexer search, check the indexers themselves with listenarr_indexers action='list' and action='test'.",
						"Listenarr API error: %v", err), nil, nil
				}

				metaItems := la.MapExtract(la.ToSlice(result["metadataResults"]), la.ExtractMetadataResult)
				idxItems := la.MapExtract(la.ToSlice(result["indexerResults"]), la.ExtractIndexerResult)

				if args.Action == "metadata" {
					idxItems = nil
				}
				if args.Action == "indexers" {
					metaItems = nil
				}
				if len(metaItems) > limit {
					metaItems = metaItems[:limit]
				}
				if len(idxItems) > limit {
					idxItems = idxItems[:limit]
				}

				var sb strings.Builder
				fmt.Fprintf(&sb, "Search results for %q:\n", args.Query)
				if metaItems != nil {
					fmt.Fprintf(&sb, "\nCATALOGUE (%d) — add one of these with listenarr_library_add using its asin:\n%s\n",
						len(metaItems), la.FormatJSON(metaItems))
				}
				if idxItems != nil {
					fmt.Fprintf(&sb, "\nINDEXER RELEASES (%d) — grab one with listenarr_download_grab action='send' using its download_reference:\n%s\n",
						len(idxItems), la.FormatJSON(idxItems))
				}
				if len(metaItems) == 0 && len(idxItems) == 0 {
					sb.WriteString("\nNothing found. For catalogue lookups try action='intelligent' with a lower fuzzy_threshold; " +
						"for indexer searches confirm at least one indexer is enabled via listenarr_indexers action='enabled'.")
				}

				return la.TextResult(sb.String()), &la.SearchOutput{
					Query:           args.Query,
					MetadataResults: la.ToMetadataResults(metaItems),
					IndexerResults:  la.ToIndexerResults(idxItems),
					TotalCount:      len(metaItems) + len(idxItems),
				}, nil

			default:
				return la.ErrUnknownAction(args.Action, "metadata", "intelligent", "indexers", "all"), nil, nil
			}
		})
	}

	// --- listenarr_metadata ---
	if enabled("listenarr_metadata", AnnotReadOnly) {
		mcp.AddTool(server, &mcp.Tool{
			Name:  "listenarr_metadata",
			Title: "Catalogue Metadata",
			Description: "Look up catalogue metadata from Audible/Audnexus without touching the library: a book by ASIN, an author's full catalogue, or every book in a series in reading order. " +
				"action='series_books' is the tool for \"what am I missing from this series?\" — cross-reference its output against listenarr_library action='list' filtered by that series. " +
				"action='asin_from_isbn' bridges an ISBN the user has to the ASIN Listenarr needs.",
			Annotations: AnnotReadOnly,
		}, func(ctx context.Context, req *mcp.CallToolRequest, args la.MetadataInput) (*mcp.CallToolResult, *la.SearchOutput, error) {
			region := la.DefaultString(args.Region, la.DefaultRegion)
			limit := la.ClampInt(args.Limit, 100, la.MaxLimitCap)
			refresh := args.Refresh != nil && *args.Refresh

			switch args.Action {
			case "book", "audible_book":
				if args.Asin == "" {
					return la.ErrResult("action=%s requires asin.", args.Action), nil, nil
				}
				params := url.Values{"region": {region}, "cache": {strconv.FormatBool(!refresh)}}
				endpoint := "/metadata/audible/" + la.SanitizeID(args.Asin)
				if args.Action == "book" {
					endpoint = "/metadata/" + la.SanitizeID(args.Asin)
				}
				var raw any
				if err := client.Get(ctx, endpoint, params, &raw); err != nil {
					return la.ErrResultWithHint("Confirm the ASIN with listenarr_search action='metadata'.",
						"Listenarr API error: %v", err), nil, nil
				}
				return la.TextResult(la.FormatJSON(raw)), nil, nil

			case "asin_from_isbn":
				if args.Isbn == "" {
					return la.ErrResult("action=asin_from_isbn requires isbn."), nil, nil
				}
				var raw any
				if err := client.Get(ctx, "/metadata/asin-from-isbn/"+la.SanitizeID(args.Isbn), nil, &raw); err != nil {
					return la.ErrResult("Listenarr API error resolving ISBN %s: %v", args.Isbn, err), nil, nil
				}
				return la.TextResult(la.FormatJSON(raw)), nil, nil

			case "author", "series":
				if args.Name == "" {
					return la.ErrResult("action=%s requires name.", args.Action), nil, nil
				}
				params := url.Values{"name": {args.Name}, "region": {region}}
				la.SetIfPresent(params, "asin", args.Asin)
				endpoint := "/metadata/" + args.Action
				if refresh {
					var raw any
					if err := client.Post(ctx, endpoint+"/refresh", params, map[string]any{}, &raw); err != nil {
						return la.ErrResult("Listenarr API error refreshing %s %q: %v", args.Action, args.Name, err), nil, nil
					}
					return la.TextResult(la.FormatJSON(raw)), nil, nil
				}
				var raw any
				if err := client.Get(ctx, endpoint, params, &raw); err != nil {
					return la.ErrResult("Listenarr API error looking up %s %q: %v", args.Action, args.Name, err), nil, nil
				}
				return la.TextResult(la.FormatJSON(raw)), nil, nil

			case "author_books", "series_books":
				if args.Name == "" {
					return la.ErrResult("action=%s requires name.", args.Action), nil, nil
				}
				kind := strings.TrimSuffix(args.Action, "_books")
				params := url.Values{
					"name":   {args.Name},
					"region": {region},
					"limit":  {strconv.Itoa(limit)},
				}
				endpoint := "/metadata/" + kind + "/books"
				var raw any
				var err error
				if refresh {
					err = client.Post(ctx, endpoint+"/refresh", params, map[string]any{}, &raw)
				} else {
					err = client.Get(ctx, endpoint, params, &raw)
				}
				if err != nil {
					return la.ErrResultWithHint("Check the exact name with listenarr_metadata action='"+kind+"'.",
						"Listenarr API error: %v", err), nil, nil
				}

				// The endpoint returns either a bare array or an envelope
				// carrying the book list — normalise both to a flat list.
				books := la.ToSlice(raw)
				if books == nil {
					if m := la.ToMap(raw); m != nil {
						for _, key := range []string{"books", "items", "results"} {
							if s := la.ToSlice(m[key]); s != nil {
								books = s
								break
							}
						}
					}
				}
				if books == nil {
					return la.TextResult(la.FormatJSON(raw)), nil, nil
				}
				items := la.MapExtract(books, la.ExtractMetadataResult)
				msg := fmt.Sprintf("%d books for %s %q:\n\n%s\n\nTo find which of these are already in the library, "+
					"call listenarr_library action='by_asin' per ASIN, or list the library filtered by this %s.",
					len(items), kind, args.Name, la.FormatJSON(items), kind)
				return la.TextResult(msg), &la.SearchOutput{
					Query: args.Name, MetadataResults: la.ToMetadataResults(items), TotalCount: len(items),
				}, nil

			default:
				return la.ErrUnknownAction(args.Action, "book", "audible_book", "author", "author_books",
					"series", "series_books", "asin_from_isbn"), nil, nil
			}
		})
	}
}
