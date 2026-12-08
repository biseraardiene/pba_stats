package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/biseraardiene/pba_stats/internal/game"
)

func TestHomePage(t *testing.T) {
	response := httptest.NewRecorder()
	New(game.EmptyRepository{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if !strings.Contains(string(body), "<title>PBA Game Stats</title>") {
		t.Fatal("home page title not found")
	}
}

func TestHealth(t *testing.T) {
	response := httptest.NewRecorder()
	New(game.EmptyRepository{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
}

func TestListGamesReturnsEmptyArray(t *testing.T) {
	response := httptest.NewRecorder()
	New(game.EmptyRepository{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/games", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	var body struct {
		Data []game.Game `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Data == nil {
		t.Fatal("data is null, want an empty array")
	}
	if len(body.Data) != 0 {
		t.Fatalf("len(data) = %d, want 0", len(body.Data))
	}
}

func TestGetMissingGameReturnsNotFound(t *testing.T) {
	response := httptest.NewRecorder()
	New(game.EmptyRepository{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/games/missing", nil))

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.Code != "not_found" {
		t.Fatalf("error code = %q, want %q", body.Error.Code, "not_found")
	}
}
