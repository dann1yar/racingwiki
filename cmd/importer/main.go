package importeter

import (
	"context"
	"errors"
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

	circuits, err := client.Circuits(ctx)
	if err != nil {
		return err
	}
	slog.Info("fetched circuits", "count", len(circuits))

	if err := store.UpsertCircuits(ctx, pool, circuits); err != nil {
		return err
	}
	slog.Info("circuits imported")
	return nil
}