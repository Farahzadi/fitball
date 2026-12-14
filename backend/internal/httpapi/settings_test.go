package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"fitball/internal/domain"
)

func (fake *fakePlayerStore) GetTeamCount(ctx context.Context) (int, error) {
	if fake.getTeamCount == nil {
		return 3, nil
	}
	return fake.getTeamCount(ctx)
}

func (fake *fakePlayerStore) UpdateTeamCount(ctx context.Context, count int) (int, error) {
	fake.lastSettingsCount = count
	if fake.updateTeamCount == nil {
		return 0, errors.New("unexpected UpdateTeamCount call")
	}
	return fake.updateTeamCount(ctx, count)
}

func TestGetDefaultTeamCount(t *testing.T) {
	response := requestPlayer(newRouter(&fakePlayerStore{}), http.MethodGet, "/api/v1/settings/team-count", nil)
	if response.Code != 200 || strings.TrimSpace(response.Body.String()) != `{"teamCount":3}` {
		t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestUpdateDefaultTeamCount(t *testing.T) {
	stored := 3
	fake := &fakePlayerStore{updateTeamCount: func(_ context.Context, count int) (int, error) {
		if count < 2 || count > 9 {
			return 0, &domain.TeamCountError{Count: count, PlayerCount: 9}
		}
		stored = count
		return stored, nil
	}}
	response := requestPlayer(newRouter(fake), http.MethodPut, "/api/v1/settings/team-count", map[string]any{"teamCount": 4})
	if response.Code != 200 || strings.TrimSpace(response.Body.String()) != `{"teamCount":4}` || stored != 4 {
		t.Errorf("status = %d, body = %s, stored = %d", response.Code, response.Body.String(), stored)
	}
	for _, count := range []int{0, 1, -1, 10} {
		response = requestPlayer(newRouter(fake), http.MethodPut, "/api/v1/settings/team-count", map[string]any{"teamCount": count})
		apiError := decodeAPIError(t, response)
		if response.Code != 400 || apiError.Code != "INVALID_TEAM_COUNT" || len(apiError.Fields) != 1 || apiError.Fields[0].Message != "teamCount must be an integer between 2 and 9." {
			t.Errorf("count %d: status = %d, error = %+v", count, response.Code, apiError)
		}
	}
	if stored != 4 {
		t.Errorf("invalid updates changed stored default to %d", stored)
	}
}

func TestUpdateDefaultTeamCountErrors(t *testing.T) {
	t.Run("insufficient players", func(t *testing.T) {
		fake := &fakePlayerStore{updateTeamCount: func(context.Context, int) (int, error) {
			return 0, domain.ErrInsufficientPlayers
		}}
		response := requestPlayer(newRouter(fake), http.MethodPut, "/api/v1/settings/team-count", map[string]any{"teamCount": 2})
		if response.Code != 400 || decodeAPIError(t, response).Code != "INSUFFICIENT_PLAYERS" {
			t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
		}
	})
	t.Run("safe internal error", func(t *testing.T) {
		fake := &fakePlayerStore{updateTeamCount: func(context.Context, int) (int, error) {
			return 0, errors.New("private settings SQL")
		}}
		response := requestPlayer(newRouter(fake), http.MethodPut, "/api/v1/settings/team-count", map[string]any{"teamCount": 2})
		if response.Code != 500 || decodeAPIError(t, response).Code != CodeInternalError || strings.Contains(response.Body.String(), "private") {
			t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
		}
	})
}

func TestUpdateDefaultTeamCountRejectsInvalidJSON(t *testing.T) {
	for _, test := range []struct {
		name string
		body any
	}{
		{name: "missing", body: map[string]any{}},
		{name: "malformed", body: `{"teamCount":`},
		{name: "fractional", body: map[string]any{"teamCount": 2.5}},
		{name: "string", body: map[string]any{"teamCount": "3"}},
		{name: "null", body: map[string]any{"teamCount": nil}},
		{name: "unknown", body: map[string]any{"teamCount": 3, "extra": true}},
		{name: "multiple", body: `{"teamCount":3}{"teamCount":4}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakePlayerStore{}
			response := requestPlayer(newRouter(fake), http.MethodPut, "/api/v1/settings/team-count", test.body)
			if response.Code != 400 || decodeAPIError(t, response).Code != CodeInvalidJSON || fake.lastSettingsCount != 0 {
				t.Errorf("status = %d, body = %s, calls = %d", response.Code, response.Body.String(), fake.lastSettingsCount)
			}
		})
	}
}
