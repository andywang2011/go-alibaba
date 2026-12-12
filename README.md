# go-alibaba

Go clients for Alibaba-group services, one module with a package per service:

- `alipay` — Alipay (Ant Group) OpenAPI client: OAuth, mini-program, certificates, local-life items, subscribe messages, QR codes. RSA2 only; responses are signature-verified by default.
- `aliyun` — Alibaba Cloud Green content-safety client (text and image checks).
- `aliyun/signer` — zero-dependency Alibaba Cloud request signing (ACS3-HMAC-SHA256 and RPC HMAC-SHA1), a nested module so other libraries can reuse it without pulling the clients.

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

Runnable examples are in `alipay/example_test.go` and `aliyun/example_test.go` and render on pkg.go.dev.

## License

MIT — see [LICENSE](LICENSE).
