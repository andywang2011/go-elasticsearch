package elasticsearch

import "context"

// Client is the Elasticsearch connection surface (mock-friendly).
type Client interface {
	Ping(ctx context.Context) error
	// Close releases idle connections; it is idempotent.
	Close(ctx context.Context) error
}
