package bot

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"fitball/internal/fitball"
	"fitball/internal/telegram"
)

type fakeTelegram struct {
	sentMessages []sentMsg
	edited       []editedMsg
	documents    []sentDoc
	callbacks    []string
	commands     []telegram.BotCommand
	menuButton   *telegram.MenuButton
	nextMsgID    int64
}

type sentMsg struct {
	chatID int64
	text   string
	markup *telegram.InlineKeyboardMarkup
}

type editedMsg struct {
	chatID    int64
	messageID int64
	text      string
	markup    *telegram.InlineKeyboardMarkup
}

type sentDoc struct {
	chatID   int64
	filename string
	data     []byte
}

func (f *fakeTelegram) GetMe(context.Context) (telegram.User, error) {
	return telegram.User{ID: 99, IsBot: true, Username: "fitball_test_bot"}, nil
}

func (f *fakeTelegram) GetUpdates(context.Context, int64, int) ([]telegram.Update, error) {
	return nil, nil
}

func (f *fakeTelegram) SetMyCommands(_ context.Context, cmds []telegram.BotCommand) error {
	f.commands = cmds
	return nil
}

func (f *fakeTelegram) SetChatMenuButton(_ context.Context, btn telegram.MenuButton) error {
	f.menuButton = &btn
	return nil
}

func (f *fakeTelegram) SendMessage(_ context.Context, chatID int64, text string, markup *telegram.InlineKeyboardMarkup) (telegram.Message, error) {
	f.nextMsgID++
	f.sentMessages = append(f.sentMessages, sentMsg{chatID: chatID, text: text, markup: markup})
	return telegram.Message{MessageID: f.nextMsgID, Chat: telegram.Chat{ID: chatID}}, nil
}

func (f *fakeTelegram) EditMessageText(_ context.Context, chatID, messageID int64, text string, markup *telegram.InlineKeyboardMarkup) error {
	f.edited = append(f.edited, editedMsg{chatID: chatID, messageID: messageID, text: text, markup: markup})
	return nil
}

func (f *fakeTelegram) DeleteMessage(context.Context, int64, int64) error { return nil }

func (f *fakeTelegram) AnswerCallbackQuery(_ context.Context, callbackID, text string, _ bool) error {
	f.callbacks = append(f.callbacks, callbackID+":"+text)
	return nil
}

func (f *fakeTelegram) SendDocument(_ context.Context, chatID int64, filename string, data []byte, _ string) error {
	f.documents = append(f.documents, sentDoc{chatID: chatID, filename: filename, data: data})
	return nil
}

func (f *fakeTelegram) lastMarkup() *telegram.InlineKeyboardMarkup {
	if len(f.edited) > 0 {
		return f.edited[len(f.edited)-1].markup
	}
	if len(f.sentMessages) > 0 {
		return f.sentMessages[len(f.sentMessages)-1].markup
	}
	return nil
}

func (f *fakeTelegram) lastText() string {
	if len(f.edited) > 0 {
		return f.edited[len(f.edited)-1].text
	}
	if len(f.sentMessages) > 0 {
		return f.sentMessages[len(f.sentMessages)-1].text
	}
	return ""
}

func assertCallbackLimits(t *testing.T, markup *telegram.InlineKeyboardMarkup) {
	t.Helper()
	if markup == nil {
		return
	}
	for _, row := range markup.InlineKeyboard {
		for _, btn := range row {
			if len(btn.CallbackData) > 64 {
				t.Fatalf("callback_data exceeds Telegram 64-byte limit (%d bytes): %q", len(btn.CallbackData), btn.CallbackData)
			}
		}
	}
}

type fakeFitball struct {
	players   []fitball.Player
	teamCount int
	drafts    []fitball.DraftResult
	matches   map[string][]fitball.Match
	present   map[string]time.Time
	nextID    int
}

func newFakeFitball() *fakeFitball {
	a8 := fitball.Attributes{Strength: 8, Speed: 8, Stamina: 8, Dribble: 8, Shooting: 8, Passing: 8, Intelligence: 8, Defence: 8, Goalkeeper: 8}
	a6 := fitball.Attributes{Strength: 6, Speed: 6, Stamina: 6, Dribble: 6, Shooting: 6, Passing: 6, Intelligence: 6, Defence: 6, Goalkeeper: 6}
	return &fakeFitball{
		teamCount: 2,
		players: []fitball.Player{
			{ID: "aaaaaaaa-1111-1111-1111-111111111111", Name: "Ali", Attributes: a8, Overall: 8.0},
			{ID: "bbbbbbbb-2222-2222-2222-222222222222", Name: "Reza", Attributes: a6, Overall: 6.0},
			{ID: "cccccccc-3333-3333-3333-333333333333", Name: "Sina", Attributes: a8, Overall: 8.0},
			{ID: "dddddddd-4444-4444-4444-444444444444", Name: "Navid", Attributes: a6, Overall: 6.0},
		},
		matches: make(map[string][]fitball.Match),
		present: make(map[string]time.Time),
	}
}

func (f *fakeFitball) attendanceSnapshot() fitball.AttendanceState {
	ids := make([]string, 0, len(f.present))
	entries := make([]fitball.AttendanceEntry, 0, len(f.present))
	for id, ts := range f.present {
		ids = append(ids, id)
		entries = append(entries, fitball.AttendanceEntry{PlayerID: id, MarkedAt: ts})
	}
	return fitball.AttendanceState{PresentPlayerIDs: ids, Entries: entries}
}

func (f *fakeFitball) GetAttendance(context.Context) (fitball.AttendanceState, error) {
	return f.attendanceSnapshot(), nil
}

func (f *fakeFitball) SetPlayerAttendance(_ context.Context, playerID string, present bool) (fitball.AttendanceState, error) {
	found := false
	for _, p := range f.players {
		if p.ID == playerID {
			found = true
			break
		}
	}
	if !found {
		return fitball.AttendanceState{}, &fitball.APIError{Status: 404, Code: "NOT_FOUND", Message: "Player not found."}
	}
	if present {
		f.present[playerID] = time.Now().UTC()
	} else {
		delete(f.present, playerID)
	}
	return f.attendanceSnapshot(), nil
}

func (f *fakeFitball) ClearAttendance(context.Context) (fitball.AttendanceState, error) {
	f.present = make(map[string]time.Time)
	return f.attendanceSnapshot(), nil
}

func (f *fakeFitball) Health(context.Context) error { return nil }

func (f *fakeFitball) ListPlayers(context.Context) ([]fitball.Player, error) {
	return append([]fitball.Player(nil), f.players...), nil
}

func (f *fakeFitball) CreatePlayer(_ context.Context, input fitball.PlayerInput) (fitball.Player, error) {
	f.nextID++
	p := fitball.Player{
		ID:         fmt.Sprintf("eeeeeeee-5555-5555-5555-%012d", f.nextID),
		Name:       input.Name,
		Attributes: input.Attributes,
		Overall:    input.Attributes.Overall(),
	}
	f.players = append(f.players, p)
	return p, nil
}

func (f *fakeFitball) UpdatePlayer(_ context.Context, playerID string, input fitball.PlayerInput) (fitball.Player, error) {
	for i := range f.players {
		if f.players[i].ID == playerID {
			f.players[i].Name = input.Name
			f.players[i].Attributes = input.Attributes
			f.players[i].Overall = input.Attributes.Overall()
			return f.players[i], nil
		}
	}
	return fitball.Player{}, &fitball.APIError{Status: 404, Code: "NOT_FOUND", Message: "Player not found."}
}

func (f *fakeFitball) GetTeamCount(context.Context) (int, error) { return f.teamCount, nil }

func (f *fakeFitball) UpdateTeamCount(_ context.Context, tc int) (int, error) {
	f.teamCount = tc
	return tc, nil
}

func (f *fakeFitball) PreviewDraft(_ context.Context, req fitball.PreviewDraftRequest) (fitball.DraftPreview, error) {
	tc := f.teamCount
	if req.TeamCount != nil {
		tc = *req.TeamCount
	}
	byID := make(map[string]fitball.Player)
	for _, p := range f.players {
		byID[p.ID] = p
	}
	teams := make([]fitball.PreviewTeam, tc)
	for i := range teams {
		teams[i].Number = i + 1
	}
	for idx, pid := range req.PlayerIDs {
		p := byID[pid]
		seed := idx/tc + 1
		t := &teams[idx%tc]
		t.Players = append(t.Players, fitball.SnapshotPlayer{
			PlayerID: p.ID, Name: p.Name, Attributes: p.Attributes, Overall: p.Overall, Seed: &seed,
		})
		t.TotalStrength += p.Overall
	}
	return fitball.DraftPreview{
		TeamCount:          tc,
		GeneratedAt:        time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC),
		BalanceGap:         0.0,
		BalanceWithinLimit: true,
		Teams:              teams,
	}, nil
}

func (f *fakeFitball) SaveDraft(_ context.Context, req fitball.SaveDraftRequest) (fitball.DraftResult, error) {
	f.nextID++
	draftID := fmt.Sprintf("11111111-aaaa-bbbb-cccc-%012d", f.nextID)
	byID := make(map[string]fitball.Player)
	for _, p := range f.players {
		byID[p.ID] = p
	}
	teams := make([]fitball.Team, len(req.Teams))
	for i, rt := range req.Teams {
		teamID := fmt.Sprintf("22222222-aaaa-bbbb-cccc-%012d", i+1)
		var sp []fitball.SnapshotPlayer
		total := 0.0
		for _, rp := range rt.Players {
			s := rp.Seed
			ov := rp.Attributes.Overall()
			sp = append(sp, fitball.SnapshotPlayer{
				PlayerID: rp.PlayerID, Name: byID[rp.PlayerID].Name, Attributes: rp.Attributes, Overall: ov, Seed: &s,
			})
			total += ov
		}
		teams[i] = fitball.Team{ID: teamID, Number: rt.Number, TotalStrength: total, Players: sp}
	}
	res := fitball.DraftResult{
		ID:        draftID,
		CreatedAt: time.Date(2026, 12, 22, 12, 5, 0, 0, time.UTC),
		TeamCount: req.TeamCount,
		Teams:     teams,
	}
	f.drafts = append([]fitball.DraftResult{res}, f.drafts...)
	return res, nil
}

func (f *fakeFitball) ListDrafts(context.Context) ([]fitball.DraftHistoryEntry, error) {
	out := make([]fitball.DraftHistoryEntry, len(f.drafts))
	for i, d := range f.drafts {
		ht := make([]fitball.HistoryTeam, len(d.Teams))
		for j, t := range d.Teams {
			hp := make([]fitball.HistoryPlayer, len(t.Players))
			for k, p := range t.Players {
				hp[k] = fitball.HistoryPlayer{PlayerID: p.PlayerID, Name: p.Name, Overall: p.Overall, Seed: p.Seed}
			}
			ht[j] = fitball.HistoryTeam{ID: t.ID, Number: t.Number, TotalStrength: t.TotalStrength, Players: hp}
		}
		out[i] = fitball.DraftHistoryEntry{ID: d.ID, CreatedAt: d.CreatedAt, TeamCount: d.TeamCount, Teams: ht}
	}
	return out, nil
}

func (f *fakeFitball) GetDraft(_ context.Context, id string) (fitball.DraftResult, error) {
	for _, d := range f.drafts {
		if d.ID == id {
			return d, nil
		}
	}
	return fitball.DraftResult{}, &fitball.APIError{Status: 404, Code: "NOT_FOUND", Message: "Draft not found."}
}

func (f *fakeFitball) buildMatchSession(draftID string) fitball.MatchSession {
	d, _ := f.GetDraft(context.Background(), draftID)
	teamNum := make(map[string]int)
	rows := make([]fitball.StandingRow, 0, len(d.Teams))
	for _, t := range d.Teams {
		teamNum[t.ID] = t.Number
		rows = append(rows, fitball.StandingRow{TeamID: t.ID, TeamNumber: t.Number, Position: t.Number})
	}
	return fitball.MatchSession{
		DraftID:    draftID,
		Matches:    append([]fitball.Match(nil), f.matches[draftID]...),
		Standings:  rows,
		MostWins:   []string{},
		MostLosses: []string{},
		TopScorers: []fitball.TopScorer{},
	}
}

func (f *fakeFitball) GetMatchSession(_ context.Context, draftID string) (fitball.MatchSession, error) {
	return f.buildMatchSession(draftID), nil
}

func (f *fakeFitball) CreateMatch(_ context.Context, draftID string, input fitball.MatchInput) (fitball.MatchSession, error) {
	f.nextID++
	d, _ := f.GetDraft(context.Background(), draftID)
	teamNum := make(map[string]int)
	pName := make(map[string]string)
	for _, t := range d.Teams {
		teamNum[t.ID] = t.Number
		for _, p := range t.Players {
			pName[p.PlayerID] = p.Name
		}
	}
	var sides [2]fitball.MatchSide
	for i := 0; i < 2; i++ {
		var scorers []fitball.MatchScorer
		assigned := 0
		for _, sc := range input.Sides[i].Scorers {
			assigned += sc.Goals
			scorers = append(scorers, fitball.MatchScorer{PlayerID: sc.PlayerID, Name: pName[sc.PlayerID], Goals: sc.Goals})
		}
		sides[i] = fitball.MatchSide{
			TeamID:       input.Sides[i].TeamID,
			TeamNumber:   teamNum[input.Sides[i].TeamID],
			Score:        input.Sides[i].Score,
			UnknownGoals: input.Sides[i].Score - assigned,
			Scorers:      scorers,
		}
	}
	outcome := "draw"
	if sides[0].Score > sides[1].Score {
		outcome = "a"
	} else if sides[1].Score > sides[0].Score {
		outcome = "b"
	}
	m := fitball.Match{
		ID:       fmt.Sprintf("33333333-aaaa-bbbb-cccc-%012d", f.nextID),
		Number:   len(f.matches[draftID]) + 1,
		LoggedAt: time.Date(2026, 12, 22, 13, 0, 0, 0, time.UTC),
		Outcome:  outcome,
		Sides:    sides,
	}
	f.matches[draftID] = append(f.matches[draftID], m)
	return f.buildMatchSession(draftID), nil
}

func (f *fakeFitball) ReplaceMatch(_ context.Context, draftID, matchID string, input fitball.MatchInput) (fitball.MatchSession, error) {
	for i, m := range f.matches[draftID] {
		if m.ID == matchID {
			f.matches[draftID][i].Sides[0].Score = input.Sides[0].Score
			f.matches[draftID][i].Sides[1].Score = input.Sides[1].Score
		}
	}
	return f.buildMatchSession(draftID), nil
}

func (f *fakeFitball) DeleteMatch(_ context.Context, draftID, matchID string) (fitball.MatchSession, error) {
	var kept []fitball.Match
	for _, m := range f.matches[draftID] {
		if m.ID != matchID {
			kept = append(kept, m)
		}
	}
	f.matches[draftID] = kept
	return f.buildMatchSession(draftID), nil
}

func sendCmd(b *Bot, chatID int64, chatType string, userID int64, text string) {
	b.HandleUpdate(context.Background(), telegram.Update{
		Message: &telegram.Message{
			MessageID: 1,
			Chat:      telegram.Chat{ID: chatID, Type: chatType},
			From:      &telegram.User{ID: userID},
			Text:      text,
		},
	})
}

func tapBtn(b *Bot, chatID int64, chatType string, userID, msgID int64, data string) {
	b.HandleUpdate(context.Background(), telegram.Update{
		CallbackQuery: &telegram.CallbackQuery{
			ID:      "cb-1",
			From:    telegram.User{ID: userID},
			Message: &telegram.Message{MessageID: msgID, Chat: telegram.Chat{ID: chatID, Type: chatType}},
			Data:    data,
		},
	})
}

func TestBotSetupAndWebAppButton(t *testing.T) {
	tg := &fakeTelegram{}
	api := newFakeFitball()
	b := New(tg, api, Options{
		WebAppURL:     "https://fitball.example.com",
		SupportsWebUI: true,
	})

	if err := b.Setup(context.Background()); err != nil {
		t.Fatalf("Setup failed: %v", err)
	}
	if len(tg.commands) == 0 {
		t.Fatal("expected bot commands registered")
	}
	if tg.menuButton == nil || tg.menuButton.Type != "web_app" || tg.menuButton.WebApp.URL != "https://fitball.example.com" {
		t.Fatalf("expected web_app menu button, got %+v", tg.menuButton)
	}

	// Private chat gets web_app button.
	sendCmd(b, 100, "private", 1, "/start")
	foundWebApp := false
	for _, row := range tg.lastMarkup().InlineKeyboard {
		for _, btn := range row {
			if btn.WebApp != nil && btn.WebApp.URL == "https://fitball.example.com" {
				foundWebApp = true
			}
		}
	}
	if !foundWebApp {
		t.Fatal("expected WebApp button in private chat main menu")
	}

	// Group chat falls back to standard URL button (Telegram forbids web_app buttons in groups).
	sendCmd(b, -200, "supergroup", 1, "/start")
	lastSent := tg.sentMessages[len(tg.sentMessages)-1]
	for _, row := range lastSent.markup.InlineKeyboard {
		for _, btn := range row {
			if btn.WebApp != nil {
				t.Fatal("group chat must not receive web_app button")
			}
		}
	}
}

func TestEndToEndPlayerDraftHistoryMatchFlow(t *testing.T) {
	tg := &fakeTelegram{}
	api := newFakeFitball()
	b := New(tg, api, Options{})

	// 1. Quick-add a 5th player via /addplayer.
	sendCmd(b, 10, "private", 42, "/addplayer Amir 7 8 7 8 7 8 7 8 6")
	if len(api.players) != 5 {
		t.Fatalf("expected 5 players after quick-add, got %d", len(api.players))
	}
	if !strings.Contains(tg.lastText(), "Player Created!") {
		t.Fatalf("expected creation confirmation, got: %s", tg.lastText())
	}
	assertCallbackLimits(t, tg.lastMarkup())

	// 2. Open /players and inspect + edit Ali.
	sendCmd(b, 10, "private", 42, "/players")
	assertCallbackLimits(t, tg.lastMarkup())
	tapBtn(b, 10, "private", 42, 1, "pl:view:aaaaaaaa")
	assertCallbackLimits(t, tg.lastMarkup())
	tapBtn(b, 10, "private", 42, 1, "pf:edit:aaaaaaaa")
	assertCallbackLimits(t, tg.lastMarkup())
	tapBtn(b, 10, "private", 42, 1, "pf:one:0") // Edit Strength
	tapBtn(b, 10, "private", 42, 1, "pf:set:0:10")
	tapBtn(b, 10, "private", 42, 1, "pf:save")
	if api.players[0].Attributes.Strength != 10 {
		t.Fatalf("expected Ali's strength updated to 10, got %d", api.players[0].Attributes.Strength)
	}

	// 3. Open Draft Builder, view seed breakdown, generate preview, export CSV, and save draft.
	sendCmd(b, 10, "private", 42, "/draft")
	assertCallbackLimits(t, tg.lastMarkup())
	tapBtn(b, 10, "private", 42, 1, "dr:seeds")
	if !strings.Contains(tg.lastText(), "Seed Breakdown") {
		t.Fatalf("expected seed breakdown view, got: %s", tg.lastText())
	}
	tapBtn(b, 10, "private", 42, 1, "dr:gen")
	assertCallbackLimits(t, tg.lastMarkup())
	if !strings.Contains(tg.lastText(), "Draft Preview") {
		t.Fatalf("expected draft preview, got: %s", tg.lastText())
	}
	tapBtn(b, 10, "private", 42, 1, "dr:csv")
	if len(tg.documents) != 1 || !strings.HasSuffix(tg.documents[0].filename, ".csv") {
		t.Fatalf("expected CSV document sent, got %+v", tg.documents)
	}
	tapBtn(b, 10, "private", 42, 1, "dr:save")
	if len(api.drafts) != 1 {
		t.Fatalf("expected 1 saved draft, got %d", len(api.drafts))
	}
	draftShort := shortID(api.drafts[0].ID)

	// 4. History & rating snapshot comparison.
	sendCmd(b, 10, "private", 42, "/history")
	assertCallbackLimits(t, tg.lastMarkup())
	tapBtn(b, 10, "private", 42, 1, "hi:view:"+draftShort)
	assertCallbackLimits(t, tg.lastMarkup())
	tapBtn(b, 10, "private", 42, 1, "hi:snaps:"+draftShort)
	assertCallbackLimits(t, tg.lastMarkup())
	tapBtn(b, 10, "private", 42, 1, "hi:snap:aaaaaaaa")
	if !strings.Contains(tg.lastText(), "Rating Snapshot: Ali") {
		t.Fatalf("expected snapshot comparison for Ali, got: %s", tg.lastText())
	}

	// 5. Log match (2-team draft jumps straight to score), type "3-2", assign scorer, save, edit, delete.
	tapBtn(b, 10, "private", 42, 1, "mf:new:"+draftShort)
	assertCallbackLimits(t, tg.lastMarkup())
	sendCmd(b, 10, "private", 42, "3-2")
	tapBtn(b, 10, "private", 42, 1, "mf:step:scorers")
	assertCallbackLimits(t, tg.lastMarkup())
	tapBtn(b, 10, "private", 42, 1, "mf:gs:aaaaaaaa:1")
	tapBtn(b, 10, "private", 42, 1, "mf:save")
	if len(api.matches[api.drafts[0].ID]) != 1 {
		t.Fatalf("expected 1 match saved, got %d", len(api.matches[api.drafts[0].ID]))
	}
	savedMatch := api.matches[api.drafts[0].ID][0]
	if savedMatch.Sides[0].Score != 3 || savedMatch.Sides[1].Score != 2 {
		t.Fatalf("unexpected saved score: %d-%d", savedMatch.Sides[0].Score, savedMatch.Sides[1].Score)
	}

	// Delete with confirmation.
	matchShort := shortID(savedMatch.ID)
	tapBtn(b, 10, "private", 42, 1, "ma:one:"+matchShort)
	tapBtn(b, 10, "private", 42, 1, "ma:delask:"+matchShort)
	tapBtn(b, 10, "private", 42, 1, "ma:del:"+matchShort)
	if len(api.matches[api.drafts[0].ID]) != 0 {
		t.Fatalf("expected match deleted, still have %d", len(api.matches[api.drafts[0].ID]))
	}

	// 6. Settings: update default team count.
	sendCmd(b, 10, "private", 42, "/settings")
	tapBtn(b, 10, "private", 42, 1, "st:set:3")
	if api.teamCount != 3 {
		t.Fatalf("expected default team count updated to 3, got %d", api.teamCount)
	}
}

func TestBotAdminAccessControlAndAttendance(t *testing.T) {
	const (
		admin1 = int64(101)
		admin2 = int64(202)
		viewer = int64(999)
	)
	tg := &fakeTelegram{}
	api := newFakeFitball()
	b := New(tg, api, Options{
		WebAppURL:     "https://fitball.example.com",
		SupportsWebUI: true,
		AdminUserIDs:  []int64{admin1, admin2},
	})

	// Viewer sees read-only menu without Add Player or Draft Builder buttons.
	sendCmd(b, 10, "private", viewer, "/start")
	assertCallbackLimits(t, tg.lastMarkup())
	if !strings.Contains(tg.lastText(), "Read-only mode") {
		t.Fatalf("expected read-only notice for viewer, got: %s", tg.lastText())
	}
	for _, row := range tg.lastMarkup().InlineKeyboard {
		for _, btn := range row {
			if btn.CallbackData == "pf:new" || btn.CallbackData == "dr:cfg" {
				t.Fatalf("viewer should not see admin button %q", btn.CallbackData)
			}
		}
	}

	// Viewer is blocked from /addplayer, /draft, and mutating callbacks.
	sendCmd(b, 10, "private", viewer, "/addplayer Hacker 8 8 8 8 8 8 8 8 8")
	if len(api.players) != 4 {
		t.Fatalf("viewer should not be able to add player, got %d players", len(api.players))
	}
	sendCmd(b, 10, "private", viewer, "/draft")
	if !strings.Contains(tg.lastText(), "Read-Only Access") {
		t.Fatalf("expected read-only denial on /draft, got: %s", tg.lastText())
	}
	tapBtn(b, 10, "private", viewer, 1, "st:set:3")
	if api.teamCount != 2 {
		t.Fatalf("viewer changed teamCount to %d", api.teamCount)
	}

	// Viewer CAN open /attendance and mark themselves Present / unmark.
	sendCmd(b, 10, "group", viewer, "/attendance")
	assertCallbackLimits(t, tg.lastMarkup())
	if !strings.Contains(tg.lastText(), "Present: <b>0 / 4</b>") {
		t.Fatalf("unexpected attendance view: %s", tg.lastText())
	}
	tapBtn(b, 10, "group", viewer, 1, "at:tog:aaaaaaaa:0")
	tapBtn(b, 10, "group", viewer, 1, "at:tog:bbbbbbbb:0")
	if len(api.present) != 2 {
		t.Fatalf("expected 2 present players, got %d", len(api.present))
	}

	// Viewer CANNOT reset attendance or draft present players.
	tapBtn(b, 10, "group", viewer, 1, "at:clear")
	if len(api.present) != 2 {
		t.Fatalf("viewer should not be able to clear attendance")
	}
	tapBtn(b, 10, "group", viewer, 1, "at:draft")
	if len(tg.callbacks) == 0 || !strings.Contains(tg.callbacks[len(tg.callbacks)-1], "Read-only") {
		t.Fatalf("expected read-only alert on at:draft for viewer, got %v", tg.callbacks)
	}

	// Admin2 CAN load present players directly into Draft Builder!
	tapBtn(b, 10, "group", admin2, 1, "at:draft")
	assertCallbackLimits(t, tg.lastMarkup())
	if !strings.Contains(tg.lastText(), "Selected players: <b>2 / 4</b>") {
		t.Fatalf("expected 2 present players loaded into Draft Builder, got: %s", tg.lastText())
	}

	// Admin1 CAN reset attendance for next week.
	tapBtn(b, 10, "group", admin1, 1, "at:clear")
	if len(api.present) != 0 {
		t.Fatalf("expected attendance cleared by admin, still have %d", len(api.present))
	}
}
