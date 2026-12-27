package bot

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"fitball/internal/fitball"
	"fitball/internal/telegram"
)

const scorersPerPage = 8

func (b *Bot) showMatchesSession(ctx context.Context, target uiTarget, draftPrefix string) {
	draft, title, err := b.resolveDraft(ctx, draftPrefix)
	if err != nil {
		b.renderError(ctx, target, "Could not load draft", err, "hi:list:0")
		return
	}
	session, err := b.api.GetMatchSession(ctx, draft.ID)
	if err != nil {
		b.renderError(ctx, target, "Could not load matches", err, "hi:view:"+shortID(draft.ID))
		return
	}

	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	sess.activeDraftID = draft.ID
	sess.mu.Unlock()

	var sb strings.Builder
	fmt.Fprintf(&sb, "⚽ <b>Matches &amp; Standings — %s</b>\n\n", esc(title))

	sb.WriteString("<b>Standings</b>\n")
	sb.WriteString(formatStandingsTable(session))
	sb.WriteString("\n")

	if len(session.TopScorers) > 0 {
		sb.WriteString("\n<b>Top Scorers</b>\n")
		limit := len(session.TopScorers)
		if limit > 10 {
			limit = 10
		}
		for _, ts := range session.TopScorers[:limit] {
			goalWord := "goals"
			if ts.Goals == 1 {
				goalWord = "goal"
			}
			fmt.Fprintf(&sb, "%d. <b>%s</b> — %d %s\n", ts.Position, esc(ts.Name), ts.Goals, goalWord)
		}
	}

	isAdmin := b.isAdmin(target.userID)
	sb.WriteString("\n<b>Matches</b>\n")
	if len(session.Matches) == 0 {
		if isAdmin {
			sb.WriteString("<i>No matches logged yet. Tap ➕ Log Match to record a game.</i>")
		} else {
			sb.WriteString("<i>No matches logged yet.</i>")
		}
	} else {
		for _, m := range session.Matches {
			fmt.Fprintf(&sb, "• <b>%s</b>\n", esc(formatMatchSummaryLine(m)))
		}
		if isAdmin {
			sb.WriteString("\n<i>Tap any match below to view scorers, edit, or delete.</i>")
		} else {
			sb.WriteString("\n<i>Tap any match below to view scorers.</i>")
		}
	}

	sid := shortID(draft.ID)
	var rows [][]telegram.InlineKeyboardButton
	if isAdmin {
		rows = append(rows, telegram.Row(telegram.Btn("➕ Log Match", "mf:new:"+sid)))
	}

	// Match buttons (2 per row, most recent first or logging order).
	for i := 0; i < len(session.Matches); i += 2 {
		m1 := session.Matches[i]
		r := []telegram.InlineKeyboardButton{
			telegram.Btn(formatMatchSummaryLine(m1), "ma:one:"+shortID(m1.ID)),
		}
		if i+1 < len(session.Matches) {
			m2 := session.Matches[i+1]
			r = append(r, telegram.Btn(formatMatchSummaryLine(m2), "ma:one:"+shortID(m2.ID)))
		}
		rows = append(rows, r)
	}

	rows = append(rows, telegram.Row(
		telegram.Btn("⬅️ Draft Detail", "hi:view:"+sid),
		telegram.Btn("📜 History", "hi:list:0"),
	))
	b.render(ctx, target, sb.String(), telegram.Keyboard(rows...))
}

func (b *Bot) showMatchDetail(ctx context.Context, target uiTarget, matchPrefix string) {
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	draftID := sess.activeDraftID
	sess.mu.Unlock()
	if draftID == "" {
		b.showHistoryList(ctx, target, 0)
		return
	}

	session, err := b.api.GetMatchSession(ctx, draftID)
	if err != nil {
		b.renderError(ctx, target, "Could not load match", err, "ma:view:"+shortID(draftID))
		return
	}
	m, ok := findMatchByPrefix(session.Matches, matchPrefix)
	if !ok {
		b.showMatchesSession(ctx, target, draftID)
		return
	}

	a, bSide := m.Sides[0], m.Sides[1]
	outcomeText := "Draw"
	switch m.Outcome {
	case "a":
		outcomeText = fmt.Sprintf("%s won", fitball.TeamShortLabel(a.TeamNumber))
	case "b":
		outcomeText = fmt.Sprintf("%s won", fitball.TeamShortLabel(bSide.TeamNumber))
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "⚽ <b>Match #%d</b>\n", m.Number)
	fmt.Fprintf(&sb, "<i>Logged %s UTC • %s</i>\n\n", fitball.FormatUTC(m.LoggedAt), esc(outcomeText))
	fmt.Fprintf(&sb, "<b>%s  %d – %d  %s</b>\n\n",
		esc(fitball.TeamShortLabel(a.TeamNumber)), a.Score, bSide.Score, esc(fitball.TeamShortLabel(bSide.TeamNumber)))
	fmt.Fprintf(&sb, "<b>%s Scorers:</b> %s\n", esc(fitball.TeamShortLabel(a.TeamNumber)), esc(formatSideScorers(a)))
	fmt.Fprintf(&sb, "<b>%s Scorers:</b> %s\n", esc(fitball.TeamShortLabel(bSide.TeamNumber)), esc(formatSideScorers(bSide)))

	mid := shortID(m.ID)
	var detailRows [][]telegram.InlineKeyboardButton
	if b.isAdmin(target.userID) {
		detailRows = append(detailRows, telegram.Row(
			telegram.Btn("✏️ Edit Match", "mf:edit:"+mid),
			telegram.Btn("🗑 Delete Match", "ma:delask:"+mid),
		))
	}
	detailRows = append(detailRows, telegram.Row(telegram.Btn("⬅️ Back to Matches", "ma:view:"+shortID(draftID))))
	b.render(ctx, target, sb.String(), telegram.Keyboard(detailRows...))
}

func (b *Bot) showDeleteMatchConfirm(ctx context.Context, target uiTarget, matchPrefix string) {
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	draftID := sess.activeDraftID
	sess.mu.Unlock()
	if draftID == "" {
		b.showHistoryList(ctx, target, 0)
		return
	}
	session, err := b.api.GetMatchSession(ctx, draftID)
	if err != nil {
		b.renderError(ctx, target, "Could not load match", err, "ma:view:"+shortID(draftID))
		return
	}
	m, ok := findMatchByPrefix(session.Matches, matchPrefix)
	if !ok {
		b.showMatchesSession(ctx, target, draftID)
		return
	}
	text := fmt.Sprintf("🗑 <b>Delete Match #%d?</b>\n\n<b>%s</b>\n\nThis will recalculate standings and top scorers immediately.",
		m.Number, esc(formatMatchSummaryLine(m)))
	kb := telegram.Keyboard(
		telegram.Row(
			telegram.Btn("✅ Yes, Delete", "ma:del:"+shortID(m.ID)),
			telegram.Btn("✖ Cancel", "ma:one:"+shortID(m.ID)),
		),
	)
	b.render(ctx, target, text, kb)
}

func (b *Bot) routeMatchCallback(ctx context.Context, target uiTarget, parts []string) (string, bool) {
	if len(parts) < 2 {
		return "", false
	}
	sess := b.sessionFor(target.chatID, target.userID)
	switch parts[1] {
	case "view":
		if len(parts) >= 3 {
			b.showMatchesSession(ctx, target, parts[2])
		}
	case "one":
		if len(parts) >= 3 {
			b.showMatchDetail(ctx, target, parts[2])
		}
	case "delask":
		if !b.isAdmin(target.userID) {
			return readOnlyAlertText, true
		}
		if len(parts) >= 3 {
			b.showDeleteMatchConfirm(ctx, target, parts[2])
		}
	case "del":
		if !b.isAdmin(target.userID) {
			return readOnlyAlertText, true
		}
		if len(parts) < 3 {
			return "", false
		}
		sess.mu.Lock()
		draftID := sess.activeDraftID
		sess.mu.Unlock()
		if draftID == "" {
			b.showHistoryList(ctx, target, 0)
			return "Session expired", false
		}
		session, err := b.api.GetMatchSession(ctx, draftID)
		if err != nil {
			b.renderError(ctx, target, "Could not load matches", err, "ma:view:"+shortID(draftID))
			return "", false
		}
		m, ok := findMatchByPrefix(session.Matches, parts[2])
		if !ok {
			b.showMatchesSession(ctx, target, draftID)
			return "Match not found", false
		}
		if _, err := b.api.DeleteMatch(ctx, draftID, m.ID); err != nil {
			b.renderError(ctx, target, "Could not delete match", err, "ma:view:"+shortID(draftID))
			return "Delete failed", false
		}
		b.showMatchesSession(ctx, target, draftID)
		return "Match deleted", false
	}
	return "", false
}

// ---- Create & Edit Match Wizard ----

func (b *Bot) startNewMatchForm(ctx context.Context, target uiTarget, draftPrefix string) {
	draft, _, err := b.resolveDraft(ctx, draftPrefix)
	if err != nil {
		b.renderError(ctx, target, "Could not load draft", err, "hi:list:0")
		return
	}
	if len(draft.Teams) < 2 {
		b.render(ctx, target, "⚠️ Draft needs at least 2 teams to log a match.",
			telegram.Keyboard(telegram.Row(telegram.Btn("⬅️ Back", "ma:view:"+shortID(draft.ID)))))
		return
	}

	form := &matchFormState{
		draftID:  draft.ID,
		step:     "teamA",
		scorersA: make(map[string]int),
		scorersB: make(map[string]int),
	}
	// If there are only 2 teams in the draft, pre-select both and jump straight to score!
	teams := sortedTeams(draft.Teams)
	if len(teams) == 2 {
		form.teamAID = teams[0].ID
		form.teamANum = teams[0].Number
		form.teamBID = teams[1].ID
		form.teamBNum = teams[1].Number
		form.step = "score"
	}

	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	sess.activeDraftID = draft.ID
	sess.matchForm = form
	if form.step == "score" {
		sess.inputMode = "match_score"
	} else {
		sess.inputMode = ""
	}
	sess.mu.Unlock()

	b.renderMatchForm(ctx, target, draft, form)
}

func (b *Bot) startEditMatchForm(ctx context.Context, target uiTarget, matchPrefix string) {
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	draftID := sess.activeDraftID
	sess.mu.Unlock()
	if draftID == "" {
		b.showHistoryList(ctx, target, 0)
		return
	}
	draft, err := b.api.GetDraft(ctx, draftID)
	if err != nil {
		b.renderError(ctx, target, "Could not load draft", err, "hi:list:0")
		return
	}
	session, err := b.api.GetMatchSession(ctx, draftID)
	if err != nil {
		b.renderError(ctx, target, "Could not load match", err, "ma:view:"+shortID(draftID))
		return
	}
	m, ok := findMatchByPrefix(session.Matches, matchPrefix)
	if !ok {
		b.showMatchesSession(ctx, target, draftID)
		return
	}

	scorersA := make(map[string]int)
	for _, s := range m.Sides[0].Scorers {
		scorersA[s.PlayerID] = s.Goals
	}
	scorersB := make(map[string]int)
	for _, s := range m.Sides[1].Scorers {
		scorersB[s.PlayerID] = s.Goals
	}

	form := &matchFormState{
		draftID:     draft.ID,
		editMatchID: m.ID,
		step:        "score",
		teamAID:     m.Sides[0].TeamID,
		teamANum:    m.Sides[0].TeamNumber,
		teamBID:     m.Sides[1].TeamID,
		teamBNum:    m.Sides[1].TeamNumber,
		scoreA:      m.Sides[0].Score,
		scoreB:      m.Sides[1].Score,
		scorersA:    scorersA,
		scorersB:    scorersB,
	}

	sess.mu.Lock()
	sess.matchForm = form
	sess.inputMode = "match_score"
	sess.mu.Unlock()

	b.renderMatchForm(ctx, target, draft, form)
}

func (b *Bot) renderMatchForm(ctx context.Context, target uiTarget, draft fitball.DraftResult, form *matchFormState) {
	title := "➕ Log Match"
	if form.editMatchID != "" {
		title = "✏️ Edit Match"
	}
	teams := sortedTeams(draft.Teams)

	switch form.step {
	case "teamA":
		var rows [][]telegram.InlineKeyboardButton
		for _, t := range teams {
			rows = append(rows, telegram.Row(telegram.Btn(fitball.TeamHeading(t.Number), "mf:ta:"+shortID(t.ID))))
		}
		rows = append(rows, telegram.Row(telegram.Btn("✖ Cancel", "mf:cancel")))
		b.render(ctx, target, fmt.Sprintf("<b>%s</b>\n\nStep 1: Select <b>Team A</b>:", title), telegram.Keyboard(rows...))

	case "teamB":
		var rows [][]telegram.InlineKeyboardButton
		for _, t := range teams {
			if t.ID == form.teamAID {
				continue
			}
			rows = append(rows, telegram.Row(telegram.Btn(fitball.TeamHeading(t.Number), "mf:tb:"+shortID(t.ID))))
		}
		rows = append(rows, telegram.Row(
			telegram.Btn("⬅️ Change Team A", "mf:step:teamA"),
			telegram.Btn("✖ Cancel", "mf:cancel"),
		))
		text := fmt.Sprintf("<b>%s</b>\nTeam A: <b>%s</b>\n\nStep 2: Select <b>Team B</b>:",
			title, esc(fitball.TeamShortLabel(form.teamANum)))
		b.render(ctx, target, text, telegram.Keyboard(rows...))

	case "score":
		labelA := fitball.TeamShortLabel(form.teamANum)
		labelB := fitball.TeamShortLabel(form.teamBNum)
		assignedA := sumMap(form.scorersA)
		assignedB := sumMap(form.scorersB)

		var sb strings.Builder
		fmt.Fprintf(&sb, "<b>%s</b>\n\n", title)
		fmt.Fprintf(&sb, "<b>%s  %d – %d  %s</b>\n", esc(labelA), form.scoreA, form.scoreB, esc(labelB))
		if assignedA > 0 || assignedB > 0 {
			fmt.Fprintf(&sb, "<i>Scorers assigned: %d/%d and %d/%d</i>\n", assignedA, form.scoreA, assignedB, form.scoreB)
		}
		sb.WriteString("\nAdjust scores with buttons below, or type a score like <code>3 2</code> or <code>3-2</code>:")

		var rows [][]telegram.InlineKeyboardButton
		rows = append(rows, telegram.Row(
			telegram.Btn("➖ A", "mf:sc:a:-1"),
			telegram.Btn(fmt.Sprintf("Team %s: %d", fitball.TeamLetter(form.teamANum), form.scoreA), "noop"),
			telegram.Btn("➕ A", "mf:sc:a:1"),
		))
		rows = append(rows, telegram.Row(
			telegram.Btn("➖ B", "mf:sc:b:-1"),
			telegram.Btn(fmt.Sprintf("Team %s: %d", fitball.TeamLetter(form.teamBNum), form.scoreB), "noop"),
			telegram.Btn("➕ B", "mf:sc:b:1"),
		))
		if form.scoreA > 0 || form.scoreB > 0 {
			rows = append(rows, telegram.Row(telegram.Btn("🎯 Assign Goal Scorers (Optional)", "mf:step:scorers")))
		}
		rows = append(rows, telegram.Row(telegram.Btn("💾 Save Match", "mf:save")))
		var nav []telegram.InlineKeyboardButton
		if len(teams) > 2 {
			nav = append(nav, telegram.Btn("🔄 Change Teams", "mf:step:teamA"))
		}
		nav = append(nav, telegram.Btn("✖ Cancel", "mf:cancel"))
		rows = append(rows, nav)

		b.render(ctx, target, sb.String(), telegram.Keyboard(rows...))

	case "scorers":
		b.renderMatchScorersStep(ctx, target, draft, form)
	}
}

func (b *Bot) renderMatchScorersStep(ctx context.Context, target uiTarget, draft fitball.DraftResult, form *matchFormState) {
	activeTeamID := form.teamAID
	activeTeamNum := form.teamANum
	activeScore := form.scoreA
	activeMap := form.scorersA
	otherMap := form.scorersB
	if form.scorerSide == 1 {
		activeTeamID = form.teamBID
		activeTeamNum = form.teamBNum
		activeScore = form.scoreB
		activeMap = form.scorersB
		otherMap = form.scorersA
	}

	assigned := sumMap(activeMap)
	remaining := activeScore - assigned

	// Candidate players: own team first, or all drafted players if toggled.
	type candidate struct {
		player  fitball.SnapshotPlayer
		teamNum int
	}
	var candidates []candidate
	for _, t := range sortedTeams(draft.Teams) {
		if !form.showAllPlayers && t.ID != activeTeamID {
			continue
		}
		for _, p := range t.Players {
			candidates = append(candidates, candidate{player: p, teamNum: t.Number})
		}
	}

	totalPages := (len(candidates) + scorersPerPage - 1) / scorersPerPage
	if totalPages == 0 {
		totalPages = 1
	}
	page := form.scorerPage
	if page < 0 {
		page = 0
	}
	if page >= totalPages {
		page = totalPages - 1
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "🎯 <b>Assign Goal Scorers</b>\n")
	fmt.Fprintf(&sb, "Score: <b>Team %s %d – %d Team %s</b>\n\n",
		fitball.TeamLetter(form.teamANum), form.scoreA, form.scoreB, fitball.TeamLetter(form.teamBNum))
	fmt.Fprintf(&sb, "Editing: <b>%s</b>\n", esc(fitball.TeamShortLabel(activeTeamNum)))
	fmt.Fprintf(&sb, "Assigned: <b>%d / %d</b>", assigned, activeScore)
	if remaining > 0 {
		fmt.Fprintf(&sb, " <i>(%d unassigned)</i>", remaining)
	}
	sb.WriteString("\n\nTap a player to add +1 goal (tap ➖ to remove):")

	var rows [][]telegram.InlineKeyboardButton
	// Side switcher tabs.
	tabA := fmt.Sprintf("Team %s (%d/%d)", fitball.TeamLetter(form.teamANum), sumMap(form.scorersA), form.scoreA)
	tabB := fmt.Sprintf("Team %s (%d/%d)", fitball.TeamLetter(form.teamBNum), sumMap(form.scorersB), form.scoreB)
	if form.scorerSide == 0 {
		tabA = "▸ " + tabA
	} else {
		tabB = "▸ " + tabB
	}
	rows = append(rows, telegram.Row(
		telegram.Btn(tabA, "mf:side:0"),
		telegram.Btn(tabB, "mf:side:1"),
	))

	start := page * scorersPerPage
	end := start + scorersPerPage
	if end > len(candidates) {
		end = len(candidates)
	}
	for _, c := range candidates[start:end] {
		pid := c.player.PlayerID
		goals := activeMap[pid]
		blockedOther := otherMap[pid] > 0

		nameLbl := truncate(c.player.Name, 16)
		if c.teamNum != activeTeamNum {
			nameLbl += fmt.Sprintf(" (T-%s)", fitball.TeamLetter(c.teamNum))
		}
		if blockedOther {
			rows = append(rows, telegram.Row(telegram.Btn("🚫 "+nameLbl+" (other side)", "noop")))
			continue
		}
		if goals > 0 {
			rows = append(rows, telegram.Row(
				telegram.Btn("➖", "mf:gs:"+shortID(pid)+":-1"),
				telegram.Btn(fmt.Sprintf("%s ×%d", nameLbl, goals), "mf:gs:"+shortID(pid)+":1"),
				telegram.Btn("➕", "mf:gs:"+shortID(pid)+":1"),
			))
		} else {
			rows = append(rows, telegram.Row(
				telegram.Btn("➕ "+nameLbl, "mf:gs:"+shortID(pid)+":1"),
			))
		}
	}

	if totalPages > 1 {
		var nav []telegram.InlineKeyboardButton
		if page > 0 {
			nav = append(nav, telegram.Btn("⬅️ Prev", fmt.Sprintf("mf:spg:%d", page-1)))
		}
		nav = append(nav, telegram.Btn(fmt.Sprintf("%d / %d", page+1, totalPages), "noop"))
		if page+1 < totalPages {
			nav = append(nav, telegram.Btn("Next ➡️", fmt.Sprintf("mf:spg:%d", page+1)))
		}
		rows = append(rows, nav)
	}

	toggleGuestLabel := "👥 Include Other Teams' Players"
	if form.showAllPlayers {
		toggleGuestLabel = "👤 Show Only This Team's Players"
	}
	rows = append(rows, telegram.Row(telegram.Btn(toggleGuestLabel, "mf:allp")))
	rows = append(rows, telegram.Row(
		telegram.Btn("⬅️ Score", "mf:step:score"),
		telegram.Btn("💾 Save Match", "mf:save"),
	))
	rows = append(rows, telegram.Row(telegram.Btn("✖ Cancel", "mf:cancel")))

	b.render(ctx, target, sb.String(), telegram.Keyboard(rows...))
}

func (b *Bot) handleMatchScoreTextInput(ctx context.Context, target uiTarget, text string) {
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	form := sess.matchForm
	sess.mu.Unlock()
	if form == nil {
		b.showHistoryList(ctx, target, 0)
		return
	}

	cleaned := strings.NewReplacer("-", " ", ":", " ", ",", " ").Replace(strings.TrimSpace(text))
	fields := strings.Fields(cleaned)
	if len(fields) != 2 {
		b.render(ctx, target, "⚠️ Send two whole numbers (0–99), e.g. <code>3 2</code> or <code>3-2</code>.",
			telegram.Keyboard(telegram.Row(telegram.Btn("✖ Cancel", "mf:cancel"))))
		return
	}
	a, errA := strconv.Atoi(fields[0])
	bScore, errB := strconv.Atoi(fields[1])
	if errA != nil || errB != nil || a < 0 || a > 99 || bScore < 0 || bScore > 99 {
		b.render(ctx, target, "⚠️ Scores must be whole numbers from 0 to 99.",
			telegram.Keyboard(telegram.Row(telegram.Btn("✖ Cancel", "mf:cancel"))))
		return
	}

	draft, err := b.api.GetDraft(ctx, form.draftID)
	if err != nil {
		b.renderError(ctx, target, "Could not load draft", err, "hi:list:0")
		return
	}

	sess.mu.Lock()
	form.scoreA = a
	form.scoreB = bScore
	trimScorersToScore(form.scorersA, form.scoreA)
	trimScorersToScore(form.scorersB, form.scoreB)
	sess.mu.Unlock()

	b.renderMatchForm(ctx, target, draft, form)
}

func (b *Bot) routeMatchFormCallback(ctx context.Context, target uiTarget, parts []string) (string, bool) {
	if len(parts) < 2 {
		return "", false
	}
	sess := b.sessionFor(target.chatID, target.userID)

	switch parts[1] {
	case "new":
		if len(parts) >= 3 {
			b.startNewMatchForm(ctx, target, parts[2])
		}
		return "", false
	case "edit":
		if len(parts) >= 3 {
			b.startEditMatchForm(ctx, target, parts[2])
		}
		return "", false
	case "cancel":
		sess.mu.Lock()
		draftID := sess.activeDraftID
		if sess.matchForm != nil && sess.matchForm.draftID != "" {
			draftID = sess.matchForm.draftID
		}
		sess.matchForm = nil
		sess.inputMode = ""
		sess.mu.Unlock()
		if draftID != "" {
			b.showMatchesSession(ctx, target, draftID)
		} else {
			b.showHistoryList(ctx, target, 0)
		}
		return "Cancelled", false
	}

	sess.mu.Lock()
	form := sess.matchForm
	sess.mu.Unlock()
	if form == nil {
		b.showHistoryList(ctx, target, 0)
		return "Session expired", false
	}

	draft, err := b.api.GetDraft(ctx, form.draftID)
	if err != nil {
		b.renderError(ctx, target, "Could not load draft", err, "hi:list:0")
		return "", false
	}

	switch parts[1] {
	case "ta":
		if len(parts) < 3 {
			return "", false
		}
		for _, t := range draft.Teams {
			if t.ID == parts[2] || strings.HasPrefix(t.ID, parts[2]) {
				sess.mu.Lock()
				form.teamAID = t.ID
				form.teamANum = t.Number
				if form.teamBID == t.ID {
					form.teamBID = ""
					form.teamBNum = 0
				}
				form.step = "teamB"
				sess.inputMode = ""
				sess.mu.Unlock()
				break
			}
		}
		b.renderMatchForm(ctx, target, draft, form)
	case "tb":
		if len(parts) < 3 {
			return "", false
		}
		for _, t := range draft.Teams {
			if (t.ID == parts[2] || strings.HasPrefix(t.ID, parts[2])) && t.ID != form.teamAID {
				sess.mu.Lock()
				form.teamBID = t.ID
				form.teamBNum = t.Number
				form.step = "score"
				sess.inputMode = "match_score"
				sess.mu.Unlock()
				break
			}
		}
		b.renderMatchForm(ctx, target, draft, form)
	case "step":
		if len(parts) < 3 {
			return "", false
		}
		sess.mu.Lock()
		form.step = parts[2]
		if form.step == "score" {
			sess.inputMode = "match_score"
		} else {
			sess.inputMode = ""
		}
		if form.step == "scorers" {
			// Default to a side with > 0 goals if side A has 0.
			if form.scoreA == 0 && form.scoreB > 0 {
				form.scorerSide = 1
			} else {
				form.scorerSide = 0
			}
			form.scorerPage = 0
		}
		sess.mu.Unlock()
		b.renderMatchForm(ctx, target, draft, form)
	case "sc":
		if len(parts) < 4 {
			return "", false
		}
		delta, _ := strconv.Atoi(parts[3])
		sess.mu.Lock()
		if parts[2] == "a" {
			form.scoreA = clamp(form.scoreA+delta, 0, 99)
			trimScorersToScore(form.scorersA, form.scoreA)
		} else {
			form.scoreB = clamp(form.scoreB+delta, 0, 99)
			trimScorersToScore(form.scorersB, form.scoreB)
		}
		sess.mu.Unlock()
		b.renderMatchForm(ctx, target, draft, form)
	case "side":
		if len(parts) < 3 {
			return "", false
		}
		side, _ := strconv.Atoi(parts[2])
		if side != 0 && side != 1 {
			return "", false
		}
		sess.mu.Lock()
		form.scorerSide = side
		form.scorerPage = 0
		sess.mu.Unlock()
		b.renderMatchForm(ctx, target, draft, form)
	case "spg":
		if len(parts) < 3 {
			return "", false
		}
		pg, _ := strconv.Atoi(parts[2])
		sess.mu.Lock()
		form.scorerPage = pg
		sess.mu.Unlock()
		b.renderMatchForm(ctx, target, draft, form)
	case "allp":
		sess.mu.Lock()
		form.showAllPlayers = !form.showAllPlayers
		form.scorerPage = 0
		sess.mu.Unlock()
		b.renderMatchForm(ctx, target, draft, form)
	case "gs":
		if len(parts) < 4 {
			return "", false
		}
		prefix := parts[2]
		delta, _ := strconv.Atoi(parts[3])
		pid := findDraftPlayerID(draft, prefix)
		if pid == "" {
			return "Player not found", true
		}
		sess.mu.Lock()
		activeMap := form.scorersA
		otherMap := form.scorersB
		maxScore := form.scoreA
		if form.scorerSide == 1 {
			activeMap = form.scorersB
			otherMap = form.scorersA
			maxScore = form.scoreB
		}
		if otherMap[pid] > 0 {
			sess.mu.Unlock()
			return "Player already scored for the other side", true
		}
		if delta > 0 && sumMap(activeMap)+delta > maxScore {
			sess.mu.Unlock()
			return fmt.Sprintf("Cannot exceed team score (%d)", maxScore), true
		}
		next := activeMap[pid] + delta
		if next <= 0 {
			delete(activeMap, pid)
		} else {
			activeMap[pid] = next
		}
		sess.mu.Unlock()
		b.renderMatchForm(ctx, target, draft, form)
	case "save":
		input := buildMatchInput(form)
		var saveErr error
		if form.editMatchID != "" {
			_, saveErr = b.api.ReplaceMatch(ctx, form.draftID, form.editMatchID, input)
		} else {
			_, saveErr = b.api.CreateMatch(ctx, form.draftID, input)
		}
		if saveErr != nil {
			b.renderError(ctx, target, "Could not save match", saveErr, "mf:step:score")
			return "Validation error", false
		}
		draftID := form.draftID
		sess.mu.Lock()
		sess.matchForm = nil
		sess.inputMode = ""
		sess.mu.Unlock()
		b.showMatchesSession(ctx, target, draftID)
		return "Match saved!", false
	}
	return "", false
}

func buildMatchInput(form *matchFormState) fitball.MatchInput {
	return fitball.MatchInput{
		Sides: []fitball.MatchSideInput{
			{
				TeamID:  form.teamAID,
				Score:   form.scoreA,
				Scorers: mapToScorers(form.scorersA),
			},
			{
				TeamID:  form.teamBID,
				Score:   form.scoreB,
				Scorers: mapToScorers(form.scorersB),
			},
		},
	}
}

func mapToScorers(m map[string]int) []fitball.ScorerInput {
	out := make([]fitball.ScorerInput, 0, len(m))
	for pid, g := range m {
		if g > 0 {
			out = append(out, fitball.ScorerInput{PlayerID: pid, Goals: g})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PlayerID < out[j].PlayerID })
	return out
}

func findDraftPlayerID(draft fitball.DraftResult, prefix string) string {
	for _, t := range draft.Teams {
		for _, p := range t.Players {
			if p.PlayerID == prefix || strings.HasPrefix(p.PlayerID, prefix) {
				return p.PlayerID
			}
		}
	}
	return ""
}

func sortedTeams(teams []fitball.Team) []fitball.Team {
	cp := append([]fitball.Team(nil), teams...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Number < cp[j].Number })
	return cp
}

func sumMap(m map[string]int) int {
	total := 0
	for _, v := range m {
		total += v
	}
	return total
}

func trimScorersToScore(m map[string]int, score int) {
	if sumMap(m) <= score {
		return
	}
	// If score dropped below assigned goals, clear excess deterministically.
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	excess := sumMap(m) - score
	for _, k := range keys {
		if excess <= 0 {
			break
		}
		if m[k] <= excess {
			excess -= m[k]
			delete(m, k)
		} else {
			m[k] -= excess
			excess = 0
		}
	}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
