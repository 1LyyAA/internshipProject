package handlers

import (
	"app/internal/domain"
	"app/internal/util"
	"encoding/json"
	"io"
	"net/http"
)

type UserRepo interface {
	SetUserActiveFlag(userID string, isActive bool) (domain.User, error)
	GetUserReviews(userID string) ([]domain.PullRequestShort, error)
}

type UserHandler struct {
	UserStore UserRepo
}

func NewUserHandler(store UserRepo) *UserHandler {
	return &UserHandler{UserStore: store}
}

func (h *UserHandler) SetFlag(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	req, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var flagRequest domain.SetIsActiveRequest
	if err := json.Unmarshal(req, &flagRequest); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	
	user, err := h.UserStore.SetUserActiveFlag(flagRequest.UserID, flagRequest.IsActive)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(util.ErrorResponse{Error: *err.(*util.APIError)})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(domain.SetIsActiveResponse{User: user})
}

func (h *UserHandler) GetReviews(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("user_id")
	w.Header().Set("Content-Type", "application/json")

	pullRequests, err := h.UserStore.GetUserReviews(userID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(util.ErrorResponse{Error: *err.(*util.APIError)})
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(domain.GetReviewResponse{
		UserId:       userID,
		PullRequests: pullRequests,
	})
	
}