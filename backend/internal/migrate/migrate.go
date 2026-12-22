// Package migrate applies the embedded database migrations.
package migrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path"

	"fitball/migrations"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// Result describes the schema after Up or Check.
type Result struct {
	Applied      []string // file names applied by this call
	DBVersion    int64    // newest version applied to the database
	ImageVersion int64    // newest version embedded in this binary
}

// NewerDatabaseError means a newer release has already migrated the database.
type NewerDatabaseError struct {
	DBVersion    int64
	ImageVersion int64
}

func (e *NewerDatabaseError) Error() string {
	return fmt.Sprintf("database schema version %d is newer than this image supports (%d); "+
		"run a newer image, or restore the backup taken before the upgrade", e.DBVersion, e.ImageVersion)
}

// Up applies all pending migrations. It is safe to call from several processes
// at once: a PostgreSQL advisory lock lets one of them migrate at a time.
// It returns a NewerDatabaseError, and changes nothing, if the database is
// ahead of this binary.
func Up(ctx context.Context, db *sql.DB) (Result, error) {
	return up(ctx, db, migrations.FS)
}

// Check compares the schema versions without applying any migration.
func Check(ctx context.Context, db *sql.DB) (Result, error) {
	provider, err := newProvider(db, migrations.FS)
	if err != nil {
		return Result{}, err
	}
	return check(ctx, provider)
}

func up(ctx context.Context, db *sql.DB, files fs.FS) (Result, error) {
	provider, err := newProvider(db, files)
	if err != nil {
		return Result{}, err
	}
	// goose reports success when the database is ahead, so check first.
	if result, err := check(ctx, provider); err != nil {
		return result, err
	}

	applied, err := provider.Up(ctx)
	if err != nil {
		var partial *goose.PartialError
		if errors.As(err, &partial) {
			return Result{}, fmt.Errorf("migration %s failed: %w", path.Base(partial.Failed.Source.Path), partial.Err)
		}
		return Result{}, fmt.Errorf("apply migrations: %w", err)
	}

	// Check again: a newer instance may have migrated while this one waited.
	result, err := check(ctx, provider)
	for _, migration := range applied {
		result.Applied = append(result.Applied, path.Base(migration.Source.Path))
	}
	return result, err
}

func newProvider(db *sql.DB, files fs.FS) (*goose.Provider, error) {
	// Retry every second for up to 5 minutes.
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockTimeout(1, 300))
	if err != nil {
		return nil, fmt.Errorf("configure migration lock: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files, goose.WithSessionLocker(locker))
	if err != nil {
		return nil, fmt.Errorf("load migrations: %w", err)
	}
	return provider, nil
}

func check(ctx context.Context, provider *goose.Provider) (Result, error) {
	current, target, err := provider.GetVersions(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("read schema version: %w", err)
	}
	result := Result{DBVersion: current, ImageVersion: target}
	if current > target {
		return result, &NewerDatabaseError{DBVersion: current, ImageVersion: target}
	}
	return result, nil
}
