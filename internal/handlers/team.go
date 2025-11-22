package handlers

import (
	"app/internal/domain"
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

	if err := h.TeamStore.AddTeam(team); err != nil {
		HandleAPIError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]any{"team": team,})
}

func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")

	team, err := h.TeamStore.GetTeam(teamName)
	if err != nil {
		HandleAPIError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, team)
}

