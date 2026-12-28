package bot

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"fitball/internal/fitball"
)

// SessionSnapshot is the JSON-serializable state stored per (chatID, userID)
// so multi-step Telegram wizards survive serverless cold starts.
type SessionSnapshot struct {
	InputMode        string            `json:"inputMode,omitempty"`
	PlayerPage       int               `json:"playerPage,omitempty"`
	PlayerSearch     string            `json:"playerSearch,omitempty"`
	PlayerSeedFilter int               `json:"playerSeedFilter,omitempty"`
	PlayerForm       *playerFormJSON   `json:"playerForm,omitempty"`
	Draft            *draftSessionJSON `json:"draft,omitempty"`
	HistoryPage      int               `json:"historyPage,omitempty"`
	ActiveDraftID    string            `json:"activeDraftId,omitempty"`
	MatchForm        *matchFormJSON    `json:"matchForm,omitempty"`
}

type playerFormJSON struct {
	IsEdit         bool               `json:"isEdit,omitempty"`
	PlayerID       string             `json:"playerId,omitempty"`
	Name           string             `json:"name,omitempty"`
	Attrs          fitball.Attributes `json:"attrs"`
	Step           int                `json:"step"`
	ReturnToReview bool               `json:"returnToReview,omitempty"`
}

type draftSessionJSON struct {
	Initialized bool                  `json:"initialized,omitempty"`
	Selected    map[string]bool       `json:"selected,omitempty"`
	TeamCount   int                   `json:"teamCount,omitempty"`
	Page        int                   `json:"page,omitempty"`
	Preview     *fitball.DraftPreview `json:"preview,omitempty"`
	Saved       *fitball.DraftResult  `json:"saved,omitempty"`
}

type matchFormJSON struct {
	DraftID        string         `json:"draftId,omitempty"`
	EditMatchID    string         `json:"editMatchId,omitempty"`
	Step           string         `json:"step,omitempty"`
	TeamAID        string         `json:"teamAId,omitempty"`
	TeamANum       int            `json:"teamANum,omitempty"`
	TeamBID        string         `json:"teamBId,omitempty"`
	TeamBNum       int            `json:"teamBNum,omitempty"`
	ScoreA         int            `json:"scoreA,omitempty"`
	ScoreB         int            `json:"scoreB,omitempty"`
	ScorersA       map[string]int `json:"scorersA,omitempty"`
	ScorersB       map[string]int `json:"scorersB,omitempty"`
	ScorerSide     int            `json:"scorerSide,omitempty"`
	ScorerPage     int            `json:"scorerPage,omitempty"`
	ShowAllPlayers bool           `json:"showAllPlayers,omitempty"`
}

// SessionStore persists bot wizard sessions across serverless invocations.
type SessionStore interface {
	Load(ctx context.Context, chatID, userID int64) (SessionSnapshot, bool, error)
	Save(ctx context.Context, chatID, userID int64, snap SessionSnapshot) error
}

// PostgresSessionStore stores bot sessions in a JSONB table in PostgreSQL.
type PostgresSessionStore struct {
	db *sql.DB
}

func NewPostgresSessionStore(db *sql.DB) *PostgresSessionStore {
	return &PostgresSessionStore{db: db}
}

func (s *PostgresSessionStore) EnsureSchema(ctx context.Context) error {
	const query = `
		CREATE TABLE IF NOT EXISTS telegram_bot_sessions (
			chat_id BIGINT NOT NULL,
			user_id BIGINT NOT NULL,
			state JSONB NOT NULL DEFAULT '{}'::jsonb,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (chat_id, user_id)
		)`
	_, err := s.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("ensure telegram_bot_sessions table: %w", err)
	}
	return nil
}

func (s *PostgresSessionStore) Load(ctx context.Context, chatID, userID int64) (SessionSnapshot, bool, error) {
	var raw []byte
	err := s.db.QueryRowContext(
		ctx,
		`SELECT state FROM telegram_bot_sessions WHERE chat_id = $1 AND user_id = $2`,
		chatID, userID,
	).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return SessionSnapshot{}, false, nil
	}
	if err != nil {
		return SessionSnapshot{}, false, fmt.Errorf("load telegram session: %w", err)
	}
	var snap SessionSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return SessionSnapshot{}, false, fmt.Errorf("decode telegram session: %w", err)
	}
	return snap, true, nil
}

func (s *PostgresSessionStore) Save(ctx context.Context, chatID, userID int64, snap SessionSnapshot) error {
	raw, err := json.Marshal(snap)
	if err != nil {
		return fmt.Errorf("encode telegram session: %w", err)
	}
	_, err = s.db.ExecContext(
		ctx,
		`INSERT INTO telegram_bot_sessions (chat_id, user_id, state, updated_at)
		 VALUES ($1, $2, $3::jsonb, now())
		 ON CONFLICT (chat_id, user_id)
		 DO UPDATE SET state = EXCLUDED.state, updated_at = now()`,
		chatID, userID, string(raw),
	)
	if err != nil {
		return fmt.Errorf("save telegram session: %w", err)
	}
	return nil
}

func (s *userSession) toSnapshot() SessionSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap := SessionSnapshot{
		InputMode:        s.inputMode,
		PlayerPage:       s.playerPage,
		PlayerSearch:     s.playerSearch,
		PlayerSeedFilter: s.playerSeedFilter,
		HistoryPage:      s.historyPage,
		ActiveDraftID:    s.activeDraftID,
	}
	if s.playerForm != nil {
		snap.PlayerForm = &playerFormJSON{
			IsEdit:         s.playerForm.isEdit,
			PlayerID:       s.playerForm.playerID,
			Name:           s.playerForm.name,
			Attrs:          s.playerForm.attrs,
			Step:           s.playerForm.step,
			ReturnToReview: s.playerForm.returnToReview,
		}
	}
	if s.draft != nil {
		sel := make(map[string]bool, len(s.draft.selected))
		for k, v := range s.draft.selected {
			sel[k] = v
		}
		snap.Draft = &draftSessionJSON{
			Initialized: s.draft.initialized,
			Selected:    sel,
			TeamCount:   s.draft.teamCount,
			Page:        s.draft.page,
			Preview:     s.draft.preview,
			Saved:       s.draft.saved,
		}
	}
	if s.matchForm != nil {
		scA := make(map[string]int, len(s.matchForm.scorersA))
		for k, v := range s.matchForm.scorersA {
			scA[k] = v
		}
		scB := make(map[string]int, len(s.matchForm.scorersB))
		for k, v := range s.matchForm.scorersB {
			scB[k] = v
		}
		snap.MatchForm = &matchFormJSON{
			DraftID:        s.matchForm.draftID,
			EditMatchID:    s.matchForm.editMatchID,
			Step:           s.matchForm.step,
			TeamAID:        s.matchForm.teamAID,
			TeamANum:       s.matchForm.teamANum,
			TeamBID:        s.matchForm.teamBID,
			TeamBNum:       s.matchForm.teamBNum,
			ScoreA:         s.matchForm.scoreA,
			ScoreB:         s.matchForm.scoreB,
			ScorersA:       scA,
			ScorersB:       scB,
			ScorerSide:     s.matchForm.scorerSide,
			ScorerPage:     s.matchForm.scorerPage,
			ShowAllPlayers: s.matchForm.showAllPlayers,
		}
	}
	return snap
}

func (s *userSession) applySnapshot(snap SessionSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inputMode = snap.InputMode
	s.playerPage = snap.PlayerPage
	s.playerSearch = snap.PlayerSearch
	s.playerSeedFilter = snap.PlayerSeedFilter
	s.historyPage = snap.HistoryPage
	s.activeDraftID = snap.ActiveDraftID
	if snap.PlayerForm != nil {
		s.playerForm = &playerFormState{
			isEdit:         snap.PlayerForm.IsEdit,
			playerID:       snap.PlayerForm.PlayerID,
			name:           snap.PlayerForm.Name,
			attrs:          snap.PlayerForm.Attrs,
			step:           snap.PlayerForm.Step,
			returnToReview: snap.PlayerForm.ReturnToReview,
		}
	} else {
		s.playerForm = nil
	}
	if snap.Draft != nil {
		sel := make(map[string]bool, len(snap.Draft.Selected))
		for k, v := range snap.Draft.Selected {
			sel[k] = v
		}
		s.draft = &draftSessionState{
			initialized: snap.Draft.Initialized,
			selected:    sel,
			teamCount:   snap.Draft.TeamCount,
			page:        snap.Draft.Page,
			preview:     snap.Draft.Preview,
			saved:       snap.Draft.Saved,
		}
	} else {
		s.draft = nil
	}
	if snap.MatchForm != nil {
		scA := make(map[string]int, len(snap.MatchForm.ScorersA))
		for k, v := range snap.MatchForm.ScorersA {
			scA[k] = v
		}
		scB := make(map[string]int, len(snap.MatchForm.ScorersB))
		for k, v := range snap.MatchForm.ScorersB {
			scB[k] = v
		}
		s.matchForm = &matchFormState{
			draftID:        snap.MatchForm.DraftID,
			editMatchID:    snap.MatchForm.EditMatchID,
			step:           snap.MatchForm.Step,
			teamAID:        snap.MatchForm.TeamAID,
			teamANum:       snap.MatchForm.TeamANum,
			teamBID:        snap.MatchForm.TeamBID,
			teamBNum:       snap.MatchForm.TeamBNum,
			scoreA:         snap.MatchForm.ScoreA,
			scoreB:         snap.MatchForm.ScoreB,
			scorersA:       scA,
			scorersB:       scB,
			scorerSide:     snap.MatchForm.ScorerSide,
			scorerPage:     snap.MatchForm.ScorerPage,
			showAllPlayers: snap.MatchForm.ShowAllPlayers,
		}
	} else {
		s.matchForm = nil
	}
}
