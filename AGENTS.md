# AGENTS.md

## 项目性质

quic-go 的微定制 fork（基线：上游 master `620d286`，v0.61.0），模块路径 `github.com/cxio/quic-wtls`。
唯一定制：TLS 后端由 `crypto/tls` 替换为 `github.com/cxio/wtls`（独立模块）。除 TLS 相关外保持与上游一致，以便后续同步。

## TLS 替换规则（改代码前必读）

- import 一律写 `tls "github.com/cxio/wtls"`，**必须带 `tls` 别名**，否则 goimports/gopls 会自动改回 `crypto/tls`。
- 例外：`net/http` 边界（`http.Request.TLS`、`http.Response.TLS`、`httptrace`）仍要求 `crypto/tls.ConnectionState`。唯一桥接点是 `http3/stdlib_tls.go` 的 `stdlibConnectionState`；`wtls.ConnectionState` 增删导出字段时需同步该函数（`http3/trace.go` 的测试也用标准库类型）。
- `go:linkname` 目标写 `github.com/cxio/wtls.*`，当前共 3 处：`internal/qtls/cipher_suite.go`、`internal/handshake/cipher_suite_fips140.go`、`internal/handshake/hkdf_test.go`。在 Go 1.27 下无需额外 ldflags 即可工作。
- 不提供 FIPS 模式（见 `FIPS140.md` 头部"注意"）。wtls 自身的行为问题应到 `github.com/cxio/wtls` 仓库修，不要在本仓库绕过。

## 常用命令

```sh
go build ./...                      # 构建
go test ./quicvarint/               # 单包测试；根目录 quic 包即 ./
go generate ./...                   # 重新生成 mock_*_test.go（mockgen 是 go.mod tool；
                                    #   build tag 为 gomock || generate，go generate 自动启用
                                    #   generate 标签；生成文件勿手改）
go tool gcassert ./...              # //gcassert:inline 断言检查
```

- 集成测试在 `integrationtests/`（self、versionnegotiation 等）；其中 `fips`、`gomodvendor` 是嵌套 go.mod 模块，改动后需一并 `go mod tidy`。
- demo：`go run example/main.go`（HTTP/3 服务器，证书来自 `internal/testdata`）。

## 同步上游

合并 quic-go 上游前，先读 `README.md` 的"同步上游备忘"——它是权威的 5 步差异清单（import 别名、linkname、net/http 边界、go.mod、文档），按清单重做即可，一般只需处理 TLS 相关冲突。

## 结构速览

- 根目录 = `quic` 包：`connection.go`、`server.go`、`client.go`、`interface.go`（公共 API）。
- 子包：`http3/`（含 `qlog/`）、`qlogwriter/`、`quicvarint/`、`internal/`（handshake、qtls、wire、ackhandler、congestion、protocol、qerr、utils 等）。
- `sys_conn*.go` 按平台分文件（darwin/linux/windows/bsd），改传输层时注意 build tags；测试同理（如 `quic_linux_test.go`）。
- 测试用 testify；接口 mock 一律由 mockgen 生成。
