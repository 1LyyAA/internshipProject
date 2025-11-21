package handlers

import (	"encoding/json"
	"io"
	"net/http"
	"myproject/store"
	"myproject/util"
)



func AddTeamHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}
	
	req, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var team util.Team
	if err := json.Unmarshal(req, &team); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := teams.AddTeam(team); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(util.ErrorResponse{Error: *err.(*util.Error)})
		return
	}

	var addedUsers []string
	for _, member := range team.Members {
		user := util.User{
			TeamMember: member,
			TeamName:   team.TeamName,
		}
		if err := users.AddUser(user); err != nil {
			teams.RemoveTeam(team.TeamName)
			for _, userID := range addedUsers {
				users.RemoveUser(userID)
			}

			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(util.ErrorResponse{Error: *err.(*util.Error)})
			return
		}
		addedUsers = append(addedUsers, member.UserID)
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"team": team,})
}