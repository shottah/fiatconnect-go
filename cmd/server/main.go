package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/shottah/fiatconnect-go/internal/config"
	"github.com/shottah/fiatconnect-go/internal/middleware"
	"github.com/shottah/fiatconnect-go/internal/routes"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize session store
	middleware.InitSessionStore(cfg.SessionSecret)

	// Create Gin router
	router := gin.Default()

	// Apply global middleware
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.SessionMiddleware())
	router.Use(middleware.ErrorHandlerMiddleware())

	// Setup API routes
	setupRoutes(router, cfg)

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	log.Printf("Starting FiatConnect API server on %s", addr)
	log.Printf("SIWE Required: %v", cfg.SIWERequired)
	log.Printf("Provider ID: %s", cfg.ProviderID)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRoutes(router *gin.Engine, cfg *config.Config) {
	// API version prefix
	v1 := router.Group("/v1")

	// Auth routes (no authentication required)
	authGroup := v1.Group("/auth")
	routes.SetupAuthRoutes(authGroup, cfg)

	// Quote routes (authentication based on config)
	quoteGroup := v1.Group("/quote")
	routes.SetupQuoteRoutes(quoteGroup, cfg)

	// Account routes (authentication required)
	accountsGroup := v1.Group("/accounts")
	routes.SetupAccountsRoutes(accountsGroup)

	// KYC routes (authentication required)
	kycGroup := v1.Group("/kyc")
	routes.SetupKYCRoutes(kycGroup)

	// Transfer routes (authentication required)
	transferGroup := v1.Group("/transfer")
	routes.SetupTransferRoutes(transferGroup)

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
}
