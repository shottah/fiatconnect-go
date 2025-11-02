package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shottah/fiatconnect-go/internal/errors"
)

// ErrorHandlerMiddleware handles errors from handlers
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if there were any errors
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			// Log the error
			log.Printf("Error handling request: %v", err)

			// Convert error to response
			statusCode, errorResponse := errors.ToResponse(err)

			// Only send response if not already sent
			if !c.Writer.Written() {
				c.JSON(statusCode, errorResponse)
			}
		}
	}
}

// RecoveryMiddleware recovers from panics and returns 500 error
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)

				if !c.Writer.Written() {
					c.JSON(http.StatusInternalServerError, errors.ErrorResponse{
						Error: "Internal server error",
					})
				}

				c.Abort()
			}
		}()

		c.Next()
	}
}
