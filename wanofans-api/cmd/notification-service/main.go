package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

// Structures de données
type Notification struct {
	ID        string                 `json:"id"`
	UserID    string                 `json:"userId"`
	Type      string                 `json:"type"` // push, email, sms, in_app
	Category  string                 `json:"category"` // subscription, payment, content, message, system
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Status    string                 `json:"status"` // pending, sent, delivered, failed, read
	Priority  string                 `json:"priority"` // low, medium, high, urgent
	CreatedAt string                 `json:"createdAt"`
	SentAt    string                 `json:"sentAt,omitempty"`
	ReadAt    string                 `json:"readAt,omitempty"`
}

type NotificationTemplate struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Category string            `json:"category"`
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Body     string            `json:"body"`
	Variables []string         `json:"variables"`
	Settings map[string]interface{} `json:"settings"`
}

type NotificationPreference struct {
	UserID      string            `json:"userId"`
	Categories  map[string]bool   `json:"categories"` // category -> enabled
	Types       map[string]bool   `json:"types"`      // type -> enabled
	QuietHours  map[string]string `json:"quietHours"` // start, end
	UpdatedAt   string            `json:"updatedAt"`
}

type SendNotificationRequest struct {
	UserIDs   []string               `json:"userIds"`
	Type      string                 `json:"type"`
	Category  string                 `json:"category"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Priority  string                 `json:"priority"`
	ScheduleAt string                `json:"scheduleAt,omitempty"`
}

type BulkNotificationRequest struct {
	TemplateID string                 `json:"templateId"`
	UserIDs    []string               `json:"userIds"`
	Variables  map[string]interface{} `json:"variables"`
	Priority   string                 `json:"priority"`
}

// Base de données temporaire en mémoire
var notifications []Notification
var templates []NotificationTemplate
var preferences []NotificationPreference

func main() {
	// Charger les variables d'environnement
	if err := godotenv.Load(); err != nil {
		log.Println("Aucun fichier .env trouvé")
	}

	// Configuration du port
	port := os.Getenv("NOTIFICATION_SERVICE_PORT")
	if port == "" {
		port = "8084"
	}

	// Initialiser Fiber
	app := fiber.New(fiber.Config{
		AppName: "WanoFans Notification Service v1.0.0",
	})

	// Middlewares
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Initialiser les templates par défaut
	initDefaultTemplates()

	// Routes de base
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service": "WanoFans Notification Service",
			"version": "1.0.0",
			"status":  "running",
			"providers": fiber.Map{
				"fcm":      "simulation_mode",
				"email":    "simulation_mode",
				"sms":      "simulation_mode",
				"onesignal": "not_configured",
			},
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
			"stats": fiber.Map{
				"totalNotifications": len(notifications),
				"templates":         len(templates),
				"userPreferences":   len(preferences),
			},
		})
	})

	// Routes API v1
	v1 := app.Group("/api/v1")

	// Routes notifications
	notifications := v1.Group("/notifications")
	notifications.Post("/send", handleSendNotification)
	notifications.Post("/bulk", handleBulkNotification)
	notifications.Get("/", handleGetNotifications)
	notifications.Get("/:id", handleGetNotification)
	notifications.Put("/:id/read", handleMarkAsRead)
	notifications.Delete("/:id", handleDeleteNotification)

	// Routes utilisateur
	user := v1.Group("/user/:userId")
	user.Get("/notifications", handleGetUserNotifications)
	user.Get("/notifications/unread", handleGetUnreadNotifications)
	user.Put("/notifications/read-all", handleMarkAllAsRead)
	user.Get("/preferences", handleGetUserPreferences)
	user.Put("/preferences", handleUpdateUserPreferences)

	// Routes templates
	templates := v1.Group("/templates")
	templates.Get("/", handleGetTemplates)
	templates.Post("/", handleCreateTemplate)
	templates.Get("/:id", handleGetTemplate)
	templates.Put("/:id", handleUpdateTemplate)
	templates.Delete("/:id", handleDeleteTemplate)

	// Routes push tokens
	push := v1.Group("/push")
	push.Post("/register", handleRegisterPushToken)
	push.Delete("/unregister", handleUnregisterPushToken)
	push.Post("/test", handleTestPushNotification)

	// Routes statistiques
	stats := v1.Group("/stats")
	stats.Get("/overview", handleGetNotificationStats)
	stats.Get("/delivery", handleGetDeliveryStats)
	stats.Get("/engagement", handleGetEngagementStats)

	log.Printf("🚀 WanoFans Notification Service démarré sur le port %s", port)
	log.Printf("📍 Health check: http://localhost:%s/health", port)
	log.Printf("📱 Push notifications: simulation mode", port)

	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Erreur lors du démarrage du serveur:", err)
	}
}

// Handlers notifications
func handleSendNotification(c *fiber.Ctx) error {
	var req SendNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	// Validation
	if len(req.UserIDs) == 0 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Au moins un utilisateur requis",
		})
	}

	if req.Title == "" || req.Message == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Titre et message requis",
		})
	}

	var createdNotifications []Notification

	// Créer une notification pour chaque utilisateur
	for _, userID := range req.UserIDs {
		notification := Notification{
			ID:        generateID("notif"),
			UserID:    userID,
			Type:      req.Type,
			Category:  req.Category,
			Title:     req.Title,
			Message:   req.Message,
			Data:      req.Data,
			Status:    "sent", // Simulé comme envoyé
			Priority:  req.Priority,
			CreatedAt: time.Now().Format(time.RFC3339),
			SentAt:    time.Now().Format(time.RFC3339),
		}

		notifications = append(notifications, notification)
		createdNotifications = append(createdNotifications, notification)
	}

	return c.Status(201).JSON(fiber.Map{
		"message":       "Notifications envoyées (simulation)",
		"notifications": createdNotifications,
		"sent":          len(createdNotifications),
	})
}

func handleBulkNotification(c *fiber.Ctx) error {
	var req BulkNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	// Trouver le template
	var template *NotificationTemplate
	for _, t := range templates {
		if t.ID == req.TemplateID {
			template = &t
			break
		}
	}

	if template == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Template non trouvé",
		})
	}

	// Remplacer les variables dans le template
	title := replaceVariables(template.Title, req.Variables)
	body := replaceVariables(template.Body, req.Variables)

	var createdNotifications []Notification

	for _, userID := range req.UserIDs {
		notification := Notification{
			ID:        generateID("notif"),
			UserID:    userID,
			Type:      template.Type,
			Category:  template.Category,
			Title:     title,
			Message:   body,
			Status:    "sent",
			Priority:  req.Priority,
			CreatedAt: time.Now().Format(time.RFC3339),
			SentAt:    time.Now().Format(time.RFC3339),
		}

		notifications = append(notifications, notification)
		createdNotifications = append(createdNotifications, notification)
	}

	return c.Status(201).JSON(fiber.Map{
		"message":       "Notifications bulk envoyées (simulation)",
		"template":      template.Name,
		"notifications": createdNotifications,
		"sent":          len(createdNotifications),
	})
}

func handleGetNotifications(c *fiber.Ctx) error {
	userID := c.Query("userId")
	category := c.Query("category")
	status := c.Query("status")

	var filteredNotifications []Notification

	for _, notification := range notifications {
		if userID != "" && notification.UserID != userID {
			continue
		}
		if category != "" && notification.Category != category {
			continue
		}
		if status != "" && notification.Status != status {
			continue
		}
		filteredNotifications = append(filteredNotifications, notification)
	}

	return c.JSON(fiber.Map{
		"notifications": filteredNotifications,
		"total":         len(filteredNotifications),
	})
}

func handleGetNotification(c *fiber.Ctx) error {
	id := c.Params("id")

	for _, notification := range notifications {
		if notification.ID == id {
			return c.JSON(notification)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Notification non trouvée",
	})
}

func handleMarkAsRead(c *fiber.Ctx) error {
	id := c.Params("id")

	for i, notification := range notifications {
		if notification.ID == id {
			notifications[i].Status = "read"
			notifications[i].ReadAt = time.Now().Format(time.RFC3339)

			return c.JSON(fiber.Map{
				"message":      "Notification marquée comme lue",
				"notification": notifications[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Notification non trouvée",
	})
}

func handleDeleteNotification(c *fiber.Ctx) error {
	id := c.Params("id")

	for i, notification := range notifications {
		if notification.ID == id {
			notifications = append(notifications[:i], notifications[i+1:]...)
			return c.JSON(fiber.Map{
				"message": "Notification supprimée",
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Notification non trouvée",
	})
}

// Handlers utilisateur
func handleGetUserNotifications(c *fiber.Ctx) error {
	userID := c.Params("userId")
	var userNotifications []Notification

	for _, notification := range notifications {
		if notification.UserID == userID {
			userNotifications = append(userNotifications, notification)
		}
	}

	return c.JSON(fiber.Map{
		"notifications": userNotifications,
		"total":         len(userNotifications),
	})
}

func handleGetUnreadNotifications(c *fiber.Ctx) error {
	userID := c.Params("userId")
	var unreadNotifications []Notification

	for _, notification := range notifications {
		if notification.UserID == userID && notification.Status != "read" {
			unreadNotifications = append(unreadNotifications, notification)
		}
	}

	return c.JSON(fiber.Map{
		"notifications": unreadNotifications,
		"unread":        len(unreadNotifications),
	})
}

func handleMarkAllAsRead(c *fiber.Ctx) error {
	userID := c.Params("userId")
	updated := 0

	for i, notification := range notifications {
		if notification.UserID == userID && notification.Status != "read" {
			notifications[i].Status = "read"
			notifications[i].ReadAt = time.Now().Format(time.RFC3339)
			updated++
		}
	}

	return c.JSON(fiber.Map{
		"message": "Toutes les notifications marquées comme lues",
		"updated": updated,
	})
}

func handleGetUserPreferences(c *fiber.Ctx) error {
	userID := c.Params("userId")

	for _, pref := range preferences {
		if pref.UserID == userID {
			return c.JSON(pref)
		}
	}

	// Créer des préférences par défaut
	defaultPref := NotificationPreference{
		UserID: userID,
		Categories: map[string]bool{
			"subscription": true,
			"payment":      true,
			"content":      true,
			"message":      true,
			"system":       true,
		},
		Types: map[string]bool{
			"push":   true,
			"email":  true,
			"sms":    false,
			"in_app": true,
		},
		QuietHours: map[string]string{
			"start": "22:00",
			"end":   "08:00",
		},
		UpdatedAt: time.Now().Format(time.RFC3339),
	}

	preferences = append(preferences, defaultPref)
	return c.JSON(defaultPref)
}

func handleUpdateUserPreferences(c *fiber.Ctx) error {
	userID := c.Params("userId")
	var updatedPref NotificationPreference

	if err := c.BodyParser(&updatedPref); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	for i, pref := range preferences {
		if pref.UserID == userID {
			preferences[i] = updatedPref
			preferences[i].UserID = userID
			preferences[i].UpdatedAt = time.Now().Format(time.RFC3339)

			return c.JSON(fiber.Map{
				"message":     "Préférences mises à jour",
				"preferences": preferences[i],
			})
		}
	}

	// Créer nouvelles préférences
	updatedPref.UserID = userID
	updatedPref.UpdatedAt = time.Now().Format(time.RFC3339)
	preferences = append(preferences, updatedPref)

	return c.JSON(fiber.Map{
		"message":     "Préférences créées",
		"preferences": updatedPref,
	})
}

// Handlers templates
func handleGetTemplates(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"templates": templates,
		"total":     len(templates),
	})
}

func handleCreateTemplate(c *fiber.Ctx) error {
	var template NotificationTemplate
	if err := c.BodyParser(&template); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	template.ID = generateID("tpl")
	templates = append(templates, template)

	return c.Status(201).JSON(fiber.Map{
		"message":  "Template créé",
		"template": template,
	})
}

func handleGetTemplate(c *fiber.Ctx) error {
	id := c.Params("id")

	for _, template := range templates {
		if template.ID == id {
			return c.JSON(template)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Template non trouvé",
	})
}

func handleUpdateTemplate(c *fiber.Ctx) error {
	id := c.Params("id")
	var updatedTemplate NotificationTemplate

	if err := c.BodyParser(&updatedTemplate); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	for i, template := range templates {
		if template.ID == id {
			templates[i] = updatedTemplate
			templates[i].ID = id

			return c.JSON(fiber.Map{
				"message":  "Template mis à jour",
				"template": templates[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Template non trouvé",
	})
}

func handleDeleteTemplate(c *fiber.Ctx) error {
	id := c.Params("id")

	for i, template := range templates {
		if template.ID == id {
			templates = append(templates[:i], templates[i+1:]...)
			return c.JSON(fiber.Map{
				"message": "Template supprimé",
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Template non trouvé",
	})
}

// Handlers push
func handleRegisterPushToken(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "Token push enregistré (simulation)",
		"status":  "registered",
	})
}

func handleUnregisterPushToken(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "Token push supprimé",
		"status":  "unregistered",
	})
}

func handleTestPushNotification(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "Notification push test envoyée (simulation)",
		"status":  "sent",
	})
}

// Handlers statistiques
func handleGetNotificationStats(c *fiber.Ctx) error {
	stats := map[string]int{
		"total":     len(notifications),
		"sent":      0,
		"delivered": 0,
		"read":      0,
		"failed":    0,
	}

	for _, notification := range notifications {
		stats[notification.Status]++
	}

	return c.JSON(fiber.Map{
		"stats": stats,
	})
}

func handleGetDeliveryStats(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"delivery": fiber.Map{
			"push":  fiber.Map{"sent": 150, "delivered": 145, "failed": 5},
			"email": fiber.Map{"sent": 89, "delivered": 87, "failed": 2},
			"sms":   fiber.Map{"sent": 23, "delivered": 23, "failed": 0},
		},
	})
}

func handleGetEngagementStats(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"engagement": fiber.Map{
			"openRate":  "68.5%",
			"clickRate": "12.3%",
			"readRate":  "45.2%",
		},
	})
}

// Utilitaires
func generateID(prefix string) string {
	return prefix + "_" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

func replaceVariables(text string, variables map[string]interface{}) string {
	// Simulation simple de remplacement de variables
	// Dans une vraie implémentation, utiliser un moteur de template
	return text
}

func initDefaultTemplates() {
	templates = []NotificationTemplate{
		{
			ID:       "welcome",
			Name:     "Bienvenue",
			Category: "system",
			Type:     "email",
			Title:    "Bienvenue sur WanoFans !",
			Body:     "Merci de rejoindre notre communauté {{username}}",
			Variables: []string{"username"},
		},
		{
			ID:       "new_subscriber",
			Name:     "Nouvel abonné",
			Category: "subscription",
			Type:     "push",
			Title:    "Nouvel abonné !",
			Body:     "{{fanName}} vient de s'abonner à votre contenu",
			Variables: []string{"fanName"},
		},
		{
			ID:       "payment_received",
			Name:     "Paiement reçu",
			Category: "payment",
			Type:     "push",
			Title:    "Paiement reçu",
			Body:     "Vous avez reçu {{amount}} {{currency}}",
			Variables: []string{"amount", "currency"},
		},
	}
}
