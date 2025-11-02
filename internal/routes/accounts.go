package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shottah/fiatconnect-go/internal/errors"
	"github.com/shottah/fiatconnect-go/internal/middleware"
)

// SetupAccountsRoutes sets up fiat account-related routes
func SetupAccountsRoutes(router *gin.RouterGroup) {
	// These routes require SIWE authentication
	router.Use(middleware.RequireAuthMiddleware())

	// POST /accounts - Add a new fiat account
	router.POST("/", handleAddAccount())

	// GET /accounts - Get all fiat accounts for authenticated user
	router.GET("/", handleGetAccounts())

	// DELETE /accounts/:fiatAccountId - Delete a fiat account
	router.DELETE("/:fiatAccountId", handleDeleteAccount())
}

func handleAddAccount() gin.HandlerFunc {
	return func(c *gin.Context) {
		account, _ := middleware.GetAuthenticatedAccount(c)

		// Parse request body based on schema
		var body map[string]interface{}
		if err := c.ShouldBindJSON(&body); err != nil {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidParametersError("Invalid request body", err.Error()),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement account creation logic
		// This should:
		// 1. Validate the fiat account schema from the request
		// 2. Validate the account data matches the schema
		// 3. Store the account linked to the authenticated user
		// 4. Return the created account details with fiatAccountId

		c.JSON(http.StatusNotImplemented, gin.H{
			"error":   "POST /accounts not implemented",
			"account": account,
		})
	}
}

func handleGetAccounts() gin.HandlerFunc {
	return func(c *gin.Context) {
		account, _ := middleware.GetAuthenticatedAccount(c)

		// TODO: Implement account retrieval logic
		// This should:
		// 1. Fetch all fiat accounts for the authenticated user
		// 2. Return list of accounts with their schemas and details

		c.JSON(http.StatusNotImplemented, gin.H{
			"error":   "GET /accounts not implemented",
			"account": account,
		})
	}
}

func handleDeleteAccount() gin.HandlerFunc {
	return func(c *gin.Context) {
		account, _ := middleware.GetAuthenticatedAccount(c)
		fiatAccountID := c.Param("fiatAccountId")

		if fiatAccountID == "" {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidParametersError("Missing fiatAccountId", nil),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement account deletion logic
		// This should:
		// 1. Verify the account belongs to the authenticated user
		// 2. Delete the account
		// 3. Return success status

		c.JSON(http.StatusNotImplemented, gin.H{
			"error":          "DELETE /accounts/:fiatAccountId not implemented",
			"account":        account,
			"fiatAccountId":  fiatAccountID,
		})
	}
}
