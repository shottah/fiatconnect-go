package config

import (
	"os"
	"testing"
	"time"
)

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "Environment variable set",
			key:          "TEST_KEY",
			defaultValue: "default",
			envValue:     "custom",
			expected:     "custom",
		},
		{
			name:         "Environment variable not set",
			key:          "NONEXISTENT_KEY",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			result := getEnv(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestGetEnvBool(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue bool
		envValue     string
		expected     bool
	}{
		{
			name:         "True value",
			key:          "TEST_BOOL",
			defaultValue: false,
			envValue:     "true",
			expected:     true,
		},
		{
			name:         "False value",
			key:          "TEST_BOOL",
			defaultValue: true,
			envValue:     "false",
			expected:     false,
		},
		{
			name:         "Invalid value uses default",
			key:          "TEST_BOOL",
			defaultValue: true,
			envValue:     "invalid",
			expected:     true,
		},
		{
			name:         "Not set uses default",
			key:          "NONEXISTENT_BOOL",
			defaultValue: false,
			envValue:     "",
			expected:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnvBool(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestGetEnvInt(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue int
		envValue     string
		expected     int
	}{
		{
			name:         "Valid integer",
			key:          "TEST_INT",
			defaultValue: 0,
			envValue:     "42",
			expected:     42,
		},
		{
			name:         "Invalid value uses default",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "invalid",
			expected:     10,
		},
		{
			name:         "Not set uses default",
			key:          "NONEXISTENT_INT",
			defaultValue: 5,
			envValue:     "",
			expected:     5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnvInt(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestConfigValidation(t *testing.T) {
	// Save original args
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	// Clear environment
	os.Clearenv()

	tests := []struct {
		name        string
		setupEnv    func()
		shouldError bool
		errorMsg    string
	}{
		{
			name: "Missing SESSION_SECRET",
			setupEnv: func() {
				os.Setenv("PROVIDER_ID", "test-provider")
			},
			shouldError: true,
			errorMsg:    "SESSION_SECRET is required",
		},
		{
			name: "Missing PROVIDER_ID",
			setupEnv: func() {
				os.Setenv("SESSION_SECRET", "test-secret")
			},
			shouldError: true,
			errorMsg:    "PROVIDER_ID is required",
		},
		{
			name: "Valid configuration",
			setupEnv: func() {
				os.Setenv("SESSION_SECRET", "test-secret")
				os.Setenv("PROVIDER_ID", "test-provider")
				os.Setenv("PORT", "8080")
				os.Setenv("SIWE_MAX_EXPIRATION_HOURS", "2")
			},
			shouldError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Clearenv()
			os.Args = []string{"cmd"}
			tt.setupEnv()

			cfg, err := Load()

			if tt.shouldError {
				if err == nil {
					t.Error("Expected error but got none")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("Expected error '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}

				if cfg == nil {
					t.Fatal("Expected config to be non-nil")
				}

				// Validate some default values
				if cfg.Port != "8080" {
					t.Errorf("Expected port '8080', got '%s'", cfg.Port)
				}

				if cfg.SIWEMaxExpirationTime != 2*time.Hour {
					t.Errorf("Expected max expiration 2h, got %v", cfg.SIWEMaxExpirationTime)
				}
			}
		})
	}
}
