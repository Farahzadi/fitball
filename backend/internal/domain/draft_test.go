package domain

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"testing"
)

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

func sortedDraftIDs(result DraftResult) []string {
	ids := make([]string, 0)
	for _, team := range result.Teams {
		for _, player := range team.Players {
			ids = append(ids, player.PlayerID)
		}
	}
	return ids
}

func TestGenerateDraftSeedsAndTieBreak(t *testing.T) {
	players := draftTestPlayers([]float64{5.0, 9.0, 7.5, 9.0, 6.1, 8.2, 4.4})
	original := append([]Player(nil), players...)
	result, err := GenerateDraft(players, 3)
	if err != nil {
		t.Fatal(err)
	}
	ordered := append([]Player(nil), players...)
	sort.Slice(ordered, func(first, second int) bool {
		if ordered[first].Overall != ordered[second].Overall {
			return ordered[first].Overall > ordered[second].Overall
		}
		return ordered[first].ID < ordered[second].ID
	})
	for seed := 0; seed < 2; seed++ {
		for team := 0; team < 3; team++ {
			want := ordered[seed*3+team]
			got := result.Teams[team].Players[seed]
			if got.PlayerID != want.ID {
				t.Errorf("seed %d team %d player = %s, want %s", seed, team+1, got.PlayerID, want.ID)
			}
			if got.Name != want.Name || got.Attributes != want.Attributes || got.Overall != want.Overall {
				t.Errorf("snapshot changed player data: %+v", got)
			}
		}
	}
	if got := result.Teams[0].Players[2].PlayerID; got != ordered[6].ID {
		t.Errorf("remainder player = %s, want %s on team 1", got, ordered[6].ID)
	}
	if !reflect.DeepEqual(players, original) {
		t.Error("GenerateDraft mutated input slice")
	}
}

func TestGenerateDraftEveryRemainderAndTotals(t *testing.T) {
	for teamCount := 2; teamCount <= 5; teamCount++ {
		for remainder := 0; remainder < teamCount; remainder++ {
			playerCount := teamCount*2 + remainder
			t.Run(fmt.Sprintf("teams=%d/remainder=%d", teamCount, remainder), func(t *testing.T) {
				players := draftTestPlayers(make([]float64, playerCount))
				for index := range players {
					players[index].Overall = 10.0 - float64(index)*0.5
				}
				result, err := GenerateDraft(players, teamCount)
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Teams) != teamCount || result.TeamCount != teamCount {
					t.Fatalf("team shape = %d/%d", len(result.Teams), result.TeamCount)
				}
				seen := make(map[string]bool, playerCount)
				total := 0.0
				for index, team := range result.Teams {
					wantSize := 2
					if index < remainder {
						wantSize++
					}
					if team.Number != index+1 || len(team.Players) != wantSize {
						t.Errorf("team %d number/size = %d/%d, want %d/%d", index, team.Number, len(team.Players), index+1, wantSize)
					}
					teamTotal := 0.0
					for _, player := range team.Players {
						if seen[player.PlayerID] {
							t.Errorf("duplicate player %s", player.PlayerID)
						}
						seen[player.PlayerID] = true
						teamTotal = math.Round((teamTotal+player.Overall)*10) / 10
					}
					if team.TotalStrength != teamTotal {
						t.Errorf("team %d total = %v, want %v", team.Number, team.TotalStrength, teamTotal)
					}
					total += team.TotalStrength
				}
				if len(seen) != playerCount {
					t.Errorf("assigned %d players, want %d", len(seen), playerCount)
				}
				if len(sortedDraftIDs(result)) != playerCount || total == 0 {
					t.Error("incomplete draft output")
				}
			})
		}
	}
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
		{name: "above pool", playerCount: 9, teamCount: 10, wantMessage: "teamCount must be an integer between 2 and 9; received 10."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := GenerateDraft(make([]Player, test.playerCount), test.teamCount)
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

func TestGenerateDraftRepeatableAndInputUnchanged(t *testing.T) {
	players := draftTestPlayers([]float64{9.0, 9.0, 8.5, 8.0, 7.5, 7.0, 6.5, 6.0, 5.5, 5.0})
	original := append([]Player(nil), players...)
	first, err := GenerateDraft(players, 3)
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateDraft(players, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Errorf("repeat generation differs:\nfirst %+v\nsecond %+v", first, second)
	}
	if !reflect.DeepEqual(players, original) {
		t.Error("input changed after repeated generation")
	}
}
