package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/dann1yar/racingwiki/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CircuitsHandler struct {
	DB *pgxpool.Pool
}

func (h *CircuitsHandler) GetCircuits(w http.ResponseWriter, r *http.Request) {
	country := r.URL.Query().Get("country")

	circuits, err := store.GetCircuits(r.Context(), h.DB, country)
	if err != nil {
		slog.Error("Failed to get circuits", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"circuits": circuits}); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CircuitsHandler) GetCircuitByID(w http.ResponseWriter, r *http.Request) {
	circuitID := chi.URLParam(r, "circuitID")
	circuit, err := store.GetCircuitByID(r.Context(), h.DB, circuitID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "circuit not found", http.StatusNotFound)
			return
		}
		slog.Error("Failed to get circuit", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(circuit); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CircuitsHandler) GetCircuitStats(w http.ResponseWriter, r *http.Request) {
	circuitID := chi.URLParam(r, "circuitID")

	stats, err := store.GetCircuitStats(r.Context(), h.DB, circuitID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "circuit not found", http.StatusNotFound)
			return
		}

		slog.Error("Failed to get circuit stats", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(stats); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
