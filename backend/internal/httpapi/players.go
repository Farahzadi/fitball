package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"fitball/internal/domain"
	"fitball/internal/store"

	"github.com/go-chi/chi/v5"
)

type playerStore interface {
	CreatePlayer(ctx context.Context, input domain.PlayerInput) (domain.Player, error)
	ListPlayers(ctx context.Context) ([]domain.Player, error)
	UpdatePlayer(ctx context.Context, id string, input domain.PlayerInput) (domain.Player, error)
}

type rawPlayerInput struct {
	Name       string         `json:"name"`
	Attributes *rawAttributes `json:"attributes"`
}

type rawAttributes struct {
	Strength     json.RawMessage `json:"strength"`
	Speed        json.RawMessage `json:"speed"`
	Stamina      json.RawMessage `json:"stamina"`
	Dribble      json.RawMessage `json:"dribble"`
	Shooting     json.RawMessage `json:"shooting"`
	Passing      json.RawMessage `json:"passing"`
	Intelligence json.RawMessage `json:"intelligence"`
	Defence      json.RawMessage `json:"defence"`
	Goalkeeper   json.RawMessage `json:"goalkeeper"`
}

// rawAttributeValue deliberately maps every unsupported numeric representation
// to zero. Domain validation then returns the same attribute-specific message
// for missing, fractional, string, null, and out-of-range values.
func rawAttributeValue(raw json.RawMessage) int {
	if len(raw) == 0 {
		return 0
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return 0
	}
	number, ok := value.(json.Number)
	if !ok {
		return 0
	}
	integer, err := strconv.Atoi(number.String())
	if err != nil {
		return 0
	}
	return integer
}

func (input rawPlayerInput) domainInput() domain.PlayerInput {
	result := domain.PlayerInput{Name: input.Name}
	if input.Attributes == nil {
		return result
	}
	result.Attributes = domain.Attributes{
		Strength:     rawAttributeValue(input.Attributes.Strength),
		Speed:        rawAttributeValue(input.Attributes.Speed),
		Stamina:      rawAttributeValue(input.Attributes.Stamina),
		Dribble:      rawAttributeValue(input.Attributes.Dribble),
		Shooting:     rawAttributeValue(input.Attributes.Shooting),
		Passing:      rawAttributeValue(input.Attributes.Passing),
		Intelligence: rawAttributeValue(input.Attributes.Intelligence),
		Defence:      rawAttributeValue(input.Attributes.Defence),
		Goalkeeper:   rawAttributeValue(input.Attributes.Goalkeeper),
	}
	return result
}

func writePlayerValidationError(w http.ResponseWriter, err error) {
	var validationError *domain.ValidationError
	if !errors.As(err, &validationError) {
		WriteInternalError(w)
		return
	}
	fields := make([]FieldError, 0, len(validationError.Fields))
	for _, field := range validationError.Fields {
		fields = append(fields, FieldError{Field: field.Field, Message: field.Message})
	}
	WriteError(w, http.StatusBadRequest, CodeValidationError, "One or more fields are invalid.", fields...)
}

func decodePlayerInput(w http.ResponseWriter, request *http.Request) (domain.PlayerInput, bool) {
	var raw *rawPlayerInput
	if err := DecodeJSON(request, &raw); err != nil || raw == nil {
		WriteInvalidJSON(w, err)
		return domain.PlayerInput{}, false
	}
	input := domain.NormalizePlayerInput(raw.domainInput())
	if err := domain.ValidatePlayerInput(input); err != nil {
		writePlayerValidationError(w, err)
		return domain.PlayerInput{}, false
	}
	return input, true
}

func (api *API) createPlayer(w http.ResponseWriter, request *http.Request) {
	input, ok := decodePlayerInput(w, request)
	if !ok {
		return
	}
	player, err := api.store.CreatePlayer(request.Context(), input)
	if err != nil {
		WriteInternalError(w)
		return
	}
	_ = WriteJSON(w, http.StatusCreated, player)
}

func (api *API) listPlayers(w http.ResponseWriter, request *http.Request) {
	players, err := api.store.ListPlayers(request.Context())
	if err != nil {
		WriteInternalError(w)
		return
	}
	_ = WriteJSON(w, http.StatusOK, struct {
		Players []domain.Player `json:"players"`
	}{Players: players})
}

func canonicalUUID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for index, character := range value {
		if index == 8 || index == 13 || index == 18 || index == 23 {
			if character != '-' {
				return false
			}
			continue
		}
		if !((character >= '0' && character <= '9') || (character >= 'a' && character <= 'f')) {
			return false
		}
	}
	return true
}

func (api *API) updatePlayer(w http.ResponseWriter, request *http.Request) {
	playerID := chi.URLParam(request, "playerId")
	if !canonicalUUID(playerID) {
		WriteError(w, http.StatusBadRequest, "INVALID_ID", "Player ID must be a canonical UUID.")
		return
	}
	input, ok := decodePlayerInput(w, request)
	if !ok {
		return
	}
	player, err := api.store.UpdatePlayer(request.Context(), playerID, input)
	if errors.Is(err, store.ErrPlayerNotFound) {
		WriteError(w, http.StatusNotFound, "NOT_FOUND", "Player not found.")
		return
	}
	if err != nil {
		WriteInternalError(w)
		return
	}
	_ = WriteJSON(w, http.StatusOK, player)
}
