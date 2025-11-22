package handlers

import (
	"app/internal/domain"
	"app/internal/util"
	"encoding/json"
	"io"
	"net/http"
)

type TeamStorage interface {
	AddTeam(team domain.Team) error
	GetTeam(teamName string) (domain.Team, error)
	//RemoveTeam(teamName string)
}

type TeamHandler struct {
	TeamStore TeamStorage
}

func NewTeamHandler(store TeamStorage) *TeamHandler {
	return &TeamHandler{TeamStore: store}
}

func (h *TeamHandler) AddTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}
	
	req, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var team domain.Team
	if err := json.Unmarshal(req, &team); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := h.TeamStore.AddTeam(team); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(util.ErrorResponse{Error: *err.(*util.Error)})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"team": team,})
}

func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	w.Header().Set("Content-Type", "application/json")

	team, err := h.TeamStore.GetTeam(teamName)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(util.ErrorResponse{Error: *err.(*util.Error)})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(team)
}

