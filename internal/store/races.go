package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Race struct {
	Round     int        `json:"round"`
	Name      string     `json:"name"`
	CircuitID string     `json:"circuit_id"`
	RaceAt    *time.Time `json:"race_at"`
}

func GetRacesBySeason(ctx context.Context, pool *pgxpool.Pool, year int) ([]Race, error) {
	rows, err := pool.Query(ctx, `
		SELECT round, name, circuit_id, race_at
		FROM races
		WHERE season = $1
		ORDER BY round
	`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var races []Race

	for rows.Next() {
		var race Race

		if err := rows.Scan(
			&race.Round,
			&race.Name,
			&race.CircuitID,
			&race.RaceAt,
		); err != nil {
			return nil, err
		}

		races = append(races, race)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return races, nil
}

type RaceSummary struct {
	Season            int     `json:"season"`
	Round             int     `json:"round"`
	RaceName          string  `json:"race_name"`
	CircuitID         string  `json:"circuit_id"`
	TotalDrivers      int     `json:"total_drivers"`
	WinnerID          *string `json:"winner_id"`
	WinnerName        *string `json:"winner_name"`
	WinnerConstructor *string `json:"winner_constructor"`
	TotalPoints       float64 `json:"total_points"`
}

func GetRaceSummary(
	ctx context.Context,
	pool *pgxpool.Pool,
	season int,
	round int,
) (RaceSummary, error) {
	var summary RaceSummary

	err := pool.QueryRow(ctx, `
        SELECT
            races.season,
            races.round,
            races.name,
            races.circuit_id,
            COUNT(results.driver_id),
            (ARRAY_AGG(results.driver_id ORDER BY results.position)
                FILTER (WHERE results.position = 1))[1],
            (ARRAY_AGG(drivers.given_name || ' ' || drivers.family_name
                ORDER BY results.position)
                FILTER (WHERE results.position = 1))[1],
            (ARRAY_AGG(constructors.name ORDER BY results.position)
                FILTER (WHERE results.position = 1))[1],
            COALESCE(SUM(results.points), 0)
        FROM races
        LEFT JOIN results
            ON results.season = races.season
           AND results.round = races.round
        LEFT JOIN drivers
            ON drivers.driver_id = results.driver_id
        LEFT JOIN constructors
            ON constructors.constructor_id = results.constructor_id
        WHERE races.season = $1
          AND races.round = $2
        GROUP BY races.season, races.round, races.name, races.circuit_id
    `, season, round).Scan(
		&summary.Season,
		&summary.Round,
		&summary.RaceName,
		&summary.CircuitID,
		&summary.TotalDrivers,
		&summary.WinnerID,
		&summary.WinnerName,
		&summary.WinnerConstructor,
		&summary.TotalPoints,
	)
	if err != nil {
		return RaceSummary{}, err
	}

	return summary, nil
}
