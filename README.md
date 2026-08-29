# quic-wtls

支持工作量认证（[wTLS](https://github.com/cxio/wtls)）的 QUIC 微定制库，基于 [quic-go](https://github.com/quic-go/quic-go) Fork，仅将源码中对 `crypto/tls` 标准库硬编码的引用替换为 `github.com/cxio/wtls`。

当前状态：已导入上游 `master` [`620d286`](https://github.com/quic-go/quic-go/commit/620d2865dfbc745907e1b0e8525ac1465cf20381)（2026-08-29，最新发行版为 v0.61.0）作为干净基线。模块路径改为 `github.com/cxio/quic-wtls`，`crypto/tls` 引用尚未替换。
