package elasticsearch_test

import (
	"context"
	"fmt"
	"time"

	libes "github.com/andywang2011/go-elasticsearch"
)

// Hybrid search (bool query + kNN + RRF). Needs a running Elasticsearch
// cluster, so it is compiled but not run.
func ExampleIndex_HybridSearch() {
	ctx := context.Background()
	client, err := libes.NewClient(ctx, libes.Config{
		Addresses: []string{"http://localhost:9200"},
		Timeout:   15 * time.Second,
	})
	if err != nil {
		fmt.Println("unavailable:", err)
		return
	}
	type Doc struct {
		Title string    `json:"title"`
		Emb   []float32 `json:"embedding"`
	}
	idx, err := libes.NewIndex[Doc](client, "articles")
	if err != nil {
		fmt.Println("bad index:", err)
		return
	}
	result, err := idx.HybridSearch(ctx, libes.HybridSearchRequest{
		Size: 10,
		Query: libes.BoolQuery(
			[]map[string]any{libes.MultiMatch("features", []string{"title"}, "and")},
			nil,
			nil,
		),
		KNN: []libes.KNNQuery{{
			Field:         "embedding",
			QueryVector:   make([]float32, 8),
			K:             5,
			NumCandidates: 50,
		}},
		Rank: libes.DefaultRRF(),
	})
	if err != nil {
		fmt.Println("search failed:", err)
		return
	}
	fmt.Printf("hybrid hits total=%d\n", result.Total)
}
