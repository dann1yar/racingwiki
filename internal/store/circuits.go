package store

import (
	"context"
	"strconv"

	"github.com/dann1yar/racingwiki/internal/jolpica"
	"github.com/jackc/pgx/v5/pgxpool"
)

const upsertCircuit = `
INSERT INTO circuits (circuit_id, name, locality, country, lat, lng, wikipedia_url)
VALUES ($1, $2, $3, $4, $5, $6, $7)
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

type Circuit struct {
	ID           string   `json:"circuit_id"`
	Name         string   `json:"name"`
	Locality     *string  `json:"locality"`
	Country      *string  `json:"country"`
	Lat          *float64 `json:"lat"`
	Lng          *float64 `json:"lng"`
	WikipediaURL *string  `json:"wikipedia_url"`
}

func GetCircuits(ctx context.Context, pool *pgxpool.Pool, country string) ([]Circuit, error) {
	rows, err := pool.Query(ctx, `
		SELECT
			circuit_id,
			name,
			locality,
			country,
			lat,
			lng,
			wikipedia_url
		FROM circuits
		WHERE ($1 = '' OR country ILIKE $1)
		ORDER BY country, locality, name
	`, country)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	circuits := make([]Circuit, 0)

	for rows.Next() {
		var circuit Circuit

		if err := rows.Scan(
			&circuit.ID,
			&circuit.Name,
			&circuit.Locality,
			&circuit.Country,
			&circuit.Lat,
			&circuit.Lng,
			&circuit.WikipediaURL,
		); err != nil {
			return nil, err
		}

		circuits = append(circuits, circuit)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return circuits, nil
}

func GetCircuitByID(ctx context.Context, pool *pgxpool.Pool, circuitID string) (Circuit, error) {
	var circuit Circuit

	err := pool.QueryRow(ctx, `
		SELECT
			circuit_id,
			name,
			locality,
			country,
			lat,
			lng,
			wikipedia_url
		FROM circuits
		WHERE circuit_id = $1
	`, circuitID).Scan(
		&circuit.ID,
		&circuit.Name,
		&circuit.Locality,
		&circuit.Country,
		&circuit.Lat,
		&circuit.Lng,
		&circuit.WikipediaURL,
	)
	if err != nil {
		return Circuit{}, err
	}

	return circuit, nil
}

type CircuitStats struct {
	CircuitID       string  `json:"circuit_id"`
	CircuitName     string  `json:"circuit_name"`
	Country         string  `json:"country"`
	TotalRaces      int     `json:"total_races"`
	FirstRaceSeason int     `json:"first_race_season"`
	LastRaceSeason  int     `json:"last_race_season"`
	LastWinner      *string `json:"last_winner"`
	UniqueWinners   int     `json:"unique_winners"`
}

func GetCircuitStats(
	ctx context.Context,
	pool *pgxpool.Pool,
	circuitID string,
) (CircuitStats, error) {
	var stats CircuitStats

	err := pool.QueryRow(ctx, `
        SELECT
            c.circuit_id,
            c.name,
            c.country,
            COUNT(DISTINCT r.round) FILTER (WHERE r.season = (
                SELECT MAX(season)
                FROM races
                WHERE circuit_id = c.circuit_id
            )),
            MIN(r.season),
            MAX(r.season),
            (
                SELECT d.given_name || ' ' || d.family_name
                FROM results res
                JOIN races race
                    ON race.season = res.season
                   AND race.round = res.round
                JOIN drivers d
                    ON d.driver_id = res.driver_id
                WHERE race.circuit_id = c.circuit_id
                  AND res.position = 1
                ORDER BY race.season DESC, race.round DESC
                LIMIT 1
            ),
            COUNT(DISTINCT res.driver_id) FILTER (WHERE res.position = 1)
        FROM circuits c
        LEFT JOIN races r
            ON r.circuit_id = c.circuit_id
        LEFT JOIN results res
            ON res.season = r.season
           AND res.round = r.round
        WHERE c.circuit_id = $1
        GROUP BY c.circuit_id, c.name, c.country
    `, circuitID).Scan(
		&stats.CircuitID,
		&stats.CircuitName,
		&stats.Country,
		&stats.TotalRaces,
		&stats.FirstRaceSeason,
		&stats.LastRaceSeason,
		&stats.LastWinner,
		&stats.UniqueWinners,
	)
	if err != nil {
		return CircuitStats{}, err
	}

	return stats, nil
}
