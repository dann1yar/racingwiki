package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/dann1yar/racingwiki/internal/jolpica"
	"github.com/dann1yar/racingwiki/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		slog.Error("importer failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	client := jolpica.New()

	seasons, err := client.Seasons(ctx)
	if err != nil {
		return fmt.Errorf("upsert seasons: %w", err)
	}
	if err := store.UpsertSeasons(ctx, pool, seasons); err != nil {
		return fmt.Errorf("upsert seasons: %w", err)
	}
	slog.Info("seasons importer", "count", len(seasons))

	circuits, err := client.Circuits(ctx)
	if err != nil {
		return err
	}
	if err := store.UpsertCircuits(ctx, pool, circuits); err != nil {
		return fmt.Errorf("upsert circuits: %w", err)
	}
	slog.Info("circuits imported", "count", len(circuits))

	constructors, err := client.Constructors(ctx)
	if err != nil {
		return err
	}
	if err := store.UpsertConstructors(ctx, pool, constructors); err != nil {
		return fmt.Errorf("upsert constructors: %w", err)
	}
	slog.Info("constructors imported", "count", len(constructors))

	drivers, err := client.Drivers(ctx)
	if err != nil {
		return err
	}
	if err := store.UpsertDrivers(ctx, pool, drivers); err != nil {
		return fmt.Errorf("upsert drivers: %w", err)
	}
	slog.Info("drivers imported", "count", len(drivers))
	return nil
}
