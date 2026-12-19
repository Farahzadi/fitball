package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fitball/internal/domain"
	"fitball/internal/store"
)

const testDraftID = "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9"

func (fake *fakePlayerStore) PlayersByIDs(ctx context.Context, ids []string) ([]domain.Player, error) {
	if fake.playersByIDs == nil {
		return nil, errors.New("unexpected PlayersByIDs call")
	}
	return fake.playersByIDs(ctx, ids)
}

func (fake *fakePlayerStore) SaveDraft(ctx context.Context, teamCount int, teams []domain.AssignmentTeam) (domain.DraftResult, error) {
	fake.saveCalls++
	if fake.saveDraft == nil {
		return domain.DraftResult{}, errors.New("unexpected SaveDraft call")
	}
	return fake.saveDraft(ctx, teamCount, teams)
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

func poolPlayers(count int) []domain.Player {
	players := make([]domain.Player, count)
	for index := range players {
		value := 10 - index%10
		attributes := domain.Attributes{Strength: value, Speed: value, Stamina: value, Dribble: value,
			Shooting: value, Passing: value, Intelligence: value, Defence: value, Goalkeeper: value}
		players[index] = domain.Player{
			ID:         fmt.Sprintf("00000000-0000-4000-8000-%012d", index),
			Name:       fmt.Sprintf("P%d", index),
			Attributes: attributes,
			Overall:    attributes.Overall(),
		}
	}
	return players
}

func poolStore(players []domain.Player) *fakePlayerStore {
	byID := make(map[string]domain.Player, len(players))
	for _, player := range players {
		byID[player.ID] = player
	}
	return &fakePlayerStore{
		getTeamCount: func(context.Context) (int, error) { return 3, nil },
		playersByIDs: func(_ context.Context, ids []string) ([]domain.Player, error) {
			found := make([]domain.Player, 0, len(ids))
			var unknown []string
			for _, id := range ids {
				player, ok := byID[id]
				if !ok {
					unknown = append(unknown, id)
					continue
				}
				found = append(found, player)
			}
			if len(unknown) > 0 {
				return nil, &domain.UnknownPlayersError{PlayerIDs: unknown}
			}
			return found, nil
		},
	}
}

func playerIDs(players []domain.Player) []string {
	ids := make([]string, len(players))
	for index, player := range players {
		ids[index] = player.ID
	}
	return ids
}

func decodePreview(t *testing.T, response *httptest.ResponseRecorder) domain.DraftPreview {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var preview domain.DraftPreview
	if err := json.Unmarshal(response.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	return preview
}

func TestPreviewDraftUsesSelectedPlayersAndWritesNothing(t *testing.T) {
	pool := poolPlayers(12)
	selected := pool[:9]
	fake := poolStore(pool)
	router := newRouter(fake)
	response := requestPlayer(router, http.MethodPost, "/api/v1/drafts/preview", map[string]any{"playerIds": playerIDs(selected), "teamCount": 3})
	preview := decodePreview(t, response)
	if preview.TeamCount != 3 || len(preview.Teams) != 3 || preview.GeneratedAt.IsZero() {
		t.Fatalf("preview = %+v", preview)
	}
	seen := map[string]bool{}
	for _, team := range preview.Teams {
		if len(team.Players) != 3 {
			t.Errorf("team %d size = %d", team.Number, len(team.Players))
		}
		for _, player := range team.Players {
			seen[player.PlayerID] = true
			if player.Seed == nil {
				t.Errorf("player %s has no seed", player.PlayerID)
			}
		}
	}
	for _, player := range selected {
		if !seen[player.ID] {
			t.Errorf("selected player %s missing", player.ID)
		}
	}
	if len(seen) != 9 || fake.saveCalls != 0 {
		t.Errorf("seen %d players, save calls %d", len(seen), fake.saveCalls)
	}
	if !strings.Contains(response.Body.String(), `"balanceWithinLimit"`) || strings.Contains(response.Body.String(), `"id"`) {
		t.Errorf("unexpected preview shape: %s", response.Body.String())
	}
}

func TestPreviewDraftDefaultCountAndRandomness(t *testing.T) {
	pool := poolPlayers(12)
	fake := poolStore(pool)
	router := newRouter(fake)
	keys := map[string]bool{}
	for attempt := 0; attempt < 10; attempt++ {
		response := requestPlayer(router, http.MethodPost, "/api/v1/drafts/preview", map[string]any{"playerIds": playerIDs(pool)})
		preview := decodePreview(t, response)
		if preview.TeamCount != 3 {
			t.Fatalf("default team count = %d", preview.TeamCount)
		}
		key := ""
		for _, team := range preview.Teams {
			for _, player := range team.Players {
				key += player.PlayerID
			}
			key += "|"
		}
		keys[key] = true
	}
	if len(keys) < 2 {
		t.Error("10 previews were identical")
	}
}

func TestPreviewDraftRejections(t *testing.T) {
	pool := poolPlayers(4)
	ids := playerIDs(pool)
	unknownID := "ffffffff-0000-4000-8000-000000000000"
	tests := []struct {
		name      string
		body      any
		status    int
		code      string
		message   string
		wantField string
	}{
		{name: "empty body", body: nil, status: 400, code: CodeInvalidJSON},
		{name: "missing ids", body: map[string]any{"teamCount": 2}, status: 400, code: CodeInvalidJSON},
		{name: "null ids", body: map[string]any{"playerIds": nil}, status: 400, code: CodeInvalidJSON},
		{name: "ids not strings", body: map[string]any{"playerIds": []int{1, 2}}, status: 400, code: CodeInvalidJSON},
		{name: "fractional count", body: map[string]any{"playerIds": ids, "teamCount": 2.5}, status: 400, code: CodeInvalidJSON},
		{name: "unknown field", body: map[string]any{"playerIds": ids, "extra": 1}, status: 400, code: CodeInvalidJSON},
		{name: "bad uuid", body: map[string]any{"playerIds": []string{ids[0], "nope"}}, status: 400, code: CodeValidationError, wantField: "playerIds[1]"},
		{name: "duplicate", body: map[string]any{"playerIds": []string{ids[0], ids[1], ids[0]}}, status: 400, code: CodeValidationError, wantField: "playerIds[2]"},
		{name: "one selected", body: map[string]any{"playerIds": ids[:1], "teamCount": 2}, status: 400, code: "INSUFFICIENT_PLAYERS", message: insufficientSelectionMessage},
		{name: "count above selection", body: map[string]any{"playerIds": ids[:3], "teamCount": 4}, status: 400, code: "INVALID_TEAM_COUNT", message: "teamCount must be an integer between 2 and 3; received 4."},
		{name: "unknown player", body: map[string]any{"playerIds": []string{ids[0], unknownID}, "teamCount": 2}, status: 400, code: codeUnknownPlayer, wantField: "playerIds[1]"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := requestPlayer(newRouter(poolStore(pool)), http.MethodPost, "/api/v1/drafts/preview", test.body)
			apiError := decodeAPIError(t, response)
			if response.Code != test.status || apiError.Code != test.code {
				t.Fatalf("status = %d, error = %+v", response.Code, apiError)
			}
			if test.message != "" && apiError.Message != test.message {
				t.Errorf("message = %q", apiError.Message)
			}
			if test.wantField != "" && (len(apiError.Fields) == 0 || apiError.Fields[0].Field != test.wantField) {
				t.Errorf("fields = %+v, want %s", apiError.Fields, test.wantField)
			}
		})
	}
}

func previewBody(t *testing.T, router http.Handler, ids []string, teamCount int) map[string]any {
	t.Helper()
	preview := decodePreview(t, requestPlayer(router, http.MethodPost, "/api/v1/drafts/preview", map[string]any{"playerIds": ids, "teamCount": teamCount}))
	teams := make([]map[string]any, 0, len(preview.Teams))
	for _, team := range preview.Teams {
		players := make([]map[string]any, 0, len(team.Players))
		for _, player := range team.Players {
			players = append(players, map[string]any{"playerId": player.PlayerID, "seed": *player.Seed, "attributes": player.Attributes})
		}
		teams = append(teams, map[string]any{"number": team.Number, "players": players})
	}
	return map[string]any{"teamCount": preview.TeamCount, "teams": teams}
}

func TestSaveDraftStoresPreviewUnchanged(t *testing.T) {
	pool := poolPlayers(7)
	fake := poolStore(pool)
	router := newRouter(fake)
	body := previewBody(t, router, playerIDs(pool), 3)
	var savedTeams []domain.AssignmentTeam
	fake.saveDraft = func(_ context.Context, teamCount int, teams []domain.AssignmentTeam) (domain.DraftResult, error) {
		savedTeams = teams
		result := testDraftResult()
		result.TeamCount = teamCount
		return result, nil
	}
	response := requestPlayer(router, http.MethodPost, "/api/v1/drafts", body)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	submitted := body["teams"].([]map[string]any)
	if len(savedTeams) != len(submitted) {
		t.Fatalf("saved %d teams", len(savedTeams))
	}
	for index, team := range savedTeams {
		players := submitted[index]["players"].([]map[string]any)
		if team.Number != submitted[index]["number"] || len(team.Players) != len(players) {
			t.Fatalf("team %d changed: %+v", index, team)
		}
		for playerIndex, player := range team.Players {
			if player.PlayerID != players[playerIndex]["playerId"] || player.Seed != players[playerIndex]["seed"] {
				t.Errorf("player changed: %+v", player)
			}
		}
	}
}

func TestSaveDraftRejections(t *testing.T) {
	pool := poolPlayers(7)
	setup := func() (*fakePlayerStore, http.Handler, map[string]any) {
		fake := poolStore(pool)
		router := newRouter(fake)
		return fake, router, previewBody(t, router, playerIDs(pool), 3)
	}
	firstPlayer := func(body map[string]any) map[string]any {
		return body["teams"].([]map[string]any)[0]["players"].([]map[string]any)[0]
	}
	tests := []struct {
		name   string
		change func(map[string]any) any
		store  func(context.Context, int, []domain.AssignmentTeam) (domain.DraftResult, error)
		status int
		code   string
	}{
		{name: "empty body", change: func(map[string]any) any { return nil }, status: 400, code: CodeInvalidJSON},
		{name: "old generate body", change: func(map[string]any) any { return map[string]any{"teamCount": 3} }, status: 400, code: CodeInvalidJSON},
		{name: "missing seed", change: func(body map[string]any) any {
			delete(firstPlayer(body), "seed")
			return body
		}, status: 400, code: CodeInvalidJSON},
		{name: "bad uuid", change: func(body map[string]any) any {
			firstPlayer(body)["playerId"] = "nope"
			return body
		}, status: 400, code: CodeValidationError},
		{name: "team count above players", change: func(body map[string]any) any {
			body["teamCount"] = 8
			return body
		}, status: 400, code: "INVALID_TEAM_COUNT"},
		{name: "seed structure", change: func(body map[string]any) any {
			firstPlayer(body)["seed"] = 2
			return body
		}, status: 400, code: codeInvalidDraft},
		{name: "unknown player", change: func(body map[string]any) any { return body }, store: func(_ context.Context, _ int, teams []domain.AssignmentTeam) (domain.DraftResult, error) {
			return domain.DraftResult{}, &domain.UnknownPlayersError{PlayerIDs: []string{teams[0].Players[0].PlayerID}}
		}, status: 400, code: codeUnknownPlayer},
		{name: "stale", change: func(body map[string]any) any { return body }, store: func(_ context.Context, _ int, teams []domain.AssignmentTeam) (domain.DraftResult, error) {
			return domain.DraftResult{}, &domain.StalePreviewError{PlayerIDs: []string{teams[0].Players[0].PlayerID}}
		}, status: 409, code: codeStalePreview},
		{name: "internal", change: func(body map[string]any) any { return body }, store: func(context.Context, int, []domain.AssignmentTeam) (domain.DraftResult, error) {
			return domain.DraftResult{}, errors.New("private transaction SQL")
		}, status: 500, code: CodeInternalError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake, router, body := setup()
			fake.saveDraft = test.store
			response := requestPlayer(router, http.MethodPost, "/api/v1/drafts", test.change(body))
			apiError := decodeAPIError(t, response)
			if response.Code != test.status || apiError.Code != test.code || strings.Contains(response.Body.String(), "private") {
				t.Errorf("status = %d, error = %+v", response.Code, apiError)
			}
			if test.store == nil && fake.saveCalls != 0 {
				t.Error("store was called for an invalid request")
			}
			if test.code == codeStalePreview && (len(apiError.Fields) != 1 || apiError.Message != staleMessage) {
				t.Errorf("stale error = %+v", apiError)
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
				{ID: testDraftID, CreatedAt: result.CreatedAt, TeamCount: 1, Teams: []domain.HistoryTeam{{ID: "team", Number: 1, TotalStrength: 6.1, Players: []domain.HistoryPlayer{{PlayerID: testPlayerID, Name: "Alex", Overall: 6.1}}}}},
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
		if response.Code != 200 || !strings.Contains(response.Body.String(), `"attributes"`) || !strings.Contains(response.Body.String(), `"goalkeeper":2`) {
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
