package alipay

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

// TestSandboxResponseVerification checks the signature rule against a response
// captured from the real sandbox. Run it before enabling Alipay:
//
//	ALIPAY_SANDBOX_RESPONSE_FILE=resp.json ALIPAY_SANDBOX_PUBLIC_KEY_FILE=alipay.pub \
//	  go test -run SandboxResponseVerification -v .
//
// resp.json is the untouched body of an alipay.system.oauth.token call (do not
// reformat it: the signature covers the raw bytes); alipay.pub is the sandbox
// Alipay public key. Both stay outside the repository.
func TestSandboxResponseVerification(t *testing.T) {
	respFile, keyFile := os.Getenv("ALIPAY_SANDBOX_RESPONSE_FILE"), os.Getenv("ALIPAY_SANDBOX_PUBLIC_KEY_FILE")
	if respFile == "" || keyFile == "" {
		t.Skip("no sandbox sample: set ALIPAY_SANDBOX_RESPONSE_FILE and ALIPAY_SANDBOX_PUBLIC_KEY_FILE")
	}
	body, err := os.ReadFile(respFile)
	if err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	base := testConfig()
	cfg := Config{
		AppID:      base.AppID,
		PrivateKey: base.PrivateKey,
		PublicKey:  stripPEM(strings.TrimSpace(string(key))),
		Gateway:    stubGateway(t, string(body)),
	}
	cfg.RetryConfig.MaxAttempts = 1
	api, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	_, err = api.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "sample"})
	// A signed business error is fine here: only the signature is under test.
	var apiErr *Error
	if err != nil && !errors.As(err, &apiErr) {
		t.Fatalf("sandbox response rejected: %v", err)
	}
}
