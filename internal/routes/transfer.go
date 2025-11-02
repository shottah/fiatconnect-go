package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shottah/fiatconnect-go/internal/errors"
	"github.com/shottah/fiatconnect-go/internal/middleware"
	"github.com/shottah/fiatconnect-go/internal/types"
)

// SetupTransferRoutes sets up transfer-related routes
func SetupTransferRoutes(router *gin.RouterGroup) {
	// These routes require SIWE authentication
	router.Use(middleware.RequireAuthMiddleware())

	// POST /transfer/in - Initiate cash-in transfer (fiat -> crypto)
	router.POST("/in", handleTransferIn())

	// POST /transfer/out - Initiate cash-out transfer (crypto -> fiat)
	router.POST("/out", handleTransferOut())

	// GET /transfer/:transferId/status - Get transfer status
	router.GET("/:transferId/status", handleGetTransferStatus())
}

func handleTransferIn() gin.HandlerFunc {
	return func(c *gin.Context) {
		account, _ := middleware.GetAuthenticatedAccount(c)

		var req types.TransferRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidParametersError("Invalid request body", err.Error()),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement transfer-in logic
		// This should:
		// 1. Validate the quote ID exists and is still valid
		// 2. Validate the fiat account belongs to the authenticated user
		// 3. Create a transfer record
		// 4. Initiate the transfer process
		// 5. Return transfer response with ID and status

		c.JSON(http.StatusNotImplemented, gin.H{
			"error":   "POST /transfer/in not implemented",
			"account": account,
		})
	}
}

func handleTransferOut() gin.HandlerFunc {
	return func(c *gin.Context) {
		account, _ := middleware.GetAuthenticatedAccount(c)

		var req types.TransferRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidParametersError("Invalid request body", err.Error()),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement transfer-out logic
		// This should:
		// 1. Validate the quote ID exists and is still valid
		// 2. Validate the fiat account belongs to the authenticated user
		// 3. Create a transfer record
		// 4. Generate crypto deposit address for user
		// 5. Return transfer response with ID, status, and deposit address

		c.JSON(http.StatusNotImplemented, gin.H{
			"error":   "POST /transfer/out not implemented",
			"account": account,
		})
	}
}

func handleGetTransferStatus() gin.HandlerFunc {
	return func(c *gin.Context) {
		account, _ := middleware.GetAuthenticatedAccount(c)
		transferID := c.Param("transferId")

		if transferID == "" {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidParametersError("Missing transferId", nil),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement transfer status retrieval logic
		// This should:
		// 1. Fetch the transfer by ID
		// 2. Verify it belongs to the authenticated user
		// 3. Return the transfer status response

		c.JSON(http.StatusNotImplemented, gin.H{
			"error":      "GET /transfer/:transferId/status not implemented",
			"account":    account,
			"transferId": transferID,
		})
	}
}
