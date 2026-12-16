package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dann1yar/racingwiki/internal/handler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Error("DATABASE_URL is not set")
		os.Exit(1)
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Error("db pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)
	seasonHandler := &handler.SeasonHandler{
		DB: pool,
	}

	r.Get("/api/seasons", seasonHandler.GetSeasons)
	raceHandler := &handler.RaceHandler{
		DB: pool,
	}

	r.Get("/api/seasons/{year}/races", raceHandler.GetRacesBySeason)

	raceDetailsHandler := &handler.RaceDetailsHandler{
		DB: pool,
	}

	r.Get("/api/seasons/{year}/races/{round}", raceDetailsHandler.GetRaceByRound)
	r.Get("/api/seasons/{year}/races/{round}/summary", raceHandler.GetRaceSummary)
	raceResultsHandler := &handler.RaceResultsHandler{
		DB: pool,
	}

	r.Get("/api/seasons/{year}/races/{round}/results", raceResultsHandler.GetRaceResults)
	driverStandingsHandler := &handler.DriverStandingsHandler{
		DB: pool,
	}
	r.Get("/api/seasons/{year}/standings/drivers/{round}", driverStandingsHandler.GetDriverStandings)

	constructorStandingsHandler := &handler.ConstructorStandingsHandler{
		DB: pool,
	}
	r.Get("/api/seasons/{year}/standings/constructors/{round}", constructorStandingsHandler.GetConstructorStandings)

	circuitsHandler := &handler.CircuitsHandler{
		DB: pool,
	}
	r.Get("/api/circuits", circuitsHandler.GetCircuits)
	r.Get("/api/circuits/{circuitID}", circuitsHandler.GetCircuitByID)
	r.Get("/api/circuits/{circuitID}/stats", circuitsHandler.GetCircuitStats)

	driversHandler := &handler.DriversHandler{
		DB: pool,
	}
	r.Get("/api/drivers", driversHandler.GetDrivers)
	r.Get("/api/drivers/{driverID}", driversHandler.GetDriverByID)
	r.Get("/api/drivers/{driverID}/career", driversHandler.GetDriverCareer)
	r.Get("/api/drivers/{driverID}/results", driversHandler.GetDriverResults)

	constructorsHandler := &handler.ConstructorsHandler{
		DB: pool,
	}
	r.Get("/api/constructors", constructorsHandler.GetConstructors)
	r.Get("/api/constructors/{constructorID}", constructorsHandler.GetConstructorByID)
	r.Get("/api/constructors/{constructorID}/drivers", constructorsHandler.GetConstructorDrivers)

	r.Get("/healthz", func(w http.ResponseWriter, req *http.Request) {
		pingCtx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(pingCtx); err != nil {
			http.Error(w, "db unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Info("listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", "err", err)
	}
	log.Info("stopped")
}
