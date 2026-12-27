package bot

import (
	"context"
	"fmt"
	"strings"

	"fitball/internal/fitball"
	"fitball/internal/telegram"
)

func backToMenuMarkup() *telegram.InlineKeyboardMarkup {
	return telegram.Keyboard(telegram.Row(telegram.Btn("🏠 Main Menu", "m:home")))
}

func (b *Bot) webAppRow(target uiTarget) []telegram.InlineKeyboardButton {
	if b.opts.WebAppURL == "" {
		return nil
	}
	// Telegram only permits web_app buttons in private chats; in groups fall back to URL button.
	if b.opts.SupportsWebUI && target.isPrivate() {
		return telegram.Row(telegram.WebAppBtn("🌐 Open Fitball Web App", b.opts.WebAppURL))
	}
	return telegram.Row(telegram.URLBtn("🌐 Open Fitball Web Site", b.opts.WebAppURL))
}

func (b *Bot) showMainMenu(ctx context.Context, target uiTarget) {
	isAdmin := b.isAdmin(target.userID)
	var statusLines []string
	var totalPlayers int
	if players, err := b.api.ListPlayers(ctx); err == nil {
		totalPlayers = len(players)
		stats := fitball.ComputePoolStats(players)
		statusLines = append(statusLines, fmt.Sprintf("👥 Pool: <b>%d</b> players (avg <b>%.1f</b>)", stats.TotalPlayers, stats.AverageRating))
	}
	if att, err := b.api.GetAttendance(ctx); err == nil {
		statusLines = append(statusLines, fmt.Sprintf("📋 This week's attendance: <b>%d / %d</b> present", len(att.PresentPlayerIDs), totalPlayers))
	}
	if drafts, err := b.api.ListDrafts(ctx); err == nil {
		statusLines = append(statusLines, fmt.Sprintf("📜 Saved drafts: <b>%d</b>", len(drafts)))
	}
	if teamCount, err := b.api.GetTeamCount(ctx); err == nil {
		statusLines = append(statusLines, fmt.Sprintf("⚙️ Default teams: <b>%d</b>", teamCount))
	}

	var sb strings.Builder
	sb.WriteString("⚽ <b>Fitball Bot</b>\n")
	if isAdmin {
		sb.WriteString("Manage rated players, track weekly attendance, generate balanced seeded teams, and log match results — all from Telegram.\n")
	} else {
		sb.WriteString("View rated players, saved team drafts &amp; standings, and mark yourself <b>Present</b> for this week's game.\n")
		sb.WriteString("🔒 <i>Read-only mode — only authorized admins can edit players, drafts, or matches.</i>\n")
	}
	if len(statusLines) > 0 {
		sb.WriteString("\n" + strings.Join(statusLines, "\n"))
	} else {
		sb.WriteString("\n⚠️ <i>Could not reach Fitball server right now. Check FITBALL_API_URL.</i>")
	}

	var rows [][]telegram.InlineKeyboardButton
	if isAdmin {
		rows = [][]telegram.InlineKeyboardButton{
			telegram.Row(
				telegram.Btn("📋 Weekly Attendance", "at:view:0"),
			),
			telegram.Row(
				telegram.Btn("👥 Players", "pl:list:0"),
				telegram.Btn("➕ Add Player", "pf:new"),
			),
			telegram.Row(
				telegram.Btn("⚡ Draft Builder", "dr:cfg"),
				telegram.Btn("📜 Draft History", "hi:list:0"),
			),
			telegram.Row(
				telegram.Btn("⚙️ Team Count Settings", "st:view"),
				telegram.Btn("❓ Help", "m:help"),
			),
		}
	} else {
		rows = [][]telegram.InlineKeyboardButton{
			telegram.Row(
				telegram.Btn("📋 Weekly Attendance", "at:view:0"),
			),
			telegram.Row(
				telegram.Btn("👥 Players", "pl:list:0"),
				telegram.Btn("📜 Draft History", "hi:list:0"),
			),
			telegram.Row(
				telegram.Btn("❓ Help", "m:help"),
			),
		}
	}
	if webRow := b.webAppRow(target); len(webRow) > 0 {
		rows = append(rows, webRow)
	}

	b.render(ctx, target, sb.String(), telegram.Keyboard(rows...))
}

func (b *Bot) showHelp(ctx context.Context, target uiTarget) {
	lines := []string{
		"❓ <b>Fitball Bot Help</b>",
		"",
		"<b>Commands</b>",
		"/menu — Open the interactive dashboard",
		"/attendance — Mark yourself Present for this week's game",
		"/players — Browse, search &amp; filter players",
		"/history — Browse saved drafts, rating snapshots, CSV &amp; match standings",
	}
	if b.isAdmin(target.userID) {
		lines = append(lines,
			"/addplayer — Interactive wizard to create a player",
			"/addplayer <code>Name 7 8 6 7 8 7 8 6 5</code> — Quick-add with all 9 ratings",
			"/draft — Select players, preview seed breakdown, generate &amp; save balanced teams",
			"/settings — Change saved default team count",
			"/cancel — Cancel any active input wizard",
		)
	} else {
		lines = append(lines,
			"/settings — View default team count (read-only)",
			"",
			"🔒 <i>You have read-only access. You can view all stats &amp; drafts and mark yourself Present in /attendance.</i>",
		)
	}
	lines = append(lines,
		"",
		"<b>Attribute Order (1–10 scale, total weight = 24)</b>",
		"<code>STR(1) SPD(3) STA(2) DRI(3) SHO(3) PAS(3) INT(3) DEF(4) GK(2)</code>",
	)
	text := strings.Join(lines, "\n")

	rows := [][]telegram.InlineKeyboardButton{
		telegram.Row(telegram.Btn("🏠 Main Menu", "m:home")),
	}
	if webRow := b.webAppRow(target); len(webRow) > 0 {
		rows = append(rows, webRow)
	}
	b.render(ctx, target, text, telegram.Keyboard(rows...))
}

func (b *Bot) routeMenuCallback(ctx context.Context, target uiTarget, parts []string) {
	if len(parts) < 2 {
		b.showMainMenu(ctx, target)
		return
	}
	switch parts[1] {
	case "home":
		b.showMainMenu(ctx, target)
	case "help":
		b.showHelp(ctx, target)
	default:
		b.showMainMenu(ctx, target)
	}
}
