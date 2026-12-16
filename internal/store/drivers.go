package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Driver struct {
	ID              string  `json:"driver_id"`
	PermanentNumber *int    `json:"permanent_number"`
	Code            *string `json:"code"`
	GivenName       string  `json:"given_name"`
	FamilyName      string  `json:"family_name"`
	DateOfBirth     *string `json:"date_of_birth"`
	Nationality     *string `json:"nationality"`
	WikipediaURL    *string `json:"wikipedia_url"`
}

func GetDrivers(ctx context.Context, pool *pgxpool.Pool, nationality string) ([]Driver, error) {
	rows, err := pool.Query(ctx, `
		SELECT
			driver_id,
			permanent_number,
			code,
			given_name,
			family_name,
			date_of_birth::text,
			nationality,
			wikipedia_url
		FROM drivers
		WHERE ($1 = '' OR nationality ILIKE $1)
		ORDER BY family_name, given_name
	`, nationality)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	drivers := make([]Driver, 0)

	for rows.Next() {
		var driver Driver

		if err := rows.Scan(
			&driver.ID,
			&driver.PermanentNumber,
			&driver.Code,
			&driver.GivenName,
			&driver.FamilyName,
			&driver.DateOfBirth,
			&driver.Nationality,
			&driver.WikipediaURL,
		); err != nil {
			return nil, err
		}

		drivers = append(drivers, driver)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return drivers, nil
}

func GetDriverByID(ctx context.Context, pool *pgxpool.Pool, driverID string) (Driver, error) {
	var driver Driver

	err := pool.QueryRow(ctx, `
		SELECT
			driver_id,
			permanent_number,
			code,
			given_name,
			family_name,
			date_of_birth::text,
			nationality,
			wikipedia_url
		FROM drivers
		WHERE driver_id = $1
	`, driverID).Scan(
		&driver.ID,
		&driver.PermanentNumber,
		&driver.Code,
		&driver.GivenName,
		&driver.FamilyName,
		&driver.DateOfBirth,
		&driver.Nationality,
		&driver.WikipediaURL,
	)
	if err != nil {
		return Driver{}, err
	}

	return driver, nil
}

type DriverCareer struct {
	Season        int     `json:"season"`
	ConstructorID string  `json:"constructor_id"`
	Constructor   string  `json:"constructor"`
	Races         int     `json:"races"`
	Points        float64 `json:"points"`
	Wins          int     `json:"wins"`
}

func GetDriverCareer(
	ctx context.Context,
	pool *pgxpool.Pool,
	driverID string,
) ([]DriverCareer, error) {
	rows, err := pool.Query(ctx, `
        SELECT
            r.season,
            c.constructor_id,
            c.name,
            COUNT(DISTINCT res.round) AS races,
            COALESCE(SUM(res.points), 0) AS points,
            COUNT(*) FILTER (WHERE res.position = 1) AS wins
        FROM results res
        JOIN races r
            ON r.season = res.season
           AND r.round = res.round
        JOIN constructors c
            ON c.constructor_id = res.constructor_id
        WHERE res.driver_id = $1
        GROUP BY r.season, c.constructor_id, c.name
        ORDER BY r.season, c.name
    `, driverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var career []DriverCareer

	for rows.Next() {
		var item DriverCareer

		err := rows.Scan(
			&item.Season,
			&item.ConstructorID,
			&item.Constructor,
			&item.Races,
			&item.Points,
			&item.Wins,
		)
		if err != nil {
			return nil, err
		}

		career = append(career, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return career, nil
}

type DriverRaceResult struct {
	Round        int     `json:"round"`
	RaceName     string  `json:"race_name"`
	Constructor  string  `json:"constructor"`
	Grid         int     `json:"grid"`
	Position     *int    `json:"position"`
	PositionText string  `json:"position_text"`
	Points       float64 `json:"points"`
	Laps         int     `json:"laps"`
	Status       string  `json:"status"`
}

func GetDriverResults(
	ctx context.Context,
	pool *pgxpool.Pool,
	driverID string,
	season int,
) ([]DriverRaceResult, error) {
	rows, err := pool.Query(ctx, `
        SELECT
            res.round,
            races.name,
            constructors.name,
            res.grid,
            res.position,
            res.position_text,
            res.points,
            res.laps,
            res.status
        FROM results res
        JOIN races
            ON races.season = res.season
           AND races.round = res.round
        JOIN constructors
            ON constructors.constructor_id = res.constructor_id
        WHERE res.driver_id = $1
          AND res.season = $2
        ORDER BY res.round
    `, driverID, season)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []DriverRaceResult

	for rows.Next() {
		var result DriverRaceResult

		err := rows.Scan(
			&result.Round,
			&result.RaceName,
			&result.Constructor,
			&result.Grid,
			&result.Position,
			&result.PositionText,
			&result.Points,
			&result.Laps,
			&result.Status,
		)
		if err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
