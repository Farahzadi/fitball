package httpapi

import (
	"bytes"
	"context"
	cryptorand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"

	"fitball/internal/domain"
	"fitball/internal/store"

	"github.com/go-chi/chi/v5"
)

type draftStore interface {
	PlayersByIDs(ctx context.Context, ids []string) ([]domain.Player, error)
	SaveDraft(ctx context.Context, teamCount int, teams []domain.AssignmentTeam) (domain.DraftResult, error)
	GetDraft(ctx context.Context, id string) (domain.DraftResult, error)
	ListDrafts(ctx context.Context) ([]domain.DraftHistoryEntry, error)
}

const (
	codeUnknownPlayer = "UNKNOWN_PLAYER"
	codeInvalidDraft  = "INVALID_DRAFT"
	codeStalePreview  = "STALE_PREVIEW"

	insufficientSelectionMessage = "At least 2 players must be selected to generate teams."
	staleMessage                 = "Player ratings changed since this preview was generated. Generate again to get an up-to-date draft."
)

// newDraftRNG returns an independent random source per generation (FR-016),
// seeded from the operating system's CSPRNG.
func newDraftRNG() *rand.Rand {
	var seed [32]byte
	_, _ = cryptorand.Read(seed[:])
	return rand.New(rand.NewChaCha8(seed))
}

func strictJSONInteger(raw json.RawMessage) (int, bool) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return 0, false
	}
	number, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	integer, err := strconv.Atoi(number.String())
	return integer, err == nil
}

func writeTeamCountError(w http.ResponseWriter, err error, insufficientMessage string) {
	if errors.Is(err, domain.ErrInsufficientPlayers) {
		WriteError(w, http.StatusBadRequest, "INSUFFICIENT_PLAYERS", insufficientMessage)
		return
	}
	var countError *domain.TeamCountError
	if errors.As(err, &countError) {
		WriteError(w, http.StatusBadRequest, "INVALID_TEAM_COUNT", countError.Error(), FieldError{
			Field: "teamCount", Message: countError.FieldMessage(),
		})
		return
	}
	WriteInternalError(w)
}

func writeUnknownPlayers(w http.ResponseWriter, unknown *domain.UnknownPlayersError, pathFor map[string]string) {
	fields := make([]FieldError, 0, len(unknown.PlayerIDs))
	for _, id := range unknown.PlayerIDs {
		fields = append(fields, FieldError{Field: pathFor[id], Message: "Player " + id + " is not in the player pool."})
	}
	WriteError(w, http.StatusBadRequest, codeUnknownPlayer, "One or more players are not in the player pool.", fields...)
}

type rawPreviewRequest struct {
	PlayerIDs *[]string       `json:"playerIds"`
	TeamCount json.RawMessage `json:"teamCount"`
}

// previewDraft generates a randomized, unsaved draft from the selected
// players (FR-007, FR-009, FR-011-FR-017). It writes nothing.
func (api *API) previewDraft(w http.ResponseWriter, request *http.Request) {
	var raw *rawPreviewRequest
	if err := DecodeJSON(request, &raw); err != nil || raw == nil || raw.PlayerIDs == nil {
		WriteInvalidJSON(w, err)
		return
	}
	var teamCount *int
	if len(raw.TeamCount) > 0 {
		count, ok := strictJSONInteger(raw.TeamCount)
		if !ok {
			WriteInvalidJSON(w)
			return
		}
		teamCount = &count
	}

	ids := *raw.PlayerIDs
	pathFor := make(map[string]string, len(ids))
	fields := make([]FieldError, 0)
	for index, id := range ids {
		path := fmt.Sprintf("playerIds[%d]", index)
		switch {
		case !canonicalUUID(id):
			fields = append(fields, FieldError{Field: path, Message: "playerIds must contain canonical UUIDs."})
		case pathFor[id] != "":
			fields = append(fields, FieldError{Field: path, Message: "each player may be selected only once."})
		default:
			pathFor[id] = path
		}
	}
	if len(fields) > 0 {
		WriteError(w, http.StatusBadRequest, CodeValidationError, "One or more fields are invalid.", fields...)
		return
	}
	if len(ids) < 2 {
		writeTeamCountError(w, domain.ErrInsufficientPlayers, insufficientSelectionMessage)
		return
	}
	if teamCount == nil {
		count, err := api.settings.GetTeamCount(request.Context())
		if err != nil {
			WriteInternalError(w)
			return
		}
		teamCount = &count
	}
	if err := domain.ValidateTeamCount(*teamCount, len(ids)); err != nil {
		writeTeamCountError(w, err, insufficientSelectionMessage)
		return
	}

	players, err := api.drafts.PlayersByIDs(request.Context(), ids)
	var unknown *domain.UnknownPlayersError
	if errors.As(err, &unknown) {
		writeUnknownPlayers(w, unknown, pathFor)
		return
	}
	if err != nil {
		WriteInternalError(w)
		return
	}
	preview, err := domain.GenerateDraft(players, *teamCount, api.newRNG())
	if err != nil {
		writeTeamCountError(w, err, insufficientSelectionMessage)
		return
	}
	preview.GeneratedAt = api.now().UTC()
	_ = WriteJSON(w, http.StatusOK, preview)
}

type rawSavePlayer struct {
	PlayerID   *string            `json:"playerId"`
	Seed       *int               `json:"seed"`
	Attributes *domain.Attributes `json:"attributes"`
}

type rawSaveTeam struct {
	Number  *int             `json:"number"`
	Players *[]rawSavePlayer `json:"players"`
}

type rawSaveRequest struct {
	TeamCount *int           `json:"teamCount"`
	Teams     *[]rawSaveTeam `json:"teams"`
}

// decodeSaveRequest maps the body to an assignment, requiring every field.
// It also returns each player ID's field path for error reporting.
func decodeSaveRequest(request *http.Request) (int, []domain.AssignmentTeam, map[string]string, bool) {
	var raw *rawSaveRequest
	if err := DecodeJSON(request, &raw); err != nil || raw == nil || raw.TeamCount == nil || raw.Teams == nil {
		return 0, nil, nil, false
	}
	teams := make([]domain.AssignmentTeam, 0, len(*raw.Teams))
	pathFor := make(map[string]string)
	for teamIndex, rawTeam := range *raw.Teams {
		if rawTeam.Number == nil || rawTeam.Players == nil {
			return 0, nil, nil, false
		}
		team := domain.AssignmentTeam{Number: *rawTeam.Number, Players: make([]domain.AssignmentPlayer, 0, len(*rawTeam.Players))}
		for playerIndex, rawPlayer := range *rawTeam.Players {
			if rawPlayer.PlayerID == nil || rawPlayer.Seed == nil || rawPlayer.Attributes == nil {
				return 0, nil, nil, false
			}
			if _, seen := pathFor[*rawPlayer.PlayerID]; !seen {
				pathFor[*rawPlayer.PlayerID] = fmt.Sprintf("teams[%d].players[%d].playerId", teamIndex, playerIndex)
			}
			team.Players = append(team.Players, domain.AssignmentPlayer{
				PlayerID: *rawPlayer.PlayerID, Seed: *rawPlayer.Seed, Attributes: *rawPlayer.Attributes,
			})
		}
		teams = append(teams, team)
	}
	return *raw.TeamCount, teams, pathFor, true
}

// saveDraft stores a previewed assignment unchanged (FR-017a).
func (api *API) saveDraft(w http.ResponseWriter, request *http.Request) {
	teamCount, teams, pathFor, ok := decodeSaveRequest(request)
	if !ok {
		WriteInvalidJSON(w)
		return
	}
	fields := make([]FieldError, 0)
	for _, team := range teams {
		for _, player := range team.Players {
			if !canonicalUUID(player.PlayerID) {
				fields = append(fields, FieldError{Field: pathFor[player.PlayerID], Message: "playerId must be a canonical UUID."})
			}
		}
	}
	if len(fields) > 0 {
		WriteError(w, http.StatusBadRequest, CodeValidationError, "One or more fields are invalid.", fields...)
		return
	}
	if err := domain.ValidateAssignment(teamCount, teams); err != nil {
		var validationError *domain.ValidationError
		var invalid *domain.InvalidDraftError
		switch {
		case errors.As(err, &validationError):
			writePlayerValidationError(w, err)
		case errors.As(err, &invalid):
			WriteError(w, http.StatusBadRequest, codeInvalidDraft, invalid.Error())
		default:
			writeTeamCountError(w, err, "At least 2 players are required to save a draft.")
		}
		return
	}

	result, err := api.drafts.SaveDraft(request.Context(), teamCount, teams)
	var unknown *domain.UnknownPlayersError
	var stale *domain.StalePreviewError
	switch {
	case errors.As(err, &unknown):
		writeUnknownPlayers(w, unknown, pathFor)
	case errors.As(err, &stale):
		staleFields := make([]FieldError, 0, len(stale.PlayerIDs))
		for _, id := range stale.PlayerIDs {
			staleFields = append(staleFields, FieldError{Field: pathFor[id], Message: "Ratings for player " + id + " changed since this preview."})
		}
		WriteError(w, http.StatusConflict, codeStalePreview, staleMessage, staleFields...)
	case err != nil:
		WriteInternalError(w)
	default:
		_ = WriteJSON(w, http.StatusCreated, result)
	}
}

func (api *API) listDrafts(w http.ResponseWriter, request *http.Request) {
	drafts, err := api.drafts.ListDrafts(request.Context())
	if err != nil {
		WriteInternalError(w)
		return
	}
	_ = WriteJSON(w, http.StatusOK, struct {
		Drafts []domain.DraftHistoryEntry `json:"drafts"`
	}{Drafts: drafts})
}

func (api *API) getDraft(w http.ResponseWriter, request *http.Request) {
	draftID := chi.URLParam(request, "draftId")
	if !canonicalUUID(draftID) {
		WriteError(w, http.StatusBadRequest, "INVALID_ID", "Draft ID must be a canonical UUID.")
		return
	}
	result, err := api.drafts.GetDraft(request.Context(), draftID)
	if errors.Is(err, store.ErrDraftNotFound) {
		WriteError(w, http.StatusNotFound, "NOT_FOUND", "Draft result not found.")
		return
	}
	if err != nil {
		WriteInternalError(w)
		return
	}
	_ = WriteJSON(w, http.StatusOK, result)
}
