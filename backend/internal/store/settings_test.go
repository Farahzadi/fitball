package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"fitball/internal/domain"
)

func TestPostgresDefaultTeamCountPersistence(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	initial, err := database.GetTeamCount(ctx)
	if err != nil || initial != 3 {
		t.Fatalf("initial default = %d, err = %v", initial, err)
	}
	createStoredDraftPlayers(t, database, 9)
	updated, err := database.UpdateTeamCount(ctx, 4)
	if err != nil || updated != 4 {
		t.Fatalf("UpdateTeamCount = %d, %v", updated, err)
	}
	persisted, err := database.GetTeamCount(ctx)
	if err != nil || persisted != 4 {
		t.Errorf("persisted default = %d, %v", persisted, err)
	}
	for _, count := range []int{0, 1, -1, 10} {
		if _, err := database.UpdateTeamCount(ctx, count); err == nil {
			t.Errorf("invalid count %d unexpectedly succeeded", count)
		} else {
			var countError *domain.TeamCountError
			if !errors.As(err, &countError) {
				t.Errorf("count %d error = %T %v", count, err, err)
			}
		}
		persisted, _ = database.GetTeamCount(ctx)
		if persisted != 4 {
			t.Errorf("invalid count %d changed default to %d", count, persisted)
		}
	}
	if got := countTestRows(t, database, "players"); got != 9 {
		t.Errorf("settings updates changed player pool: %d", got)
	}
	if got := countTestRows(t, database, "draft_results"); got != 0 {
		t.Errorf("settings updates generated %d drafts", got)
	}
}

func TestPostgresInitialDefaultNonRetroactiveAndInsufficientUpdates(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	createStoredDraftPlayers(t, database, 1)
	initial, err := database.GetTeamCount(ctx)
	if err != nil || initial != 3 {
		t.Errorf("small-pool initial default = %d, %v", initial, err)
	}
	if _, err := database.UpdateTeamCount(ctx, 2); !errors.Is(err, domain.ErrInsufficientPlayers) {
		t.Errorf("update error = %v, want ErrInsufficientPlayers", err)
	}
	after, _ := database.GetTeamCount(ctx)
	if after != 3 {
		t.Errorf("failed update changed default to %d", after)
	}
}

func TestPostgresSettingsConcurrentPlayerCountValidation(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	createStoredDraftPlayers(t, database, 9)
	blocker, err := database.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := blocker.ExecContext(ctx, `LOCK TABLE players IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}

	type updateResult struct {
		count int
		err   error
	}
	finished := make(chan updateResult, 1)
	go func() {
		count, err := database.UpdateTeamCount(ctx, 9)
		finished <- updateResult{count: count, err: err}
	}()
	time.Sleep(30 * time.Millisecond)
	if _, err := blocker.ExecContext(ctx, `DELETE FROM players`); err != nil {
		t.Fatal(err)
	}
	if err := blocker.Commit(); err != nil {
		t.Fatal(err)
	}
	result := <-finished
	if !errors.Is(result.err, domain.ErrInsufficientPlayers) {
		t.Errorf("concurrent update = %d, %v; want insufficient players", result.count, result.err)
	}
	persisted, err := database.GetTeamCount(ctx)
	if err != nil || persisted != 3 {
		t.Errorf("default after concurrent rejection = %d, %v", persisted, err)
	}
}
