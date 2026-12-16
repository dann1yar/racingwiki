package store

import (
	"context"
	"time"

	"github.com/dann1yar/racingwiki/internal/jolpica"
	"github.com/jackc/pgx/v5/pgxpool"
)

// parseUTC склеивает дату и время из API ("2026-11-22", "04:00:00Z"). Нет времени: возвращаем nil (NULL).
func parseUTC(date, clock string) *time.Time {
	if date == "" || clock == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02T15:04:05Z", date+"T"+clock)
	if err != nil {
		return nil
	}
	return &t
}

type sessionRow struct {
	Season, Round, Kind string
	At                  time.Time
}

func UpsertRaces(ctx context.Context, pool *pgxpool.Pool, races []jolpica.Race) error {
	const qRace = `
INSERT INTO races (season, round, name, circuit_id, race_at, wikipedia_url)
VALUES ($1::text::int, $2::text::int, $3, $4, $5, $6)
ON CONFLICT (season, round) DO UPDATE SET
	name = EXCLUDED.name,
	circuit_id = EXCLUDED.circuit_id,
	race_at = EXCLUDED.race_at,
	wikipedia_url = EXCLUDED.wikipedia_url`
	if err := upsertAll(ctx, pool, qRace, races, func(r jolpica.Race) []any {
		return []any{r.Season, r.Round, r.RaceName, r.Circuit.CircuitID, parseUTC(r.Date, r.Time), r.URL}
	}); err != nil {
		return err
	}

	var sessions []sessionRow
	for _, r := range races {
		for _, s := range r.Sessions() {
			if at := parseUTC(s.Date, s.Time); at != nil {
				sessions = append(sessions, sessionRow{r.Season, r.Round, s.Kind, *at})
			}
		}
	}
	const qSession = `
INSERT INTO race_sessions (season, round, kind, starts_at)
VALUES ($1::text::int, $2::text::int, $3, $4)
ON CONFLICT (season, round, kind) DO UPDATE SET starts_at = EXCLUDED.starts_at`
	return upsertAll(ctx, pool, qSession, sessions, func(s sessionRow) []any {
		return []any{s.Season, s.Round, s.Kind, s.At}
	})
}

func UpsertResults(ctx context.Context, pool *pgxpool.Pool, season int, rows []jolpica.ResultRow) error {
	const q = `
INSERT INTO results (season, round, driver_id, constructor_id, car_number, grid, position, position_text,
	points, laps, status, race_time_ms, fastest_lap_rank, fastest_lap_no, fastest_lap_time)
VALUES ($1, $2, $3, $4, NULLIF($5::text,'')::int, NULLIF($6::text,'')::int, NULLIF($7::text,'')::int, $8,
	$9::text::numeric, NULLIF($10::text,'')::int, $11, NULLIF($12::text,'')::bigint,
	NULLIF($13::text,'')::int, NULLIF($14::text,'')::int, NULLIF($15::text,''))
ON CONFLICT (season, round, driver_id) DO UPDATE SET
	constructor_id = EXCLUDED.constructor_id,
	car_number = EXCLUDED.car_number,
	grid = EXCLUDED.grid,
	position = EXCLUDED.position,
	position_text = EXCLUDED.position_text,
	points = EXCLUDED.points,
	laps = EXCLUDED.laps,
	status = EXCLUDED.status,
	race_time_ms = EXCLUDED.race_time_ms,
	fastest_lap_rank = EXCLUDED.fastest_lap_rank,
	fastest_lap_no = EXCLUDED.fastest_lap_no,
	fastest_lap_time = EXCLUDED.fastest_lap_time`
	return upsertAll(ctx, pool, q, rows, func(row jolpica.ResultRow) []any {
		r := row.Result
		var millis, flRank, flLap, flTime string
		if r.Time != nil {
			millis = r.Time.Millis
		}
		if r.FastestLap != nil {
			flRank, flLap, flTime = r.FastestLap.Rank, r.FastestLap.Lap, r.FastestLap.Time.Time
		}
		return []any{
			season, row.Round, r.Driver.DriverID, r.Constructor.ConstructorID,
			r.Number, r.Grid, r.Position, r.PositionText, r.Points, r.Laps, r.Status,
			millis, flRank, flLap, flTime,
		}
	})
}

func UpsertDriverStandings(ctx context.Context, pool *pgxpool.Pool, s *jolpica.DriverStandings) error {
	if s == nil {
		return nil
	}
	const q = `
INSERT INTO driver_standings (season, round, driver_id, position, points, wins)
VALUES ($1, $2, $3, NULLIF($4::text,'')::int, $5::text::numeric, $6::text::int)
ON CONFLICT (season, round, driver_id) DO UPDATE SET
	position = EXCLUDED.position, points = EXCLUDED.points, wins = EXCLUDED.wins`
	if err := upsertAll(ctx, pool, q, s.Items, func(it jolpica.DriverStanding) []any {
		return []any{s.Season, s.Round, it.Driver.DriverID, it.Position, it.Points, it.Wins}
	}); err != nil {
		return err
	}

	type link struct{ driver, constructor string }
	var links []link
	for _, it := range s.Items {
		for _, c := range it.Constructors {
			links = append(links, link{it.Driver.DriverID, c.ConstructorID})
		}
	}
	const qLink = `
INSERT INTO driver_standing_constructors (season, round, driver_id, constructor_id)
VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`
	return upsertAll(ctx, pool, qLink, links, func(l link) []any {
		return []any{s.Season, s.Round, l.driver, l.constructor}
	})
}

func UpsertConstructorStandings(ctx context.Context, pool *pgxpool.Pool, s *jolpica.ConstructorStandings) error {
	if s == nil {
		return nil
	}
	const q = `
INSERT INTO constructor_standings (season, round, constructor_id, position, points, wins)
VALUES ($1, $2, $3, NULLIF($4::text,'')::int, $5::text::numeric, $6::text::int)
ON CONFLICT (season, round, constructor_id) DO UPDATE SET
	position = EXCLUDED.position, points = EXCLUDED.points, wins = EXCLUDED.wins`
	return upsertAll(ctx, pool, q, s.Items, func(it jolpica.ConstructorStanding) []any {
		return []any{s.Season, s.Round, it.Constructor.ConstructorID, it.Position, it.Points, it.Wins}
	})
}