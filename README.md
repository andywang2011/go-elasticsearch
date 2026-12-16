# go-elasticsearch

Testable Elasticsearch client for Go with typed `Index[T]`, keyword search, and hybrid kNN + RRF retrieval.

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-elasticsearch.svg)](https://pkg.go.dev/github.com/andywang2011/go-elasticsearch)
[![test](https://github.com/andywang2011/go-elasticsearch/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-elasticsearch/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Install

```bash
go get github.com/andywang2011/go-elasticsearch@latest
```

Built on the official `github.com/elastic/go-elasticsearch/v9` client; targets Elasticsearch 9.x servers.

## Quick start

```go
client, err := libes.NewClient(context.Background(), libes.Config{
	Addresses: []string{"https://localhost:9200"},
	Username:  "elastic",
	Password:  "secret",
})
if err != nil {
	// handle
}

type Article struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

idx, err := libes.NewIndex[Article](client, "articles")
if err != nil {
	// handle (ErrUnsupportedClient)
}
result, err := idx.Search(context.Background(), libes.SearchRequest{
	Size: 20,
	Query: libes.BoolQuery(
		[]map[string]any{libes.MultiMatch("keyword", []string{"title^5"}, "and")},
		[]map[string]any{libes.Term("status", 1)},
		nil,
	),
})
_ = result
```

## Examples

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-elasticsearch#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).
