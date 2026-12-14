package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"fitball/internal/httpapi"
	"fitball/internal/store"
)

type config struct {
	httpAddress string
	databaseURL string
	staticDir   string
}

func loadConfig() (config, error) {
	cfg := config{
		httpAddress: "127.0.0.1:8080",
		databaseURL: os.Getenv("DATABASE_URL"),
		staticDir:   "frontend/dist",
	}
	if address := os.Getenv("HTTP_ADDR"); address != "" {
		cfg.httpAddress = address
	}
	if staticDir := os.Getenv("STATIC_DIR"); staticDir != "" {
		cfg.staticDir = staticDir
	}
	if cfg.databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is required")
	}
	return cfg, nil
}

func newApplicationHandler(database *store.Postgres, staticDir string) http.Handler {
	mux := http.NewServeMux()
	api := httpapi.NewRouter(database)
	mux.Handle("/api/v1", api)
	mux.Handle("/api/v1/", api)
	mux.Handle("/", spaHandler(staticDir))
	return mux
}

func spaHandler(staticDir string) http.Handler {
	files := http.FileServer(http.Dir(staticDir))
	index := filepath.Join(staticDir, "index.html")
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		cleanPath := filepath.Clean(strings.TrimPrefix(request.URL.Path, "/"))
		if cleanPath != "." && cleanPath != "index.html" {
			info, err := os.Stat(filepath.Join(staticDir, cleanPath))
			if err == nil && !info.IsDir() {
				files.ServeHTTP(w, request)
				return
			}
			if request.URL.Path == "/" || strings.HasPrefix(request.URL.Path, "/assets/") {
				files.ServeHTTP(w, request)
				return
			}
		}
		http.ServeFile(w, request, index)
	})
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	database, err := store.Open(startupCtx, cfg.databaseURL)
	cancelStartup()
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}()

	server := &http.Server{
		Addr:              cfg.httpAddress,
		Handler:           newApplicationHandler(database, cfg.staticDir),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErrors := make(chan error, 1)
	go func() {
		log.Printf("API listening on http://%s", cfg.httpAddress)
		serveErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down HTTP server: %w", err)
	}
	if err := <-serveErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
