package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"fitball/internal/domain"
	"fitball/internal/store"
)

type fakeAttendanceStore struct {
	fakePlayerStore
	known   map[string]bool
	present map[string]time.Time
}

func newFakeAttendanceStore(playerIDs ...string) *fakeAttendanceStore {
	known := make(map[string]bool, len(playerIDs))
	for _, id := range playerIDs {
		known[id] = true
	}
	return &fakeAttendanceStore{
		known:   known,
		present: make(map[string]time.Time),
	}
}

func (f *fakeAttendanceStore) snapshot() domain.AttendanceState {
	ids := make([]string, 0, len(f.present))
	entries := make([]domain.AttendanceEntry, 0, len(f.present))
	for id, ts := range f.present {
		ids = append(ids, id)
		entries = append(entries, domain.AttendanceEntry{PlayerID: id, MarkedAt: ts})
	}
	sort.Strings(ids)
	sort.Slice(entries, func(i, j int) bool { return entries[i].PlayerID < entries[j].PlayerID })
	return domain.AttendanceState{PresentPlayerIDs: ids, Entries: entries}
}

func (f *fakeAttendanceStore) ListAttendance(context.Context) (domain.AttendanceState, error) {
	return f.snapshot(), nil
}

func (f *fakeAttendanceStore) SetPlayerAttendance(_ context.Context, playerID string, present bool) (domain.AttendanceState, error) {
	if !f.known[playerID] {
		return domain.AttendanceState{}, store.ErrPlayerNotFound
	}
	if present {
		f.present[playerID] = time.Now().UTC()
	} else {
		delete(f.present, playerID)
	}
	return f.snapshot(), nil
}

func (f *fakeAttendanceStore) ClearAttendance(context.Context) (domain.AttendanceState, error) {
	f.present = make(map[string]time.Time)
	return f.snapshot(), nil
}

func signInitData(botToken string, userID int64, authDate time.Time) string {
	params := map[string]string{
		"auth_date": strconv.FormatInt(authDate.Unix(), 10),
		"user":      `{"id":` + strconv.FormatInt(userID, 10) + `,"first_name":"Tester"}`,
	}
	keys := []string{"auth_date", "user"}
	values := url.Values{}
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		lines = append(lines, k+"="+params[k])
		values.Set(k, params[k])
	}
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	secret.Write([]byte(botToken))
	mac := hmac.New(sha256.New, secret.Sum(nil))
	mac.Write([]byte(strings.Join(lines, "\n")))
	values.Set("hash", hex.EncodeToString(mac.Sum(nil)))
	return values.Encode()
}

func TestAuthRBACAndAttendance(t *testing.T) {
	const (
		token     = "123456:secret-token"
		adminID1  = int64(1001)
		adminID2  = int64(1002)
		viewerID  = int64(9999)
		playerID1 = "11111111-1111-1111-1111-111111111111"
		missingID = "22222222-2222-2222-2222-222222222222"
	)

	st := newFakeAttendanceStore(playerID1)
	st.createPlayer = func(_ context.Context, input domain.PlayerInput) (domain.Player, error) {
		return domain.Player{ID: playerID1, Name: input.Name, Attributes: input.Attributes, Overall: 5.0}, nil
	}
	router := newRouterWithAuth(st, AuthConfig{
		BotToken:     token,
		AdminUserIDs: []int64{adminID1, adminID2},
	})

	doReq := func(method, path, body, initData string, internal bool) *httptest.ResponseRecorder {
		var rdr *strings.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		} else {
			rdr = strings.NewReader("")
		}
		req := httptest.NewRequest(method, path, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if initData != "" {
			req.Header.Set(TelegramInitDataHdr, initData)
		}
		if internal {
			req = req.WithContext(WithInternalCaller(req.Context()))
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	adminHeader := signInitData(token, adminID2, time.Now())
	viewerHeader := signInitData(token, viewerID, time.Now())

	// /auth/me reports viewer for unauthenticated or non-admin, admin for authorized ID.
	for _, tc := range []struct {
		name     string
		hdr      string
		wantRole string
		wantMgr  bool
	}{
		{name: "anonymous", hdr: "", wantRole: "viewer", wantMgr: false},
		{name: "viewer", hdr: viewerHeader, wantRole: "viewer", wantMgr: false},
		{name: "admin", hdr: adminHeader, wantRole: "admin", wantMgr: true},
	} {
		rec := doReq(http.MethodGet, "/api/v1/auth/me", "", tc.hdr, false)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s /auth/me status = %d", tc.name, rec.Code)
		}
		var payload struct {
			Role                string `json:"role"`
			Restricted          bool   `json:"restricted"`
			CanManage           bool   `json:"canManage"`
			CanToggleAttendance bool   `json:"canToggleAttendance"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s decode: %v", tc.name, err)
		}
		if payload.Role != tc.wantRole || payload.CanManage != tc.wantMgr || !payload.Restricted || !payload.CanToggleAttendance {
			t.Fatalf("%s unexpected auth payload: %+v", tc.name, payload)
		}
	}

	// Non-admin cannot create players.
	validPlayerBody := `{"name":"Ali","attributes":{"strength":5,"speed":5,"stamina":5,"dribble":5,"shooting":5,"passing":5,"intelligence":5,"defence":5,"goalkeeper":5}}`
	if rec := doReq(http.MethodPost, "/api/v1/players", validPlayerBody, viewerHeader, false); rec.Code != http.StatusForbidden {
		t.Fatalf("viewer create player status = %d, want 403", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/v1/players", validPlayerBody, "", false); rec.Code != http.StatusForbidden {
		t.Fatalf("anon create player status = %d, want 403", rec.Code)
	}

	// Admin CAN create players.
	if rec := doReq(http.MethodPost, "/api/v1/players", validPlayerBody, adminHeader, false); rec.Code != http.StatusCreated {
		t.Fatalf("admin create player status = %d, want 201 (%s)", rec.Code, rec.Body.String())
	}

	// Internal caller CAN create players.
	if rec := doReq(http.MethodPost, "/api/v1/players", validPlayerBody, "", true); rec.Code != http.StatusCreated {
		t.Fatalf("internal create player status = %d, want 201", rec.Code)
	}

	// Viewer CAN toggle attendance (check/uncheck Present), even without admin role!
	rec := doReq(http.MethodPut, "/api/v1/attendance/"+playerID1, `{"present":true}`, viewerHeader, false)
	if rec.Code != http.StatusOK {
		t.Fatalf("viewer mark present status = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}
	var state domain.AttendanceState
	if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if len(state.PresentPlayerIDs) != 1 || state.PresentPlayerIDs[0] != playerID1 {
		t.Fatalf("present = %v, want [%s]", state.PresentPlayerIDs, playerID1)
	}

	// Missing player returns 404.
	if rec := doReq(http.MethodPut, "/api/v1/attendance/"+missingID, `{"present":true}`, viewerHeader, false); rec.Code != http.StatusNotFound {
		t.Fatalf("missing player attendance status = %d, want 404", rec.Code)
	}

	// Viewer CANNOT reset/clear weekly attendance.
	if rec := doReq(http.MethodDelete, "/api/v1/attendance", "", viewerHeader, false); rec.Code != http.StatusForbidden {
		t.Fatalf("viewer clear attendance status = %d, want 403", rec.Code)
	}

	// Admin CAN clear weekly attendance.
	rec = doReq(http.MethodDelete, "/api/v1/attendance", "", adminHeader, false)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin clear attendance status = %d, want 200", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if len(state.PresentPlayerIDs) != 0 {
		t.Fatalf("after clear present = %v, want empty", state.PresentPlayerIDs)
	}
}
