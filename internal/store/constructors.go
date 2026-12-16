package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Constructor struct {
	ID           string  `json:"constructor_id"`
	Name         string  `json:"name"`
	Nationality  *string `json:"nationality"`
	WikipediaURL *string `json:"wikipedia_url"`
}

func GetConstructors(ctx context.Context, pool *pgxpool.Pool, nationality string) ([]Constructor, error) {
	rows, err := pool.Query(ctx, `
		SELECT
			constructor_id,
			name,
			nationality,
			wikipedia_url
		FROM constructors
		WHERE ($1 = '' OR nationality ILIKE $1)
		ORDER BY name
	`, nationality)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	constructors := make([]Constructor, 0)

	for rows.Next() {
		var constructor Constructor

		if err := rows.Scan(
			&constructor.ID,
			&constructor.Name,
			&constructor.Nationality,
			&constructor.WikipediaURL,
		); err != nil {
			return nil, err
		}

		constructors = append(constructors, constructor)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return constructors, nil
}

func GetConstructorByID(ctx context.Context, pool *pgxpool.Pool, constructorID string) (Constructor, error) {
	var constructor Constructor

	err := pool.QueryRow(ctx, `
		SELECT
			constructor_id,
			name,
			nationality,
			wikipedia_url
		FROM constructors
		WHERE constructor_id = $1
	`, constructorID).Scan(
		&constructor.ID,
		&constructor.Name,
		&constructor.Nationality,
		&constructor.WikipediaURL,
	)
	if err != nil {
		return Constructor{}, err
	}

	return constructor, nil
}

type ConstructorDriver struct {
    DriverID   string `json:"driver_id"`
    GivenName  string `json:"given_name"`
    FamilyName string `json:"family_name"`
    Nationality string `json:"nationality"`
}

func GetConstructorDrivers(
    ctx context.Context,
    pool *pgxpool.Pool,
    constructorID string,
    season int,
) ([]ConstructorDriver, error) {
    rows, err := pool.Query(ctx, `
        SELECT DISTINCT
            d.driver_id,
            d.given_name,
            d.family_name,
            d.nationality
        FROM results r
        JOIN drivers d ON d.driver_id = r.driver_id
        WHERE r.constructor_id = $1
          AND r.season = $2
        ORDER BY d.family_name, d.given_name
    `, constructorID, season)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var drivers []ConstructorDriver

    for rows.Next() {
        var driver ConstructorDriver

        err := rows.Scan(
            &driver.DriverID,
            &driver.GivenName,
            &driver.FamilyName,
            &driver.Nationality,
        )
        if err != nil {
            return nil, err
        }

        drivers = append(drivers, driver)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return drivers, nil
}