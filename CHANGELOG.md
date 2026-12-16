# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.6.1] - 2026-12-16

### Documentation

- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.

## [0.6.0] - 2026-12-15

### Changed

- **Breaking (server compatibility):** the official client moves from `github.com/elastic/go-elasticsearch/v8` v8.19.7 to `/v9` v9.6.0. The library API is unchanged, but the client now targets Elasticsearch 9.x; Elastic does not guarantee it against 8.x servers. `Next` / `Sort` cursors are now `[]types.FieldValue` from the v9 `typedapi/types` package.
- The client is built with the v9 options API (`elasticsearch.New` + `WithTransportOptions`) instead of the deprecated `Config`/`NewClient`; `elastic-transport-go/v8` becomes a direct dependency. Auth and retry behaviour unchanged (added a basic-auth test).
- Indirect OpenTelemetry dependencies v1.47.0 → v1.48.0 (pulled by the official client; no API change).

## [0.5.0] - 2026-12-14

### Changed (breaking)

- `Client` gains `Close(ctx)` (releases idle connections, idempotent); custom implementations and mocks must add it.

### Security

- `Config.String` / `%#v` / `slog` mask the credentials of an address `url.Parse` rejects (a password holding `/` or `#`); before, such an address was printed unchanged.
- Requests documents above 32 MiB, kNN vectors above 4096 dimensions and `k` above 10000 are refused client-side.
- The default transport sets a TLS 1.2 floor explicitly.

### Fixed

- Retryable HTTP statuses are a typed error (`errors.As`) instead of a parsed message prefix, so an error whose text merely looks like a status is not retried.
- `MaxIdleConnsPerHost` defaults to 32 (was the stdlib 2).
- Operation errors are wrapped with the operation (`elasticsearch: search: ...`); `Ping(nil)` no longer panics.

### Added

- `Config.APIKey` (ES Cloud, Serverless and hardened clusters) and `Config.CACert` (a private CA for the default transport, with a TLS 1.2 floor). Until now a cluster with a private CA or API-key-only access could only be reached by building a transport by hand. `APIKey` together with `Username`/`Password` is an error, and an API key needs https like any credential.

### Security

- `Config.LogValue` (`slog.LogValuer`): the JSON handler no longer prints the password, the API key or credentials inside an address; before, only `fmt` verbs were masked.
- Addresses must start with `http://` or `https://` and have a host; before, `es.example:9200` parsed as scheme `es.example` and passed the credential check.

### Fixed

- `IndexDoc` and `Delete` reject an empty id. An empty id turned an upsert into an auto-id `POST` and a delete into a request for the whole `_doc/` path.
- `HybridSearch` validates each `KNNQuery` before sending (field, vector, `k > 0`, `num_candidates >= k` and at most 10000), so a bad request fails fast with the index of the offending entry. **Behaviour change** (the server used to answer with a 400).

### Internal

- `config_redact.go` merged into `config.go`.

## [0.4.1] - 2026-12-12

## [0.4.0] - 2026-12-12

### Security

- `Config` implements `String` / `GoString`; `Password` and credentials embedded in `Addresses` URLs are masked.

### Removed

- `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md` and the nested `examples/` modules (they used `replace => ../..` and a placeholder `v0.0.0`); the scenarios now live in compile-checked `Example*` functions.

### Changed

- `go` directive raised to 1.27.5.
- Tests renamed from opaque ids (`s054_`, `p1_`) to descriptive names; added `ExampleIndex_HybridSearch`.

### Changed

- The `go` directive is now 1.27.5 (fixes GO-2026-7038 and GO-2026-7052 in the standard library).

## [0.3.0] - 2026-12-11

### Security

- Errors carry only the status and `error.type`, never the response body (SEC-010).
- **Breaking:** only GET/HEAD and `_search` / `_count` are retried; index, delete and bulk are sent once (REL-004).
- Search `size` is capped at 1000 and nil `sort` is omitted.
- S-054: `NewIndex` validates the index name (lowercase letters, digits, `-`, `_`, `.`; must start with a letter or
  digit; max 255 bytes) and returns an error for wildcards, comma lists, `/`, `\`, spaces, a leading or trailing
  `.` and `..` (**behavior change**). Dated names such as `logs-2026.01.01` are accepted.
- S-054: `IndexDoc` and `Delete` path-escape the document id and reject ids containing `..`; `?`, `#` and `/`
  can no longer add query parameters or path segments.
- S-054: `Config.Validate` fails when credentials (`Username`, `Password` or user info in an address) are used
  with a non-https address. New `Config.AllowInsecure` opts in to plain http (**behavior change**).

## [0.2.2] - 2026-11-30

### Added

- `Config.MaxIdleConnsPerHost` applied on the cloned default `http.Transport` when > 0.

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).

### Changed

- **Breaking:** `NewClient` and `NewClientWithTransport` take a `context.Context` first.
- **Breaking:** `NewIndex` returns `(IndexAPI[T], error)` and fails with `ErrUnsupportedClient` instead of returning a broken handle.
- `Config.Timeout` is now enforced on every HTTP attempt (and the default transport dial/TLS handshake).
- `hits.total` is parsed as `{value, relation}` (bare numbers accepted); `PaginatedResult.TotalRelation` added.
- Response bodies are read through `io.LimitReader` and read errors are surfaced.
- `net.Error.Temporary()` is no longer consulted for retries.
- Retry helper uses `time.NewTimer` + `Stop`, `math/rand/v2`, and honours ctx.

## [0.1.0] - 2026-11-07

### Added

- `NewClient` and `NewClientWithTransport` with HTTP retry
- Generic `Index[T]` for index, delete, keyword search, and hybrid search (bool + kNN + RRF)
- Query helpers (`BoolQuery`, `MultiMatch`, `Term`, `DefaultRRF`)
- English README, examples, and package documentation
