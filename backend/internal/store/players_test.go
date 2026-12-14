package store

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"fitball/internal/domain"
)

const defaultTestDatabaseURL = "postgres://postgres:postgres@localhost:5432/fitball_test?sslmode=disable"

func openPlayerTestStore(t *testing.T) *Postgres {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = defaultTestDatabaseURL
	}
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	host := parsed.Hostname()
	if (host != "localhost" && host != "127.0.0.1" && host != "::1") || strings.Trim(parsed.Path, "/") != "fitball_test" {
		t.Fatalf("integration tests require a local fitball_test database, got %q", databaseURL)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	database, err := Open(ctx, databaseURL)
	if err != nil {
		t.Skipf("PostgreSQL test database unavailable: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, table := range []string{"players", "draft_results", "draft_players", "teams", "team_players"} {
		var relation *string
		if err := database.QueryRowContext(ctx, `SELECT to_regclass($1)`, "public."+table).Scan(&relation); err != nil {
			t.Fatalf("check test schema: %v", err)
		}
		if relation == nil {
			t.Skipf("PostgreSQL test schema unavailable: table %s is not migrated", table)
		}
	}
	if _, err := database.ExecContext(ctx, `TRUNCATE team_players, teams, draft_players, draft_results, players CASCADE`); err != nil {
		t.Fatalf("clean test tables (migrations must already be applied): %v", err)
	}
	if _, err := database.ExecContext(ctx, `UPDATE app_settings SET default_team_count = 3 WHERE id = 1`); err != nil {
		t.Fatalf("reset test settings: %v", err)
	}
	return database
}

func storeTestInput(name string) domain.PlayerInput {
	return domain.PlayerInput{
		Name: name,
		Attributes: domain.Attributes{
			Strength: 50, Speed: 60, Stamina: 55, Dribble: 65, Shooting: 70,
			Passing: 60, Intelligence: 75, Defence: 80, Goalkeeper: 20,
		},
	}
}

func canonicalTestUUID(id string) bool {
	if len(id) != 36 {
		return false
	}
	for index, character := range id {
		if index == 8 || index == 13 || index == 18 || index == 23 {
			if character != '-' {
				return false
			}
			continue
		}
		if !((character >= '0' && character <= '9') || (character >= 'a' && character <= 'f')) {
			return false
		}
	}
	return true
}

func TestPostgresCreateAndListPlayers(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()

	created, err := database.CreatePlayer(ctx, storeTestInput("  Alex  "))
	if err != nil {
		t.Fatalf("CreatePlayer: %v", err)
	}
	if !canonicalTestUUID(created.ID) {
		t.Errorf("generated ID = %q, want canonical UUID", created.ID)
	}
	if created.Name != "Alex" {
		t.Errorf("stored name = %q, want trimmed Alex", created.Name)
	}
	if created.Overall != 1510 {
		t.Errorf("generated overall = %d, want 1510", created.Overall)
	}
	if created.Attributes != storeTestInput("Alex").Attributes {
		t.Errorf("attributes = %+v", created.Attributes)
	}

	listed, err := database.ListPlayers(ctx)
	if err != nil {
		t.Fatalf("ListPlayers: %v", err)
	}
	if len(listed) != 1 || listed[0] != created {
		t.Errorf("round trip = %+v, created = %+v", listed, created)
	}
}

func TestPostgresPlayersAllowDuplicateNamesAndListByID(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	created := make([]domain.Player, 0, 3)
	for _, name := range []string{"Same", "Other", "Same"} {
		player, err := database.CreatePlayer(ctx, storeTestInput(name))
		if err != nil {
			t.Fatalf("CreatePlayer(%q): %v", name, err)
		}
		created = append(created, player)
	}
	if created[0].ID == created[2].ID {
		t.Fatal("duplicate names merged into one identity")
	}

	players, err := database.ListPlayers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(players) != 3 {
		t.Fatalf("got %d players, want 3", len(players))
	}
	wantOrder := []string{created[0].ID, created[1].ID, created[2].ID}
	sort.Strings(wantOrder)
	for index, player := range players {
		if player.ID != wantOrder[index] {
			t.Errorf("player[%d].ID = %s, want %s (full list %+v)", index, player.ID, wantOrder[index], players)
		}
	}
}

func TestPostgresPlayerConstraintsRejectInvalidRows(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	valid, err := database.CreatePlayer(ctx, storeTestInput("Kept"))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		mutate func(*domain.PlayerInput)
	}{
		{name: "blank name", mutate: func(input *domain.PlayerInput) { input.Name = "  " }},
		{name: "zero attribute", mutate: func(input *domain.PlayerInput) { input.Attributes.Speed = 0 }},
		{name: "attribute above range", mutate: func(input *domain.PlayerInput) { input.Attributes.Defence = 101 }},
		{name: "negative attribute", mutate: func(input *domain.PlayerInput) { input.Attributes.Goalkeeper = -1 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := storeTestInput("Invalid")
			test.mutate(&input)
			if _, err := database.CreatePlayer(ctx, input); err == nil {
				t.Fatal("CreatePlayer unexpectedly accepted constraint violation")
			}
		})
	}

	players, err := database.ListPlayers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(players) != 1 || players[0] != valid {
		t.Errorf("invalid writes changed pool: %+v", players)
	}
}

func TestPostgresUpdatePlayerFullyReplacesOnlySelectedPlayer(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	first, err := database.CreatePlayer(ctx, storeTestInput("Same"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := database.CreatePlayer(ctx, storeTestInput("Same"))
	if err != nil {
		t.Fatal(err)
	}
	input := storeTestInput("  Updated  ")
	input.Attributes = domain.Attributes{
		Strength: 1, Speed: 2, Stamina: 3, Dribble: 4, Shooting: 5,
		Passing: 6, Intelligence: 7, Defence: 8, Goalkeeper: 9,
	}
	updated, err := database.UpdatePlayer(ctx, second.ID, input)
	if err != nil {
		t.Fatalf("UpdatePlayer: %v", err)
	}
	if updated.ID != second.ID || updated.Name != "Updated" || updated.Attributes != input.Attributes || updated.Overall != 129 {
		t.Errorf("updated player = %+v, want full replacement and overall 129", updated)
	}

	players, err := database.ListPlayers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]domain.Player, len(players))
	for _, player := range players {
		byID[player.ID] = player
	}
	if byID[first.ID] != first {
		t.Errorf("same-name sibling changed: got %+v, want %+v", byID[first.ID], first)
	}
	if byID[second.ID] != updated {
		t.Errorf("persisted update = %+v, returned %+v", byID[second.ID], updated)
	}
}

func TestPostgresUpdatePlayerNotFoundAndInvalidLeavePoolUnchanged(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	original, err := database.CreatePlayer(ctx, storeTestInput("Original"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.UpdatePlayer(ctx, "00000000-0000-0000-0000-000000000000", storeTestInput("Missing")); !errors.Is(err, ErrPlayerNotFound) {
		t.Fatalf("not-found error = %v, want ErrPlayerNotFound", err)
	}
	invalid := storeTestInput("Invalid")
	invalid.Attributes.Speed = 101
	if _, err := database.UpdatePlayer(ctx, original.ID, invalid); err == nil {
		t.Fatal("constraint-violating update unexpectedly succeeded")
	}
	players, err := database.ListPlayers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(players) != 1 || players[0] != original {
		t.Errorf("failed updates changed pool: %+v", players)
	}
}

func TestPostgresUpdatePlayerDoesNotWriteHistory(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	player, err := database.CreatePlayer(ctx, storeTestInput("Current"))
	if err != nil {
		t.Fatal(err)
	}
	const (
		draftID    = "11111111-1111-4111-8111-111111111111"
		snapshotID = "22222222-2222-4222-8222-222222222222"
		teamID     = "33333333-3333-4333-8333-333333333333"
	)
	if _, err := database.ExecContext(ctx, `INSERT INTO draft_results (id, team_count) VALUES ($1, 2)`, draftID); err != nil {
		t.Fatal(err)
	}
	attributes := player.Attributes
	if _, err := database.ExecContext(ctx, `INSERT INTO draft_players (
		id, draft_result_id, player_id, name, strength, speed, stamina, dribble,
		shooting, passing, intelligence, defence, goalkeeper, overall
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		snapshotID, draftID, player.ID, player.Name, attributes.Strength, attributes.Speed,
		attributes.Stamina, attributes.Dribble, attributes.Shooting, attributes.Passing,
		attributes.Intelligence, attributes.Defence, attributes.Goalkeeper, player.Overall,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `INSERT INTO teams (id, draft_result_id, number) VALUES ($1, $2, 1)`, teamID, draftID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `INSERT INTO team_players (draft_result_id, team_id, draft_player_id) VALUES ($1, $2, $3)`, draftID, teamID, snapshotID); err != nil {
		t.Fatal(err)
	}

	updatedInput := storeTestInput("Edited")
	updatedInput.Attributes.Speed = 100
	if _, err := database.UpdatePlayer(ctx, player.ID, updatedInput); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"draft_results", "draft_players", "teams", "team_players"} {
		if got := countTestRows(t, database, table); got != 1 {
			t.Errorf("%s row count = %d, want unchanged single row", table, got)
		}
	}
	var snapshotName string
	var snapshotOverall int
	if err := database.QueryRowContext(ctx, `SELECT name, overall FROM draft_players WHERE id = $1`, snapshotID).Scan(&snapshotName, &snapshotOverall); err != nil {
		t.Fatal(err)
	}
	if snapshotName != "Current" || snapshotOverall != 1510 {
		t.Errorf("history mutated to name %q overall %d", snapshotName, snapshotOverall)
	}
}

func countTestRows(t *testing.T, database *Postgres, table string) int {
	t.Helper()
	allowed := map[string]bool{
		"players": true, "draft_results": true, "draft_players": true,
		"teams": true, "team_players": true,
	}
	if !allowed[table] {
		t.Fatalf("unexpected test table %q", table)
	}
	var count int
	if err := database.QueryRowContext(context.Background(), fmt.Sprintf("SELECT count(*) FROM %s", table)).Scan(&count); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return count
}
