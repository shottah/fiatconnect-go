package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shottah/fiatconnect-go/internal/config"
	"github.com/shottah/fiatconnect-go/internal/errors"
	"github.com/shottah/fiatconnect-go/internal/middleware"
	"github.com/shottah/fiatconnect-go/internal/types"
)

// SetupQuoteRoutes sets up quote-related routes
func SetupQuoteRoutes(router *gin.RouterGroup, cfg *config.Config) {
	// Apply authentication middleware
	if cfg.SIWERequired {
		router.Use(middleware.RequireAuthMiddleware())
	} else {
		router.Use(middleware.OptionalAuthMiddleware(cfg))
	}

	// POST /quote/in - Get quote for cash-in (fiat -> crypto)
	router.POST("/in", handleQuoteIn())

	// POST /quote/out - Get quote for cash-out (crypto -> fiat)
	router.POST("/out", handleQuoteOut())
}

func handleQuoteIn() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.QuoteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidParametersError("Invalid request body", err.Error()),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement quote calculation logic for cash-in
		// This should:
		// 1. Validate the quote request parameters
		// 2. Calculate exchange rates and fees
		// 3. Generate a quote ID
		// 4. Store the quote with expiration time
		// 5. Return the quote response

		c.JSON(http.StatusNotImplemented, gin.H{
			"error": "POST /quote/in not implemented",
		})
	}
}

func handleQuoteOut() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.QuoteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidParametersError("Invalid request body", err.Error()),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement quote calculation logic for cash-out
		// This should:
		// 1. Validate the quote request parameters
		// 2. Calculate exchange rates and fees
		// 3. Generate a quote ID
		// 4. Store the quote with expiration time
		// 5. Return the quote response

		c.JSON(http.StatusNotImplemented, gin.H{
			"error": "POST /quote/out not implemented",
		})
	}
}
