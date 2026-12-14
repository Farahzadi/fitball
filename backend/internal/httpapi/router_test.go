package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fitball/internal/domain"
)

func TestRouterMethodNotAllowedEnvelope(t *testing.T) {
	response := requestPlayer(newRouter(&fakePlayerStore{}), http.MethodDelete, "/api/v1/players", nil)
	apiError := decodeAPIError(t, response)
	if response.Code != 405 || apiError.Code != "METHOD_NOT_ALLOWED" || apiError.Message != "Method not allowed." {
		t.Errorf("status = %d, error = %+v", response.Code, apiError)
	}
}

func TestRouterRejectsUnsupportedMediaType(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/players", strings.NewReader(`{"name":"Alex"}`))
	request.Header.Set("Content-Type", "text/plain")
	response := httptest.NewRecorder()
	newRouter(&fakePlayerStore{}).ServeHTTP(response, request)
	if response.Code != 415 || decodeAPIError(t, response).Code != "UNSUPPORTED_MEDIA_TYPE" {
		t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestRouterBoundsJSONBody(t *testing.T) {
	body := `{"name":"Alex","attributes":` + strings.Repeat(" ", maxJSONBodyBytes+100)
	response := requestPlayer(newRouter(&fakePlayerStore{}), http.MethodPost, "/api/v1/players", body)
	apiError := decodeAPIError(t, response)
	if response.Code != 413 || apiError.Code != "REQUEST_TOO_LARGE" || apiError.Message != "Request body exceeds the 1 MiB limit." {
		t.Errorf("status = %d, error = %+v", response.Code, apiError)
	}
}

func TestRouterStrictJSONAndAPIFallbackExclusion(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
	}{
		{name: "malformed", body: `{"name":`},
		{name: "unknown", body: `{"name":"Alex","unknown":true}`},
		{name: "multiple", body: `{ } { }`},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := requestPlayer(newRouter(&fakePlayerStore{}), http.MethodPost, "/api/v1/players", test.body)
			if response.Code != 400 || decodeAPIError(t, response).Code != CodeInvalidJSON {
				t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
			}
		})
	}
	response := requestPlayer(newRouter(&fakePlayerStore{}), http.MethodGet, "/api/v1/not-a-route", nil)
	if response.Code != 404 || decodeAPIError(t, response).Code != "NOT_FOUND" || strings.Contains(response.Header().Get("Content-Type"), "html") {
		t.Errorf("API fallback = %d %s %s", response.Code, response.Header().Get("Content-Type"), response.Body.String())
	}
}

func TestRouterPanicUsesSafeInternalEnvelope(t *testing.T) {
	fake := &fakePlayerStore{listPlayers: func(context.Context) ([]domain.Player, error) {
		panic("private stack and SQL")
	}}
	response := requestPlayer(newRouter(fake), http.MethodGet, "/api/v1/players", nil)
	apiError := decodeAPIError(t, response)
	if response.Code != 500 || apiError.Code != CodeInternalError || strings.Contains(response.Body.String(), "private") {
		t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
	}
}
