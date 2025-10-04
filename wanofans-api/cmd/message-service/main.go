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
type Message struct {
	ID           string                 `json:"id"`
	ConversationID string               `json:"conversationId"`
	SenderID     string                 `json:"senderId"`
	ReceiverID   string                 `json:"receiverId"`
	Type         string                 `json:"type"` // text, image, video, audio, tip
	Content      string                 `json:"content"`
	MediaURL     string                 `json:"mediaUrl,omitempty"`
	TipAmount    float64                `json:"tipAmount,omitempty"`
	Status       string                 `json:"status"` // sent, delivered, read
	CreatedAt    string                 `json:"createdAt"`
	UpdatedAt    string                 `json:"updatedAt"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

type Conversation struct {
	ID            string    `json:"id"`
	Participants  []string  `json:"participants"` // [creatorId, fanId]
	LastMessage   *Message  `json:"lastMessage,omitempty"`
	UnreadCount   map[string]int `json:"unreadCount"` // userId -> count
	Status        string    `json:"status"` // active, archived, blocked
	CreatedAt     string    `json:"createdAt"`
	UpdatedAt     string    `json:"updatedAt"`
}

type MessageRequest struct {
	ReceiverID string                 `json:"receiverId"`
	Type       string                 `json:"type"`
	Content    string                 `json:"content"`
	MediaURL   string                 `json:"mediaUrl,omitempty"`
	TipAmount  float64                `json:"tipAmount,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

type ConversationSummary struct {
	ID               string  `json:"id"`
	ParticipantInfo  map[string]interface{} `json:"participantInfo"`
	LastMessage      *Message `json:"lastMessage"`
	UnreadCount      int     `json:"unreadCount"`
	Status           string  `json:"status"`
	UpdatedAt        string  `json:"updatedAt"`
}

// Base de données temporaire en mémoire
var messages []Message
var conversations []Conversation

func main() {
	// Charger les variables d'environnement
	if err := godotenv.Load(); err != nil {
		log.Println("Aucun fichier .env trouvé")
	}

	// Configuration du port
	port := os.Getenv("MESSAGE_SERVICE_PORT")
	if port == "" {
		port = "8085"
	}

	// Initialiser Fiber
	app := fiber.New(fiber.Config{
		AppName: "WanoFans Message Service v1.0.0",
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
			"service": "WanoFans Message Service",
			"version": "1.0.0",
			"status":  "running",
			"features": []string{
				"text_messaging",
				"media_sharing",
				"tip_messages",
				"conversation_management",
				"real_time_status",
			},
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
			"stats": fiber.Map{
				"totalMessages":      len(messages),
				"totalConversations": len(conversations),
				"activeConversations": getActiveConversationsCount(),
			},
		})
	})

	// Routes API v1
	v1 := app.Group("/api/v1")

	// Routes messages
	messages := v1.Group("/messages")
	messages.Post("/send", handleSendMessage)
	messages.Get("/:id", handleGetMessage)
	messages.Put("/:id/read", handleMarkMessageAsRead)
	messages.Delete("/:id", handleDeleteMessage)

	// Routes conversations
	conversations := v1.Group("/conversations")
	conversations.Get("/", handleGetConversations)
	conversations.Get("/:id", handleGetConversation)
	conversations.Get("/:id/messages", handleGetConversationMessages)
	conversations.Put("/:id/archive", handleArchiveConversation)
	conversations.Put("/:id/block", handleBlockConversation)
	conversations.Put("/:id/unblock", handleUnblockConversation)
	conversations.Delete("/:id", handleDeleteConversation)

	// Routes utilisateur
	user := v1.Group("/user/:userId")
	user.Get("/conversations", handleGetUserConversations)
	user.Get("/messages/unread", handleGetUnreadMessages)
	user.Put("/messages/read-all", handleMarkAllMessagesAsRead)

	// Routes créateur
	creator := v1.Group("/creator/:creatorId")
	creator.Get("/conversations", handleGetCreatorConversations)
	creator.Get("/fans/active", handleGetActiveFans)
	creator.Get("/revenue/tips", handleGetTipRevenue)

	// Routes recherche
	search := v1.Group("/search")
	search.Get("/conversations", handleSearchConversations)
	search.Get("/messages", handleSearchMessages)

	// Routes statistiques
	stats := v1.Group("/stats")
	stats.Get("/overview", handleGetMessageStats)
	stats.Get("/engagement", handleGetEngagementStats)

	log.Printf("🚀 WanoFans Message Service démarré sur le port %s", port)
	log.Printf("📍 Health check: http://localhost:%s/health", port)
	log.Printf("💬 Messagerie simple pour MVP - WebSocket en phase 2", port)

	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Erreur lors du démarrage du serveur:", err)
	}
}

// Handlers messages
func handleSendMessage(c *fiber.Ctx) error {
	var req MessageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	senderID := c.Get("X-User-ID", "user_123")

	// Validation
	if req.ReceiverID == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "ID du destinataire requis",
		})
	}

	if req.Type == "" {
		req.Type = "text"
	}

	if req.Type == "text" && req.Content == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Contenu du message requis",
		})
	}

	// Trouver ou créer la conversation
	conversationID := findOrCreateConversation(senderID, req.ReceiverID)

	// Créer le message
	newMessage := Message{
		ID:             generateID("msg"),
		ConversationID: conversationID,
		SenderID:       senderID,
		ReceiverID:     req.ReceiverID,
		Type:           req.Type,
		Content:        req.Content,
		MediaURL:       req.MediaURL,
		TipAmount:      req.TipAmount,
		Status:         "sent",
		CreatedAt:      time.Now().Format(time.RFC3339),
		UpdatedAt:      time.Now().Format(time.RFC3339),
		Metadata:       req.Metadata,
	}

	messages = append(messages, newMessage)

	// Mettre à jour la conversation
	updateConversationLastMessage(conversationID, &newMessage)
	incrementUnreadCount(conversationID, req.ReceiverID)

	return c.Status(201).JSON(fiber.Map{
		"message":        "Message envoyé",
		"data":           newMessage,
		"conversationId": conversationID,
	})
}

func handleGetMessage(c *fiber.Ctx) error {
	id := c.Params("id")

	for _, message := range messages {
		if message.ID == id {
			return c.JSON(message)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Message non trouvé",
	})
}

func handleMarkMessageAsRead(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Get("X-User-ID", "user_123")

	for i, message := range messages {
		if message.ID == id && message.ReceiverID == userID {
			messages[i].Status = "read"
			messages[i].UpdatedAt = time.Now().Format(time.RFC3339)

			// Décrémenter le compteur non lu
			decrementUnreadCount(message.ConversationID, userID)

			return c.JSON(fiber.Map{
				"message": "Message marqué comme lu",
				"data":    messages[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Message non trouvé ou non autorisé",
	})
}

func handleDeleteMessage(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Get("X-User-ID", "user_123")

	for i, message := range messages {
		if message.ID == id && message.SenderID == userID {
			messages = append(messages[:i], messages[i+1:]...)
			return c.JSON(fiber.Map{
				"message": "Message supprimé",
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Message non trouvé ou non autorisé",
	})
}

// Handlers conversations
func handleGetConversations(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID", "user_123")
	var userConversations []Conversation

	for _, conversation := range conversations {
		if contains(conversation.Participants, userID) {
			userConversations = append(userConversations, conversation)
		}
	}

	return c.JSON(fiber.Map{
		"conversations": userConversations,
		"total":         len(userConversations),
	})
}

func handleGetConversation(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Get("X-User-ID", "user_123")

	for _, conversation := range conversations {
		if conversation.ID == id && contains(conversation.Participants, userID) {
			return c.JSON(conversation)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Conversation non trouvée",
	})
}

func handleGetConversationMessages(c *fiber.Ctx) error {
	conversationID := c.Params("id")
	userID := c.Get("X-User-ID", "user_123")

	// Vérifier l'accès à la conversation
	hasAccess := false
	for _, conversation := range conversations {
		if conversation.ID == conversationID && contains(conversation.Participants, userID) {
			hasAccess = true
			break
		}
	}

	if !hasAccess {
		return c.Status(403).JSON(fiber.Map{
			"error": "Accès non autorisé à cette conversation",
		})
	}

	var conversationMessages []Message
	for _, message := range messages {
		if message.ConversationID == conversationID {
			conversationMessages = append(conversationMessages, message)
		}
	}

	return c.JSON(fiber.Map{
		"messages": conversationMessages,
		"total":    len(conversationMessages),
	})
}

func handleArchiveConversation(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Get("X-User-ID", "user_123")

	for i, conversation := range conversations {
		if conversation.ID == id && contains(conversation.Participants, userID) {
			conversations[i].Status = "archived"
			conversations[i].UpdatedAt = time.Now().Format(time.RFC3339)

			return c.JSON(fiber.Map{
				"message":      "Conversation archivée",
				"conversation": conversations[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Conversation non trouvée",
	})
}

func handleBlockConversation(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Get("X-User-ID", "user_123")

	for i, conversation := range conversations {
		if conversation.ID == id && contains(conversation.Participants, userID) {
			conversations[i].Status = "blocked"
			conversations[i].UpdatedAt = time.Now().Format(time.RFC3339)

			return c.JSON(fiber.Map{
				"message":      "Conversation bloquée",
				"conversation": conversations[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Conversation non trouvée",
	})
}

func handleUnblockConversation(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Get("X-User-ID", "user_123")

	for i, conversation := range conversations {
		if conversation.ID == id && contains(conversation.Participants, userID) {
			conversations[i].Status = "active"
			conversations[i].UpdatedAt = time.Now().Format(time.RFC3339)

			return c.JSON(fiber.Map{
				"message":      "Conversation débloquée",
				"conversation": conversations[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Conversation non trouvée",
	})
}

func handleDeleteConversation(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Get("X-User-ID", "user_123")

	for i, conversation := range conversations {
		if conversation.ID == id && contains(conversation.Participants, userID) {
			// Supprimer tous les messages de la conversation
			var remainingMessages []Message
			for _, message := range messages {
				if message.ConversationID != id {
					remainingMessages = append(remainingMessages, message)
				}
			}
			messages = remainingMessages

			// Supprimer la conversation
			conversations = append(conversations[:i], conversations[i+1:]...)

			return c.JSON(fiber.Map{
				"message": "Conversation supprimée",
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Conversation non trouvée",
	})
}

// Handlers utilisateur
func handleGetUserConversations(c *fiber.Ctx) error {
	userID := c.Params("userId")
	var userConversations []ConversationSummary

	for _, conversation := range conversations {
		if contains(conversation.Participants, userID) {
			summary := ConversationSummary{
				ID:          conversation.ID,
				LastMessage: conversation.LastMessage,
				Status:      conversation.Status,
				UpdatedAt:   conversation.UpdatedAt,
			}

			if conversation.UnreadCount != nil {
				summary.UnreadCount = conversation.UnreadCount[userID]
			}

			userConversations = append(userConversations, summary)
		}
	}

	return c.JSON(fiber.Map{
		"conversations": userConversations,
		"total":         len(userConversations),
	})
}

func handleGetUnreadMessages(c *fiber.Ctx) error {
	userID := c.Params("userId")
	var unreadMessages []Message

	for _, message := range messages {
		if message.ReceiverID == userID && message.Status != "read" {
			unreadMessages = append(unreadMessages, message)
		}
	}

	return c.JSON(fiber.Map{
		"messages": unreadMessages,
		"unread":   len(unreadMessages),
	})
}

func handleMarkAllMessagesAsRead(c *fiber.Ctx) error {
	userID := c.Params("userId")
	updated := 0

	for i, message := range messages {
		if message.ReceiverID == userID && message.Status != "read" {
			messages[i].Status = "read"
			messages[i].UpdatedAt = time.Now().Format(time.RFC3339)
			updated++
		}
	}

	// Réinitialiser tous les compteurs non lus pour cet utilisateur
	for i := range conversations {
		if conversations[i].UnreadCount != nil {
			conversations[i].UnreadCount[userID] = 0
		}
	}

	return c.JSON(fiber.Map{
		"message": "Tous les messages marqués comme lus",
		"updated": updated,
	})
}

// Handlers créateur
func handleGetCreatorConversations(c *fiber.Ctx) error {
	creatorID := c.Params("creatorId")
	var creatorConversations []Conversation

	for _, conversation := range conversations {
		if contains(conversation.Participants, creatorID) {
			creatorConversations = append(creatorConversations, conversation)
		}
	}

	return c.JSON(fiber.Map{
		"conversations": creatorConversations,
		"total":         len(creatorConversations),
	})
}

func handleGetActiveFans(c *fiber.Ctx) error {
	creatorID := c.Params("creatorId")
	activeFans := make(map[string]bool)

	// Compter les fans actifs (qui ont envoyé des messages récemment)
	for _, message := range messages {
		if message.ReceiverID == creatorID {
			activeFans[message.SenderID] = true
		}
	}

	return c.JSON(fiber.Map{
		"activeFans": len(activeFans),
		"fanIds":     getKeys(activeFans),
	})
}

func handleGetTipRevenue(c *fiber.Ctx) error {
	creatorID := c.Params("creatorId")
	totalTips := 0.0
	tipCount := 0

	for _, message := range messages {
		if message.ReceiverID == creatorID && message.Type == "tip" && message.TipAmount > 0 {
			totalTips += message.TipAmount
			tipCount++
		}
	}

	return c.JSON(fiber.Map{
		"totalTips": totalTips,
		"tipCount":  tipCount,
		"currency":  "XOF",
	})
}

// Handlers recherche
func handleSearchConversations(c *fiber.Ctx) error {
	query := c.Query("q")
	userID := c.Get("X-User-ID", "user_123")

	// Recherche simple par contenu du dernier message
	var results []Conversation
	for _, conversation := range conversations {
		if contains(conversation.Participants, userID) &&
			conversation.LastMessage != nil &&
			contains([]string{conversation.LastMessage.Content}, query) {
			results = append(results, conversation)
		}
	}

	return c.JSON(fiber.Map{
		"conversations": results,
		"total":         len(results),
		"query":         query,
	})
}

func handleSearchMessages(c *fiber.Ctx) error {
	query := c.Query("q")
	userID := c.Get("X-User-ID", "user_123")

	var results []Message
	for _, message := range messages {
		if (message.SenderID == userID || message.ReceiverID == userID) &&
			contains([]string{message.Content}, query) {
			results = append(results, message)
		}
	}

	return c.JSON(fiber.Map{
		"messages": results,
		"total":    len(results),
		"query":    query,
	})
}

// Handlers statistiques
func handleGetMessageStats(c *fiber.Ctx) error {
	stats := map[string]int{
		"totalMessages":      len(messages),
		"totalConversations": len(conversations),
		"textMessages":       0,
		"mediaMessages":      0,
		"tipMessages":        0,
	}

	for _, message := range messages {
		switch message.Type {
		case "text":
			stats["textMessages"]++
		case "image", "video", "audio":
			stats["mediaMessages"]++
		case "tip":
			stats["tipMessages"]++
		}
	}

	return c.JSON(fiber.Map{
		"stats": stats,
	})
}

func handleGetEngagementStats(c *fiber.Ctx) error {
	totalMessages := len(messages)
	readMessages := 0

	for _, message := range messages {
		if message.Status == "read" {
			readMessages++
		}
	}

	readRate := 0.0
	if totalMessages > 0 {
		readRate = float64(readMessages) / float64(totalMessages) * 100
	}

	return c.JSON(fiber.Map{
		"engagement": fiber.Map{
			"readRate":      readRate,
			"totalMessages": totalMessages,
			"readMessages":  readMessages,
		},
	})
}

// Utilitaires
func generateID(prefix string) string {
	return prefix + "_" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

func findOrCreateConversation(userID1, userID2 string) string {
	// Chercher une conversation existante
	for _, conversation := range conversations {
		if contains(conversation.Participants, userID1) && contains(conversation.Participants, userID2) {
			return conversation.ID
		}
	}

	// Créer une nouvelle conversation
	newConversation := Conversation{
		ID:           generateID("conv"),
		Participants: []string{userID1, userID2},
		UnreadCount:  make(map[string]int),
		Status:       "active",
		CreatedAt:    time.Now().Format(time.RFC3339),
		UpdatedAt:    time.Now().Format(time.RFC3339),
	}

	conversations = append(conversations, newConversation)
	return newConversation.ID
}

func updateConversationLastMessage(conversationID string, message *Message) {
	for i, conversation := range conversations {
		if conversation.ID == conversationID {
			conversations[i].LastMessage = message
			conversations[i].UpdatedAt = time.Now().Format(time.RFC3339)
			break
		}
	}
}

func incrementUnreadCount(conversationID, userID string) {
	for i, conversation := range conversations {
		if conversation.ID == conversationID {
			if conversations[i].UnreadCount == nil {
				conversations[i].UnreadCount = make(map[string]int)
			}
			conversations[i].UnreadCount[userID]++
			break
		}
	}
}

func decrementUnreadCount(conversationID, userID string) {
	for i, conversation := range conversations {
		if conversation.ID == conversationID {
			if conversations[i].UnreadCount != nil && conversations[i].UnreadCount[userID] > 0 {
				conversations[i].UnreadCount[userID]--
			}
			break
		}
	}
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func getActiveConversationsCount() int {
	count := 0
	for _, conversation := range conversations {
		if conversation.Status == "active" {
			count++
		}
	}
	return count
}

func getKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
