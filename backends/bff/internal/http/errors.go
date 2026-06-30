package http

import (
	"errors"
	"net/http"

	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/messages"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	"github.com/gin-gonic/gin"
)

type apiError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *apiError) Error() string {
	return e.Message
}

type APIError = apiError

func NewAPIError(statusCode int, code string, message string) *APIError {
	return &APIError{
		StatusCode: statusCode,
		Code:       code,
		Message:    message,
	}
}

type errorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

func writeAPIError(c *gin.Context, apiErr apiError) {
	c.AbortWithStatusJSON(apiErr.StatusCode, errorResponse{
		Code:      apiErr.Code,
		Message:   apiErr.Message,
		RequestID: requestIDFromContext(c),
	})
}

func classifyError(err error) apiError {
	if err == nil {
		return apiError{
			StatusCode: http.StatusInternalServerError,
			Code:       "internal_error",
			Message:    "internal server error",
		}
	}

	var pErr *profile.APIError
	if errors.As(err, &pErr) {
		if pErr.Code != "" {
			return apiError{
				StatusCode: pErr.StatusCode,
				Code:       pErr.Code,
				Message:    pErr.Message,
			}
		}
		switch {
		case pErr.StatusCode >= 400 && pErr.StatusCode < 500:
			return apiError{
				StatusCode: pErr.StatusCode,
				Code:       "profile_service_client_error",
				Message:    "profile service rejected the request",
			}
		default:
			return apiError{
				StatusCode: http.StatusBadGateway,
				Code:       "profile_service_error",
				Message:    "profile service unavailable",
			}
		}
	}

	var lErr *listing.APIError
	if errors.As(err, &lErr) {
		switch {
		case lErr.StatusCode >= 400 && lErr.StatusCode < 500:
			return apiError{
				StatusCode: lErr.StatusCode,
				Code:       "listing_service_client_error",
				Message:    "listing service rejected the request",
			}
		default:
			return apiError{
				StatusCode: http.StatusBadGateway,
				Code:       "listing_service_error",
				Message:    "listing service unavailable",
			}
		}
	}

	var mErr *messages.APIError
	if errors.As(err, &mErr) {
		switch {
		case mErr.StatusCode >= 400 && mErr.StatusCode < 500:
			return apiError{
				StatusCode: mErr.StatusCode,
				Code:       "chat_service_client_error",
				Message:    "chat service rejected the request",
			}
		default:
			return apiError{
				StatusCode: http.StatusBadGateway,
				Code:       "chat_service_error",
				Message:    "chat service unavailable",
			}
		}
	}

	var known *apiError
	if errors.As(err, &known) {
		return *known
	}

	return apiError{
		StatusCode: http.StatusInternalServerError,
		Code:       "internal_error",
		Message:    "internal server error",
	}
}
