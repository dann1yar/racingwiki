package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/dann1yar/racingwiki/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConstructorStandingsHandler struct {
	DB *pgxpool.Pool
}

func (h *ConstructorStandingsHandler) GetConstructorStandings(w http.ResponseWriter, r *http.Request) {
	year, err := strconv.Atoi(chi.URLParam(r, "year"))
	if err != nil {
		http.Error(w, "invalid season", http.StatusBadRequest)
		return
	}

	round, err := strconv.Atoi(chi.URLParam(r, "round"))
	if err != nil {
		http.Error(w, "invalid round", http.StatusBadRequest)
		return
	}

	standings, err := store.GetConstructorStandings(r.Context(), h.DB, year, round)
	if err != nil {
		slog.Error("Failed to get constructor standings", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	if len(standings) == 0 {
		http.Error(w, "standings not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(map[string]any{
		"standings": standings,
	}); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
