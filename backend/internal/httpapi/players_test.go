package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fitball/internal/domain"
	"fitball/internal/store"
)

const testPlayerID = "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f"

type fakePlayerStore struct {
	createPlayer      func(context.Context, domain.PlayerInput) (domain.Player, error)
	listPlayers       func(context.Context) ([]domain.Player, error)
	updatePlayer      func(context.Context, string, domain.PlayerInput) (domain.Player, error)
	playersByIDs      func(context.Context, []string) ([]domain.Player, error)
	saveDraft         func(context.Context, int, []domain.AssignmentTeam) (domain.DraftResult, error)
	getDraft          func(context.Context, string) (domain.DraftResult, error)
	listDrafts        func(context.Context) ([]domain.DraftHistoryEntry, error)
	getTeamCount      func(context.Context) (int, error)
	updateTeamCount   func(context.Context, int) (int, error)
	saveCalls         int
	lastSettingsCount int
	createCalls       int
	updateCalls       int
	lastInput         domain.PlayerInput
	lastUpdateID      string
}

func (fake *fakePlayerStore) CreatePlayer(ctx context.Context, input domain.PlayerInput) (domain.Player, error) {
	fake.createCalls++
	fake.lastInput = input
	if fake.createPlayer == nil {
		return domain.Player{}, errors.New("unexpected CreatePlayer call")
	}
	return fake.createPlayer(ctx, input)
}

func (fake *fakePlayerStore) ListPlayers(ctx context.Context) ([]domain.Player, error) {
	if fake.listPlayers == nil {
		return []domain.Player{}, nil
	}
	return fake.listPlayers(ctx)
}

func (fake *fakePlayerStore) UpdatePlayer(ctx context.Context, id string, input domain.PlayerInput) (domain.Player, error) {
	fake.updateCalls++
	fake.lastUpdateID = id
	fake.lastInput = input
	if fake.updatePlayer == nil {
		return domain.Player{}, errors.New("unexpected UpdatePlayer call")
	}
	return fake.updatePlayer(ctx, id, input)
}

func testAttributes() map[string]any {
	return map[string]any{
		"strength": 5, "speed": 6, "stamina": 5,
		"dribble": 6, "shooting": 7, "passing": 6,
		"intelligence": 7, "defence": 8, "goalkeeper": 2,
	}
}

func testPlayerBody() map[string]any {
	return map[string]any{"name": "Alex", "attributes": testAttributes()}
}

func testDomainInput() domain.PlayerInput {
	return domain.PlayerInput{
		Name: "Alex",
		Attributes: domain.Attributes{
			Strength: 5, Speed: 6, Stamina: 5, Dribble: 6, Shooting: 7,
			Passing: 6, Intelligence: 7, Defence: 8, Goalkeeper: 2,
		},
	}
}

func testPersistedPlayer() domain.Player {
	input := testDomainInput()
	return domain.Player{ID: testPlayerID, Name: input.Name, Attributes: input.Attributes, Overall: 6.1}
}

func requestPlayer(router http.Handler, method, target string, body any) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	switch value := body.(type) {
	case nil:
		reader = bytes.NewReader(nil)
	case string:
		reader = bytes.NewReader([]byte(value))
	default:
		encoded, _ := json.Marshal(value)
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, target, reader)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func decodeAPIError(t *testing.T, response *httptest.ResponseRecorder) APIError {
	t.Helper()
	var envelope ErrorEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error response: %v; body = %s", err, response.Body.String())
	}
	return envelope.Error
}

func TestCreatePlayerSuccess(t *testing.T) {
	fake := &fakePlayerStore{}
	fake.createPlayer = func(_ context.Context, input domain.PlayerInput) (domain.Player, error) {
		return domain.Player{ID: testPlayerID, Name: input.Name, Attributes: input.Attributes, Overall: input.Attributes.Overall()}, nil
	}
	body := testPlayerBody()
	body["name"] = "  Alex\t "
	response := requestPlayer(newRouter(fake), http.MethodPost, "/api/v1/players", body)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body = %s", response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	if fake.createCalls != 1 || fake.lastInput.Name != "Alex" {
		t.Errorf("CreatePlayer calls = %d, input = %+v", fake.createCalls, fake.lastInput)
	}
	var player domain.Player
	if err := json.Unmarshal(response.Body.Bytes(), &player); err != nil {
		t.Fatal(err)
	}
	if player.ID != testPlayerID || player.Name != "Alex" || player.Overall != 6.1 {
		t.Errorf("created player = %+v", player)
	}
	if !strings.Contains(response.Body.String(), `"overall":6.1`) {
		t.Errorf("overall not serialized as JSON number: %s", response.Body.String())
	}
}

func TestCreatePlayerSerializesIntegralOverallWithoutTrailingZero(t *testing.T) {
	fake := &fakePlayerStore{}
	fake.createPlayer = func(_ context.Context, input domain.PlayerInput) (domain.Player, error) {
		return domain.Player{ID: testPlayerID, Name: input.Name, Attributes: input.Attributes, Overall: input.Attributes.Overall()}, nil
	}
	body := testPlayerBody()
	attributes := body["attributes"].(map[string]any)
	for name := range attributes {
		attributes[name] = 5
	}
	response := requestPlayer(newRouter(fake), http.MethodPost, "/api/v1/players", body)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body = %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"overall":5`) || strings.Contains(response.Body.String(), `"overall":5.0`) {
		t.Errorf("integral overall serialized with trailing zero: %s", response.Body.String())
	}
}

func TestListPlayers(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		response := requestPlayer(newRouter(&fakePlayerStore{}), http.MethodGet, "/api/v1/players", nil)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", response.Code)
		}
		if got := strings.TrimSpace(response.Body.String()); got != `{"players":[]}` {
			t.Errorf("body = %s, want empty players array", got)
		}
	})

	t.Run("persisted values", func(t *testing.T) {
		fake := &fakePlayerStore{listPlayers: func(context.Context) ([]domain.Player, error) {
			return []domain.Player{testPersistedPlayer()}, nil
		}}
		response := requestPlayer(newRouter(fake), http.MethodGet, "/api/v1/players", nil)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", response.Code)
		}
		var body struct {
			Players []domain.Player `json:"players"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Players) != 1 || body.Players[0].Overall != 6.1 || body.Players[0].Attributes.Defence != 8 {
			t.Errorf("players = %+v", body.Players)
		}
	})
}

func TestCreatePlayerRejectsEveryInvalidAttributeClass(t *testing.T) {
	attributeNames := []string{"strength", "speed", "stamina", "dribble", "shooting", "passing", "intelligence", "defence", "goalkeeper"}
	classes := []struct {
		name  string
		value any
	}{
		{name: "missing"},
		{name: "fractional", value: 1.5},
		{name: "string", value: "5"},
		{name: "null", value: nil},
		{name: "below range", value: 0},
		{name: "above range", value: 11},
	}
	for _, attributeName := range attributeNames {
		for _, class := range classes {
			t.Run(attributeName+"/"+class.name, func(t *testing.T) {
				fake := &fakePlayerStore{}
				body := testPlayerBody()
				attributes := body["attributes"].(map[string]any)
				if class.name == "missing" {
					delete(attributes, attributeName)
				} else {
					attributes[attributeName] = class.value
				}
				response := requestPlayer(newRouter(fake), http.MethodPost, "/api/v1/players", body)
				if response.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400; body = %s", response.Code, response.Body.String())
				}
				apiError := decodeAPIError(t, response)
				if apiError.Code != CodeValidationError || apiError.Message != "One or more fields are invalid." {
					t.Errorf("error = %+v", apiError)
				}
				wantField := "attributes." + attributeName
				wantMessage := fmt.Sprintf("%s must be an integer between 1 and 10.", attributeName)
				if len(apiError.Fields) != 1 || apiError.Fields[0].Field != wantField || apiError.Fields[0].Message != wantMessage {
					t.Errorf("fields = %+v, want %s: %s", apiError.Fields, wantField, wantMessage)
				}
				if fake.createCalls != 0 {
					t.Errorf("CreatePlayer called %d times for invalid input", fake.createCalls)
				}
			})
		}
	}
}

func TestCreatePlayerRejectsBlankNames(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "missing", mutate: func(body map[string]any) { delete(body, "name") }},
		{name: "empty", mutate: func(body map[string]any) { body["name"] = "" }},
		{name: "whitespace", mutate: func(body map[string]any) { body["name"] = " \n\t " }},
		{name: "null", mutate: func(body map[string]any) { body["name"] = nil }},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakePlayerStore{}
			body := testPlayerBody()
			test.mutate(body)
			response := requestPlayer(newRouter(fake), http.MethodPost, "/api/v1/players", body)
			apiError := decodeAPIError(t, response)
			if response.Code != http.StatusBadRequest || apiError.Code != CodeValidationError {
				t.Errorf("status = %d, error = %+v", response.Code, apiError)
			}
			if len(apiError.Fields) != 1 || apiError.Fields[0].Field != "name" || apiError.Fields[0].Message != "name must not be blank." {
				t.Errorf("fields = %+v", apiError.Fields)
			}
			if fake.createCalls != 0 {
				t.Error("invalid blank name reached store")
			}
		})
	}
}

func TestCreatePlayerRejectsInvalidJSON(t *testing.T) {
	valid, _ := json.Marshal(testPlayerBody())
	unknownTopLevel := testPlayerBody()
	unknownTopLevel["overall"] = 10.0
	unknownNested := testPlayerBody()
	unknownNested["attributes"].(map[string]any)["unknown"] = 5

	tests := []struct {
		name string
		body any
	}{
		{name: "malformed", body: `{"name":`},
		{name: "null body", body: "null"},
		{name: "unknown top-level field", body: unknownTopLevel},
		{name: "unknown nested field", body: unknownNested},
		{name: "multiple values", body: string(valid) + string(valid)},
		{name: "attributes wrong shape", body: map[string]any{"name": "Alex", "attributes": []any{}}},
		{name: "name wrong shape", body: map[string]any{"name": 42, "attributes": testAttributes()}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakePlayerStore{}
			response := requestPlayer(newRouter(fake), http.MethodPost, "/api/v1/players", test.body)
			apiError := decodeAPIError(t, response)
			if response.Code != http.StatusBadRequest || apiError.Code != CodeInvalidJSON || len(apiError.Fields) != 0 {
				t.Errorf("status = %d, error = %+v", response.Code, apiError)
			}
			if fake.createCalls != 0 {
				t.Error("invalid JSON reached store")
			}
		})
	}
}

func TestUpdatePlayerSuccessAndRecalculation(t *testing.T) {
	fake := &fakePlayerStore{}
	fake.updatePlayer = func(_ context.Context, id string, input domain.PlayerInput) (domain.Player, error) {
		if id != testPlayerID {
			t.Errorf("update ID = %q, want %q", id, testPlayerID)
		}
		return domain.Player{ID: id, Name: input.Name, Attributes: input.Attributes, Overall: input.Attributes.Overall()}, nil
	}
	body := testPlayerBody()
	body["name"] = " Updated "
	body["attributes"].(map[string]any)["defence"] = 10
	response := requestPlayer(newRouter(fake), http.MethodPut, "/api/v1/players/"+testPlayerID, body)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", response.Code, response.Body.String())
	}
	if fake.updateCalls != 1 || fake.lastUpdateID != testPlayerID || fake.lastInput.Name != "Updated" || fake.lastInput.Attributes.Defence != 10 {
		t.Errorf("update calls = %d, ID = %q, input = %+v", fake.updateCalls, fake.lastUpdateID, fake.lastInput)
	}
	var player domain.Player
	if err := json.Unmarshal(response.Body.Bytes(), &player); err != nil {
		t.Fatal(err)
	}
	if player.ID != testPlayerID || player.Overall != 6.5 || player.Name != "Updated" {
		t.Errorf("updated player = %+v, want recalculated overall 6.5", player)
	}
}

func TestUpdatePlayerRejectsInvalidInputWithoutChangingPlayer(t *testing.T) {
	current := testPersistedPlayer()
	fake := &fakePlayerStore{}
	fake.updatePlayer = func(_ context.Context, _ string, input domain.PlayerInput) (domain.Player, error) {
		current.Name = input.Name
		current.Attributes = input.Attributes
		current.Overall = input.Attributes.Overall()
		return current, nil
	}
	router := newRouter(fake)

	missing := testPlayerBody()
	delete(missing["attributes"].(map[string]any), "speed")
	fractional := testPlayerBody()
	fractional["attributes"].(map[string]any)["defence"] = 9.5
	valid, _ := json.Marshal(testPlayerBody())
	tests := []struct {
		name     string
		body     any
		wantCode string
	}{
		{name: "missing attribute", body: missing, wantCode: CodeValidationError},
		{name: "fractional attribute", body: fractional, wantCode: CodeValidationError},
		{name: "malformed JSON", body: `{"name":`, wantCode: CodeInvalidJSON},
		{name: "multiple JSON values", body: string(valid) + string(valid), wantCode: CodeInvalidJSON},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := requestPlayer(router, http.MethodPut, "/api/v1/players/"+testPlayerID, test.body)
			if response.Code != http.StatusBadRequest || decodeAPIError(t, response).Code != test.wantCode {
				t.Errorf("status = %d, body = %s", response.Code, response.Body.String())
			}
		})
	}
	if fake.updateCalls != 0 {
		t.Errorf("invalid updates reached store %d times", fake.updateCalls)
	}
	if current != testPersistedPlayer() {
		t.Errorf("player changed after invalid updates: %+v", current)
	}
}

func TestUpdatePlayerRejectsInvalidCanonicalUUID(t *testing.T) {
	for _, id := range []string{
		"not-a-uuid",
		"6A67B9B2-489F-4E43-A391-9C84EA7D8B0F",
		"{6a67b9b2-489f-4e43-a391-9c84ea7d8b0f}",
		"6a67b9b2489f4e43a3919c84ea7d8b0f",
	} {
		t.Run(id, func(t *testing.T) {
			fake := &fakePlayerStore{}
			response := requestPlayer(newRouter(fake), http.MethodPut, "/api/v1/players/"+id, testPlayerBody())
			apiError := decodeAPIError(t, response)
			if response.Code != http.StatusBadRequest || apiError.Code != "INVALID_ID" || len(apiError.Fields) != 0 {
				t.Errorf("status = %d, error = %+v", response.Code, apiError)
			}
			if fake.updateCalls != 0 {
				t.Error("invalid UUID reached store")
			}
		})
	}
}

func TestUpdatePlayerNotFound(t *testing.T) {
	fake := &fakePlayerStore{updatePlayer: func(context.Context, string, domain.PlayerInput) (domain.Player, error) {
		return domain.Player{}, fmt.Errorf("lookup: %w", store.ErrPlayerNotFound)
	}}
	response := requestPlayer(newRouter(fake), http.MethodPut, "/api/v1/players/"+testPlayerID, testPlayerBody())
	apiError := decodeAPIError(t, response)
	if response.Code != http.StatusNotFound || apiError.Code != "NOT_FOUND" || apiError.Message != "Player not found." || len(apiError.Fields) != 0 {
		t.Errorf("status = %d, error = %+v", response.Code, apiError)
	}
}

func TestUpdatePlayerInternalErrorIsSafe(t *testing.T) {
	fake := &fakePlayerStore{updatePlayer: func(context.Context, string, domain.PlayerInput) (domain.Player, error) {
		return domain.Player{}, errors.New("private update SQL")
	}}
	response := requestPlayer(newRouter(fake), http.MethodPut, "/api/v1/players/"+testPlayerID, testPlayerBody())
	apiError := decodeAPIError(t, response)
	if response.Code != http.StatusInternalServerError || apiError.Code != CodeInternalError {
		t.Errorf("status = %d, error = %+v", response.Code, apiError)
	}
	if strings.Contains(response.Body.String(), "private") {
		t.Error("update internals leaked")
	}
}

func TestPlayerInternalErrorsAreSafe(t *testing.T) {
	for _, test := range []struct {
		name   string
		method string
		fake   *fakePlayerStore
	}{
		{
			name: "create", method: http.MethodPost,
			fake: &fakePlayerStore{createPlayer: func(context.Context, domain.PlayerInput) (domain.Player, error) {
				return domain.Player{}, errors.New("secret SQL statement")
			}},
		},
		{
			name: "list", method: http.MethodGet,
			fake: &fakePlayerStore{listPlayers: func(context.Context) ([]domain.Player, error) {
				return nil, errors.New("secret SQL statement")
			}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var body any
			if test.method == http.MethodPost {
				body = testPlayerBody()
			}
			response := requestPlayer(newRouter(test.fake), test.method, "/api/v1/players", body)
			apiError := decodeAPIError(t, response)
			if response.Code != http.StatusInternalServerError || apiError.Code != CodeInternalError || apiError.Message != "An unexpected error occurred." {
				t.Errorf("status = %d, error = %+v", response.Code, apiError)
			}
			if strings.Contains(response.Body.String(), "secret") {
				t.Error("internal details leaked in response")
			}
		})
	}
}
