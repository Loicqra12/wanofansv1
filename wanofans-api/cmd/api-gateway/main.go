package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Charger les variables d'environnement
	if err := godotenv.Load(); err != nil {
		log.Println("Aucun fichier .env trouvé")
	}

	// Configuration du serveur
	port := os.Getenv("API_GATEWAY_PORT")
	if port == "" {
		port = "8080"
	}

	// Initialiser Gin
	r := gin.Default()

	// Middleware CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		
		c.Next()
	})

	// Routes de base
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "WanoFans API Gateway",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"services": gin.H{
				"api-gateway":         "running",
				"user-service":        "pending",
				"payment-service":     "pending",
				"content-service":     "pending",
				"notification-service": "pending",
			},
		})
	})

	// Groupe API v1
	v1 := r.Group("/api/v1")
	{
		v1.GET("/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"api_version": "v1",
				"timestamp":   "2024-01-01T00:00:00Z",
				"environment": os.Getenv("APP_ENV"),
			})
		})

		// Routes d'authentification (à implémenter)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", func(c *gin.Context) {
				c.JSON(http.StatusNotImplemented, gin.H{
					"message": "Endpoint en développement",
				})
			})
			auth.POST("/login", func(c *gin.Context) {
				c.JSON(http.StatusNotImplemented, gin.H{
					"message": "Endpoint en développement",
				})
			})
		}

		// Routes utilisateurs (proxy vers user-service)
		users := v1.Group("/users")
		{
			users.GET("/", func(c *gin.Context) {
				c.JSON(http.StatusNotImplemented, gin.H{
					"message": "User service en développement",
				})
			})
		}

		// Routes créateurs (proxy vers user-service)
		creators := v1.Group("/creators")
		{
			creators.GET("/", func(c *gin.Context) {
				c.JSON(http.StatusNotImplemented, gin.H{
					"message": "Creator endpoints en développement",
				})
			})
		}

		// Routes paiements (proxy vers payment-service)
		payments := v1.Group("/payments")
		{
			payments.POST("/", func(c *gin.Context) {
				c.JSON(http.StatusNotImplemented, gin.H{
					"message": "Payment service en développement",
				})
			})
		}
	}

	log.Printf("🚀 WanoFans API Gateway démarré sur le port %s", port)
	log.Printf("📍 Health check: http://localhost:%s/health", port)
	log.Printf("📍 API Status: http://localhost:%s/api/v1/status", port)
	
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Erreur lors du démarrage du serveur:", err)
	}
}
