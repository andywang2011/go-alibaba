package alipay

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestGatewayMustBeHTTPSUnlessLoopback(t *testing.T) {
	for gw, ok := range map[string]bool{
		"https://openapi.alipay.com/gateway.do": true,
		"http://127.0.0.1:8080/gw":              true,
		"http://localhost/gw":                   true,
		"http://openapi.alipay.com/gateway.do":  false,
		"ftp://x/gw":                            false,
		"openapi.alipay.com/gateway.do":         false,
	} {
		c := Config{AppID: "a", PrivateKey: "k", PublicKey: "p", Gateway: gw}
		if err := c.Validate(); (err == nil) != ok {
			t.Errorf("%s: err=%v want ok=%v", gw, err, ok)
		}
	}
}

func TestWeakRSAKeysAreRejected(t *testing.T) {
	weak, _ := rsa.GenerateKey(rand.Reader, 1024)
	strong, _ := rsa.GenerateKey(rand.Reader, 2048)
	enc := func(k *rsa.PrivateKey) (priv, pub string) {
		p, _ := x509.MarshalPKCS8PrivateKey(k)
		q, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
		return base64.StdEncoding.EncodeToString(p), base64.StdEncoding.EncodeToString(q)
	}
	wp, wq := enc(weak)
	sp, sq := enc(strong)
	if _, err := NewClient(Config{AppID: "a", PrivateKey: wp, PublicKey: sq}); err == nil {
		t.Fatal("1024-bit private key accepted")
	}
	if _, err := NewClient(Config{AppID: "a", PrivateKey: sp, PublicKey: wq}); err == nil {
		t.Fatal("1024-bit public key accepted")
	}
	if _, err := NewClient(Config{AppID: "a", PrivateKey: sp, PublicKey: sq}); err != nil {
		t.Fatal(err)
	}
}

func TestConfigLogValueMasksSecrets(t *testing.T) {
	c := Config{AppID: "a", PrivateKey: "priv-secret", AesKey: "aes-secret"}
	var js strings.Builder
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	if out := fmt.Sprintf("%v %#v", c, c) + js.String(); strings.Contains(out, "priv-secret") || strings.Contains(out, "aes-secret") {
		t.Fatalf("leaked: %s", out)
	}
}
