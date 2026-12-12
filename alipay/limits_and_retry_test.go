package alipay

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// B85: a call that changes something is sent once.
func TestOnlyQueriesRetry(t *testing.T) {
	for name, want := range map[string]bool{
		"alipay.system.oauth.token": false, "alipay.open.app.qrcode.create": false,
		"alipay.open.app.localitem.query": true, "alipay.marketing.certificate.user.batchquery": true,
		"alipay.ebpp.invoice.title.dynamic.get": true,
	} {
		if got := retrySafeAPI(name); got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// B47: an oversized response is an error and is not copied into the message.
func TestResponseBounded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, strings.Repeat("x", maxResponseBytes+1))
	}))
	defer srv.Close()
	c := testClient(t)
	c.gateway = srv.URL
	_, err := c.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "x"})
	if err == nil || len(err.Error()) > 1024 {
		t.Fatalf("len=%d", len(err.Error()))
	}
}

// B24: a bad key is reported, not turned into a nil API.
func TestConstructorReturnsError(t *testing.T) {
	api, err := NewAlipayAPI(Config{AppID: "a", PrivateKey: "bad", PublicKey: "bad"})
	if err == nil || api != nil {
		t.Fatalf("api=%v err=%v", api, err)
	}
}
