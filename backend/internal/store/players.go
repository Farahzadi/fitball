package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fitball/internal/domain"
)

const playerColumns = `id, name, strength, speed, stamina, dribble, shooting,
	passing, intelligence, defence, goalkeeper, overall`

var ErrPlayerNotFound = errors.New("player not found")

type playerScanner interface {
	Scan(destinations ...any) error
}

func scanPlayer(scanner playerScanner) (domain.Player, error) {
	var player domain.Player
	err := scanner.Scan(
		&player.ID,
		&player.Name,
		&player.Attributes.Strength,
		&player.Attributes.Speed,
		&player.Attributes.Stamina,
		&player.Attributes.Dribble,
		&player.Attributes.Shooting,
		&player.Attributes.Passing,
		&player.Attributes.Intelligence,
		&player.Attributes.Defence,
		&player.Attributes.Goalkeeper,
		&player.Overall,
	)
	if err != nil {
		return domain.Player{}, err
	}
	return player, nil
}

func (postgres *Postgres) CreatePlayer(ctx context.Context, input domain.PlayerInput) (domain.Player, error) {
	input = domain.NormalizePlayerInput(input)
	query := `INSERT INTO players (
		name, strength, speed, stamina, dribble, shooting, passing,
		intelligence, defence, goalkeeper
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	RETURNING ` + playerColumns

	player, err := scanPlayer(postgres.QueryRowContext(
		ctx,
		query,
		input.Name,
		input.Attributes.Strength,
		input.Attributes.Speed,
		input.Attributes.Stamina,
		input.Attributes.Dribble,
		input.Attributes.Shooting,
		input.Attributes.Passing,
		input.Attributes.Intelligence,
		input.Attributes.Defence,
		input.Attributes.Goalkeeper,
	))
	if err != nil {
		return domain.Player{}, fmt.Errorf("create player: %w", err)
	}
	return player, nil
}

func (postgres *Postgres) UpdatePlayer(ctx context.Context, id string, input domain.PlayerInput) (domain.Player, error) {
	input = domain.NormalizePlayerInput(input)
	query := `UPDATE players SET
		name = $2, strength = $3, speed = $4, stamina = $5, dribble = $6,
		shooting = $7, passing = $8, intelligence = $9, defence = $10,
		goalkeeper = $11
	WHERE id = $1
	RETURNING ` + playerColumns

	player, err := scanPlayer(postgres.QueryRowContext(
		ctx,
		query,
		id,
		input.Name,
		input.Attributes.Strength,
		input.Attributes.Speed,
		input.Attributes.Stamina,
		input.Attributes.Dribble,
		input.Attributes.Shooting,
		input.Attributes.Passing,
		input.Attributes.Intelligence,
		input.Attributes.Defence,
		input.Attributes.Goalkeeper,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Player{}, ErrPlayerNotFound
	}
	if err != nil {
		return domain.Player{}, fmt.Errorf("update player: %w", err)
	}
	return player, nil
}

func (postgres *Postgres) ListPlayers(ctx context.Context) ([]domain.Player, error) {
	rows, err := postgres.QueryContext(ctx, `SELECT `+playerColumns+` FROM players ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("list players: %w", err)
	}
	defer rows.Close()

	players := make([]domain.Player, 0)
	for rows.Next() {
		player, err := scanPlayer(rows)
		if err != nil {
			return nil, fmt.Errorf("scan listed player: %w", err)
		}
		players = append(players, player)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list players: %w", err)
	}
	return players, nil
}
