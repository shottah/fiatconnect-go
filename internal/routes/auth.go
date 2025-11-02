package routes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shottah/fiatconnect-go/internal/config"
	"github.com/shottah/fiatconnect-go/internal/errors"
	"github.com/shottah/fiatconnect-go/internal/middleware"
	"github.com/shottah/fiatconnect-go/internal/types"
)

// SetupAuthRoutes sets up authentication-related routes
func SetupAuthRoutes(router *gin.RouterGroup, cfg *config.Config) {
	// POST /auth/login - Authenticate with SIWE
	router.POST("/login", handleLogin(cfg))

	// DELETE /auth/logout - Clear session
	router.DELETE("/logout", handleLogout())

	// GET /auth/clock - Get server time
	router.GET("/clock", handleClock())
}

func handleLogin(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.AuthRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidParametersError("Invalid request body", err.Error()),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// Validate SIWE message and signature
		sessionData, err := middleware.ValidateSIWE(req.Message, req.Signature, cfg)
		if err != nil {
			statusCode, errorResponse := errors.ToResponse(err)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Validate nonce to prevent replay attacks
		// This should check if the nonce has been used before and mark it as used
		// with an expiration time matching the SIWE message expiration

		// Store session data
		if err := middleware.SetSessionData(c, sessionData); err != nil {
			statusCode, errorResponse := errors.ToResponse(err)
			c.JSON(statusCode, errorResponse)
			return
		}

		c.Status(http.StatusOK)
	}
}

func handleLogout() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := middleware.ClearSession(c); err != nil {
			statusCode, errorResponse := errors.ToResponse(err)
			c.JSON(statusCode, errorResponse)
			return
		}

		c.Status(http.StatusOK)
	}
}

func handleClock() gin.HandlerFunc {
	return func(c *gin.Context) {
		response := types.ClockResponse{
			Time: time.Now().UTC().Format(time.RFC3339),
		}
		c.JSON(http.StatusOK, response)
	}
}
