package alipay

import (
	"bytes"
	"context"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"testing"
)

func encryptMobileForTest(t *testing.T, aesKeyB64 string, plain []byte) []byte {
	t.Helper()
	key, err := base64.StdEncoding.DecodeString(aesKeyB64)
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	padded := pkcs7Pad(append([]byte{}, plain...), block.BlockSize())
	enc := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, make([]byte, 16)).CryptBlocks(enc, padded)
	return enc
}

func TestPKCS7UnPadding_Strict(t *testing.T) {
	full := bytes.Repeat([]byte{16}, 16)
	cases := []struct {
		name string
		in   []byte
		ok   bool
		want string
	}{
		{"valid", append([]byte("hello"), bytes.Repeat([]byte{11}, 11)...), true, "hello"},
		{"full block of padding", full, true, ""},
		{"zero padding byte", append([]byte("0123456789abcde"), 0), false, ""},
		{"inconsistent padding bytes", append([]byte("hello"), 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11), false, ""},
		{"padding larger than block", append(bytes.Repeat([]byte("x"), 16), bytes.Repeat([]byte{17}, 16)...), false, ""},
		{"padding larger than data", []byte{1, 9}, false, ""},
		{"empty", nil, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := pkcs7UnPadding(tc.in)
			if tc.ok {
				if err != nil || string(out) != tc.want {
					t.Fatalf("out=%q err=%v", out, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error, got out=%q", out)
			}
		})
	}
}

func signMobileForTest(t *testing.T, key *rsa.PrivateKey, ciphertext string) string {
	t.Helper()
	sum := sha256.Sum256(signedMobileContent(ciphertext))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(sig)
}

// testPrivateKey returns the private key matching the test client's Alipay public key.
func testPrivateKey(t *testing.T, c *Client) *rsa.PrivateKey {
	t.Helper()
	return c.privateKey // test config uses one key pair for both directions
}

func TestClient_DecryptMobile_SignedRoundTrip(t *testing.T) {
	c := testClient(t)
	plain := `{"code":"10000","mobile":"13800138000"}`
	ct := base64.StdEncoding.EncodeToString(encryptMobileForTest(t, c.aesKey, []byte(plain)))
	sign := signMobileForTest(t, testPrivateKey(t, c), ct)

	got, err := c.DecryptMobile(context.Background(), ct, sign)
	if err != nil || got != plain {
		t.Fatalf("got=%q err=%v", got, err)
	}
}

// A ciphertext altered in the first block leaves the padding block intact, so
// only the platform signature can reject it.
func TestClient_DecryptMobile_TamperedCiphertextRejected(t *testing.T) {
	c := testClient(t)
	plain := []byte(`{"code":"10000","mobile":"13800138000"}`)
	enc := encryptMobileForTest(t, c.aesKey, plain)
	goodCT := base64.StdEncoding.EncodeToString(enc)
	sign := signMobileForTest(t, testPrivateKey(t, c), goodCT)

	enc[0] ^= 0x01
	out, err := c.DecryptMobile(context.Background(), base64.StdEncoding.EncodeToString(enc), sign)
	if err == nil {
		t.Fatalf("tampered ciphertext decrypted: %q", out)
	}
}

func TestClient_DecryptMobile_SignatureRequired(t *testing.T) {
	c := testClient(t)
	ct := base64.StdEncoding.EncodeToString(encryptMobileForTest(t, c.aesKey, []byte("x")))

	if _, err := c.DecryptMobile(context.Background(), ct, ""); !errors.Is(err, ErrMissingSign) {
		t.Fatalf("empty sign: err=%v", err)
	}
	if _, err := c.DecryptMobile(context.Background(), ct, "%%%"); err == nil {
		t.Fatal("garbage sign accepted")
	}
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.DecryptMobile(context.Background(), ct, signMobileForTest(t, other, ct)); err == nil {
		t.Fatal("signature from another key accepted")
	}
	if _, err := decryptSignedMobile(c.aesKey, ct, "s", SignTypeRSA2, nil); err == nil {
		t.Fatal("nil public key accepted")
	}
	if _, err := decryptSignedMobile(c.aesKey, ct, "s", "RSA", c.publicKey); !errors.Is(err, ErrUnsupportedSignType) {
		t.Fatalf("sign type: err=%v", err)
	}
}

func TestDecryptMobile_EmptyCiphertext(t *testing.T) {
	if _, err := decryptMobile(testConfig().AesKey, ""); err == nil {
		t.Fatal("empty ciphertext accepted")
	}
}
