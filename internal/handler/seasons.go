package handler

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SeasonHandler struct {
	DB *pgxpool.Pool
}

func (h *SeasonHandler) GetSeasons(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT year
		FROM seasons
		ORDER BY year
	`)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Season struct {
		Year int `json:"year"`
	}

	var seasons []Season

	for rows.Next() {
		var season Season

		if err := rows.Scan(&season.Year); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}

		seasons = append(seasons, season)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"seasons": seasons,
	})
}
