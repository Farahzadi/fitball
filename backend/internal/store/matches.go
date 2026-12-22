package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fitball/internal/domain"
)

var ErrMatchNotFound = errors.New("match not found")

// ListMatches returns the draft's matches in logging order (seq). Match
// numbers and derived fields are left to domain.SummarizeMatches. It issues
// two queries (matches, goals) after checking the draft exists.
func (postgres *Postgres) ListMatches(ctx context.Context, draftID string) ([]domain.Match, error) {
	if err := requireDraft(ctx, postgres.db, draftID); err != nil {
		return nil, err
	}
	rows, err := postgres.db.QueryContext(ctx, `SELECT id, team_a_id, team_a_score, team_b_id, team_b_score, logged_at
		FROM matches WHERE draft_result_id = $1 ORDER BY seq ASC`, draftID)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}
	matches := make([]domain.Match, 0)
	index := make(map[string]int)
	for rows.Next() {
		var match domain.Match
		if err := rows.Scan(&match.ID, &match.Sides[0].TeamID, &match.Sides[0].Score,
			&match.Sides[1].TeamID, &match.Sides[1].Score, &match.LoggedAt); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan match: %w", err)
		}
		match.LoggedAt = match.LoggedAt.UTC()
		match.Sides[0].Scorers = []domain.MatchScorer{}
		match.Sides[1].Scorers = []domain.MatchScorer{}
		index[match.ID] = len(matches)
		matches = append(matches, match)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("list matches: %w", err)
	}
	rows.Close()
	if len(matches) == 0 {
		return matches, nil
	}

	goalRows, err := postgres.db.QueryContext(ctx, `SELECT g.match_id, g.side, dp.player_id, dp.name, t.number, g.goals
		FROM match_goals AS g
		JOIN draft_players AS dp ON dp.id = g.draft_player_id AND dp.draft_result_id = g.draft_result_id
		JOIN team_players AS tp ON tp.draft_player_id = dp.id
		JOIN teams AS t ON t.id = tp.team_id
		WHERE g.draft_result_id = $1
		ORDER BY g.goals DESC, dp.name ASC, dp.player_id ASC`, draftID)
	if err != nil {
		return nil, fmt.Errorf("list match goals: %w", err)
	}
	defer goalRows.Close()
	for goalRows.Next() {
		var matchID string
		var side int
		var scorer domain.MatchScorer
		if err := goalRows.Scan(&matchID, &side, &scorer.PlayerID, &scorer.Name, &scorer.DraftedTeamNumber, &scorer.Goals); err != nil {
			return nil, fmt.Errorf("scan match goal: %w", err)
		}
		position, ok := index[matchID]
		if !ok || side < 1 || side > 2 {
			continue
		}
		matches[position].Sides[side-1].Scorers = append(matches[position].Sides[side-1].Scorers, scorer)
	}
	if err := goalRows.Err(); err != nil {
		return nil, fmt.Errorf("list match goals: %w", err)
	}
	return matches, nil
}

// CreateMatch appends a match (and its scorers) in one transaction. The
// input must already be validated against the draft by domain.ValidateMatch.
func (postgres *Postgres) CreateMatch(ctx context.Context, draftID string, input domain.MatchInput) error {
	return postgres.WithTx(ctx, func(tx *sql.Tx) error {
		if err := requireDraft(ctx, tx, draftID); err != nil {
			return err
		}
		var matchID string
		err := tx.QueryRowContext(ctx, `INSERT INTO matches (draft_result_id, team_a_id, team_a_score, team_b_id, team_b_score)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			draftID, input.Sides[0].TeamID, input.Sides[0].Score, input.Sides[1].TeamID, input.Sides[1].Score).Scan(&matchID)
		if err != nil {
			return fmt.Errorf("insert match: %w", err)
		}
		return insertGoals(ctx, tx, draftID, matchID, input)
	})
}

// ReplaceMatch replaces a match's teams, scores and scorers in one
// transaction. Its position (seq) and logged_at never change.
func (postgres *Postgres) ReplaceMatch(ctx context.Context, draftID, matchID string, input domain.MatchInput) error {
	return postgres.WithTx(ctx, func(tx *sql.Tx) error {
		if err := requireDraft(ctx, tx, draftID); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `UPDATE matches
			SET team_a_id = $3, team_a_score = $4, team_b_id = $5, team_b_score = $6, updated_at = clock_timestamp()
			WHERE id = $1 AND draft_result_id = $2`,
			matchID, draftID, input.Sides[0].TeamID, input.Sides[0].Score, input.Sides[1].TeamID, input.Sides[1].Score)
		if err != nil {
			return fmt.Errorf("update match: %w", err)
		}
		if err := requireAffected(result, ErrMatchNotFound); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM match_goals WHERE match_id = $1 AND draft_result_id = $2`, matchID, draftID); err != nil {
			return fmt.Errorf("delete match goals: %w", err)
		}
		return insertGoals(ctx, tx, draftID, matchID, input)
	})
}

// DeleteMatch removes a match; its goals cascade.
func (postgres *Postgres) DeleteMatch(ctx context.Context, draftID, matchID string) error {
	return postgres.WithTx(ctx, func(tx *sql.Tx) error {
		if err := requireDraft(ctx, tx, draftID); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `DELETE FROM matches WHERE id = $1 AND draft_result_id = $2`, matchID, draftID)
		if err != nil {
			return fmt.Errorf("delete match: %w", err)
		}
		return requireAffected(result, ErrMatchNotFound)
	})
}

type matchExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func requireDraft(ctx context.Context, queryer matchExecer, draftID string) error {
	var found bool
	err := queryer.QueryRowContext(ctx, `SELECT true FROM draft_results WHERE id = $1`, draftID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDraftNotFound
	}
	if err != nil {
		return fmt.Errorf("check draft: %w", err)
	}
	return nil
}

func requireAffected(result sql.Result, notFound error) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return notFound
	}
	return nil
}

// insertGoals maps each scorer's pool player ID to this draft's snapshot row.
func insertGoals(ctx context.Context, tx *sql.Tx, draftID, matchID string, input domain.MatchInput) error {
	for sideIndex, side := range input.Sides {
		for _, scorer := range side.Scorers {
			result, err := tx.ExecContext(ctx, `INSERT INTO match_goals (match_id, draft_result_id, side, draft_player_id, goals)
				SELECT $1, $2, $3, id, $5 FROM draft_players WHERE draft_result_id = $2 AND player_id = $4`,
				matchID, draftID, sideIndex+1, scorer.PlayerID, scorer.Goals)
			if err != nil {
				return fmt.Errorf("insert match goal: %w", err)
			}
			if err := requireAffected(result, fmt.Errorf("scorer %s is not in draft %s", scorer.PlayerID, draftID)); err != nil {
				return err
			}
		}
	}
	return nil
}
