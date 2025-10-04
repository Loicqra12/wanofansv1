package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

// Structures de données temporaires (à remplacer par MongoDB)
type User struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	Avatar      string `json:"avatar,omitempty"`
	Role        string `json:"role"` // fan, creator, admin
	IsVerified  bool   `json:"isVerified"`
	KYCStatus   string `json:"kycStatus"` // pending, approved, rejected, not_submitted
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type Creator struct {
	User
	Bio                string            `json:"bio,omitempty"`
	CoverImage         string            `json:"coverImage,omitempty"`
	SubscriptionPrice  float64           `json:"subscriptionPrice"`
	Currency           string            `json:"currency"`
	TotalSubscribers   int               `json:"totalSubscribers"`
	TotalEarnings      float64           `json:"totalEarnings"`
	IsLive             bool              `json:"isLive"`
	Categories         []string          `json:"categories"`
	SocialLinks        map[string]string `json:"socialLinks,omitempty"`
}

type RegisterRequest struct {
	Email           string `json:"email"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
	Role            string `json:"role"`
	AcceptTerms     bool   `json:"acceptTerms"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Base de données temporaire en mémoire
var users []User
var creators []Creator

func main() {
	// Charger les variables d'environnement
	if err := godotenv.Load(); err != nil {
		log.Println("Aucun fichier .env trouvé")
	}

	// Configuration du port
	port := os.Getenv("USER_SERVICE_PORT")
	if port == "" {
		port = "8081"
	}

	// Initialiser Fiber
	app := fiber.New(fiber.Config{
		AppName: "WanoFans User Service v1.0.0",
	})

	// Middlewares
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Routes de base
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service": "WanoFans User Service",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
			"database": fiber.Map{
				"mongodb": "not_connected", // À implémenter
				"redis":   "not_connected", // À implémenter
			},
		})
	})

	// Routes API v1
	v1 := app.Group("/api/v1")

	// Routes d'authentification
	auth := v1.Group("/auth")
	auth.Post("/register", handleRegister)
	auth.Post("/login", handleLogin)
	auth.Post("/logout", handleLogout)
	auth.Post("/refresh", handleRefreshToken)
	auth.Post("/verify-email", handleVerifyEmail)
	auth.Post("/forgot-password", handleForgotPassword)
	auth.Post("/reset-password", handleResetPassword)

	// Routes utilisateurs
	users := v1.Group("/users")
	users.Get("/", handleGetUsers)
	users.Get("/:id", handleGetUser)
	users.Put("/:id", handleUpdateUser)
	users.Delete("/:id", handleDeleteUser)
	users.Get("/:id/profile", handleGetUserProfile)
	users.Put("/:id/profile", handleUpdateUserProfile)

	// Routes créateurs
	creators := v1.Group("/creators")
	creators.Get("/", handleGetCreators)
	creators.Get("/:id", handleGetCreator)
	creators.Put("/:id", handleUpdateCreator)
	creators.Get("/:id/stats", handleGetCreatorStats)
	creators.Put("/:id/settings", handleUpdateCreatorSettings)

	// Routes KYC
	kyc := v1.Group("/kyc")
	kyc.Post("/submit", handleSubmitKYC)
	kyc.Get("/:userId", handleGetKYCStatus)
	kyc.Put("/:userId/approve", handleApproveKYC)
	kyc.Put("/:userId/reject", handleRejectKYC)

	log.Printf("🚀 WanoFans User Service démarré sur le port %s", port)
	log.Printf("📍 Health check: http://localhost:%s/health", port)
	log.Printf("📍 API Docs: http://localhost:%s/api/v1", port)

	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Erreur lors du démarrage du serveur:", err)
	}
}

// Handlers d'authentification
func handleRegister(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	// Validation basique
	if req.Email == "" || req.Username == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Email, nom d'utilisateur et mot de passe requis",
		})
	}

	if req.Password != req.ConfirmPassword {
		return c.Status(400).JSON(fiber.Map{
			"error": "Les mots de passe ne correspondent pas",
		})
	}

	if !req.AcceptTerms {
		return c.Status(400).JSON(fiber.Map{
			"error": "Vous devez accepter les conditions d'utilisation",
		})
	}

	// Vérifier si l'utilisateur existe déjà
	for _, user := range users {
		if user.Email == req.Email || user.Username == req.Username {
			return c.Status(409).JSON(fiber.Map{
				"error": "Utilisateur déjà existant",
			})
		}
	}

	// Créer un nouvel utilisateur (simulation)
	newUser := User{
		ID:         generateID(),
		Email:      req.Email,
		Username:   req.Username,
		Role:       req.Role,
		IsVerified: false,
		KYCStatus:  "not_submitted",
		CreatedAt:  "2024-01-01T00:00:00Z",
		UpdatedAt:  "2024-01-01T00:00:00Z",
	}

	users = append(users, newUser)

	return c.Status(201).JSON(fiber.Map{
		"message": "Utilisateur créé avec succès",
		"user":    newUser,
		"token":   "jwt_token_placeholder", // À implémenter avec JWT
	})
}

func handleLogin(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	// Rechercher l'utilisateur
	for _, user := range users {
		if user.Email == req.Email {
			// Ici, on vérifierait le mot de passe hashé
			return c.JSON(fiber.Map{
				"message": "Connexion réussie",
				"user":    user,
				"token":   "jwt_token_placeholder", // À implémenter
			})
		}
	}

	return c.Status(401).JSON(fiber.Map{
		"error": "Email ou mot de passe incorrect",
	})
}

func handleLogout(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "Déconnexion réussie",
	})
}

func handleRefreshToken(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Endpoint en développement",
	})
}

func handleVerifyEmail(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Vérification email en développement",
	})
}

func handleForgotPassword(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Mot de passe oublié en développement",
	})
}

func handleResetPassword(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Réinitialisation mot de passe en développement",
	})
}

// Handlers utilisateurs
func handleGetUsers(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"users": users,
		"total": len(users),
	})
}

func handleGetUser(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for _, user := range users {
		if user.ID == id {
			return c.JSON(user)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Utilisateur non trouvé",
	})
}

func handleUpdateUser(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Mise à jour utilisateur en développement",
	})
}

func handleDeleteUser(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Suppression utilisateur en développement",
	})
}

func handleGetUserProfile(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Profil utilisateur en développement",
	})
}

func handleUpdateUserProfile(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Mise à jour profil en développement",
	})
}

// Handlers créateurs
func handleGetCreators(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"creators": creators,
		"total":    len(creators),
	})
}

func handleGetCreator(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for _, creator := range creators {
		if creator.ID == id {
			return c.JSON(creator)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Créateur non trouvé",
	})
}

func handleUpdateCreator(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Mise à jour créateur en développement",
	})
}

func handleGetCreatorStats(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Statistiques créateur en développement",
	})
}

func handleUpdateCreatorSettings(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Paramètres créateur en développement",
	})
}

// Handlers KYC
func handleSubmitKYC(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Soumission KYC en développement",
	})
}

func handleGetKYCStatus(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Statut KYC en développement",
	})
}

func handleApproveKYC(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Approbation KYC en développement",
	})
}

func handleRejectKYC(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Rejet KYC en développement",
	})
}

// Utilitaires
func generateID() string {
	// Générateur d'ID simple (à remplacer par UUID)
	return "user_" + "12345"
}
