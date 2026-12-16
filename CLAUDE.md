# go-elasticsearch AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-elasticsearch`: document CRUD, keyword search, and hybrid search (bool + kNN + RRF).
- Depends on no other go-*; the API is generic (`Index[T]`). `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API overview (see doc.go / README for detail)

| Entry point | Notes |
|---|---|
| `NewClient(ctx, cfg) (Client, error)` / `NewClientWithTransport(ctx, cfg, rt)` | The second injects an `http.RoundTripper` for unit tests |
| `NewIndex[T any](client, indexName) (IndexAPI[T], error)` | Generic document operations |
| `query.go` | Keyword, kNN, and hybrid search (RRF fusion) |
| `limits.go` / `retry.go` | Body limits and retry |

Convention: **vectors are produced by the business side; the library has no embedding built in.** That is a design boundary — do not extend past it.

## Design constraints (doc.go is the source of truth)

- The caller injects `Config` (addresses, credentials, pool parameters). No viper, no environment reads, no `Fatal`, no singletons.
- `Client` is an interface (`client_iface.go`), and the HTTP transport is injectable, which is what makes httptest unit tests possible.
- Secure defaults: credentials — a username and password, or an `APIKey` — require https unless `AllowInsecure` is set. A private CA goes in `CACert`. The response body is bounded by `io.LimitReader`, a timeout is always set, and `String`, `GoString` and `LogValue` redact secrets.

## Rules for changing this library

- A breaking change to the public API, including a generic signature or the RRF fusion semantics, takes CHANGELOG plus a major version. A behaviour change goes in the CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- Tests: inject a transport to cover CRUD, search, hybrid search and error mapping. Never depend on a real Elasticsearch.
- The README has exactly four sections (Install / Quick start / Examples / License). The Quick start shows how an application actually calls the library and must contain no test scaffolding (no `httptest`, no fake server, no recorder); `example_test.go` carries the compiled proof, and the two no longer have to match word for word. Every exported identifier carries English godoc.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md)
