package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shottah/fiatconnect-go/internal/config"
	"github.com/shottah/fiatconnect-go/internal/errors"
	"github.com/shottah/fiatconnect-go/internal/types"
	"github.com/spruceid/siwe-go"
)

// AuthenticateMiddleware validates SIWE authentication
func AuthenticateMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionData, exists := GetSessionData(c)

		if !exists || sessionData == nil || sessionData.Account == "" {
			if cfg.SIWERequired {
				statusCode, errorResponse := errors.ToResponse(
					errors.NewUnauthorizedError("Authentication required"),
				)
				c.JSON(statusCode, errorResponse)
				c.Abort()
				return
			}
			// If auth is optional, continue without session data
			c.Next()
			return
		}

		// Session exists and is valid
		c.Set("account", sessionData.Account)
		c.Set("chainId", sessionData.ChainID)
		c.Next()
	}
}

// ValidateSIWE validates a SIWE message and signature
func ValidateSIWE(message, signature string, cfg *config.Config) (*types.SessionData, error) {
	// Parse the SIWE message
	parsedMessage, err := siwe.ParseMessage(message)
	if err != nil {
		return nil, errors.NewUnauthorizedError("Invalid SIWE message format")
	}

	// Validate domain
	if parsedMessage.GetDomain() != cfg.SIWEDomain {
		return nil, errors.NewUnauthorizedError("Invalid domain in SIWE message")
	}

	// Validate expiration time
	if parsedMessage.GetExpirationTime() != nil {
		maxExpiration := time.Now().Add(cfg.SIWEMaxExpirationTime)
		if parsedMessage.GetExpirationTime().After(maxExpiration) {
			return nil, errors.NewUnauthorizedError("SIWE message expiration time exceeds maximum allowed")
		}

		// Check if message is already expired
		if time.Now().After(*parsedMessage.GetExpirationTime()) {
			return nil, errors.NewUnauthorizedError("SIWE message has expired")
		}
	}

	// Validate issued at time - message shouldn't be from the future
	if parsedMessage.GetIssuedAt().After(time.Now()) {
		return nil, errors.NewUnauthorizedError("SIWE message issued in the future")
	}

	// Verify the signature
	publicKey, err := parsedMessage.VerifyEIP191(signature)
	if err != nil {
		return nil, errors.NewUnauthorizedError("Invalid signature")
	}

	// Ensure the recovered address matches the claimed address
	if publicKey.String() != parsedMessage.GetAddress().String() {
		return nil, errors.NewUnauthorizedError("Signature does not match address")
	}

	// Create session data
	sessionData := &types.SessionData{
		Account: parsedMessage.GetAddress().String(),
		ChainID: int(parsedMessage.GetChainID()),
	}

	return sessionData, nil
}

// OptionalAuthMiddleware is middleware that allows requests to proceed with or without authentication
func OptionalAuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionData, exists := GetSessionData(c)

		if exists && sessionData != nil && sessionData.Account != "" {
			c.Set("account", sessionData.Account)
			c.Set("chainId", sessionData.ChainID)
		}

		c.Next()
	}
}

// RequireAuthMiddleware enforces authentication
func RequireAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionData, exists := GetSessionData(c)

		if !exists || sessionData == nil || sessionData.Account == "" {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewUnauthorizedError("Authentication required"),
			)
			c.JSON(statusCode, errorResponse)
			c.Abort()
			return
		}

		c.Set("account", sessionData.Account)
		c.Set("chainId", sessionData.ChainID)
		c.Next()
	}
}

// GetAuthenticatedAccount retrieves the authenticated account from context
func GetAuthenticatedAccount(c *gin.Context) (string, bool) {
	account, exists := c.Get("account")
	if !exists {
		return "", false
	}
	return account.(string), true
}

// GetChainID retrieves the chain ID from context
func GetChainID(c *gin.Context) (int, bool) {
	chainID, exists := c.Get("chainId")
	if !exists {
		return 0, false
	}
	return chainID.(int), true
}
