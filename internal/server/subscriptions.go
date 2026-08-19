package server

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	la "listenarr-mcp/internal/listenarr"
)

// Only the resources that actually change on their own are subscribable.
// Downloads move second to second; the library changes when an import lands.
var subscribableURIs = map[string]bool{
	"listenarr://downloads/active": true,
	"listenarr://queue":            true,
	"listenarr://library":          true,
}

type subscriptionTracker struct {
	count atomic.Int64
}

func (t *subscriptionTracker) increment() { t.count.Add(1) }

func (t *subscriptionTracker) decrement() {
	for {
		old := t.count.Load()
		if old <= 0 {
			return
		}
		if t.count.CompareAndSwap(old, old-1) {
			return
		}
	}
}

func (t *subscriptionTracker) active() bool { return t.count.Load() > 0 }

func subscribeHandler(tracker *subscriptionTracker) func(context.Context, *mcp.SubscribeRequest) error {
	return func(_ context.Context, req *mcp.SubscribeRequest) error {
		uri := req.Params.URI
		if !subscribableURIs[uri] {
			return fmt.Errorf("resource %q does not support subscriptions", uri)
		}
		tracker.increment()
		return nil
	}
}

func unsubscribeHandler(tracker *subscriptionTracker) func(context.Context, *mcp.UnsubscribeRequest) error {
	return func(_ context.Context, req *mcp.UnsubscribeRequest) error {
		uri := req.Params.URI
		if !subscribableURIs[uri] {
			return fmt.Errorf("resource %q does not support subscriptions", uri)
		}
		tracker.decrement()
		return nil
	}
}

// startResourcePoller watches the endpoints behind the subscribable resources
// and emits a notification when their payload actually changes. Polling only
// runs while at least one client is subscribed.
func startResourcePoller(ctx context.Context, server *mcp.Server, client la.Client, tracker *subscriptionTracker) {
	const (
		downloadInterval = 15 * time.Second
		libraryInterval  = 120 * time.Second
	)

	go func() {
		downloadTicker := time.NewTicker(downloadInterval)
		libraryTicker := time.NewTicker(libraryInterval)
		defer downloadTicker.Stop()
		defer libraryTicker.Stop()

		var (
			lastDownloadHash [sha256.Size]byte
			lastQueueHash    [sha256.Size]byte
			lastLibraryHash  [sha256.Size]byte
			seededDownload   bool
			seededQueue      bool
			seededLibrary    bool
		)

		// poll fetches an endpoint and reports whether its content changed
		// since the last call. The first observation only seeds the hash, so a
		// freshly subscribed client is not immediately told "this changed".
		poll := func(endpoint, uri string, last *[sha256.Size]byte, seeded *bool) {
			if !tracker.active() {
				return
			}
			data, err := client.DoRequest(ctx, "GET", endpoint, nil, nil)
			if err != nil {
				log.Printf("poll %s: %v", endpoint, err)
				return
			}
			hash := sha256.Sum256(data)
			changed := hash != *last
			*last = hash
			if !*seeded {
				*seeded = true
				return
			}
			if changed {
				if err := server.ResourceUpdated(ctx, &mcp.ResourceUpdatedNotificationParams{URI: uri}); err != nil {
					log.Printf("ResourceUpdated(%s): %v", uri, err)
				}
			}
		}

		for {
			select {
			case <-ctx.Done():
				return
			case <-downloadTicker.C:
				poll("/downloads/active", "listenarr://downloads/active", &lastDownloadHash, &seededDownload)
				poll("/download/queue", "listenarr://queue", &lastQueueHash, &seededQueue)
			case <-libraryTicker.C:
				poll("/library", "listenarr://library", &lastLibraryHash, &seededLibrary)
			}
		}
	}()

	log.Printf("Resource subscription poller started (downloads: %s, library: %s)", downloadInterval, libraryInterval)
}
