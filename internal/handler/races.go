package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/dann1yar/racingwiki/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RaceHandler struct {
	DB *pgxpool.Pool
}

func (h *RaceHandler) GetRacesBySeason(w http.ResponseWriter, r *http.Request) {
	yearStr := chi.URLParam(r, "year")

	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 1950 || year > 2100 {
		http.Error(w, "invalid season year", http.StatusBadRequest)
		return
	}

	races, err := store.GetRacesBySeason(r.Context(), h.DB, year)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]any{
		"races": races,
	})
}
