package elasticsearch

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/elastic/elastic-transport-go/v8/elastictransport"
	es "github.com/elastic/go-elasticsearch/v9"
)

type conn struct {
	cfg    Config
	client *es.Client
	rt     http.RoundTripper
}

var _ Client = (*conn)(nil)

// ErrUnsupportedClient is returned when a Client was not created by this package.
var ErrUnsupportedClient = errors.New("elasticsearch: unsupported client implementation")

// defaultBaseTransport returns a private clone of http.DefaultTransport whose
// dial timeout follows cfg.Timeout.
func defaultBaseTransport(cfg Config) http.RoundTripper {
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		t := dt.Clone()
		t.DialContext = (&net.Dialer{Timeout: cfg.Timeout, KeepAlive: 30 * time.Second}).DialContext
		t.TLSHandshakeTimeout = cfg.Timeout
		t.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
		if cfg.CACert != "" {
			if pool, err := cfg.rootCAs(); err == nil { // Validate already checked it
				t.TLSClientConfig.RootCAs = pool
			}
		}
		t.MaxIdleConnsPerHost = defaultMaxIdleConnsPerHost
		if cfg.MaxIdleConnsPerHost > 0 {
			t.MaxIdleConnsPerHost = cfg.MaxIdleConnsPerHost
		}
		return t
	}
	return http.DefaultTransport
}

// defaultMaxIdleConnsPerHost replaces the stdlib default of 2, which makes a
// service that talks to one cluster reconnect under load.
const defaultMaxIdleConnsPerHost = 32

func buildTransport(cfg Config, base http.RoundTripper) http.RoundTripper {
	return &retryTransport{
		base:  &timeoutTransport{base: base, timeout: cfg.Timeout},
		retry: newRetryManager(cfg.Retry),
	}
}

// NewClient creates an Elasticsearch client from Config. Config.Timeout bounds
// every HTTP attempt. ctx is checked before construction (the client itself
// connects lazily).
func NewClient(ctx context.Context, cfg Config) (Client, error) {
	if err := ctxErr(ctx); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return newClientWithRoundTripper(cfg, buildTransport(cfg, defaultBaseTransport(cfg)))
}

// NewClientWithTransport injects an HTTP RoundTripper for tests.
func NewClientWithTransport(ctx context.Context, cfg Config, rt http.RoundTripper) (Client, error) {
	if err := ctxErr(ctx); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if rt == nil {
		rt = defaultBaseTransport(cfg)
	}
	return newClientWithRoundTripper(cfg, buildTransport(cfg, rt))
}

func ctxErr(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}

func newClientWithRoundTripper(cfg Config, rt http.RoundTripper) (*conn, error) {
	opts := []es.Option{
		es.WithAddresses(cfg.Addresses...),
		es.WithTransportOptions(
			elastictransport.WithTransport(rt),
			// retryTransport is the only retry layer; the library's own would
			// resend writes.
			elastictransport.WithDisableRetry(),
		),
	}
	// The transport prefers the API key when both are set, as before.
	if cfg.APIKey != "" {
		opts = append(opts, es.WithAPIKey(cfg.APIKey))
	}
	if cfg.Username != "" || cfg.Password != "" {
		opts = append(opts, es.WithBasicAuth(cfg.Username, cfg.Password))
	}
	esClient, err := es.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("elasticsearch: connect: %w", err)
	}
	return &conn{cfg: cfg, client: esClient, rt: rt}, nil
}

// Ping checks cluster availability.
func (c *conn) Ping(ctx context.Context) error { //nolint:contextcheck // a nil ctx from legacy callers is tolerated and replaced by Background
	if c == nil || c.client == nil {
		return fmt.Errorf("elasticsearch: client is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	resp, err := c.client.Ping(c.client.Ping.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("elasticsearch: ping: %w", err)
	}
	defer resp.Body.Close()
	if resp.IsError() {
		return fmt.Errorf("elasticsearch: ping: %s: %s", resp.Status(), readErrorBody(resp.Body))
	}
	return nil
}

func (c *conn) refresh() string {
	return string(c.cfg.RefreshPolicy)
}

// Close releases idle connections held by the client. The client has no other
// background resources; Close is idempotent and the client stays usable (it
// reconnects on demand), so a late request does not fail.
func (c *conn) Close(context.Context) error {
	if c == nil {
		return nil
	}
	type idleCloser interface{ CloseIdleConnections() }
	rt := c.rt
	for rt != nil {
		if ic, ok := rt.(idleCloser); ok {
			ic.CloseIdleConnections()
			return nil
		}
		switch v := rt.(type) {
		case *retryTransport:
			rt = v.base
		case *timeoutTransport:
			rt = v.base
		default:
			return nil
		}
	}
	return nil
}
