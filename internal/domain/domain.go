package domain

import "time"

type TeamMember struct {
	UserID   string `json:"user_id"`
	UserName string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type Team struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

type User struct {
	TeamMember
	TeamName string `json:"team_name"`
}

type SetIsActiveResponse struct {
	User User `json:"user"`
}

type SetIsActiveRequest struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

type Status string

const (
	Open   Status = "OPEN"
	Merged Status = "MERGED"
)


type CreatePullRequestRequest struct {
    PullRequestID   string `json:"pull_request_id"`
    PullRequestName string `json:"pull_request_name"`
    AuthorID        string `json:"author_id"`
}

type PullRequestShort struct {
	CreatePullRequestRequest
	Status          Status `json:"status"`
}

type PullRequest struct {
	PullRequestShort
	AssignedReviewers []string   `json:"assigned_reviewers"`
	CreatedAt         time.Time  `json:"createdAt"`
	MergedAt          *time.Time `json:"mergedAt,omitempty"`
}

type GetReviewResponse struct {
	UserId       string        `json:"user_id"`
	PullRequests []PullRequestShort `json:"pull_requests"`
}

type MergePRrequest struct {
	PullRequestID string `json:"pull_request_id"`
}

type ReassignReviewerRequest struct {
	PullRequestID   string `json:"pull_request_id"`
	OldReviewerID   string `json:"old_reviewer_id"`
}

