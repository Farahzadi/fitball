package domain

import (
	"fmt"
	"sort"
	"time"
)

// Match outcomes relative to a match's two sides.
const (
	OutcomeSideA = "a"
	OutcomeSideB = "b"
	OutcomeDraw  = "draw"
)

const (
	maxMatchScore  = 99
	maxScorerGoals = 99
)

// MatchInput is a complete finished match: exactly two sides (FR-001a).
type MatchInput struct {
	Sides []MatchSideInput `json:"sides"`
}

type MatchSideInput struct {
	TeamID  string        `json:"teamId"`
	Score   int           `json:"score"`
	Scorers []ScorerInput `json:"scorers"`
}

// ScorerInput identifies the scorer by pool player ID (SnapshotPlayer.PlayerID).
type ScorerInput struct {
	PlayerID string `json:"playerId"`
	Goals    int    `json:"goals"`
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

// MatchSession is the response of every match endpoint. Its collections are
// never nil, so they encode as [] and never null.
type MatchSession struct {
	DraftID    string        `json:"draftId"`
	Matches    []Match       `json:"matches"`
	Standings  []StandingRow `json:"standings"`
	MostWins   []string      `json:"mostWins"`
	MostLosses []string      `json:"mostLosses"`
	TopScorers []TopScorer   `json:"topScorers"`
}

// ValidateMatch checks a match against its draft and reports every failure.
func ValidateMatch(draft DraftResult, input MatchInput) []FieldError {
	if len(input.Sides) != 2 {
		return []FieldError{{Field: "sides", Message: "A match needs exactly two teams."}}
	}
	teams := make(map[string]bool, len(draft.Teams))
	players := make(map[string]bool)
	for _, team := range draft.Teams {
		teams[team.ID] = true
		for _, player := range team.Players {
			players[player.PlayerID] = true
		}
	}

	fields := make([]FieldError, 0)
	validTeam := [2]bool{}
	validScore := [2]bool{}
	for index, side := range input.Sides {
		path := fmt.Sprintf("sides[%d]", index)
		if validTeam[index] = teams[side.TeamID]; !validTeam[index] {
			fields = append(fields, FieldError{Field: path + ".teamId", Message: "Team is not part of this draft."})
		}
		if validScore[index] = side.Score >= 0 && side.Score <= maxMatchScore; !validScore[index] {
			fields = append(fields, FieldError{Field: path + ".score", Message: "Score must be a whole number from 0 to 99."})
		}
	}
	if validTeam[0] && validTeam[1] && input.Sides[0].TeamID == input.Sides[1].TeamID {
		fields = append(fields, FieldError{Field: "sides[1].teamId", Message: "A match needs two different teams."})
	}

	firstSide := make(map[string]bool)
	for index, side := range input.Sides {
		seen := make(map[string]bool, len(side.Scorers))
		total := 0
		for scorerIndex, scorer := range side.Scorers {
			path := fmt.Sprintf("sides[%d].scorers[%d]", index, scorerIndex)
			switch {
			case !players[scorer.PlayerID]:
				fields = append(fields, FieldError{Field: path + ".playerId", Message: "Player is not part of this draft."})
			case seen[scorer.PlayerID]:
				fields = append(fields, FieldError{Field: path + ".playerId", Message: "Player is already listed for this team."})
			case index == 1 && firstSide[scorer.PlayerID]:
				fields = append(fields, FieldError{Field: path + ".playerId", Message: "A player can only score for one side in a match."})
			}
			seen[scorer.PlayerID] = true
			if index == 0 {
				firstSide[scorer.PlayerID] = true
			}
			if scorer.Goals < 1 || scorer.Goals > maxScorerGoals {
				fields = append(fields, FieldError{Field: path + ".goals", Message: "Goals must be a whole number from 1 to 99."})
			} else {
				total += scorer.Goals
			}
		}
		if validScore[index] && total > side.Score {
			fields = append(fields, FieldError{Field: fmt.Sprintf("sides[%d].scorers", index), Message: "Assigned goals cannot exceed the team's score."})
		}
	}
	return fields
}

// SummarizeMatches derives numbers, outcomes, unknown goals, standings,
// highlights and top scorers from the draft's matches (given in logging
// order). It never modifies its inputs.
func SummarizeMatches(draft DraftResult, matches []Match) MatchSession {
	teamNumbers := make(map[string]int, len(draft.Teams))
	type playerInfo struct {
		name string
		team int
	}
	players := make(map[string]playerInfo)
	for _, team := range draft.Teams {
		teamNumbers[team.ID] = team.Number
		for _, player := range team.Players {
			players[player.PlayerID] = playerInfo{name: player.Name, team: team.Number}
		}
	}

	rows := make(map[string]*StandingRow, len(draft.Teams))
	for _, team := range draft.Teams {
		rows[team.ID] = &StandingRow{TeamID: team.ID, TeamNumber: team.Number}
	}
	goalsByPlayer := make(map[string]int)

	session := MatchSession{
		DraftID:    draft.ID,
		Matches:    make([]Match, 0, len(matches)),
		Standings:  make([]StandingRow, 0, len(draft.Teams)),
		MostWins:   []string{},
		MostLosses: []string{},
		TopScorers: []TopScorer{},
	}
	for index, source := range matches {
		match := source
		match.Number = index + 1
		for sideIndex := range match.Sides {
			side := &match.Sides[sideIndex]
			side.TeamNumber = teamNumbers[side.TeamID]
			scorers := make([]MatchScorer, 0, len(side.Scorers))
			assigned := 0
			for _, scorer := range side.Scorers {
				if info, ok := players[scorer.PlayerID]; ok {
					scorer.Name = info.name
					scorer.DraftedTeamNumber = info.team
				}
				scorers = append(scorers, scorer)
				assigned += scorer.Goals
				goalsByPlayer[scorer.PlayerID] += scorer.Goals
			}
			side.Scorers = scorers
			side.UnknownGoals = side.Score - assigned
		}
		switch a, b := match.Sides[0].Score, match.Sides[1].Score; {
		case a > b:
			match.Outcome = OutcomeSideA
		case b > a:
			match.Outcome = OutcomeSideB
		default:
			match.Outcome = OutcomeDraw
		}
		for sideIndex, side := range match.Sides {
			row, ok := rows[side.TeamID]
			if !ok {
				continue
			}
			other := match.Sides[1-sideIndex]
			row.Played++
			row.GoalsFor += side.Score
			row.GoalsAgainst += other.Score
			switch {
			case side.Score > other.Score:
				row.Won++
			case side.Score < other.Score:
				row.Lost++
			default:
				row.Drawn++
			}
		}
		session.Matches = append(session.Matches, match)
	}

	for _, team := range draft.Teams {
		row := *rows[team.ID]
		row.GoalDifference = row.GoalsFor - row.GoalsAgainst
		session.Standings = append(session.Standings, row)
	}
	sort.SliceStable(session.Standings, func(i, j int) bool {
		a, b := session.Standings[i], session.Standings[j]
		switch {
		case a.Won != b.Won:
			return a.Won > b.Won
		case a.GoalDifference != b.GoalDifference:
			return a.GoalDifference > b.GoalDifference
		case a.GoalsFor != b.GoalsFor:
			return a.GoalsFor > b.GoalsFor
		}
		return a.TeamNumber < b.TeamNumber
	})
	maxWins, maxLosses := 0, 0
	for index := range session.Standings {
		row := &session.Standings[index]
		row.Position = index + 1
		if index > 0 {
			previous := session.Standings[index-1]
			if previous.Won == row.Won && previous.GoalDifference == row.GoalDifference && previous.GoalsFor == row.GoalsFor {
				row.Position = previous.Position
			}
		}
		maxWins = max(maxWins, row.Won)
		maxLosses = max(maxLosses, row.Lost)
	}
	for _, row := range session.Standings {
		if maxWins > 0 && row.Won == maxWins {
			session.MostWins = append(session.MostWins, row.TeamID)
		}
		if maxLosses > 0 && row.Lost == maxLosses {
			session.MostLosses = append(session.MostLosses, row.TeamID)
		}
	}

	for playerID, goals := range goalsByPlayer {
		if goals > 0 {
			session.TopScorers = append(session.TopScorers, TopScorer{PlayerID: playerID, Name: players[playerID].name, Goals: goals})
		}
	}
	sort.Slice(session.TopScorers, func(i, j int) bool {
		a, b := session.TopScorers[i], session.TopScorers[j]
		if a.Goals != b.Goals {
			return a.Goals > b.Goals
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.PlayerID < b.PlayerID
	})
	for index := range session.TopScorers {
		scorer := &session.TopScorers[index]
		scorer.Position = index + 1
		if index > 0 && session.TopScorers[index-1].Goals == scorer.Goals {
			scorer.Position = session.TopScorers[index-1].Position
		}
	}
	return session
}
