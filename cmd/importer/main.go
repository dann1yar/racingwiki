package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	mode := flag.String("mode", "all", "reference | seasons | all")
	from := flag.Int("from", 2020, "first season to import")
	to := flag.Int("to", time.Now().Year(), "last season to import")
	flag.Parse()

	if *mode != "reference" && *mode != "seasons" && *mode != "all" {
		return fmt.Errorf("unknown mode %q", *mode)
	}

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

	if *mode == "reference" || *mode == "all" {
		if err := importReference(ctx, client, pool); err != nil {
			return err
		}
	}
	if *mode == "seasons" || *mode == "all" {
		if err := importSeasons(ctx, client, pool, *from, *to); err != nil {
			return err
		}
	}
	return nil
}

func step(name string, fn func() (int, error)) error {
	n, err := fn()
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	slog.Info("imported", "what", name, "count", n)
	return nil
}

func importReference(ctx context.Context, c *jolpica.Client, pool *pgxpool.Pool) error {
	if err := step("seasons", func() (int, error) {
		items, err := c.Seasons(ctx)
		if err != nil {
			return 0, err
		}
		return len(items), store.UpsertSeasons(ctx, pool, items)
	}); err != nil {
		return err
	}
	if err := step("circuits", func() (int, error) {
		items, err := c.Circuits(ctx)
		if err != nil {
			return 0, err
		}
		return len(items), store.UpsertCircuits(ctx, pool, items)
	}); err != nil {
		return err
	}
	if err := step("constructors", func() (int, error) {
		items, err := c.Constructors(ctx)
		if err != nil {
			return 0, err
		}
		return len(items), store.UpsertConstructors(ctx, pool, items)
	}); err != nil {
		return err
	}
	return step("drivers", func() (int, error) {
		items, err := c.Drivers(ctx)
		if err != nil {
			return 0, err
		}
		return len(items), store.UpsertDrivers(ctx, pool, items)
	})
}

func importSeasons(ctx context.Context, c *jolpica.Client, pool *pgxpool.Pool, from, to int) error {
	for year := from; year <= to; year++ {
		raceCount := 0

		if err := step(fmt.Sprintf("%d races", year), func() (int, error) {
			items, err := c.Races(ctx, year)
			if err != nil {
				return 0, err
			}

			raceCount = len(items)

			return raceCount, store.UpsertRaces(ctx, pool, items)
		}); err != nil {
			return err
		}

		if err := step(fmt.Sprintf("%d results", year), func() (int, error) {
			items, err := c.SeasonResults(ctx, year)
			if err != nil {
				return 0, err
			}

			return len(items), store.UpsertResults(ctx, pool, year, items)
		}); err != nil {
			return err
		}

		for round := 1; round <= raceCount; round++ {
			if err := step(fmt.Sprintf("%d round %d driver standings", year, round), func() (int, error) {
				s, err := c.DriverStandings(ctx, year, round)
				if err != nil || s == nil {
					return 0, err
				}

				return len(s.Items), store.UpsertDriverStandings(ctx, pool, s)
			}); err != nil {
				return err
			}

			if err := step(fmt.Sprintf("%d round %d constructor standings", year, round), func() (int, error) {
				s, err := c.ConstructorStandings(ctx, year, round)
				if err != nil || s == nil {
					return 0, err
				}

				return len(s.Items), store.UpsertConstructorStandings(ctx, pool, s)
			}); err != nil {
				return err
			}
		}
	}

	return nil
}
