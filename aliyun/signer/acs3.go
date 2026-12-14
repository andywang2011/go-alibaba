package signer

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// AlgorithmACS3 is the ACS3-HMAC-SHA256 algorithm identifier.
const AlgorithmACS3 = "ACS3-HMAC-SHA256"

// SignACS3 applies Aliyun ACS3-HMAC-SHA256 request signing to req.
// body is hashed for x-acs-content-sha256; the AccessKey Secret is never set as a header.
func SignACS3(req *http.Request, body []byte, accessKeyID, accessKeySecret string) error {
	return SignACS3WithClock(req, body, accessKeyID, accessKeySecret, time.Now)
}

// SignACS3WithClock is like SignACS3 but uses now for x-acs-date (tests).
func SignACS3WithClock(req *http.Request, body []byte, accessKeyID, accessKeySecret string, now func() time.Time) error {
	return signACS3(req, body, accessKeyID, accessKeySecret, now, randomNonce)
}

// signACS3 is SignACS3WithClock with an injectable nonce source (tests use a fixed nonce).
func signACS3(req *http.Request, body []byte, accessKeyID, accessKeySecret string, now func() time.Time, nonceFn func(int) (string, error)) error {
	if req == nil {
		return fmt.Errorf("signer: nil request")
	}
	if accessKeyID == "" || accessKeySecret == "" {
		return fmt.Errorf("signer: empty credentials")
	}
	for _, name := range []string{"x-acs-action", "x-acs-version"} {
		if req.Header.Get(name) == "" {
			return fmt.Errorf("signer: header %s must be set before signing", name)
		}
	}
	if now == nil {
		now = time.Now
	}

	payloadHash := sha256.Sum256(body)
	payloadHex := hex.EncodeToString(payloadHash[:])

	if _, err := url.ParseQuery(req.URL.RawQuery); err != nil {
		return fmt.Errorf("signer: malformed query string: %w", err) // never sign a query it cannot canonicalise
	}

	nonce, err := nonceFn(16)
	if err != nil {
		return err
	}
	date := now().UTC().Format("2006-01-02T15:04:05Z")

	host := req.URL.Host
	if host == "" && req.Host != "" {
		host = req.Host
	}

	req.Header.Set("Host", host)
	req.Header.Set("x-acs-date", date)
	req.Header.Set("x-acs-signature-nonce", nonce)
	req.Header.Set("x-acs-content-sha256", payloadHex)
	// The AccessKey ID travels in Credential only; x-acs-accesskey-id is not a
	// header of the ACS3 protocol. Never set x-acs-accesskey-secret.

	// Signed headers: host plus every x-acs-* header the caller set (x-acs-action,
	// x-acs-version, x-acs-security-token, ...). Callers must set action and version.
	signedHeaderNames := signedHeaderNamesOf(req.Header)
	signedHeaderNames = append([]string{"host"}, signedHeaderNames...)
	sort.Strings(signedHeaderNames)

	var canonHeaders strings.Builder
	for _, name := range signedHeaderNames {
		canonHeaders.WriteString(name)
		canonHeaders.WriteByte(':')
		canonHeaders.WriteString(strings.TrimSpace(headerValue(req.Header, name)))
		canonHeaders.WriteByte('\n')
	}
	signedHeaders := strings.Join(signedHeaderNames, ";")

	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI(req.URL),
		canonicalQuery(req.URL),
		canonHeaders.String(),
		signedHeaders,
		payloadHex,
	}, "\n")

	hashedRequest := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := AlgorithmACS3 + "\n" + hex.EncodeToString(hashedRequest[:])

	mac := hmac.New(sha256.New, []byte(accessKeySecret))
	_, _ = mac.Write([]byte(stringToSign))
	signature := hex.EncodeToString(mac.Sum(nil))

	req.Header.Set("Authorization", fmt.Sprintf(
		"%s Credential=%s,SignedHeaders=%s,Signature=%s",
		AlgorithmACS3, accessKeyID, signedHeaders, signature,
	))
	return nil
}

// signedHeaderNamesOf returns the lower-cased x-acs-* header names present on h,
// excluding x-acs-accesskey-secret, which must never be signed or sent.
func signedHeaderNamesOf(h http.Header) []string {
	seen := make(map[string]bool)
	var names []string
	for k := range h {
		n := strings.ToLower(k)
		if !strings.HasPrefix(n, "x-acs-") || n == "x-acs-accesskey-secret" || seen[n] {
			continue
		}
		seen[n] = true
		names = append(names, n)
	}
	return names
}

func headerValue(h http.Header, canonicalName string) string {
	for k, vals := range h {
		if strings.EqualFold(k, canonicalName) && len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}

func canonicalURI(u *url.URL) string {
	if u == nil || u.EscapedPath() == "" {
		return "/"
	}
	segs := strings.Split(u.EscapedPath(), "/")
	for i, seg := range segs {
		// Decode first so already-encoded input is not double-encoded.
		if d, err := url.PathUnescape(seg); err == nil {
			segs[i] = rfc3986Escape(d)
		}
	}
	return strings.Join(segs, "/")
}

// rfc3986Escape percent-encodes s per RFC 3986 as ACS3 requires: only A-Z a-z
// 0-9 - _ . ~ stay literal, space is %20 (never +), * is %2A.
func rfc3986Escape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func canonicalQuery(u *url.URL) string {
	if u == nil || u.RawQuery == "" {
		return ""
	}
	values, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return u.RawQuery
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		for j, v := range values[k] {
			if i > 0 || j > 0 {
				b.WriteByte('&')
			}
			b.WriteString(rfc3986Escape(k))
			b.WriteByte('=')
			b.WriteString(rfc3986Escape(v))
		}
	}
	return b.String()
}

func randomNonce(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("signer: nonce: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
