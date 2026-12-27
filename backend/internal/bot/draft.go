package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"fitball/internal/fitball"
	"fitball/internal/telegram"
)

const draftPlayersPerPage = 10

func (b *Bot) ensureDraftState(sess *userSession, players []fitball.Player) *draftSessionState {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.draft == nil {
		sess.draft = &draftSessionState{selected: make(map[string]bool)}
	}
	if !sess.draft.initialized {
		for _, p := range players {
			sess.draft.selected[p.ID] = true
		}
		sess.draft.initialized = true
	} else {
		// Prune any IDs no longer in the pool.
		inPool := make(map[string]bool, len(players))
		for _, p := range players {
			inPool[p.ID] = true
		}
		for id := range sess.draft.selected {
			if !inPool[id] {
				delete(sess.draft.selected, id)
			}
		}
	}
	return sess.draft
}

func effectiveTeamCount(override, savedDefault, selectedCount int) int {
	if selectedCount < 2 {
		return 2
	}
	if override >= 2 && override <= selectedCount {
		return override
	}
	if savedDefault >= 2 && savedDefault <= selectedCount {
		return savedDefault
	}
	return 2
}

func (b *Bot) showDraftConfig(ctx context.Context, target uiTarget) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load players", err, "m:home")
		return
	}
	savedDefault, err := b.api.GetTeamCount(ctx)
	if err != nil {
		savedDefault = 2
	}

	sess := b.sessionFor(target.chatID, target.userID)
	st := b.ensureDraftState(sess, players)
	views := fitball.BuildPlayerViews(players)

	sess.mu.Lock()
	selectedCopy := make(map[string]bool, len(st.selected))
	for k, v := range st.selected {
		if v {
			selectedCopy[k] = true
		}
	}
	page := st.page
	override := st.teamCount
	hasPreview := st.preview != nil
	sess.mu.Unlock()

	selectedCount := 0
	for _, v := range views {
		if selectedCopy[v.ID] {
			selectedCount++
		}
	}
	teamCount := effectiveTeamCount(override, savedDefault, selectedCount)

	totalPages := (len(views) + draftPlayersPerPage - 1) / draftPlayersPerPage
	if totalPages == 0 {
		totalPages = 1
	}
	if page < 0 {
		page = 0
	}
	if page >= totalPages {
		page = totalPages - 1
	}

	var sb strings.Builder
	sb.WriteString("⚡ <b>Draft Builder</b>\n\n")
	fmt.Fprintf(&sb, "Selected players: <b>%d / %d</b>\n", selectedCount, len(views))
	defaultBadge := ""
	if teamCount == savedDefault && savedDefault >= 2 && savedDefault <= selectedCount {
		defaultBadge = " <i>(Default)</i>"
	}
	fmt.Fprintf(&sb, "Number of teams: <b>%d</b>%s\n", teamCount, defaultBadge)

	if selectedCount < 2 {
		sb.WriteString("\n⚠️ <i>At least 2 players must be selected to generate teams.</i>\n")
	} else {
		fmt.Fprintf(&sb, "Split: <b>%s</b>\n", esc(fitball.SizeDistribution(selectedCount, teamCount)))
		if savedDefault > selectedCount {
			fmt.Fprintf(&sb, "<i>Note: Saved default (%d) exceeds selected players; using %d locally.</i>\n", savedDefault, teamCount)
		}
	}

	if len(views) == 0 {
		sb.WriteString("\nNo players in pool yet. Add players first.")
	} else {
		sb.WriteString("\nTap players below to toggle participation:")
	}

	var rows [][]telegram.InlineKeyboardButton
	if len(views) > 0 {
		start := page * draftPlayersPerPage
		end := start + draftPlayersPerPage
		if end > len(views) {
			end = len(views)
		}
		slice := views[start:end]
		for i := 0; i < len(slice); i += 2 {
			r := []telegram.InlineKeyboardButton{draftPlayerToggleBtn(slice[i], selectedCopy[slice[i].ID])}
			if i+1 < len(slice) {
				r = append(r, draftPlayerToggleBtn(slice[i+1], selectedCopy[slice[i+1].ID]))
			}
			rows = append(rows, r)
		}
		if totalPages > 1 {
			var nav []telegram.InlineKeyboardButton
			if page > 0 {
				nav = append(nav, telegram.Btn("⬅️ Prev", fmt.Sprintf("dr:pg:%d", page-1)))
			}
			nav = append(nav, telegram.Btn(fmt.Sprintf("%d / %d", page+1, totalPages), "noop"))
			if page+1 < totalPages {
				nav = append(nav, telegram.Btn("Next ➡️", fmt.Sprintf("dr:pg:%d", page+1)))
			}
			rows = append(rows, nav)
		}
		rows = append(rows, telegram.Row(
			telegram.Btn("✅ Select All", "dr:all"),
			telegram.Btn("📋 Present", "dr:present"),
			telegram.Btn("⬜ Clear All", "dr:none"),
		))
	}

	if selectedCount >= 2 {
		tcRow := []telegram.InlineKeyboardButton{}
		if teamCount > 2 {
			tcRow = append(tcRow, telegram.Btn("➖ Teams", fmt.Sprintf("dr:tc:%d", teamCount-1)))
		}
		tcRow = append(tcRow, telegram.Btn(fmt.Sprintf("Teams: %d", teamCount), "noop"))
		if teamCount < selectedCount {
			tcRow = append(tcRow, telegram.Btn("➕ Teams", fmt.Sprintf("dr:tc:%d", teamCount+1)))
		}
		rows = append(rows, tcRow)

		rows = append(rows, telegram.Row(
			telegram.Btn("🎲 Generate Teams", "dr:gen"),
		))
		rows = append(rows, telegram.Row(
			telegram.Btn("📊 Seed Breakdown", "dr:seeds"),
			telegram.Btn("💾 Save Default", fmt.Sprintf("dr:def:%d", teamCount)),
		))
	}

	if hasPreview {
		rows = append(rows, telegram.Row(telegram.Btn("👀 View Current Preview", "dr:show")))
	}

	rows = append(rows, telegram.Row(
		telegram.Btn("👥 Players", "pl:list:0"),
		telegram.Btn("🏠 Menu", "m:home"),
	))

	b.render(ctx, target, sb.String(), telegram.Keyboard(rows...))
}

func draftPlayerToggleBtn(v fitball.PlayerView, on bool) telegram.InlineKeyboardButton {
	mark := "⬜"
	if on {
		mark = "✅"
	}
	return telegram.Btn(
		fmt.Sprintf("%s %s (%.1f)", mark, truncate(v.Name, 12), v.Overall),
		"dr:tog:"+shortID(v.ID),
	)
}

func (b *Bot) showSeedBreakdown(ctx context.Context, target uiTarget) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load players", err, "dr:cfg")
		return
	}
	savedDefault, _ := b.api.GetTeamCount(ctx)
	sess := b.sessionFor(target.chatID, target.userID)
	st := b.ensureDraftState(sess, players)

	views := fitball.BuildPlayerViews(players)
	sess.mu.Lock()
	var selected []fitball.PlayerView
	for _, v := range views {
		if st.selected[v.ID] {
			selected = append(selected, v)
		}
	}
	override := st.teamCount
	sess.mu.Unlock()

	if len(selected) < 2 {
		b.render(ctx, target, "⚠️ Select at least 2 players to view the seed breakdown.",
			telegram.Keyboard(telegram.Row(telegram.Btn("⬅️ Back to Draft Config", "dr:cfg"))))
		return
	}
	teamCount := effectiveTeamCount(override, savedDefault, len(selected))
	bd := fitball.BuildSeedBreakdown(selected, teamCount)

	var sb strings.Builder
	fmt.Fprintf(&sb, "📊 <b>Seed Breakdown</b> (%d players → %d teams)\n", len(selected), teamCount)
	fmt.Fprintf(&sb, "<i>%d complete seed(s) of %d", bd.Q, teamCount)
	if bd.R > 0 {
		fmt.Fprintf(&sb, " + %d remainder player(s)", bd.R)
	}
	sb.WriteString("</i>\n")

	for _, tier := range bd.Complete {
		fmt.Fprintf(&sb, "\n<b>Seed %d</b> (avg %.1f):\n", tier.SeedNumber, tier.Average)
		for _, m := range tier.Members {
			fmt.Fprintf(&sb, "  %s %s — <code>%.1f</code>\n", fitball.RatingEmoji(m.Overall), esc(m.Name), m.Overall)
		}
	}
	if bd.Remainder != nil {
		fmt.Fprintf(&sb, "\n<b>Remainder</b> (avg %.1f):\n", bd.Remainder.Average)
		for _, m := range bd.Remainder.Members {
			fmt.Fprintf(&sb, "  %s %s — <code>%.1f</code>\n", fitball.RatingEmoji(m.Overall), esc(m.Name), m.Overall)
		}
	}

	kb := telegram.Keyboard(
		telegram.Row(telegram.Btn("🎲 Generate Teams", "dr:gen")),
		telegram.Row(telegram.Btn("⬅️ Back to Draft Config", "dr:cfg")),
	)
	b.render(ctx, target, sb.String(), kb)
}

func (b *Bot) generateDraftPreview(ctx context.Context, target uiTarget) (string, bool) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load players", err, "dr:cfg")
		return "Error", false
	}
	savedDefault, _ := b.api.GetTeamCount(ctx)
	sess := b.sessionFor(target.chatID, target.userID)
	st := b.ensureDraftState(sess, players)

	views := fitball.BuildPlayerViews(players)
	sess.mu.Lock()
	var ids []string
	for _, v := range views {
		if st.selected[v.ID] {
			ids = append(ids, v.ID)
		}
	}
	override := st.teamCount
	sess.mu.Unlock()

	if len(ids) < 2 {
		return "Select at least 2 players first", true
	}
	tc := effectiveTeamCount(override, savedDefault, len(ids))
	preview, err := b.api.PreviewDraft(ctx, fitball.PreviewDraftRequest{
		PlayerIDs: ids,
		TeamCount: &tc,
	})
	if err != nil {
		b.renderError(ctx, target, "Could not generate teams", err, "dr:cfg")
		return "Failed", false
	}

	sess.mu.Lock()
	st.preview = &preview
	st.saved = nil
	sess.mu.Unlock()

	b.renderDraftResultView(ctx, target, players)
	return "Teams generated!", false
}

func (b *Bot) renderDraftResultView(ctx context.Context, target uiTarget, pool []fitball.Player) {
	if pool == nil {
		pool, _ = b.api.ListPlayers(ctx)
	}
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	var preview *fitball.DraftPreview
	var saved *fitball.DraftResult
	if sess.draft != nil {
		preview = sess.draft.preview
		saved = sess.draft.saved
	}
	sess.mu.Unlock()

	if preview == nil && saved == nil {
		b.showDraftConfig(ctx, target)
		return
	}

	var result fitball.DraftResult
	if saved != nil {
		result = *saved
	} else {
		result = fitball.PreviewAsDraftResult(*preview)
	}

	var totals []float64
	var sizes []int
	for _, t := range result.Teams {
		totals = append(totals, t.TotalStrength)
		sizes = append(sizes, len(t.Players))
	}
	metrics := fitball.ComputeDraftMetrics(result.TeamCount, totals, sizes)
	displayIDs := fitball.DisplayIDMap(pool)
	seedLabels := fitball.DraftSeedLabels(result.TeamCount, result.Teams)

	var sb strings.Builder
	if saved != nil {
		sb.WriteString("✅ <b>Draft Saved to History</b>\n")
		fmt.Fprintf(&sb, "<i>Saved: %s UTC</i>\n", fitball.FormatUTC(saved.CreatedAt))
	} else {
		sb.WriteString("🎲 <b>Draft Preview — Not Saved</b>\n")
	}

	fmt.Fprintf(&sb, "Teams: <b>%d</b> • Players: <b>%d</b> (%s)\n", result.TeamCount, metrics.TotalPlayers, esc(metrics.SizeDistribution))
	fmt.Fprintf(&sb, "Seed Tiers: <b>%s</b>\n", esc(metrics.SeedTierSummary))
	if preview != nil {
		gapNote := "within 1.0"
		if !preview.BalanceWithinLimit {
			gapNote = "1.0 target not reachable"
		}
		fmt.Fprintf(&sb, "Balance Gap: <b>%.1f</b> <i>(%s)</i>\n", preview.BalanceGap, gapNote)
	}
	balNote := ""
	if metrics.BalanceLabel != "" {
		balNote = " — " + metrics.BalanceLabel
	}
	fmt.Fprintf(&sb, "Max Variance: <b>%.1f</b> (min %.1f, max %.1f)%s\n\n",
		metrics.Variance, metrics.MinTeamStrength, metrics.MaxTeamStrength, esc(balNote))

	sb.WriteString(formatTeamsHTML(result, displayIDs, seedLabels, true))

	var rows [][]telegram.InlineKeyboardButton
	if saved == nil {
		rows = append(rows, telegram.Row(
			telegram.Btn("💾 Save Draft", "dr:save"),
			telegram.Btn("🎲 Generate Again", "dr:gen"),
		))
	} else {
		rows = append(rows, telegram.Row(
			telegram.Btn("⚽ Matches & Standings", "ma:view:"+shortID(saved.ID)),
			telegram.Btn("🎲 New Draft", "dr:gen"),
		))
	}
	rows = append(rows, telegram.Row(
		telegram.Btn("📤 Share Lineup", "dr:share"),
		telegram.Btn("📄 Export CSV", "dr:csv"),
	))
	rows = append(rows, telegram.Row(
		telegram.Btn("⚙️ Draft Config", "dr:cfg"),
		telegram.Btn("📜 History", "hi:list:0"),
		telegram.Btn("🏠 Menu", "m:home"),
	))

	b.render(ctx, target, sb.String(), telegram.Keyboard(rows...))
}

func (b *Bot) routeDraftCallback(ctx context.Context, target uiTarget, parts []string) (string, bool) {
	if len(parts) < 2 {
		b.showDraftConfig(ctx, target)
		return "", false
	}
	sess := b.sessionFor(target.chatID, target.userID)

	switch parts[1] {
	case "cfg":
		b.showDraftConfig(ctx, target)
	case "pg":
		page := 0
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		sess.mu.Lock()
		if sess.draft != nil {
			sess.draft.page = page
		}
		sess.mu.Unlock()
		b.showDraftConfig(ctx, target)
	case "tog":
		if len(parts) < 3 {
			return "", false
		}
		players, err := b.api.ListPlayers(ctx)
		if err != nil {
			b.renderError(ctx, target, "Failed to load players", err, "dr:cfg")
			return "", false
		}
		st := b.ensureDraftState(sess, players)
		if p, ok := findPlayerByPrefix(players, parts[2]); ok {
			sess.mu.Lock()
			st.selected[p.ID] = !st.selected[p.ID]
			sess.mu.Unlock()
		}
		b.showDraftConfig(ctx, target)
	case "all":
		players, err := b.api.ListPlayers(ctx)
		if err != nil {
			b.renderError(ctx, target, "Failed to load players", err, "dr:cfg")
			return "", false
		}
		st := b.ensureDraftState(sess, players)
		sess.mu.Lock()
		for _, p := range players {
			st.selected[p.ID] = true
		}
		sess.mu.Unlock()
		b.showDraftConfig(ctx, target)
		return "All players selected", false
	case "none":
		players, err := b.api.ListPlayers(ctx)
		if err != nil {
			b.renderError(ctx, target, "Failed to load players", err, "dr:cfg")
			return "", false
		}
		st := b.ensureDraftState(sess, players)
		sess.mu.Lock()
		st.selected = make(map[string]bool)
		st.initialized = true
		sess.mu.Unlock()
		b.showDraftConfig(ctx, target)
		return "Selection cleared", false
	case "tc":
		if len(parts) < 3 {
			return "", false
		}
		tc, err := strconv.Atoi(parts[2])
		if err != nil || tc < 2 {
			return "Invalid team count", true
		}
		sess.mu.Lock()
		if sess.draft == nil {
			sess.draft = &draftSessionState{selected: make(map[string]bool)}
		}
		sess.draft.teamCount = tc
		sess.mu.Unlock()
		b.showDraftConfig(ctx, target)
	case "def":
		if len(parts) < 3 {
			return "", false
		}
		tc, err := strconv.Atoi(parts[2])
		if err != nil {
			return "Invalid team count", true
		}
		updated, err := b.api.UpdateTeamCount(ctx, tc)
		if err != nil {
			return formatAPIError(err), true
		}
		b.showDraftConfig(ctx, target)
		return fmt.Sprintf("Default team count saved: %d", updated), false
	case "seeds":
		b.showSeedBreakdown(ctx, target)
	case "present":
		return b.loadPresentIntoDraft(ctx, target)
	case "gen":
		return b.generateDraftPreview(ctx, target)
	case "show":
		b.renderDraftResultView(ctx, target, nil)
	case "save":
		sess.mu.Lock()
		var preview *fitball.DraftPreview
		if sess.draft != nil {
			preview = sess.draft.preview
		}
		sess.mu.Unlock()
		if preview == nil {
			b.showDraftConfig(ctx, target)
			return "No active preview to save", true
		}
		saved, err := b.api.SaveDraft(ctx, fitball.SaveRequestOf(*preview))
		if err != nil {
			b.renderError(ctx, target, "Could not save draft", err, "dr:show")
			return "Save failed", false
		}
		sess.mu.Lock()
		if sess.draft != nil {
			sess.draft.saved = &saved
		}
		sess.activeDraftID = saved.ID
		sess.mu.Unlock()
		b.renderDraftResultView(ctx, target, nil)
		return "Draft saved to history!", false
	case "share":
		sess.mu.Lock()
		var preview *fitball.DraftPreview
		var saved *fitball.DraftResult
		if sess.draft != nil {
			preview = sess.draft.preview
			saved = sess.draft.saved
		}
		sess.mu.Unlock()
		if preview == nil && saved == nil {
			return "No draft to share", true
		}
		title := "Fitball Teams (Preview)"
		var result fitball.DraftResult
		if saved != nil {
			title = "Fitball Teams"
			result = *saved
		} else {
			result = fitball.PreviewAsDraftResult(*preview)
		}
		_, _ = b.tg.SendMessage(ctx, target.chatID, formatShareableTeams(title, result), nil)
		return "Shareable lineup sent!", false
	case "csv":
		sess.mu.Lock()
		var preview *fitball.DraftPreview
		var saved *fitball.DraftResult
		if sess.draft != nil {
			preview = sess.draft.preview
			saved = sess.draft.saved
		}
		sess.mu.Unlock()
		if preview == nil && saved == nil {
			return "No draft to export", true
		}
		pool, _ := b.api.ListPlayers(ctx)
		displayIDs := fitball.DisplayIDMap(pool)
		title := "Draft Preview — Not Saved"
		var result fitball.DraftResult
		if saved != nil {
			title = "Saved Draft"
			result = *saved
		} else {
			result = fitball.PreviewAsDraftResult(*preview)
		}
		filename, csvBytes := fitball.DraftCSV(title, result, func(id string) string { return displayIDs[id] }, nil)
		if err := b.tg.SendDocument(ctx, target.chatID, filename, csvBytes, "📄 <b>Fitball Draft CSV</b>"); err != nil {
			return "CSV export failed", true
		}
		return "CSV sent!", false
	}
	return "", false
}
