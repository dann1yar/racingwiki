package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/dann1yar/racingwiki/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RaceDetailsHandler struct {
	DB *pgxpool.Pool
}

func (h *RaceDetailsHandler) GetRaceByRound(w http.ResponseWriter, r *http.Request) {
	year, err := strconv.Atoi(chi.URLParam(r, "year"))
	if err != nil || year < 1950 || year > 2100 {
		http.Error(w, "invalid season year", http.StatusBadRequest)
		return
	}

	round, err := strconv.Atoi(chi.URLParam(r, "round"))
	if err != nil || round < 1 {
		http.Error(w, "invalid race round", http.StatusBadRequest)
		return
	}

	race, err := store.GetRaceByRound(r.Context(), h.DB, year, round)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "race not found", http.StatusNotFound)
			return
		}

		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(race)
}

func (h *RaceHandler) GetRaceSummary(w http.ResponseWriter, r *http.Request) {
	yearParam := chi.URLParam(r, "year")
	roundParam := chi.URLParam(r, "round")

	year, err := strconv.Atoi(yearParam)
	if err != nil || year <= 0 {
		http.Error(w, "invalid season", http.StatusBadRequest)
		return
	}

	round, err := strconv.Atoi(roundParam)
	if err != nil || round <= 0 {
		http.Error(w, "invalid round", http.StatusBadRequest)
		return
	}

	summary, err := store.GetRaceSummary(r.Context(), h.DB, year, round)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "race not found", http.StatusNotFound)
			return
		}

		slog.Error("Failed to get race summary", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(summary); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
