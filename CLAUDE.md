# go-alibaba AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 根 module `github.com/andywang2011/go-alibaba`：阿里系服务客户端，一个服务一个子包。由 go-alipay + go-aliyun 合并而来。
  - `alipay/`：支付宝（Ant）OpenAPI（OAuth、证书、本地生活商品、订阅消息、发票抬头、二维码）。仅 RSA2，同步响应默认验签。
  - `aliyun/`：阿里云 Green 内容安全（文本 / 图片）。
  - 两个子包互相无关：支付宝与阿里云的 SDK、签名、文档不要混用。
- 嵌套 module `aliyun/signer/`（`github.com/andywang2011/go-alibaba/aliyun/signer`，零依赖）：`SignACS3`（ACS3-HMAC-SHA256）与 `SignRPC`（RPC 1.0 HMAC-SHA1）。go-notify（SMS）、go-kyc（实名）、go-upload（STS）复用它，**不要在其他库里再抄一份阿里云签名**。
- 依赖 **go-httplib**（出站 HTTP，间接 go-logging）；改 httplib 行为前先评估本库。
- 旧库 go-alipay / go-aliyun 已弃用，不再改动。

## Commands

```bash
go build ./... && go test -race ./...
(cd aliyun/signer && go test -race ./...)
go doc ./alipay
```

## 设计约束（各子包 doc.go 为事实源）

- 调用方注入 `Config`；无 viper / 不读环境变量 / 无 `Fatal` / 无全局单例。
- 密钥与 token 禁入日志/错误明文；`Config.String`/`GoString` 脱敏。
- `alipay`：仅 RSA2；响应先验签再解析，只有 `AllowUnsignedResponse` 能关闭；仅查询类 API 重试。
- 每进程构造一个 client 并复用。

## 改库规则

- 对外行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 打 tag：根 `vX.Y.Z`、签名 `aliyun/signer/vX.Y.Z`，由人做。
- 新增依赖前先问。

## 文档索引

各子包 `doc.go` · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
