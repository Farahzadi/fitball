package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
)

type settingsStore interface {
	GetTeamCount(ctx context.Context) (int, error)
	UpdateTeamCount(ctx context.Context, count int) (int, error)
}

type rawTeamCountRequest struct {
	TeamCount json.RawMessage `json:"teamCount"`
}

func (api *API) getTeamCount(w http.ResponseWriter, request *http.Request) {
	count, err := api.settings.GetTeamCount(request.Context())
	if err != nil {
		WriteInternalError(w)
		return
	}
	_ = WriteJSON(w, http.StatusOK, struct {
		TeamCount int `json:"teamCount"`
	}{TeamCount: count})
}

func (api *API) updateTeamCount(w http.ResponseWriter, request *http.Request) {
	var raw *rawTeamCountRequest
	if err := DecodeJSON(request, &raw); err != nil || raw == nil || len(raw.TeamCount) == 0 {
		WriteInvalidJSON(w, err)
		return
	}
	count, ok := strictJSONInteger(raw.TeamCount)
	if !ok {
		WriteInvalidJSON(w)
		return
	}
	updated, err := api.settings.UpdateTeamCount(request.Context(), count)
	if err != nil {
		writeTeamCountError(w, err, "At least 2 players are required to configure team count.")
		return
	}
	_ = WriteJSON(w, http.StatusOK, struct {
		TeamCount int `json:"teamCount"`
	}{TeamCount: updated})
}
