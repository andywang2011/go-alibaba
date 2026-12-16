# go-alibaba

Go clients for Alibaba-group services, one module with a package per service:
- `alipay` — Alipay (Ant Group) OpenAPI client: OAuth, mini-program, certificates, local-life items, subscribe messages, QR codes. RSA2 only; responses are signature-verified by default.
- `aliyun` — Alibaba Cloud Green content-safety client (text and image checks).
- `aliyun/signer` — zero-dependency Alibaba Cloud request signing (ACS3-HMAC-SHA256 and RPC HMAC-SHA1), a nested module so other libraries can reuse it without pulling the clients.

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-alibaba.svg)](https://pkg.go.dev/github.com/andywang2011/go-alibaba)
[![test](https://github.com/andywang2011/go-alibaba/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-alibaba/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Install

```bash
go get github.com/andywang2011/go-alibaba@latest
```

The signer is a separate module: `go get github.com/andywang2011/go-alibaba/aliyun/signer@latest`.

## Quick start

```go
import (
	"github.com/andywang2011/go-alibaba/alipay"
	"github.com/andywang2011/go-alibaba/aliyun"
)

pay, err := alipay.NewClient(alipay.Config{AppID: "...", PrivateKey: "...", PublicKey: "..."})
if err != nil {
	return err
}

green, err := aliyun.NewClient(aliyun.Config{Host: aliyun.DefaultGreenHost, AccessKeyID: "...", AccessKeySecret: "..."})
if err != nil {
	return err
}
```

Build one client per process and reuse it. Configuration is passed in by the caller; the library reads no environment variables and keeps no global state. Secrets are masked by `Config.String` and never written to logs or error text.

## Examples

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-alibaba#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).
