package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RaceResult struct {
	Position        *int    `json:"position"`
	DriverID        string  `json:"driver_id"`
	DriverName      string  `json:"driver_name"`
	ConstructorID   string  `json:"constructor_id"`
	ConstructorName string  `json:"constructor_name"`
	Grid            int     `json:"grid"`
	Points          float64 `json:"points"`
	Laps            int     `json:"laps"`
	Status          string  `json:"status"`
}

func GetRaceResults(ctx context.Context, pool *pgxpool.Pool, year, round int) ([]RaceResult, error) {
	rows, err := pool.Query(ctx, `
		SELECT
			r.position,
			r.driver_id,
			d.given_name || ' ' || d.family_name,
			r.constructor_id,
			c.name,
			COALESCE(r.grid, 0),
			r.points,
			COALESCE(r.laps, 0),
			COALESCE(r.status, '')
		FROM results r
		JOIN drivers d ON d.driver_id = r.driver_id
		JOIN constructors c ON c.constructor_id = r.constructor_id
		WHERE r.season = $1 AND r.round = $2
		ORDER BY r.position NULLS LAST, r.grid
	`, year, round)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]RaceResult, 0)

	for rows.Next() {
		var result RaceResult

		if err := rows.Scan(
			&result.Position,
			&result.DriverID,
			&result.DriverName,
			&result.ConstructorID,
			&result.ConstructorName,
			&result.Grid,
			&result.Points,
			&result.Laps,
			&result.Status,
		); err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
