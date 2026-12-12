package signer

import (
	"net/http"
	"strings"
	"testing"
)

// S-122: a request the gateway would reject fails locally, naming the header.
func TestActionAndVersionAreRequired(t *testing.T) {
	for _, missing := range []string{"x-acs-action", "x-acs-version"} {
		req, _ := http.NewRequest(http.MethodPost, "https://example.com/", nil)
		req.Header.Set("x-acs-action", "A")
		req.Header.Set("x-acs-version", "2014-05-26")
		req.Header.Del(missing)
		err := SignACS3(req, nil, "id", "secret")
		if err == nil || !strings.Contains(err.Error(), missing) {
			t.Fatalf("without %s: err=%v", missing, err)
		}
		if req.Header.Get("Authorization") != "" {
			t.Fatal("a rejected request must not be signed")
		}
	}
}
