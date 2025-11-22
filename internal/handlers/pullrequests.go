package handlers

import (
	"app/internal/domain"
	"encoding/json"
	"io"
	"net/http"
)

type PRreqestsRepo interface {
	createPullRequest(pr domain.PullRequestShort) (domain.PullRequest, error)
	mergePullRequest(prID string) (domain.PullRequest, error)
	reassignReviewer(prID, oldReviewerID string) (domain.PullRequest, string, error) 
}

type PullRequestHandler struct {
	PRStore PRreqestsRepo
}

func NewPullRequestHandler(store PRreqestsRepo) *PullRequestHandler {
	return &PullRequestHandler{PRStore: store}
}

func (h *PullRequestHandler) CreatePullRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	req, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var pr domain.PullRequestShort
	if err := json.Unmarshal(req, &pr); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	createdPR, err := h.PRStore.createPullRequest(pr)
	if err != nil {
		HandleAPIError(w, err)
		return
	}
	
	WriteJSON(w, http.StatusCreated, map[string]any{"pr": createdPR,})
}

func (h *PullRequestHandler) MergePullRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	req, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var mergeRequest domain.MergePRrequest
	if err := json.Unmarshal(req, &mergeRequest); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mergedPR, err := h.PRStore.mergePullRequest(mergeRequest.PullRequestID)
	if err != nil {
		HandleAPIError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"pr": mergedPR,})
}

func (h *PullRequestHandler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	req, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var reassignRequest domain.ReassignReviewerRequest
	if err := json.Unmarshal(req, &reassignRequest); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pr, replacedBy, err := h.PRStore.reassignReviewer(reassignRequest.PullRequestID, reassignRequest.OldReviewerID)
	if err != nil {
		HandleAPIError(w, err)
		return
	}
	
	WriteJSON(w, http.StatusOK, map[string]any{"pr": pr, "replaced_by": replacedBy,})
}