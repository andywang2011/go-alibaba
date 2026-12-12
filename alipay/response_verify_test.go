package alipay

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Known-answer sample for S-002. The response node keeps gateway formatting
// (unsorted keys, a space after a comma) and was signed OUTSIDE this code with
// openssl over exactly these node bytes:
//
//	openssl dgst -sha256 -sign alipay_test_priv.pem node.txt | base64
//
// using a throwaway test key; only its public half is embedded. This is NOT a
// response from the real Alipay platform.
const (
	katPublicKeyPEM = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEArbeQuxZA1PhqV7/GmyTx
uTKFFFZRj71sdTNQvkmCYwByR1CzsCyX7QQqAmQ4ZtVrDnd+6ifO1KLS3ayApp4E
e8+32hkBIWd7wvMoERAWxL8M4rAd2nT8aYhGHWTE6wYg4op1rpP9Xgz45NlyqcpW
QAqQaJBkoG1rx6rZv/9mFhsSmFeAbgRjFK2zxnL0lDNylslwwL/JWQvfhUj5BZJR
eg1HqFuQUJuSpdoTXJts07bFh/wmdVKbGd0y0CcWjvPjIOanc6QRaYKLiqB5RxmI
ezSCg2CnQ2V/dMpE0F1BsElT5dhhsBB+NWSQ7K63DKQx67/IC5D6Z5Hyu7ptIIOD
pQIDAQAB
-----END PUBLIC KEY-----`
	katNode      = `{"code":"10000","msg":"Success","user_id":"2088102150477652", "access_token":"publicpbB4b2f0e7d1c34a8fa9e5b0c3d2e1f6a7","expires_in":3600,"refresh_token":"publicpbR9c8d7e6f5a4b3c2d1e0f9a8b7c6d5e4","re_expires_in":2592000}`
	katSign      = "igQVcAWw0kuD1W8ooi6PFwUzgjIQr0bXnM7emPGykvgv/Nax9lwCorWJye3Q+zamfFpnZNo8NJNYrM9iUv5rTof2OKQv7f5ybZKHkWezAZD2JhLBvOk1W42PEAwF6KTCJrhUb8xqTs8LOXP4ZIHodCQzR3c3tO/iXrg3ujqz9geCe8gD7n1XupF00vErcVnBxnsvSGLnc2/cZgpLt1LQPyYnv615wn1q+saJDsRT6EMNHjL8fILt2/m2WwTlOAu6sYVlpYHJIiYL3bIWI9xoykDRVp24vbBbhl7Hf9CrwVxAGMpQphIZnezUB/6s5XVSNsJwZqC0CNCuLvEwI0aIAQ=="
	katErrorNode = `{"code":"40004","msg":"Business Failed","sub_code":"isv.code-invalid","sub_msg":"` + "\u6388\u6743\u7801code\u65e0\u6548" + `"}`
	katErrorSign = "aynmIArCbiLhE20qirt10CTUJ7C+fUQyUmwx3UcIoeNMcX5uvY7oMcgxV3W5pRlC9FJM5eRULpbSxqnjNSKUjaIJNwTghkbR/oPJtW5v3gGZD9sD9wnUWy9XIqgEh+uMddsQ4LPQA3U4b9tVA+uMbqX/ei8sF0w11GG0FhmMgPtXu6MDZh17HkCis9LCRpD6LRwK8H11snYX4XnTuZeIswszKPjgdtnTR4GMiSvYRtwX8l5SLGSTfLQgyod5/rVY68G4oM/EmcFZyO2r6ALbEx6fa3CR/E2VQdIQS4+8/5a0KA1nPSmxL5MdBtxYiGtmYd8ZioOJbkzi4r9Sfpk9Jw=="
)

func katBody(node, sign string) string {
	return `{"alipay_system_oauth_token_response":` + node + `,"sign":"` + sign + `"}`
}

// stubGateway is a local stand-in for the Alipay gateway returning body.
func stubGateway(t *testing.T, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json;charset=utf-8")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// katClient uses the fixed test public key and the library defaults for
// verification (no AllowUnsignedResponse, VerifySign left at its zero value).
func katClient(t *testing.T, body string) API {
	t.Helper()
	base := testConfig()
	cfg := Config{
		AppID:      base.AppID,
		PrivateKey: base.PrivateKey,
		PublicKey:  stripPEM(katPublicKeyPEM),
		Gateway:    stubGateway(t, body),
	}
	cfg.RetryConfig.MaxAttempts = 1
	api, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

// S-002 ②: the signature covers the raw response node, not a re-encoded object.
func TestVerify_knownAnswerRawNode(t *testing.T) {
	api := katClient(t, katBody(katNode, katSign))
	out, err := api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"})
	if err != nil {
		t.Fatalf("valid signed sample rejected: %v", err)
	}
	if out.AlipaySystemOauthToken.UserId != "2088102150477652" {
		t.Fatalf("user_id=%q", out.AlipaySystemOauthToken.UserId)
	}
}

func TestVerify_tamperedNodeRejected(t *testing.T) {
	tampered := strings.Replace(katNode, "2088102150477652", "2088102150477653", 1)
	api := katClient(t, katBody(tampered, katSign))
	if _, err := api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"}); err == nil {
		t.Fatal("tampered response accepted")
	}
}

// S-002 ①: a zero-value Config (VerifySign false) must still verify.
func TestVerify_zeroConfigVerifies(t *testing.T) {
	api := katClient(t, `{"alipay_system_oauth_token_response":{"code":"10000","user_id":"2088000000000001","access_token":"x"}}`)
	_, err := api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"})
	if !errors.Is(err, ErrMissingSign) {
		t.Fatalf("unsigned response with default config: want ErrMissingSign, got %v", err)
	}
}

func TestVerify_allowUnsignedIsExplicit(t *testing.T) {
	base := testConfig()
	cfg := Config{AppID: base.AppID, PrivateKey: base.PrivateKey, PublicKey: base.PublicKey,
		Gateway:               stubGateway(t, `{"alipay_system_oauth_token_response":{"code":"10000","user_id":"u","access_token":"x"}}`),
		AllowUnsignedResponse: true}
	api, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"}); err != nil {
		t.Fatalf("AllowUnsignedResponse: %v", err)
	}
}

// signNode signs node bytes with the shared test key using crypto/rsa directly.
func signNode(t *testing.T, _ string) func(string) string {
	t.Helper()
	base := testConfig()
	priv, err := ParsePKCS1PrivateKey(FormatPrivateKey(base.PrivateKey))
	if err != nil {
		t.Fatal(err)
	}
	sign := func(n string) string {
		h := sha256.Sum256([]byte(n))
		s, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, h[:])
		if err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(s)
	}
	return sign
}

func clientFor(t *testing.T, body string) API {
	t.Helper()
	base := testConfig()
	cfg := Config{AppID: base.AppID, PrivateKey: base.PrivateKey, PublicKey: base.PublicKey, Gateway: stubGateway(t, body)}
	cfg.RetryConfig.MaxAttempts = 1
	api, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

// S-002 ③: "error_response" inside a value of a valid success response is data,
// not a top-level error_response key.
func TestVerify_errorResponseSubstringIsNotAKey(t *testing.T) {
	sign := signNode(t, "")
	node := `{"code":"10000","msg":"Success","user_id":"u1","access_token":"x","nick":"error_response"}`
	api := clientFor(t, katBody(node, sign(node)))
	if _, err := api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"}); err != nil {
		t.Fatalf("valid response containing the text error_response rejected: %v", err)
	}
}

// An error_response is verified before it is parsed: a forged one (bad sign)
// must not come back as a business error with attacker-chosen codes.
func TestVerify_forgedErrorResponseRejected(t *testing.T) {
	body := `{"error_response":{"code":"40004","msg":"Business Failed","sub_code":"ACQ.TRADE_HAS_SUCCESS"},"sign":"` + katSign + `"}`
	api := katClient(t, body)
	_, err := api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"})
	if err == nil {
		t.Fatal("want error")
	}
	if ae, ok := IsAlipayError(err); ok && ae.Verified {
		t.Fatalf("forged error_response reported as verified business error: %v", ae)
	}
	if _, ok := IsAlipayError(err); ok {
		t.Fatalf("forged error_response parsed instead of failing verification: %v", err)
	}
}

func TestVerify_signedErrorResponse(t *testing.T) {
	body := `{"error_response":` + katErrorNode + `,"sign":"` + katErrorSign + `"}`
	api := katClient(t, body)
	_, err := api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"})
	ae, ok := IsAlipayError(err)
	if !ok || ae.Code != "40004" || ae.SubCode != "isv.code-invalid" || !ae.Verified {
		t.Fatalf("signed error_response: err=%v", err)
	}
}

// Duplicate top-level keys (exact or case-folded, which encoding/json would
// match to the same struct field) are rejected.
func TestVerify_duplicateNodeRejected(t *testing.T) {
	sign := signNode(t, "")
	good := `{"code":"10000","user_id":"u1","access_token":"x"}`
	evil := `{"code":"10000","user_id":"attacker","access_token":"y"}`
	for _, body := range []string{
		`{"alipay_system_oauth_token_response":` + good + `,"sign":"` + sign(good) + `","alipay_system_oauth_token_response":` + evil + `}`,
		`{"alipay_system_oauth_token_response":` + good + `,"sign":"` + sign(good) + `","ALIPAY_SYSTEM_OAUTH_TOKEN_RESPONSE":` + evil + `}`,
	} {
		api := clientFor(t, body)
		out, err := api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"})
		if err == nil {
			t.Fatalf("duplicate node accepted, user_id=%q", out.AlipaySystemOauthToken.UserId)
		}
	}
}

// S-002 ④: an empty business code is a failure (except the OAuth token success
// shape, which Alipay returns without code).
func TestVerify_emptyCodeIsFailure(t *testing.T) {
	if err := bizErrFromBase(BaseResp{}); err == nil {
		t.Fatal("empty code treated as success")
	}
	if err := bizErrFromBase(BaseResp{Code: SuccessCode}); err != nil {
		t.Fatal(err)
	}
	sign := signNode(t, "")
	node := `{"msg":"","sub_code":""}`
	api := clientFor(t, `{"alipay_open_app_qrcode_create_response":`+node+`,"sign":"`+sign(node)+`"}`)
	if _, err := api.CreateQRCode(context.Background(), &CreateQrcodeReq{}); err == nil {
		t.Fatal("signed response without code accepted as success")
	}
}

// Same sample with the legacy VerifySign=true: before S-002 the library
// verified a re-encoded object (keys sorted, whitespace removed) and rejected
// this genuine signature.
func TestVerify_knownAnswerWithVerifySign(t *testing.T) {
	base := testConfig()
	cfg := Config{AppID: base.AppID, PrivateKey: base.PrivateKey, PublicKey: stripPEM(katPublicKeyPEM),
		Gateway: stubGateway(t, katBody(katNode, katSign)), VerifySign: true}
	cfg.RetryConfig.MaxAttempts = 1
	api, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"}); err != nil {
		t.Fatalf("valid signed sample rejected: %v", err)
	}
}

func TestParseResponseEnvelope_malformed(t *testing.T) {
	const n = "alipay_x_response"
	for _, body := range []string{
		`not-json`,
		`[]`,
		`{"sign":"x"}`,
		`{"alipay_x_response":{},"error_response":{}}`,
		`{"alipay_x_response":{}}{"alipay_x_response":{}}`,
		`{"alipay_x_response":{},"sign":1}`,
		`{"alipay_x_response":{},"Sign":"a","sign":"b"}`,
	} {
		if _, err := parseResponseEnvelope([]byte(body), n); !errors.Is(err, ErrMalformedResponse) {
			t.Errorf("%s: err=%v, want ErrMalformedResponse", body, err)
		}
	}
	env, err := parseResponseEnvelope([]byte(`{ "alipay_x_response" : {"b":1, "a":2} , "sign":"s"}`), n)
	if err != nil || string(env.node) != `{"b":1, "a":2}` || env.sign != "s" {
		t.Fatalf("env=%+v err=%v", env, err)
	}
}
