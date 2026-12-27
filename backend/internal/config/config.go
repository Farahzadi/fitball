// Package config loads the server settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	defaultHTTPAddress      = "127.0.0.1:8080"
	defaultStaticDir        = "frontend/dist"
	defaultDBConnectTimeout = 60 * time.Second
)

// Keys lists every variable the application reads. A test checks that each one
// is documented in .env.example.
var Keys = []string{
	"DATABASE_URL",
	"POSTGRES_HOST",
	"POSTGRES_PORT",
	"POSTGRES_DB",
	"POSTGRES_USER",
	"POSTGRES_PASSWORD",
	"POSTGRES_SSLMODE",
	"HTTP_ADDR",
	"STATIC_DIR",
	"MIGRATE_ON_START",
	"DB_CONNECT_TIMEOUT",
	"TELEGRAM_BOT_TOKEN",
	"TELEGRAM_BOT_USERNAME",
	"TELEGRAM_WEBHOOK_SECRET",
	"FITBALL_WEB_URL",
	"ADMIN_TELEGRAM_USER_IDS",
}

var sslModes = []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"}

type Config struct {
	// DatabaseURL contains the password. Log DatabaseTarget instead.
	DatabaseURL           string
	HTTPAddress           string
	StaticDir             string
	MigrateOnStart        bool
	DBConnectTimeout      time.Duration
	TelegramBotToken      string
	TelegramBotUsername   string
	TelegramWebhookSecret string
	FitballWebURL         string
	AdminTelegramUserIDs  string

	databaseTarget string
}

// ParseAdminUserIDs parses a comma-separated list of positive Telegram user IDs.
func ParseAdminUserIDs(raw string) ([]int64, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parts := strings.Split(trimmed, ",")
	seen := make(map[int64]bool, len(parts))
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		token := strings.TrimSpace(part)
		if token == "" {
			continue
		}
		id, err := strconv.ParseInt(token, 10, 64)
		if err != nil || id <= 0 {
			return nil, errors.New("ADMIN_TELEGRAM_USER_IDS must be a comma-separated list of positive Telegram user IDs")
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// AdminUserIDs returns the parsed authorized admin Telegram user IDs.
func (c Config) AdminUserIDs() []int64 {
	ids, _ := ParseAdminUserIDs(c.AdminTelegramUserIDs)
	return ids
}

// DatabaseTarget returns host:port/dbname, which is safe to log.
func (c Config) DatabaseTarget() string {
	return c.databaseTarget
}

// Load reads the settings through getenv. Errors name the setting at fault and
// never include its value, which may be a secret.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		StaticDir:        valueOr(getenv("STATIC_DIR"), defaultStaticDir),
		MigrateOnStart:   true,
		DBConnectTimeout: defaultDBConnectTimeout,
	}

	var err error
	if cfg.DatabaseURL, cfg.databaseTarget, err = loadDatabase(getenv); err != nil {
		return Config{}, err
	}
	if cfg.HTTPAddress, err = LoadHTTPAddress(getenv); err != nil {
		return Config{}, err
	}
	if value := getenv("MIGRATE_ON_START"); value != "" {
		if cfg.MigrateOnStart, err = strconv.ParseBool(value); err != nil {
			return Config{}, errors.New("MIGRATE_ON_START must be true or false")
		}
	}
	if value := getenv("DB_CONNECT_TIMEOUT"); value != "" {
		cfg.DBConnectTimeout, err = time.ParseDuration(value)
		if err != nil || cfg.DBConnectTimeout <= 0 {
			return Config{}, errors.New("DB_CONNECT_TIMEOUT must be a positive duration such as 60s")
		}
	}
	cfg.TelegramBotToken = strings.TrimSpace(getenv("TELEGRAM_BOT_TOKEN"))
	cfg.TelegramBotUsername = strings.TrimSpace(getenv("TELEGRAM_BOT_USERNAME"))
	cfg.TelegramWebhookSecret = strings.TrimSpace(getenv("TELEGRAM_WEBHOOK_SECRET"))
	cfg.FitballWebURL = strings.TrimRight(strings.TrimSpace(getenv("FITBALL_WEB_URL")), "/")
	cfg.AdminTelegramUserIDs = strings.TrimSpace(getenv("ADMIN_TELEGRAM_USER_IDS"))
	if _, err := ParseAdminUserIDs(cfg.AdminTelegramUserIDs); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// LoadHTTPAddress reads only HTTP_ADDR, so the health check works without the
// database settings.
func LoadHTTPAddress(getenv func(string) string) (string, error) {
	address := valueOr(getenv("HTTP_ADDR"), defaultHTTPAddress)
	if _, port, err := net.SplitHostPort(address); err != nil || port == "" {
		return "", errors.New("HTTP_ADDR must be host:port")
	}
	return address, nil
}

func loadDatabase(getenv func(string) string) (databaseURL, target string, err error) {
	if databaseURL = getenv("DATABASE_URL"); databaseURL != "" {
		parsed, err := pgconn.ParseConfig(databaseURL)
		if err != nil {
			// The parse error can quote the URL, so it is not wrapped.
			return "", "", errors.New("DATABASE_URL must be a valid PostgreSQL connection URL")
		}
		return databaseURL, formatTarget(parsed.Host, strconv.Itoa(int(parsed.Port)), parsed.Database), nil
	}

	password := getenv("POSTGRES_PASSWORD")
	if password == "" {
		return "", "", errors.New("POSTGRES_PASSWORD is required (or set DATABASE_URL)")
	}
	port := valueOr(getenv("POSTGRES_PORT"), "5432")
	if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
		return "", "", errors.New("POSTGRES_PORT must be a port number between 1 and 65535")
	}
	sslMode := valueOr(getenv("POSTGRES_SSLMODE"), "disable")
	if !slices.Contains(sslModes, sslMode) {
		return "", "", errors.New("POSTGRES_SSLMODE must be disable, allow, prefer, require, verify-ca or verify-full")
	}
	host := valueOr(getenv("POSTGRES_HOST"), "localhost")
	name := valueOr(getenv("POSTGRES_DB"), "fitball")

	built := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(valueOr(getenv("POSTGRES_USER"), "fitball"), password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + name,
		RawQuery: url.Values{"sslmode": {sslMode}}.Encode(),
	}
	return built.String(), formatTarget(host, port, name), nil
}

func formatTarget(host, port, name string) string {
	return fmt.Sprintf("%s/%s", net.JoinHostPort(host, port), name)
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
