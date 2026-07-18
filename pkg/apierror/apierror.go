package apierror

import (
	"net/http"
)

// APIError represents the error detail structure
type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// Response represents the full API response for errors
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Meta    interface{} `json:"meta"`
	Error   *APIError   `json:"error"`
}

// Standard application errors
var (
	ErrNotFound = &APIError{
		Code:    "NOT_FOUND",
		Message: "The requested resource could not be found",
	}
	ErrUnauthorized = &APIError{
		Code:    "UNAUTHORIZED",
		Message: "Authentication credentials are required or invalid",
	}
	ErrForbidden = &APIError{
		Code:    "FORBIDDEN",
		Message: "You do not have permission to perform this action",
	}
	ErrInternalServer = &APIError{
		Code:    "INTERNAL_SERVER_ERROR",
		Message: "An unexpected error occurred on the server",
	}
)

// New creates a custom APIError
func New(code, message string, details interface{}) *APIError {
	return &APIError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// JSONResponse converts an APIError into a standard Response format
func JSONResponse(apiErr *APIError) Response {
	return Response{
		Success: false,
		Data:    nil,
		Meta:    nil,
		Error:   apiErr,
	}
}

// GetHTTPStatusCode maps error codes to HTTP status codes
func (e *APIError) GetHTTPStatusCode() int {
	switch e.Code {
	case "NOT_FOUND":
		return http.StatusNotFound
	case "UNAUTHORIZED":
		return http.StatusUnauthorized
	case "FORBIDDEN":
		return http.StatusForbidden
	case "BAD_REQUEST", "VALIDATION_ERROR":
		return http.StatusBadRequest
	case "CONFLICT":
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
