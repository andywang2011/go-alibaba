package signer

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Known-answer vector from the Alibaba Cloud OpenAPI V3 signature docs,
// Official "fixed parameter" example: AccessKeySecret YourAccessKeySecret, RPC action RunInstances.
func TestSignACS3_OfficialKnownAnswer(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost,
		"https://ecs.cn-shanghai.aliyuncs.com/?ImageId=win2019_1809_x64_dtc_zh-cn_40G_alibase_20230811.vhd&RegionId=cn-shanghai", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("x-acs-action", "RunInstances")
	req.Header.Set("x-acs-version", "2014-05-26")

	clock := time.Date(2023, 10, 26, 10, 22, 32, 0, time.UTC)
	err = signACS3(req, nil, "YourAccessKeyId", "YourAccessKeySecret",
		func() time.Time { return clock }, func(int) (string, error) {
			return "3156853299f313e23d1673dc12e1703d", nil
		})
	if err != nil {
		t.Fatal(err)
	}

	auth := req.Header.Get("Authorization")
	want := "ACS3-HMAC-SHA256 Credential=YourAccessKeyId," +
		"SignedHeaders=host;x-acs-action;x-acs-content-sha256;x-acs-date;x-acs-signature-nonce;x-acs-version," +
		"Signature=06563a9e1b43f5dfe96b81484da74bceab24a1d853912eee15083a6f0f3283c0"
	if auth != want {
		t.Fatalf("Authorization mismatch\n got: %s\nwant: %s", auth, want)
	}
}

// The signed query must use RFC3986 encoding: space is %20, not +.
func TestCanonicalQuery_SpaceIsPercent20(t *testing.T) {
	u, _ := url.Parse("https://example.com/path?q=a%20b&z=1&a=x~y")
	got := canonicalQuery(u)
	want := "a=x~y&q=a%20b&z=1"
	if got != want {
		t.Fatalf("canonicalQuery = %q, want %q", got, want)
	}
}

func TestCanonicalQuery_EncodesStarAndKeepsTilde(t *testing.T) {
	u, _ := url.Parse("https://example.com/?k=a*b~c&empty=")
	if got, want := canonicalQuery(u), "empty=&k=a%2Ab~c"; got != want {
		t.Fatalf("canonicalQuery = %q, want %q", got, want)
	}
}

// Caller-supplied x-acs-* headers (action, version, security token) are part of
// the signature: changing them changes the signature.
func TestSignACS3_SignsCallerXAcsHeaders(t *testing.T) {
	sign := func(action string) string {
		req, _ := http.NewRequest(http.MethodPost, "https://ecs.example.com/", nil)
		req.Header.Set("x-acs-action", action)
		req.Header.Set("x-acs-version", "2014-05-26")
		clock := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		if err := signACS3(req, nil, "id", "secret", func() time.Time { return clock },
			func(int) (string, error) { return "00", nil }); err != nil {
			t.Fatal(err)
		}
		auth := req.Header.Get("Authorization")
		return auth
	}
	a, b := sign("RunInstances"), sign("DescribeInstances")
	if a == b {
		t.Fatal("x-acs-action is not signed")
	}
	if !strings.Contains(a, "SignedHeaders=host;x-acs-action;x-acs-content-sha256;x-acs-date;x-acs-signature-nonce;x-acs-version") {
		t.Fatalf("SignedHeaders missing action/version: %s", a)
	}
}

func TestSignACS3_NeverSignsAccessKeyIDHeader(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://example.com/", nil)
	withAction(req)
	if err := SignACS3(req, nil, "id", "secret"); err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("x-acs-accesskey-id") != "" {
		t.Fatal("x-acs-accesskey-id must not be sent; the AK id is carried in Credential")
	}
	if strings.Contains(req.Header.Get("Authorization"), "x-acs-accesskey-id") {
		t.Fatal("x-acs-accesskey-id must not be in SignedHeaders")
	}
}
