package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"fitball/internal/config"
	"fitball/internal/httpapi"
	"fitball/internal/migrate"
	"fitball/internal/store"
)

// Set at build time with -ldflags "-X main.version=… -X main.commit=…".
var (
	version = "dev"
	commit  = "unknown"
)

const usage = "usage: fitball [serve|migrate|healthcheck|version]"

type pinger interface {
	Ping(context.Context) error
}

func newApplicationHandler(database *store.Postgres, health pinger, staticDir string) http.Handler {
	mux := http.NewServeMux()
	api := httpapi.NewRouter(database)
	mux.Handle("/api/v1", api)
	mux.Handle("/api/v1/", api)
	mux.Handle("/healthz", healthHandler(health))
	mux.Handle("/", spaHandler(staticDir))
	return mux
}

// healthHandler reports whether the database is reachable. Details go to the
// log only, because the endpoint is open to anyone.
func healthHandler(database pinger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		defer cancel()

		status, body := http.StatusOK, `{"status":"ok"}`
		if err := database.Ping(ctx); err != nil {
			log.Printf("health check: %v", err)
			status, body = http.StatusServiceUnavailable, `{"status":"unavailable"}`
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body+"\n")
	})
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

// openDatabase waits for the database and brings its schema up to date, or only
// checks the schema version when applyMigrations is false.
func openDatabase(ctx context.Context, cfg config.Config, applyMigrations bool) (*store.Postgres, error) {
	database, err := store.OpenWithRetry(ctx, cfg.DatabaseURL, cfg.DatabaseTarget(), cfg.DBConnectTimeout)
	if err != nil {
		return nil, err
	}
	if err := prepareSchema(ctx, database, applyMigrations); err != nil {
		_ = database.Close()
		return nil, err
	}
	return database, nil
}

func prepareSchema(ctx context.Context, database *store.Postgres, applyMigrations bool) error {
	if !applyMigrations {
		result, err := migrate.Check(ctx, database.DB())
		if err == nil && result.DBVersion < result.ImageVersion {
			log.Printf("WARNING: database schema version %d is older than this image expects (%d); run \"fitball migrate\"",
				result.DBVersion, result.ImageVersion)
		}
		return err
	}
	result, err := migrate.Up(ctx, database.DB())
	if err != nil {
		return err
	}
	for _, name := range result.Applied {
		log.Printf("migrations: applied %s", name)
	}
	log.Printf("migrations: %d applied, now at version %d", len(result.Applied), result.DBVersion)
	return nil
}

func closeDatabase(database *store.Postgres) {
	if err := database.Close(); err != nil {
		log.Printf("close database: %v", err)
	}
}

func runMigrate(ctx context.Context) error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	database, err := openDatabase(ctx, cfg, true)
	if err != nil {
		return err
	}
	closeDatabase(database)
	return nil
}

// healthURL returns the address the server can be reached on from its own host.
func healthURL(httpAddress string) (string, error) {
	host, port, err := net.SplitHostPort(httpAddress)
	if err != nil {
		return "", err
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/healthz", nil
}

func runHealthcheck(ctx context.Context) error {
	address, err := config.LoadHTTPAddress(os.Getenv)
	if err != nil {
		return err
	}
	target, err := healthURL(address)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unhealthy: %s", response.Status)
	}
	return nil
}

func runServe(ctx context.Context) error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	log.Printf("fitball %s (%s) starting", version, commit)
	if _, err := os.Stat(filepath.Join(cfg.StaticDir, "index.html")); err != nil {
		log.Printf("WARNING: web app not found: %v", err)
	}
	database, err := openDatabase(ctx, cfg, cfg.MigrateOnStart)
	if err != nil {
		return err
	}
	defer closeDatabase(database)

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           newApplicationHandler(database, database, cfg.StaticDir),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErrors := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", cfg.HTTPAddress)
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

func run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	command := "serve"
	if len(args) > 0 {
		command = args[0]
	}
	if len(args) > 1 {
		return errors.New(usage)
	}
	switch command {
	case "serve":
		return runServe(ctx)
	case "migrate":
		return runMigrate(ctx)
	case "healthcheck":
		return runHealthcheck(ctx)
	case "version":
		fmt.Printf("fitball %s (%s)\n", version, commit)
		return nil
	default:
		return errors.New(usage)
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
