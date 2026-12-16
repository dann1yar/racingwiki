package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RaceDetails struct {
	Season    int        `json:"season"`
	Round     int        `json:"round"`
	Name      string     `json:"name"`
	CircuitID string     `json:"circuit_id"`
	RaceAt    *time.Time `json:"race_at"`
}

func GetRaceByRound(ctx context.Context, pool *pgxpool.Pool, year, round int) (*RaceDetails, error) {
	var race RaceDetails

	err := pool.QueryRow(ctx, `
		SELECT season, round, name, circuit_id, race_at
		FROM races
		WHERE season = $1 AND round = $2
	`, year, round).Scan(
		&race.Season,
		&race.Round,
		&race.Name,
		&race.CircuitID,
		&race.RaceAt,
	)
	if err != nil {
		return nil, err
	}

	return &race, nil
}
