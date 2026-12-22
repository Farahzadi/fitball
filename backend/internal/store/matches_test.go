package store

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"fitball/internal/domain"
)

// savedMatchDraft saves a 3-team draft of 9 players and returns it with the pool.
func savedMatchDraft(t *testing.T, database *Postgres) (domain.DraftResult, []domain.Player) {
	t.Helper()
	pool := createStoredDraftPlayers(t, database, 9)
	_, teams := previewAssignment(t, pool, 3, 3)
	draft, err := database.SaveDraft(context.Background(), 3, teams)
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	return draft, pool
}

func side(team domain.Team, score int, scorers ...domain.ScorerInput) domain.MatchSideInput {
	return domain.MatchSideInput{TeamID: team.ID, Score: score, Scorers: scorers}
}

func input(a, b domain.MatchSideInput) domain.MatchInput {
	return domain.MatchInput{Sides: []domain.MatchSideInput{a, b}}
}

func mustCreate(t *testing.T, database *Postgres, draftID string, in domain.MatchInput) {
	t.Helper()
	if err := database.CreateMatch(context.Background(), draftID, in); err != nil {
		t.Fatalf("CreateMatch: %v", err)
	}
}

func mustList(t *testing.T, database *Postgres, draftID string) []domain.Match {
	t.Helper()
	matches, err := database.ListMatches(context.Background(), draftID)
	if err != nil {
		t.Fatalf("ListMatches: %v", err)
	}
	return matches
}

func TestPostgresMatchNumberingFollowsSeqAndDeleteRenumbers(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	draft, _ := savedMatchDraft(t, database)
	t1, t2, t3 := draft.Teams[0], draft.Teams[1], draft.Teams[2]

	if matches := mustList(t, database, draft.ID); matches == nil || len(matches) != 0 {
		t.Fatalf("empty draft matches = %#v, want empty non-nil slice", matches)
	}
	mustCreate(t, database, draft.ID, input(side(t1, 3), side(t2, 1)))
	mustCreate(t, database, draft.ID, input(side(t2, 2), side(t3, 2)))
	mustCreate(t, database, draft.ID, input(side(t3, 0), side(t1, 4)))

	matches := mustList(t, database, draft.ID)
	session := domain.SummarizeMatches(draft, matches)
	if len(matches) != 3 || session.Matches[0].Sides[0].Score != 3 || session.Matches[2].Number != 3 || session.Matches[1].Outcome != domain.OutcomeDraw {
		t.Fatalf("session = %+v", session.Matches)
	}
	// Editing the first match must not move it.
	if err := database.ReplaceMatch(ctx, draft.ID, matches[0].ID, input(side(t1, 5), side(t2, 0))); err != nil {
		t.Fatal(err)
	}
	if after := mustList(t, database, draft.ID); after[0].ID != matches[0].ID || after[0].Sides[0].Score != 5 {
		t.Fatalf("edited match moved or unchanged: %+v", after)
	}

	if err := database.DeleteMatch(ctx, draft.ID, matches[0].ID); err != nil {
		t.Fatal(err)
	}
	after := domain.SummarizeMatches(draft, mustList(t, database, draft.ID))
	if len(after.Matches) != 2 || after.Matches[0].ID != matches[1].ID || after.Matches[0].Number != 1 || after.Matches[1].Number != 2 {
		t.Fatalf("after delete: %+v", after.Matches)
	}
}

func TestPostgresReplaceMatchKeepsLoggedAtAndAdvancesUpdatedAt(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	draft, _ := savedMatchDraft(t, database)
	mustCreate(t, database, draft.ID, input(side(draft.Teams[0], 1), side(draft.Teams[1], 0)))
	original := mustList(t, database, draft.ID)[0]

	var updatedBefore, updatedAfter time.Time
	row := func(dest *time.Time) {
		if err := database.QueryRowContext(ctx, `SELECT updated_at FROM matches WHERE id = $1`, original.ID).Scan(dest); err != nil {
			t.Fatal(err)
		}
	}
	row(&updatedBefore)
	if err := database.ReplaceMatch(ctx, draft.ID, original.ID, input(side(draft.Teams[2], 2), side(draft.Teams[1], 2))); err != nil {
		t.Fatal(err)
	}
	row(&updatedAfter)
	replaced := mustList(t, database, draft.ID)[0]
	if !replaced.LoggedAt.Equal(original.LoggedAt) || replaced.Sides[0].TeamID != draft.Teams[2].ID || replaced.Sides[0].Score != 2 {
		t.Fatalf("replaced = %+v, original = %+v", replaced, original)
	}
	if !updatedAfter.After(updatedBefore) {
		t.Errorf("updated_at did not advance: %v -> %v", updatedBefore, updatedAfter)
	}
}

func TestPostgresMatchWritesRejectOtherDrafts(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	draft, _ := savedMatchDraft(t, database)
	mustCreate(t, database, draft.ID, input(side(draft.Teams[0], 1), side(draft.Teams[1], 0)))
	matchID := mustList(t, database, draft.ID)[0].ID

	other := "00000000-0000-4000-8000-000000000000"
	if _, err := database.ListMatches(ctx, other); !errors.Is(err, ErrDraftNotFound) {
		t.Errorf("ListMatches unknown draft err = %v", err)
	}
	if err := database.CreateMatch(ctx, other, input(side(draft.Teams[0], 1), side(draft.Teams[1], 0))); !errors.Is(err, ErrDraftNotFound) {
		t.Errorf("CreateMatch unknown draft err = %v", err)
	}
	pool := createStoredDraftPlayers(t, database, 6)
	_, teams := previewAssignment(t, pool, 2, 5)
	second, err := database.SaveDraft(ctx, 2, teams)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.ReplaceMatch(ctx, second.ID, matchID, input(side(second.Teams[0], 1), side(second.Teams[1], 0))); !errors.Is(err, ErrMatchNotFound) {
		t.Errorf("ReplaceMatch via other draft err = %v", err)
	}
	if err := database.DeleteMatch(ctx, second.ID, matchID); !errors.Is(err, ErrMatchNotFound) {
		t.Errorf("DeleteMatch via other draft err = %v", err)
	}
	if err := database.DeleteMatch(ctx, draft.ID, other); !errors.Is(err, ErrMatchNotFound) {
		t.Errorf("DeleteMatch unknown match err = %v", err)
	}
	// A team from another draft is rejected by the composite FK.
	if err := database.CreateMatch(ctx, draft.ID, input(side(draft.Teams[0], 1), side(second.Teams[0], 0))); err == nil {
		t.Error("expected the foreign key to reject a team from another draft")
	}
	if len(mustList(t, database, draft.ID)) != 1 {
		t.Error("failed writes must leave existing matches untouched")
	}
}

func TestPostgresFailedReplaceLeavesOldMatchIntact(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	draft, _ := savedMatchDraft(t, database)
	scorer := draft.Teams[0].Players[0].PlayerID
	mustCreate(t, database, draft.ID, input(
		side(draft.Teams[0], 2, domain.ScorerInput{PlayerID: scorer, Goals: 2}), side(draft.Teams[1], 0)))
	before := mustList(t, database, draft.ID)

	err := database.ReplaceMatch(ctx, draft.ID, before[0].ID, input(
		side(draft.Teams[1], 9), side(draft.Teams[2], 9, domain.ScorerInput{PlayerID: "ffffffff-ffff-4fff-8fff-ffffffffffff", Goals: 1})))
	if err == nil {
		t.Fatal("expected the unknown scorer to fail the replace")
	}
	if after := mustList(t, database, draft.ID); !reflect.DeepEqual(after, before) {
		t.Fatalf("match changed after failed replace:\nbefore %+v\nafter  %+v", before, after)
	}
}

func TestPostgresDeleteDraftCascadesToMatches(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	draft, _ := savedMatchDraft(t, database)
	scorer := draft.Teams[0].Players[0].PlayerID
	mustCreate(t, database, draft.ID, input(side(draft.Teams[0], 1, domain.ScorerInput{PlayerID: scorer, Goals: 1}), side(draft.Teams[1], 0)))
	if _, err := database.ExecContext(ctx, `DELETE FROM draft_results WHERE id = $1`, draft.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"matches", "match_goals"} {
		if got := countTestRows(t, database, table); got != 0 {
			t.Errorf("%s has %d rows after deleting the draft", table, got)
		}
	}
}

func TestPostgresRejectsInvalidRawMatchRows(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	draft, _ := savedMatchDraft(t, database)
	mustCreate(t, database, draft.ID, input(side(draft.Teams[0], 1), side(draft.Teams[1], 0)))
	pool := createStoredDraftPlayers(t, database, 4)
	_, teams := previewAssignment(t, pool, 2, 9)
	other, err := database.SaveDraft(ctx, 2, teams)
	if err != nil {
		t.Fatal(err)
	}
	a, b := draft.Teams[0].ID, draft.Teams[1].ID

	insert := `INSERT INTO matches (draft_result_id, team_a_id, team_a_score, team_b_id, team_b_score) VALUES ($1, $2, $3, $4, $5)`
	for name, args := range map[string][]any{
		"team from another draft": {draft.ID, a, 1, other.Teams[0].ID, 0},
		"same team twice":         {draft.ID, a, 1, a, 0},
		"score 100":               {draft.ID, a, 100, b, 0},
		"negative score":          {draft.ID, a, 0, b, -1},
	} {
		if _, err := database.ExecContext(ctx, insert, args...); err == nil {
			t.Errorf("%s: insert was accepted", name)
		}
	}

	matchID := mustList(t, database, draft.ID)[0].ID
	otherPlayerRow := ""
	if err := database.QueryRowContext(ctx, `SELECT id FROM draft_players WHERE draft_result_id = $1 LIMIT 1`, other.ID).Scan(&otherPlayerRow); err != nil {
		t.Fatal(err)
	}
	ownPlayerRow := ""
	if err := database.QueryRowContext(ctx, `SELECT id FROM draft_players WHERE draft_result_id = $1 LIMIT 1`, draft.ID).Scan(&ownPlayerRow); err != nil {
		t.Fatal(err)
	}
	goal := `INSERT INTO match_goals (match_id, draft_result_id, side, draft_player_id, goals) VALUES ($1, $2, $3, $4, $5)`
	for name, args := range map[string][]any{
		"player from another draft": {matchID, draft.ID, 1, otherPlayerRow, 1},
		"side 3":                    {matchID, draft.ID, 3, ownPlayerRow, 1},
		"zero goals":                {matchID, draft.ID, 1, ownPlayerRow, 0},
	} {
		if _, err := database.ExecContext(ctx, goal, args...); err == nil {
			t.Errorf("%s: insert was accepted", name)
		}
	}
	if _, err := database.ExecContext(ctx, goal, matchID, draft.ID, 1, ownPlayerRow, 1); err != nil {
		t.Fatalf("valid goal rejected: %v", err)
	}
	if _, err := database.ExecContext(ctx, goal, matchID, draft.ID, 2, ownPlayerRow, 1); err == nil {
		t.Error("the same player on both sides was accepted")
	}
}

func TestPostgresConcurrentCreateMatchKeepsBoth(t *testing.T) {
	database := openPlayerTestStore(t)
	draft, _ := savedMatchDraft(t, database)
	var group sync.WaitGroup
	for index := 0; index < 8; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if err := database.CreateMatch(context.Background(), draft.ID, input(side(draft.Teams[0], 1), side(draft.Teams[1], 0))); err != nil {
				t.Errorf("CreateMatch: %v", err)
			}
		}()
	}
	group.Wait()
	if got := len(mustList(t, database, draft.ID)); got != 8 {
		t.Fatalf("matches = %d, want 8", got)
	}
}

func TestPostgresScorersUseSnapshotNamesAndTeams(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	draft, pool := savedMatchDraft(t, database)
	own := draft.Teams[0].Players[0]
	foreign := draft.Teams[2].Players[0]
	mustCreate(t, database, draft.ID, input(
		side(draft.Teams[0], 4, domain.ScorerInput{PlayerID: own.PlayerID, Goals: 1}, domain.ScorerInput{PlayerID: foreign.PlayerID, Goals: 3}),
		side(draft.Teams[1], 1)))

	// Rename the pool player after the draft: the snapshot name stays (FR-021).
	var renamed domain.Player
	for _, player := range pool {
		if player.ID == own.PlayerID {
			renamed = player
		}
	}
	if _, err := database.UpdatePlayer(ctx, renamed.ID, domain.PlayerInput{Name: "Renamed", Attributes: renamed.Attributes}); err != nil {
		t.Fatalf("UpdatePlayer: %v", err)
	}

	scorers := mustList(t, database, draft.ID)[0].Sides[0].Scorers
	if len(scorers) != 2 || scorers[0].PlayerID != foreign.PlayerID || scorers[0].Goals != 3 || scorers[0].DraftedTeamNumber != draft.Teams[2].Number {
		t.Fatalf("scorers = %+v", scorers)
	}
	if scorers[1].Name != own.Name || scorers[1].DraftedTeamNumber != draft.Teams[0].Number {
		t.Fatalf("scorer %+v, want snapshot name %q", scorers[1], own.Name)
	}
	if other := mustList(t, database, draft.ID)[0].Sides[1].Scorers; other == nil || len(other) != 0 {
		t.Fatalf("side without scorers = %#v, want empty non-nil", other)
	}
}

func TestPostgresReplaceSwapsGoalsAndDeleteCascades(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	draft, _ := savedMatchDraft(t, database)
	first, second := draft.Teams[0].Players[0], draft.Teams[1].Players[0]
	mustCreate(t, database, draft.ID, input(
		side(draft.Teams[0], 2, domain.ScorerInput{PlayerID: first.PlayerID, Goals: 2}), side(draft.Teams[1], 1)))
	matchID := mustList(t, database, draft.ID)[0].ID

	if err := database.ReplaceMatch(ctx, draft.ID, matchID, input(
		side(draft.Teams[0], 2), side(draft.Teams[1], 1, domain.ScorerInput{PlayerID: second.PlayerID, Goals: 1}))); err != nil {
		t.Fatal(err)
	}
	replaced := mustList(t, database, draft.ID)[0]
	if len(replaced.Sides[0].Scorers) != 0 || len(replaced.Sides[1].Scorers) != 1 || replaced.Sides[1].Scorers[0].PlayerID != second.PlayerID {
		t.Fatalf("goals after replace = %+v", replaced.Sides)
	}
	if got := countTestRows(t, database, "match_goals"); got != 1 {
		t.Fatalf("match_goals = %d, want 1", got)
	}
	if err := database.DeleteMatch(ctx, draft.ID, matchID); err != nil {
		t.Fatal(err)
	}
	if got := countTestRows(t, database, "match_goals"); got != 0 {
		t.Fatalf("match_goals = %d after delete, want 0", got)
	}
}

func TestPostgresMatchWritesLeaveDraftUnchanged(t *testing.T) {
	database := openPlayerTestStore(t)
	ctx := context.Background()
	draft, _ := savedMatchDraft(t, database)
	scorer := draft.Teams[0].Players[0].PlayerID
	mustCreate(t, database, draft.ID, input(side(draft.Teams[0], 1, domain.ScorerInput{PlayerID: scorer, Goals: 1}), side(draft.Teams[1], 0)))
	matchID := mustList(t, database, draft.ID)[0].ID
	_ = database.ReplaceMatch(ctx, draft.ID, matchID, input(side(draft.Teams[1], 2), side(draft.Teams[2], 2)))
	_ = database.DeleteMatch(ctx, draft.ID, matchID)
	after, err := database.GetDraft(ctx, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(after, draft) {
		t.Fatal("draft snapshot changed after match writes")
	}
}
