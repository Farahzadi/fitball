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
	store    playerStore
	drafts   draftStore
	matches  matchStore
	settings settingsStore
	newRNG   func() *rand.Rand
	now      func() time.Time
}

func NewRouter(database *store.Postgres) http.Handler {
	return newRouter(database)
}

func newRouter(playerStore playerStore) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(jsonRecovery)
	router.Use(middleware.Timeout(30 * time.Second))
	router.Use(jsonRequestPolicy)

	api := &API{store: playerStore, newRNG: newDraftRNG, now: time.Now}
	if drafts, ok := playerStore.(draftStore); ok {
		api.drafts = drafts
	}
	if matches, ok := playerStore.(matchStore); ok {
		api.matches = matches
	}
	if settings, ok := playerStore.(settingsStore); ok {
		api.settings = settings
	}
	router.Route("/api/v1", func(router chi.Router) {
		router.Route("/players", api.registerPlayerRoutes)
		router.Route("/drafts", api.registerDraftRoutes)
		router.Route("/settings/team-count", api.registerSettingsRoutes)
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
	router.Post("/", api.createPlayer)
	router.Get("/", api.listPlayers)
	router.Put("/{playerId}", api.updatePlayer)
}

func (api *API) registerDraftRoutes(router chi.Router) {
	router.Post("/", api.saveDraft)
	router.Post("/preview", api.previewDraft)
	router.Get("/", api.listDrafts)
	router.Get("/{draftId}", api.getDraft)
	router.Route("/{draftId}/matches", func(router chi.Router) {
		router.Get("/", api.listMatches)
		router.Post("/", api.createMatch)
		router.Put("/{matchId}", api.replaceMatch)
		router.Delete("/{matchId}", api.deleteMatch)
	})
}

func (api *API) registerSettingsRoutes(router chi.Router) {
	router.Get("/", api.getTeamCount)
	router.Put("/", api.updateTeamCount)
}
