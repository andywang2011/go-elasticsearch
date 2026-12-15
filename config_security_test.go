package elasticsearch

import (
	"context"
	"crypto/tls"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAPIKeyIsSentAndConflictsWithBasicAuth(t *testing.T) {
	var got string
	rt := rtFunc(func(r *http.Request) (*http.Response, error) {
		got = r.Header.Get("Authorization")
		h := http.Header{"X-Elastic-Product": []string{"Elasticsearch"}, "Content-Type": []string{"application/json"}}
		return &http.Response{StatusCode: http.StatusOK, Header: h, Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
	})
	c, err := NewClientWithTransport(context.Background(), Config{Addresses: []string{"https://es.example:9200"}, APIKey: "abc123=="}, rt)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got != "APIKey abc123==" {
		t.Fatalf("Authorization = %q", got)
	}
	cfg := Config{Addresses: []string{"https://es.example:9200"}, APIKey: "k", Username: "u"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("APIKey with Username accepted")
	}
}

func TestAPIKeyNeedsHTTPSAndAddressesAreChecked(t *testing.T) {
	c := Config{Addresses: []string{"http://es.example:9200"}, APIKey: "k"}
	if c.Validate() == nil {
		t.Fatal("an API key over http accepted")
	}
	c.AllowInsecure = true
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"es.example:9200", "ftp://es.example", "https://"} {
		c := Config{Addresses: []string{bad}}
		if c.Validate() == nil {
			t.Errorf("address %q accepted", bad)
		}
	}
}

func TestCACertIsAppliedToTheDefaultTransport(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	caPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}))

	with := Config{Addresses: []string{srv.URL}, APIKey: "k", CACert: caPEM}
	c, err := NewClient(context.Background(), with)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("a private CA given in CACert must verify the server: %v", err)
	}
	without := Config{Addresses: []string{srv.URL}, APIKey: "k"}
	c, err = NewClient(context.Background(), without)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Ping(context.Background()); err == nil {
		t.Fatal("without the CA the self-signed server must be rejected")
	}
	if tr, ok := defaultBaseTransport(with.withDefaults()).(*http.Transport); !ok || tr.TLSClientConfig == nil || tr.TLSClientConfig.MinVersion != tls.VersionTLS12 {
		t.Fatal("TLS 1.2 floor missing")
	}
	bad := Config{Addresses: []string{"https://es.example"}, CACert: "not pem"}
	if bad.Validate() == nil {
		t.Fatal("invalid CACert accepted")
	}
}

func (c Config) withDefaults() Config { _ = c.Validate(); return c }

func TestConfigNeverPrintsSecrets(t *testing.T) {
	c := Config{Addresses: []string{"https://u:addr-secret@es.example"}, Password: "pw-secret", APIKey: "key-secret"}
	var text, js strings.Builder
	slog.New(slog.NewTextHandler(&text, nil)).Info("c", "config", c)
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	for _, out := range []string{fmt.Sprintf("%v %+v %#v", c, c, c), text.String(), js.String()} {
		for _, s := range []string{"addr-secret", "pw-secret", "key-secret"} {
			if strings.Contains(out, s) {
				t.Fatalf("%q leaked: %s", s, out)
			}
		}
	}
}

func TestEmptyDocumentIDIsRejected(t *testing.T) {
	idx := &Index[map[string]any]{name: "docs", client: &conn{}}
	if err := idx.IndexDoc(context.Background(), "", map[string]any{"a": 1}); err == nil {
		t.Fatal("IndexDoc with empty id accepted")
	}
	if err := idx.Delete(context.Background(), ""); err == nil {
		t.Fatal("Delete with empty id accepted")
	}
}

func TestKNNQueryValidation(t *testing.T) {
	ok := KNNQuery{Field: "v", QueryVector: []float32{1}, K: 5, NumCandidates: 50}
	if err := ok.validate(); err != nil {
		t.Fatal(err)
	}
	for name, q := range map[string]KNNQuery{
		"no field":        {QueryVector: []float32{1}, K: 5},
		"no vector":       {Field: "v", K: 5},
		"k zero":          {Field: "v", QueryVector: []float32{1}},
		"candidates < k":  {Field: "v", QueryVector: []float32{1}, K: 5, NumCandidates: 3},
		"candidates huge": {Field: "v", QueryVector: []float32{1}, K: 5, NumCandidates: 20000},
	} {
		if q.validate() == nil {
			t.Errorf("%s accepted", name)
		}
	}
	idx := &Index[map[string]any]{name: "docs", client: &conn{}}
	if _, err := idx.HybridSearch(context.Background(), HybridSearchRequest{KNN: []KNNQuery{{Field: "v"}}}); err == nil || !strings.Contains(err.Error(), "knn[0]") {
		t.Fatalf("HybridSearch must reject an invalid knn before any request: %v", err)
	}
}

func TestBasicAuthIsSent(t *testing.T) {
	var user, pass string
	var ok bool
	rt := rtFunc(func(r *http.Request) (*http.Response, error) {
		user, pass, ok = r.BasicAuth()
		h := http.Header{"X-Elastic-Product": []string{"Elasticsearch"}, "Content-Type": []string{"application/json"}}
		return &http.Response{StatusCode: http.StatusOK, Header: h, Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
	})
	c, err := NewClientWithTransport(context.Background(), Config{Addresses: []string{"https://es.example:9200"}, Username: "elastic", Password: "s3cret"}, rt)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !ok || user != "elastic" || pass != "s3cret" {
		t.Fatalf("basic auth = %v %q %q", ok, user, pass)
	}
}
