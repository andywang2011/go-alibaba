package aliyun_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	aliyun "github.com/andywang2011/go-alibaba/aliyun"
)

// CheckText against a local stand-in for the Green endpoint.
func ExampleAPI_CheckText() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/green/text/scan" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"code":200,"msg":"OK","data":[]}`))
	}))
	defer srv.Close()

	cfg := aliyun.DefaultConfig()
	cfg.AccessKeyID = "demo-key-id"
	cfg.AccessKeySecret = "demo-key-secret"
	cfg.Host = srv.URL

	api, err := aliyun.NewClient(cfg)
	if err != nil {
		fmt.Println("config:", err)
		return
	}
	resp, err := api.CheckText(context.Background(), "sample text")
	if err != nil {
		fmt.Println("check:", err)
		return
	}
	fmt.Println("code:", resp.Code)
	// Output: code: 200
}
