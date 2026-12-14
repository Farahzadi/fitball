package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"fitball/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

type migrationConfig struct {
	command     string
	databaseURL string
}

func loadMigrationConfig(args []string) (migrationConfig, error) {
	if len(args) != 1 || (args[0] != "up" && args[0] != "down") {
		return migrationConfig{}, errors.New("usage: migrate up|down")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return migrationConfig{}, errors.New("DATABASE_URL is required")
	}
	return migrationConfig{command: args[0], databaseURL: databaseURL}, nil
}

func run(args []string) error {
	cfg, err := loadMigrationConfig(args)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sql.Open("pgx", cfg.databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("configure goose: %w", err)
	}

	switch cfg.command {
	case "up":
		err = goose.UpContext(ctx, db, ".")
	case "down":
		err = goose.DownContext(ctx, db, ".")
	}
	if err != nil {
		return fmt.Errorf("run migration %s: %w", cfg.command, err)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
