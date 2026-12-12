package aliyun

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func scanBodyServer(t *testing.T, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := testClient(t)
	c.cfg.Host = srv.URL
	return c
}

func TestClient_BusinessFailureIsError(t *testing.T) {
	c := scanBodyServer(t, `{"code":580,"msg":"backend down","data":[]}`)

	for name, call := range map[string]func() (*GreenResp, error){
		"CheckText":  func() (*GreenResp, error) { return c.CheckText(context.Background(), "hi") },
		"CheckImage": func() (*GreenResp, error) { return c.CheckImage(context.Background(), "https://e.com/a.png") },
	} {
		t.Run(name, func(t *testing.T) {
			resp, err := call()
			if err == nil {
				t.Fatalf("code 580 returned nil error (resp=%+v)", resp)
			}
			ge, ok := IsGreenError(err)
			if !ok {
				t.Fatalf("err = %T %v, want *GreenError", err, err)
			}
			if ge.Code != 580 || ge.Msg != "backend down" || ge.HTTPStatus != 0 {
				t.Errorf("GreenError = %+v", ge)
			}
			if resp != nil && resp.IsSuccess() {
				t.Error("failed response reports IsSuccess")
			}
		})
	}
}

func TestClient_SuccessCodeStillReturnsResp(t *testing.T) {
	c := scanBodyServer(t, `{"code":200,"msg":"OK","data":[]}`)
	resp, err := c.CheckText(context.Background(), "hi")
	if err != nil || !resp.IsSuccess() {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
}
