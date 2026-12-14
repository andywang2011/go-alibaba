package aliyun

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func newTestGreen(t *testing.T, url string) API {
	t.Helper()
	c, err := NewClient(Config{Host: url, AccessKeyID: "id", AccessKeySecret: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestHTTPErrorOmitsBodyThatEchoesContent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"echo":"private message text"}`))
	}))
	defer srv.Close()
	_, err := newTestGreen(t, srv.URL).CheckText(context.Background(), "private message text")
	ge, ok := IsGreenError(err)
	if !ok || strings.Contains(err.Error(), "private") || ge.RawBody != "" {
		t.Fatalf("err = %v raw=%q", err, ge.RawBody)
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	var hit atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit.Store(true) }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	if _, err := newTestGreen(t, srv.URL).CheckText(context.Background(), "hi"); err == nil {
		t.Fatal("expected error")
	}
	if hit.Load() {
		t.Fatal("redirect target contacted")
	}
}

func TestInputIsValidatedBeforeSending(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer srv.Close()
	api := newTestGreen(t, srv.URL)
	for _, text := range []string{"", strings.Repeat("a", MaxTextBytes+1)} {
		if _, err := api.CheckText(context.Background(), text); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("text len %d: %v", len(text), err)
		}
	}
	for _, u := range []string{"", "javascript:alert(1)", "file:///etc/passwd", "/relative.png"} {
		if _, err := api.CheckImage(context.Background(), u); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("image %q: %v", u, err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("invalid input reached the server")
	}
}
