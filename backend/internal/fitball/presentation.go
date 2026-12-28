package fitball

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

var teamLetters = []string{
	"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M",
	"N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z",
	"AA", "AB", "AC", "AD", "AE", "AF", "AG", "AH", "AI", "AJ", "AK",
	"AL", "AM", "AN", "AO", "AP", "AQ", "AR", "AS", "AT", "AU", "AV",
	"AW", "AZ",
}

var teamNames = []string{
	"TITANS", "ROVERS", "ATHLETIC", "WANDERERS", "UNITED",
	"CITY", "RANGERS", "ROYALS", "EAGLES", "FALCONS",
	"LIONS", "WOLVES", "BEARS", "SHARKS", "STORM",
	"COMETS", "THUNDER", "BLAZE", "VORTEX", "PHOENIX",
	"DRAGONS", "KNIGHTS", "PIRATES", "GALAXY", "CHAMPIONS",
	"LEGENDS", "STRIKERS", "DEFENDERS", "DYNAMOS", "SPARTANS",
	"GLADIATORS", "JETS", "METEORS", "HAWKS", "PANTHERS",
	"COBRAS", "BISON", "MUSTANGS", "CYCLONES", "SENTINELS",
	"PIONEERS", "CRUSADERS", "AVENGERS", "GUARDIANS", "WARRIORS",
	"REBELS", "OLYMPIC", "INFINITY", "VELOCITY", "HORIZON",
}

func TeamLetter(number int) string {
	if number >= 1 && number <= len(teamLetters) {
		return teamLetters[number-1]
	}
	return fmt.Sprintf("T%d", number)
}

func TeamName(number int) string {
	if number >= 1 && number <= len(teamNames) {
		return teamNames[number-1]
	}
	return fmt.Sprintf("TEAM %d", number)
}

func TeamHeading(number int) string {
	return fmt.Sprintf("TEAM %s — %s", TeamLetter(number), TeamName(number))
}

func TeamShortLabel(number int) string {
	return fmt.Sprintf("Team %s (%s)", TeamLetter(number), TeamName(number))
}

func RatingEmoji(overall float64) string {
	switch {
	case overall >= 7.0:
		return "🟢"
	case overall >= 6.0:
		return "🟡"
	default:
		return "🔴"
	}
}

func DisplayID(rosterRank int) string {
	return fmt.Sprintf("PL-%03d", rosterRank)
}

func RosterSeed(rosterRank int) int {
	return (rosterRank-1)/3 + 1
}

// PlayerView decorates a Player with rank, display ID, and roster seed.
type PlayerView struct {
	Player
	RosterRank  int
	DisplayID   string
	RosterSeed  int
	WeightedSum int
}

// BuildPlayerViews sorts players by overall DESC, id ASC (matching the web UI).
func BuildPlayerViews(players []Player) []PlayerView {
	sorted := append([]Player(nil), players...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Overall != sorted[j].Overall {
			return sorted[i].Overall > sorted[j].Overall
		}
		return sorted[i].ID < sorted[j].ID
	})
	views := make([]PlayerView, len(sorted))
	for i, p := range sorted {
		rank := i + 1
		views[i] = PlayerView{
			Player:      p,
			RosterRank:  rank,
			DisplayID:   DisplayID(rank),
			RosterSeed:  RosterSeed(rank),
			WeightedSum: p.Attributes.WeightedSum(),
		}
	}
	return views
}

// DisplayIDMap maps player UUID -> PL-### based on the current pool.
func DisplayIDMap(players []Player) map[string]string {
	views := BuildPlayerViews(players)
	result := make(map[string]string, len(views))
	for _, v := range views {
		result[v.ID] = v.DisplayID
	}
	return result
}

type PoolStats struct {
	TotalPlayers  int
	AverageRating float64
	TopSeedBase   int
}

func ComputePoolStats(players []Player) PoolStats {
	if len(players) == 0 {
		return PoolStats{}
	}
	sum := 0.0
	top := 0
	for _, p := range players {
		sum += p.Overall
		if p.Overall >= 8.2 {
			top++
		}
	}
	return PoolStats{
		TotalPlayers:  len(players),
		AverageRating: RoundHalfUp(sum/float64(len(players)), 1),
		TopSeedBase:   top,
	}
}

type SeedTier struct {
	SeedNumber int
	Members    []PlayerView
	Average    float64
}

type SeedBreakdown struct {
	Complete  []SeedTier
	Remainder *SeedTier
	Q         int
	R         int
}

func BuildSeedBreakdown(players []PlayerView, teamCount int) SeedBreakdown {
	n := len(players)
	if teamCount < 2 || teamCount > n {
		return SeedBreakdown{}
	}
	q := n / teamCount
	r := n % teamCount
	complete := make([]SeedTier, 0, q)
	for tier := 1; tier <= q; tier++ {
		members := players[(tier-1)*teamCount : tier*teamCount]
		complete = append(complete, SeedTier{
			SeedNumber: tier,
			Members:    members,
			Average:    avgOverallViews(members),
		})
	}
	var rem *SeedTier
	if r > 0 {
		members := players[n-r:]
		rem = &SeedTier{
			SeedNumber: 0,
			Members:    members,
			Average:    avgOverallViews(members),
		}
	}
	return SeedBreakdown{Complete: complete, Remainder: rem, Q: q, R: r}
}

func avgOverallViews(members []PlayerView) float64 {
	if len(members) == 0 {
		return 0
	}
	sum := 0.0
	for _, m := range members {
		sum += m.Overall
	}
	return RoundHalfUp(sum/float64(len(members)), 1)
}

func SeedLabel(seed *int) string {
	if seed == nil {
		return ""
	}
	if *seed == 0 {
		return "Remainder"
	}
	return fmt.Sprintf("Seed %d", *seed)
}

// DraftSeedLabels resolves each player's seed label (`Seed N` or `Remainder`).
func DraftSeedLabels(teamCount int, teams []Team) map[string]string {
	type member struct {
		playerID string
		overall  float64
		seed     *int
	}
	var members []member
	allHaveSeeds := true
	for _, t := range teams {
		for _, p := range t.Players {
			if p.Seed == nil {
				allHaveSeeds = false
			}
			members = append(members, member{playerID: p.PlayerID, overall: p.Overall, seed: p.Seed})
		}
	}
	labels := make(map[string]string, len(members))
	if len(members) == 0 {
		return labels
	}
	if allHaveSeeds {
		for _, m := range members {
			labels[m.playerID] = SeedLabel(m.seed)
		}
		return labels
	}
	sort.Slice(members, func(i, j int) bool {
		if members[i].overall != members[j].overall {
			return members[i].overall > members[j].overall
		}
		return members[i].playerID < members[j].playerID
	})
	n := len(members)
	r := n % teamCount
	for i, m := range members {
		rank := i + 1
		if rank > n-r {
			labels[m.playerID] = "Remainder"
		} else {
			labels[m.playerID] = fmt.Sprintf("Seed %d", (rank-1)/teamCount+1)
		}
	}
	return labels
}

// DraftMetrics summarizes team strength spread.
type DraftMetrics struct {
	TotalPoolStrength float64
	MinTeamStrength   float64
	MaxTeamStrength   float64
	Variance          float64
	BalanceLabel      string
	SizeDistribution  string
	SeedTierSummary   string
	TotalPlayers      int
}

func ComputeDraftMetrics(teamCount int, teamTotals []float64, teamSizes []int) DraftMetrics {
	if len(teamTotals) == 0 {
		return DraftMetrics{}
	}
	totalPool := 0.0
	minS, maxS := teamTotals[0], teamTotals[0]
	for _, s := range teamTotals {
		totalPool += s
		if s < minS {
			minS = s
		}
		if s > maxS {
			maxS = s
		}
	}
	totalPlayers := 0
	for _, sz := range teamSizes {
		totalPlayers += sz
	}
	variance := RoundHalfUp(maxS-minS, 1)
	label := ""
	if variance <= 0.5 {
		label = "Highly Balanced"
	}
	q := 0
	r := 0
	if teamCount > 0 {
		q = totalPlayers / teamCount
		r = totalPlayers % teamCount
	}
	seedSummary := fmt.Sprintf("%d Complete", q)
	if r > 0 {
		seedSummary += " + Remainder"
	}
	return DraftMetrics{
		TotalPoolStrength: RoundHalfUp(totalPool, 1),
		MinTeamStrength:   minS,
		MaxTeamStrength:   maxS,
		Variance:          variance,
		BalanceLabel:      label,
		SizeDistribution:  SizeDistribution(totalPlayers, teamCount),
		SeedTierSummary:   seedSummary,
		TotalPlayers:      totalPlayers,
	}
}

func SizeDistribution(n, k int) string {
	if k <= 0 {
		return ""
	}
	q := n / k
	r := n % k
	var parts []string
	if r > 0 {
		parts = append(parts, squadLabel(r, q+1))
	}
	if k-r > 0 {
		parts = append(parts, squadLabel(k-r, q))
	}
	return strings.Join(parts, ", ")
}

func squadLabel(count, size int) string {
	if count == 1 {
		return fmt.Sprintf("1 team of %d", size)
	}
	return fmt.Sprintf("%d teams of %d", count, size)
}

// PreviewAsDraftResult wraps an unsaved preview into DraftResult shape.
func PreviewAsDraftResult(preview DraftPreview) DraftResult {
	teams := make([]Team, 0, len(preview.Teams))
	for _, t := range preview.Teams {
		teams = append(teams, Team{
			ID:            fmt.Sprintf("preview-team-%d", t.Number),
			Number:        t.Number,
			TotalStrength: t.TotalStrength,
			Players:       t.Players,
		})
	}
	return DraftResult{
		ID:        "preview",
		CreatedAt: preview.GeneratedAt,
		TeamCount: preview.TeamCount,
		Teams:     teams,
	}
}

// DraftTitleNumbers computes the 1-based chronological draft number (oldest = 1)
// for each draft ID, matching the Fitball frontend.
func DraftTitleNumbers(entries []DraftHistoryEntry) map[string]int {
	oldest := append([]DraftHistoryEntry(nil), entries...)
	sort.Slice(oldest, func(i, j int) bool {
		if !oldest[i].CreatedAt.Equal(oldest[j].CreatedAt) {
			return oldest[i].CreatedAt.Before(oldest[j].CreatedAt)
		}
		return oldest[i].ID < oldest[j].ID
	})
	nums := make(map[string]int, len(oldest))
	for i, e := range oldest {
		nums[e.ID] = i + 1
	}
	return nums
}

func FormatUTC(t time.Time) string {
	return t.UTC().Format("2006-01-02 15:04:05")
}

func RoundHalfUp(value float64, decimals int) float64 {
	factor := math.Pow(10, float64(decimals))
	scaled := value * factor
	return math.Floor(scaled+0.5+1e-9) / factor
}

// DraftCSV generates the RFC 4180 UTF-8 BOM CSV matching Fitball's frontend export.
// If currentOverall is non-nil, includes the 23rd "Current Overall" column.
func DraftCSV(
	title string,
	draft DraftResult,
	displayIDFor func(playerID string) string,
	currentOverall func(playerID string) (float64, bool),
) (filename string, data []byte) {
	columns := []string{
		"Draft Title", "Draft ID", "Generated At", "Team Number", "Team Letter",
		"Team Name", "Team Total Strength", "Player Display ID", "Player ID", "Player Name",
		"Strength", "Speed", "Stamina", "Dribble", "Shooting",
		"Passing", "Intelligence", "Defence", "Goalkeeper",
		"Weighted Sum", "Weighted Overall", "Draft Seed",
	}
	if currentOverall != nil {
		columns = append(columns, "Current Overall")
	}

	seedLabels := DraftSeedLabels(draft.TeamCount, draft.Teams)
	teams := append([]Team(nil), draft.Teams...)
	sort.Slice(teams, func(i, j int) bool { return teams[i].Number < teams[j].Number })

	var lines []string
	lines = append(lines, csvRow(columns))
	for _, team := range teams {
		for _, p := range team.Players {
			dispID := ""
			if displayIDFor != nil {
				dispID = displayIDFor(p.PlayerID)
			}
			row := []string{
				title,
				draft.ID,
				draft.CreatedAt.UTC().Format(time.RFC3339),
				strconv.Itoa(team.Number),
				TeamLetter(team.Number),
				TeamName(team.Number),
				strconv.FormatFloat(team.TotalStrength, 'f', -1, 64),
				dispID,
				p.PlayerID,
				p.Name,
				strconv.Itoa(p.Attributes.Strength),
				strconv.Itoa(p.Attributes.Speed),
				strconv.Itoa(p.Attributes.Stamina),
				strconv.Itoa(p.Attributes.Dribble),
				strconv.Itoa(p.Attributes.Shooting),
				strconv.Itoa(p.Attributes.Passing),
				strconv.Itoa(p.Attributes.Intelligence),
				strconv.Itoa(p.Attributes.Defence),
				strconv.Itoa(p.Attributes.Goalkeeper),
				strconv.Itoa(p.Attributes.WeightedSum()),
				fmt.Sprintf("%.1f", p.Overall),
				seedLabels[p.PlayerID],
			}
			if currentOverall != nil {
				if cur, ok := currentOverall(p.PlayerID); ok {
					row = append(row, fmt.Sprintf("%.1f", cur))
				} else {
					row = append(row, "")
				}
			}
			lines = append(lines, csvRow(row))
		}
	}

	if draft.ID == "preview" {
		filename = fmt.Sprintf("pitchdraft-preview-%s.csv", draft.CreatedAt.UTC().Format("20060102-150405"))
	} else {
		slug := strings.ToLower(strings.ReplaceAll(title, " ", "-"))
		slug = strings.Map(func(r rune) rune {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
				return r
			}
			return -1
		}, slug)
		if slug == "" {
			slug = "pitchdraft-" + draft.ID[:8]
		}
		filename = slug + ".csv"
	}

	return filename, []byte("\uFEFF" + strings.Join(lines, "\r\n"))
}

func csvRow(cells []string) string {
	quoted := make([]string, len(cells))
	for i, c := range cells {
		quoted[i] = csvCell(c)
	}
	return strings.Join(quoted, ",")
}

func csvCell(raw string) string {
	trimmed := strings.TrimSpace(raw)
	content := raw
	if len(trimmed) > 0 {
		switch trimmed[0] {
		case '=', '+', '-', '@', '\t', '\r':
			content = "'" + trimmed
		}
	}
	return `"` + strings.ReplaceAll(content, `"`, `""`) + `"`
}
