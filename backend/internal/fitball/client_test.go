package fitball

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAttributesOverallAndCSV(t *testing.T) {
	attrs := Attributes{
		Strength: 8, Speed: 8, Stamina: 7,
		Dribble: 9, Shooting: 8, Passing: 8,
		Intelligence: 7, Defence: 6, Goalkeeper: 5,
	}
	// 8*1 + 8*3 + 7*2 + 9*3 + 8*3 + 8*3 + 7*3 + 6*4 + 5*2 = 8+24+14+27+24+24+21+24+10 = 176
	// 176 / 24 = 7.333... -> 7.3
	if attrs.WeightedSum() != 176 {
		t.Fatalf("expected weighted sum 176, got %d", attrs.WeightedSum())
	}
	if attrs.Overall() != 7.3 {
		t.Fatalf("expected overall 7.3, got %.1f", attrs.Overall())
	}

	seed1 := 1
	draft := DraftResult{
		ID:        "11111111-1111-1111-1111-111111111111",
		CreatedAt: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC),
		TeamCount: 2,
		Teams: []Team{
			{
				ID: "t1", Number: 1, TotalStrength: 7.3,
				Players: []SnapshotPlayer{
					{PlayerID: "p1", Name: "=EvilName", Attributes: attrs, Overall: 7.3, Seed: &seed1},
				},
			},
		},
	}
	filename, data := DraftCSV("Draft Result #001", draft, func(string) string { return "PL-001" }, func(string) (float64, bool) { return 7.5, true })
	if !strings.HasSuffix(filename, ".csv") {
		t.Fatalf("expected .csv filename, got %q", filename)
	}
	csvStr := string(data)
	if !strings.HasPrefix(csvStr, "\uFEFF") {
		t.Fatal("expected UTF-8 BOM prefix")
	}
	if !strings.Contains(csvStr, `"Current Overall"`) {
		t.Fatal("expected Current Overall column")
	}
	if !strings.Contains(csvStr, `"'=EvilName"`) {
		t.Fatalf("expected formula neutralization in CSV, got:\n%s", csvStr)
	}
}

type handlerTransport struct {
	handler http.Handler
}

func (ht handlerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	ht.handler.ServeHTTP(rec, req)
	return rec.Result(), nil
}

func TestClientEndpointsAndErrorParsing(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/healthz":
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/players":
			_, _ = w.Write([]byte(`{"players":[{"id":"p1","name":"Ali","overall":8.0,"attributes":{"strength":8,"speed":8,"stamina":8,"dribble":8,"shooting":8,"passing":8,"intelligence":8,"defence":8,"goalkeeper":8}}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/players":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":"VALIDATION_ERROR","message":"One or more fields are invalid.","fields":[{"field":"name","message":"name must not be blank."}]}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/settings/team-count":
			_, _ = w.Write([]byte(`{"teamCount":3}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/settings/team-count":
			var body struct {
				TeamCount int `json:"teamCount"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			_ = json.NewEncoder(w).Encode(body)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"Route not found."}}`))
		}
	})

	client := NewClient("http://fitball.test", 5*time.Second)
	client.httpClient.Transport = handlerTransport{handler: handler}
	ctx := context.Background()

	if err := client.Health(ctx); err != nil {
		t.Fatalf("Health failed: %v", err)
	}
	players, err := client.ListPlayers(ctx)
	if err != nil || len(players) != 1 || players[0].Name != "Ali" {
		t.Fatalf("ListPlayers unexpected result: players=%+v err=%v", players, err)
	}
	_, err = client.CreatePlayer(ctx, PlayerInput{Name: ""})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "VALIDATION_ERROR" || !strings.Contains(apiErr.Error(), "name must not be blank.") {
		t.Fatalf("expected structured VALIDATION_ERROR, got %v", err)
	}
	tc, err := client.GetTeamCount(ctx)
	if err != nil || tc != 3 {
		t.Fatalf("GetTeamCount: tc=%d err=%v", tc, err)
	}
	updated, err := client.UpdateTeamCount(ctx, 4)
	if err != nil || updated != 4 {
		t.Fatalf("UpdateTeamCount: updated=%d err=%v", updated, err)
	}
}
