package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fitball/internal/domain"
)

func (postgres *Postgres) ListAttendance(ctx context.Context) (domain.AttendanceState, error) {
	return listAttendanceFrom(ctx, postgres.db)
}

func (postgres *Postgres) SetPlayerAttendance(ctx context.Context, playerID string, present bool) (domain.AttendanceState, error) {
	var state domain.AttendanceState
	err := postgres.WithTx(ctx, func(tx *sql.Tx) error {
		var exists bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM players WHERE id = $1)`, playerID).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check player for attendance: %w", err)
		}
		if !exists {
			return ErrPlayerNotFound
		}

		if present {
			_, err = tx.ExecContext(
				ctx,
				`INSERT INTO weekly_attendance (player_id) VALUES ($1) ON CONFLICT (player_id) DO NOTHING`,
				playerID,
			)
		} else {
			_, err = tx.ExecContext(
				ctx,
				`DELETE FROM weekly_attendance WHERE player_id = $1`,
				playerID,
			)
		}
		if err != nil {
			return fmt.Errorf("update player attendance: %w", err)
		}

		state, err = listAttendanceFrom(ctx, tx)
		return err
	})
	if err != nil {
		return domain.AttendanceState{}, err
	}
	return state, nil
}

func (postgres *Postgres) ClearAttendance(ctx context.Context) (domain.AttendanceState, error) {
	if _, err := postgres.ExecContext(ctx, `DELETE FROM weekly_attendance`); err != nil {
		return domain.AttendanceState{}, fmt.Errorf("clear weekly attendance: %w", err)
	}
	return domain.AttendanceState{
		PresentPlayerIDs: []string{},
		Entries:          []domain.AttendanceEntry{},
	}, nil
}

type attendanceQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func listAttendanceFrom(ctx context.Context, q attendanceQuerier) (domain.AttendanceState, error) {
	rows, err := q.QueryContext(
		ctx,
		`SELECT player_id, marked_at
		 FROM weekly_attendance
		 ORDER BY marked_at ASC, player_id ASC`,
	)
	if err != nil {
		return domain.AttendanceState{}, fmt.Errorf("list attendance: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	entries := make([]domain.AttendanceEntry, 0)
	for rows.Next() {
		var entry domain.AttendanceEntry
		if err := rows.Scan(&entry.PlayerID, &entry.MarkedAt); err != nil {
			return domain.AttendanceState{}, fmt.Errorf("scan attendance row: %w", err)
		}
		entry.MarkedAt = entry.MarkedAt.UTC()
		ids = append(ids, entry.PlayerID)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.AttendanceState{
				PresentPlayerIDs: []string{},
				Entries:          []domain.AttendanceEntry{},
			}, nil
		}
		return domain.AttendanceState{}, fmt.Errorf("iterate attendance rows: %w", err)
	}
	return domain.AttendanceState{
		PresentPlayerIDs: ids,
		Entries:          entries,
	}, nil
}
