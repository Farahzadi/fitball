package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"fitball/internal/domain"
	"fitball/internal/store"

	"github.com/go-chi/chi/v5"
)

type matchStore interface {
	GetDraft(ctx context.Context, id string) (domain.DraftResult, error)
	ListMatches(ctx context.Context, draftID string) ([]domain.Match, error)
	CreateMatch(ctx context.Context, draftID string, input domain.MatchInput) error
	ReplaceMatch(ctx context.Context, draftID, matchID string, input domain.MatchInput) error
	DeleteMatch(ctx context.Context, draftID, matchID string) error
}

const codeMatchNotFound = "MATCH_NOT_FOUND"

type rawMatchScorer struct {
	PlayerID *string         `json:"playerId"`
	Goals    json.RawMessage `json:"goals"`
}

type rawMatchSide struct {
	TeamID  *string           `json:"teamId"`
	Score   json.RawMessage   `json:"score"`
	Scorers *[]rawMatchScorer `json:"scorers"`
}

type rawMatchInput struct {
	Sides *[]rawMatchSide `json:"sides"`
}

// decodeMatchInput strictly decodes a MatchInput. Missing or non-integer
// scores and goals, a missing sides array and unknown fields all fail as
// invalid JSON; scorers default to an empty list.
func decodeMatchInput(request *http.Request) (domain.MatchInput, bool) {
	var raw *rawMatchInput
	if err := DecodeJSON(request, &raw); err != nil || raw == nil || raw.Sides == nil {
		return domain.MatchInput{}, false
	}
	input := domain.MatchInput{Sides: make([]domain.MatchSideInput, 0, len(*raw.Sides))}
	for _, rawSide := range *raw.Sides {
		if rawSide.TeamID == nil || len(rawSide.Score) == 0 {
			return domain.MatchInput{}, false
		}
		score, ok := strictJSONInteger(rawSide.Score)
		if !ok {
			return domain.MatchInput{}, false
		}
		side := domain.MatchSideInput{TeamID: *rawSide.TeamID, Score: score, Scorers: []domain.ScorerInput{}}
		if rawSide.Scorers != nil {
			for _, rawScorer := range *rawSide.Scorers {
				if rawScorer.PlayerID == nil || len(rawScorer.Goals) == 0 {
					return domain.MatchInput{}, false
				}
				goals, ok := strictJSONInteger(rawScorer.Goals)
				if !ok {
					return domain.MatchInput{}, false
				}
				side.Scorers = append(side.Scorers, domain.ScorerInput{PlayerID: *rawScorer.PlayerID, Goals: goals})
			}
		}
		input.Sides = append(input.Sides, side)
	}
	return input, true
}

// writeMatchSession reads the draft's current matches and writes the derived
// session with the given status.
func (api *API) writeMatchSession(w http.ResponseWriter, request *http.Request, status int, draft domain.DraftResult) {
	matches, err := api.matches.ListMatches(request.Context(), draft.ID)
	if err != nil {
		api.writeMatchStoreError(w, err)
		return
	}
	_ = WriteJSON(w, status, domain.SummarizeMatches(draft, matches))
}

func (api *API) writeMatchStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrDraftNotFound):
		WriteError(w, http.StatusNotFound, "NOT_FOUND", "Draft result not found.")
	case errors.Is(err, store.ErrMatchNotFound):
		WriteError(w, http.StatusNotFound, codeMatchNotFound, "Match not found.")
	default:
		WriteInternalError(w)
	}
}

// loadMatchDraft validates the path IDs and loads the draft. It writes the
// error response and returns false on failure.
func (api *API) loadMatchDraft(w http.ResponseWriter, request *http.Request, withMatchID bool) (domain.DraftResult, string, bool) {
	draftID := chi.URLParam(request, "draftId")
	if !canonicalUUID(draftID) {
		WriteError(w, http.StatusBadRequest, "INVALID_ID", "Draft ID must be a canonical UUID.")
		return domain.DraftResult{}, "", false
	}
	matchID := ""
	if withMatchID {
		matchID = chi.URLParam(request, "matchId")
		if !canonicalUUID(matchID) {
			WriteError(w, http.StatusBadRequest, "INVALID_ID", "Match ID must be a canonical UUID.")
			return domain.DraftResult{}, "", false
		}
	}
	draft, err := api.matches.GetDraft(request.Context(), draftID)
	if err != nil {
		api.writeMatchStoreError(w, err)
		return domain.DraftResult{}, "", false
	}
	return draft, matchID, true
}

// decodeAndValidateMatch decodes the body and validates it against the draft.
func decodeAndValidateMatch(w http.ResponseWriter, request *http.Request, draft domain.DraftResult) (domain.MatchInput, bool) {
	input, ok := decodeMatchInput(request)
	if !ok {
		WriteInvalidJSON(w)
		return domain.MatchInput{}, false
	}
	if failures := domain.ValidateMatch(draft, input); len(failures) > 0 {
		fields := make([]FieldError, 0, len(failures))
		for _, failure := range failures {
			fields = append(fields, FieldError{Field: failure.Field, Message: failure.Message})
		}
		WriteError(w, http.StatusBadRequest, CodeValidationError, "One or more fields are invalid.", fields...)
		return domain.MatchInput{}, false
	}
	return input, true
}

func (api *API) listMatches(w http.ResponseWriter, request *http.Request) {
	draft, _, ok := api.loadMatchDraft(w, request, false)
	if !ok {
		return
	}
	api.writeMatchSession(w, request, http.StatusOK, draft)
}

func (api *API) createMatch(w http.ResponseWriter, request *http.Request) {
	draft, _, ok := api.loadMatchDraft(w, request, false)
	if !ok {
		return
	}
	input, ok := decodeAndValidateMatch(w, request, draft)
	if !ok {
		return
	}
	if err := api.matches.CreateMatch(request.Context(), draft.ID, input); err != nil {
		api.writeMatchStoreError(w, err)
		return
	}
	api.writeMatchSession(w, request, http.StatusCreated, draft)
}

func (api *API) replaceMatch(w http.ResponseWriter, request *http.Request) {
	draft, matchID, ok := api.loadMatchDraft(w, request, true)
	if !ok {
		return
	}
	input, ok := decodeAndValidateMatch(w, request, draft)
	if !ok {
		return
	}
	if err := api.matches.ReplaceMatch(request.Context(), draft.ID, matchID, input); err != nil {
		api.writeMatchStoreError(w, err)
		return
	}
	api.writeMatchSession(w, request, http.StatusOK, draft)
}

func (api *API) deleteMatch(w http.ResponseWriter, request *http.Request) {
	draft, matchID, ok := api.loadMatchDraft(w, request, true)
	if !ok {
		return
	}
	if err := api.matches.DeleteMatch(request.Context(), draft.ID, matchID); err != nil {
		api.writeMatchStoreError(w, err)
		return
	}
	api.writeMatchSession(w, request, http.StatusOK, draft)
}
