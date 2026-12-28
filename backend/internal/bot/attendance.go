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

const attendancePerPage = 18

func (b *Bot) showAttendance(ctx context.Context, target uiTarget, page int) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load players", err, "m:home")
		return
	}
	state, err := b.api.GetAttendance(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load attendance", err, "m:home")
		return
	}

	sorted := append([]fitball.Player(nil), players...)
	sort.Slice(sorted, func(i, j int) bool {
		li, lj := strings.ToLower(sorted[i].Name), strings.ToLower(sorted[j].Name)
		if li != lj {
			return li < lj
		}
		return sorted[i].ID < sorted[j].ID
	})

	presentSet := make(map[string]bool, len(state.PresentPlayerIDs))
	for _, id := range state.PresentPlayerIDs {
		presentSet[id] = true
	}

	presentPlayers := make([]fitball.Player, 0, len(presentSet))
	for _, p := range sorted {
		if presentSet[p.ID] {
			presentPlayers = append(presentPlayers, p)
		}
	}

	totalPages := (len(sorted) + attendancePerPage - 1) / attendancePerPage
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
	sb.WriteString("📋 <b>This Week's Football Game — Attendance</b>\n")
	sb.WriteString("If you can make it, tap your name below to mark yourself as <b>Present</b> so we know who's coming and can organize the teams.\n\n")
	fmt.Fprintf(&sb, "✅ Present: <b>%d / %d</b>\n", len(presentPlayers), len(sorted))

	if len(presentPlayers) == 0 {
		sb.WriteString("<i>No one marked Present yet.</i>\n")
	} else {
		for idx, p := range presentPlayers {
			fmt.Fprintf(&sb, "%d. %s <b>%s</b>\n", idx+1, fitball.RatingEmoji(p.Overall), esc(p.Name))
		}
	}

	if len(sorted) == 0 {
		sb.WriteString("\n<i>No players in the roster yet.</i>")
	} else {
		sb.WriteString("\n<i>Tap your name below to check or uncheck Present:</i>")
	}

	var rows [][]telegram.InlineKeyboardButton
	if len(sorted) > 0 {
		start := page * attendancePerPage
		end := start + attendancePerPage
		if end > len(sorted) {
			end = len(sorted)
		}
		slice := sorted[start:end]
		for i := 0; i < len(slice); i += 2 {
			r := []telegram.InlineKeyboardButton{attendancePlayerBtn(slice[i], presentSet[slice[i].ID], page)}
			if i+1 < len(slice) {
				r = append(r, attendancePlayerBtn(slice[i+1], presentSet[slice[i+1].ID], page))
			}
			rows = append(rows, r)
		}
		if totalPages > 1 {
			var nav []telegram.InlineKeyboardButton
			if page > 0 {
				nav = append(nav, telegram.Btn("⬅️ Prev", fmt.Sprintf("at:view:%d", page-1)))
			}
			nav = append(nav, telegram.Btn(fmt.Sprintf("%d / %d", page+1, totalPages), "noop"))
			if page+1 < totalPages {
				nav = append(nav, telegram.Btn("Next ➡️", fmt.Sprintf("at:view:%d", page+1)))
			}
			rows = append(rows, nav)
		}
	}

	rows = append(rows, telegram.Row(
		telegram.Btn("🔄 Refresh", fmt.Sprintf("at:view:%d", page)),
		telegram.Btn("📤 Share List", "at:share"),
	))

	if b.isAdmin(target.userID) {
		var adminRow []telegram.InlineKeyboardButton
		if len(presentPlayers) >= 2 {
			adminRow = append(adminRow, telegram.Btn(fmt.Sprintf("⚡ Draft Present (%d)", len(presentPlayers)), "at:draft"))
		}
		if len(presentPlayers) > 0 {
			adminRow = append(adminRow, telegram.Btn("🗑 Reset Week", "at:clearask"))
		}
		if len(adminRow) > 0 {
			rows = append(rows, adminRow)
		}
	}

	rows = append(rows, telegram.Row(telegram.Btn("🏠 Menu", "m:home")))
	b.render(ctx, target, sb.String(), telegram.Keyboard(rows...))
}

func attendancePlayerBtn(p fitball.Player, present bool, page int) telegram.InlineKeyboardButton {
	mark := "⬜"
	if present {
		mark = "✅"
	}
	return telegram.Btn(
		fmt.Sprintf("%s %s", mark, truncate(p.Name, 16)),
		fmt.Sprintf("at:tog:%s:%d", shortID(p.ID), page),
	)
}

func (b *Bot) showAttendanceClearConfirm(ctx context.Context, target uiTarget) {
	text := "🗑 <b>Reset Weekly Attendance?</b>\n\nThis will clear everyone's Present status for next week's game."
	kb := telegram.Keyboard(
		telegram.Row(
			telegram.Btn("✅ Yes, Reset", "at:clear"),
			telegram.Btn("✖ Cancel", "at:view:0"),
		),
	)
	b.render(ctx, target, text, kb)
}

func (b *Bot) formatShareableAttendance(players []fitball.Player, state fitball.AttendanceState) string {
	presentSet := make(map[string]bool, len(state.PresentPlayerIDs))
	for _, id := range state.PresentPlayerIDs {
		presentSet[id] = true
	}
	present := make([]fitball.Player, 0, len(presentSet))
	for _, p := range players {
		if presentSet[p.ID] {
			present = append(present, p)
		}
	}
	sort.Slice(present, func(i, j int) bool {
		return strings.ToLower(present[i].Name) < strings.ToLower(present[j].Name)
	})

	var sb strings.Builder
	fmt.Fprintf(&sb, "⚽ <b>This Week's Attendance (%d / %d Present)</b>\n\n", len(present), len(players))
	if len(present) == 0 {
		sb.WriteString("No one marked Present yet. Use /attendance to check in!")
	} else {
		for idx, p := range present {
			fmt.Fprintf(&sb, "%d. %s\n", idx+1, esc(p.Name))
		}
	}
	return sb.String()
}

func (b *Bot) loadPresentIntoDraft(ctx context.Context, target uiTarget) (string, bool) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load players", err, "at:view:0")
		return "Error", false
	}
	state, err := b.api.GetAttendance(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load attendance", err, "at:view:0")
		return "Error", false
	}

	presentSet := make(map[string]bool, len(state.PresentPlayerIDs))
	for _, id := range state.PresentPlayerIDs {
		presentSet[id] = true
	}

	sess := b.sessionFor(target.chatID, target.userID)
	st := b.ensureDraftState(sess, players)
	sess.mu.Lock()
	selected := make(map[string]bool, len(presentSet))
	count := 0
	for _, p := range players {
		if presentSet[p.ID] {
			selected[p.ID] = true
			count++
		}
	}
	st.selected = selected
	st.initialized = true
	st.preview = nil
	st.saved = nil
	st.page = 0
	sess.mu.Unlock()

	b.showDraftConfig(ctx, target)
	return fmt.Sprintf("Loaded %d present players into Draft Builder", count), false
}

func (b *Bot) routeAttendanceCallback(ctx context.Context, target uiTarget, parts []string) (string, bool) {
	if len(parts) < 2 {
		b.showAttendance(ctx, target, 0)
		return "", false
	}
	switch parts[1] {
	case "view":
		page := 0
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		b.showAttendance(ctx, target, page)
	case "tog":
		if len(parts) < 3 {
			return "", false
		}
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		players, err := b.api.ListPlayers(ctx)
		if err != nil {
			b.renderError(ctx, target, "Failed to load players", err, "at:view:0")
			return "Error", false
		}
		player, ok := findPlayerByPrefix(players, parts[2])
		if !ok {
			b.showAttendance(ctx, target, page)
			return "Player not found", true
		}
		state, err := b.api.GetAttendance(ctx)
		if err != nil {
			b.renderError(ctx, target, "Failed to load attendance", err, "at:view:0")
			return "Error", false
		}
		currentlyPresent := false
		for _, id := range state.PresentPlayerIDs {
			if id == player.ID {
				currentlyPresent = true
				break
			}
		}
		nextPresent := !currentlyPresent
		if _, err := b.api.SetPlayerAttendance(ctx, player.ID, nextPresent); err != nil {
			b.renderError(ctx, target, "Could not update attendance", err, "at:view:0")
			return "Update failed", true
		}
		b.showAttendance(ctx, target, page)
		if nextPresent {
			return fmt.Sprintf("✅ %s marked Present", player.Name), false
		}
		return fmt.Sprintf("⬜ %s marked Not Coming", player.Name), false
	case "share":
		players, err := b.api.ListPlayers(ctx)
		if err != nil {
			return "Failed to load players", true
		}
		state, err := b.api.GetAttendance(ctx)
		if err != nil {
			return "Failed to load attendance", true
		}
		_, _ = b.tg.SendMessage(ctx, target.chatID, b.formatShareableAttendance(players, state), nil)
		return "Attendance list shared!", false
	case "draft":
		if !b.isAdmin(target.userID) {
			return readOnlyAlertText, true
		}
		return b.loadPresentIntoDraft(ctx, target)
	case "clearask":
		if !b.isAdmin(target.userID) {
			return readOnlyAlertText, true
		}
		b.showAttendanceClearConfirm(ctx, target)
	case "clear":
		if !b.isAdmin(target.userID) {
			return readOnlyAlertText, true
		}
		if _, err := b.api.ClearAttendance(ctx); err != nil {
			b.renderError(ctx, target, "Could not reset attendance", err, "at:view:0")
			return "Reset failed", true
		}
		b.showAttendance(ctx, target, 0)
		return "Attendance reset for this week", false
	}
	return "", false
}
