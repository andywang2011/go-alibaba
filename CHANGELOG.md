# Changelog

## [Unreleased]

## [0.1.0] - 2026-12-12

### Added

- First release of go-alibaba, the merge of two libraries that were published separately:
  - `alipay` — from `go-alipay` v0.4.0 (plus the `AlipayError` → `Error` rename listed there as unreleased).
  - `aliyun` — from `go-aliyun` v0.4.0.
  - `aliyun/signer` — from `go-aliyun/signer` v0.1.0, now a nested module `github.com/andywang2011/go-alibaba/aliyun/signer`.

### Migration

- Import `github.com/andywang2011/go-alibaba/alipay` instead of `github.com/andywang2011/go-alipay` and `github.com/andywang2011/go-alibaba/aliyun` instead of `github.com/andywang2011/go-aliyun`; package names are unchanged.
- `github.com/andywang2011/go-alipay`, `go-aliyun` and `go-aliyun/signer` are deprecated and receive no further changes.
