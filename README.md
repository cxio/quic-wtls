# quic-wtls

支持工作量认证（[wTLS](https://github.com/cxio/wtls)）的 QUIC 微定制库，基于 [quic-go](https://github.com/quic-go/quic-go) Fork，仅将源码中对 `crypto/tls` 标准库硬编码的引用替换为 `github.com/cxio/wtls`。

当前状态：已导入上游 `master` [`620d286`](https://github.com/quic-go/quic-go/commit/620d2865dfbc745907e1b0e8525ac1465cf20381)（2026-08-29，最新发行版为 v0.61.0）作为干净基线。模块路径改为 `github.com/cxio/quic-wtls`，源码中的 `crypto/tls` 引用已替换为 `github.com/cxio/wtls`。


## 附：同步上游备忘

下次合入 [quic-go](https://github.com/quic-go/quic-go) 后，按下列差异重做一遍即可。模块路径 `github.com/quic-go/quic-go` → `github.com/cxio/quic-wtls` 已在基线完成，一般只需处理 TLS 相关冲突。

1. **import**：所有 `"crypto/tls"` 改为 `tls "github.com/cxio/wtls"`（必须带 `tls` 别名，否则 `goimports` 会改回标准库）。
2. **`go:linkname`**：目标从 `crypto/tls.*` 改为 `github.com/cxio/wtls.*`。当前出现在：
   - `internal/qtls/cipher_suite.go`：`cipherSuitesTLS13`、`defaultCipherSuitesTLS13`、`defaultCipherSuitesTLS13NoAES`
   - `internal/handshake/cipher_suite_fips140.go`：`aeadAESGCMTLS13`
   - `internal/handshake/hkdf_test.go`：`cipherSuitesTLS13`、`(*cipherSuiteTLS13).nextTrafficSecret`
3. **`net/http` 边界**：`http.Request.TLS`、`http.Response.TLS`、`httptrace.TLSHandshakeDone` 仍要求 `crypto/tls.ConnectionState`。保留 `http3/stdlib_tls.go` 的 `stdlibConnectionState` 拷贝；若上游 `ConnectionState` 增删导出字段，同步更新该函数。`http_trace_test.go` 的 trace 回调也继续用标准库类型。
4. **go.mod**：保持 `github.com/cxio/wtls` 依赖，Go 版本不低于 wtls 要求（当前 `v0.2.0` / `go 1.27.0`）。嵌套模块 `integrationtests/fips`、`integrationtests/gomodvendor` 一并 tidy。
5. **注释 / 文档**：描述“当前 TLS 后端”的文句改为 `github.com/cxio/wtls`；说明算法源自标准库的历史注释可保留。
6. `FIPS140.md` 文档无需同步改包名，若新版有变化，沿用头部**注意：**项说明插入新版即可。
