package store

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"sync"
	"testing"
	"time"

	"fitball/internal/domain"
)

func createStoredDraftPlayers(t *testing.T, database *Postgres, count int) []domain.Player {
	t.Helper()
	players := make([]domain.Player, 0, count)
	for index := 0; index < count; index++ {
		input := storeTestInput(fmt.Sprintf("P%02d", index+1))
		input.Attributes.Strength = index + 1
		player, err := database.CreatePlayer(context.Background(), input)
		if err != nil {
			t.Fatalf("create player %d: %v", index, err)
		}
		players = append(players, player)
	}
	return players
}

func assertCompleteDraft(t *testing.T, result domain.DraftResult, playerCount, teamCount int) {
	t.Helper()
	if !canonicalTestUUID(result.ID) || result.CreatedAt.IsZero() || result.TeamCount != teamCount || len(result.Teams) != teamCount {
		t.Fatalf("invalid draft identity/shape: %+v", result)
	}
	seen := make(map[string]domain.SnapshotPlayer, playerCount)
	for index, team := range result.Teams {
		if !canonicalTestUUID(team.ID) || team.Number != index+1 {
			t.Errorf("team identity/number = %+v", team)
		}
		wantSize := playerCount / teamCount
		if index < playerCount%teamCount {
			wantSize++
		}
		if len(team.Players) != wantSize {
			t.Errorf("team %d size = %d, want %d", team.Number, len(team.Players), wantSize)
		}
		total := 0.0
		for _, player := range team.Players {
			if !canonicalTestUUID(player.ID) || seen[player.PlayerID].PlayerID != "" {
				t.Errorf("invalid/duplicate snapshot: %+v", player)
			}
			seen[player.PlayerID] = player
			total = math.Round((total+player.Overall)*10) / 10
		}
		if team.TotalStrength != total {
			t.Errorf("team %d total = %v, want %v", team.Number, team.TotalStrength, total)
		}
	}
	if len(seen) != playerCount {
		t.Errorf("snapshot count = %d, want %d", len(seen), playerCount)
	}
}

func TestPostgresDraftTransactionRoundTrip(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	players := createStoredDraftPlayers(t, database, 9)
	created, err := database.CreateDraft(ctx, nil)
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}
	assertCompleteDraft(t, created, 9, 3)
	for _, tableAndCount := range []struct {
		table string
		count int
	}{{"draft_results", 1}, {"draft_players", 9}, {"teams", 3}, {"team_players", 9}} {
		if got := countTestRows(t, database, tableAndCount.table); got != tableAndCount.count {
			t.Errorf("%s count = %d, want %d", tableAndCount.table, got, tableAndCount.count)
		}
	}

	loaded, err := database.GetDraft(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded, created) {
		t.Errorf("loaded draft differs:\n%+v\n%+v", loaded, created)
	}
	current := make(map[string]domain.Player, len(players))
	for _, player := range players {
		current[player.ID] = player
	}
	for _, team := range loaded.Teams {
		for _, snapshot := range team.Players {
			original := current[snapshot.PlayerID]
			if snapshot.Name != original.Name || snapshot.Attributes != original.Attributes || snapshot.Overall != original.Overall {
				t.Errorf("snapshot does not match generation-time player: %+v", snapshot)
			}
		}
	}
}

func TestPostgresDraftRollsBackForcedMembershipFailure(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	createStoredDraftPlayers(t, database, 4)
	if _, err := database.ExecContext(ctx, `CREATE FUNCTION reject_team_membership() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'forced membership failure'; END;
	$$`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = database.ExecContext(context.Background(), `DROP FUNCTION IF EXISTS reject_team_membership() CASCADE`)
	})
	if _, err := database.ExecContext(ctx, `CREATE TRIGGER reject_team_membership_trigger
		BEFORE INSERT ON team_players FOR EACH ROW EXECUTE FUNCTION reject_team_membership()`); err != nil {
		t.Fatal(err)
	}
	count := 2
	if _, err := database.CreateDraft(ctx, &count); err == nil {
		t.Fatal("CreateDraft unexpectedly succeeded despite forced membership failure")
	}
	for _, table := range []string{"draft_results", "teams", "draft_players", "team_players"} {
		if got := countTestRows(t, database, table); got != 0 {
			t.Errorf("%s contains %d partial rows", table, got)
		}
	}
}

func TestPostgresConcurrentDraftsHaveCompleteConsistentMembership(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	createStoredDraftPlayers(t, database, 9)
	const generations = 3
	results := make([]domain.DraftResult, generations)
	errorsByIndex := make([]error, generations)
	var wait sync.WaitGroup
	for index := 0; index < generations; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			count := 3
			results[index], errorsByIndex[index] = database.CreateDraft(ctx, &count)
		}()
	}
	wait.Wait()
	for index, err := range errorsByIndex {
		if err != nil {
			t.Fatalf("concurrent CreateDraft %d: %v", index, err)
		}
		assertCompleteDraft(t, results[index], 9, 3)
	}
	if got := countTestRows(t, database, "draft_players"); got != generations*9 {
		t.Errorf("snapshot rows = %d, want %d", got, generations*9)
	}
}

func TestPostgresHistoryNewestFirstAndSnapshotsIsolatedFromEdits(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	players := createStoredDraftPlayers(t, database, 4)
	count := 2
	first, err := database.CreateDraft(ctx, &count)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	second, err := database.CreateDraft(ctx, &count)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID || !second.CreatedAt.After(first.CreatedAt) {
		t.Errorf("draft identity/timestamps not independent: %s %s / %s %s", first.ID, first.CreatedAt, second.ID, second.CreatedAt)
	}

	edited := storeTestInput("Edited current player")
	edited.Attributes.Speed = 10
	if _, err := database.UpdatePlayer(ctx, players[0].ID, edited); err != nil {
		t.Fatal(err)
	}
	loadedFirst, err := database.GetDraft(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loadedFirst, first) {
		t.Error("player edit mutated saved draft detail")
	}

	history, err := database.ListDrafts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].ID != second.ID || history[1].ID != first.ID {
		t.Fatalf("history order = %+v", history)
	}
	for _, entry := range history {
		for _, team := range entry.Teams {
			total := 0.0
			for _, player := range team.Players {
				if player.Name == "Edited current player" {
					t.Error("history leaked current-player edit")
				}
				total = math.Round((total+player.Overall)*10) / 10
			}
			if team.TotalStrength != total {
				t.Errorf("history total = %v, want %v", team.TotalStrength, total)
			}
		}
	}
}
