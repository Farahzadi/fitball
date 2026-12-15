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

type draftQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (postgres *Postgres) CreateDraft(ctx context.Context, teamCount *int) (domain.DraftResult, error) {
	tx, err := postgres.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return domain.DraftResult{}, fmt.Errorf("begin draft transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	players, err := listPlayersInTransaction(ctx, tx)
	if err != nil {
		return domain.DraftResult{}, err
	}
	count := 0
	if teamCount == nil {
		if err := tx.QueryRowContext(ctx, `SELECT default_team_count FROM app_settings WHERE id = 1`).Scan(&count); err != nil {
			return domain.DraftResult{}, fmt.Errorf("read default team count: %w", err)
		}
	} else {
		count = *teamCount
	}
	result, err := domain.GenerateDraft(players, count)
	if err != nil {
		return domain.DraftResult{}, err
	}

	if err := tx.QueryRowContext(ctx, `INSERT INTO draft_results (team_count) VALUES ($1) RETURNING id, created_at`, count).Scan(&result.ID, &result.CreatedAt); err != nil {
		return domain.DraftResult{}, fmt.Errorf("insert draft result: %w", err)
	}
	result.CreatedAt = result.CreatedAt.UTC()
	for teamIndex := range result.Teams {
		team := &result.Teams[teamIndex]
		team.DraftResultID = result.ID
		if err := tx.QueryRowContext(ctx, `INSERT INTO teams (id, draft_result_id, number) VALUES (gen_random_uuid(), $1, $2) RETURNING id`, result.ID, team.Number).Scan(&team.ID); err != nil {
			return domain.DraftResult{}, fmt.Errorf("insert team %d: %w", team.Number, err)
		}
		for playerIndex := range team.Players {
			player := &team.Players[playerIndex]
			player.DraftResultID = result.ID
			if err := insertDraftPlayer(ctx, tx, result.ID, team.ID, player); err != nil {
				return domain.DraftResult{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.DraftResult{}, fmt.Errorf("commit draft transaction: %w", err)
	}
	return result, nil
}

func listPlayersInTransaction(ctx context.Context, tx *sql.Tx) ([]domain.Player, error) {
	rows, err := tx.QueryContext(ctx, `SELECT `+playerColumns+` FROM players ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("read draft player pool: %w", err)
	}
	defer rows.Close()
	players := make([]domain.Player, 0)
	for rows.Next() {
		player, err := scanPlayer(rows)
		if err != nil {
			return nil, fmt.Errorf("scan draft player pool: %w", err)
		}
		players = append(players, player)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read draft player pool: %w", err)
	}
	return players, nil
}

func insertDraftPlayer(ctx context.Context, tx *sql.Tx, draftID, teamID string, player *domain.SnapshotPlayer) error {
	attributes := player.Attributes
	err := tx.QueryRowContext(ctx, `INSERT INTO draft_players (
		id, draft_result_id, player_id, name, strength, speed, stamina, dribble,
		shooting, passing, intelligence, defence, goalkeeper
	) VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	RETURNING id`, draftID, player.PlayerID, player.Name, attributes.Strength, attributes.Speed,
		attributes.Stamina, attributes.Dribble, attributes.Shooting, attributes.Passing,
		attributes.Intelligence, attributes.Defence, attributes.Goalkeeper).Scan(&player.ID)
	if err != nil {
		return fmt.Errorf("insert draft player %s: %w", player.PlayerID, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO team_players (draft_result_id, team_id, draft_player_id) VALUES ($1, $2, $3)`, draftID, teamID, player.ID); err != nil {
		return fmt.Errorf("insert team membership: %w", err)
	}
	return nil
}

func (postgres *Postgres) GetDraft(ctx context.Context, id string) (domain.DraftResult, error) {
	var result domain.DraftResult
	err := postgres.QueryRowContext(ctx, `SELECT id, created_at, team_count FROM draft_results WHERE id = $1`, id).Scan(&result.ID, &result.CreatedAt, &result.TeamCount)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.DraftResult{}, ErrDraftNotFound
	}
	if err != nil {
		return domain.DraftResult{}, fmt.Errorf("read draft result: %w", err)
	}
	result.CreatedAt = result.CreatedAt.UTC()
	teams, err := readDraftTeams(ctx, postgres.db, result.ID)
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
			dp.goalkeeper, dp.overall
		FROM team_players AS membership
		JOIN draft_players AS dp ON dp.id = membership.draft_player_id
			AND dp.draft_result_id = membership.draft_result_id
		WHERE membership.team_id = $1 AND membership.draft_result_id = $2
		ORDER BY dp.overall DESC, dp.player_id ASC`, team.ID, draftID)
		if err != nil {
			return nil, fmt.Errorf("read snapshot memberships: %w", err)
		}
		for playerRows.Next() {
			player := domain.SnapshotPlayer{DraftResultID: draftID}
			if err := playerRows.Scan(&player.ID, &player.PlayerID, &player.Name,
				&player.Attributes.Strength, &player.Attributes.Speed, &player.Attributes.Stamina,
				&player.Attributes.Dribble, &player.Attributes.Shooting, &player.Attributes.Passing,
				&player.Attributes.Intelligence, &player.Attributes.Defence, &player.Attributes.Goalkeeper,
				&player.Overall); err != nil {
				playerRows.Close()
				return nil, fmt.Errorf("scan snapshot membership: %w", err)
			}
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
		playerRows, err := queryer.QueryContext(ctx, `SELECT dp.player_id, dp.name, dp.overall
		FROM team_players AS membership
		JOIN draft_players AS dp ON dp.id = membership.draft_player_id
			AND dp.draft_result_id = membership.draft_result_id
		WHERE membership.team_id = $1 AND membership.draft_result_id = $2
		ORDER BY dp.overall DESC, dp.player_id ASC`, team.ID, draftID)
		if err != nil {
			return nil, fmt.Errorf("read history memberships: %w", err)
		}
		for playerRows.Next() {
			var player domain.HistoryPlayer
			if err := playerRows.Scan(&player.PlayerID, &player.Name, &player.Overall); err != nil {
				playerRows.Close()
				return nil, fmt.Errorf("scan history membership: %w", err)
			}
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
