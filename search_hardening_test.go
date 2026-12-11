package elasticsearch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func hardeningServer(t *testing.T, status int, body string) (IndexAPI[map[string]any], func() []string) {
	t.Helper()
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 4096)
		n, _ := r.Body.Read(b)
		mu.Lock()
		if r.URL.Path != "/" {
			seen = append(seen, r.Method+" "+r.URL.Path+" "+string(b[:n]))
		}
		mu.Unlock()
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		if r.URL.Path != "/" {
			w.WriteHeader(status)
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	cfg := DefaultConfig()
	cfg.Addresses = []string{srv.URL}
	cfg.Retry = RetryConfig{MaxAttempts: 3, InitialDelay: time.Millisecond, MaxDelay: time.Millisecond, Multiplier: 1}
	c, err := NewClient(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := NewIndex[map[string]any](c, "logs")
	if err != nil {
		t.Fatal(err)
	}
	return idx, func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), seen...) }
}

// SEC-010: server error text (which echoes query values) stays out of errors.
func TestErrorsDoNotEchoServerBody(t *testing.T) {
	for _, status := range []int{400, 503} {
		idx, _ := hardeningServer(t, status, `{"error":{"type":"parsing_exception","reason":"email=secret@example.com"}}`)
		_, err := idx.Search(context.Background(), SearchRequest{})
		if err == nil || strings.Contains(err.Error(), "secret@example.com") || !strings.Contains(err.Error(), "parsing_exception") {
			t.Fatalf("status %d: %v", status, err)
		}
	}
}

// REL-004: writes are sent once; reads and searches may be retried.
func TestOnlyReadsAreRetried(t *testing.T) {
	idx, seen := hardeningServer(t, 503, `{}`)
	_ = idx.IndexDoc(context.Background(), "1", map[string]any{"a": 1})
	_ = idx.Delete(context.Background(), "1")
	if got := len(seen()); got != 2 {
		t.Fatalf("writes sent %d times: %v", got, seen())
	}
	_, _ = idx.Search(context.Background(), SearchRequest{})
	if got := len(seen()); got != 5 {
		t.Fatalf("search attempts = %d, want 3", got-2)
	}
}

// SEC-010: size is capped and a nil sort is omitted.
func TestSearchBodyBounds(t *testing.T) {
	idx, seen := hardeningServer(t, 200, `{"hits":{"total":{"value":0,"relation":"eq"},"hits":[]}}`)
	if _, err := idx.Search(context.Background(), SearchRequest{Size: 1000000}); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(seen(), "\n")
	if !strings.Contains(got, `"size":1000`) || strings.Contains(got, `1000000`) || strings.Contains(got, `"sort":null`) || strings.Contains(got, `"query":null`) {
		t.Fatalf("body: %s", got)
	}
}
