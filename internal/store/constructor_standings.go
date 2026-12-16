package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConstructorStanding struct {
	Position        *int    `json:"position"`
	ConstructorID   string  `json:"constructor_id"`
	ConstructorName string  `json:"constructor_name"`
	Points          float64 `json:"points"`
	Wins            int     `json:"wins"`
}

func GetConstructorStandings(ctx context.Context, pool *pgxpool.Pool, year, round int) ([]ConstructorStanding, error) {
	rows, err := pool.Query(ctx, `
		SELECT
			cs.position,
			cs.constructor_id,
			c.name,
			cs.points,
			cs.wins
		FROM constructor_standings cs
		JOIN constructors c ON c.constructor_id = cs.constructor_id
		WHERE cs.season = $1 AND cs.round = $2
		ORDER BY cs.position
	`, year, round)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	standings := make([]ConstructorStanding, 0)

	for rows.Next() {
		var standing ConstructorStanding
		var position pgtype.Int4

		if err := rows.Scan(
			&position,
			&standing.ConstructorID,
			&standing.ConstructorName,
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
