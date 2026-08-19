package listenarr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type ListenarrClient struct {
	baseURL    string
	apiKey     string
	apiVersion string
	httpClient *http.Client
}

func (c *ListenarrClient) BaseURL() string    { return c.baseURL }
func (c *ListenarrClient) APIKey() string     { return c.apiKey }
func (c *ListenarrClient) APIVersion() string { return c.apiVersion }

// NewListenarrClient creates a client from environment variables.
// Exits if LISTENARR_API_KEY is not set.
func NewListenarrClient() *ListenarrClient {
	baseURL := os.Getenv("LISTENARR_URL")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	apiKey := os.Getenv("LISTENARR_API_KEY")
	if apiKey == "" {
		log.Fatalf("LISTENARR_API_KEY environment variable must be set " +
			"(read it from Settings → General, or GET /api/v1/configuration/apikey from a host on the local network)")
	}

	apiVersion := os.Getenv("LISTENARR_API_VERSION")
	if apiVersion == "" {
		apiVersion = DefaultAPIVersion
	}

	timeout := 60 * time.Second
	if raw := os.Getenv("LISTENARR_TIMEOUT_SECONDS"); raw != "" {
		if d, err := time.ParseDuration(raw + "s"); err == nil && d > 0 {
			timeout = d
		} else {
			log.Printf("WARNING: ignoring invalid LISTENARR_TIMEOUT_SECONDS=%q", raw)
		}
	}

	return &ListenarrClient{
		baseURL:    baseURL,
		apiKey:     apiKey,
		apiVersion: apiVersion,
		httpClient: &http.Client{Timeout: timeout},
	}
}

// resolve turns a version-relative endpoint ("/library/1") into a full path
// ("/api/v1/library/1"). Endpoints that already start with "/api/" are passed
// through untouched, which is how the Prowlarr-compat routes are reached.
func (c *ListenarrClient) resolve(endpoint string) string {
	if strings.HasPrefix(endpoint, "/api/") {
		return endpoint
	}
	return "/api/" + c.apiVersion + "/" + strings.TrimLeft(endpoint, "/")
}

func (c *ListenarrClient) DoRequest(ctx context.Context, method, endpoint string, params url.Values, body any) ([]byte, error) {
	u, err := url.JoinPath(c.baseURL, c.resolve(endpoint))
	if err != nil {
		return nil, fmt.Errorf("building URL: %w", err)
	}
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	// Listenarr accepts either header form; X-Api-Key is the documented default.
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connection error: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, Truncate(string(respBody), ErrorBodyMaxLen))
	}

	return respBody, nil
}

func (c *ListenarrClient) Get(ctx context.Context, endpoint string, params url.Values, dest any) error {
	body, err := c.DoRequest(ctx, "GET", endpoint, params, nil)
	if err != nil {
		return err
	}
	if dest != nil && len(body) > 0 {
		return json.Unmarshal(body, dest)
	}
	return nil
}

func (c *ListenarrClient) GetRaw(ctx context.Context, endpoint string, params url.Values) (string, error) {
	body, err := c.DoRequest(ctx, "GET", endpoint, params, nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (c *ListenarrClient) Post(ctx context.Context, endpoint string, params url.Values, reqBody any, dest any) error {
	body, err := c.DoRequest(ctx, "POST", endpoint, params, reqBody)
	if err != nil {
		return err
	}
	if dest != nil && len(body) > 0 {
		return json.Unmarshal(body, dest)
	}
	return nil
}

func (c *ListenarrClient) PostNoContent(ctx context.Context, endpoint string, params url.Values, reqBody any) error {
	_, err := c.DoRequest(ctx, "POST", endpoint, params, reqBody)
	return err
}

func (c *ListenarrClient) Put(ctx context.Context, endpoint string, params url.Values, reqBody any, dest any) error {
	body, err := c.DoRequest(ctx, "PUT", endpoint, params, reqBody)
	if err != nil {
		return err
	}
	if dest != nil && len(body) > 0 {
		return json.Unmarshal(body, dest)
	}
	return nil
}

func (c *ListenarrClient) Del(ctx context.Context, endpoint string, params url.Values) error {
	_, err := c.DoRequest(ctx, "DELETE", endpoint, params, nil)
	return err
}

// GetList fetches an endpoint that returns a bare JSON array and normalises it
// to []map[string]any. Listenarr's list endpoints (library, indexers, root
// folders, quality profiles, download clients) all return top-level arrays
// rather than the {items, total} envelope Jellyfin uses.
func GetList(ctx context.Context, client Client, endpoint string, params url.Values) ([]map[string]any, error) {
	var raw []any
	if err := client.Get(ctx, endpoint, params, &raw); err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if m := ToMap(item); m != nil {
			out = append(out, m)
		}
	}
	return out, nil
}

// Ping verifies connectivity and credentials against the unauthenticated
// readiness probe, then a key-protected endpoint. It distinguishes "server
// unreachable" from "server up but API key rejected", which are the two
// failure modes worth telling the user apart.
func (c *ListenarrClient) Ping(ctx context.Context) (map[string]any, error) {
	var ready map[string]any
	if err := c.Get(ctx, "/system/ready", nil, &ready); err != nil {
		return nil, fmt.Errorf("cannot reach Listenarr at %s: %w", c.baseURL, err)
	}
	var info map[string]any
	if err := c.Get(ctx, "/system/info", nil, &info); err != nil {
		return ready, fmt.Errorf("Listenarr is reachable at %s but the API key was rejected: %w", c.baseURL, err)
	}
	return info, nil
}
