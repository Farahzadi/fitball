package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"fitball/internal/domain"
)

var ErrDraftNotFound = errors.New("draft result not found")

// memberOrder lists complete seeds in order, then the remainder; drafts saved
// before seeds were stored (seed NULL) fall back to overall descending.
const memberOrder = `(dp.seed = 0) ASC NULLS FIRST, dp.seed ASC, dp.overall DESC, dp.player_id ASC`

func seedPointer(seed sql.NullInt16) *int {
	if !seed.Valid {
		return nil
	}
	value := int(seed.Int16)
	return &value
}

type draftQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// PlayersByIDs returns the current pool players with the given IDs, in the
// given order. IDs not in the pool are reported together as an
// *domain.UnknownPlayersError.
func (postgres *Postgres) PlayersByIDs(ctx context.Context, ids []string) ([]domain.Player, error) {
	rows, err := postgres.db.QueryContext(ctx, `SELECT `+playerColumns+` FROM players WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, fmt.Errorf("read selected players: %w", err)
	}
	found, err := scanPlayerRows(rows)
	if err != nil {
		return nil, err
	}
	return orderPlayers(ids, found)
}

func scanPlayerRows(rows *sql.Rows) (map[string]domain.Player, error) {
	defer rows.Close()
	found := make(map[string]domain.Player)
	for rows.Next() {
		player, err := scanPlayer(rows)
		if err != nil {
			return nil, fmt.Errorf("scan selected player: %w", err)
		}
		found[player.ID] = player
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read selected players: %w", err)
	}
	return found, nil
}

func orderPlayers(ids []string, found map[string]domain.Player) ([]domain.Player, error) {
	players := make([]domain.Player, 0, len(ids))
	var unknown []string
	for _, id := range ids {
		player, ok := found[id]
		if !ok {
			unknown = append(unknown, id)
			continue
		}
		players = append(players, player)
	}
	if len(unknown) > 0 {
		return nil, &domain.UnknownPlayersError{PlayerIDs: unknown}
	}
	return players, nil
}

// SaveDraft stores a previewed assignment exactly as given (FR-017a). It runs
// in one transaction: the players are locked for share, unknown players and
// players whose attributes no longer match the preview reject the save, and
// otherwise the draft, teams, snapshots (current names, previewed ratings and
// seeds) and memberships are inserted. created_at is the save time. Callers
// validate the assignment's structure with domain.ValidateAssignment first.
func (postgres *Postgres) SaveDraft(ctx context.Context, teamCount int, teams []domain.AssignmentTeam) (domain.DraftResult, error) {
	tx, err := postgres.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return domain.DraftResult{}, fmt.Errorf("begin draft transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	ids := make([]string, 0)
	for _, team := range teams {
		for _, player := range team.Players {
			ids = append(ids, player.PlayerID)
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT `+playerColumns+` FROM players WHERE id = ANY($1::uuid[]) FOR SHARE`, ids)
	if err != nil {
		return domain.DraftResult{}, fmt.Errorf("read draft players: %w", err)
	}
	found, err := scanPlayerRows(rows)
	if err != nil {
		return domain.DraftResult{}, err
	}
	if _, err := orderPlayers(ids, found); err != nil {
		return domain.DraftResult{}, err
	}
	var stale []string
	for _, team := range teams {
		for _, player := range team.Players {
			if found[player.PlayerID].Attributes != player.Attributes {
				stale = append(stale, player.PlayerID)
			}
		}
	}
	if len(stale) > 0 {
		return domain.DraftResult{}, &domain.StalePreviewError{PlayerIDs: stale}
	}

	var draftID string
	if err := tx.QueryRowContext(ctx, `INSERT INTO draft_results (team_count) VALUES ($1) RETURNING id`, teamCount).Scan(&draftID); err != nil {
		return domain.DraftResult{}, fmt.Errorf("insert draft result: %w", err)
	}
	for _, team := range teams {
		var teamID string
		if err := tx.QueryRowContext(ctx, `INSERT INTO teams (id, draft_result_id, number) VALUES (gen_random_uuid(), $1, $2) RETURNING id`, draftID, team.Number).Scan(&teamID); err != nil {
			return domain.DraftResult{}, fmt.Errorf("insert team %d: %w", team.Number, err)
		}
		for _, assigned := range team.Players {
			current := found[assigned.PlayerID]
			if err := insertDraftPlayer(ctx, tx, draftID, teamID, current, assigned.Seed); err != nil {
				return domain.DraftResult{}, err
			}
		}
	}
	result, err := readDraft(ctx, tx, draftID)
	if err != nil {
		return domain.DraftResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.DraftResult{}, fmt.Errorf("commit draft transaction: %w", err)
	}
	return result, nil
}

func insertDraftPlayer(ctx context.Context, tx *sql.Tx, draftID, teamID string, player domain.Player, seed int) error {
	attributes := player.Attributes
	var snapshotID string
	err := tx.QueryRowContext(ctx, `INSERT INTO draft_players (
		id, draft_result_id, player_id, name, strength, speed, stamina, dribble,
		shooting, passing, intelligence, defence, goalkeeper, seed
	) VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	RETURNING id`, draftID, player.ID, player.Name, attributes.Strength, attributes.Speed,
		attributes.Stamina, attributes.Dribble, attributes.Shooting, attributes.Passing,
		attributes.Intelligence, attributes.Defence, attributes.Goalkeeper, seed).Scan(&snapshotID)
	if err != nil {
		return fmt.Errorf("insert draft player %s: %w", player.ID, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO team_players (draft_result_id, team_id, draft_player_id) VALUES ($1, $2, $3)`, draftID, teamID, snapshotID); err != nil {
		return fmt.Errorf("insert team membership: %w", err)
	}
	return nil
}

func (postgres *Postgres) GetDraft(ctx context.Context, id string) (domain.DraftResult, error) {
	return readDraft(ctx, postgres.db, id)
}

func readDraft(ctx context.Context, queryer draftQueryer, id string) (domain.DraftResult, error) {
	var result domain.DraftResult
	err := queryer.QueryRowContext(ctx, `SELECT id, created_at, team_count FROM draft_results WHERE id = $1`, id).Scan(&result.ID, &result.CreatedAt, &result.TeamCount)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.DraftResult{}, ErrDraftNotFound
	}
	if err != nil {
		return domain.DraftResult{}, fmt.Errorf("read draft result: %w", err)
	}
	result.CreatedAt = result.CreatedAt.UTC()
	teams, err := readDraftTeams(ctx, queryer, result.ID)
	if err != nil {
		return domain.DraftResult{}, err
	}
	result.Teams = teams
	return result, nil
}

func readDraftTeams(ctx context.Context, queryer draftQueryer, draftID string) ([]domain.Team, error) {
	rows, err := queryer.QueryContext(ctx, `SELECT id, number FROM teams WHERE draft_result_id = $1 ORDER BY number ASC`, draftID)
	if err != nil {
		return nil, fmt.Errorf("read draft teams: %w", err)
	}
	teams := make([]domain.Team, 0)
	for rows.Next() {
		team := domain.Team{DraftResultID: draftID, Players: make([]domain.SnapshotPlayer, 0)}
		if err := rows.Scan(&team.ID, &team.Number); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan draft team: %w", err)
		}
		teams = append(teams, team)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("read draft teams: %w", err)
	}
	rows.Close()

	for index := range teams {
		team := &teams[index]
		playerRows, err := queryer.QueryContext(ctx, `SELECT
			dp.id, dp.player_id, dp.name, dp.strength, dp.speed, dp.stamina,
			dp.dribble, dp.shooting, dp.passing, dp.intelligence, dp.defence,
			dp.goalkeeper, dp.overall, dp.seed
		FROM team_players AS membership
		JOIN draft_players AS dp ON dp.id = membership.draft_player_id
			AND dp.draft_result_id = membership.draft_result_id
		WHERE membership.team_id = $1 AND membership.draft_result_id = $2
		ORDER BY `+memberOrder, team.ID, draftID)
		if err != nil {
			return nil, fmt.Errorf("read snapshot memberships: %w", err)
		}
		for playerRows.Next() {
			player := domain.SnapshotPlayer{DraftResultID: draftID}
			var seed sql.NullInt16
			if err := playerRows.Scan(&player.ID, &player.PlayerID, &player.Name,
				&player.Attributes.Strength, &player.Attributes.Speed, &player.Attributes.Stamina,
				&player.Attributes.Dribble, &player.Attributes.Shooting, &player.Attributes.Passing,
				&player.Attributes.Intelligence, &player.Attributes.Defence, &player.Attributes.Goalkeeper,
				&player.Overall, &seed); err != nil {
				playerRows.Close()
				return nil, fmt.Errorf("scan snapshot membership: %w", err)
			}
			player.Seed = seedPointer(seed)
			team.Players = append(team.Players, player)
			team.TotalStrength = math.Round((team.TotalStrength+player.Overall)*10) / 10
		}
		if err := playerRows.Err(); err != nil {
			playerRows.Close()
			return nil, fmt.Errorf("read snapshot memberships: %w", err)
		}
		playerRows.Close()
	}
	return teams, nil
}

func (postgres *Postgres) ListDrafts(ctx context.Context) ([]domain.DraftHistoryEntry, error) {
	rows, err := postgres.QueryContext(ctx, `SELECT id, created_at, team_count FROM draft_results ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list draft history: %w", err)
	}
	entries := make([]domain.DraftHistoryEntry, 0)
	for rows.Next() {
		var entry domain.DraftHistoryEntry
		if err := rows.Scan(&entry.ID, &entry.CreatedAt, &entry.TeamCount); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan draft history: %w", err)
		}
		entry.CreatedAt = entry.CreatedAt.UTC()
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("list draft history: %w", err)
	}
	rows.Close()

	for index := range entries {
		teams, err := readHistoryTeams(ctx, postgres.db, entries[index].ID)
		if err != nil {
			return nil, err
		}
		entries[index].Teams = teams
	}
	return entries, nil
}

func readHistoryTeams(ctx context.Context, queryer draftQueryer, draftID string) ([]domain.HistoryTeam, error) {
	rows, err := queryer.QueryContext(ctx, `SELECT id, number FROM teams WHERE draft_result_id = $1 ORDER BY number ASC`, draftID)
	if err != nil {
		return nil, fmt.Errorf("read history teams: %w", err)
	}
	teams := make([]domain.HistoryTeam, 0)
	for rows.Next() {
		team := domain.HistoryTeam{Players: make([]domain.HistoryPlayer, 0)}
		if err := rows.Scan(&team.ID, &team.Number); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan history team: %w", err)
		}
		teams = append(teams, team)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("read history teams: %w", err)
	}
	rows.Close()

	for index := range teams {
		team := &teams[index]
		playerRows, err := queryer.QueryContext(ctx, `SELECT dp.player_id, dp.name, dp.overall, dp.seed
		FROM team_players AS membership
		JOIN draft_players AS dp ON dp.id = membership.draft_player_id
			AND dp.draft_result_id = membership.draft_result_id
		WHERE membership.team_id = $1 AND membership.draft_result_id = $2
		ORDER BY `+memberOrder, team.ID, draftID)
		if err != nil {
			return nil, fmt.Errorf("read history memberships: %w", err)
		}
		for playerRows.Next() {
			var player domain.HistoryPlayer
			var seed sql.NullInt16
			if err := playerRows.Scan(&player.PlayerID, &player.Name, &player.Overall, &seed); err != nil {
				playerRows.Close()
				return nil, fmt.Errorf("scan history membership: %w", err)
			}
			player.Seed = seedPointer(seed)
			team.Players = append(team.Players, player)
			team.TotalStrength = math.Round((team.TotalStrength+player.Overall)*10) / 10
		}
		if err := playerRows.Err(); err != nil {
			playerRows.Close()
			return nil, fmt.Errorf("read history memberships: %w", err)
		}
		playerRows.Close()
	}
	return teams, nil
}
