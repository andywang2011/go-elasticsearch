package elasticsearch

import (
	"crypto/x509"
	"fmt"
	"log/slog"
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
	// APIKey is a base64 encoded Elasticsearch API key (ES Cloud, Serverless
	// and hardened clusters). It replaces Username and Password; setting both
	// is an error.
	APIKey string
	// CACert is the PEM CA that signed the cluster's certificate, for clusters
	// with a private CA. It applies to the default transport; a transport
	// passed to NewClientWithTransport brings its own TLS settings.
	CACert string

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
	if c.APIKey != "" && (c.Username != "" || c.Password != "") {
		return fmt.Errorf("elasticsearch config: APIKey cannot be combined with Username/Password")
	}
	if c.CACert != "" {
		if _, err := c.rootCAs(); err != nil {
			return err
		}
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
		if !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
			return fmt.Errorf("elasticsearch config: address %q must start with http:// or https://", redactAddress(addr))
		}
		if u.Host == "" {
			return fmt.Errorf("elasticsearch config: address %q has no host", redactAddress(addr))
		}
		hasCreds := c.Username != "" || c.Password != "" || c.APIKey != "" || u.User != nil
		if hasCreds && !strings.EqualFold(u.Scheme, "https") {
			return fmt.Errorf("elasticsearch config: address %q must use https when credentials are set (set AllowInsecure to override)", u.Redacted())
		}
	}
	return nil
}

// rootCAs parses CACert into a pool.
func (c Config) rootCAs() (*x509.CertPool, error) {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(c.CACert)) {
		return nil, fmt.Errorf("elasticsearch config: CACert is not valid PEM")
	}
	return pool, nil
}

func redactAddress(addr string) string {
	if i := strings.Index(addr, "@"); i >= 0 {
		return "***" + addr[i:]
	}
	return addr
}

const redactedValue = "***"

// maskSecret returns "" for an empty secret and "***" otherwise.
func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	return redactedValue
}

// maskURLCredentials hides the user info of a URL-shaped value; values that are
// not URLs with credentials are returned unchanged.
func maskURLCredentials(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		// url.Parse rejects a password holding "/" or "#"; printing the input
		// then would print the password.
		if i := strings.LastIndex(s, "@"); i >= 0 {
			if j := strings.Index(s, "://"); j >= 0 && j < i {
				return s[:j+3] + redactedValue + s[i:]
			}
			return redactedValue + s[i:]
		}
		return s
	}
	if u.User == nil {
		return s
	}
	return u.Redacted()
}

func maskURLList(in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = maskURLCredentials(s)
	}
	return out
}

// String formats the config for logs with secrets masked.
func (c Config) String() string {
	type plain Config // drops methods so Sprintf does not recurse
	p := plain(c)
	p.Password = maskSecret(p.Password)
	p.APIKey = maskSecret(p.APIKey)
	p.Addresses = maskURLList(p.Addresses)
	return fmt.Sprintf("elasticsearch.Config%+v", p)
}

// GoString makes %#v safe as well.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer so structured loggers, JSON handlers
// included, never print the password, the API key or address credentials.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }
