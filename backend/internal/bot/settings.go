package bot

import (
	"context"
	"fmt"
	"strconv"

	"fitball/internal/telegram"
)

func (b *Bot) showSettings(ctx context.Context, target uiTarget) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load players", err, "m:home")
		return
	}
	current, err := b.api.GetTeamCount(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load team count setting", err, "m:home")
		return
	}

	poolSize := len(players)
	text := fmt.Sprintf(
		"⚙️ <b>Team Count Settings</b>\n\nSaved default team count: <b>%d teams</b>\nActive player pool: <b>%d players</b>\n",
		current, poolSize,
	)

	isAdmin := b.isAdmin(target.userID)
	var rows [][]telegram.InlineKeyboardButton
	if !isAdmin {
		text += "\n🔒 <i>Read-only mode: only authorized admins can change the default team count.</i>"
	} else if poolSize < 2 {
		text += "\n⚠️ Add at least 2 players before configuring the default team count."
	} else {
		text += fmt.Sprintf("\nValid range: <b>2 to %d</b>. Tap a number below to update the saved default:", poolSize)
		// Offer quick presets up to min(poolSize, 8), plus +/- controls if poolSize > 8.
		maxPreset := poolSize
		if maxPreset > 8 {
			maxPreset = 8
		}
		var presetRow []telegram.InlineKeyboardButton
		for n := 2; n <= maxPreset; n++ {
			lbl := strconv.Itoa(n)
			if n == current {
				lbl = "✅ " + lbl
			}
			presetRow = append(presetRow, telegram.Btn(lbl, fmt.Sprintf("st:set:%d", n)))
			if len(presetRow) == 4 {
				rows = append(rows, presetRow)
				presetRow = nil
			}
		}
		if len(presetRow) > 0 {
			rows = append(rows, presetRow)
		}
		if poolSize > 8 {
			var stepRow []telegram.InlineKeyboardButton
			if current > 2 {
				stepRow = append(stepRow, telegram.Btn("➖ Decrease", fmt.Sprintf("st:set:%d", current-1)))
			}
			if current < poolSize {
				stepRow = append(stepRow, telegram.Btn("➕ Increase", fmt.Sprintf("st:set:%d", current+1)))
			}
			if len(stepRow) > 0 {
				rows = append(rows, stepRow)
			}
		}
	}

	if isAdmin {
		rows = append(rows, telegram.Row(
			telegram.Btn("⚡ Draft Builder", "dr:cfg"),
			telegram.Btn("🏠 Main Menu", "m:home"),
		))
	} else {
		rows = append(rows, telegram.Row(telegram.Btn("🏠 Main Menu", "m:home")))
	}
	b.render(ctx, target, text, telegram.Keyboard(rows...))
}

func (b *Bot) routeSettingsCallback(ctx context.Context, target uiTarget, parts []string) (string, bool) {
	if len(parts) < 2 {
		b.showSettings(ctx, target)
		return "", false
	}
	switch parts[1] {
	case "view":
		b.showSettings(ctx, target)
	case "set":
		if !b.isAdmin(target.userID) {
			return readOnlyAlertText, true
		}
		if len(parts) < 3 {
			return "", false
		}
		n, err := strconv.Atoi(parts[2])
		if err != nil {
			return "Invalid count", true
		}
		updated, err := b.api.UpdateTeamCount(ctx, n)
		if err != nil {
			b.renderError(ctx, target, "Could not update team count", err, "st:view")
			return "Update failed", false
		}
		b.showSettings(ctx, target)
		return fmt.Sprintf("Default team count set to %d", updated), false
	}
	return "", false
}
