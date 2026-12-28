package config

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{"POSTGRES_PASSWORD": "secret"}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		DatabaseURL:      "postgres://fitball:secret@localhost:5432/fitball?sslmode=disable",
		HTTPAddress:      "127.0.0.1:8080",
		StaticDir:        "frontend/dist",
		MigrateOnStart:   true,
		DBConnectTimeout: time.Minute,
		databaseTarget:   "localhost:5432/fitball",
	}
	if cfg != want {
		t.Errorf("config = %+v, want %+v", cfg, want)
	}
}

func TestLoadOverrides(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"POSTGRES_PASSWORD": "ignored", "POSTGRES_HOST": "ignored",
		"DATABASE_URL":       "postgres://user:hunter2@db.example.com:6000/league?sslmode=require",
		"HTTP_ADDR":          ":9000",
		"STATIC_DIR":         "/app/web",
		"MIGRATE_ON_START":   "false",
		"DB_CONNECT_TIMEOUT": "5s",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		DatabaseURL:      "postgres://user:hunter2@db.example.com:6000/league?sslmode=require",
		HTTPAddress:      ":9000",
		StaticDir:        "/app/web",
		DBConnectTimeout: 5 * time.Second,
		databaseTarget:   "db.example.com:6000/league",
	}
	if cfg != want {
		t.Errorf("config = %+v, want %+v", cfg, want)
	}
}

func TestLoadEscapesCredentials(t *testing.T) {
	const user, password = "us:er@x", `p@:/?#%&= "w`
	cfg, err := Load(env(map[string]string{"POSTGRES_USER": user, "POSTGRES_PASSWORD": password}))
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := pgconn.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.User != user || parsed.Password != password || parsed.Host != "localhost" || parsed.Database != "fitball" {
		t.Errorf("round trip gave user %q, password %q, host %q, database %q",
			parsed.User, parsed.Password, parsed.Host, parsed.Database)
	}
	if strings.Contains(cfg.DatabaseTarget(), password) {
		t.Error("DatabaseTarget contains the password")
	}
}

func TestLoadErrorsNameTheSettingWithoutItsValue(t *testing.T) {
	for _, test := range []struct {
		name, key, value, want string
	}{
		{"missing password", "POSTGRES_PASSWORD", "", "POSTGRES_PASSWORD is required (or set DATABASE_URL)"},
		{"bad URL", "DATABASE_URL", "postgres://u:hunter2@h:bad/db", "DATABASE_URL must be a valid"},
		{"port not a number", "POSTGRES_PORT", "hunter2", "POSTGRES_PORT must be a port number between 1 and 65535"},
		{"port zero", "POSTGRES_PORT", "0", "POSTGRES_PORT must be"},
		{"port too large", "POSTGRES_PORT", "65536", "POSTGRES_PORT must be"},
		{"bad sslmode", "POSTGRES_SSLMODE", "hunter2", "POSTGRES_SSLMODE must be"},
		{"bad address", "HTTP_ADDR", "hunter2", "HTTP_ADDR must be host:port"},
		{"address without port", "HTTP_ADDR", "hunter2:", "HTTP_ADDR must be host:port"},
		{"bad boolean", "MIGRATE_ON_START", "hunter2", "MIGRATE_ON_START must be true or false"},
		{"bad duration", "DB_CONNECT_TIMEOUT", "hunter2", "DB_CONNECT_TIMEOUT must be a positive duration such as 60s"},
		{"negative duration", "DB_CONNECT_TIMEOUT", "-1s", "DB_CONNECT_TIMEOUT must be"},
		{"bad admin user IDs", "ADMIN_TELEGRAM_USER_IDS", "123,hunter2", "ADMIN_TELEGRAM_USER_IDS must be"},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := map[string]string{"POSTGRES_PASSWORD": "secret"}
			values[test.key] = test.value
			_, err := Load(env(values))
			if err == nil || !strings.HasPrefix(err.Error(), test.want) {
				t.Fatalf("error = %v, want prefix %q", err, test.want)
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("error leaks the value: %v", err)
			}
		})
	}
}

func TestLoadHTTPAddressNeedsNoDatabaseSettings(t *testing.T) {
	address, err := LoadHTTPAddress(env(map[string]string{"HTTP_ADDR": ":8080"}))
	if err != nil || address != ":8080" {
		t.Errorf("address = %q, error = %v", address, err)
	}
}

// Every variable that Load asks for must be in Keys, and every key must be
// documented in .env.example, either set or commented out.
func TestSettingsAreDocumented(t *testing.T) {
	read := map[string]bool{}
	for _, values := range []map[string]string{
		{"POSTGRES_PASSWORD": "secret"},
		{"DATABASE_URL": "postgres://u:p@h/db"},
	} {
		if _, err := Load(func(key string) string {
			read[key] = true
			return values[key]
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range Keys {
		if !read[key] {
			t.Errorf("Keys lists %s, but Load never reads it", key)
		}
		delete(read, key)
	}
	for key := range read {
		t.Errorf("Load reads %s, but Keys does not list it", key)
	}

	example, err := os.ReadFile("../../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range Keys {
		if !regexp.MustCompile(`(?m)^(# )?` + key + `=`).Match(example) {
			t.Errorf(".env.example does not document %s", key)
		}
	}
}
