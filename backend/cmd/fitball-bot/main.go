package main

import (
	"bufio"
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"fitball/internal/bot"
	"fitball/internal/config"
	"fitball/internal/fitball"
	"fitball/internal/telegram"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[fitball-bot] ")

	loadDotEnv(".env")

	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}
	apiURL := strings.TrimRight(strings.TrimSpace(os.Getenv("FITBALL_API_URL")), "/")
	if apiURL == "" {
		apiURL = "http://localhost:8080"
	}
	webURL := strings.TrimRight(strings.TrimSpace(os.Getenv("FITBALL_WEB_URL")), "/")
	if webURL == "" && strings.HasPrefix(strings.ToLower(apiURL), "https://") {
		webURL = apiURL
	}
	adminIDs, err := config.ParseAdminUserIDs(os.Getenv("ADMIN_TELEGRAM_USER_IDS"))
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	pollTimeout := 30 * time.Second
	if raw := strings.TrimSpace(os.Getenv("TELEGRAM_POLL_TIMEOUT")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d < time.Second || d > 60*time.Second {
			log.Fatalf("TELEGRAM_POLL_TIMEOUT must be between 1s and 60s")
		}
		pollTimeout = d
	}

	httpTimeout := 15 * time.Second
	if raw := strings.TrimSpace(os.Getenv("FITBALL_HTTP_TIMEOUT")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d < time.Second {
			log.Fatalf("FITBALL_HTTP_TIMEOUT must be >= 1s")
		}
		httpTimeout = d
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	apiClient := fitball.NewClient(apiURL, httpTimeout)
	healthCtx, cancelHealth := context.WithTimeout(ctx, 5*time.Second)
	if err := apiClient.Health(healthCtx); err != nil {
		log.Printf("warning: Fitball health check at %s failed: %v", apiURL, err)
	} else {
		log.Printf("connected to Fitball API at %s", apiURL)
	}
	cancelHealth()

	tgClient := telegram.NewClient(token, pollTimeout)
	b := bot.New(tgClient, apiClient, bot.Options{
		WebAppURL:     webURL,
		SupportsWebUI: strings.HasPrefix(strings.ToLower(webURL), "https://"),
		PollTimeout:   pollTimeout,
		AdminUserIDs:  adminIDs,
	})

	if err := b.Setup(ctx); err != nil {
		log.Fatalf("failed to initialize Telegram bot: %v", err)
	}

	log.Printf("polling for Telegram updates...")
	if err := b.Run(ctx); err != nil {
		log.Fatalf("bot stopped with error: %v", err)
	}
	log.Printf("shut down cleanly")
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}
