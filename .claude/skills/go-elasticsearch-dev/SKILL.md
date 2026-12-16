---
name: go-elasticsearch-dev
description: >-
  Modify, extend, or fix the go-elasticsearch library (CRUD, keyword search,
  hybrid bool+kNN+RRF, generic Index[T]). Use when the user asks to change it
  itself or a defect is found. Not for writing app-side search features or
  embedding pipelines (vectors stay caller-side).
---

# Working on the go-elasticsearch library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- Design boundary: **no embedding or vector generation built in**, and never add a second go-* dependency.
- The `Client` interface plus transport injection is the testing contract. A change to a generic signature or to the RRF fusion semantics is breaking: CHANGELOG plus a major version.
- No viper, no environment reads, no Fatal, no singletons. TLS first. A body limit and a timeout are always set.
- Ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Read [doc.go](../../../doc.go) and `go doc .`.
2. Implement, with tests injecting a RoundTripper or using httptest, covering CRUD, search, hybrid search and error mapping.
3. Keep `doc.go`, `example_test.go` and `CHANGELOG.md` in step.
4. Run `go build ./... && go test ./...`.
5. Ask the maintainer to tag.

## Done checklist

- [ ] No embedding logic has crept past the boundary
- [ ] A change to a generic signature or the fusion semantics is marked breaking
- [ ] CHANGELOG and examples are in step, and a tag has been requested
