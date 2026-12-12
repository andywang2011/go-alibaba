package alipay

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"
)

func pkcs8Config(t *testing.T, privateKey string) Config {
	t.Helper()
	cfg := testConfig()
	cfg.PrivateKey = privateKey
	return cfg
}

func TestNewClient_AcceptsPrivateKeyFormats(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pkcs1 := x509.MarshalPKCS1PrivateKey(key)
	pkcs8PEM := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}))
	pkcs1PEM := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: pkcs1}))

	oneLine := func(s string) string { return strings.ReplaceAll(s, "\n", "") }
	cases := map[string]string{
		"pkcs8 pem":            pkcs8PEM,
		"pkcs8 pem one line":   oneLine(pkcs8PEM),
		"pkcs8 pem crlf":       strings.ReplaceAll(pkcs8PEM, "\n", "\r\n"),
		"pkcs8 body only":      base64.StdEncoding.EncodeToString(pkcs8),
		"pkcs1 pem":            pkcs1PEM,
		"pkcs1 pem one line":   oneLine(pkcs1PEM),
		"pkcs1 body only":      base64.StdEncoding.EncodeToString(pkcs1),
		"pkcs8 pem with space": "  " + pkcs8PEM + "\n",
	}
	for name, priv := range cases {
		t.Run(name, func(t *testing.T) {
			api, err := NewClient(pkcs8Config(t, priv))
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			got := api.(*Client).privateKey
			if got.N.Cmp(key.N) != 0 {
				t.Fatal("parsed a different key")
			}
		})
	}
}

func TestFormatPrivateKey_KeepsPEMType(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	out := string(FormatPrivateKey(string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))))
	if !strings.HasPrefix(out, "-----BEGIN PRIVATE KEY-----\n") || !strings.HasSuffix(out, "-----END PRIVATE KEY-----") {
		t.Fatalf("header changed: %q", out)
	}
	if strings.Count(out, "BEGIN") != 1 {
		t.Fatalf("header duplicated: %q", out)
	}
}

func TestNewClient_RejectsNonRSAPrivateKey(t *testing.T) {
	bad := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("not-der")}))
	if _, err := NewClient(pkcs8Config(t, bad)); err == nil {
		t.Fatal("garbage PKCS#8 accepted")
	}
}
