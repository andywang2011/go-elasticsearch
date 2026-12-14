package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
)

// IndexAPI defines typed index operations.
type IndexAPI[T any] interface {
	IndexDoc(ctx context.Context, id string, body any) error
	Delete(ctx context.Context, id string) error
	Search(ctx context.Context, req SearchRequest) (*PaginatedResult[T], error)
	HybridSearch(ctx context.Context, req HybridSearchRequest) (*PaginatedResult[T], error)
}

// Index is a generic typed index handle.
type Index[T any] struct {
	name   string
	client *conn
}

// NewIndex creates a typed index handle for the given client and index name.
// It returns ErrUnsupportedClient when client was not created by NewClient or
// NewClientWithTransport (including nil), instead of yielding a broken handle.
func NewIndex[T any](client Client, indexName string) (IndexAPI[T], error) {
	c, ok := client.(*conn)
	if !ok || c == nil {
		return nil, ErrUnsupportedClient
	}
	if err := validateIndexName(indexName); err != nil {
		return nil, err
	}
	return &Index[T]{name: indexName, client: c}, nil
}

// maxIndexNameLen is Elasticsearch's own limit for index names.
const maxIndexNameLen = 255

var errInvalidIndexName = errors.New("elasticsearch: invalid index name")

// validateIndexName allows lowercase letters, digits, '-', '_' and '.', starting with a letter or
// digit. A dot may only separate other characters (dated names such as logs-2026.01.01), so system
// indices (.kibana) and ".." stay out. Wildcards, comma lists, path separators and spaces are
// rejected, so a name can never address more than one index.
func validateIndexName(name string) error {
	if name == "" || len(name) > maxIndexNameLen {
		return fmt.Errorf("%w: length must be 1-%d", errInvalidIndexName, maxIndexNameLen)
	}
	if strings.Contains(name, "..") || strings.HasSuffix(name, ".") {
		return fmt.Errorf("%w: dots may only separate other characters", errInvalidIndexName)
	}
	for i := 0; i < len(name); i++ {
		ch := name[i]
		switch {
		case ch >= 'a' && ch <= 'z', ch >= '0' && ch <= '9':
		case (ch == '-' || ch == '_' || ch == '.') && i > 0:
		default:
			return fmt.Errorf("%w: only lowercase letters, digits, '-', '_' and '.' are allowed (the first character is a letter or digit)", errInvalidIndexName)
		}
	}
	return nil
}

// maxDocBytes bounds one indexed document (Elasticsearch rejects bodies above 100 MB anyway).
const maxDocBytes = 32 << 20

var errDocTooLarge = errors.New("elasticsearch: document too large")

var errInvalidDocID = errors.New("elasticsearch: invalid document id")

// escapeDocID path-escapes a document id so it cannot add path segments, query parameters or
// fragments, and rejects ids that still contain a dot-dot sequence.
func escapeDocID(id string) (string, error) {
	escaped := url.PathEscape(id)
	if strings.Contains(escaped, "..") || strings.ContainsAny(escaped, "/?#") {
		return "", fmt.Errorf("%w: contains a path traversal sequence", errInvalidDocID)
	}
	return escaped, nil
}

// IndexDoc indexes or updates a document by ID.
func (i *Index[T]) IndexDoc(ctx context.Context, id string, body any) error {
	if i.client == nil {
		return fmt.Errorf("elasticsearch: client is not initialized")
	}
	if id == "" {
		return fmt.Errorf("%w: id is required", errInvalidDocID)
	}
	docID, err := escapeDocID(id)
	if err != nil {
		return err
	}
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("elasticsearch: marshal document: %w", err)
	}
	if len(data) > maxDocBytes {
		return fmt.Errorf("%w: %d bytes", errDocTooLarge, len(data))
	}
	req := esapi.IndexRequest{
		Index:      i.name,
		DocumentID: docID,
		Body:       bytes.NewReader(data),
		Refresh:    i.client.refresh(),
	}
	resp, err := req.Do(ctx, i.client.client)
	if err != nil {
		return fmt.Errorf("elasticsearch: index: %w", err)
	}
	defer resp.Body.Close()
	if resp.IsError() {
		return fmt.Errorf("elasticsearch: index error: %s: %s", resp.Status(), readErrorBody(resp.Body))
	}
	return nil
}

// Delete removes a document by ID.
func (i *Index[T]) Delete(ctx context.Context, id string) error {
	if i.client == nil {
		return fmt.Errorf("elasticsearch: client is not initialized")
	}
	if id == "" {
		return fmt.Errorf("%w: id is required", errInvalidDocID)
	}
	docID, err := escapeDocID(id)
	if err != nil {
		return err
	}
	req := esapi.DeleteRequest{
		Index:      i.name,
		DocumentID: docID,
		Refresh:    i.client.refresh(),
	}
	resp, err := req.Do(ctx, i.client.client)
	if err != nil {
		return fmt.Errorf("elasticsearch: delete: %w", err)
	}
	defer resp.Body.Close()
	if resp.IsError() && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("elasticsearch: delete error: %s: %s", resp.Status(), readErrorBody(resp.Body))
	}
	return nil
}

// Search runs a keyword search.
func (i *Index[T]) Search(ctx context.Context, req SearchRequest) (*PaginatedResult[T], error) {
	body, err := buildSearchBody(req.Size, map[string]any{
		"query": req.Query,
		"sort":  req.Sort,
	}, req.SearchAfter, req.Source)
	if err != nil {
		return nil, err
	}
	return i.searchBody(ctx, body)
}

// HybridSearch runs keyword + kNN with optional RRF fusion.
func (i *Index[T]) HybridSearch(ctx context.Context, req HybridSearchRequest) (*PaginatedResult[T], error) {
	for n, k := range req.KNN {
		if err := k.validate(); err != nil {
			return nil, fmt.Errorf("elasticsearch: knn[%d]: %w", n, err)
		}
	}
	payload := map[string]any{}
	if req.Query != nil {
		payload["query"] = req.Query
	}
	if len(req.KNN) > 0 {
		payload["knn"] = req.KNN
	}
	if req.Rank != nil {
		payload["rank"] = map[string]any{"rrf": req.Rank}
	}
	body, err := buildSearchBody(req.Size, payload, req.SearchAfter, req.Source)
	if err != nil {
		return nil, err
	}
	return i.searchBody(ctx, body)
}

// maxSearchSize caps one page; page further with SearchAfter.
const maxSearchSize = 1000

func buildSearchBody(size int, fields map[string]any, searchAfter []any, source []string) ([]byte, error) {
	if size <= 0 {
		size = 20
	}
	size = min(size, maxSearchSize)
	body := map[string]any{"size": size}
	for k, v := range fields {
		if v == nil {
			continue
		}
		if rv := reflect.ValueOf(v); (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Map || rv.Kind() == reflect.Pointer) && rv.IsNil() {
			continue
		}
		switch val := v.(type) {
		case []KNNQuery:
			if len(val) == 0 {
				continue
			}
			body[k] = val
		default:
			body[k] = v
		}
	}
	if len(searchAfter) > 0 {
		body["search_after"] = searchAfter
	}
	if len(source) > 0 {
		body["_source"] = source
	}
	return json.Marshal(body)
}

func (i *Index[T]) searchBody(ctx context.Context, body []byte) (*PaginatedResult[T], error) {
	if i.client == nil {
		return nil, fmt.Errorf("elasticsearch: client is not initialized")
	}
	esReq := esapi.SearchRequest{
		Index: []string{i.name},
		Body:  bytes.NewReader(body),
	}
	resp, err := esReq.Do(ctx, i.client.client)
	if err != nil {
		return nil, fmt.Errorf("elasticsearch: search: %w", err)
	}
	defer resp.Body.Close()
	if resp.IsError() {
		return nil, fmt.Errorf("elasticsearch: search error: %s", readErrorBody(resp.Body))
	}
	raw, err := readLimited(resp.Body, maxResponseBytes)
	if err != nil {
		return nil, err
	}
	var result Result[T]
	if err = json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("elasticsearch: decode search response: %w", err)
	}
	return paginate(result)
}

func paginate[T any](result Result[T]) (*PaginatedResult[T], error) {
	sourceList := make([]T, len(result.Hits.Hits))
	var nextSort []types.FieldValue
	for k, hit := range result.Hits.Hits {
		sourceList[k] = hit.Source
		if k == len(result.Hits.Hits)-1 {
			nextSort = hit.Sort
		}
	}
	total := 0
	if result.Hits.Total.Value > 0 {
		total = result.Hits.Total.Value
	}
	return &PaginatedResult[T]{
		Total:         total,
		TotalRelation: result.Hits.Total.Relation,
		List:          sourceList,
		Next:          nextSort,
	}, nil
}
