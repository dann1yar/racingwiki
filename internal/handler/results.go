package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/dann1yar/racingwiki/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RaceResultsHandler struct {
	DB *pgxpool.Pool
}

func (h *RaceResultsHandler) GetRaceResults(w http.ResponseWriter, r *http.Request) {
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

	results, err := store.GetRaceResults(r.Context(), h.DB, year, round)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]any{
		"results": results,
	})
}
