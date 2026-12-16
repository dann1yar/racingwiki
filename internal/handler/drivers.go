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

type DriversHandler struct {
	DB *pgxpool.Pool
}

func (h *DriversHandler) GetDrivers(w http.ResponseWriter, r *http.Request) {
	nationality := r.URL.Query().Get("nationality")

	drivers, err := store.GetDrivers(r.Context(), h.DB, nationality)
	if err != nil {
		slog.Error("Failed to get drivers", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(map[string]any{
		"drivers": drivers,
	}); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DriversHandler) GetDriverByID(w http.ResponseWriter, r *http.Request) {
	driverID := chi.URLParam(r, "driverID")

	driver, err := store.GetDriverByID(r.Context(), h.DB, driverID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "driver not found", http.StatusNotFound)
			return
		}

		slog.Error("Failed to get driver", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(driver); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DriversHandler) GetDriverCareer(w http.ResponseWriter, r *http.Request) {
	driverID := chi.URLParam(r, "driverID")

	career, err := store.GetDriverCareer(r.Context(), h.DB, driverID)
	if err != nil {
		slog.Error("Failed to get driver career", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(career); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DriversHandler) GetDriverResults(w http.ResponseWriter, r *http.Request) {
	driverID := chi.URLParam(r, "driverID")
	seasonParam := r.URL.Query().Get("season")

	season, err := strconv.Atoi(seasonParam)
	if err != nil || season <= 0 {
		http.Error(w, "invalid season", http.StatusBadRequest)
		return
	}

	results, err := store.GetDriverResults(
		r.Context(),
		h.DB,
		driverID,
		season,
	)
	if err != nil {
		slog.Error("Failed to get driver results", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(results); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
