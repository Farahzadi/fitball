package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"fitball/internal/fitball"
	"fitball/internal/telegram"
)

// TelegramAPI is the subset of telegram.Client used by Bot (enables unit testing).
type TelegramAPI interface {
	GetMe(ctx context.Context) (telegram.User, error)
	GetUpdates(ctx context.Context, offset int64, timeoutSec int) ([]telegram.Update, error)
	SetMyCommands(ctx context.Context, commands []telegram.BotCommand) error
	SetChatMenuButton(ctx context.Context, button telegram.MenuButton) error
	SendMessage(ctx context.Context, chatID int64, text string, markup *telegram.InlineKeyboardMarkup) (telegram.Message, error)
	EditMessageText(ctx context.Context, chatID, messageID int64, text string, markup *telegram.InlineKeyboardMarkup) error
	DeleteMessage(ctx context.Context, chatID, messageID int64) error
	AnswerCallbackQuery(ctx context.Context, callbackID, text string, showAlert bool) error
	SendDocument(ctx context.Context, chatID int64, filename string, data []byte, caption string) error
}

// FitballAPI is the subset of fitball.Client used by Bot.
type FitballAPI interface {
	Health(ctx context.Context) error
	ListPlayers(ctx context.Context) ([]fitball.Player, error)
	CreatePlayer(ctx context.Context, input fitball.PlayerInput) (fitball.Player, error)
	UpdatePlayer(ctx context.Context, playerID string, input fitball.PlayerInput) (fitball.Player, error)
	GetTeamCount(ctx context.Context) (int, error)
	UpdateTeamCount(ctx context.Context, teamCount int) (int, error)
	PreviewDraft(ctx context.Context, req fitball.PreviewDraftRequest) (fitball.DraftPreview, error)
	SaveDraft(ctx context.Context, req fitball.SaveDraftRequest) (fitball.DraftResult, error)
	ListDrafts(ctx context.Context) ([]fitball.DraftHistoryEntry, error)
	GetDraft(ctx context.Context, draftID string) (fitball.DraftResult, error)
	GetMatchSession(ctx context.Context, draftID string) (fitball.MatchSession, error)
	CreateMatch(ctx context.Context, draftID string, input fitball.MatchInput) (fitball.MatchSession, error)
	ReplaceMatch(ctx context.Context, draftID, matchID string, input fitball.MatchInput) (fitball.MatchSession, error)
	DeleteMatch(ctx context.Context, draftID, matchID string) (fitball.MatchSession, error)
	GetAttendance(ctx context.Context) (fitball.AttendanceState, error)
	SetPlayerAttendance(ctx context.Context, playerID string, present bool) (fitball.AttendanceState, error)
	ClearAttendance(ctx context.Context) (fitball.AttendanceState, error)
}

const readOnlyAlertText = "🔒 Read-only access: only authorized admins can perform this action."

// Options configures Bot runtime behavior.
type Options struct {
	WebAppURL     string
	SupportsWebUI bool // true when WebAppURL is HTTPS (eligible for Telegram Mini App)
	PollTimeout   time.Duration
	SessionStore  SessionStore // optional persistent session store (required for serverless)
	BotUsername   string       // optional username override (avoids calling getMe on every cold start)
	AdminUserIDs  []int64      // authorized admin Telegram user IDs; empty disables restriction
}

// Bot coordinates Telegram updates and Fitball REST API operations.
type Bot struct {
	tg       TelegramAPI
	api      FitballAPI
	opts     Options
	username string
	adminIDs map[int64]bool

	mu       sync.Mutex
	sessions map[sessionKey]*userSession
}

type sessionKey struct {
	chatID int64
	userID int64
}

type userSession struct {
	mu sync.Mutex

	// Text input mode: "", "player_search", "player_name", "player_attr", "match_score"
	inputMode string

	// Player list state
	playerPage       int
	playerSearch     string
	playerSeedFilter int // 0 = all seeds

	// Create/Edit player wizard state
	playerForm *playerFormState

	// Draft builder state
	draft *draftSessionState

	// History & match viewing state
	historyPage   int
	activeDraftID string

	// Create/Edit match wizard state
	matchForm *matchFormState
}

type playerFormState struct {
	isEdit         bool
	playerID       string
	name           string
	attrs          fitball.Attributes
	step           int  // -1 = review hub, 0..8 = attribute index
	returnToReview bool // true when editing a single attribute from review hub
}

type draftSessionState struct {
	initialized bool
	selected    map[string]bool
	teamCount   int // 0 = follow saved default
	page        int
	preview     *fitball.DraftPreview
	saved       *fitball.DraftResult
}

type matchFormState struct {
	draftID        string
	editMatchID    string // empty when creating a new match
	step           string // "teamA", "teamB", "score", "scorers"
	teamAID        string
	teamANum       int
	teamBID        string
	teamBNum       int
	scoreA         int
	scoreB         int
	scorersA       map[string]int
	scorersB       map[string]int
	scorerSide     int // 0 = side A, 1 = side B
	scorerPage     int
	showAllPlayers bool
}

// uiTarget encapsulates where a view should be rendered (edit existing message or send new).
type uiTarget struct {
	chatID    int64
	chatType  string
	userID    int64
	messageID int64 // 0 means send a new message
}

func (t uiTarget) isPrivate() bool {
	return t.chatType == "private"
}

// New creates a configured Fitball Telegram Bot instance.
func New(tg TelegramAPI, api FitballAPI, opts Options) *Bot {
	if opts.PollTimeout <= 0 {
		opts.PollTimeout = 30 * time.Second
	}
	admins := make(map[int64]bool, len(opts.AdminUserIDs))
	for _, id := range opts.AdminUserIDs {
		if id > 0 {
			admins[id] = true
		}
	}
	return &Bot{
		tg:       tg,
		api:      api,
		opts:     opts,
		username: opts.BotUsername,
		adminIDs: admins,
		sessions: make(map[sessionKey]*userSession),
	}
}

// isAdmin returns true when no admin restriction is configured or userID is authorized.
func (b *Bot) isAdmin(userID int64) bool {
	if len(b.adminIDs) == 0 {
		return true
	}
	return b.adminIDs[userID]
}

func (b *Bot) isRestricted() bool {
	return len(b.adminIDs) > 0
}

func (b *Bot) renderReadOnlyDenied(ctx context.Context, target uiTarget) {
	b.render(ctx, target,
		"🔒 <b>Read-Only Access</b>\n\nOnly authorized admins can make changes. You can still view players, drafts, standings, and mark yourself <b>Present</b> in /attendance.",
		telegram.Keyboard(
			telegram.Row(telegram.Btn("📋 Attendance", "at:view:0")),
			telegram.Row(telegram.Btn("🏠 Main Menu", "m:home")),
		),
	)
}

func (b *Bot) sessionFor(chatID, userID int64) *userSession {
	key := sessionKey{chatID: chatID, userID: userID}
	b.mu.Lock()
	defer b.mu.Unlock()
	sess, ok := b.sessions[key]
	if !ok {
		sess = &userSession{}
		b.sessions[key] = sess
	}
	return sess
}

// Setup registers bot commands and (when HTTPS WebAppURL is configured) the Mini App menu button.
func (b *Bot) Setup(ctx context.Context) error {
	me, err := b.tg.GetMe(ctx)
	if err != nil {
		return fmt.Errorf("telegram getMe: %w", err)
	}
	b.username = me.Username
	log.Printf("connected to Telegram as @%s (id=%d)", me.Username, me.ID)

	commands := []telegram.BotCommand{
		{Command: "start", Description: "Open Fitball main menu"},
		{Command: "menu", Description: "Open Fitball main menu"},
		{Command: "attendance", Description: "Mark yourself Present for this week's game"},
		{Command: "players", Description: "View, search & manage players"},
		{Command: "addplayer", Description: "Add a new player (admins)"},
		{Command: "draft", Description: "Open Draft Builder & generate teams (admins)"},
		{Command: "history", Description: "View saved drafts & match results"},
		{Command: "settings", Description: "View or configure default team count"},
		{Command: "cancel", Description: "Cancel current input wizard"},
		{Command: "help", Description: "Show bot usage & shortcuts"},
	}
	if err := b.tg.SetMyCommands(ctx, commands); err != nil {
		log.Printf("warning: setMyCommands failed: %v", err)
	}

	if b.opts.SupportsWebUI {
		err := b.tg.SetChatMenuButton(ctx, telegram.MenuButton{
			Type:   "web_app",
			Text:   "Fitball App",
			WebApp: &telegram.WebAppInfo{URL: b.opts.WebAppURL},
		})
		if err != nil {
			log.Printf("warning: setChatMenuButton failed: %v", err)
		} else {
			log.Printf("configured Telegram Mini App menu button -> %s", b.opts.WebAppURL)
		}
	}

	return nil
}

// Run starts long-polling Telegram updates until ctx is canceled.
func (b *Bot) Run(ctx context.Context) error {
	var offset int64
	timeoutSec := int(b.opts.PollTimeout.Seconds())
	if timeoutSec < 1 {
		timeoutSec = 30
	}

	for {
		if ctx.Err() != nil {
			return nil
		}
		updates, err := b.tg.GetUpdates(ctx, offset, timeoutSec)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("getUpdates error: %v (retrying in 3s)", err)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(3 * time.Second):
				continue
			}
		}
		for _, upd := range updates {
			if upd.UpdateID >= offset {
				offset = upd.UpdateID + 1
			}
			b.HandleUpdate(ctx, upd)
		}
	}
}

// HandleUpdate dispatches one Telegram update (exported for tests and webhooks).
func (b *Bot) HandleUpdate(ctx context.Context, upd telegram.Update) {
	chatID, userID, hasKey := updateSessionKey(upd)
	if hasKey && b.opts.SessionStore != nil {
		if snap, found, err := b.opts.SessionStore.Load(ctx, chatID, userID); err != nil {
			log.Printf("session load error (%d/%d): %v", chatID, userID, err)
		} else if found {
			b.sessionFor(chatID, userID).applySnapshot(snap)
		}
	}

	if upd.CallbackQuery != nil {
		b.handleCallback(ctx, upd.CallbackQuery)
	} else if upd.Message != nil {
		b.handleMessage(ctx, upd.Message)
	}

	if hasKey && b.opts.SessionStore != nil {
		snap := b.sessionFor(chatID, userID).toSnapshot()
		if err := b.opts.SessionStore.Save(ctx, chatID, userID, snap); err != nil {
			log.Printf("session save error (%d/%d): %v", chatID, userID, err)
		}
	}
}

func updateSessionKey(upd telegram.Update) (chatID, userID int64, ok bool) {
	if upd.CallbackQuery != nil && upd.CallbackQuery.Message != nil {
		return upd.CallbackQuery.Message.Chat.ID, upd.CallbackQuery.From.ID, true
	}
	if upd.Message != nil {
		var uid int64
		if upd.Message.From != nil {
			uid = upd.Message.From.ID
		}
		return upd.Message.Chat.ID, uid, true
	}
	return 0, 0, false
}

func (b *Bot) handleMessage(ctx context.Context, msg *telegram.Message) {
	text := strings.TrimSpace(msg.Text)
	if text == "" {
		return
	}
	var userID int64
	if msg.From != nil {
		userID = msg.From.ID
	}
	target := uiTarget{
		chatID:   msg.Chat.ID,
		chatType: msg.Chat.Type,
		userID:   userID,
	}

	// Commands always take precedence and reset active text prompts (except /cancel which reports).
	if strings.HasPrefix(text, "/") {
		cmd, args := parseCommand(text, b.username)
		if cmd == "" {
			return
		}
		sess := b.sessionFor(target.chatID, target.userID)
		sess.mu.Lock()
		wasMode := sess.inputMode
		if cmd != "cancel" {
			sess.inputMode = ""
		}
		sess.mu.Unlock()

		switch cmd {
		case "start", "menu":
			b.showMainMenu(ctx, target)
		case "help":
			b.showHelp(ctx, target)
		case "attendance":
			b.showAttendance(ctx, target, 0)
		case "players":
			b.showPlayersList(ctx, target, 0)
		case "addplayer":
			if !b.isAdmin(target.userID) {
				b.renderReadOnlyDenied(ctx, target)
				return
			}
			b.handleAddPlayerCommand(ctx, target, args)
		case "draft":
			if !b.isAdmin(target.userID) {
				b.renderReadOnlyDenied(ctx, target)
				return
			}
			b.showDraftConfig(ctx, target)
		case "history":
			b.showHistoryList(ctx, target, 0)
		case "settings":
			b.showSettings(ctx, target)
		case "cancel":
			sess.mu.Lock()
			sess.inputMode = ""
			sess.playerForm = nil
			sess.matchForm = nil
			sess.mu.Unlock()
			if wasMode != "" {
				b.render(ctx, target, "❌ Cancelled.", backToMenuMarkup())
			} else {
				b.render(ctx, target, "Nothing active to cancel.", backToMenuMarkup())
			}
		default:
			if target.isPrivate() {
				b.render(ctx, target, "Unknown command. Use /menu or /help.", backToMenuMarkup())
			}
		}
		return
	}

	// Handle free-text responses when a wizard is waiting for input.
	sess := b.sessionFor(target.chatID, target.userID)
	sess.mu.Lock()
	mode := sess.inputMode
	sess.mu.Unlock()

	switch mode {
	case "player_search":
		b.handlePlayerSearchInput(ctx, target, text)
	case "player_name":
		if !b.isAdmin(target.userID) {
			b.renderReadOnlyDenied(ctx, target)
			return
		}
		b.handlePlayerNameInput(ctx, target, text)
	case "player_attr":
		if !b.isAdmin(target.userID) {
			b.renderReadOnlyDenied(ctx, target)
			return
		}
		b.handlePlayerAttrTextInput(ctx, target, text)
	case "match_score":
		if !b.isAdmin(target.userID) {
			b.renderReadOnlyDenied(ctx, target)
			return
		}
		b.handleMatchScoreTextInput(ctx, target, text)
	default:
		// Ignore normal chatter in group chats; offer menu hint only in private chats.
		if target.isPrivate() {
			b.render(ctx, target, "Use the menu or commands like /attendance, /players, /history, or /help.", backToMenuMarkup())
		}
	}
}

func (b *Bot) handleCallback(ctx context.Context, cq *telegram.CallbackQuery) {
	if cq.Message == nil {
		_ = b.tg.AnswerCallbackQuery(ctx, cq.ID, "", false)
		return
	}
	target := uiTarget{
		chatID:    cq.Message.Chat.ID,
		chatType:  cq.Message.Chat.Type,
		userID:    cq.From.ID,
		messageID: cq.Message.MessageID,
	}

	data := cq.Data
	parts := strings.Split(data, ":")
	if len(parts) == 0 {
		_ = b.tg.AnswerCallbackQuery(ctx, cq.ID, "", false)
		return
	}

	// Navigating away from text-input wizards clears pending text mode unless callback belongs to that wizard.
	sess := b.sessionFor(target.chatID, target.userID)
	if parts[0] != "pf" && parts[0] != "mf" && parts[0] != "ps" {
		sess.mu.Lock()
		sess.inputMode = ""
		sess.mu.Unlock()
	}

	var toast string
	var showAlert bool

	switch parts[0] {
	case "noop":
		// Intentional no-op (e.g. pagination indicator button).
	case "m":
		b.routeMenuCallback(ctx, target, parts)
	case "at":
		toast, showAlert = b.routeAttendanceCallback(ctx, target, parts)
	case "pl":
		toast, showAlert = b.routePlayersCallback(ctx, target, parts)
	case "pf":
		if !b.isAdmin(target.userID) {
			toast, showAlert = readOnlyAlertText, true
		} else {
			toast, showAlert = b.routePlayerFormCallback(ctx, target, parts)
		}
	case "st":
		toast, showAlert = b.routeSettingsCallback(ctx, target, parts)
	case "dr":
		if !b.isAdmin(target.userID) {
			toast, showAlert = readOnlyAlertText, true
		} else {
			toast, showAlert = b.routeDraftCallback(ctx, target, parts)
		}
	case "hi":
		toast, showAlert = b.routeHistoryCallback(ctx, target, parts)
	case "ma":
		toast, showAlert = b.routeMatchCallback(ctx, target, parts)
	case "mf":
		if !b.isAdmin(target.userID) {
			toast, showAlert = readOnlyAlertText, true
		} else {
			toast, showAlert = b.routeMatchFormCallback(ctx, target, parts)
		}
	default:
		toast = "Unknown action"
	}

	_ = b.tg.AnswerCallbackQuery(ctx, cq.ID, toast, showAlert)
}

// render edits the message when target.messageID != 0, or sends a new message otherwise.
func (b *Bot) render(ctx context.Context, target uiTarget, text string, markup *telegram.InlineKeyboardMarkup) {
	if target.messageID != 0 {
		if err := b.tg.EditMessageText(ctx, target.chatID, target.messageID, text, markup); err == nil {
			return
		}
	}
	if _, err := b.tg.SendMessage(ctx, target.chatID, text, markup); err != nil {
		log.Printf("sendMessage to chat %d failed: %v", target.chatID, err)
	}
}

func (b *Bot) renderError(ctx context.Context, target uiTarget, contextLabel string, err error, backCallback string) {
	msg := formatAPIError(err)
	text := fmt.Sprintf("⚠️ <b>%s</b>\n\n%s", esc(contextLabel), esc(msg))
	if backCallback == "" {
		backCallback = "m:home"
	}
	kb := telegram.Keyboard(telegram.Row(telegram.Btn("⬅️ Back", backCallback)))
	b.render(ctx, target, text, kb)
}

func parseCommand(text, botUsername string) (cmd, args string) {
	fields := strings.SplitN(text, " ", 2)
	rawCmd := strings.TrimPrefix(fields[0], "/")
	if len(fields) == 2 {
		args = strings.TrimSpace(fields[1])
	}
	if at := strings.Index(rawCmd, "@"); at >= 0 {
		mentioned := rawCmd[at+1:]
		if botUsername != "" && !strings.EqualFold(mentioned, botUsername) {
			return "", ""
		}
		rawCmd = rawCmd[:at]
	}
	return strings.ToLower(rawCmd), args
}

func formatAPIError(err error) string {
	var apiErr *fitball.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Error()
	}
	return err.Error()
}

func shortID(uuid string) string {
	if len(uuid) >= 8 {
		return uuid[:8]
	}
	return uuid
}

func findPlayerByPrefix(players []fitball.Player, prefix string) (fitball.Player, bool) {
	for _, p := range players {
		if p.ID == prefix || strings.HasPrefix(p.ID, prefix) {
			return p, true
		}
	}
	return fitball.Player{}, false
}

func findDraftEntryByPrefix(entries []fitball.DraftHistoryEntry, prefix string) (fitball.DraftHistoryEntry, bool) {
	for _, e := range entries {
		if e.ID == prefix || strings.HasPrefix(e.ID, prefix) {
			return e, true
		}
	}
	return fitball.DraftHistoryEntry{}, false
}

func findMatchByPrefix(matches []fitball.Match, prefix string) (fitball.Match, bool) {
	for _, m := range matches {
		if m.ID == prefix || strings.HasPrefix(m.ID, prefix) {
			return m, true
		}
	}
	return fitball.Match{}, false
}
