package domain

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

var ErrInsufficientPlayers = errors.New("at least 2 players are required")

type TeamCountError struct {
	Count       int
	PlayerCount int
}

func (err *TeamCountError) Error() string {
	return fmt.Sprintf("teamCount must be an integer between 2 and %d; received %d.", err.PlayerCount, err.Count)
}

func (err *TeamCountError) FieldMessage() string {
	return fmt.Sprintf("teamCount must be an integer between 2 and %d.", err.PlayerCount)
}

func ValidateTeamCount(count, playerCount int) error {
	if playerCount < 2 {
		return ErrInsufficientPlayers
	}
	if count < 2 || count > playerCount {
		return &TeamCountError{Count: count, PlayerCount: playerCount}
	}
	return nil
}

type SnapshotPlayer struct {
	ID            string     `json:"-"`
	DraftResultID string     `json:"-"`
	PlayerID      string     `json:"playerId"`
	Name          string     `json:"name"`
	Attributes    Attributes `json:"attributes"`
	Overall       float64    `json:"overall"`
}

type Team struct {
	ID            string           `json:"id"`
	DraftResultID string           `json:"-"`
	Number        int              `json:"number"`
	TotalStrength float64          `json:"totalStrength"`
	Players       []SnapshotPlayer `json:"players"`
}

type DraftResult struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	TeamCount int       `json:"teamCount"`
	Teams     []Team    `json:"teams"`
}

type HistoryPlayer struct {
	PlayerID string  `json:"playerId"`
	Name     string  `json:"name"`
	Overall  float64 `json:"overall"`
}

type HistoryTeam struct {
	ID            string          `json:"id"`
	Number        int             `json:"number"`
	TotalStrength float64         `json:"totalStrength"`
	Players       []HistoryPlayer `json:"players"`
}

type DraftHistoryEntry struct {
	ID        string        `json:"id"`
	CreatedAt time.Time     `json:"createdAt"`
	TeamCount int           `json:"teamCount"`
	Teams     []HistoryTeam `json:"teams"`
}

// GenerateDraft copies and sorts players by overall descending and canonical
// UUID ascending. Each complete seed contributes one player to every team;
// the final partial seed goes one player each to teams 1..remainder.
func GenerateDraft(players []Player, teamCount int) (DraftResult, error) {
	if err := ValidateTeamCount(teamCount, len(players)); err != nil {
		return DraftResult{}, err
	}

	ordered := append([]Player(nil), players...)
	sort.Slice(ordered, func(first, second int) bool {
		if ordered[first].Overall != ordered[second].Overall {
			return ordered[first].Overall > ordered[second].Overall
		}
		return ordered[first].ID < ordered[second].ID
	})

	result := DraftResult{TeamCount: teamCount, Teams: make([]Team, teamCount)}
	for index := range result.Teams {
		result.Teams[index] = Team{Number: index + 1, Players: make([]SnapshotPlayer, 0)}
	}

	completeSeeds := len(players) / teamCount
	for seed := 0; seed < completeSeeds; seed++ {
		for offset := 0; offset < teamCount; offset++ {
			addPlayerToTeam(&result.Teams[offset], ordered[seed*teamCount+offset])
		}
	}
	remainder := len(players) % teamCount
	for offset := 0; offset < remainder; offset++ {
		addPlayerToTeam(&result.Teams[offset], ordered[completeSeeds*teamCount+offset])
	}
	return result, nil
}

func addPlayerToTeam(team *Team, player Player) {
	snapshot := SnapshotPlayer{
		PlayerID:   player.ID,
		Name:       player.Name,
		Attributes: player.Attributes,
		Overall:    player.Overall,
	}
	team.Players = append(team.Players, snapshot)
	team.TotalStrength = math.Round((team.TotalStrength+player.Overall)*10) / 10
}
