package listenarr

import (
	"context"
	"net/url"
)

// Client is the interface for interacting with a Listenarr server.
// It is implemented by ListenarrClient and can be replaced with a
// mock for testing.
type Client interface {
	Get(ctx context.Context, endpoint string, params url.Values, dest any) error
	GetRaw(ctx context.Context, endpoint string, params url.Values) (string, error)
	Post(ctx context.Context, endpoint string, params url.Values, reqBody any, dest any) error
	PostNoContent(ctx context.Context, endpoint string, params url.Values, reqBody any) error
	Put(ctx context.Context, endpoint string, params url.Values, reqBody any, dest any) error
	Del(ctx context.Context, endpoint string, params url.Values) error
	DoRequest(ctx context.Context, method, endpoint string, params url.Values, body any) ([]byte, error)
	Ping(ctx context.Context) (map[string]any, error)
	BaseURL() string
	APIKey() string
	APIVersion() string
}

// compile-time check
var _ Client = (*ListenarrClient)(nil)
