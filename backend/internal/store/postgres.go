package store

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Postgres owns the shared database handle. All operations require a context.
type Postgres struct {
	db *sql.DB
}

func Open(ctx context.Context, databaseURL string) (*Postgres, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &Postgres{db: db}, nil
}

const (
	retryInitialDelay = 250 * time.Millisecond
	retryMaxDelay     = 5 * time.Second
	pingTimeout       = 5 * time.Second
)

// OpenWithRetry waits up to timeout for the database to accept connections.
// target names the database in log lines and must not contain a password.
func OpenWithRetry(ctx context.Context, databaseURL, target string, timeout time.Duration) (*Postgres, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := waitForPing(ctx, db.PingContext, target, timeout); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Postgres{db: db}, nil
}

func waitForPing(ctx context.Context, ping func(context.Context) error, target string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	delay := retryInitialDelay
	for attempt := 1; ; attempt++ {
		// Bound each attempt so that one unanswered connection cannot use up the
		// whole wait.
		pingCtx, cancel := context.WithTimeout(ctx, min(pingTimeout, time.Until(deadline)))
		err := ping(pingCtx)
		cancel()
		if err == nil {
			log.Printf("database %s reachable", target)
			return nil
		}
		if ctx.Err() != nil {
			return fmt.Errorf("stopped while waiting for database %s: %w", target, ctx.Err())
		}
		// pgx spreads connection errors over several lines.
		log.Printf("waiting for database %s (attempt %d): %s", target, attempt, strings.Join(strings.Fields(err.Error()), " "))
		if time.Until(deadline) <= delay {
			return fmt.Errorf("database not reachable after %s: %w", timeout, err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("stopped while waiting for database %s: %w", target, ctx.Err())
		case <-time.After(delay):
		}
		delay = min(delay*2, retryMaxDelay)
	}
}

func (p *Postgres) Ping(ctx context.Context) error {
	return p.db.PingContext(ctx)
}

func (p *Postgres) Close() error {
	return p.db.Close()
}

// DB exposes the standard handle for stores that need specialized queries.
func (p *Postgres) DB() *sql.DB {
	return p.db
}

func (p *Postgres) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return p.db.ExecContext(ctx, query, args...)
}

func (p *Postgres) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return p.db.QueryContext(ctx, query, args...)
}

func (p *Postgres) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return p.db.QueryRowContext(ctx, query, args...)
}

// WithTx commits only when fn succeeds. The deferred rollback also covers
// panics and early returns; rollback after a successful commit is a no-op.
func (p *Postgres) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}
