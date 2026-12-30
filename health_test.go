package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLocalAddr(t *testing.T) {
	for in, want := range map[string]string{":8080": "127.0.0.1:8080", "0.0.0.0:9000": "127.0.0.1:9000", "[::]:7000": "127.0.0.1:7000", "10.0.0.5:8080": "10.0.0.5:8080"} {
		if got := localAddr(in); got != want {
			t.Errorf("localAddr(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHealthCmd(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte("ok\n"))
	}))
	defer ok.Close()
	addr := strings.TrimPrefix(ok.URL, "http://")
	t.Setenv("CRONBEAT_ADDR", addr)
	if healthCmd() != 0 {
		t.Error("a healthy server should give 0")
	}
	ok.Close()
	if healthCmd() != 1 {
		t.Error("a server that's gone should give 1")
	}
}
