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

type ConstructorsHandler struct {
	DB *pgxpool.Pool
}

func (h *ConstructorsHandler) GetConstructors(w http.ResponseWriter, r *http.Request) {
	nationality := r.URL.Query().Get("nationality")

	constructors, err := store.GetConstructors(r.Context(), h.DB, nationality)
	if err != nil {
		slog.Error("Failed to get constructors", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(map[string]any{
		"constructors": constructors,
	}); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ConstructorsHandler) GetConstructorByID(w http.ResponseWriter, r *http.Request) {
	constructorID := chi.URLParam(r, "constructorID")

	constructor, err := store.GetConstructorByID(r.Context(), h.DB, constructorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "constructor not found", http.StatusNotFound)
			return
		}

		slog.Error("Failed to get constructor", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(constructor); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ConstructorsHandler) GetConstructorDrivers(w http.ResponseWriter, r *http.Request) {
	constructorID := chi.URLParam(r, "constructorID")
	seasonParam := r.URL.Query().Get("season")

	season, err := strconv.Atoi(seasonParam)
	if err != nil || season <= 0 {
		http.Error(w, "invalid season", http.StatusBadRequest)
		return
	}

	drivers, err := store.GetConstructorDrivers(
		r.Context(),
		h.DB,
		constructorID,
		season,
	)
	if err != nil {
		slog.Error("Failed to get constructor drivers", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(drivers); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
