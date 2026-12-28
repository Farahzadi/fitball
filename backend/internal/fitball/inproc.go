package fitball

import (
	"net/http"
	"net/http/httptest"
	"time"
)

type inProcessTransport struct {
	handler http.Handler
	mutate  func(*http.Request) *http.Request
}

func (t inProcessTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.mutate != nil {
		req = t.mutate(req)
	}
	rec := httptest.NewRecorder()
	t.handler.ServeHTTP(rec, req)
	return rec.Result(), nil
}

// NewInProcessClient creates a Fitball API client that invokes handler directly
// in memory without making an external HTTP round-trip (ideal for serverless).
func NewInProcessClient(handler http.Handler) *Client {
	return NewInProcessClientWithMutator(handler, nil)
}

// NewInProcessClientWithMutator creates an in-process client that transforms
// each outgoing request before invoking handler (e.g. marking trusted internal context).
func NewInProcessClientWithMutator(handler http.Handler, mutate func(*http.Request) *http.Request) *Client {
	return &Client{
		baseURL: "http://inprocess.fitball",
		httpClient: &http.Client{
			Timeout:   15 * time.Second,
			Transport: inProcessTransport{handler: handler, mutate: mutate},
		},
	}
}
