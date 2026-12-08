package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/biseraardiene/pba_stats/internal/game"
	"github.com/biseraardiene/pba_stats/internal/web"
)

type Server struct {
	games game.Repository
}

func New(games game.Repository) http.Handler {
	server := &Server{games: games}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", server.health)
	mux.HandleFunc("GET /api/v1/games", server.listGames)
	mux.HandleFunc("GET /api/v1/games/{gameID}", server.getGame)
	mux.Handle("GET /", web.Handler())
	return mux
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) listGames(w http.ResponseWriter, r *http.Request) {
	games, err := s.games.List(r.Context())
	if err != nil {
		slog.Error("list games failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "unable to list games")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": games})
}

func (s *Server) getGame(w http.ResponseWriter, r *http.Request) {
	found, err := s.games.GetByID(r.Context(), r.PathValue("gameID"))
	if errors.Is(err, game.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "game not found")
		return
	}
	if err != nil {
		slog.Error("get game failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "unable to retrieve game")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": found})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("write JSON response failed", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
