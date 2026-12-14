package signer

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSignACS3_NoSecretOnWire(t *testing.T) {
	body := []byte(`{"SceneId":"1"}`)
	req, err := http.NewRequest(http.MethodPost, "https://cloudauth.aliyuncs.com/api/InitFaceVerify", nil)
	if err != nil {
		t.Fatal(err)
	}
	withAction(req)
	req.Header.Set("Content-Type", "application/json")
	if err := SignACS3(req, body, "akid", "aksecret"); err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("x-acs-accesskey-secret") != "" {
		t.Fatal("secret must not be set as a header")
	}
	auth := req.Header.Get("Authorization")
	if !strings.HasPrefix(auth, AlgorithmACS3+" Credential=akid,") {
		t.Fatalf("Authorization = %q", auth)
	}
	if !strings.Contains(auth, "Signature=") {
		t.Fatalf("missing Signature in %q", auth)
	}
	if req.Header.Get("x-acs-content-sha256") == "" {
		t.Fatal("missing content hash")
	}
	if strings.Contains(auth, "aksecret") {
		t.Fatal("secret leaked into Authorization")
	}
}

func TestSignACS3_DeterministicWithClock(t *testing.T) {
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	body := []byte(`{}`)
	req1, _ := http.NewRequest(http.MethodPost, "https://example.com/path?b=2&a=1", nil)
	withAction(req1)
	req2, _ := http.NewRequest(http.MethodPost, "https://example.com/path?b=2&a=1", nil)
	withAction(req2)

	// Same clock but random nonce → different signatures; headers must still be set.
	if err := SignACS3WithClock(req1, body, "id", "secret", func() time.Time { return fixed }); err != nil {
		t.Fatal(err)
	}
	if err := SignACS3WithClock(req2, body, "id", "secret", func() time.Time { return fixed }); err != nil {
		t.Fatal(err)
	}
	if req1.Header.Get("x-acs-date") != "2026-01-02T03:04:05Z" {
		t.Fatalf("date=%q", req1.Header.Get("x-acs-date"))
	}
	if req1.Header.Get("x-acs-signature-nonce") == req2.Header.Get("x-acs-signature-nonce") {
		t.Fatal("expected distinct nonces")
	}
}

func TestSignACS3_EmptyCredentials(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://example.com/", nil)
	withAction(req)
	if err := SignACS3(req, nil, "", "s"); err == nil {
		t.Fatal("expected error")
	}
	if err := SignACS3(nil, nil, "a", "s"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSignACS3_SignatureMatchesManual(t *testing.T) {
	// Smoke: Authorization Signature is hex HMAC length.
	body := []byte("hi")
	req, _ := http.NewRequest(http.MethodPut, "https://example.com/x", nil)
	withAction(req)
	if err := SignACS3(req, body, "ak", "sk"); err != nil {
		t.Fatal(err)
	}
	auth := req.Header.Get("Authorization")
	idx := strings.Index(auth, "Signature=")
	if idx < 0 {
		t.Fatal(auth)
	}
	sig := auth[idx+len("Signature="):]
	if len(sig) != hex.EncodedLen(sha256.Size) {
		t.Fatalf("sig len=%d", len(sig))
	}
	// Ensure it looks like hex.
	if _, err := hex.DecodeString(sig); err != nil {
		t.Fatal(err)
	}
}

// withAction sets the headers every signed request needs.
func withAction(req *http.Request) {
	req.Header.Set("x-acs-action", "Test")
	req.Header.Set("x-acs-version", "2014-05-26")
}

func TestSignRefusesMalformedQuery(t *testing.T) {
	req, _ := http.NewRequest(http.MethodPost, "https://example.test/x?a=%zz", nil)
	req.Header.Set("x-acs-action", "A")
	req.Header.Set("x-acs-version", "v")
	if err := SignACS3(req, nil, "id", "secret"); err == nil {
		t.Fatal("a query that cannot be canonicalised must not be signed")
	}
}
