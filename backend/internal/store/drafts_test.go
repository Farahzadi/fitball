package store

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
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
		input.Attributes.Strength = index%10 + 1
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
		if size := len(team.Players); size != playerCount/teamCount && size != playerCount/teamCount+1 {
			t.Errorf("team %d size = %d", team.Number, size)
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

func previewAssignment(t *testing.T, players []domain.Player, teamCount int, seed uint64) (domain.DraftPreview, []domain.AssignmentTeam) {
	t.Helper()
	preview, err := domain.GenerateDraft(players, teamCount, rand.New(rand.NewPCG(seed, seed+1)))
	if err != nil {
		t.Fatal(err)
	}
	teams := make([]domain.AssignmentTeam, len(preview.Teams))
	for index, team := range preview.Teams {
		teams[index] = domain.AssignmentTeam{Number: team.Number}
		for _, player := range team.Players {
			teams[index].Players = append(teams[index].Players, domain.AssignmentPlayer{
				PlayerID: player.PlayerID, Seed: *player.Seed, Attributes: player.Attributes,
			})
		}
	}
	if err := domain.ValidateAssignment(teamCount, teams); err != nil {
		t.Fatalf("generated assignment invalid: %v", err)
	}
	return preview, teams
}

func assertNoDraftRows(t *testing.T, database *Postgres) {
	t.Helper()
	for _, table := range []string{"draft_results", "teams", "draft_players", "team_players"} {
		if got := countTestRows(t, database, table); got != 0 {
			t.Errorf("%s contains %d rows", table, got)
		}
	}
}

func TestPostgresPlayersByIDs(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	players := createStoredDraftPlayers(t, database, 4)
	got, err := database.PlayersByIDs(ctx, []string{players[2].ID, players[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != players[2].ID || got[1].ID != players[0].ID {
		t.Errorf("players = %+v", got)
	}
	unknownID := "ffffffff-0000-4000-8000-000000000000"
	_, err = database.PlayersByIDs(ctx, []string{players[0].ID, unknownID})
	var unknown *domain.UnknownPlayersError
	if !errors.As(err, &unknown) || len(unknown.PlayerIDs) != 1 || unknown.PlayerIDs[0] != unknownID {
		t.Errorf("error = %v", err)
	}
}

func TestPostgresSaveDraftRoundTripWithSelectedPlayers(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	pool := createStoredDraftPlayers(t, database, 12)
	selected := pool[:9]
	preview, teams := previewAssignment(t, selected, 3, 1)
	before := time.Now().Add(-time.Second)
	saved, err := database.SaveDraft(ctx, 3, teams)
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	assertCompleteDraft(t, saved, 9, 3)
	if saved.CreatedAt.Before(before) {
		t.Errorf("createdAt %v is not the save time", saved.CreatedAt)
	}
	for _, tableAndCount := range []struct {
		table string
		count int
	}{{"draft_results", 1}, {"draft_players", 9}, {"teams", 3}, {"team_players", 9}} {
		if got := countTestRows(t, database, tableAndCount.table); got != tableAndCount.count {
			t.Errorf("%s count = %d, want %d", tableAndCount.table, got, tableAndCount.count)
		}
	}
	// Exactly the previewed teams, players, seeds and snapshot values.
	for index, team := range saved.Teams {
		want := preview.Teams[index]
		if team.Number != want.Number || team.TotalStrength != want.TotalStrength || len(team.Players) != len(want.Players) {
			t.Fatalf("team %d differs from preview: %+v vs %+v", index, team, want)
		}
		for playerIndex, player := range team.Players {
			expected := want.Players[playerIndex]
			if player.PlayerID != expected.PlayerID || *player.Seed != *expected.Seed || player.Name != expected.Name ||
				player.Attributes != expected.Attributes || player.Overall != expected.Overall {
				t.Errorf("player differs from preview: %+v vs %+v", player, expected)
			}
		}
	}
	loaded, err := database.GetDraft(ctx, saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded, saved) {
		t.Errorf("loaded draft differs:\n%+v\n%+v", loaded, saved)
	}
	history, err := database.ListDrafts(ctx)
	if err != nil || len(history) != 1 || *history[0].Teams[0].Players[0].Seed != 1 {
		t.Fatalf("history = %+v, err = %v", history, err)
	}
}

func TestPostgresSaveDraftRejectsStalePreview(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	players := createStoredDraftPlayers(t, database, 4)
	_, teams := previewAssignment(t, players, 2, 2)
	edited := storeTestInput(players[1].Name)
	edited.Attributes.Speed = 10
	if _, err := database.UpdatePlayer(ctx, players[1].ID, edited); err != nil {
		t.Fatal(err)
	}
	_, err := database.SaveDraft(ctx, 2, teams)
	var stale *domain.StalePreviewError
	if !errors.As(err, &stale) || len(stale.PlayerIDs) != 1 || stale.PlayerIDs[0] != players[1].ID {
		t.Fatalf("error = %v, want stale %s", err, players[1].ID)
	}
	assertNoDraftRows(t, database)
}

func TestPostgresSaveDraftAcceptsRenameAndUsesCurrentName(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	players := createStoredDraftPlayers(t, database, 4)
	_, teams := previewAssignment(t, players, 2, 3)
	renamed := domain.PlayerInput{Name: "Renamed", Attributes: players[0].Attributes}
	if _, err := database.UpdatePlayer(ctx, players[0].ID, renamed); err != nil {
		t.Fatal(err)
	}
	saved, err := database.SaveDraft(ctx, 2, teams)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, team := range saved.Teams {
		for _, player := range team.Players {
			found = found || (player.PlayerID == players[0].ID && player.Name == "Renamed")
		}
	}
	if !found {
		t.Error("snapshot does not use the current name")
	}
}

func TestPostgresSaveDraftRejectsUnknownPlayer(t *testing.T) {
	database := openPlayerTestStore(t)
	players := createStoredDraftPlayers(t, database, 4)
	_, teams := previewAssignment(t, players, 2, 4)
	teams[0].Players[0].PlayerID = "ffffffff-0000-4000-8000-000000000000"
	_, err := database.SaveDraft(context.Background(), 2, teams)
	var unknown *domain.UnknownPlayersError
	if !errors.As(err, &unknown) {
		t.Fatalf("error = %v", err)
	}
	assertNoDraftRows(t, database)
}

func TestPostgresDraftRollsBackForcedMembershipFailure(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	players := createStoredDraftPlayers(t, database, 4)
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
	_, teams := previewAssignment(t, players, 2, 5)
	if _, err := database.SaveDraft(ctx, 2, teams); err == nil {
		t.Fatal("SaveDraft unexpectedly succeeded despite forced membership failure")
	}
	assertNoDraftRows(t, database)
}

func TestPostgresConcurrentSavesHaveCompleteConsistentMembership(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	players := createStoredDraftPlayers(t, database, 9)
	const saves = 3
	results := make([]domain.DraftResult, saves)
	errorsByIndex := make([]error, saves)
	var wait sync.WaitGroup
	for index := 0; index < saves; index++ {
		_, teams := previewAssignment(t, players, 3, uint64(10+index))
		wait.Add(1)
		go func() {
			defer wait.Done()
			results[index], errorsByIndex[index] = database.SaveDraft(ctx, 3, teams)
		}()
	}
	wait.Wait()
	for index, err := range errorsByIndex {
		if err != nil {
			t.Fatalf("concurrent SaveDraft %d: %v", index, err)
		}
		assertCompleteDraft(t, results[index], 9, 3)
	}
	if got := countTestRows(t, database, "draft_players"); got != saves*9 {
		t.Errorf("snapshot rows = %d, want %d", got, saves*9)
	}
}

func TestPostgresHistoryNewestFirstAndSnapshotsIsolatedFromEdits(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	players := createStoredDraftPlayers(t, database, 4)
	_, teams := previewAssignment(t, players, 2, 6)
	first, err := database.SaveDraft(ctx, 2, teams)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	second, err := database.SaveDraft(ctx, 2, teams)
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

func TestPostgresLegacyDraftHasNullSeed(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	players := createStoredDraftPlayers(t, database, 2)
	var draftID, teamID string
	if err := database.QueryRowContext(ctx, `INSERT INTO draft_results (team_count) VALUES (2) RETURNING id`).Scan(&draftID); err != nil {
		t.Fatal(err)
	}
	for index, player := range players {
		if err := database.QueryRowContext(ctx, `INSERT INTO teams (id, draft_result_id, number) VALUES (gen_random_uuid(), $1, $2) RETURNING id`, draftID, index+1).Scan(&teamID); err != nil {
			t.Fatal(err)
		}
		var snapshotID string
		attributes := player.Attributes
		if err := database.QueryRowContext(ctx, `INSERT INTO draft_players (id, draft_result_id, player_id, name, strength, speed, stamina, dribble,
			shooting, passing, intelligence, defence, goalkeeper) VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id`,
			draftID, player.ID, player.Name, attributes.Strength, attributes.Speed, attributes.Stamina, attributes.Dribble,
			attributes.Shooting, attributes.Passing, attributes.Intelligence, attributes.Defence, attributes.Goalkeeper).Scan(&snapshotID); err != nil {
			t.Fatal(err)
		}
		if _, err := database.ExecContext(ctx, `INSERT INTO team_players (draft_result_id, team_id, draft_player_id) VALUES ($1, $2, $3)`, draftID, teamID, snapshotID); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := database.GetDraft(ctx, draftID)
	if err != nil {
		t.Fatal(err)
	}
	for _, team := range loaded.Teams {
		for _, player := range team.Players {
			if player.Seed != nil {
				t.Errorf("legacy seed = %v, want nil", *player.Seed)
			}
		}
	}
}
