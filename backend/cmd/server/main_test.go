package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakePinger struct{ err error }

func (p fakePinger) Ping(context.Context) error { return p.err }

func TestHealthHandler(t *testing.T) {
	for _, test := range []struct {
		name       string
		method     string
		pingErr    error
		wantStatus int
		wantBody   string
	}{
		{"healthy", http.MethodGet, nil, 200, `{"status":"ok"}`},
		{"healthy HEAD", http.MethodHead, nil, 200, ""},
		{"database down", http.MethodGet, errors.New("dial db: refused"), 503, `{"status":"unavailable"}`},
		{"wrong method", http.MethodPost, nil, 405, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			healthHandler(fakePinger{test.pingErr}).ServeHTTP(response, httptest.NewRequest(test.method, "/healthz", nil))
			if response.Code != test.wantStatus || !strings.Contains(response.Body.String(), test.wantBody) {
				t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
			}
			if strings.Contains(response.Body.String(), "refused") {
				t.Error("response exposes the database error")
			}
			if test.wantStatus != 405 && response.Header().Get("Cache-Control") != "no-store" {
				t.Error("response may be cached")
			}
		})
	}
}

func TestHealthURL(t *testing.T) {
	for address, want := range map[string]string{
		":8080":          "http://127.0.0.1:8080/healthz",
		"0.0.0.0:9000":   "http://127.0.0.1:9000/healthz",
		"[::]:8080":      "http://127.0.0.1:8080/healthz",
		"127.0.0.1:8080": "http://127.0.0.1:8080/healthz",
		"10.0.0.5:8080":  "http://10.0.0.5:8080/healthz",
	} {
		if got, err := healthURL(address); err != nil || got != want {
			t.Errorf("healthURL(%q) = %q, %v; want %q", address, got, err, want)
		}
	}
}

func TestRunRejectsUnknownCommands(t *testing.T) {
	for _, args := range [][]string{{"nope"}, {"serve", "extra"}} {
		if err := run(args); err == nil || err.Error() != usage {
			t.Errorf("run(%q) = %v, want usage", args, err)
		}
	}
}

func TestProductionSPAAndAPIRouting(t *testing.T) {
	directory := t.TempDir()
	if err := os.Mkdir(filepath.Join(directory, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "index.html"), []byte("<html>SPA</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "assets", "app.js"), []byte("console.log('app')"), 0o600); err != nil {
		t.Fatal(err)
	}
	handler := newApplicationHandler(nil, fakePinger{}, directory)
	for _, test := range []struct {
		name         string
		path         string
		wantStatus   int
		wantContains string
	}{
		{name: "client route fallback", path: "/history", wantStatus: 200, wantContains: "SPA"},
		{name: "existing asset", path: "/assets/app.js", wantStatus: 200, wantContains: "console.log"},
		{name: "missing asset not fallback", path: "/assets/missing.js", wantStatus: 404, wantContains: "not found"},
		{name: "health check not fallback", path: "/healthz", wantStatus: 200, wantContains: `{"status":"ok"}`},
		{name: "API never HTML fallback", path: "/api/v1/not-a-route", wantStatus: 404, wantContains: "Route not found."},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != test.wantStatus || !strings.Contains(response.Body.String(), test.wantContains) {
				t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
			}
			if test.path == "/api/v1/not-a-route" && strings.Contains(response.Body.String(), "<html>") {
				t.Error("API route returned SPA HTML")
			}
		})
	}
}
