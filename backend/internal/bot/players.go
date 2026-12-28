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

const playersPerPage = 8

func (b *Bot) showPlayersList(ctx context.Context, target uiTarget, page int) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load players", err, "m:home")
		return
	}

	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	sess.playerPage = page
	search := sess.playerSearch
	seedFilter := sess.playerSeedFilter
	sess.mu.Unlock()

	views := fitball.BuildPlayerViews(players)
	stats := fitball.ComputePoolStats(players)

	// Filter without renumbering PL-### or pool stats (matches web UI).
	query := strings.ToLower(strings.TrimSpace(search))
	filtered := make([]fitball.PlayerView, 0, len(views))
	for _, v := range views {
		if query != "" && !strings.Contains(strings.ToLower(v.Name), query) && !strings.Contains(strings.ToLower(v.DisplayID), query) {
			continue
		}
		if seedFilter > 0 && v.RosterSeed != seedFilter {
			continue
		}
		filtered = append(filtered, v)
	}

	totalPages := (len(filtered) + playersPerPage - 1) / playersPerPage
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
	sb.WriteString("👥 <b>Player Pool</b>\n")
	fmt.Fprintf(&sb, "Total: <b>%d</b> • Avg: <b>%.1f/10</b> • Top Seed (≥8.2): <b>%d</b>\n",
		stats.TotalPlayers, stats.AverageRating, stats.TopSeedBase)
	sb.WriteString("<i>9 Attributes • Total Weight: 24</i>\n")

	if query != "" || seedFilter > 0 {
		var filters []string
		if query != "" {
			filters = append(filters, fmt.Sprintf("Search: %q", search))
		}
		if seedFilter > 0 {
			filters = append(filters, fmt.Sprintf("Seed %d", seedFilter))
		}
		fmt.Fprintf(&sb, "\n🔎 <i>Active filters: %s (%d matched)</i>\n", esc(strings.Join(filters, " • ")), len(filtered))
	}

	isAdmin := b.isAdmin(target.userID)
	if len(players) == 0 {
		if isAdmin {
			sb.WriteString("\nNo players have been added yet. Tap <b>➕ Add Player</b> to create one.")
		} else {
			sb.WriteString("\nNo players have been added yet.")
		}
	} else if len(filtered) == 0 {
		sb.WriteString("\nNo players match your current filters.")
	} else {
		start := page * playersPerPage
		end := start + playersPerPage
		if end > len(filtered) {
			end = len(filtered)
		}
		sb.WriteString("\n")
		for _, v := range filtered[start:end] {
			fmt.Fprintf(&sb, "%s <code>%s</code> <b>%s</b> — <b>%.1f</b> <i>(Seed %d)</i>\n",
				fitball.RatingEmoji(v.Overall), v.DisplayID, esc(v.Name), v.Overall, v.RosterSeed)
		}
		hint := "tap a player to inspect ratings"
		if isAdmin {
			hint = "tap a player to inspect or edit"
		}
		if totalPages > 1 {
			fmt.Fprintf(&sb, "\n<i>Page %d of %d — %s</i>", page+1, totalPages, hint)
		} else {
			fmt.Fprintf(&sb, "\n<i>Tap a player below to %s</i>", strings.TrimPrefix(hint, "tap a player to "))
		}
	}

	var rows [][]telegram.InlineKeyboardButton
	// Player buttons (2 per row).
	if len(filtered) > 0 {
		start := page * playersPerPage
		end := start + playersPerPage
		if end > len(filtered) {
			end = len(filtered)
		}
		slice := filtered[start:end]
		for i := 0; i < len(slice); i += 2 {
			row := []telegram.InlineKeyboardButton{
				telegram.Btn(
					fmt.Sprintf("%s %s (%.1f)", fitball.RatingEmoji(slice[i].Overall), truncate(slice[i].Name, 14), slice[i].Overall),
					"pl:view:"+shortID(slice[i].ID),
				),
			}
			if i+1 < len(slice) {
				row = append(row, telegram.Btn(
					fmt.Sprintf("%s %s (%.1f)", fitball.RatingEmoji(slice[i+1].Overall), truncate(slice[i+1].Name, 14), slice[i+1].Overall),
					"pl:view:"+shortID(slice[i+1].ID),
				))
			}
			rows = append(rows, row)
		}
	}

	// Pagination row.
	if totalPages > 1 {
		var nav []telegram.InlineKeyboardButton
		if page > 0 {
			nav = append(nav, telegram.Btn("⬅️ Prev", fmt.Sprintf("pl:list:%d", page-1)))
		}
		nav = append(nav, telegram.Btn(fmt.Sprintf("%d / %d", page+1, totalPages), "noop"))
		if page+1 < totalPages {
			nav = append(nav, telegram.Btn("Next ➡️", fmt.Sprintf("pl:list:%d", page+1)))
		}
		rows = append(rows, nav)
	}

	// Filter / Search / Weights row.
	filterRow := []telegram.InlineKeyboardButton{
		telegram.Btn("🔎 Search", "pl:search"),
		telegram.Btn("🏷 Seed Filter", "pl:seeds"),
	}
	if query != "" || seedFilter > 0 {
		filterRow = append(filterRow, telegram.Btn("✖ Clear", "pl:clear"))
	}
	rows = append(rows, filterRow)

	if isAdmin {
		rows = append(rows, telegram.Row(
			telegram.Btn("➕ Add Player", "pf:new"),
			telegram.Btn("⚖️ Weights", "pl:weights"),
			telegram.Btn("🏠 Menu", "m:home"),
		))
	} else {
		rows = append(rows, telegram.Row(
			telegram.Btn("⚖️ Weights", "pl:weights"),
			telegram.Btn("🏠 Menu", "m:home"),
		))
	}

	b.render(ctx, target, sb.String(), telegram.Keyboard(rows...))
}

func (b *Bot) showPlayerDetail(ctx context.Context, target uiTarget, prefix string) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load player", err, "pl:list:0")
		return
	}
	views := fitball.BuildPlayerViews(players)
	var found *fitball.PlayerView
	for i := range views {
		if views[i].ID == prefix || strings.HasPrefix(views[i].ID, prefix) {
			found = &views[i]
			break
		}
	}
	if found == nil {
		b.render(ctx, target, "⚠️ Player not found.", telegram.Keyboard(telegram.Row(telegram.Btn("⬅️ Back to Players", "pl:list:0"))))
		return
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%s <b>%s</b>  <code>%s</code>\n", fitball.RatingEmoji(found.Overall), esc(found.Name), found.DisplayID)
	fmt.Fprintf(&sb, "Overall: <b>%.1f / 10.0</b> • Rank: <b>#%d</b> • Roster Seed: <b>Seed %d</b>\n\n",
		found.Overall, found.RosterRank, found.RosterSeed)
	sb.WriteString(formatAttributesBlock(found.Attributes))

	var detailRows [][]telegram.InlineKeyboardButton
	if b.isAdmin(target.userID) {
		detailRows = append(detailRows, telegram.Row(telegram.Btn("✏️ Edit Player", "pf:edit:"+shortID(found.ID))))
	}
	detailRows = append(detailRows, telegram.Row(
		telegram.Btn("⬅️ Players", "pl:list:0"),
		telegram.Btn("🏠 Menu", "m:home"),
	))
	b.render(ctx, target, sb.String(), telegram.Keyboard(detailRows...))
}

func (b *Bot) showSeedFilterPicker(ctx context.Context, target uiTarget) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load players", err, "pl:list:0")
		return
	}
	views := fitball.BuildPlayerViews(players)
	seedSet := make(map[int]bool)
	for _, v := range views {
		seedSet[v.RosterSeed] = true
	}
	seeds := make([]int, 0, len(seedSet))
	for s := range seedSet {
		seeds = append(seeds, s)
	}
	sort.Ints(seeds)

	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	current := sess.playerSeedFilter
	sess.mu.Unlock()

	var rows [][]telegram.InlineKeyboardButton
	allLabel := "All Seeds"
	if current == 0 {
		allLabel = "✅ All Seeds"
	}
	rows = append(rows, telegram.Row(telegram.Btn(allLabel, "pl:seed:0")))

	var curRow []telegram.InlineKeyboardButton
	for _, s := range seeds {
		lbl := fmt.Sprintf("Seed %d", s)
		if s == current {
			lbl = "✅ " + lbl
		}
		curRow = append(curRow, telegram.Btn(lbl, fmt.Sprintf("pl:seed:%d", s)))
		if len(curRow) == 3 {
			rows = append(rows, curRow)
			curRow = nil
		}
	}
	if len(curRow) > 0 {
		rows = append(rows, curRow)
	}
	rows = append(rows, telegram.Row(telegram.Btn("⬅️ Back", "pl:list:0")))

	b.render(ctx, target, "🏷 <b>Filter Roster by Seed</b>\nChoose a roster seed tier:", telegram.Keyboard(rows...))
}

func (b *Bot) showAttributeWeights(ctx context.Context, target uiTarget) {
	var sb strings.Builder
	sb.WriteString("⚖️ <b>Attribute Weights Reference</b>\n\n<pre>")
	for _, meta := range fitball.AttributeMetas {
		fmt.Fprintf(&sb, "%-14s (%-3s)  weight: %d\n", meta.Label, meta.Abbr, meta.Weight)
	}
	sb.WriteString("──────────────────────────────\n")
	sb.WriteString("Total Weight             = 24\n")
	sb.WriteString("Overall = round(sum / 24, 1)")
	sb.WriteString("</pre>")
	b.render(ctx, target, sb.String(), telegram.Keyboard(telegram.Row(telegram.Btn("⬅️ Back to Players", "pl:list:0"))))
}

func (b *Bot) routePlayersCallback(ctx context.Context, target uiTarget, parts []string) (string, bool) {
	if len(parts) < 2 {
		b.showPlayersList(ctx, target, 0)
		return "", false
	}
	switch parts[1] {
	case "list":
		page := 0
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		b.showPlayersList(ctx, target, page)
	case "view":
		if len(parts) >= 3 {
			b.showPlayerDetail(ctx, target, parts[2])
		}
	case "search":
		sess := b.sessionFor(target.chatID, target.userID)
		sess.mu.Lock()
		sess.inputMode = "player_search"
		sess.mu.Unlock()
		b.render(ctx, target,
			"🔎 <b>Search Players</b>\n\nSend a player name (or part of it) in chat, or tap Cancel.",
			telegram.Keyboard(telegram.Row(telegram.Btn("✖ Cancel", "pl:list:0"))),
		)
	case "seeds":
		b.showSeedFilterPicker(ctx, target)
	case "seed":
		seed := 0
		if len(parts) >= 3 {
			seed, _ = strconv.Atoi(parts[2])
		}
		sess := b.sessionFor(target.chatID, target.userID)
		sess.mu.Lock()
		sess.playerSeedFilter = seed
		sess.mu.Unlock()
		b.showPlayersList(ctx, target, 0)
	case "clear":
		sess := b.sessionFor(target.chatID, target.userID)
		sess.mu.Lock()
		sess.playerSearch = ""
		sess.playerSeedFilter = 0
		sess.mu.Unlock()
		b.showPlayersList(ctx, target, 0)
		return "Filters cleared", false
	case "weights":
		b.showAttributeWeights(ctx, target)
	}
	return "", false
}

func (b *Bot) handlePlayerSearchInput(ctx context.Context, target uiTarget, text string) {
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	sess.inputMode = ""
	sess.playerSearch = strings.TrimSpace(text)
	sess.mu.Unlock()
	b.showPlayersList(ctx, target, 0)
}

// ---- Create & Edit Player Wizard ----

// handleAddPlayerCommand supports both `/addplayer` (wizard) and
// `/addplayer Ali Reza 7 8 6 7 8 7 8 6 5` (quick one-line creation).
func (b *Bot) handleAddPlayerCommand(ctx context.Context, target uiTarget, args string) {
	if args != "" {
		if input, ok := parseQuickAddPlayer(args); ok {
			created, err := b.api.CreatePlayer(ctx, input)
			if err != nil {
				b.renderError(ctx, target, "Could not create player", err, "pl:list:0")
				return
			}
			text := fmt.Sprintf("✅ <b>Player Created!</b>\n\n%s <b>%s</b> — Overall <b>%.1f</b>\n\n%s",
				fitball.RatingEmoji(created.Overall), esc(created.Name), created.Overall,
				formatAttributesBlock(created.Attributes),
			)
			kb := telegram.Keyboard(
				telegram.Row(
					telegram.Btn("➕ Add Another", "pf:new"),
					telegram.Btn("👥 Players", "pl:list:0"),
				),
				telegram.Row(telegram.Btn("⚡ Draft Builder", "dr:cfg")),
			)
			b.render(ctx, target, text, kb)
			return
		}
		// Treat args as just the player's name and jump right into ratings!
		b.startNewPlayerForm(ctx, target, args)
		return
	}
	b.startNewPlayerForm(ctx, target, "")
}

func parseQuickAddPlayer(args string) (fitball.PlayerInput, bool) {
	fields := strings.Fields(args)
	if len(fields) < 10 {
		return fitball.PlayerInput{}, false
	}
	numFields := fields[len(fields)-9:]
	vals := make([]int, 9)
	for i, s := range numFields {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 10 {
			return fitball.PlayerInput{}, false
		}
		vals[i] = n
	}
	name := strings.TrimSpace(strings.Join(fields[:len(fields)-9], " "))
	if name == "" {
		return fitball.PlayerInput{}, false
	}
	var attrs fitball.Attributes
	for i, meta := range fitball.AttributeMetas {
		meta.Set(&attrs, vals[i])
	}
	return fitball.PlayerInput{Name: name, Attributes: attrs}, true
}

func (b *Bot) startNewPlayerForm(ctx context.Context, target uiTarget, prefillName string) {
	form := &playerFormState{
		isEdit: false,
		name:   strings.TrimSpace(prefillName),
		attrs:  fitball.DefaultAttributes(),
		step:   0,
	}
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	sess.playerForm = form
	if form.name == "" {
		sess.inputMode = "player_name"
	} else {
		sess.inputMode = "player_attr"
	}
	sess.mu.Unlock()

	if form.name == "" {
		b.render(ctx, target,
			"➕ <b>Create Player</b>\n\nSend the player's <b>name</b> in chat.\n\n<i>Tip: You can also type all 9 ratings at once using:</i>\n<code>/addplayer Name 7 8 6 7 8 7 8 6 5</code>",
			telegram.Keyboard(telegram.Row(telegram.Btn("✖ Cancel", "pf:cancel"))),
		)
		return
	}
	b.renderPlayerAttrStep(ctx, target, form)
}

func (b *Bot) startEditPlayerForm(ctx context.Context, target uiTarget, prefix string) {
	players, err := b.api.ListPlayers(ctx)
	if err != nil {
		b.renderError(ctx, target, "Failed to load player", err, "pl:list:0")
		return
	}
	player, ok := findPlayerByPrefix(players, prefix)
	if !ok {
		b.render(ctx, target, "⚠️ Player not found.", telegram.Keyboard(telegram.Row(telegram.Btn("⬅️ Players", "pl:list:0"))))
		return
	}

	form := &playerFormState{
		isEdit:   true,
		playerID: player.ID,
		name:     player.Name,
		attrs:    player.Attributes,
		step:     -1, // Start at the review hub so editing 1 field takes 2 taps!
	}
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	sess.playerForm = form
	sess.inputMode = ""
	sess.mu.Unlock()

	b.renderPlayerReview(ctx, target, form)
}

func (b *Bot) renderPlayerAttrStep(ctx context.Context, target uiTarget, form *playerFormState) {
	meta := fitball.AttributeMetas[form.step]
	curVal := meta.Get(form.attrs)

	title := "➕ Create Player"
	if form.isEdit {
		title = "✏️ Edit Player"
	}
	text := fmt.Sprintf(
		"<b>%s — %s</b>\n\nStep %d/9: <b>%s</b> (%s, weight %d)\nCurrent value: <b>%d</b> • Live Overall: <b>%.1f</b>\n\nTap a rating (1–10), or send all 9 numbers at once (e.g. <code>7 8 6 7 8 7 8 6 5</code>).",
		title, esc(form.name), form.step+1, meta.Label, meta.Abbr, meta.Weight, curVal, form.attrs.Overall(),
	)

	row1 := make([]telegram.InlineKeyboardButton, 0, 5)
	row2 := make([]telegram.InlineKeyboardButton, 0, 5)
	for v := 1; v <= 10; v++ {
		lbl := strconv.Itoa(v)
		if v == curVal {
			lbl = "[" + lbl + "]"
		}
		btn := telegram.Btn(lbl, fmt.Sprintf("pf:set:%d:%d", form.step, v))
		if v <= 5 {
			row1 = append(row1, btn)
		} else {
			row2 = append(row2, btn)
		}
	}

	var nav []telegram.InlineKeyboardButton
	if form.returnToReview {
		nav = append(nav, telegram.Btn("⬅️ Back to Review", "pf:review"))
	} else {
		if form.step > 0 {
			nav = append(nav, telegram.Btn("⬅️ Prev", fmt.Sprintf("pf:step:%d", form.step-1)))
		}
		nav = append(nav, telegram.Btn("📋 Review / Save", "pf:review"))
	}
	nav = append(nav, telegram.Btn("✖ Cancel", "pf:cancel"))

	b.render(ctx, target, text, telegram.Keyboard(row1, row2, nav))
}

func (b *Bot) renderPlayerReview(ctx context.Context, target uiTarget, form *playerFormState) {
	title := "➕ Review New Player"
	saveLbl := "💾 Create Player"
	if form.isEdit {
		title = "✏️ Edit Player"
		saveLbl = "💾 Save Changes"
	}

	text := fmt.Sprintf(
		"<b>%s</b>\nName: <b>%s</b>\nEstimated Overall: %s <b>%.1f / 10.0</b>\n\n%s\nTap any field below to change it, or save.",
		title, esc(form.name), fitball.RatingEmoji(form.attrs.Overall()), form.attrs.Overall(),
		formatAttributesBlock(form.attrs),
	)

	var rows [][]telegram.InlineKeyboardButton
	rows = append(rows, telegram.Row(telegram.Btn("📝 Rename: "+truncate(form.name, 20), "pf:rename")))
	for i := 0; i < len(fitball.AttributeMetas); i += 3 {
		var r []telegram.InlineKeyboardButton
		for j := i; j < i+3 && j < len(fitball.AttributeMetas); j++ {
			m := fitball.AttributeMetas[j]
			r = append(r, telegram.Btn(fmt.Sprintf("%s: %d", m.Abbr, m.Get(form.attrs)), fmt.Sprintf("pf:one:%d", j)))
		}
		rows = append(rows, r)
	}
	rows = append(rows, telegram.Row(
		telegram.Btn(saveLbl, "pf:save"),
		telegram.Btn("✖ Cancel", "pf:cancel"),
	))

	b.render(ctx, target, text, telegram.Keyboard(rows...))
}

func (b *Bot) handlePlayerNameInput(ctx context.Context, target uiTarget, text string) {
	name := strings.TrimSpace(text)
	if name == "" {
		b.render(ctx, target, "⚠️ Name cannot be blank. Please send a valid name.", telegram.Keyboard(telegram.Row(telegram.Btn("✖ Cancel", "pf:cancel"))))
		return
	}

	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	form := sess.playerForm
	if form == nil {
		sess.inputMode = ""
		sess.mu.Unlock()
		b.showPlayersList(ctx, target, 0)
		return
	}
	form.name = name
	toReview := form.isEdit || form.returnToReview
	if toReview {
		sess.inputMode = ""
	} else {
		form.step = 0
		sess.inputMode = "player_attr"
	}
	sess.mu.Unlock()

	if toReview {
		b.renderPlayerReview(ctx, target, form)
	} else {
		b.renderPlayerAttrStep(ctx, target, form)
	}
}

func (b *Bot) handlePlayerAttrTextInput(ctx context.Context, target uiTarget, text string) {
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	form := sess.playerForm
	sess.mu.Unlock()
	if form == nil {
		b.showPlayersList(ctx, target, 0)
		return
	}

	fields := strings.Fields(text)
	// Support all 9 ratings in one message!
	if len(fields) == 9 {
		var attrs fitball.Attributes
		for i, s := range fields {
			v, err := strconv.Atoi(s)
			if err != nil || v < 1 || v > 10 {
				b.render(ctx, target, "⚠️ All 9 ratings must be whole numbers from 1 to 10.", telegram.Keyboard(telegram.Row(telegram.Btn("✖ Cancel", "pf:cancel"))))
				return
			}
			fitball.AttributeMetas[i].Set(&attrs, v)
		}
		sess.mu.Lock()
		form.attrs = attrs
		form.step = -1
		form.returnToReview = false
		sess.inputMode = ""
		sess.mu.Unlock()
		b.renderPlayerReview(ctx, target, form)
		return
	}

	// Or a single number for the current attribute step.
	if len(fields) == 1 {
		v, err := strconv.Atoi(fields[0])
		if err == nil && v >= 1 && v <= 10 && form.step >= 0 && form.step < len(fitball.AttributeMetas) {
			b.applyPlayerAttrValue(ctx, target, form.step, v)
			return
		}
	}

	b.render(ctx, target, "⚠️ Send a single number (1–10) for this attribute, or all 9 numbers separated by spaces.", telegram.Keyboard(telegram.Row(telegram.Btn("✖ Cancel", "pf:cancel"))))
}

func (b *Bot) applyPlayerAttrValue(ctx context.Context, target uiTarget, idx, val int) {
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	form := sess.playerForm
	if form == nil || idx < 0 || idx >= len(fitball.AttributeMetas) {
		sess.mu.Unlock()
		b.showPlayersList(ctx, target, 0)
		return
	}
	fitball.AttributeMetas[idx].Set(&form.attrs, val)
	if form.returnToReview || idx+1 >= len(fitball.AttributeMetas) {
		form.step = -1
		form.returnToReview = false
		sess.inputMode = ""
		sess.mu.Unlock()
		b.renderPlayerReview(ctx, target, form)
		return
	}
	form.step = idx + 1
	sess.inputMode = "player_attr"
	sess.mu.Unlock()
	b.renderPlayerAttrStep(ctx, target, form)
}

func (b *Bot) routePlayerFormCallback(ctx context.Context, target uiTarget, parts []string) (string, bool) {
	if len(parts) < 2 {
		return "", false
	}
	sess := b.sessionFor(target.chatID, target.userID)

	switch parts[1] {
	case "new":
		b.startNewPlayerForm(ctx, target, "")
	case "edit":
		if len(parts) >= 3 {
			b.startEditPlayerForm(ctx, target, parts[2])
		}
	case "cancel":
		sess.mu.Lock()
		sess.playerForm = nil
		sess.inputMode = ""
		sess.mu.Unlock()
		b.showPlayersList(ctx, target, 0)
		return "Cancelled", false
	case "rename":
		sess.mu.Lock()
		form := sess.playerForm
		if form != nil {
			form.returnToReview = true
			sess.inputMode = "player_name"
		}
		sess.mu.Unlock()
		if form == nil {
			b.showPlayersList(ctx, target, 0)
			return "Session expired", false
		}
		b.render(ctx, target,
			fmt.Sprintf("📝 <b>Rename Player</b>\nCurrent name: <b>%s</b>\n\nSend the new name in chat.", esc(form.name)),
			telegram.Keyboard(telegram.Row(telegram.Btn("⬅️ Back to Review", "pf:review"))),
		)
	case "step":
		idx, _ := strconv.Atoi(parts[2])
		sess.mu.Lock()
		form := sess.playerForm
		if form != nil && idx >= 0 && idx < len(fitball.AttributeMetas) {
			form.step = idx
			form.returnToReview = false
			sess.inputMode = "player_attr"
		}
		sess.mu.Unlock()
		if form == nil {
			b.showPlayersList(ctx, target, 0)
			return "Session expired", false
		}
		b.renderPlayerAttrStep(ctx, target, form)
	case "one":
		idx, _ := strconv.Atoi(parts[2])
		sess.mu.Lock()
		form := sess.playerForm
		if form != nil && idx >= 0 && idx < len(fitball.AttributeMetas) {
			form.step = idx
			form.returnToReview = true
			sess.inputMode = "player_attr"
		}
		sess.mu.Unlock()
		if form == nil {
			b.showPlayersList(ctx, target, 0)
			return "Session expired", false
		}
		b.renderPlayerAttrStep(ctx, target, form)
	case "set":
		if len(parts) < 4 {
			return "", false
		}
		idx, _ := strconv.Atoi(parts[2])
		val, _ := strconv.Atoi(parts[3])
		b.applyPlayerAttrValue(ctx, target, idx, val)
	case "review":
		sess.mu.Lock()
		form := sess.playerForm
		if form != nil {
			form.step = -1
			form.returnToReview = false
			sess.inputMode = ""
		}
		sess.mu.Unlock()
		if form == nil {
			b.showPlayersList(ctx, target, 0)
			return "Session expired", false
		}
		b.renderPlayerReview(ctx, target, form)
	case "save":
		sess.mu.Lock()
		form := sess.playerForm
		sess.mu.Unlock()
		if form == nil {
			b.showPlayersList(ctx, target, 0)
			return "Session expired", false
		}
		input := fitball.PlayerInput{Name: form.name, Attributes: form.attrs}
		var saved fitball.Player
		var err error
		if form.isEdit {
			saved, err = b.api.UpdatePlayer(ctx, form.playerID, input)
		} else {
			saved, err = b.api.CreatePlayer(ctx, input)
		}
		if err != nil {
			b.renderError(ctx, target, "Could not save player", err, "pf:review")
			return "Validation error", false
		}
		sess.mu.Lock()
		sess.playerForm = nil
		sess.inputMode = ""
		// If the user has an active draft selection, auto-select newly created players so they're ready to draft.
		if !form.isEdit && sess.draft != nil && sess.draft.initialized {
			sess.draft.selected[saved.ID] = true
		}
		sess.mu.Unlock()

		verb := "Created"
		if form.isEdit {
			verb = "Updated"
		}
		text := fmt.Sprintf("✅ <b>Player %s!</b>\n\n%s <b>%s</b> — Overall <b>%.1f / 10.0</b>\n\n%s",
			verb, fitball.RatingEmoji(saved.Overall), esc(saved.Name), saved.Overall,
			formatAttributesBlock(saved.Attributes),
		)
		kb := telegram.Keyboard(
			telegram.Row(
				telegram.Btn("✏️ Edit Again", "pf:edit:"+shortID(saved.ID)),
				telegram.Btn("➕ Add Another", "pf:new"),
			),
			telegram.Row(
				telegram.Btn("👥 Players", "pl:list:0"),
				telegram.Btn("⚡ Draft Builder", "dr:cfg"),
			),
		)
		b.render(ctx, target, text, kb)
		return "Saved!", false
	}
	return "", false
}

func truncate(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes-1]) + "…"
}
