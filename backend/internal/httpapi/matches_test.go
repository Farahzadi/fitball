package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fitball/internal/domain"
	"fitball/internal/store"
)

const (
	matchTeamA  = "11111111-1111-4111-8111-111111111111"
	matchTeamB  = "22222222-2222-4222-8222-222222222222"
	matchTeamC  = "33333333-3333-4333-8333-333333333333"
	matchPlayer = "aaaaaaa1-aaaa-4aaa-8aaa-aaaaaaaaaaa1" // team A
	matchPlayB  = "bbbbbbb1-bbbb-4bbb-8bbb-bbbbbbbbbbb1" // team B
	matchPlayC  = "ccccccc1-cccc-4ccc-8ccc-ccccccccccc1" // team C
	testMatchID = "99999999-9999-4999-8999-999999999999"
)

// fakeMatchStore keeps matches in memory and applies the real domain types.
type fakeMatchStore struct {
	*fakePlayerStore
	draft   domain.DraftResult
	matches []domain.Match
	nextID  int
	failAll error
}

func newFakeMatchStore() *fakeMatchStore {
	draft := domain.DraftResult{ID: testDraftID, TeamCount: 3, Teams: []domain.Team{
		{ID: matchTeamA, Number: 1, Players: []domain.SnapshotPlayer{{PlayerID: matchPlayer, Name: "Alex"}}},
		{ID: matchTeamB, Number: 2, Players: []domain.SnapshotPlayer{{PlayerID: matchPlayB, Name: "Blake"}}},
		{ID: matchTeamC, Number: 3, Players: []domain.SnapshotPlayer{{PlayerID: matchPlayC, Name: "Casey"}}},
	}}
	fake := &fakeMatchStore{fakePlayerStore: &fakePlayerStore{}, draft: draft}
	fake.getDraft = func(_ context.Context, id string) (domain.DraftResult, error) {
		if id != testDraftID {
			return domain.DraftResult{}, store.ErrDraftNotFound
		}
		return draft, nil
	}
	return fake
}

func buildMatch(id string, input domain.MatchInput) domain.Match {
	match := domain.Match{ID: id, LoggedAt: time.Date(2026, 12, 20, 19, 41, 7, 120000000, time.UTC)}
	for index, side := range input.Sides {
		match.Sides[index] = domain.MatchSide{TeamID: side.TeamID, Score: side.Score}
		for _, scorer := range side.Scorers {
			match.Sides[index].Scorers = append(match.Sides[index].Scorers, domain.MatchScorer{PlayerID: scorer.PlayerID, Goals: scorer.Goals})
		}
	}
	return match
}

func (fake *fakeMatchStore) ListMatches(context.Context, string) ([]domain.Match, error) {
	if fake.failAll != nil {
		return nil, fake.failAll
	}
	return append([]domain.Match{}, fake.matches...), nil
}

func (fake *fakeMatchStore) CreateMatch(_ context.Context, _ string, input domain.MatchInput) error {
	if fake.failAll != nil {
		return fake.failAll
	}
	fake.nextID++
	id := testMatchID
	if fake.nextID > 1 {
		id = fmt.Sprintf("99999999-9999-4999-8999-%012d", fake.nextID)
	}
	fake.matches = append(fake.matches, buildMatch(id, input))
	return nil
}

func (fake *fakeMatchStore) find(matchID string) int {
	for index, match := range fake.matches {
		if match.ID == matchID {
			return index
		}
	}
	return -1
}

func (fake *fakeMatchStore) ReplaceMatch(_ context.Context, _, matchID string, input domain.MatchInput) error {
	index := fake.find(matchID)
	if index < 0 {
		return store.ErrMatchNotFound
	}
	replacement := buildMatch(matchID, input)
	replacement.LoggedAt = fake.matches[index].LoggedAt
	fake.matches[index] = replacement
	return nil
}

func (fake *fakeMatchStore) DeleteMatch(_ context.Context, _, matchID string) error {
	index := fake.find(matchID)
	if index < 0 {
		return store.ErrMatchNotFound
	}
	fake.matches = append(fake.matches[:index], fake.matches[index+1:]...)
	return nil
}

func matchesURL(suffix string) string { return "/api/v1/drafts/" + testDraftID + "/matches" + suffix }

func side(team string, score int, scorers ...map[string]any) map[string]any {
	list := []map[string]any{}
	list = append(list, scorers...)
	return map[string]any{"teamId": team, "score": score, "scorers": list}
}

func scorerBody(player string, goals int) map[string]any {
	return map[string]any{"playerId": player, "goals": goals}
}

func matchBody(a, b map[string]any) map[string]any {
	return map[string]any{"sides": []map[string]any{a, b}}
}

func decodeSession(t *testing.T, response *httptest.ResponseRecorder) domain.MatchSession {
	t.Helper()
	var session domain.MatchSession
	if err := json.Unmarshal(response.Body.Bytes(), &session); err != nil {
		t.Fatalf("decode session: %v (%s)", err, response.Body.String())
	}
	return session
}

func TestMatchRoutesSuccess(t *testing.T) {
	fake := newFakeMatchStore()
	router := newRouter(fake)

	empty := requestPlayer(router, http.MethodGet, matchesURL(""), nil)
	if empty.Code != 200 {
		t.Fatalf("GET status = %d, body = %s", empty.Code, empty.Body.String())
	}
	for _, field := range []string{`"matches":[]`, `"mostWins":[]`, `"mostLosses":[]`, `"topScorers":[]`} {
		if !strings.Contains(empty.Body.String(), field) {
			t.Errorf("empty session lacks %s: %s", field, empty.Body.String())
		}
	}
	if session := decodeSession(t, empty); len(session.Standings) != 3 {
		t.Errorf("standings = %d rows, want 3", len(session.Standings))
	}

	created := requestPlayer(router, http.MethodPost, matchesURL(""), matchBody(side(matchTeamA, 3), side(matchTeamB, 1)))
	if created.Code != 201 {
		t.Fatalf("POST status = %d, body = %s", created.Code, created.Body.String())
	}
	session := decodeSession(t, created)
	if len(session.Matches) != 1 || session.Matches[0].Number != 1 || session.Matches[0].Outcome != "a" {
		t.Fatalf("session = %+v", session)
	}
	if session.Matches[0].Sides[1].UnknownGoals != 1 || session.Matches[0].Sides[0].Scorers == nil {
		t.Errorf("match = %+v", session.Matches[0])
	}
	// FR-014: standings are recomputed in the write response.
	if top := session.Standings[0]; top.TeamNumber != 1 || top.Won != 1 || top.GoalsFor != 3 {
		t.Errorf("top standing = %+v", top)
	}
	if len(session.MostWins) != 1 || session.MostWins[0] != matchTeamA || len(session.MostLosses) != 1 || session.MostLosses[0] != matchTeamB {
		t.Errorf("highlights = %v / %v", session.MostWins, session.MostLosses)
	}

	updated := requestPlayer(router, http.MethodPut, matchesURL("/"+testMatchID), matchBody(side(matchTeamA, 1), side(matchTeamB, 1)))
	if updated.Code != 200 {
		t.Fatalf("PUT status = %d, body = %s", updated.Code, updated.Body.String())
	}
	session = decodeSession(t, updated)
	if session.Matches[0].Outcome != "draw" || len(session.MostWins) != 0 || len(session.MostLosses) != 0 {
		t.Errorf("after edit: %+v", session)
	}

	deleted := requestPlayer(router, http.MethodDelete, matchesURL("/"+testMatchID), nil)
	if deleted.Code != 200 || !strings.Contains(deleted.Body.String(), `"matches":[]`) {
		t.Fatalf("DELETE status = %d, body = %s", deleted.Code, deleted.Body.String())
	}
}

func TestMatchScorersInSession(t *testing.T) {
	router := newRouter(newFakeMatchStore())
	body := matchBody(
		side(matchTeamA, 3, scorerBody(matchPlayer, 2), scorerBody(matchPlayC, 1)),
		side(matchTeamB, 1))
	response := requestPlayer(router, http.MethodPost, matchesURL(""), body)
	if response.Code != 201 {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	session := decodeSession(t, response)
	scorers := session.Matches[0].Sides[0].Scorers
	if len(scorers) != 2 || scorers[0].Name != "Alex" || scorers[0].DraftedTeamNumber != 1 || scorers[1].DraftedTeamNumber != 3 {
		t.Errorf("scorers = %+v", scorers)
	}
	if session.Matches[0].Sides[1].UnknownGoals != 1 {
		t.Errorf("unknownGoals = %d", session.Matches[0].Sides[1].UnknownGoals)
	}
	if len(session.TopScorers) != 2 || session.TopScorers[0].Name != "Alex" || session.TopScorers[0].Goals != 2 {
		t.Errorf("topScorers = %+v", session.TopScorers)
	}
}

func TestMatchScorersAreOptional(t *testing.T) {
	router := newRouter(newFakeMatchStore())
	body := `{"sides":[{"teamId":"` + matchTeamA + `","score":2},{"teamId":"` + matchTeamB + `","score":0}]}`
	if response := requestPlayer(router, http.MethodPost, matchesURL(""), body); response.Code != 201 {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestMatchRoutesRejectInvalidIDs(t *testing.T) {
	router := newRouter(newFakeMatchStore())
	valid := matchBody(side(matchTeamA, 1), side(matchTeamB, 0))
	cases := []struct{ method, target string }{
		{http.MethodGet, "/api/v1/drafts/not-a-uuid/matches"},
		{http.MethodPost, "/api/v1/drafts/not-a-uuid/matches"},
		{http.MethodPut, matchesURL("/not-a-uuid")},
		{http.MethodDelete, matchesURL("/not-a-uuid")},
		{http.MethodGet, "/api/v1/drafts/" + strings.ToUpper(testDraftID) + "/matches"},
	}
	for _, test := range cases {
		response := requestPlayer(router, test.method, test.target, valid)
		if response.Code != 400 || decodeAPIError(t, response).Code != "INVALID_ID" {
			t.Errorf("%s %s: status = %d, body = %s", test.method, test.target, response.Code, response.Body.String())
		}
	}
}

func TestMatchRoutesRejectInvalidJSON(t *testing.T) {
	router := newRouter(newFakeMatchStore())
	a, b := `"`+matchTeamA+`"`, `"`+matchTeamB+`"`
	bodies := map[string]string{
		"fractional score":  `{"sides":[{"teamId":` + a + `,"score":1.5},{"teamId":` + b + `,"score":0}]}`,
		"string score":      `{"sides":[{"teamId":` + a + `,"score":"3"},{"teamId":` + b + `,"score":0}]}`,
		"null score":        `{"sides":[{"teamId":` + a + `,"score":null},{"teamId":` + b + `,"score":0}]}`,
		"missing score":     `{"sides":[{"teamId":` + a + `},{"teamId":` + b + `,"score":0}]}`,
		"missing sides":     `{}`,
		"null sides":        `{"sides":null}`,
		"unknown field":     `{"sides":[],"extra":1}`,
		"unknown side key":  `{"sides":[{"teamId":` + a + `,"score":1,"x":1},{"teamId":` + b + `,"score":0}]}`,
		"missing team":      `{"sides":[{"score":1},{"teamId":` + b + `,"score":0}]}`,
		"fractional goals":  `{"sides":[{"teamId":` + a + `,"score":3,"scorers":[{"playerId":"` + matchPlayer + `","goals":1.5}]},{"teamId":` + b + `,"score":0}]}`,
		"string goals":      `{"sides":[{"teamId":` + a + `,"score":3,"scorers":[{"playerId":"` + matchPlayer + `","goals":"2"}]},{"teamId":` + b + `,"score":0}]}`,
		"missing player id": `{"sides":[{"teamId":` + a + `,"score":3,"scorers":[{"goals":1}]},{"teamId":` + b + `,"score":0}]}`,
		"malformed":         `{"sides":`,
	}
	for name, body := range bodies {
		for _, method := range []string{http.MethodPost, http.MethodPut} {
			target := matchesURL("")
			if method == http.MethodPut {
				target = matchesURL("/" + testMatchID)
			}
			response := requestPlayer(router, method, target, body)
			if response.Code != 400 || decodeAPIError(t, response).Code != "INVALID_JSON" {
				t.Errorf("%s %s: status = %d, body = %s", method, name, response.Code, response.Body.String())
			}
		}
	}
}

func TestMatchRoutesReportEveryValidationFailure(t *testing.T) {
	fake := newFakeMatchStore()
	router := newRouter(fake)
	body := matchBody(
		side(matchTeamA, 1, scorerBody(matchPlayer, 1), scorerBody(matchPlayer, 1), scorerBody("zzzzzzzz-zzzz-4zzz-8zzz-zzzzzzzzzzzz", 1)),
		side(matchTeamB, 100, scorerBody(matchPlayer, 1)))
	response := requestPlayer(router, http.MethodPost, matchesURL(""), body)
	apiError := decodeAPIError(t, response)
	if response.Code != 400 || apiError.Code != "VALIDATION_ERROR" {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	got := map[string]string{}
	for _, field := range apiError.Fields {
		got[field.Field] = field.Message
	}
	want := map[string]string{
		"sides[0].scorers[1].playerId": "Player is already listed for this team.",
		"sides[0].scorers[2].playerId": "Player is not part of this draft.",
		"sides[0].scorers":             "Assigned goals cannot exceed the team's score.",
		"sides[1].score":               "Score must be a whole number from 0 to 99.",
		"sides[1].scorers[0].playerId": "A player can only score for one side in a match.",
	}
	for path, message := range want {
		if got[path] != message {
			t.Errorf("%s = %q, want %q (all: %v)", path, got[path], message, got)
		}
	}
	if len(fake.matches) != 0 {
		t.Error("nothing may be written on a validation error")
	}

	same := requestPlayer(router, http.MethodPost, matchesURL(""), matchBody(side(matchTeamA, 1), side(matchTeamA, 1)))
	if fields := decodeAPIError(t, same).Fields; same.Code != 400 || len(fields) != 1 || fields[0].Field != "sides[1].teamId" {
		t.Errorf("same team: status = %d, body = %s", same.Code, same.Body.String())
	}
	three := requestPlayer(router, http.MethodPost, matchesURL(""), map[string]any{"sides": []map[string]any{side(matchTeamA, 1), side(matchTeamB, 1), side(matchTeamC, 1)}})
	if fields := decodeAPIError(t, three).Fields; three.Code != 400 || len(fields) != 1 || fields[0].Field != "sides" {
		t.Errorf("three sides: status = %d, body = %s", three.Code, three.Body.String())
	}
}

func TestMatchRoutesNotFound(t *testing.T) {
	router := newRouter(newFakeMatchStore())
	body := matchBody(side(matchTeamA, 1), side(matchTeamB, 0))
	other := "/api/v1/drafts/00000000-0000-4000-8000-000000000000/matches"
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		response := requestPlayer(router, method, other, body)
		if response.Code != 404 || decodeAPIError(t, response).Code != "NOT_FOUND" {
			t.Errorf("%s unknown draft: status = %d, body = %s", method, response.Code, response.Body.String())
		}
	}
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		response := requestPlayer(router, method, matchesURL("/"+testMatchID), body)
		if response.Code != 404 || decodeAPIError(t, response).Code != "MATCH_NOT_FOUND" {
			t.Errorf("%s unknown match: status = %d, body = %s", method, response.Code, response.Body.String())
		}
		response = requestPlayer(router, method, other+"/"+testMatchID, body)
		if response.Code != 404 || decodeAPIError(t, response).Code != "NOT_FOUND" {
			t.Errorf("%s unknown draft: status = %d, body = %s", method, response.Code, response.Body.String())
		}
	}
}

func TestMatchRoutesRequireJSONContentType(t *testing.T) {
	router := newRouter(newFakeMatchStore())
	request := httptest.NewRequest(http.MethodPost, matchesURL(""), strings.NewReader(`{"sides":[]}`))
	request.Header.Set("Content-Type", "text/plain")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != 415 {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestMatchRoutesHideStoreFailures(t *testing.T) {
	fake := newFakeMatchStore()
	fake.failAll = fmt.Errorf("connection to 10.0.0.1 refused")
	router := newRouter(fake)
	for _, test := range []struct {
		method, target string
		body           any
	}{
		{http.MethodGet, matchesURL(""), nil},
		{http.MethodPost, matchesURL(""), matchBody(side(matchTeamA, 1), side(matchTeamB, 0))},
	} {
		response := requestPlayer(router, test.method, test.target, test.body)
		if response.Code != 500 || strings.Contains(response.Body.String(), "10.0.0.1") {
			t.Errorf("%s: status = %d, body = %s", test.method, response.Code, response.Body.String())
		}
	}
}

func TestDraftPayloadsDoNotIncludeMatches(t *testing.T) {
	result := testDraftResult()
	fake := &fakePlayerStore{
		getDraft: func(context.Context, string) (domain.DraftResult, error) { return result, nil },
		listDrafts: func(context.Context) ([]domain.DraftHistoryEntry, error) {
			return []domain.DraftHistoryEntry{{ID: testDraftID, CreatedAt: result.CreatedAt, TeamCount: 1, Teams: []domain.HistoryTeam{}}}, nil
		},
	}
	router := newRouter(fake)
	for _, target := range []string{"/api/v1/drafts", "/api/v1/drafts/" + testDraftID} {
		body := requestPlayer(router, http.MethodGet, target, nil).Body.String()
		for _, forbidden := range []string{"match", "standing", "topScorers"} {
			if strings.Contains(strings.ToLower(body), strings.ToLower(forbidden)) {
				t.Errorf("%s response mentions %q: %s", target, forbidden, body)
			}
		}
	}
}
