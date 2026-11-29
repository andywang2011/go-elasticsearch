---
name: go-elasticsearch-dev
description: >-
  Modify, extend, or fix the go-elasticsearch library (CRUD, keyword search,
  hybrid bool+kNN+RRF, generic Index[T]). Use when the user asks to change it
  itself or a defect is found. Not for writing app-side search features or
  embedding pipelines (vectors stay caller-side).
---

# go-elasticsearch 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- 设计边界：**不内置 embedding/向量生成**；不引入第二个 go-*。
- `Client` 接口 + transport 注入是测试契约；泛型签名与 RRF 融合语义变更 = 破坏性 → CHANGELOG + major。
- 无 viper/env/Fatal/单例；TLS 优先；body 上限与超时必设。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`。
2. 实现 + 测试（注入 RoundTripper/httptest，覆盖 CRUD/检索/混合/错误映射）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] 未越界加 embedding 逻辑
- [ ] 泛型与融合语义变更已标破坏性
- [ ] CHANGELOG / example 已同步；已提醒打 tag
