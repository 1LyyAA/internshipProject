package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	// "sync"
	// "os/user"
	"app/internal/handlers"
	"app/internal/store"
	"app/internal/util"
)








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

	Teams := store.NewInMemTeamStore()
	TeamHandler := handlers.NewTeamHandler(Teams)
	UserHandler := handlers.NewUserHandler(Teams)
	

	fmt.Println("Working server on port 8080...")
	http.HandleFunc("/team/add", TeamHandler.AddTeam)
	http.HandleFunc("/team/get", TeamHandler.GetTeam)
	http.HandleFunc("/users/setIsActive", UserHandler.SetFlag)
	http.HandleFunc("/users/getReview", UserHandler.GetReviews)
	http.HandleFunc("/pullRequest/create", CreatePullRequestHandler)
	http.HandleFunc("/pullRequest/merge", MergePullRequestHandler)
	http.HandleFunc("/pullRequest/reassignReviewer", ReassignReviewerHandler)

	http.ListenAndServe(":8080", nil)
}
