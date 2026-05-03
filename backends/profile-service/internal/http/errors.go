package http

import (
	"encoding/json"
	"net/http"
)

type apiError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *apiError) Error() string { return e.Message }

type errorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

func writeAPIError(w http.ResponseWriter, r *http.Request, apiErr apiError) {
	writeJSON(w, apiErr.StatusCode, errorResponse{
		Code:      apiErr.Code,
		Message:   apiErr.Message,
		RequestID: requestIDFromContext(r.Context()),
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(body)
}

func defaultInternalError() apiError {
	return apiError{
		StatusCode: http.StatusInternalServerError,
		Code:       "internal_error",
		Message:    "internal server error",
	}
}
