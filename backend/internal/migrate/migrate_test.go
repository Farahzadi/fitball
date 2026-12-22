package migrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"fitball/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const defaultTestDatabaseURL = "postgres://postgres:postgres@localhost:5432/fitball_test?sslmode=disable"

// newSchema returns a connector for an empty schema of its own. The store tests
// use the public schema of the same database in parallel.
func newSchema(t *testing.T) (connect func() *sql.DB) {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = defaultTestDatabaseURL
	}
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal("parse TEST_DATABASE_URL")
	}
	host := parsed.Hostname()
	if (host != "localhost" && host != "127.0.0.1" && host != "::1") || parsed.Path != "/fitball_test" {
		t.Fatal("integration tests require a local fitball_test database")
	}

	open := func(u string) *sql.DB {
		db, err := sql.Open("pgx", u)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}
	admin := open(databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := admin.PingContext(ctx); err != nil {
		t.Skipf("PostgreSQL test database unavailable: %v", err)
	}
	schema := fmt.Sprintf("migrate_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Errorf("drop schema: %v", err)
		}
	})

	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	return func() *sql.DB { return open(parsed.String()) }
}

func appliedRows(t *testing.T, db *sql.DB) (rows, distinct int) {
	t.Helper()
	err := db.QueryRow(`SELECT count(*), count(DISTINCT version_id) FROM goose_db_version WHERE version_id > 0`).Scan(&rows, &distinct)
	if err != nil {
		t.Fatal(err)
	}
	return rows, distinct
}

func migrationCount(t *testing.T) int {
	t.Helper()
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	return len(names)
}

func TestUpIsIdempotent(t *testing.T) {
	db := newSchema(t)()
	want := migrationCount(t)

	first, err := Up(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Applied) != want || first.DBVersion != first.ImageVersion || first.Applied[0] != "00001_initial.sql" {
		t.Errorf("first run = %+v, want %d migrations", first, want)
	}

	second, err := Up(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Applied) != 0 || second.DBVersion != first.DBVersion {
		t.Errorf("second run = %+v, want no migrations", second)
	}
}

func TestUpConcurrently(t *testing.T) {
	connect := newSchema(t)
	databases := []*sql.DB{connect(), connect(), connect()}
	errs := make([]error, len(databases))
	var group sync.WaitGroup
	for i, db := range databases {
		group.Go(func() { _, errs[i] = Up(t.Context(), db) })
	}
	group.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	if rows, distinct := appliedRows(t, databases[0]); rows != migrationCount(t) || distinct != rows {
		t.Errorf("version table has %d rows for %d versions, want %d", rows, distinct, migrationCount(t))
	}
}

func TestUpNamesTheFailingMigration(t *testing.T) {
	db := newSchema(t)()
	files := fstest.MapFS{
		"00001_good.sql":   {Data: []byte("-- +goose Up\nCREATE TABLE good (id int);\n")},
		"00002_broken.sql": {Data: []byte("-- +goose Up\nCREATE TABLE half (id int);\nSELECT no_such_column;\n")},
	}
	_, err := up(t.Context(), db, files)
	if err == nil || !strings.Contains(err.Error(), "migration 00002_broken.sql failed") {
		t.Fatalf("error = %v, want it to name 00002_broken.sql", err)
	}
	var half *string
	if err := db.QueryRow(`SELECT to_regclass('half')`).Scan(&half); err != nil {
		t.Fatal(err)
	}
	if half != nil {
		t.Error("the failed migration was not rolled back")
	}
}

func TestNewerDatabaseIsRefused(t *testing.T) {
	db := newSchema(t)()
	current, err := Up(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	newer := current.ImageVersion + 2
	if _, err := db.Exec(`INSERT INTO goose_db_version (version_id, is_applied) VALUES ($1, true)`, newer); err != nil {
		t.Fatal(err)
	}
	rowsBefore, _ := appliedRows(t, db)

	for name, call := range map[string]func(context.Context, *sql.DB) (Result, error){"Up": Up, "Check": Check} {
		_, err := call(t.Context(), db)
		var newerErr *NewerDatabaseError
		if !errors.As(err, &newerErr) || newerErr.DBVersion != newer || newerErr.ImageVersion != current.ImageVersion {
			t.Errorf("%s error = %v, want NewerDatabaseError for %d and %d", name, err, newer, current.ImageVersion)
		}
	}
	if rowsAfter, _ := appliedRows(t, db); rowsAfter != rowsBefore {
		t.Errorf("version rows changed from %d to %d", rowsBefore, rowsAfter)
	}
}

func TestCheckAppliesNothing(t *testing.T) {
	db := newSchema(t)()
	result, err := Check(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if result.DBVersion != 0 || result.ImageVersion == 0 || len(result.Applied) != 0 {
		t.Errorf("result = %+v", result)
	}
	if rows, _ := appliedRows(t, db); rows != 0 {
		t.Errorf("Check applied %d migrations", rows)
	}
}
