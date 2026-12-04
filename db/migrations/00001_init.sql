-- +goose Up
CREATE TABLE seasons (
    year          int PRIMARY KEY,
    wikipedia_url text
);

CREATE TABLE circuits (
    circuit_id    text PRIMARY KEY,
    name          text NOT NULL,
    locality      text,
    country       text,
    lat           double precision,
    lng           double precision,
    wikipedia_url text
);

CREATE TABLE drivers (
    driver_id        text PRIMARY KEY,
    permanent_number int,
    code             text,
    given_name       text NOT NULL,
    family_name      text NOT NULL,
    date_of_birth    date,
    nationality      text,
    wikipedia_url    text
);

CREATE TABLE constructors (
    constructor_id text PRIMARY KEY,
    name           text NOT NULL,
    nationality    text,
    wikipedia_url  text
);

CREATE TABLE races (
    season        int REFERENCES seasons(year),
    round         int,
    name          text NOT NULL,
    circuit_id    text REFERENCES circuits(circuit_id),
    race_at       timestamptz,
    wikipedia_url text,
    PRIMARY KEY (season, round)
);

CREATE TABLE race_sessions (
    season    int,
    round     int,
    kind      text,
    starts_at timestamptz NOT NULL,
    PRIMARY KEY (season, round, kind),
    FOREIGN KEY (season, round) REFERENCES races(season, round)
);

CREATE TABLE driver_standings (
    season    int,
    round     int,
    driver_id text REFERENCES drivers(driver_id),
    position  int,
    points    numeric NOT NULL,
    wins      int NOT NULL,
    PRIMARY KEY (season, round, driver_id)
);

CREATE TABLE driver_standing_constructors (
    season         int,
    round          int,
    driver_id      text,
    constructor_id text REFERENCES constructors(constructor_id),
    PRIMARY KEY (season, round, driver_id, constructor_id),
    FOREIGN KEY (season, round, driver_id)
        REFERENCES driver_standings(season, round, driver_id)
);

CREATE TABLE constructor_standings (
    season         int,
    round          int,
    constructor_id text REFERENCES constructors(constructor_id),
    position       int,
    points         numeric NOT NULL,
    wins           int NOT NULL,
    PRIMARY KEY (season, round, constructor_id)
);

CREATE TABLE results (
    season           int,
    round            int,
    driver_id        text REFERENCES drivers(driver_id),
    constructor_id   text REFERENCES constructors(constructor_id),
    car_number       int,
    grid             int,
    position         int,
    position_text    text,
    points           numeric NOT NULL,
    laps             int,
    status           text,
    race_time_ms     bigint,
    fastest_lap_rank int,
    fastest_lap_no   int,
    fastest_lap_time text,
    PRIMARY KEY (season, round, driver_id),
    FOREIGN KEY (season, round) REFERENCES races(season, round)
);

-- +goose Down
DROP TABLE results;
DROP TABLE constructor_standings;
DROP TABLE driver_standing_constructors;
DROP TABLE driver_standings;
DROP TABLE race_sessions;
DROP TABLE races;
DROP TABLE constructors;
DROP TABLE drivers;
DROP TABLE circuits;
DROP TABLE seasons;
