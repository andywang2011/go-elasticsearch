package elasticsearch

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

const defaultTimeout = 10 * time.Second

// RefreshPolicy controls index/delete refresh behavior.
type RefreshPolicy string

const (
	// RefreshFalse does not force refresh (default, best throughput).
	RefreshFalse RefreshPolicy = "false"
	// RefreshWaitFor waits until the next refresh interval.
	RefreshWaitFor RefreshPolicy = "wait_for"
	// RefreshTrue forces immediate refresh (use sparingly).
	RefreshTrue RefreshPolicy = "true"
)

// Config holds Elasticsearch client settings.
// Fill this struct in the application layer (not from viper inside this library).
type Config struct {
	// Addresses lists Elasticsearch node URLs for failover.
	Addresses []string
	// Username is the basic auth username when set.
	Username string
	// Password is the basic auth password when set.
	Password string
	// Timeout is the HTTP client timeout.
	Timeout time.Duration
	// MaxIdleConnsPerHost sets http.Transport.MaxIdleConnsPerHost on the cloned
	// default transport when > 0. Zero leaves the Go default (typically 2).
	MaxIdleConnsPerHost int
	// Retry controls transient HTTP retry behavior.
	Retry RetryConfig
	// RefreshPolicy applies to index and delete operations.
	RefreshPolicy RefreshPolicy
	// AllowInsecure permits Username/Password to be sent over plain http. Leave false in
	// production: with credentials set, every address must be https unless this is true.
	AllowInsecure bool
}

// DefaultConfig returns defaults for tests and local development.
func DefaultConfig() Config {
	return Config{
		Timeout:       defaultTimeout,
		Retry:         DefaultRetryConfig(),
		RefreshPolicy: RefreshFalse,
	}
}

// ConfigDefault is an alias for DefaultConfig (naming consistency across go-* libs).
func ConfigDefault() Config { return DefaultConfig() }

// Validate checks required fields and applies defaults.
func (c *Config) Validate() error {
	if len(c.Addresses) == 0 {
		return fmt.Errorf("elasticsearch config: at least one address is required")
	}
	if err := c.validateTransportSecurity(); err != nil {
		return err
	}
	if c.Timeout <= 0 {
		c.Timeout = defaultTimeout
	}
	if c.Retry.MaxAttempts <= 0 {
		c.Retry = DefaultRetryConfig()
	} else {
		normalizeRetry(&c.Retry)
	}
	if c.RefreshPolicy == "" {
		c.RefreshPolicy = RefreshFalse
	}
	switch c.RefreshPolicy {
	case RefreshFalse, RefreshWaitFor, RefreshTrue:
	default:
		return fmt.Errorf("elasticsearch config: invalid refresh policy %q", c.RefreshPolicy)
	}
	return nil
}

// validateTransportSecurity refuses to send Basic credentials over plain http unless
// AllowInsecure is set. Credentials set in Username/Password or embedded in an address count.
func (c *Config) validateTransportSecurity() error {
	if c.AllowInsecure {
		return nil
	}
	for _, addr := range c.Addresses {
		u, err := url.Parse(addr)
		if err != nil {
			return fmt.Errorf("elasticsearch config: invalid address %q", redactAddress(addr))
		}
		hasCreds := c.Username != "" || c.Password != "" || u.User != nil
		if hasCreds && !strings.EqualFold(u.Scheme, "https") {
			return fmt.Errorf("elasticsearch config: address %q must use https when credentials are set (set AllowInsecure to override)", u.Redacted())
		}
	}
	return nil
}

func redactAddress(addr string) string {
	if i := strings.Index(addr, "@"); i >= 0 {
		return "***" + addr[i:]
	}
	return addr
}
