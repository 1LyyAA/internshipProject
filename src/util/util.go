package util

import (
	"fmt"
	"time"
)

type Code string
const (
	UserExistsCode Code = "USER_EXISTS"
	TeamExistsCode  Code = "TEAM_EXISTS"
	PrExistsCode    Code = "PR_EXISTS"
	PrMergedCode    Code = "PR_MERGED"
	NotAssignedCode Code = "NOT_ASSIGNED"
	NotFoundCode    Code = "NOT_FOUND"
	NoCandidateCode Code = "NO_CANDIDATE"
)

type Status string
const (
	Open   Status = "OPEN"
	Merged Status = "MERGED"
)





type ErrorResponse struct {
	Error Error `json:"error"`
}

type Error struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}




type PullRequestShort struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
	Status          Status `json:"status"`
}

type PullRequest struct {
	PullRequestShort
	AssignedReviewers []string `json:"assigned_reviewers"`
	CreatedAt         time.Time   `json:"createdAt"`
	MergedAt          *time.Time   `json:"mergedAt,omitempty"`
}


type GetReviewResponse struct {
	UserId       string        `json:"user_id"`
	PullRequests []PullRequest `json:"pull_requests"`
}
