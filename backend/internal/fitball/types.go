package fitball

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Attributes contains the 9 integer player ratings (1..10).
type Attributes struct {
	Strength     int `json:"strength"`
	Speed        int `json:"speed"`
	Stamina      int `json:"stamina"`
	Dribble      int `json:"dribble"`
	Shooting     int `json:"shooting"`
	Passing      int `json:"passing"`
	Intelligence int `json:"intelligence"`
	Defence      int `json:"defence"`
	Goalkeeper   int `json:"goalkeeper"`
}

// AttributeMeta describes one of the 9 Fitball attributes and its weight.
type AttributeMeta struct {
	Key    string
	Label  string
	Abbr   string
	Weight int
	Get    func(Attributes) int
	Set    func(*Attributes, int)
}

// TotalWeight is the sum of all 9 attribute weights.
const TotalWeight = 24

// AttributeMetas defines the canonical order and weights matching Fitball.
var AttributeMetas = []AttributeMeta{
	{Key: "strength", Label: "Strength", Abbr: "STR", Weight: 1, Get: func(a Attributes) int { return a.Strength }, Set: func(a *Attributes, v int) { a.Strength = v }},
	{Key: "speed", Label: "Speed", Abbr: "SPD", Weight: 3, Get: func(a Attributes) int { return a.Speed }, Set: func(a *Attributes, v int) { a.Speed = v }},
	{Key: "stamina", Label: "Stamina", Abbr: "STA", Weight: 2, Get: func(a Attributes) int { return a.Stamina }, Set: func(a *Attributes, v int) { a.Stamina = v }},
	{Key: "dribble", Label: "Dribble", Abbr: "DRI", Weight: 3, Get: func(a Attributes) int { return a.Dribble }, Set: func(a *Attributes, v int) { a.Dribble = v }},
	{Key: "shooting", Label: "Shooting", Abbr: "SHO", Weight: 3, Get: func(a Attributes) int { return a.Shooting }, Set: func(a *Attributes, v int) { a.Shooting = v }},
	{Key: "passing", Label: "Passing", Abbr: "PAS", Weight: 3, Get: func(a Attributes) int { return a.Passing }, Set: func(a *Attributes, v int) { a.Passing = v }},
	{Key: "intelligence", Label: "Intelligence", Abbr: "INT", Weight: 3, Get: func(a Attributes) int { return a.Intelligence }, Set: func(a *Attributes, v int) { a.Intelligence = v }},
	{Key: "defence", Label: "Defence", Abbr: "DEF", Weight: 4, Get: func(a Attributes) int { return a.Defence }, Set: func(a *Attributes, v int) { a.Defence = v }},
	{Key: "goalkeeper", Label: "Goalkeeper", Abbr: "GK", Weight: 2, Get: func(a Attributes) int { return a.Goalkeeper }, Set: func(a *Attributes, v int) { a.Goalkeeper = v }},
}

// WeightedSum returns the sum of each attribute multiplied by its weight.
func (a Attributes) WeightedSum() int {
	sum := 0
	for _, meta := range AttributeMetas {
		sum += meta.Get(a) * meta.Weight
	}
	return sum
}

// Overall returns the weighted average on the 1.0..10.0 scale, rounded half up.
func (a Attributes) Overall() float64 {
	return math.Round(float64(a.WeightedSum())/float64(TotalWeight)*10) / 10
}

// DefaultAttributes returns balanced mid-scale (5) defaults.
func DefaultAttributes() Attributes {
	return Attributes{
		Strength: 5, Speed: 5, Stamina: 5,
		Dribble: 5, Shooting: 5, Passing: 5,
		Intelligence: 5, Defence: 5, Goalkeeper: 5,
	}
}

type PlayerInput struct {
	Name       string     `json:"name"`
	Attributes Attributes `json:"attributes"`
}

type Player struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Attributes Attributes `json:"attributes"`
	Overall    float64    `json:"overall"`
}

type SnapshotPlayer struct {
	PlayerID   string     `json:"playerId"`
	Name       string     `json:"name"`
	Attributes Attributes `json:"attributes"`
	Overall    float64    `json:"overall"`
	Seed       *int       `json:"seed"`
}

type Team struct {
	ID            string           `json:"id"`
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

type DraftPreview struct {
	TeamCount          int           `json:"teamCount"`
	GeneratedAt        time.Time     `json:"generatedAt"`
	BalanceGap         float64       `json:"balanceGap"`
	BalanceWithinLimit bool          `json:"balanceWithinLimit"`
	Teams              []PreviewTeam `json:"teams"`
}

type PreviewDraftRequest struct {
	PlayerIDs []string `json:"playerIds"`
	TeamCount *int     `json:"teamCount,omitempty"`
}

type SaveDraftPlayer struct {
	PlayerID   string     `json:"playerId"`
	Seed       int        `json:"seed"`
	Attributes Attributes `json:"attributes"`
}

type SaveDraftTeam struct {
	Number  int               `json:"number"`
	Players []SaveDraftPlayer `json:"players"`
}

type SaveDraftRequest struct {
	TeamCount int             `json:"teamCount"`
	Teams     []SaveDraftTeam `json:"teams"`
}

// SaveRequestOf builds the exact POST /api/v1/drafts body from a DraftPreview.
func SaveRequestOf(preview DraftPreview) SaveDraftRequest {
	teams := make([]SaveDraftTeam, 0, len(preview.Teams))
	for _, team := range preview.Teams {
		players := make([]SaveDraftPlayer, 0, len(team.Players))
		for _, p := range team.Players {
			seed := 0
			if p.Seed != nil {
				seed = *p.Seed
			}
			players = append(players, SaveDraftPlayer{
				PlayerID:   p.PlayerID,
				Seed:       seed,
				Attributes: p.Attributes,
			})
		}
		teams = append(teams, SaveDraftTeam{
			Number:  team.Number,
			Players: players,
		})
	}
	return SaveDraftRequest{
		TeamCount: preview.TeamCount,
		Teams:     teams,
	}
}

type ScorerInput struct {
	PlayerID string `json:"playerId"`
	Goals    int    `json:"goals"`
}

type MatchSideInput struct {
	TeamID  string        `json:"teamId"`
	Score   int           `json:"score"`
	Scorers []ScorerInput `json:"scorers"`
}

type MatchInput struct {
	Sides []MatchSideInput `json:"sides"`
}

type MatchScorer struct {
	PlayerID          string `json:"playerId"`
	Name              string `json:"name"`
	DraftedTeamNumber int    `json:"draftedTeamNumber"`
	Goals             int    `json:"goals"`
}

type MatchSide struct {
	TeamID       string        `json:"teamId"`
	TeamNumber   int           `json:"teamNumber"`
	Score        int           `json:"score"`
	UnknownGoals int           `json:"unknownGoals"`
	Scorers      []MatchScorer `json:"scorers"`
}

type Match struct {
	ID       string       `json:"id"`
	Number   int          `json:"number"`
	LoggedAt time.Time    `json:"loggedAt"`
	Outcome  string       `json:"outcome"`
	Sides    [2]MatchSide `json:"sides"`
}

type StandingRow struct {
	TeamID         string `json:"teamId"`
	TeamNumber     int    `json:"teamNumber"`
	Position       int    `json:"position"`
	Played         int    `json:"played"`
	Won            int    `json:"won"`
	Drawn          int    `json:"drawn"`
	Lost           int    `json:"lost"`
	GoalsFor       int    `json:"goalsFor"`
	GoalsAgainst   int    `json:"goalsAgainst"`
	GoalDifference int    `json:"goalDifference"`
}

type TopScorer struct {
	PlayerID string `json:"playerId"`
	Name     string `json:"name"`
	Goals    int    `json:"goals"`
	Position int    `json:"position"`
}

type MatchSession struct {
	DraftID    string        `json:"draftId"`
	Matches    []Match       `json:"matches"`
	Standings  []StandingRow `json:"standings"`
	MostWins   []string      `json:"mostWins"`
	MostLosses []string      `json:"mostLosses"`
	TopScorers []TopScorer   `json:"topScorers"`
}

type AttendanceEntry struct {
	PlayerID string    `json:"playerId"`
	MarkedAt time.Time `json:"markedAt"`
}

type AttendanceState struct {
	PresentPlayerIDs []string          `json:"presentPlayerIds"`
	Entries          []AttendanceEntry `json:"entries"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type APIError struct {
	Status  int
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

func (e *APIError) Error() string {
	if len(e.Fields) > 0 {
		parts := make([]string, 0, len(e.Fields))
		for _, f := range e.Fields {
			parts = append(parts, f.Message)
		}
		return strings.Join(parts, "; ")
	}
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("fitball API error (%d %s)", e.Status, e.Code)
}
