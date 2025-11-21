package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	// "sync"
	// "os/user"
	"myproject/util"
	"myproject/store"
)

var (
	users = store.UserStore{Users: make(map[string]util.User)}
	teams = store.TeamStore{Teams: make(map[string]util.Team)}
)



func GetTeamHandler(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	w.Header().Set("Content-Type", "application/json")

	team, err := teams.GetTeam(teamName)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(util.ErrorResponse{Error: *err.(*util.Error)})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(team)
}

func SetFlagHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	req, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var flagRequest util.SetIsActiveRequest
	if err := json.Unmarshal(req, &flagRequest); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	
	user, err := users.SetUserActiveFlag(flagRequest.UserID, flagRequest.IsActive)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(util.ErrorResponse{Error: *err.(*util.Error)})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(util.SetIsActiveResponse{User: user})
}

func GetReviewsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Reviews fetched successfully!")
}

func CreatePullRequestHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Pull request created successfully!")
}

func MergePullRequestHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Pull request merged successfully!")
}

func ReassignReviewerHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Reviewer reassigned successfully!")
}

func main(){
	fmt.Println("Working server on port 8080...")
	http.HandleFunc("/team/add", AddTeamHandler)
	http.HandleFunc("/team/get", GetTeamHandler)
	http.HandleFunc("/users/setIsActive", SetFlagHandler)
	http.HandleFunc("/users/getReview", GetReviewsHandler)
	http.HandleFunc("/pullRequest/create", CreatePullRequestHandler)
	http.HandleFunc("/pullRequest/merge", MergePullRequestHandler)
	http.HandleFunc("/pullRequest/reassignReviewer", ReassignReviewerHandler)

	http.ListenAndServe(":8080", nil)
}
