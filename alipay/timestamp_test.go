package alipay

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTimestampIsFixedEastEight(t *testing.T) {
	orig := time.Local
	time.Local = time.FixedZone("NY", -5*3600) // simulate a non-China host
	t.Cleanup(func() { time.Local = orig })

	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		got = r.Form.Get("timestamp")
		_, _ = w.Write([]byte(`{"alipay_system_oauth_token_response":{"code":"10000","user_id":"u"}}`))
	}))
	defer srv.Close()

	c := testClient(t)
	c.gateway = srv.URL
	if _, err := c.SystemOauthToken(context.Background(), &OauthTokenReq{Code: "c"}); err != nil {
		t.Fatal(err)
	}

	parsed, err := time.ParseInLocation("2006-01-02 15:04:05", got, time.FixedZone("CST", 8*3600))
	if err != nil {
		t.Fatalf("timestamp %q: %v", got, err)
	}
	if d := time.Since(parsed); d < -2*time.Second || d > 2*time.Second {
		t.Fatalf("timestamp %q is %v away from now when read as UTC+8", got, d)
	}
}
