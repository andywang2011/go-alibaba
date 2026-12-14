# Changelog

## [Unreleased]

### Security

- `alipay`: `Config.Gateway` must be https (plain http only for a loopback host). The app id and a signature over business data travel on every request. **Behaviour change.**
- `alipay`: `NewClient` rejects RSA keys under 2048 bits (private or public), the floor Alipay requires for RSA2.
- `alipay`: `Config.LogValue`, so slog JSON handlers print the masked form; `config_redact.go` merged into `config.go`.
- `aliyun`: `Config.Host` must be https (loopback excepted). **Behaviour change.**
- `aliyun`: `Config` gained `String`, `GoString` and `LogValue`; before, `%+v` and slog printed `AccessKeySecret`.

### Fixed

- `aliyun`: a trailing slash on `Host` produced `//green/...` while the signature covered `/green/...`; it is trimmed.

## [0.1.0] - 2026-12-12

### Added

- First release of go-alibaba, the merge of two libraries that were published separately:
  - `alipay` — from `go-alipay` v0.4.0 (plus the `AlipayError` → `Error` rename listed there as unreleased).
  - `aliyun` — from `go-aliyun` v0.4.0.
  - `aliyun/signer` — from `go-aliyun/signer` v0.1.0, now a nested module `github.com/andywang2011/go-alibaba/aliyun/signer`.

### Migration

- Import `github.com/andywang2011/go-alibaba/alipay` instead of `github.com/andywang2011/go-alipay` and `github.com/andywang2011/go-alibaba/aliyun` instead of `github.com/andywang2011/go-aliyun`; package names are unchanged.
- `github.com/andywang2011/go-alipay`, `go-aliyun` and `go-aliyun/signer` are deprecated and receive no further changes.
