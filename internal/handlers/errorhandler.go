package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"app/internal/util"
)

func HandleError(w http.ResponseWriter, err error) {
	var apiErr *util.APIError
	// Если ошибка — это APIError (в любом wrap)
	if errors.As(err, &apiErr) {
		resp := util.NewErrorResponse(*apiErr)
		status := GetHTTPStatusByCode(apiErr.Code)

		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(resp)
		return
	}

	// Любая другая ошибка — internal
	w.WriteHeader(500)
	_ = json.NewEncoder(w).Encode(NewErrorResponse(&APIError{
		Code:    "INTERNAL_ERROR",
		Message: "internal server error",
	}))
}