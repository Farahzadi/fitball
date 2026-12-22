package domain

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
)

// matchDraft builds a draft with teamCount teams (IDs t1..), each holding two
// players (IDs p<team><n>, names Name<team><n>).
func matchDraft(teamCount int) DraftResult {
	draft := DraftResult{ID: "draft-1", TeamCount: teamCount}
	for number := 1; number <= teamCount; number++ {
		team := Team{ID: fmt.Sprintf("t%d", number), Number: number}
		for index := 1; index <= 2; index++ {
			team.Players = append(team.Players, SnapshotPlayer{
				PlayerID: fmt.Sprintf("p%d%d", number, index),
				Name:     fmt.Sprintf("Name%d%d", number, index),
			})
		}
		draft.Teams = append(draft.Teams, team)
	}
	return draft
}

func sideInput(team string, score int, scorers ...ScorerInput) MatchSideInput {
	return MatchSideInput{TeamID: team, Score: score, Scorers: scorers}
}

func matchInput(a, b MatchSideInput) MatchInput { return MatchInput{Sides: []MatchSideInput{a, b}} }

// loggedMatch builds a stored match as the store returns it.
func loggedMatch(a string, scoreA int, b string, scoreB int, scorers ...[]MatchScorer) Match {
	match := Match{Sides: [2]MatchSide{{TeamID: a, Score: scoreA}, {TeamID: b, Score: scoreB}}}
	for index, list := range scorers {
		match.Sides[index].Scorers = list
	}
	return match
}

func TestValidateMatch(t *testing.T) {
	draft := matchDraft(3)
	tests := []struct {
		name  string
		input MatchInput
		want  []FieldError
	}{
		{"valid", matchInput(sideInput("t1", 3), sideInput("t2", 1)), []FieldError{}},
		{"no sides", MatchInput{}, []FieldError{{"sides", "A match needs exactly two teams."}}},
		{"one side", MatchInput{Sides: []MatchSideInput{sideInput("t1", 1)}}, []FieldError{{"sides", "A match needs exactly two teams."}}},
		{"three sides", MatchInput{Sides: []MatchSideInput{sideInput("t1", 1), sideInput("t2", 1), sideInput("t3", 1)}}, []FieldError{{"sides", "A match needs exactly two teams."}}},
		{"unknown team", matchInput(sideInput("t1", 1), sideInput("other", 1)), []FieldError{{"sides[1].teamId", "Team is not part of this draft."}}},
		{"same team", matchInput(sideInput("t1", 1), sideInput("t1", 1)), []FieldError{{"sides[1].teamId", "A match needs two different teams."}}},
		{"negative score", matchInput(sideInput("t1", -1), sideInput("t2", 0)), []FieldError{{"sides[0].score", "Score must be a whole number from 0 to 99."}}},
		{"score 100", matchInput(sideInput("t1", 0), sideInput("t2", 100)), []FieldError{{"sides[1].score", "Score must be a whole number from 0 to 99."}}},
		{"boundaries", matchInput(sideInput("t1", 0), sideInput("t2", 99)), []FieldError{}},
		{"several failures", matchInput(sideInput("x", -1), sideInput("t2", 100)), []FieldError{
			{"sides[0].teamId", "Team is not part of this draft."},
			{"sides[0].score", "Score must be a whole number from 0 to 99."},
			{"sides[1].score", "Score must be a whole number from 0 to 99."},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ValidateMatch(draft, test.input); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("ValidateMatch() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestValidateMatchScorers(t *testing.T) {
	draft := matchDraft(3)
	scorer := func(id string, goals int) ScorerInput { return ScorerInput{PlayerID: id, Goals: goals} }
	tests := []struct {
		name  string
		input MatchInput
		want  []FieldError
	}{
		{"valid, including another team's player", matchInput(
			sideInput("t1", 3, scorer("p11", 2), scorer("p31", 1)), sideInput("t2", 1, scorer("p21", 1))), []FieldError{}},
		{"unknown player", matchInput(sideInput("t1", 2, scorer("zz", 1)), sideInput("t2", 0)),
			[]FieldError{{"sides[0].scorers[0].playerId", "Player is not part of this draft."}}},
		{"goals 0 and 100", matchInput(sideInput("t1", 99, scorer("p11", 0), scorer("p12", 100)), sideInput("t2", 0)), []FieldError{
			{"sides[0].scorers[0].goals", "Goals must be a whole number from 1 to 99."},
			{"sides[0].scorers[1].goals", "Goals must be a whole number from 1 to 99."},
		}},
		{"duplicate on one side", matchInput(sideInput("t1", 5, scorer("p11", 1), scorer("p11", 1)), sideInput("t2", 0)),
			[]FieldError{{"sides[0].scorers[1].playerId", "Player is already listed for this team."}}},
		{"same player on both sides", matchInput(sideInput("t1", 2, scorer("p11", 1)), sideInput("t2", 2, scorer("p12", 1), scorer("p11", 1))),
			[]FieldError{{"sides[1].scorers[1].playerId", "A player can only score for one side in a match."}}},
		{"sum above score", matchInput(sideInput("t1", 3, scorer("p11", 2), scorer("p12", 2)), sideInput("t2", 0)),
			[]FieldError{{"sides[0].scorers", "Assigned goals cannot exceed the team's score."}}},
		{"sum equals score", matchInput(sideInput("t1", 4, scorer("p11", 2), scorer("p12", 2)), sideInput("t2", 0)), []FieldError{}},
		{"lowered score below assigned goals", matchInput(sideInput("t1", 1, scorer("p11", 2)), sideInput("t2", 0)),
			[]FieldError{{"sides[0].scorers", "Assigned goals cannot exceed the team's score."}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ValidateMatch(draft, test.input); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("ValidateMatch() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestSummarizeMatchesDerivesMatchFields(t *testing.T) {
	draft := matchDraft(3)
	session := SummarizeMatches(draft, []Match{
		loggedMatch("t1", 3, "t2", 1),
		loggedMatch("t2", 2, "t3", 2),
		loggedMatch("t3", 0, "t1", 4),
	})
	wantOutcomes := []string{OutcomeSideA, OutcomeDraw, OutcomeSideB}
	for index, match := range session.Matches {
		if match.Number != index+1 || match.Outcome != wantOutcomes[index] {
			t.Errorf("match %d = number %d outcome %q, want %d %q", index, match.Number, match.Outcome, index+1, wantOutcomes[index])
		}
	}
	first := session.Matches[0]
	if first.Sides[0].TeamNumber != 1 || first.Sides[1].TeamNumber != 2 {
		t.Errorf("team numbers = %d, %d", first.Sides[0].TeamNumber, first.Sides[1].TeamNumber)
	}
	if first.Sides[0].UnknownGoals != 3 || first.Sides[1].UnknownGoals != 1 {
		t.Errorf("unknown goals = %d, %d, want the full scores", first.Sides[0].UnknownGoals, first.Sides[1].UnknownGoals)
	}
	if session.DraftID != "draft-1" {
		t.Errorf("DraftID = %q", session.DraftID)
	}
}

func TestSummarizeMatchesStandingsScenario(t *testing.T) {
	session := SummarizeMatches(matchDraft(3), []Match{
		loggedMatch("t1", 3, "t2", 1),
		loggedMatch("t2", 2, "t3", 2),
		loggedMatch("t3", 0, "t1", 4),
	})
	first := session.Standings[0]
	want := StandingRow{TeamID: "t1", TeamNumber: 1, Position: 1, Played: 2, Won: 2, GoalsFor: 7, GoalsAgainst: 1, GoalDifference: 6}
	if first != want {
		t.Fatalf("standings[0] = %+v, want %+v", first, want)
	}
	if !reflect.DeepEqual(session.MostWins, []string{"t1"}) {
		t.Errorf("MostWins = %v", session.MostWins)
	}
	if !reflect.DeepEqual(session.MostLosses, []string{"t2", "t3"}) {
		t.Errorf("MostLosses = %v", session.MostLosses)
	}
}

func TestSummarizeMatchesWithoutMatches(t *testing.T) {
	session := SummarizeMatches(matchDraft(3), nil)
	if len(session.Standings) != 3 {
		t.Fatalf("standings = %d rows, want every team", len(session.Standings))
	}
	for index, row := range session.Standings {
		if row.Played+row.Won+row.Drawn+row.Lost+row.GoalsFor+row.GoalsAgainst != 0 || row.Position != 1 || row.TeamNumber != index+1 {
			t.Errorf("row %d = %+v, want zeros sharing position 1 in team order", index, row)
		}
	}
	if session.Matches == nil || session.MostWins == nil || session.MostLosses == nil || session.TopScorers == nil {
		t.Fatal("collections must be non-nil so they encode as []")
	}
	if len(session.MostWins)+len(session.MostLosses)+len(session.TopScorers)+len(session.Matches) != 0 {
		t.Fatal("expected empty highlights, scorers and matches")
	}
}

func TestSummarizeMatchesAllDrawsHaveNoHighlights(t *testing.T) {
	session := SummarizeMatches(matchDraft(2), []Match{loggedMatch("t1", 1, "t2", 1), loggedMatch("t2", 0, "t1", 0)})
	if len(session.MostWins) != 0 || len(session.MostLosses) != 0 {
		t.Fatalf("highlights = %v, %v, want none", session.MostWins, session.MostLosses)
	}
}

func TestSummarizeMatchesTieOnWinsListsEveryTeam(t *testing.T) {
	session := SummarizeMatches(matchDraft(3), []Match{
		loggedMatch("t1", 1, "t3", 0),
		loggedMatch("t2", 1, "t3", 0),
	})
	if !reflect.DeepEqual(session.MostWins, []string{"t1", "t2"}) {
		t.Errorf("MostWins = %v", session.MostWins)
	}
	if !reflect.DeepEqual(session.MostLosses, []string{"t3"}) {
		t.Errorf("MostLosses = %v", session.MostLosses)
	}
	// t1 and t2 are equal on wins, goal difference and goals for.
	positions := []int{session.Standings[0].Position, session.Standings[1].Position, session.Standings[2].Position}
	if !reflect.DeepEqual(positions, []int{1, 1, 3}) {
		t.Errorf("positions = %v, want [1 1 3]", positions)
	}
	if session.Standings[0].TeamNumber != 1 || session.Standings[1].TeamNumber != 2 {
		t.Errorf("equal teams must display in team-number order")
	}
}

func TestSummarizeMatchesRanksByGoalDifferenceThenGoalsFor(t *testing.T) {
	session := SummarizeMatches(matchDraft(4), []Match{
		loggedMatch("t1", 2, "t4", 1), // t1: W, GD +1, GF 2
		loggedMatch("t2", 5, "t4", 3), // t2: W, GD +2, GF 5
		loggedMatch("t3", 4, "t4", 2), // t3: W, GD +2, GF 4
	})
	var order []int
	for _, row := range session.Standings {
		order = append(order, row.TeamNumber)
	}
	if !reflect.DeepEqual(order, []int{2, 3, 1, 4}) {
		t.Fatalf("order = %v, want [2 3 1 4]", order)
	}
}

func TestSummarizeMatchesInvariants(t *testing.T) {
	random := rand.New(rand.NewPCG(7, 11))
	for run := 0; run < 200; run++ {
		teamCount := 2 + random.IntN(5)
		draft := matchDraft(teamCount)
		matches := make([]Match, random.IntN(20))
		totalScore := 0
		for index := range matches {
			a := random.IntN(teamCount)
			b := (a + 1 + random.IntN(teamCount-1)) % teamCount
			scoreA, scoreB := random.IntN(10), random.IntN(10)
			totalScore += scoreA + scoreB
			matches[index] = loggedMatch(draft.Teams[a].ID, scoreA, draft.Teams[b].ID, scoreB)
		}
		session := SummarizeMatches(draft, matches)
		var played, won, drawn, lost, goalsFor, goalsAgainst int
		for _, row := range session.Standings {
			played += row.Played
			won += row.Won
			drawn += row.Drawn
			lost += row.Lost
			goalsFor += row.GoalsFor
			goalsAgainst += row.GoalsAgainst
			if row.Played != row.Won+row.Drawn+row.Lost {
				t.Fatalf("run %d: row %+v does not add up", run, row)
			}
		}
		if played != 2*len(matches) || won != lost || drawn%2 != 0 || goalsFor != totalScore || goalsAgainst != totalScore {
			t.Fatalf("run %d: invariants broken: played %d won %d lost %d drawn %d gf %d ga %d (matches %d, goals %d)",
				run, played, won, lost, drawn, goalsFor, goalsAgainst, len(matches), totalScore)
		}
	}
}

func TestSummarizeMatchesScorers(t *testing.T) {
	draft := matchDraft(3)
	session := SummarizeMatches(draft, []Match{
		loggedMatch("t1", 3, "t2", 1,
			[]MatchScorer{{PlayerID: "p11", Goals: 2}, {PlayerID: "p31", Goals: 1}},
			[]MatchScorer{}),
		loggedMatch("t2", 4, "t1", 2,
			[]MatchScorer{{PlayerID: "p21", Goals: 1}},
			[]MatchScorer{{PlayerID: "p12", Goals: 1}, {PlayerID: "p11", Goals: 1}}),
	})
	first := session.Matches[0]
	if first.Sides[0].UnknownGoals != 0 || first.Sides[1].UnknownGoals != 1 {
		t.Errorf("unknown goals = %d, %d, want 0, 1", first.Sides[0].UnknownGoals, first.Sides[1].UnknownGoals)
	}
	if got := first.Sides[0].Scorers[1]; got.Name != "Name31" || got.DraftedTeamNumber != 3 {
		t.Errorf("scorer = %+v, want snapshot name and drafted team", got)
	}
	if first.Sides[1].Scorers == nil {
		t.Error("side without scorers must hold an empty slice")
	}
	if session.Matches[1].Sides[0].UnknownGoals != 3 {
		t.Errorf("unknown goals = %d, want 3", session.Matches[1].Sides[0].UnknownGoals)
	}

	want := []TopScorer{
		{PlayerID: "p11", Name: "Name11", Goals: 3, Position: 1},
		{PlayerID: "p12", Name: "Name12", Goals: 1, Position: 2},
		{PlayerID: "p21", Name: "Name21", Goals: 1, Position: 2},
		{PlayerID: "p31", Name: "Name31", Goals: 1, Position: 2},
	}
	// p11 scored 2 and 1 (the second as the other side's scorer); position
	// ties share the first slot of the group.
	want[1].Position, want[2].Position, want[3].Position = 2, 2, 2
	if !reflect.DeepEqual(session.TopScorers, want) {
		t.Fatalf("TopScorers = %+v, want %+v", session.TopScorers, want)
	}
}

func TestSummarizeMatchesDoesNotMutateInput(t *testing.T) {
	matches := []Match{loggedMatch("t1", 1, "t2", 0, []MatchScorer{{PlayerID: "p11", Goals: 1}})}
	SummarizeMatches(matchDraft(2), matches)
	if matches[0].Number != 0 || matches[0].Sides[0].Scorers[0].Name != "" {
		t.Fatalf("input mutated: %+v", matches[0])
	}
}
