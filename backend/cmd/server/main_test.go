package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	handler := newApplicationHandler(nil, directory)
	for _, test := range []struct {
		name         string
		path         string
		wantStatus   int
		wantContains string
	}{
		{name: "client route fallback", path: "/history", wantStatus: 200, wantContains: "SPA"},
		{name: "existing asset", path: "/assets/app.js", wantStatus: 200, wantContains: "console.log"},
		{name: "missing asset not fallback", path: "/assets/missing.js", wantStatus: 404, wantContains: "not found"},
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
