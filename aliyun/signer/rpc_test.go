package signer

import "testing"

// Example from the Aliyun RPC signature documentation (DescribeRegions).
func TestSignRPCDocumentedExample(t *testing.T) {
	params := map[string]string{
		"Format":           "XML",
		"Version":          "2014-05-26",
		"AccessKeyId":      "testid",
		"SignatureMethod":  "HMAC-SHA1",
		"Timestamp":        "2016-02-23T12:46:24Z",
		"SignatureVersion": "1.0",
		"SignatureNonce":   "3ee8c1b8-83d3-44af-a94f-4e0ad82fd6cf",
		"Action":           "DescribeRegions",
	}
	got, err := SignRPC("GET", params, "testsecret")
	if err != nil {
		t.Fatal(err)
	}
	if want := "OLeaidS1JvxuMvnyHOwuJ+uX5qY="; got != want {
		t.Fatalf("signature = %q, want %q", got, want)
	}
}

func TestSignRPCIgnoresSignatureParamAndValidates(t *testing.T) {
	a, _ := SignRPC("POST", map[string]string{"A": "1"}, "s")
	b, _ := SignRPC("POST", map[string]string{"A": "1", "Signature": "old"}, "s")
	if a != b {
		t.Fatalf("Signature param changed the result: %q vs %q", a, b)
	}
	if _, err := SignRPC("", nil, "s"); err == nil {
		t.Fatal("empty method accepted")
	}
	if _, err := SignRPC("GET", nil, ""); err == nil {
		t.Fatal("empty secret accepted")
	}
}

func TestPercentEncode(t *testing.T) {
	for in, want := range map[string]string{"a b": "a%20b", "*": "%2A", "~": "~", "/": "%2F", ":": "%3A", "a+b": "a%2Bb"} {
		if got := PercentEncode(in); got != want {
			t.Errorf("PercentEncode(%q) = %q, want %q", in, got, want)
		}
	}
}
