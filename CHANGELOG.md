# Changelog


## [{ver}] - 2026-11-29

### Added

- AI agent scaffolding (CLAUDE.md, AGENTS.md, .claude skill, .agents, .cursor rule).

## [Unreleased]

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
