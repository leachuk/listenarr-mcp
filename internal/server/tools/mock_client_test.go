package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	la "listenarr-mcp/internal/listenarr"
)

// mockClient records every request and replays canned JSON responses keyed by
// "METHOD /endpoint". A key of just "/endpoint" matches any method.
type mockClient struct {
	responses map[string]any
	errors    map[string]error
	calls     []call
	pingErr   error
	pingInfo  map[string]any
}

type call struct {
	Method   string
	Endpoint string
	Params   url.Values
	Body     any
}

func newMockClient() *mockClient {
	return &mockClient{
		responses: map[string]any{},
		errors:    map[string]error{},
		pingInfo:  map[string]any{"version": "1.2.3"},
	}
}

func (m *mockClient) on(key string, response any) *mockClient {
	m.responses[key] = response
	return m
}

func (m *mockClient) fail(key string, err error) *mockClient {
	m.errors[key] = err
	return m
}

func (m *mockClient) lookup(method, endpoint string) (any, error, bool) {
	for _, key := range []string{method + " " + endpoint, endpoint} {
		if err, ok := m.errors[key]; ok {
			return nil, err, true
		}
		if resp, ok := m.responses[key]; ok {
			return resp, nil, true
		}
	}
	return nil, nil, false
}

func (m *mockClient) record(method, endpoint string, params url.Values, body any) {
	m.calls = append(m.calls, call{Method: method, Endpoint: endpoint, Params: params, Body: body})
}

// calledWith reports whether any recorded call used the given method and endpoint.
func (m *mockClient) calledWith(method, endpoint string) bool {
	for _, c := range m.calls {
		if c.Method == method && c.Endpoint == endpoint {
			return true
		}
	}
	return false
}

func (m *mockClient) lastCall() call {
	if len(m.calls) == 0 {
		return call{}
	}
	return m.calls[len(m.calls)-1]
}

// decodeInto marshals a canned response and unmarshals it into dest, so the
// mock exercises the same JSON round-trip the real client does.
func decodeInto(resp any, dest any) error {
	if dest == nil || resp == nil {
		return nil
	}
	b, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dest)
}

func (m *mockClient) do(method, endpoint string, params url.Values, body, dest any) error {
	m.record(method, endpoint, params, body)
	resp, err, ok := m.lookup(method, endpoint)
	if !ok {
		return fmt.Errorf("mock: no response registered for %s %s", method, endpoint)
	}
	if err != nil {
		return err
	}
	return decodeInto(resp, dest)
}

func (m *mockClient) Get(ctx context.Context, endpoint string, params url.Values, dest any) error {
	return m.do("GET", endpoint, params, nil, dest)
}

func (m *mockClient) GetRaw(ctx context.Context, endpoint string, params url.Values) (string, error) {
	m.record("GET", endpoint, params, nil)
	resp, err, ok := m.lookup("GET", endpoint)
	if !ok {
		return "", fmt.Errorf("mock: no response registered for GET %s", endpoint)
	}
	if err != nil {
		return "", err
	}
	b, _ := json.Marshal(resp)
	return string(b), nil
}

func (m *mockClient) Post(ctx context.Context, endpoint string, params url.Values, reqBody, dest any) error {
	return m.do("POST", endpoint, params, reqBody, dest)
}

func (m *mockClient) PostNoContent(ctx context.Context, endpoint string, params url.Values, reqBody any) error {
	return m.do("POST", endpoint, params, reqBody, nil)
}

func (m *mockClient) Put(ctx context.Context, endpoint string, params url.Values, reqBody, dest any) error {
	return m.do("PUT", endpoint, params, reqBody, dest)
}

func (m *mockClient) Del(ctx context.Context, endpoint string, params url.Values) error {
	return m.do("DELETE", endpoint, params, nil, nil)
}

func (m *mockClient) DoRequest(ctx context.Context, method, endpoint string, params url.Values, body any) ([]byte, error) {
	m.record(method, endpoint, params, body)
	resp, err, ok := m.lookup(method, endpoint)
	if !ok {
		return nil, fmt.Errorf("mock: no response registered for %s %s", method, endpoint)
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(resp)
}

func (m *mockClient) Ping(ctx context.Context) (map[string]any, error) {
	m.record("GET", "/system/ready", nil, nil)
	if m.pingErr != nil {
		return nil, m.pingErr
	}
	return m.pingInfo, nil
}

func (m *mockClient) BaseURL() string    { return "http://listenarr.test:4545" }
func (m *mockClient) APIKey() string     { return "test-key" }
func (m *mockClient) APIVersion() string { return "v1" }

var _ la.Client = (*mockClient)(nil)

// --- shared fixtures ---

func sampleLibrary() []any {
	return []any{
		map[string]any{
			"id": 1, "title": "Project Hail Mary",
			"authors": []any{"Andy Weir"}, "narrators": []any{"Ray Porter"},
			"publishYear": "2021", "asin": "B08G9PRS1K", "runtime": 970,
			"status": "Downloaded", "monitored": true, "wanted": false,
			"fileCount": 1, "fileSize": 524288000, "quality": "M4B",
		},
		map[string]any{
			"id": 2, "title": "Leviathan Wakes",
			"authors": []any{"James S. A. Corey"}, "series": "The Expanse", "seriesNumber": "1",
			"publishYear": "2011", "asin": "B0055CPMTG", "runtime": 1247,
			"status": "Missing", "monitored": true, "wanted": true, "fileCount": 0,
		},
		map[string]any{
			"id": 3, "title": "Caliban's War",
			"authors": []any{"James S. A. Corey"}, "series": "The Expanse", "seriesNumber": "2",
			"publishYear": "2012", "runtime": 1290,
			"status": "Downloaded", "monitored": false, "fileCount": 1,
		},
	}
}

// containsAll reports whether every needle appears in haystack.
func containsAll(haystack string, needles ...string) bool {
	for _, n := range needles {
		if !strings.Contains(haystack, n) {
			return false
		}
	}
	return true
}
