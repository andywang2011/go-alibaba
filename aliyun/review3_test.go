package aliyun

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestHostMustBeHTTPSUnlessLoopback(t *testing.T) {
	for host, ok := range map[string]bool{
		"https://green.cn-shanghai.aliyuncs.com": true,
		"http://127.0.0.1:9000":                  true,
		"http://green.cn-shanghai.aliyuncs.com":  false,
		"green.cn-shanghai.aliyuncs.com":         false,
	} {
		c := Config{Host: host, AccessKeyID: "i", AccessKeySecret: "s"}
		if err := c.Validate(); (err == nil) != ok {
			t.Errorf("%s: err=%v want ok=%v", host, err, ok)
		}
	}
}

func TestTrailingSlashHostIsTrimmed(t *testing.T) {
	a, err := NewClient(Config{Host: "https://green.example.com/", AccessKeyID: "i", AccessKeySecret: "s"})
	if err != nil {
		t.Fatal(err)
	}
	if h := a.(*Client).cfg.Host; strings.HasSuffix(h, "/") {
		t.Fatalf("host %q", h)
	}
}

func TestConfigNeverPrintsSecret(t *testing.T) {
	c := Config{Host: "https://x", AccessKeyID: "id", AccessKeySecret: "ak-secret"}
	var js strings.Builder
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	if out := fmt.Sprintf("%v %+v %#v", c, c, c) + js.String(); strings.Contains(out, "ak-secret") {
		t.Fatalf("leaked: %s", out)
	}
}
