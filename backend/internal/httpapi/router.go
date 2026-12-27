package httpapi

import (
	"math/rand/v2"
	"mime"
	"net/http"
	"strings"
	"time"

	"fitball/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type API struct {
	store      playerStore
	drafts     draftStore
	matches    matchStore
	settings   settingsStore
	attendance attendanceStore
	auth       authPolicy
	newRNG     func() *rand.Rand
	now        func() time.Time
}

func NewRouter(database *store.Postgres) http.Handler {
	return newRouterWithAuth(database, AuthConfig{})
}

func NewRouterWithAuth(database *store.Postgres, auth AuthConfig) http.Handler {
	return newRouterWithAuth(database, auth)
}

func newRouter(playerStore playerStore) http.Handler {
	return newRouterWithAuth(playerStore, AuthConfig{})
}

func newRouterWithAuth(playerStore playerStore, auth AuthConfig) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(jsonRecovery)
	router.Use(middleware.Timeout(30 * time.Second))
	router.Use(jsonRequestPolicy)

	api := &API{
		store:  playerStore,
		auth:   newAuthPolicy(auth),
		newRNG: newDraftRNG,
		now:    time.Now,
	}
	if drafts, ok := playerStore.(draftStore); ok {
		api.drafts = drafts
	}
	if matches, ok := playerStore.(matchStore); ok {
		api.matches = matches
	}
	if settings, ok := playerStore.(settingsStore); ok {
		api.settings = settings
	}
	if attendance, ok := playerStore.(attendanceStore); ok {
		api.attendance = attendance
	}
	router.Route("/api/v1", func(router chi.Router) {
		router.Get("/auth/me", api.getAuthMe)
		router.Route("/players", api.registerPlayerRoutes)
		router.Route("/drafts", api.registerDraftRoutes)
		router.Route("/settings/team-count", api.registerSettingsRoutes)
		router.Route("/attendance", api.registerAttendanceRoutes)
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed.")
	})
	router.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		WriteError(w, http.StatusNotFound, "NOT_FOUND", "Route not found.")
	})

	return router
}

func jsonRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		defer func() {
			if recover() != nil {
				WriteInternalError(w)
			}
		}()
		next.ServeHTTP(w, request)
	})
}

func jsonRequestPolicy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost && request.Method != http.MethodPut && request.Method != http.MethodPatch {
			next.ServeHTTP(w, request)
			return
		}
		if request.Body != nil {
			request.Body = http.MaxBytesReader(w, request.Body, maxJSONBodyBytes)
		}
		// Every non-empty JSON body must declare application/json.
		if request.ContentLength != 0 {
			mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
			if err != nil || !strings.EqualFold(mediaType, "application/json") {
				WriteError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Request body must use Content-Type: application/json.")
				return
			}
		}
		next.ServeHTTP(w, request)
	})
}

func (api *API) registerPlayerRoutes(router chi.Router) {
	router.Get("/", api.listPlayers)
	router.With(api.requireAdmin).Post("/", api.createPlayer)
	router.With(api.requireAdmin).Put("/{playerId}", api.updatePlayer)
}

func (api *API) registerDraftRoutes(router chi.Router) {
	router.With(api.requireAdmin).Post("/", api.saveDraft)
	router.With(api.requireAdmin).Post("/preview", api.previewDraft)
	router.Get("/", api.listDrafts)
	router.Get("/{draftId}", api.getDraft)
	router.Route("/{draftId}/matches", func(router chi.Router) {
		router.Get("/", api.listMatches)
		router.With(api.requireAdmin).Post("/", api.createMatch)
		router.With(api.requireAdmin).Put("/{matchId}", api.replaceMatch)
		router.With(api.requireAdmin).Delete("/{matchId}", api.deleteMatch)
	})
}

func (api *API) registerSettingsRoutes(router chi.Router) {
	router.Get("/", api.getTeamCount)
	router.With(api.requireAdmin).Put("/", api.updateTeamCount)
}

func (api *API) registerAttendanceRoutes(router chi.Router) {
	router.Get("/", api.getAttendance)
	router.Put("/{playerId}", api.setPlayerAttendance)
	router.With(api.requireAdmin).Delete("/", api.clearAttendance)
}
