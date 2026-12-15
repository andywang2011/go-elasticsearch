# go-elasticsearch

Testable Elasticsearch client for Go with typed `Index[T]`, keyword search, and hybrid kNN + RRF retrieval.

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

Runnable, compile-checked examples live in the `example_test.go` files and render on pkg.go.dev: see `ExampleIndex_HybridSearch` and the other `Example*` functions. Examples that need a live server are compiled but not run.

## License

MIT — see [LICENSE](LICENSE).
