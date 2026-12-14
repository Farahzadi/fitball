package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fitball/internal/domain"
)

func (postgres *Postgres) GetTeamCount(ctx context.Context) (int, error) {
	var count int
	if err := postgres.QueryRowContext(ctx, `SELECT default_team_count FROM app_settings WHERE id = 1`).Scan(&count); err != nil {
		return 0, fmt.Errorf("read default team count: %w", err)
	}
	return count, nil
}

func (postgres *Postgres) UpdateTeamCount(ctx context.Context, count int) (int, error) {
	updated := 0
	err := postgres.WithTx(ctx, func(tx *sql.Tx) error {
		var playerCount int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM players`).Scan(&playerCount); err != nil {
			return fmt.Errorf("count players for settings: %w", err)
		}
		if err := domain.ValidateTeamCount(count, playerCount); err != nil {
			return err
		}
		// Recheck the count in the updating statement so a concurrent pool
		// change cannot make the validated write invalid between statements.
		err := tx.QueryRowContext(ctx, `UPDATE app_settings
			SET default_team_count = $1
			WHERE id = 1 AND $1 BETWEEN 2 AND (SELECT count(*) FROM players)
			RETURNING default_team_count`, count).Scan(&updated)
		if errors.Is(err, sql.ErrNoRows) {
			return &domain.TeamCountError{Count: count, PlayerCount: playerCount}
		}
		if err != nil {
			return fmt.Errorf("update default team count: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return updated, nil
}
