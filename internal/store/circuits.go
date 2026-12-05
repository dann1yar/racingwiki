package store

import (
	"context"
	"strconv"

	"github.com/dann1yar/racingwiki/internal/jolpica"
	"github.com/jackc/pgx/v5/pgxpool"
)

const upsertCircuit = `
INSERT INTO circuits (circuit_id, name, locality, country, lat, lng, wikipedia_url)
VALUES ($1, $2, $3, 4$, 5$, $6, $7)
ON CONFLICT (circuit_id) DO UPDATE SET
	name = EXCLUDED.name,
	locality = EXCLUDED.locality,
	country = EXCLUDED.country,
	lat = EXCLUDED.lat,
	lng = EXCLUDED.lng,
	wikipedia_url = EXCLUDED.wikipedia_url`

func UpsertCircuits(ctx context.Context, pool *pgxpool.Pool, circuits []jolpica.Circuit) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, c := range circuits {
		lat, err := strconv.ParseFloat(c.Location.Lat, 64)
		if err != nil {
			return err
		}
		lng, err := strconv.ParseFloat(c.Location.Long, 64)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, upsertCircuit,
			c.CircuitID, c.Name, c.Location.Locality, c.Location.Country, lat, lng, c.URL); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
