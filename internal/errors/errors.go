package errors

import (
	"fmt"
	"net/http"
)

// FiatConnectError represents the base error type for all FiatConnect errors
type FiatConnectError struct {
	StatusCode int
	Message    string
	Details    interface{}
}

func (e *FiatConnectError) Error() string {
	return e.Message
}

// Specific error types matching the TypeScript implementation

// InvalidParametersError represents validation errors (400)
type InvalidParametersError struct {
	*FiatConnectError
}

func NewInvalidParametersError(message string, details interface{}) *InvalidParametersError {
	return &InvalidParametersError{
		FiatConnectError: &FiatConnectError{
			StatusCode: http.StatusBadRequest,
			Message:    message,
			Details:    details,
		},
	}
}

// InvalidSchemaError represents unsupported schema errors (422)
type InvalidSchemaError struct {
	*FiatConnectError
}

func NewInvalidSchemaError(schema string) *InvalidSchemaError {
	return &InvalidSchemaError{
		FiatConnectError: &FiatConnectError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    fmt.Sprintf("Unsupported schema: %s", schema),
			Details:    nil,
		},
	}
}

// ResourceNotFoundError represents missing resource errors (404)
type ResourceNotFoundError struct {
	*FiatConnectError
}

func NewResourceNotFoundError(resource string, id string) *ResourceNotFoundError {
	return &ResourceNotFoundError{
		FiatConnectError: &FiatConnectError{
			StatusCode: http.StatusNotFound,
			Message:    fmt.Sprintf("%s not found: %s", resource, id),
			Details:    nil,
		},
	}
}

// UnauthorizedError represents authentication errors (401)
type UnauthorizedError struct {
	*FiatConnectError
}

func NewUnauthorizedError(message string) *UnauthorizedError {
	if message == "" {
		message = "Unauthorized"
	}
	return &UnauthorizedError{
		FiatConnectError: &FiatConnectError{
			StatusCode: http.StatusUnauthorized,
			Message:    message,
			Details:    nil,
		},
	}
}

// ErrorResponse represents the JSON structure for error responses
type ErrorResponse struct {
	Error   string      `json:"error"`
	Details interface{} `json:"details,omitempty"`
}

// ToResponse converts a FiatConnectError to an ErrorResponse
func ToResponse(err error) (int, ErrorResponse) {
	switch e := err.(type) {
	case *InvalidParametersError:
		return e.StatusCode, ErrorResponse{
			Error:   e.Message,
			Details: e.Details,
		}
	case *InvalidSchemaError:
		return e.StatusCode, ErrorResponse{
			Error:   e.Message,
			Details: e.Details,
		}
	case *ResourceNotFoundError:
		return e.StatusCode, ErrorResponse{
			Error:   e.Message,
			Details: e.Details,
		}
	case *UnauthorizedError:
		return e.StatusCode, ErrorResponse{
			Error:   e.Message,
			Details: e.Details,
		}
	default:
		// Generic internal server error
		return http.StatusInternalServerError, ErrorResponse{
			Error: "Internal server error",
		}
	}
}
