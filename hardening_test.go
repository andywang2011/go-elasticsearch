package elasticsearch

import (
	"context"
	"crypto/tls"
	"net/http"
	"strings"
	"testing"
)

func TestMaskURLCredentialsHandlesUnparseableURL(t *testing.T) {
	for _, in := range []string{"https://elastic:p/a#ss@es.example:9200", "http://u:pa ss@h"} {
		out := maskURLCredentials(in)
		if strings.Contains(out, "p/a#ss") || strings.Contains(out, "pa ss") {
			t.Fatalf("password leaked: %q -> %q", in, out)
		}
	}
}

func TestDefaultTransportHardening(t *testing.T) {
	cfg := DefaultConfig()
	tr, ok := defaultBaseTransport(cfg).(*http.Transport)
	if !ok {
		t.Skip("not an *http.Transport")
	}
	if tr.TLSClientConfig == nil || tr.TLSClientConfig.MinVersion < tls.VersionTLS12 {
		t.Fatal("TLS 1.2 floor missing")
	}
	if tr.MaxIdleConnsPerHost < defaultMaxIdleConnsPerHost {
		t.Fatalf("MaxIdleConnsPerHost = %d", tr.MaxIdleConnsPerHost)
	}
}

func TestCloseIsIdempotentAndNilSafe(t *testing.T) {
	c, err := NewClient(context.Background(), Config{Addresses: []string{"https://es.example:9200"}})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := c.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	var nilConn *conn
	if err := nilConn.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestKNNLimitsAndOversizedDocument(t *testing.T) {
	k := KNNQuery{Field: "e", QueryVector: make([]float32, maxKNNDims+1), K: 1}
	if k.validate() == nil {
		t.Fatal("oversized vector accepted")
	}
	k = KNNQuery{Field: "e", QueryVector: []float32{1}, K: maxKNNCandidates + 1}
	if k.validate() == nil {
		t.Fatal("k above the Elasticsearch limit accepted")
	}
	c, _ := NewClient(context.Background(), Config{Addresses: []string{"https://es.example:9200"}})
	idx, _ := NewIndex[any](c, "docs")
	err := idx.IndexDoc(context.Background(), "1", map[string]string{"x": strings.Repeat("a", maxDocBytes)})
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("err = %v", err)
	}
}
