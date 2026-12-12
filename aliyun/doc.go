// Package aliyun provides a testable client for Alibaba Cloud Green content moderation.
//
// Design constraints:
//   - Config injection via Config struct (no viper; map keys in the application).
//   - ACS HMAC-SHA1 request signing for JSON POST to the Green endpoint.
//   - CheckText and CheckImage for antispam scanning.
//
// The nested module github.com/andywang2011/go-alibaba/aliyun/signer provides ACS3-HMAC-SHA256
// and RPC-style HMAC-SHA1 signing (stdlib only, no dependencies) for OpenAPI-style
// requests; Green remains on the ACS HMAC-SHA1 header signature implemented here.
//
// This package is not related to Ant Group Alipay (see go-alipay).
package aliyun
