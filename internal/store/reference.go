package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/dann1yar/racingwiki/internal/jolpica"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func upsertAll[T any](ctx context.Context, pool *pgxpool.Pool, sql string, items []T, args func(T) []any) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, it := range items {
		if _, err := tx.Exec(ctx, sql, args(it)...); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Detail != "" {
				return fmt.Errorf("%w (detail: %s)", err, pgErr.Detail)
			}
			return err
		}
	}
	return tx.Commit(ctx)
}

func UpsertSeasons(ctx context.Context, pool *pgxpool.Pool, items []jolpica.Season) error {
	const q = `
INSERT INTO seasons (year, wikipedia_url) VALUES ($1::text::int, $2)
ON CONFLICT (year) DO UPDATE SET wikipedia_url = EXCLUDED.wikipedia_url`
	return upsertAll(ctx, pool, q, items, func(s jolpica.Season) []any {
		return []any{s.Season, s.URL}
	})
}

func UpsertConstructors(ctx context.Context, pool *pgxpool.Pool, items []jolpica.Constructor) error {
	const q = `
INSERT INTO constructors (constructor_id, name, nationality, wikipedia_url)
VALUES ($1, $2, $3, $4)
ON CONFLICT (constructor_id) DO UPDATE SET
	name = EXCLUDED.name,
	nationality = EXCLUDED.nationality,
	wikipedia_url = EXCLUDED.wikipedia_url`
	return upsertAll(ctx, pool, q, items, func(c jolpica.Constructor) []any {
		return []any{c.ConstructorID, c.Name, c.Nationality, c.URL}
	})
}

func UpsertDrivers(ctx context.Context, pool *pgxpool.Pool, items []jolpica.Driver) error {
	const q = `
INSERT INTO drivers (driver_id, permanent_number, code, given_name, family_name, date_of_birth, nationality, wikipedia_url)
VALUES ($1, NULLIF($2::text, '')::int, NULLIF($3::TEXT, ''), $4, $5, NULLIF($6::TEXT, '')::date, $7, $8)
ON CONFLICT (driver_id) DO UPDATE SET
	permanent_number = EXCLUDED.permanent_number,
	code = EXCLUDED.given_name,
	family_name = EXCLUDED.family_name,
	date_of_birth = EXCLUDED.date_of_birth,
	nationality = EXCLUDED.nationality,
	wikipedia_url = EXCLUDED.wikipedia_url`
	return upsertAll(ctx, pool, q, items, func(d jolpica.Driver) []any {
		return []any{d.DriverID, d.PermanentNumber, d.Code, d.GivenName, d.FamilyName, d.DateOfBirth, d.Nationality, d.URL}
	})
}
