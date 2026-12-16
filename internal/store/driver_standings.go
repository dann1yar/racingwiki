package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DriverStanding struct {
	Position   *int    `json:"position"`
	DriverID   string  `json:"driver_id"`
	DriverName string  `json:"driver_name"`
	Points     float64 `json:"points"`
	Wins       int     `json:"wins"`
}

func GetDriverStandings(ctx context.Context, pool *pgxpool.Pool, year, round int) ([]DriverStanding, error) {
	rows, err := pool.Query(ctx, `
		SELECT
			ds.position,
			ds.driver_id,
			d.given_name || ' ' || d.family_name,
			ds.points,
			ds.wins
		FROM driver_standings ds
		JOIN drivers d ON d.driver_id = ds.driver_id
		WHERE ds.season = $1 AND ds.round = $2
		ORDER BY ds.position
	`, year, round)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	standings := make([]DriverStanding, 0)

	for rows.Next() {
		var standing DriverStanding
		var position pgtype.Int4

		if err := rows.Scan(
			&position,
			&standing.DriverID,
			&standing.DriverName,
			&standing.Points,
			&standing.Wins,
		); err != nil {
			return nil, err
		}

		if position.Valid {
			value := int(position.Int32)
			standing.Position = &value
		}
		standings = append(standings, standing)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return standings, nil
}
