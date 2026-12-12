package signer

import (
	"crypto/hmac"
	"crypto/sha1" // #nosec G505 -- HMAC-SHA1 is mandated by Aliyun RPC signature version 1.0
	"encoding/base64"
	"errors"
	"net/url"
	"sort"
	"strings"
)

// PercentEncode encodes s the way Aliyun RPC signatures require (RFC 3986):
// unreserved characters stay, space becomes %20, "*" becomes %2A and "~" stays.
func PercentEncode(s string) string {
	encoded := url.QueryEscape(s)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	encoded = strings.ReplaceAll(encoded, "*", "%2A")
	encoded = strings.ReplaceAll(encoded, "%7E", "~")
	return encoded
}

// SignRPC returns the base64 HMAC-SHA1 signature for an Aliyun RPC-style
// request (signature version 1.0, used by SMS, STS, Green v1 and other
// classic APIs). method is the HTTP method, params holds every request
// parameter; a "Signature" entry is ignored. The caller sends the result as the
// Signature parameter. The AccessKey Secret is only used as the HMAC key.
//
// HMAC-SHA1 is dictated by the service; prefer SignACS3 where the API supports it.
func SignRPC(method string, params map[string]string, accessKeySecret string) (string, error) {
	if method == "" {
		return "", errors.New("signer: empty method")
	}
	if accessKeySecret == "" {
		return "", errors.New("signer: empty access key secret")
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "Signature" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var canonical strings.Builder
	for i, k := range keys {
		if i > 0 {
			canonical.WriteByte('&')
		}
		canonical.WriteString(PercentEncode(k))
		canonical.WriteByte('=')
		canonical.WriteString(PercentEncode(params[k]))
	}
	stringToSign := method + "&" + PercentEncode("/") + "&" + PercentEncode(canonical.String())
	mac := hmac.New(sha1.New, []byte(accessKeySecret+"&"))
	_, _ = mac.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil)), nil
}
