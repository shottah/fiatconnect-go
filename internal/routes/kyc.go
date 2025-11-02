package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shottah/fiatconnect-go/internal/errors"
	"github.com/shottah/fiatconnect-go/internal/middleware"
	"github.com/shottah/fiatconnect-go/internal/types"
)

// SetupKYCRoutes sets up KYC-related routes
func SetupKYCRoutes(router *gin.RouterGroup) {
	// These routes require SIWE authentication
	router.Use(middleware.RequireAuthMiddleware())

	// POST /kyc/:kycSchema - Submit KYC data
	router.POST("/:kycSchema", handleSubmitKYC())

	// GET /kyc/:kycSchema/status - Get KYC status
	router.GET("/:kycSchema/status", handleGetKYCStatus())

	// DELETE /kyc/:kycSchema - Delete KYC data
	router.DELETE("/:kycSchema", handleDeleteKYC())
}

func handleSubmitKYC() gin.HandlerFunc {
	return func(c *gin.Context) {
		account, _ := middleware.GetAuthenticatedAccount(c)
		kycSchema := c.Param("kycSchema")

		// Validate KYC schema
		if !isValidKYCSchema(kycSchema) {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidSchemaError(kycSchema),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		var body map[string]interface{}
		if err := c.ShouldBindJSON(&body); err != nil {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidParametersError("Invalid request body", err.Error()),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement KYC submission logic
		// This should:
		// 1. Validate the KYC data matches the schema
		// 2. Store the KYC data linked to the authenticated user
		// 3. Initiate KYC verification process
		// 4. Return KYC status

		c.JSON(http.StatusNotImplemented, gin.H{
			"error":     "POST /kyc/:kycSchema not implemented",
			"account":   account,
			"kycSchema": kycSchema,
		})
	}
}

func handleGetKYCStatus() gin.HandlerFunc {
	return func(c *gin.Context) {
		account, _ := middleware.GetAuthenticatedAccount(c)
		kycSchema := c.Param("kycSchema")

		// Validate KYC schema
		if !isValidKYCSchema(kycSchema) {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidSchemaError(kycSchema),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement KYC status retrieval logic
		// This should:
		// 1. Fetch KYC status for the authenticated user and schema
		// 2. Return the KYC status response

		c.JSON(http.StatusNotImplemented, gin.H{
			"error":     "GET /kyc/:kycSchema/status not implemented",
			"account":   account,
			"kycSchema": kycSchema,
		})
	}
}

func handleDeleteKYC() gin.HandlerFunc {
	return func(c *gin.Context) {
		account, _ := middleware.GetAuthenticatedAccount(c)
		kycSchema := c.Param("kycSchema")

		// Validate KYC schema
		if !isValidKYCSchema(kycSchema) {
			statusCode, errorResponse := errors.ToResponse(
				errors.NewInvalidSchemaError(kycSchema),
			)
			c.JSON(statusCode, errorResponse)
			return
		}

		// TODO: Implement KYC deletion logic
		// This should:
		// 1. Verify the KYC data belongs to the authenticated user
		// 2. Delete the KYC data
		// 3. Return success status

		c.JSON(http.StatusNotImplemented, gin.H{
			"error":     "DELETE /kyc/:kycSchema not implemented",
			"account":   account,
			"kycSchema": kycSchema,
		})
	}
}

func isValidKYCSchema(schema string) bool {
	validSchemas := []types.KycSchema{
		types.PersonalDataAndDocumentsKycSchema,
	}

	for _, valid := range validSchemas {
		if string(valid) == schema {
			return true
		}
	}
	return false
}
