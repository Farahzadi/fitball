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

	"fitball/internal/config"
	"fitball/internal/migrate"
	"fitball/internal/store"
	"fitball/migrations"

	"github.com/pressly/goose/v3"
)

func run(args []string) error {
	if len(args) != 1 || (args[0] != "up" && args[0] != "down") {
		return errors.New("usage: migrate up|down")
	}
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	database, err := store.OpenWithRetry(ctx, cfg.DatabaseURL, cfg.DatabaseTarget(), cfg.DBConnectTimeout)
	if err != nil {
		return err
	}
	defer database.Close()

	if args[0] == "down" {
		return down(ctx, database.DB())
	}
	result, err := migrate.Up(ctx, database.DB())
	if err != nil {
		return err
	}
	for _, name := range result.Applied {
		log.Printf("applied %s", name)
	}
	log.Printf("%d applied, now at version %d", len(result.Applied), result.DBVersion)
	return nil
}

func down(ctx context.Context, db *sql.DB) error {
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("configure goose: %w", err)
	}
	if err := goose.DownContext(ctx, db, "."); err != nil {
		return fmt.Errorf("run migration down: %w", err)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
