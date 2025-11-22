package handlers

import (
	"errors"
	"net/http"
	"app/internal/util"
)

func HandleAPIError(w http.ResponseWriter, err error) {
	var apiErr *util.APIError

	if errors.As(err, &apiErr) {
		resp := util.NewErrorResponse(*apiErr)
		status := apiErr.HTTPCode()

		WriteJSON(w, status, resp)
		return
	}

	// Fallback for unexpected errors
	WriteJSON(w, http.StatusInternalServerError, util.NewErrorResponse(util.APIError{
		Code:    "INTERNAL_ERROR",
		Message: "internal server error",
	}))
}

