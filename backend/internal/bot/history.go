package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"fitball/internal/fitball"
	"fitball/internal/telegram"
)

const historyPerPage = 6

func (b *Bot) showHistoryList(ctx context.Context, target uiTarget, page int) {
	entries, err := b.api.ListDrafts(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load draft history", err, "m:home")
		return
	}
	players, _ := b.api.ListPlayers(ctx)

	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	sess.historyPage = page
	sess.mu.Unlock()

	titleNums := fitball.DraftTitleNumbers(entries)

	totalPages := (len(entries) + historyPerPage - 1) / historyPerPage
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
	sb.WriteString("📜 <b>Draft History</b>\n")
	fmt.Fprintf(&sb, "Saved drafts: <b>%d</b> • Active pool: <b>%d players</b>\n", len(entries), len(players))
	if len(entries) > 0 {
		fmt.Fprintf(&sb, "Last generated: <b>%s UTC</b>\n", fitball.FormatUTC(entries[0].CreatedAt))
	}
	sb.WriteString("<i>Immutable Snapshots Active</i>\n")

	var rows [][]telegram.InlineKeyboardButton
	if len(entries) == 0 {
		sb.WriteString("\nNo drafts have been saved yet. Use <b>⚡ Draft Builder</b> to generate and save teams.")
	} else {
		start := page * historyPerPage
		end := start + historyPerPage
		if end > len(entries) {
			end = len(entries)
		}
		sb.WriteString("\nTap a draft to view teams, rating snapshots, CSV export, or match results:\n")
		for idx, e := range entries[start:end] {
			num := titleNums[e.ID]
			isNewest := start+idx == 0
			var totals []float64
			var sizes []int
			for _, t := range e.Teams {
				totals = append(totals, t.TotalStrength)
				sizes = append(sizes, len(t.Players))
			}
			m := fitball.ComputeDraftMetrics(e.TeamCount, totals, sizes)
			tag := ""
			if isNewest {
				tag = " ★"
			}
			fmt.Fprintf(&sb, "\n• <b>Draft #%03d%s</b> — %s\n  %d teams • %d players • Var: %.1f",
				num, tag, fitball.FormatUTC(e.CreatedAt), e.TeamCount, m.TotalPlayers, m.Variance)

			btnLabel := fmt.Sprintf("Draft #%03d%s • %dT / %dP (%s)",
				num, tag, e.TeamCount, m.TotalPlayers, e.CreatedAt.UTC().Format("Jan 02"))
			rows = append(rows, telegram.Row(telegram.Btn(btnLabel, "hi:view:"+shortID(e.ID))))
		}

		if totalPages > 1 {
			var nav []telegram.InlineKeyboardButton
			if page > 0 {
				nav = append(nav, telegram.Btn("⬅️ Prev", fmt.Sprintf("hi:list:%d", page-1)))
			}
			nav = append(nav, telegram.Btn(fmt.Sprintf("%d / %d", page+1, totalPages), "noop"))
			if page+1 < totalPages {
				nav = append(nav, telegram.Btn("Next ➡️", fmt.Sprintf("hi:list:%d", page+1)))
			}
			rows = append(rows, nav)
		}
	}

	if b.isAdmin(target.userID) {
		rows = append(rows, telegram.Row(
			telegram.Btn("⚡ Draft Builder", "dr:cfg"),
			telegram.Btn("🏠 Menu", "m:home"),
		))
	} else {
		rows = append(rows, telegram.Row(telegram.Btn("🏠 Menu", "m:home")))
	}
	b.render(ctx, target, sb.String(), telegram.Keyboard(rows...))
}

func (b *Bot) resolveDraft(ctx context.Context, prefix string) (fitball.DraftResult, string, error) {
	entries, err := b.api.ListDrafts(ctx)
	if err != nil {
		return fitball.DraftResult{}, "", err
	}
	entry, ok := findDraftEntryByPrefix(entries, prefix)
	if !ok {
		return fitball.DraftResult{}, "", fmt.Errorf("draft not found")
	}
	draft, err := b.api.GetDraft(ctx, entry.ID)
	if err != nil {
		return fitball.DraftResult{}, "", err
	}
	titleNums := fitball.DraftTitleNumbers(entries)
	num := titleNums[entry.ID]
	title := fmt.Sprintf("Draft Result #%03d", num)
	if len(entries) > 0 && entries[0].ID == entry.ID {
		title += " — Current Session"
	}
	return draft, title, nil
}

func (b *Bot) showDraftDetail(ctx context.Context, target uiTarget, draftPrefix string) {
	draft, title, err := b.resolveDraft(ctx, draftPrefix)
	if err != nil {
		b.renderError(ctx, target, "Could not load saved draft", err, "hi:list:0")
		return
	}
	pool, _ := b.api.ListPlayers(ctx)
	matchSession, matchErr := b.api.GetMatchSession(ctx, draft.ID)

	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	sess.activeDraftID = draft.ID
	sess.mu.Unlock()

	var totals []float64
	var sizes []int
	for _, t := range draft.Teams {
		totals = append(totals, t.TotalStrength)
		sizes = append(sizes, len(t.Players))
	}
	metrics := fitball.ComputeDraftMetrics(draft.TeamCount, totals, sizes)
	displayIDs := fitball.DisplayIDMap(pool)
	seedLabels := fitball.DraftSeedLabels(draft.TeamCount, draft.Teams)

	var sb strings.Builder
	fmt.Fprintf(&sb, "📜 <b>%s</b>\n", esc(title))
	fmt.Fprintf(&sb, "<i>Saved %s UTC • Locked Snapshot</i>\n", fitball.FormatUTC(draft.CreatedAt))
	fmt.Fprintf(&sb, "Teams: <b>%d</b> • Players: <b>%d</b> • Total: <b>%.1f</b> • Variance: <b>%.1f</b>\n",
		draft.TeamCount, metrics.TotalPlayers, metrics.TotalPoolStrength, metrics.Variance)
	if matchErr == nil {
		fmt.Fprintf(&sb, "Matches logged: <b>%d</b>\n", len(matchSession.Matches))
	}
	sb.WriteString("\n")
	sb.WriteString(formatTeamsHTML(draft, displayIDs, seedLabels, true))

	sid := shortID(draft.ID)
	matchLabel := "⚽ Matches & Standings"
	if matchErr == nil && len(matchSession.Matches) > 0 {
		matchLabel = fmt.Sprintf("⚽ Matches (%d) & Standings", len(matchSession.Matches))
	}
	secondRow := []telegram.InlineKeyboardButton{
		telegram.Btn("🔍 Rating Snapshots", "hi:snaps:"+sid),
	}
	if b.isAdmin(target.userID) {
		secondRow = append(secondRow, telegram.Btn("➕ Log Match", "mf:new:"+sid))
	}
	kb := telegram.Keyboard(
		telegram.Row(telegram.Btn(matchLabel, "ma:view:"+sid)),
		secondRow,
		telegram.Row(
			telegram.Btn("📤 Share Lineup", "hi:share:"+sid),
			telegram.Btn("📄 Export CSV", "hi:csv:"+sid),
		),
		telegram.Row(
			telegram.Btn("⬅️ History", "hi:list:0"),
			telegram.Btn("🏠 Menu", "m:home"),
		),
	)
	b.render(ctx, target, sb.String(), kb)
}

func (b *Bot) showDraftSnapshotPicker(ctx context.Context, target uiTarget, draftPrefix string) {
	draft, title, err := b.resolveDraft(ctx, draftPrefix)
	if err != nil {
		b.renderError(ctx, target, "Could not load draft", err, "hi:list:0")
		return
	}
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	sess.activeDraftID = draft.ID
	sess.mu.Unlock()

	var players []fitball.SnapshotPlayer
	for _, t := range draft.Teams {
		players = append(players, t.Players...)
	}

	var rows [][]telegram.InlineKeyboardButton
	for i := 0; i < len(players); i += 2 {
		p1 := players[i]
		r := []telegram.InlineKeyboardButton{
			telegram.Btn(
				fmt.Sprintf("%s %s (%.1f)", fitball.RatingEmoji(p1.Overall), truncate(p1.Name, 14), p1.Overall),
				"hi:snap:"+shortID(p1.PlayerID),
			),
		}
		if i+1 < len(players) {
			p2 := players[i+1]
			r = append(r, telegram.Btn(
				fmt.Sprintf("%s %s (%.1f)", fitball.RatingEmoji(p2.Overall), truncate(p2.Name, 14), p2.Overall),
				"hi:snap:"+shortID(p2.PlayerID),
			))
		}
		rows = append(rows, r)
	}
	rows = append(rows, telegram.Row(telegram.Btn("⬅️ Back to Draft", "hi:view:"+shortID(draft.ID))))

	text := fmt.Sprintf("🔍 <b>Rating Snapshots — %s</b>\n\nTap any player to inspect their frozen ratings at draft time and compare with current ratings:", esc(title))
	b.render(ctx, target, text, telegram.Keyboard(rows...))
}

func (b *Bot) showPlayerSnapshotComparison(ctx context.Context, target uiTarget, playerPrefix string) {
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	draftID := sess.activeDraftID
	sess.mu.Unlock()
	if draftID == "" {
		b.showHistoryList(ctx, target, 0)
		return
	}

	draft, title, err := b.resolveDraft(ctx, draftID)
	if err != nil {
		b.renderError(ctx, target, "Could not load draft", err, "hi:list:0")
		return
	}
	var snap *fitball.SnapshotPlayer
	teamNum := 0
	for _, t := range draft.Teams {
		for i := range t.Players {
			if t.Players[i].PlayerID == playerPrefix || strings.HasPrefix(t.Players[i].PlayerID, playerPrefix) {
				snap = &t.Players[i]
				teamNum = t.Number
				break
			}
		}
		if snap != nil {
			break
		}
	}
	if snap == nil {
		b.render(ctx, target, "⚠️ Player not found in this draft snapshot.",
			telegram.Keyboard(telegram.Row(telegram.Btn("⬅️ Back", "hi:snaps:"+shortID(draft.ID)))))
		return
	}

	var current *fitball.Player
	if pool, err := b.api.ListPlayers(ctx); err == nil {
		if p, ok := findPlayerByPrefix(pool, snap.PlayerID); ok {
			current = &p
		}
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "🔍 <b>Rating Snapshot: %s</b>\n", esc(snap.Name))
	fmt.Fprintf(&sb, "<i>%s • %s</i>\n", esc(title), esc(fitball.TeamShortLabel(teamNum)))
	fmt.Fprintf(&sb, "<i>Locked at %s UTC</i>\n\n", fitball.FormatUTC(draft.CreatedAt))
	sb.WriteString(formatSnapshotComparisonBlock(*snap, current))

	kb := telegram.Keyboard(
		telegram.Row(
			telegram.Btn("⬅️ All Snapshots", "hi:snaps:"+shortID(draft.ID)),
			telegram.Btn("📜 Draft Detail", "hi:view:"+shortID(draft.ID)),
		),
	)
	b.render(ctx, target, sb.String(), kb)
}

func (b *Bot) routeHistoryCallback(ctx context.Context, target uiTarget, parts []string) (string, bool) {
	if len(parts) < 2 {
		b.showHistoryList(ctx, target, 0)
		return "", false
	}
	switch parts[1] {
	case "list":
		page := 0
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		b.showHistoryList(ctx, target, page)
	case "view":
		if len(parts) >= 3 {
			b.showDraftDetail(ctx, target, parts[2])
		}
	case "snaps":
		if len(parts) >= 3 {
			b.showDraftSnapshotPicker(ctx, target, parts[2])
		}
	case "snap":
		if len(parts) >= 3 {
			b.showPlayerSnapshotComparison(ctx, target, parts[2])
		}
	case "share":
		if len(parts) < 3 {
			return "", false
		}
		draft, title, err := b.resolveDraft(ctx, parts[2])
		if err != nil {
			return "Draft not found", true
		}
		_, _ = b.tg.SendMessage(ctx, target.chatID, formatShareableTeams(title, draft), nil)
		return "Shareable lineup sent!", false
	case "csv":
		if len(parts) < 3 {
			return "", false
		}
		draft, title, err := b.resolveDraft(ctx, parts[2])
		if err != nil {
			return "Draft not found", true
		}
		pool, _ := b.api.ListPlayers(ctx)
		displayIDs := fitball.DisplayIDMap(pool)
		poolByID := make(map[string]float64, len(pool))
		for _, p := range pool {
			poolByID[p.ID] = p.Overall
		}
		filename, csvBytes := fitball.DraftCSV(
			title,
			draft,
			func(id string) string { return displayIDs[id] },
			func(id string) (float64, bool) {
				v, ok := poolByID[id]
				return v, ok
			},
		)
		if err := b.tg.SendDocument(ctx, target.chatID, filename, csvBytes, "📄 <b>"+esc(title)+" CSV</b>"); err != nil {
			return "CSV export failed", true
		}
		return "CSV sent!", false
	}
	return "", false
}
