package httpapi

import (
	"context"
	"errors"
	"net/http"

	"fitball/internal/domain"
	"fitball/internal/store"

	"github.com/go-chi/chi/v5"
)

type attendanceStore interface {
	ListAttendance(ctx context.Context) (domain.AttendanceState, error)
	SetPlayerAttendance(ctx context.Context, playerID string, present bool) (domain.AttendanceState, error)
	ClearAttendance(ctx context.Context) (domain.AttendanceState, error)
}

type attendanceToggleRequest struct {
	Present *bool `json:"present"`
}

func (api *API) getAttendance(w http.ResponseWriter, request *http.Request) {
	if api.attendance == nil {
		WriteInternalError(w)
		return
	}
	state, err := api.attendance.ListAttendance(request.Context())
	if err != nil {
		WriteInternalError(w)
		return
	}
	_ = WriteJSON(w, http.StatusOK, state)
}

func (api *API) setPlayerAttendance(w http.ResponseWriter, request *http.Request) {
	if api.attendance == nil {
		WriteInternalError(w)
		return
	}
	playerID := chi.URLParam(request, "playerId")
	if !canonicalUUID(playerID) {
		WriteError(w, http.StatusBadRequest, "INVALID_ID", "Player ID must be a canonical UUID.")
		return
	}
	var body *attendanceToggleRequest
	if err := DecodeJSON(request, &body); err != nil || body == nil || body.Present == nil {
		WriteInvalidJSON(w, err)
		return
	}
	state, err := api.attendance.SetPlayerAttendance(request.Context(), playerID, *body.Present)
	if errors.Is(err, store.ErrPlayerNotFound) {
		WriteError(w, http.StatusNotFound, "NOT_FOUND", "Player not found.")
		return
	}
	if err != nil {
		WriteInternalError(w)
		return
	}
	_ = WriteJSON(w, http.StatusOK, state)
}

func (api *API) clearAttendance(w http.ResponseWriter, request *http.Request) {
	if api.attendance == nil {
		WriteInternalError(w)
		return
	}
	state, err := api.attendance.ClearAttendance(request.Context())
	if err != nil {
		WriteInternalError(w)
		return
	}
	_ = WriteJSON(w, http.StatusOK, state)
}
