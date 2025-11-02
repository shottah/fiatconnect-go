package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	// Server configuration
	Port string
	Host string

	// Session configuration
	SessionSecret string

	// SIWE configuration
	SIWERequired          bool
	SIWEDomain            string
	SIWEMaxExpirationTime time.Duration

	// Provider configuration
	ProviderID string
}

// Load loads configuration from environment variables and command line flags
func Load() (*Config, error) {
	// Load .env file if it exists (ignore error if file doesn't exist)
	_ = godotenv.Load()

	cfg := &Config{}

	// Define command line flags
	port := flag.String("port", getEnv("PORT", "3000"), "Server port")
	host := flag.String("host", getEnv("HOST", "localhost"), "Server host")
	sessionSecret := flag.String("session-secret", getEnv("SESSION_SECRET", ""), "Session secret key")
	siweRequired := flag.Bool("siwe-required", getEnvBool("SIWE_REQUIRED", false), "Require SIWE authentication")
	siweDomain := flag.String("siwe-domain", getEnv("SIWE_DOMAIN", "localhost:3000"), "SIWE domain")
	siweMaxExpHours := flag.Int("siwe-max-exp-hours", getEnvInt("SIWE_MAX_EXPIRATION_HOURS", 4), "SIWE max expiration in hours")
	providerID := flag.String("provider-id", getEnv("PROVIDER_ID", ""), "Provider ID")

	flag.Parse()

	// Set configuration values
	cfg.Port = *port
	cfg.Host = *host
	cfg.SessionSecret = *sessionSecret
	cfg.SIWERequired = *siweRequired
	cfg.SIWEDomain = *siweDomain
	cfg.SIWEMaxExpirationTime = time.Duration(*siweMaxExpHours) * time.Hour
	cfg.ProviderID = *providerID

	// Validate required fields
	if cfg.SessionSecret == "" {
		return nil, fmt.Errorf("SESSION_SECRET is required")
	}
	if cfg.ProviderID == "" {
		return nil, fmt.Errorf("PROVIDER_ID is required")
	}

	return cfg, nil
}

// Helper functions for environment variables

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return defaultValue
		}
		return parsed
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return defaultValue
		}
		return parsed
	}
	return defaultValue
}
