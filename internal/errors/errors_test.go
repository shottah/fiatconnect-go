package errors

import (
	"net/http"
	"testing"
)

func TestNewInvalidParametersError(t *testing.T) {
	err := NewInvalidParametersError("Invalid input", "details")

	if err.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, err.StatusCode)
	}

	if err.Message != "Invalid input" {
		t.Errorf("Expected message 'Invalid input', got '%s'", err.Message)
	}

	if err.Details != "details" {
		t.Errorf("Expected details 'details', got '%v'", err.Details)
	}
}

func TestNewInvalidSchemaError(t *testing.T) {
	schema := "TestSchema"
	err := NewInvalidSchemaError(schema)

	if err.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("Expected status code %d, got %d", http.StatusUnprocessableEntity, err.StatusCode)
	}

	expectedMsg := "Unsupported schema: TestSchema"
	if err.Message != expectedMsg {
		t.Errorf("Expected message '%s', got '%s'", expectedMsg, err.Message)
	}
}

func TestNewResourceNotFoundError(t *testing.T) {
	err := NewResourceNotFoundError("Account", "123")

	if err.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, err.StatusCode)
	}

	expectedMsg := "Account not found: 123"
	if err.Message != expectedMsg {
		t.Errorf("Expected message '%s', got '%s'", expectedMsg, err.Message)
	}
}

func TestNewUnauthorizedError(t *testing.T) {
	tests := []struct {
		name           string
		message        string
		expectedMsg    string
	}{
		{
			name:        "With custom message",
			message:     "Invalid token",
			expectedMsg: "Invalid token",
		},
		{
			name:        "With empty message",
			message:     "",
			expectedMsg: "Unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewUnauthorizedError(tt.message)

			if err.StatusCode != http.StatusUnauthorized {
				t.Errorf("Expected status code %d, got %d", http.StatusUnauthorized, err.StatusCode)
			}

			if err.Message != tt.expectedMsg {
				t.Errorf("Expected message '%s', got '%s'", tt.expectedMsg, err.Message)
			}
		})
	}
}

func TestToResponse(t *testing.T) {
	tests := []struct {
		name               string
		err                error
		expectedStatusCode int
		expectedError      string
	}{
		{
			name:               "InvalidParametersError",
			err:                NewInvalidParametersError("Bad input", nil),
			expectedStatusCode: http.StatusBadRequest,
			expectedError:      "Bad input",
		},
		{
			name:               "InvalidSchemaError",
			err:                NewInvalidSchemaError("TestSchema"),
			expectedStatusCode: http.StatusUnprocessableEntity,
			expectedError:      "Unsupported schema: TestSchema",
		},
		{
			name:               "ResourceNotFoundError",
			err:                NewResourceNotFoundError("User", "456"),
			expectedStatusCode: http.StatusNotFound,
			expectedError:      "User not found: 456",
		},
		{
			name:               "UnauthorizedError",
			err:                NewUnauthorizedError("Not authorized"),
			expectedStatusCode: http.StatusUnauthorized,
			expectedError:      "Not authorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statusCode, response := ToResponse(tt.err)

			if statusCode != tt.expectedStatusCode {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatusCode, statusCode)
			}

			if response.Error != tt.expectedError {
				t.Errorf("Expected error '%s', got '%s'", tt.expectedError, response.Error)
			}
		})
	}
}
