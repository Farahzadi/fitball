package domain

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
)

func testRNG(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

func draftTestPlayers(overalls []float64) []Player {
	players := make([]Player, len(overalls))
	for index, overall := range overalls {
		players[index] = Player{
			ID:      fmt.Sprintf("%08x-0000-4000-8000-%012x", len(overalls)-index, index),
			Name:    fmt.Sprintf("P%d", index),
			Overall: overall,
			Attributes: Attributes{Strength: 1, Speed: 1, Stamina: 1, Dribble: 1, Shooting: 1,
				Passing: 1, Intelligence: 1, Defence: 1, Goalkeeper: 1},
		}
	}
	return players
}

// uniformAttributes returns attributes that all equal value, so the overall
// is value as well.
func uniformAttributes(value int) Attributes {
	return Attributes{Strength: value, Speed: value, Stamina: value, Dribble: value, Shooting: value,
		Passing: value, Intelligence: value, Defence: value, Goalkeeper: value}
}

func teamOf(preview DraftPreview, playerID string) int {
	for _, team := range preview.Teams {
		for _, player := range team.Players {
			if player.PlayerID == playerID {
				return team.Number
			}
		}
	}
	return 0
}

// assertSeedInvariants checks FR-012/FR-014/FR-015: every player exactly once,
// one player per complete seed per team, remainder on distinct teams, seeds
// ordered by overall, totals summed, and the reported balance gap.
func assertSeedInvariants(t *testing.T, preview DraftPreview, players []Player, teamCount int) {
	t.Helper()
	playerCount := len(players)
	completeSeeds := playerCount / teamCount
	if preview.TeamCount != teamCount || len(preview.Teams) != teamCount {
		t.Fatalf("team shape = %d/%d, want %d", preview.TeamCount, len(preview.Teams), teamCount)
	}
	byID := make(map[string]Player, playerCount)
	for _, player := range players {
		byID[player.ID] = player
	}
	seen := make(map[string]bool, playerCount)
	seedLow := make(map[int]float64)
	seedHigh := make(map[int]float64)
	remainders := 0
	completeTotals := make([]int, teamCount)
	for index, team := range preview.Teams {
		if team.Number != index+1 {
			t.Errorf("team %d number = %d", index, team.Number)
		}
		perSeed := make(map[int]int)
		total := 0.0
		for _, player := range team.Players {
			original, ok := byID[player.PlayerID]
			if !ok || seen[player.PlayerID] {
				t.Fatalf("unexpected or duplicate player %s", player.PlayerID)
			}
			seen[player.PlayerID] = true
			if player.Name != original.Name || player.Attributes != original.Attributes || player.Overall != original.Overall {
				t.Errorf("snapshot changed player data: %+v", player)
			}
			if player.Seed == nil {
				t.Fatalf("player %s has no seed", player.PlayerID)
			}
			seed := *player.Seed
			perSeed[seed]++
			if seed == RemainderSeed {
				remainders++
			} else {
				completeTotals[index] += tenths(player.Overall)
			}
			if low, ok := seedLow[seed]; !ok || player.Overall < low {
				seedLow[seed] = player.Overall
			}
			if high, ok := seedHigh[seed]; !ok || player.Overall > high {
				seedHigh[seed] = player.Overall
			}
			total = math.Round((total+player.Overall)*10) / 10
		}
		if team.TotalStrength != total {
			t.Errorf("team %d total = %v, want %v", team.Number, team.TotalStrength, total)
		}
		for seed := 1; seed <= completeSeeds; seed++ {
			if perSeed[seed] != 1 {
				t.Errorf("team %d has %d players from seed %d", team.Number, perSeed[seed], seed)
			}
		}
		if perSeed[RemainderSeed] > 1 {
			t.Errorf("team %d has %d remainder players", team.Number, perSeed[RemainderSeed])
		}
		if size := len(team.Players); size != completeSeeds && size != completeSeeds+1 {
			t.Errorf("team %d size = %d", team.Number, size)
		}
	}
	if len(seen) != playerCount || remainders != playerCount%teamCount {
		t.Errorf("assigned %d players with %d remainders", len(seen), remainders)
	}
	for seed := 1; seed <= completeSeeds; seed++ {
		next := seed + 1
		if seed == completeSeeds {
			next = RemainderSeed
		}
		if high, ok := seedHigh[next]; ok && seedLow[seed] < high {
			t.Errorf("seed %d low %v below seed %d high %v", seed, seedLow[seed], next, high)
		}
	}
	gap := balanceGap(completeTotals)
	if preview.BalanceGap != float64(gap)/10 || preview.BalanceWithinLimit != (gap <= BalanceLimitTenths) {
		t.Errorf("balance = %v/%v, want gap %d tenths", preview.BalanceGap, preview.BalanceWithinLimit, gap)
	}
}

func TestGenerateDraftSeedInvariantsForEveryRemainder(t *testing.T) {
	for teamCount := 2; teamCount <= 5; teamCount++ {
		for remainder := 0; remainder < teamCount; remainder++ {
			playerCount := teamCount*2 + remainder
			t.Run(fmt.Sprintf("teams=%d/remainder=%d", teamCount, remainder), func(t *testing.T) {
				players := draftTestPlayers(make([]float64, playerCount))
				for index := range players {
					players[index].Overall = 10.0 - float64(index)*0.3
				}
				original := append([]Player(nil), players...)
				for seed := uint64(1); seed <= 25; seed++ {
					preview, err := GenerateDraft(players, teamCount, testRNG(seed))
					if err != nil {
						t.Fatal(err)
					}
					assertSeedInvariants(t, preview, players, teamCount)
				}
				if !reflect.DeepEqual(players, original) {
					t.Error("GenerateDraft mutated input slice")
				}
			})
		}
	}
}

func TestGenerateDraftOnlyUsesGivenPlayers(t *testing.T) {
	pool := draftTestPlayers([]float64{9, 8.5, 8, 7.5, 7, 6.5, 6, 5.5, 5, 4.5, 4, 3.5})
	selected := []Player{pool[0], pool[2], pool[3], pool[5], pool[7], pool[8], pool[9], pool[10], pool[11]}
	preview, err := GenerateDraft(selected, 3, testRNG(7))
	if err != nil {
		t.Fatal(err)
	}
	assertSeedInvariants(t, preview, selected, 3)
	for _, excluded := range []Player{pool[1], pool[4], pool[6]} {
		if teamOf(preview, excluded.ID) != 0 {
			t.Errorf("unselected player %s was drafted", excluded.ID)
		}
	}
}

func TestGenerateDraftReproducibleWithSameSource(t *testing.T) {
	players := draftTestPlayers([]float64{9, 9, 8.5, 8, 7.5, 7, 6.5, 6, 5.5, 5})
	first, err := GenerateDraft(players, 3, testRNG(42))
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateDraft(players, 3, testRNG(42))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Error("same random source produced different previews")
	}
}

func TestGenerateDraftRandomTieOrderAcrossSeedBoundary(t *testing.T) {
	// The two 8.0 players straddle the seed 1 / seed 2 boundary.
	players := draftTestPlayers([]float64{9, 8, 8, 5})
	inSeedOne := map[string]int{}
	for seed := uint64(1); seed <= 200; seed++ {
		preview, err := GenerateDraft(players, 2, testRNG(seed))
		if err != nil {
			t.Fatal(err)
		}
		for _, team := range preview.Teams {
			for _, player := range team.Players {
				if *player.Seed == 1 && player.Overall == 8 {
					inSeedOne[player.PlayerID]++
				}
			}
		}
	}
	if inSeedOne[players[1].ID] == 0 || inSeedOne[players[2].ID] == 0 {
		t.Errorf("tie order is not random: %v", inSeedOne)
	}
}

func TestGenerateDraftRemainderGoesToRandomTeams(t *testing.T) {
	players := draftTestPlayers([]float64{9, 8.5, 8, 7.5, 7, 6.5, 6, 5.5, 5, 4.5})
	remainderTeams := map[int]int{}
	for seed := uint64(1); seed <= 300; seed++ {
		preview, err := GenerateDraft(players, 3, testRNG(seed))
		if err != nil {
			t.Fatal(err)
		}
		remainderTeams[teamOf(preview, players[9].ID)]++
	}
	if len(remainderTeams) != 3 {
		t.Errorf("remainder player only reached teams %v", remainderTeams)
	}
}

func TestGenerateDraftBalanceLimit(t *testing.T) {
	t.Run("reachable", func(t *testing.T) {
		players := draftTestPlayers([]float64{9.5, 9.1, 8.7, 7.9, 7.2, 6.8, 6.0, 5.4, 4.9, 4.1, 3.3, 2.6})
		for seed := uint64(1); seed <= 50; seed++ {
			preview, err := GenerateDraft(players, 3, testRNG(seed))
			if err != nil {
				t.Fatal(err)
			}
			assertSeedInvariants(t, preview, players, 3)
			if !preview.BalanceWithinLimit || preview.BalanceGap > 1.0 {
				t.Fatalf("seed %d: gap %v not within limit", seed, preview.BalanceGap)
			}
		}
	})
	t.Run("remainder excluded from gap", func(t *testing.T) {
		// Complete seeds {9,9},{5,5} always balance exactly; the 4.0
		// remainder player makes team totals differ by 4.0.
		players := draftTestPlayers([]float64{9, 9, 5, 5, 4})
		preview, err := GenerateDraft(players, 2, testRNG(3))
		if err != nil {
			t.Fatal(err)
		}
		if preview.BalanceGap != 0 || !preview.BalanceWithinLimit {
			t.Errorf("gap = %v, want 0", preview.BalanceGap)
		}
	})
	t.Run("unreachable returns best", func(t *testing.T) {
		players := draftTestPlayers([]float64{10, 1, 1, 1})
		preview, err := GenerateDraft(players, 2, testRNG(5))
		if err != nil {
			t.Fatal(err)
		}
		assertSeedInvariants(t, preview, players, 2)
		if preview.BalanceWithinLimit || preview.BalanceGap != 9.0 {
			t.Errorf("balance = %v/%v, want 9.0/false", preview.BalanceGap, preview.BalanceWithinLimit)
		}
	})
}

func TestGenerateDraftValidation(t *testing.T) {
	tests := []struct {
		name         string
		playerCount  int
		teamCount    int
		insufficient bool
		wantMessage  string
	}{
		{name: "no players", playerCount: 0, teamCount: 2, insufficient: true},
		{name: "one player", playerCount: 1, teamCount: 2, insufficient: true},
		{name: "zero", playerCount: 9, teamCount: 0, wantMessage: "teamCount must be an integer between 2 and 9; received 0."},
		{name: "one", playerCount: 9, teamCount: 1, wantMessage: "teamCount must be an integer between 2 and 9; received 1."},
		{name: "negative", playerCount: 9, teamCount: -2, wantMessage: "teamCount must be an integer between 2 and 9; received -2."},
		{name: "above selection", playerCount: 9, teamCount: 10, wantMessage: "teamCount must be an integer between 2 and 9; received 10."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := GenerateDraft(make([]Player, test.playerCount), test.teamCount, testRNG(1))
			if test.insufficient {
				if !errors.Is(err, ErrInsufficientPlayers) {
					t.Fatalf("error = %v, want ErrInsufficientPlayers", err)
				}
				return
			}
			var countError *TeamCountError
			if !errors.As(err, &countError) || err.Error() != test.wantMessage {
				t.Errorf("error = %T %v, want %q", err, err, test.wantMessage)
			}
		})
	}
}

func assignmentFromPreview(preview DraftPreview) []AssignmentTeam {
	teams := make([]AssignmentTeam, len(preview.Teams))
	for index, team := range preview.Teams {
		teams[index] = AssignmentTeam{Number: team.Number}
		for _, player := range team.Players {
			teams[index].Players = append(teams[index].Players, AssignmentPlayer{
				PlayerID: player.PlayerID, Seed: *player.Seed, Attributes: player.Attributes,
			})
		}
	}
	return teams
}

func validAssignmentPlayers(count int) []Player {
	players := make([]Player, count)
	for index := range players {
		attributes := uniformAttributes(10 - index%10)
		players[index] = Player{
			ID:         fmt.Sprintf("00000000-0000-4000-8000-%012d", index),
			Name:       fmt.Sprintf("P%d", index),
			Attributes: attributes,
			Overall:    attributes.Overall(),
		}
	}
	return players
}

func TestValidateAssignment(t *testing.T) {
	players := validAssignmentPlayers(7)
	preview, err := GenerateDraft(players, 3, testRNG(11))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateAssignment(3, assignmentFromPreview(preview)); err != nil {
		t.Fatalf("valid preview rejected: %v", err)
	}

	mutate := func(change func([]AssignmentTeam) []AssignmentTeam) []AssignmentTeam {
		return change(assignmentFromPreview(preview))
	}
	tests := []struct {
		name      string
		teamCount int
		teams     []AssignmentTeam
		check     func(error) bool
	}{
		{name: "team count above players", teamCount: 8, teams: assignmentFromPreview(preview), check: func(err error) bool {
			var countError *TeamCountError
			return errors.As(err, &countError)
		}},
		{name: "duplicate team number", teamCount: 3, teams: mutate(func(teams []AssignmentTeam) []AssignmentTeam {
			teams[1].Number = 1
			return teams
		}), check: isValidationError},
		{name: "missing team", teamCount: 3, teams: mutate(func(teams []AssignmentTeam) []AssignmentTeam {
			teams[0].Players = append(teams[0].Players, teams[2].Players...)
			return teams[:2]
		}), check: isValidationError},
		{name: "duplicate player", teamCount: 3, teams: mutate(func(teams []AssignmentTeam) []AssignmentTeam {
			teams[0].Players[0].PlayerID = teams[1].Players[0].PlayerID
			return teams
		}), check: isValidationError},
		{name: "attribute out of range", teamCount: 3, teams: mutate(func(teams []AssignmentTeam) []AssignmentTeam {
			teams[0].Players[0].Attributes.Speed = 11
			return teams
		}), check: isValidationError},
		{name: "two seed-1 players on one team", teamCount: 3, teams: mutate(func(teams []AssignmentTeam) []AssignmentTeam {
			teams[0].Players[1].Seed = 1
			return teams
		}), check: isInvalidDraft},
		{name: "seed out of range", teamCount: 3, teams: mutate(func(teams []AssignmentTeam) []AssignmentTeam {
			teams[0].Players[0].Seed = 9
			return teams
		}), check: isInvalidDraft},
		{name: "seed order broken", teamCount: 3, teams: mutate(func(teams []AssignmentTeam) []AssignmentTeam {
			// Swap the seed-1 and seed-2 labels within team 1.
			teams[0].Players[0].Seed, teams[0].Players[1].Seed = teams[0].Players[1].Seed, teams[0].Players[0].Seed
			return teams
		}), check: isInvalidDraft},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateAssignment(test.teamCount, test.teams)
			if !test.check(err) {
				t.Errorf("error = %T %v", err, err)
			}
		})
	}
}

func isValidationError(err error) bool {
	var validationError *ValidationError
	return errors.As(err, &validationError)
}

func isInvalidDraft(err error) bool {
	var invalid *InvalidDraftError
	return errors.As(err, &invalid)
}

func TestValidateAssignmentRemainderOnDistinctTeams(t *testing.T) {
	players := validAssignmentPlayers(8)
	preview, err := GenerateDraft(players, 3, testRNG(4))
	if err != nil {
		t.Fatal(err)
	}
	teams := assignmentFromPreview(preview)
	// Move one of the two remainder players onto the other's team.
	var targetTeam = -1
	for teamIndex := range teams {
		for playerIndex, player := range teams[teamIndex].Players {
			if player.Seed != RemainderSeed {
				continue
			}
			if targetTeam < 0 {
				targetTeam = teamIndex
				continue
			}
			teams[teamIndex].Players = append(teams[teamIndex].Players[:playerIndex], teams[teamIndex].Players[playerIndex+1:]...)
			teams[targetTeam].Players = append(teams[targetTeam].Players, player)
			if err := ValidateAssignment(3, teams); !isInvalidDraft(err) {
				t.Errorf("error = %T %v, want InvalidDraftError", err, err)
			}
			return
		}
	}
	t.Fatal("expected two remainder players")
}
