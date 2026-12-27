package main

import (
	"bufio"
	"context"
	"flag"
	"log"
	"os"
	"strings"
	"time"

	"fitball/internal/bot"
	"fitball/internal/telegram"
)

func main() {
	loadDotEnv(".env")

	baseURL := flag.String("url", strings.TrimSpace(os.Getenv("FITBALL_WEB_URL")), "Public HTTPS URL of the Vercel deployment (e.g. https://fitball.vercel.app)")
	secret := flag.String("secret", strings.TrimSpace(os.Getenv("TELEGRAM_WEBHOOK_SECRET")), "Optional webhook secret token")
	flag.Parse()

	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}
	appURL := strings.TrimRight(strings.TrimSpace(*baseURL), "/")
	if !strings.HasPrefix(appURL, "https://") {
		log.Fatalf("-url must be an https:// URL (got %q)", appURL)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	tg := telegram.NewClient(token, 15*time.Second)
	b := bot.New(tg, nil, bot.Options{
		WebAppURL:     appURL,
		SupportsWebUI: true,
	})
	if err := b.Setup(ctx); err != nil {
		log.Fatalf("bot setup failed: %v", err)
	}

	webhookURL := appURL + "/api/telegram"
	if err := tg.SetWebhook(ctx, webhookURL, strings.TrimSpace(*secret)); err != nil {
		log.Fatalf("setWebhook failed: %v", err)
	}
	log.Printf("Telegram webhook registered -> %s", webhookURL)
	log.Printf("Telegram Mini App menu button -> %s", appURL)
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k != "" {
			if _, exists := os.LookupEnv(k); !exists {
				_ = os.Setenv(k, v)
			}
		}
	}
}
