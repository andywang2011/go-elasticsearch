package elasticsearch_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	libes "github.com/andywang2011/go-elasticsearch"
)

func newS054Client(t *testing.T) (libes.Client, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var uris []string
	srv := fakeESServer(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		uris = append(uris, r.URL.RequestURI())
		mu.Unlock()
		_, _ = w.Write([]byte(`{"result":"created","hits":{"total":{"value":0},"hits":[]}}`))
	})
	t.Cleanup(srv.Close)
	cfg := libes.DefaultConfig()
	cfg.Addresses = []string{srv.URL}
	cfg.Retry.MaxAttempts = 1
	c, err := libes.NewClient(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), uris...)
	}
}

func TestS054_NewIndex_RejectsUnsafeNames(t *testing.T) {
	c, _ := newS054Client(t)
	bad := []string{"", "logs-*,.kibana", "logs-*", "a,b", "a/b", `a\b`, "a b", ".kibana", "..", "UPPER", "a?b", "a#b", "a%2Fb", "-logs", "_logs", "a..b", "logs.", strings.Repeat("a", 256)}
	for _, name := range bad {
		if _, err := libes.NewIndex[map[string]any](c, name); err == nil {
			t.Errorf("NewIndex(%q) accepted, want error", name)
		}
	}
	for _, name := range []string{"article", "logs-2026", "my_index-1", "logs-2026.01.01", "app.events"} {
		if _, err := libes.NewIndex[map[string]any](c, name); err != nil {
			t.Errorf("NewIndex(%q) rejected: %v", name, err)
		}
	}
}

func TestS054_DocID_TraversalIsRejected(t *testing.T) {
	c, uris := newS054Client(t)
	idx, err := libes.NewIndex[map[string]any](c, "logs")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, id := range []string{"x/../../_cat/indices", "..", "a/..", "a..b", "../x"} {
		if err := idx.IndexDoc(ctx, id, map[string]any{"a": 1}); err == nil {
			t.Errorf("IndexDoc id %q accepted", id)
		}
		if err := idx.Delete(ctx, id); err == nil {
			t.Errorf("Delete id %q accepted", id)
		}
	}
	for _, u := range uris() {
		t.Errorf("traversal request reached the server: %s", u)
	}
}

func TestS054_DocID_QueryAndFragmentAreEscaped(t *testing.T) {
	c, uris := newS054Client(t)
	idx, err := libes.NewIndex[map[string]any](c, "logs")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"1?pipeline=evil", "a#b"} {
		if err := idx.IndexDoc(context.Background(), id, map[string]any{"a": 1}); err != nil {
			t.Fatalf("id %q: %v", id, err)
		}
	}
	for _, raw := range uris() {
		u, err := url.ParseRequestURI(raw)
		if err != nil {
			t.Fatal(err)
		}
		if u.Query().Has("pipeline") || len(u.Query()) != 1 || u.Query().Get("refresh") != "false" {
			t.Errorf("id leaked into the query string: %s", raw)
		}
		if !strings.Contains(u.EscapedPath(), "%3F") && !strings.Contains(u.EscapedPath(), "%23") {
			t.Errorf("special character not escaped in path: %s", raw)
		}
	}
}

func TestS054_DocID_NormalIDsAreEscaped(t *testing.T) {
	c, uris := newS054Client(t)
	idx, err := libes.NewIndex[map[string]any](c, "logs")
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"user 1@example.com": "/logs/_doc/user%201@example.com?",
		"a/b":                "/logs/_doc/a%2Fb?",
		"plain-id_1":         "/logs/_doc/plain-id_1?",
	} {
		if err := idx.IndexDoc(context.Background(), id, map[string]any{"a": 1}); err != nil {
			t.Fatalf("id %q: %v", id, err)
		}
		got := uris()
		if last := got[len(got)-1]; !strings.HasPrefix(last, want) {
			t.Fatalf("id %q: uri = %q, want prefix %q", id, last, want)
		}
	}
}

func TestS054_Validate_BasicAuthRequiresHTTPS(t *testing.T) {
	cfg := libes.DefaultConfig()
	cfg.Addresses = []string{"http://127.0.0.1:9200"}
	cfg.Username, cfg.Password = "elastic", "secret"
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate accepted credentials over http")
	}
	if _, err := libes.NewClient(context.Background(), cfg); err == nil {
		t.Fatal("NewClient accepted credentials over http")
	}

	cfg.Username = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate accepted a password over http")
	}

	cfg = libes.DefaultConfig()
	cfg.Addresses = []string{"https://es-a:9200", "http://es-b:9200"}
	cfg.Username, cfg.Password = "elastic", "secret"
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate accepted a mixed https/http address list with credentials")
	}

	cfg.Addresses = []string{"https://es-a:9200", "https://es-b:9200"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("https with credentials rejected: %v", err)
	}

	cfg.Addresses = []string{"http://127.0.0.1:9200"}
	cfg.AllowInsecure = true
	if err := cfg.Validate(); err != nil {
		t.Fatalf("explicit AllowInsecure rejected: %v", err)
	}

	cfg = libes.DefaultConfig()
	cfg.Addresses = []string{"http://127.0.0.1:9200"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("http without credentials rejected: %v", err)
	}
}
