package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"fitball/internal/domain"
	"fitball/internal/store"
)

const testDraftID = "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9"

func (fake *fakePlayerStore) CreateDraft(ctx context.Context, count *int) (domain.DraftResult, error) {
	if count == nil {
		fake.lastTeamCount = nil
	} else {
		value := *count
		fake.lastTeamCount = &value
	}
	if fake.createDraft == nil {
		return domain.DraftResult{}, errors.New("unexpected CreateDraft call")
	}
	return fake.createDraft(ctx, count)
}

func (fake *fakePlayerStore) GetDraft(ctx context.Context, id string) (domain.DraftResult, error) {
	if fake.getDraft == nil {
		return domain.DraftResult{}, errors.New("unexpected GetDraft call")
	}
	return fake.getDraft(ctx, id)
}

func (fake *fakePlayerStore) ListDrafts(ctx context.Context) ([]domain.DraftHistoryEntry, error) {
	if fake.listDrafts == nil {
		return []domain.DraftHistoryEntry{}, nil
	}
	return fake.listDrafts(ctx)
}

func testDraftResult() domain.DraftResult {
	player := testPersistedPlayer()
	return domain.DraftResult{
		ID: testDraftID, CreatedAt: time.Date(2026, 12, 14, 12, 34, 56, 123000000, time.UTC), TeamCount: 1,
		Teams: []domain.Team{{
			ID: "b53a28de-b4a8-45a7-8984-f0d5a44178ce", Number: 1, TotalStrength: player.Overall,
			Players: []domain.SnapshotPlayer{{PlayerID: player.ID, Name: player.Name, Attributes: player.Attributes, Overall: player.Overall}},
		}},
	}
}

func TestCreateDraftDefaultAndOverride(t *testing.T) {
	for _, test := range []struct {
		name      string
		body      any
		wantCount *int
	}{
		{name: "empty body", body: nil, wantCount: nil},
		{name: "empty object", body: map[string]any{}, wantCount: nil},
		{name: "override", body: map[string]any{"teamCount": 4}, wantCount: func() *int { count := 4; return &count }()},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakePlayerStore{createDraft: func(_ context.Context, count *int) (domain.DraftResult, error) {
				result := testDraftResult()
				if count != nil {
					result.TeamCount = *count
				}
				return result, nil
			}}
			response := requestPlayer(newRouter(fake), http.MethodPost, "/api/v1/drafts", test.body)
			if response.Code != http.StatusCreated {
				t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
			}
			if (fake.lastTeamCount == nil) != (test.wantCount == nil) || (test.wantCount != nil && *fake.lastTeamCount != *test.wantCount) {
				t.Errorf("team count = %v, want %v", fake.lastTeamCount, test.wantCount)
			}
			var result domain.DraftResult
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.ID != testDraftID || result.Teams[0].Players[0].Attributes.Goalkeeper != 20 {
				t.Errorf("result = %+v", result)
			}
		})
	}
}

func TestCreateDraftValidationAndAtomicFailure(t *testing.T) {
	t.Run("dynamic count range", func(t *testing.T) {
		fake := &fakePlayerStore{createDraft: func(context.Context, *int) (domain.DraftResult, error) {
			return domain.DraftResult{}, &domain.TeamCountError{Count: 10, PlayerCount: 9}
		}}
		response := requestPlayer(newRouter(fake), http.MethodPost, "/api/v1/drafts", map[string]any{"teamCount": 10})
		apiError := decodeAPIError(t, response)
		if response.Code != 400 || apiError.Code != "INVALID_TEAM_COUNT" || apiError.Message != "teamCount must be an integer between 2 and 9; received 10." || len(apiError.Fields) != 1 || apiError.Fields[0].Message != "teamCount must be an integer between 2 and 9." {
			t.Errorf("status = %d, error = %+v", response.Code, apiError)
		}
	})
	t.Run("insufficient players", func(t *testing.T) {
		fake := &fakePlayerStore{createDraft: func(context.Context, *int) (domain.DraftResult, error) {
			return domain.DraftResult{}, domain.ErrInsufficientPlayers
		}}
		response := requestPlayer(newRouter(fake), http.MethodPost, "/api/v1/drafts", map[string]any{})
		apiError := decodeAPIError(t, response)
		if response.Code != 400 || apiError.Code != "INSUFFICIENT_PLAYERS" || apiError.Message != "At least 2 players are required to generate teams." {
			t.Errorf("status = %d, error = %+v", response.Code, apiError)
		}
	})
	t.Run("atomic internal failure", func(t *testing.T) {
		fake := &fakePlayerStore{createDraft: func(context.Context, *int) (domain.DraftResult, error) {
			return domain.DraftResult{}, errors.New("private transaction SQL")
		}}
		response := requestPlayer(newRouter(fake), http.MethodPost, "/api/v1/drafts", map[string]any{})
		apiError := decodeAPIError(t, response)
		if response.Code != 500 || apiError.Code != CodeInternalError || strings.Contains(response.Body.String(), "private") {
			t.Errorf("status = %d, error = %+v", response.Code, apiError)
		}
	})
}

func TestCreateDraftRejectsInvalidJSON(t *testing.T) {
	for _, test := range []struct {
		name string
		body any
	}{
		{name: "malformed", body: `{"teamCount":`},
		{name: "unknown", body: map[string]any{"unknown": 3}},
		{name: "multiple", body: `{}{}"`},
		{name: "fractional", body: map[string]any{"teamCount": 2.5}},
		{name: "string", body: map[string]any{"teamCount": "3"}},
		{name: "null count", body: map[string]any{"teamCount": nil}},
		{name: "null body", body: "null"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := requestPlayer(newRouter(&fakePlayerStore{}), http.MethodPost, "/api/v1/drafts", test.body)
			if response.Code != 400 || decodeAPIError(t, response).Code != CodeInvalidJSON {
				t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestDraftHistoryAndDetail(t *testing.T) {
	result := testDraftResult()
	t.Run("empty history", func(t *testing.T) {
		response := requestPlayer(newRouter(&fakePlayerStore{}), http.MethodGet, "/api/v1/drafts", nil)
		if response.Code != 200 || strings.TrimSpace(response.Body.String()) != `{"drafts":[]}` {
			t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
		}
	})
	t.Run("history order and compact players", func(t *testing.T) {
		fake := &fakePlayerStore{listDrafts: func(context.Context) ([]domain.DraftHistoryEntry, error) {
			return []domain.DraftHistoryEntry{
				{ID: testDraftID, CreatedAt: result.CreatedAt, TeamCount: 1, Teams: []domain.HistoryTeam{{ID: "team", Number: 1, TotalStrength: 1510, Players: []domain.HistoryPlayer{{PlayerID: testPlayerID, Name: "Alex", Overall: 1510}}}}},
			}, nil
		}}
		response := requestPlayer(newRouter(fake), http.MethodGet, "/api/v1/drafts", nil)
		if response.Code != 200 || !strings.Contains(response.Body.String(), `"playerId"`) || strings.Contains(response.Body.String(), `"attributes"`) {
			t.Errorf("history response = %s", response.Body.String())
		}
	})
	t.Run("full detail", func(t *testing.T) {
		fake := &fakePlayerStore{getDraft: func(_ context.Context, id string) (domain.DraftResult, error) {
			if id != testDraftID {
				t.Errorf("ID = %s", id)
			}
			return result, nil
		}}
		response := requestPlayer(newRouter(fake), http.MethodGet, "/api/v1/drafts/"+testDraftID, nil)
		if response.Code != 200 || !strings.Contains(response.Body.String(), `"attributes"`) || !strings.Contains(response.Body.String(), `"goalkeeper":20`) {
			t.Errorf("detail response = %s", response.Body.String())
		}
	})
	t.Run("invalid UUID", func(t *testing.T) {
		response := requestPlayer(newRouter(&fakePlayerStore{}), http.MethodGet, "/api/v1/drafts/not-a-uuid", nil)
		if response.Code != 400 || decodeAPIError(t, response).Code != "INVALID_ID" {
			t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
		}
	})
	t.Run("not found", func(t *testing.T) {
		fake := &fakePlayerStore{getDraft: func(context.Context, string) (domain.DraftResult, error) {
			return domain.DraftResult{}, store.ErrDraftNotFound
		}}
		response := requestPlayer(newRouter(fake), http.MethodGet, "/api/v1/drafts/"+testDraftID, nil)
		apiError := decodeAPIError(t, response)
		if response.Code != 404 || apiError.Code != "NOT_FOUND" || apiError.Message != "Draft result not found." {
			t.Errorf("status = %d, error = %+v", response.Code, apiError)
		}
	})
}
