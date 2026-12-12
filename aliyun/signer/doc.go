// Package signer provides Aliyun request signing using the Go standard library
// only (no cloud SDK dependency): SignACS3 for ACS3-HMAC-SHA256 and SignRPC for the
// classic RPC signature version 1.0 (HMAC-SHA1, query parameter Signature).
//
// Design constraints:
//   - Pure functions / small Config; no viper, env reads, or package singletons.
//   - The AccessKey Secret is used only as the HMAC key and never placed on the wire.
//   - Set x-acs-action and x-acs-version on the request before signing, or
//     signing fails; every x-acs-* header present is signed.
//   - This is a separate Go module with its own version tags (signer/vX.Y.Z) so
//     importers do not pull go-httplib or go-logging.
package signer
