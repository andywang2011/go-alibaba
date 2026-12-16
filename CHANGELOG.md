# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.1] - 2026-12-16

### Documentation

- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.
- Added the missing English godoc on `alipay.Error.Error` and `aliyun.GreenError.Error`, so every exported identifier in this module is documented on pkg.go.dev.
- Added the Keep a Changelog preamble.

## [0.2.0] - 2026-12-14

### Security

- `alipay` and `aliyun` (Green) clients never follow redirects; a 307/308 used to resend the signed request to the host the response named.
- HTTP error text no longer includes the response body (Alipay business data, Green echoes of the reviewed content); `GreenError.RawBody` is empty for HTTP errors.
- `alipay.Config.Validate` requires `AesKey` to be base64 of a 16, 24 or 32 byte key.
- `aliyun.CheckText` / `CheckImage` validate their input client-side (`ErrInvalidInput`, `MaxTextBytes`, `MaxURLBytes`): empty or oversized text, and an image URL that is not absolute http(s).
- `aliyun/signer`: `SignACS3` refuses a request whose query string cannot be parsed instead of signing the raw text.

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
