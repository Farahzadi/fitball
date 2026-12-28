package httpapi

import (
	"context"
	"net/http"
	"time"

	"fitball/internal/telegram"
)

const (
	CodeForbidden       = "FORBIDDEN"
	TelegramInitDataHdr = "X-Telegram-Init-Data"
	defaultInitDataAge  = 24 * time.Hour
)

// AuthConfig configures Telegram Mini App admin access control for the HTTP API.
// When AdminUserIDs is empty, access control is disabled (all callers can manage).
type AuthConfig struct {
	BotToken       string
	AdminUserIDs   []int64
	MaxInitDataAge time.Duration
}

type internalCallerKey struct{}

// WithInternalCaller marks a request context as originating from a trusted
// in-process caller (such as the Telegram bot after it already verified admin RBAC).
func WithInternalCaller(ctx context.Context) context.Context {
	return context.WithValue(ctx, internalCallerKey{}, true)
}

func isInternalCaller(ctx context.Context) bool {
	v, _ := ctx.Value(internalCallerKey{}).(bool)
	return v
}

type authPolicy struct {
	botToken   string
	adminIDs   map[int64]bool
	restricted bool
	maxAge     time.Duration
}

func newAuthPolicy(cfg AuthConfig) authPolicy {
	ids := make(map[int64]bool, len(cfg.AdminUserIDs))
	for _, id := range cfg.AdminUserIDs {
		if id > 0 {
			ids[id] = true
		}
	}
	maxAge := cfg.MaxInitDataAge
	if maxAge <= 0 {
		maxAge = defaultInitDataAge
	}
	return authPolicy{
		botToken:   cfg.BotToken,
		adminIDs:   ids,
		restricted: len(ids) > 0,
		maxAge:     maxAge,
	}
}

func (p authPolicy) isAdminRequest(r *http.Request, now time.Time) bool {
	if !p.restricted {
		return true
	}
	if isInternalCaller(r.Context()) {
		return true
	}
	initData := r.Header.Get(TelegramInitDataHdr)
	if initData == "" || p.botToken == "" {
		return false
	}
	user, err := telegram.VerifyWebAppInitData(initData, p.botToken, now, p.maxAge)
	if err != nil {
		return false
	}
	return p.adminIDs[user.ID]
}

func (api *API) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !api.auth.isAdminRequest(r, api.now()) {
			WriteError(w, http.StatusForbidden, CodeForbidden, "Read-only access: only authorized admins can perform this action.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (api *API) getAuthMe(w http.ResponseWriter, r *http.Request) {
	canManage := api.auth.isAdminRequest(r, api.now())
	role := "viewer"
	if canManage {
		role = "admin"
	}
	_ = WriteJSON(w, http.StatusOK, struct {
		Role                string `json:"role"`
		Restricted          bool   `json:"restricted"`
		CanManage           bool   `json:"canManage"`
		CanToggleAttendance bool   `json:"canToggleAttendance"`
	}{
		Role:                role,
		Restricted:          api.auth.restricted,
		CanManage:           canManage,
		CanToggleAttendance: true,
	})
}
