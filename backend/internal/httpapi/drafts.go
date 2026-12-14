package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"fitball/internal/domain"
	"fitball/internal/store"

	"github.com/go-chi/chi/v5"
)

type draftStore interface {
	CreateDraft(ctx context.Context, teamCount *int) (domain.DraftResult, error)
	GetDraft(ctx context.Context, id string) (domain.DraftResult, error)
	ListDrafts(ctx context.Context) ([]domain.DraftHistoryEntry, error)
}

type rawDraftRequest struct {
	TeamCount json.RawMessage `json:"teamCount"`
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

func decodeDraftRequest(request *http.Request) (*int, error) {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	var raw *rawDraftRequest
	err := decoder.Decode(&raw)
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errors.New("invalid draft JSON body")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("draft body must contain one JSON value")
	}
	if len(raw.TeamCount) == 0 {
		return nil, nil
	}
	count, ok := strictJSONInteger(raw.TeamCount)
	if !ok {
		return nil, errors.New("teamCount must be a JSON integer")
	}
	return &count, nil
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

func (api *API) createDraft(w http.ResponseWriter, request *http.Request) {
	teamCount, err := decodeDraftRequest(request)
	if err != nil {
		WriteInvalidJSON(w, err)
		return
	}
	result, err := api.drafts.CreateDraft(request.Context(), teamCount)
	if err != nil {
		writeTeamCountError(w, err, "At least 2 players are required to generate teams.")
		return
	}
	_ = WriteJSON(w, http.StatusCreated, result)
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
