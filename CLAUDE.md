# go-elasticsearch AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-elasticsearch`：ES 文档 CRUD、关键字检索、混合检索（bool + kNN + RRF）。
- 不依赖其他 go-*；泛型 API（`Index[T]`）。版本以 `git tag` / CHANGELOG 为准。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `NewClient(ctx, cfg) (Client, error)` / `NewClientWithTransport(ctx, cfg, rt)` | 后者注入 `http.RoundTripper` 供单测 |
| `NewIndex[T any](client, indexName) (IndexAPI[T], error)` | 泛型文档操作 |
| `query.go` | 关键字 / kNN / 混合（RRF 融合） |
| `limits.go` / `retry.go` | body 上限、重试 |

约定：**向量由业务侧生成，库不内置 embedding**（设计边界，勿扩）。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`（地址/凭证/池参数）；无 viper / 不读环境变量 / 无 `Fatal` / 无单例。
- `Client` 为接口（client_iface.go）；HTTP transport 可注入 → httptest 单测。
- Secure defaults：带凭据（用户名/密码/`APIKey`）必须 https（除非 `AllowInsecure`）；私有 CA 用 `CACert`；响应体 `io.LimitReader` 上限；超时必设；`String`/`GoString`/`LogValue` 脱敏。

## 改库规则

- 公共 API（含泛型签名、RRF 融合语义）破坏性变更 → CHANGELOG + major；行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：注入 transport 覆盖 CRUD/检索/混合/错误映射；不依赖真实 ES。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
