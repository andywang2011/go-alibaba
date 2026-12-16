---
name: go-alibaba-dev
description: >-
  Modify, extend, or fix the go-alibaba library (alipay: Alipay OpenAPI; aliyun:
  Alibaba Cloud Green content safety; aliyun/signer: request signing). Use when
  the user asks to change go-alibaba itself or a defect is found. Not for demo
  payment flows or app-side credential wiring.
---

# Working on the go-alibaba library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- `alipay` is RSA2 only. A change to signature-verification semantics is a change in security behaviour → CHANGELOG, then ask the maintainer to tag.
- No viper, no environment reads, no Fatal, no singletons. Keys and tokens never reach a log.
- HTTP goes through go-httplib. Tests inject httptest and never reach a real gateway.
- `alipay` and `aliyun` have nothing to do with each other: never mix their SDKs, signing or documentation.
- Ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Read the relevant subpackage's `doc.go` and `go doc ./alipay` (or `./aliyun`).
2. Implement, with httptest tests covering signature verification, retry, and error-code edges.
3. Keep `doc.go`, `example_test.go` and `CHANGELOG.md` in step.
4. Run `go build ./... && go test ./...`; if the signer changed, also test inside `aliyun/signer`.
5. Ask the maintainer to tag.

## Done checklist

- [ ] RSA with SHA-1 has not been reinstated and signature verification has not been weakened
- [ ] httptest covers the new API and its failure paths
- [ ] CHANGELOG and examples are in step, and a tag has been requested
