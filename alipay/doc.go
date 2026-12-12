// Package alipay is a testable Alipay OpenAPI client for mini-programs.
//
// Design constraints:
//   - Configuration via Config (no global singletons).
//   - Config via Config struct (no viper; map keys in the application).
//   - HTTP calls use a shared client with configurable timeout and retry.
//   - Injectable httpDo hook for unit tests (httptest.Server).
//
// Response signatures: every synchronous gateway response is verified before
// it is parsed, over the raw bytes of its response node ("<method>_response",
// or a top-level "error_response"), as Alipay signs it. A zero Config
// verifies; Config.AllowUnsignedResponse is the only way to accept unsigned
// responses (a present sign is still checked). Config.VerifySign is ignored.
// A business response without code is a failure (ErrMissingBizCode), except
// the alipay.system.oauth.token success shape, which has no code.
//
// Production: construct one API client per process and reuse it.
package alipay
