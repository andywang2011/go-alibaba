# go-alibaba AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in each subpackage's
> `doc.go` (this repository has no root package). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Root module `github.com/andywang2011/go-alibaba`: clients for Alibaba-family services, one subpackage per service. It is the merger of the former go-alipay and go-aliyun.
  - `alipay/`: the Alipay (Ant) OpenAPI — OAuth, certificates, local-life goods, subscription messages, invoice titles, QR codes. RSA2 only, and a synchronous response has its signature verified by default.
  - `aliyun/`: Alibaba Cloud Green content safety, for text and images.
  - The two subpackages have nothing to do with each other: never mix Alipay and Alibaba Cloud SDKs, signing or documentation.
- Nested module `aliyun/signer/` (`github.com/andywang2011/go-alibaba/aliyun/signer`, zero dependencies): `SignACS3` (ACS3-HMAC-SHA256) and `SignRPC` (RPC 1.0 HMAC-SHA1). go-notify (SMS), go-kyc (real-name) and go-upload (STS) all reuse it — **never copy Alibaba Cloud signing into another library**.
- Depends on **go-httplib** for outbound HTTP, and indirectly on go-logging; assess this library before changing httplib's behaviour.
- The former go-alipay and go-aliyun libraries are deprecated and no longer changed.

## Commands

```bash
go build ./... && go test -race ./...
(cd aliyun/signer && go test -race ./...)
go doc ./alipay
```

## Design constraints (each subpackage's doc.go is the source of truth)

- The caller injects `Config`. No viper, no environment reads, no `Fatal`, no global singletons.
- Keys and tokens never reach a log or an error in clear text; `Config.String` and `GoString` redact them.
- `alipay`: RSA2 only. A response has its signature verified before it is parsed, and only `AllowUnsignedResponse` can turn that off. Only query APIs are retried.
- Construct one client per process and reuse it.

## Rules for changing this library

- A change in outward behaviour goes in the CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- Tagging, which the maintainer does: the root is `vX.Y.Z` and the signer is `aliyun/signer/vX.Y.Z`.
- Ask before adding a dependency.

## Document index

Each subpackage's `doc.go` · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · [CONTRIBUTING.md](CONTRIBUTING.md)
