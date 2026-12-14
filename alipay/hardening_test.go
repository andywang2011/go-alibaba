package alipay

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// A redirect must not carry the signed form to another host.
func TestGatewayRedirectIsNotFollowed(t *testing.T) {
	var hit atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit.Store(true) }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	c := testClient(t)
	c.gateway = srv.URL
	_, err := c.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"})
	if err == nil {
		t.Fatal("a redirect response must be an error")
	}
	if hit.Load() {
		t.Fatal("the redirect target was contacted")
	}
}

// The error must not echo the response body: it can hold business data.
func TestHTTPStatusErrorOmitsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"mobile":"13800000000"}`))
	}))
	defer srv.Close()
	c := testClient(t)
	c.gateway = srv.URL
	c.retry = newRetryManager(RetryConfig{MaxAttempts: 1})
	_, err := c.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"})
	if err == nil || strings.Contains(err.Error(), "13800000000") {
		t.Fatalf("err = %v", err)
	}
}

func TestAesKeyIsValidated(t *testing.T) {
	cfg := testConfig()
	cfg.AesKey = "not-base64!!"
	if err := cfg.Validate(); err == nil {
		t.Fatal("bad aes key accepted")
	}
	cfg.AesKey = "c2hvcnQ=" // base64 of 5 bytes
	if err := cfg.Validate(); err == nil {
		t.Fatal("short aes key accepted")
	}
	cfg.AesKey = "MDEyMzQ1Njc4OWFiY2RlZg==" // 16 bytes
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}
