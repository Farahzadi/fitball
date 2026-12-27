package bot

import (
	"fmt"
	"html"
	"sort"
	"strings"

	"fitball/internal/fitball"
)

func esc(s string) string {
	return html.EscapeString(s)
}

func formatAttributesBlock(attrs fitball.Attributes) string {
	var sb strings.Builder
	sb.WriteString("<pre>")
	for _, meta := range fitball.AttributeMetas {
		v := meta.Get(attrs)
		bar := strings.Repeat("█", v) + strings.Repeat("░", 10-v)
		fmt.Fprintf(&sb, "%-4s %2d/10 %s (w:%d)\n", meta.Abbr, v, bar, meta.Weight)
	}
	fmt.Fprintf(&sb, "─────────────────────────────\n")
	fmt.Fprintf(&sb, "Weighted Sum: %d / 240  |  Overall: %.1f", attrs.WeightedSum(), attrs.Overall())
	sb.WriteString("</pre>")
	return sb.String()
}

func formatSnapshotComparisonBlock(snap fitball.SnapshotPlayer, current *fitball.Player) string {
	var sb strings.Builder
	sb.WriteString("<pre>")
	if current != nil {
		fmt.Fprintf(&sb, "%-4s  Snap  Curr  Diff  (w)\n", "Attr")
		sb.WriteString("───────────────────────────\n")
		for _, meta := range fitball.AttributeMetas {
			sv := meta.Get(snap.Attributes)
			cv := meta.Get(current.Attributes)
			diff := cv - sv
			diffStr := "  ="
			if diff > 0 {
				diffStr = fmt.Sprintf("+%2d", diff)
			} else if diff < 0 {
				diffStr = fmt.Sprintf("%3d", diff)
			}
			fmt.Fprintf(&sb, "%-4s   %2d    %2d   %s   (%d)\n", meta.Abbr, sv, cv, diffStr, meta.Weight)
		}
		sb.WriteString("───────────────────────────\n")
		delta := fitball.RoundHalfUp(current.Overall-snap.Overall, 1)
		deltaStr := "0.0"
		if delta > 0 {
			deltaStr = fmt.Sprintf("+%.1f", delta)
		} else if delta < 0 {
			deltaStr = fmt.Sprintf("%.1f", delta)
		}
		fmt.Fprintf(&sb, "OVR   %.1f   %.1f  %s", snap.Overall, current.Overall, deltaStr)
	} else {
		for _, meta := range fitball.AttributeMetas {
			fmt.Fprintf(&sb, "%-4s  %2d/10  (w:%d)\n", meta.Abbr, meta.Get(snap.Attributes), meta.Weight)
		}
		sb.WriteString("────────────────────\n")
		fmt.Fprintf(&sb, "OVR   %.1f  (not in current pool)", snap.Overall)
	}
	sb.WriteString("</pre>")
	return sb.String()
}

func formatTeamsHTML(draft fitball.DraftResult, displayIDs map[string]string, seedLabels map[string]string, includeSeed bool) string {
	teams := append([]fitball.Team(nil), draft.Teams...)
	sort.Slice(teams, func(i, j int) bool { return teams[i].Number < teams[j].Number })

	var sb strings.Builder
	for idx, team := range teams {
		if idx > 0 {
			sb.WriteString("\n")
		}
		avg := 0.0
		if len(team.Players) > 0 {
			avg = fitball.RoundHalfUp(team.TotalStrength/float64(len(team.Players)), 2)
		}
		fmt.Fprintf(&sb, "<b>%s</b>\n", esc(fitball.TeamHeading(team.Number)))
		fmt.Fprintf(&sb, "<i>Strength: %.1f • Avg: %.2f • %d players</i>\n", team.TotalStrength, avg, len(team.Players))
		for _, p := range team.Players {
			emoji := fitball.RatingEmoji(p.Overall)
			disp := displayIDs[p.PlayerID]
			prefix := ""
			if disp != "" {
				prefix = disp + " "
			}
			seedPart := ""
			if includeSeed {
				if lbl := seedLabels[p.PlayerID]; lbl != "" {
					seedPart = fmt.Sprintf(" <i>[%s]</i>", esc(lbl))
				}
			}
			fmt.Fprintf(&sb, "  %s %s<b>%s</b> — <code>%.1f</code>%s\n", emoji, esc(prefix), esc(p.Name), p.Overall, seedPart)
		}
	}
	return sb.String()
}

// formatShareableTeams produces a clean, group-chat-ready lineup message.
func formatShareableTeams(title string, draft fitball.DraftResult) string {
	teams := append([]fitball.Team(nil), draft.Teams...)
	sort.Slice(teams, func(i, j int) bool { return teams[i].Number < teams[j].Number })

	var totals []float64
	var sizes []int
	for _, t := range teams {
		totals = append(totals, t.TotalStrength)
		sizes = append(sizes, len(t.Players))
	}
	metrics := fitball.ComputeDraftMetrics(draft.TeamCount, totals, sizes)

	var sb strings.Builder
	fmt.Fprintf(&sb, "⚽ <b>%s</b>\n", esc(title))
	fmt.Fprintf(&sb, "<i>%d players • %d teams • Variance: %.1f</i>\n\n", metrics.TotalPlayers, draft.TeamCount, metrics.Variance)
	for idx, team := range teams {
		if idx > 0 {
			sb.WriteString("\n")
		}
		fmt.Fprintf(&sb, "<b>%s</b> (%.1f)\n", esc(fitball.TeamHeading(team.Number)), team.TotalStrength)
		for i, p := range team.Players {
			fmt.Fprintf(&sb, "%d. %s (%.1f)\n", i+1, esc(p.Name), p.Overall)
		}
	}
	return sb.String()
}

func formatStandingsTable(session fitball.MatchSession) string {
	if len(session.Standings) == 0 {
		return "<i>No standings available.</i>"
	}
	mostWins := make(map[string]bool, len(session.MostWins))
	for _, id := range session.MostWins {
		mostWins[id] = true
	}
	mostLosses := make(map[string]bool, len(session.MostLosses))
	for _, id := range session.MostLosses {
		mostLosses[id] = true
	}

	var sb strings.Builder
	sb.WriteString("<pre>")
	sb.WriteString("#  Team  P  W  D  L GF GA  GD\n")
	sb.WriteString("─────────────────────────────\n")
	for _, row := range session.Standings {
		gd := fmt.Sprintf("%+3d", row.GoalDifference)
		if row.GoalDifference == 0 {
			gd = "  0"
		}
		mark := ""
		if mostWins[row.TeamID] {
			mark = " *"
		} else if mostLosses[row.TeamID] {
			mark = " !"
		}
		fmt.Fprintf(&sb, "%-2d %-4s %2d %2d %2d %2d %2d %2d %s%s\n",
			row.Position,
			"T-"+fitball.TeamLetter(row.TeamNumber),
			row.Played, row.Won, row.Drawn, row.Lost,
			row.GoalsFor, row.GoalsAgainst, gd, mark,
		)
	}
	sb.WriteString("</pre>")

	var notes []string
	if len(session.MostWins) > 0 {
		var names []string
		for _, r := range session.Standings {
			if mostWins[r.TeamID] {
				names = append(names, fmt.Sprintf("Team %s (%dW)", fitball.TeamLetter(r.TeamNumber), r.Won))
			}
		}
		notes = append(notes, "🏆 Most wins: "+strings.Join(names, ", "))
	}
	if len(session.MostLosses) > 0 {
		var names []string
		for _, r := range session.Standings {
			if mostLosses[r.TeamID] {
				names = append(names, fmt.Sprintf("Team %s (%dL)", fitball.TeamLetter(r.TeamNumber), r.Lost))
			}
		}
		notes = append(notes, "📉 Most losses: "+strings.Join(names, ", "))
	}
	if len(notes) > 0 {
		sb.WriteString("\n" + esc(strings.Join(notes, " • ")))
	}
	return sb.String()
}

func formatMatchSummaryLine(m fitball.Match) string {
	a, b := m.Sides[0], m.Sides[1]
	labelA := fmt.Sprintf("Team %s", fitball.TeamLetter(a.TeamNumber))
	labelB := fmt.Sprintf("Team %s", fitball.TeamLetter(b.TeamNumber))
	return fmt.Sprintf("#%d  %s %d - %d %s", m.Number, labelA, a.Score, b.Score, labelB)
}

func formatSideScorers(side fitball.MatchSide) string {
	var parts []string
	for _, s := range side.Scorers {
		guest := ""
		if s.DraftedTeamNumber != 0 && s.DraftedTeamNumber != side.TeamNumber {
			guest = fmt.Sprintf(" (T-%s)", fitball.TeamLetter(s.DraftedTeamNumber))
		}
		if s.Goals > 1 {
			parts = append(parts, fmt.Sprintf("%s ×%d%s", s.Name, s.Goals, guest))
		} else {
			parts = append(parts, fmt.Sprintf("%s%s", s.Name, guest))
		}
	}
	if side.UnknownGoals > 0 {
		parts = append(parts, fmt.Sprintf("Unassigned ×%d", side.UnknownGoals))
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, ", ")
}
