package domain

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"strings"
	"time"
)

var ErrInsufficientPlayers = errors.New("at least 2 players are required")

// RemainderSeed marks a player drafted from the final partial seed.
const RemainderSeed = 0

// MaxBalanceAttempts bounds how many random assignments GenerateDraft draws
// while looking for one within BalanceLimitTenths (FR-015b).
const MaxBalanceAttempts = 1000

// BalanceLimitTenths is the fixed 1.0-point balance limit in tenths (FR-015a).
const BalanceLimitTenths = 10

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

// UnknownPlayersError reports requested player IDs that are not in the pool.
type UnknownPlayersError struct {
	PlayerIDs []string
}

func (err *UnknownPlayersError) Error() string {
	return "unknown players: " + strings.Join(err.PlayerIDs, ", ")
}

// StalePreviewError reports players whose ratings changed after a preview.
type StalePreviewError struct {
	PlayerIDs []string
}

func (err *StalePreviewError) Error() string {
	return "player ratings changed since preview: " + strings.Join(err.PlayerIDs, ", ")
}

// InvalidDraftError reports a submitted assignment that breaks the seed rules.
type InvalidDraftError struct {
	Reason string
}

func (err *InvalidDraftError) Error() string {
	return "Teams do not follow the seed structure: " + err.Reason
}

type SnapshotPlayer struct {
	ID            string     `json:"-"`
	DraftResultID string     `json:"-"`
	PlayerID      string     `json:"playerId"`
	Name          string     `json:"name"`
	Attributes    Attributes `json:"attributes"`
	Overall       float64    `json:"overall"`
	// Seed is 1..q for complete seeds, 0 for the remainder, nil for drafts
	// saved before seeds were stored.
	Seed *int `json:"seed"`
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
	Seed     *int    `json:"seed"`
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

type PreviewTeam struct {
	Number        int              `json:"number"`
	TotalStrength float64          `json:"totalStrength"`
	Players       []SnapshotPlayer `json:"players"`
}

// DraftPreview is an unsaved, randomized assignment (FR-017).
type DraftPreview struct {
	TeamCount          int           `json:"teamCount"`
	GeneratedAt        time.Time     `json:"generatedAt"`
	BalanceGap         float64       `json:"balanceGap"`
	BalanceWithinLimit bool          `json:"balanceWithinLimit"`
	Teams              []PreviewTeam `json:"teams"`
}

// AssignmentPlayer and AssignmentTeam describe a previewed draft submitted
// for saving.
type AssignmentPlayer struct {
	PlayerID   string
	Seed       int
	Attributes Attributes
}

type AssignmentTeam struct {
	Number  int
	Players []AssignmentPlayer
}

func tenths(overall float64) int {
	return int(math.Round(overall * 10))
}

// GenerateDraft seeds the given players by overall descending with a random
// order among equal overalls (FR-013), assigns each complete seed to teams by
// a random permutation (FR-014) and sends the partial seed to distinct random
// teams (FR-015). It accepts the first draw whose balance gap over
// complete-seed players is at most 1.0; after MaxBalanceAttempts it returns
// the best draw found (FR-015a/b). The input slice is not modified.
func GenerateDraft(players []Player, teamCount int, rng *rand.Rand) (DraftPreview, error) {
	if err := ValidateTeamCount(teamCount, len(players)); err != nil {
		return DraftPreview{}, err
	}
	playerCount := len(players)
	completeCount := (playerCount / teamCount) * teamCount

	order := append([]Player(nil), players...)
	assignment := make([]int, playerCount)
	totals := make([]int, teamCount)
	var bestOrder []Player
	var bestAssignment []int
	bestGap := -1

	for attempt := 0; attempt < MaxBalanceAttempts; attempt++ {
		rng.Shuffle(len(order), func(first, second int) {
			order[first], order[second] = order[second], order[first]
		})
		sort.SliceStable(order, func(first, second int) bool {
			return order[first].Overall > order[second].Overall
		})
		for start := 0; start < playerCount; start += teamCount {
			permutation := rng.Perm(teamCount)
			for offset := 0; offset < teamCount && start+offset < playerCount; offset++ {
				assignment[start+offset] = permutation[offset]
			}
		}

		clear(totals)
		for index := 0; index < completeCount; index++ {
			totals[assignment[index]] += tenths(order[index].Overall)
		}
		gap := balanceGap(totals)
		if bestGap < 0 || gap < bestGap {
			bestGap = gap
			bestOrder = append(bestOrder[:0], order...)
			bestAssignment = append(bestAssignment[:0], assignment...)
		}
		if gap <= BalanceLimitTenths {
			break
		}
	}

	preview := DraftPreview{
		TeamCount:          teamCount,
		BalanceGap:         float64(bestGap) / 10,
		BalanceWithinLimit: bestGap <= BalanceLimitTenths,
		Teams:              make([]PreviewTeam, teamCount),
	}
	for index := range preview.Teams {
		preview.Teams[index] = PreviewTeam{Number: index + 1, Players: make([]SnapshotPlayer, 0, playerCount/teamCount+1)}
	}
	for index, player := range bestOrder {
		seed := index/teamCount + 1
		if index >= completeCount {
			seed = RemainderSeed
		}
		team := &preview.Teams[bestAssignment[index]]
		team.Players = append(team.Players, SnapshotPlayer{
			PlayerID:   player.ID,
			Name:       player.Name,
			Attributes: player.Attributes,
			Overall:    player.Overall,
			Seed:       &seed,
		})
		team.TotalStrength = math.Round((team.TotalStrength+player.Overall)*10) / 10
	}
	return preview, nil
}

func balanceGap(totals []int) int {
	low, high := totals[0], totals[0]
	for _, total := range totals[1:] {
		low = min(low, total)
		high = max(high, total)
	}
	return high - low
}

// ValidateAttributes applies the 1..10 range rule, prefixing field paths.
func ValidateAttributes(attributes Attributes, prefix string) []FieldError {
	fields := make([]FieldError, 0)
	for _, attribute := range attributeDefinitions {
		value := attribute.value(attributes)
		if value < 1 || value > 10 {
			fields = append(fields, FieldError{
				Field:   prefix + attribute.name,
				Message: fmt.Sprintf("%s must be an integer between 1 and 10.", attribute.name),
			})
		}
	}
	return fields
}

// ValidateAssignment checks a submitted preview before it is saved: the team
// count, team numbering, unique players, attribute ranges, and the seed rules
// (each complete seed has one player per team, remainder players sit on
// distinct teams, and seeds are ordered by overall). Overall values come from
// the submitted attributes; the store separately verifies they are current.
func ValidateAssignment(teamCount int, teams []AssignmentTeam) error {
	playerCount := 0
	for _, team := range teams {
		playerCount += len(team.Players)
	}
	if err := ValidateTeamCount(teamCount, playerCount); err != nil {
		return err
	}

	fields := make([]FieldError, 0)
	if len(teams) != teamCount {
		fields = append(fields, FieldError{Field: "teams", Message: fmt.Sprintf("teams must contain exactly %d teams.", teamCount)})
	}
	numbers := make(map[int]bool, len(teams))
	seen := make(map[string]bool, playerCount)
	for teamIndex, team := range teams {
		if team.Number < 1 || team.Number > teamCount || numbers[team.Number] {
			fields = append(fields, FieldError{
				Field:   fmt.Sprintf("teams[%d].number", teamIndex),
				Message: fmt.Sprintf("team numbers must be 1 to %d, each used once.", teamCount),
			})
		}
		numbers[team.Number] = true
		for playerIndex, player := range team.Players {
			path := fmt.Sprintf("teams[%d].players[%d].", teamIndex, playerIndex)
			if seen[player.PlayerID] {
				fields = append(fields, FieldError{Field: path + "playerId", Message: "each player may appear only once."})
			}
			seen[player.PlayerID] = true
			fields = append(fields, ValidateAttributes(player.Attributes, path+"attributes.")...)
		}
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}

	completeSeeds := playerCount / teamCount
	remainder := playerCount % teamCount
	type seedRange struct{ low, high int }
	ranges := make(map[int]*seedRange, completeSeeds+1)
	remainderCount := 0
	for _, team := range teams {
		perSeed := make(map[int]int, completeSeeds+1)
		for _, player := range team.Players {
			if player.Seed < 0 || player.Seed > completeSeeds {
				return &InvalidDraftError{Reason: fmt.Sprintf("seed %d is outside 0..%d.", player.Seed, completeSeeds)}
			}
			perSeed[player.Seed]++
			if player.Seed == RemainderSeed {
				remainderCount++
			}
			overall := tenths(player.Attributes.Overall())
			if current := ranges[player.Seed]; current == nil {
				ranges[player.Seed] = &seedRange{low: overall, high: overall}
			} else {
				current.low = min(current.low, overall)
				current.high = max(current.high, overall)
			}
		}
		for seed := 1; seed <= completeSeeds; seed++ {
			if perSeed[seed] != 1 {
				return &InvalidDraftError{Reason: fmt.Sprintf("team %d must have exactly one player from seed %d.", team.Number, seed)}
			}
		}
		if perSeed[RemainderSeed] > 1 {
			return &InvalidDraftError{Reason: fmt.Sprintf("team %d has more than one remainder player.", team.Number)}
		}
	}
	if remainderCount != remainder {
		return &InvalidDraftError{Reason: fmt.Sprintf("expected %d remainder players, got %d.", remainder, remainderCount)}
	}
	for seed := 1; seed <= completeSeeds; seed++ {
		next := seed + 1
		if seed == completeSeeds {
			next = RemainderSeed
		}
		if lower := ranges[next]; lower != nil && ranges[seed].low < lower.high {
			return &InvalidDraftError{Reason: fmt.Sprintf("seed %d contains a weaker player than the next seed.", seed)}
		}
	}
	return nil
}
