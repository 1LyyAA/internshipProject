package util

import (
	"fmt"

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

type ErrorResponse struct {
	Error APIError `json:"error"`
}

func NewErrorResponse(apiError APIError) ErrorResponse {
	return ErrorResponse{
		Error: apiError,
	}
}

func (e *APIError) HTTPCode() int {
	switch e.Code {
	case NotAssignedCode, PrExistsCode, PrMergedCode, NoCandidateCode:
		return 409
	case  NotFoundCode:
		return 404
	case UserExistsCode, TeamExistsCode:
		return 400
	default:
		return 400
	}
}

type APIError struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

