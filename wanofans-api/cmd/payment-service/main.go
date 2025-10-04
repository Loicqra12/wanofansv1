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

// Structures de données temporaires
type Transaction struct {
	ID            string  `json:"id"`
	UserID        string  `json:"userId"`
	Type          string  `json:"type"` // subscription, tip, ppv, withdrawal
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	Status        string  `json:"status"` // pending, completed, failed, cancelled
	PaymentMethod string  `json:"paymentMethod"`
	ProviderRef   string  `json:"providerRef,omitempty"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

type Subscription struct {
	ID        string  `json:"id"`
	FanID     string  `json:"fanId"`
	CreatorID string  `json:"creatorId"`
	Status    string  `json:"status"` // active, cancelled, expired
	StartDate string  `json:"startDate"`
	EndDate   string  `json:"endDate"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	AutoRenew bool    `json:"autoRenew"`
}

type Wallet struct {
	ID        string  `json:"id"`
	UserID    string  `json:"userId"`
	Balance   float64 `json:"balance"`
	Currency  string  `json:"currency"`
	UpdatedAt string  `json:"updatedAt"`
}

type PaymentRequest struct {
	Amount        float64                `json:"amount"`
	Currency      string                 `json:"currency"`
	PaymentMethod string                 `json:"paymentMethod"` // mobile_money, card, crypto
	Provider      string                 `json:"provider"`      // flutterwave, cinetpay
	Type          string                 `json:"type"`          // subscription, tip, ppv
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

type SubscriptionRequest struct {
	CreatorID string `json:"creatorId"`
	PlanType  string `json:"planType"` // monthly, yearly
}

type WithdrawalRequest struct {
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	PaymentMethod string  `json:"paymentMethod"`
	BankDetails   map[string]interface{} `json:"bankDetails,omitempty"`
}

// Base de données temporaire en mémoire
var transactions []Transaction
var subscriptions []Subscription
var wallets []Wallet

func main() {
	// Charger les variables d'environnement
	if err := godotenv.Load(); err != nil {
		log.Println("Aucun fichier .env trouvé")
	}

	// Configuration du port
	port := os.Getenv("PAYMENT_SERVICE_PORT")
	if port == "" {
		port = "8082"
	}

	// Initialiser Fiber
	app := fiber.New(fiber.Config{
		AppName: "WanoFans Payment Service v1.0.0",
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
			"service": "WanoFans Payment Service",
			"version": "1.0.0",
			"status":  "running",
			"mode":    "simulation", // Indique que c'est simulé
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
			"providers": fiber.Map{
				"flutterwave": "simulation_mode",
				"cinetpay":    "simulation_mode",
				"crypto":      "not_implemented",
			},
		})
	})

	// Routes API v1
	v1 := app.Group("/api/v1")

	// Routes paiements
	payments := v1.Group("/payments")
	payments.Post("/", handleCreatePayment)
	payments.Get("/:id", handleGetPayment)
	payments.Put("/:id/confirm", handleConfirmPayment)
	payments.Put("/:id/cancel", handleCancelPayment)
	payments.Get("/", handleGetPayments)

	// Routes abonnements
	subscriptions := v1.Group("/subscriptions")
	subscriptions.Post("/", handleCreateSubscription)
	subscriptions.Get("/:id", handleGetSubscription)
	subscriptions.Put("/:id/cancel", handleCancelSubscription)
	subscriptions.Get("/user/:userId", handleGetUserSubscriptions)
	subscriptions.Get("/creator/:creatorId", handleGetCreatorSubscriptions)

	// Routes portefeuilles
	wallets := v1.Group("/wallets")
	wallets.Get("/:userId", handleGetWallet)
	wallets.Post("/:userId/deposit", handleDeposit)
	wallets.Post("/:userId/withdraw", handleWithdraw)
	wallets.Get("/:userId/transactions", handleGetWalletTransactions)

	// Routes providers (simulation)
	providers := v1.Group("/providers")
	providers.Get("/rates", handleGetExchangeRates)
	providers.Get("/methods", handleGetPaymentMethods)
	providers.Post("/webhook", handleWebhook)

	// Routes statistiques
	stats := v1.Group("/stats")
	stats.Get("/revenue", handleGetRevenueStats)
	stats.Get("/transactions", handleGetTransactionStats)

	log.Printf("🚀 WanoFans Payment Service démarré sur le port %s", port)
	log.Printf("📍 Health check: http://localhost:%s/health", port)
	log.Printf("⚠️  Mode simulation - Aucune API de paiement réelle connectée", port)

	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Erreur lors du démarrage du serveur:", err)
	}
}

// Handlers paiements
func handleCreatePayment(c *fiber.Ctx) error {
	var req PaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	// Validation
	if req.Amount <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Montant invalide",
		})
	}

	if req.Currency == "" {
		req.Currency = "XOF" // Devise par défaut
	}

	// Créer une transaction simulée
	newTransaction := Transaction{
		ID:            generateID("txn"),
		UserID:        c.Get("X-User-ID", "user_123"),
		Type:          req.Type,
		Amount:        req.Amount,
		Currency:      req.Currency,
		Status:        "pending",
		PaymentMethod: req.PaymentMethod,
		ProviderRef:   generateID("ref"),
		CreatedAt:     time.Now().Format(time.RFC3339),
		UpdatedAt:     time.Now().Format(time.RFC3339),
		Metadata:      req.Metadata,
	}

	transactions = append(transactions, newTransaction)

	// Simuler une réponse de provider
	return c.Status(201).JSON(fiber.Map{
		"message":     "Paiement initié (simulation)",
		"transaction": newTransaction,
		"paymentUrl":  "https://simulation.wanofans.com/pay/" + newTransaction.ID,
		"qrCode":      "data:image/png;base64,simulation_qr_code",
	})
}

func handleGetPayment(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for _, transaction := range transactions {
		if transaction.ID == id {
			return c.JSON(transaction)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Transaction non trouvée",
	})
}

func handleConfirmPayment(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for i, transaction := range transactions {
		if transaction.ID == id {
			transactions[i].Status = "completed"
			transactions[i].UpdatedAt = time.Now().Format(time.RFC3339)
			
			return c.JSON(fiber.Map{
				"message":     "Paiement confirmé (simulation)",
				"transaction": transactions[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Transaction non trouvée",
	})
}

func handleCancelPayment(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for i, transaction := range transactions {
		if transaction.ID == id {
			transactions[i].Status = "cancelled"
			transactions[i].UpdatedAt = time.Now().Format(time.RFC3339)
			
			return c.JSON(fiber.Map{
				"message":     "Paiement annulé",
				"transaction": transactions[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Transaction non trouvée",
	})
}

func handleGetPayments(c *fiber.Ctx) error {
	userID := c.Query("userId")
	status := c.Query("status")
	
	var filteredTransactions []Transaction
	
	for _, transaction := range transactions {
		if userID != "" && transaction.UserID != userID {
			continue
		}
		if status != "" && transaction.Status != status {
			continue
		}
		filteredTransactions = append(filteredTransactions, transaction)
	}

	return c.JSON(fiber.Map{
		"transactions": filteredTransactions,
		"total":        len(filteredTransactions),
	})
}

// Handlers abonnements
func handleCreateSubscription(c *fiber.Ctx) error {
	var req SubscriptionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	// Créer un abonnement simulé
	newSubscription := Subscription{
		ID:        generateID("sub"),
		FanID:     c.Get("X-User-ID", "fan_123"),
		CreatorID: req.CreatorID,
		Status:    "active",
		StartDate: time.Now().Format(time.RFC3339),
		EndDate:   time.Now().AddDate(0, 1, 0).Format(time.RFC3339), // +1 mois
		Amount:    9.99, // Prix simulé
		Currency:  "XOF",
		AutoRenew: true,
	}

	subscriptions = append(subscriptions, newSubscription)

	return c.Status(201).JSON(fiber.Map{
		"message":      "Abonnement créé (simulation)",
		"subscription": newSubscription,
	})
}

func handleGetSubscription(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for _, subscription := range subscriptions {
		if subscription.ID == id {
			return c.JSON(subscription)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Abonnement non trouvé",
	})
}

func handleCancelSubscription(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for i, subscription := range subscriptions {
		if subscription.ID == id {
			subscriptions[i].Status = "cancelled"
			subscriptions[i].AutoRenew = false
			
			return c.JSON(fiber.Map{
				"message":      "Abonnement annulé",
				"subscription": subscriptions[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Abonnement non trouvé",
	})
}

func handleGetUserSubscriptions(c *fiber.Ctx) error {
	userID := c.Params("userId")
	var userSubscriptions []Subscription
	
	for _, subscription := range subscriptions {
		if subscription.FanID == userID {
			userSubscriptions = append(userSubscriptions, subscription)
		}
	}

	return c.JSON(fiber.Map{
		"subscriptions": userSubscriptions,
		"total":         len(userSubscriptions),
	})
}

func handleGetCreatorSubscriptions(c *fiber.Ctx) error {
	creatorID := c.Params("creatorId")
	var creatorSubscriptions []Subscription
	
	for _, subscription := range subscriptions {
		if subscription.CreatorID == creatorID {
			creatorSubscriptions = append(creatorSubscriptions, subscription)
		}
	}

	return c.JSON(fiber.Map{
		"subscriptions": creatorSubscriptions,
		"total":         len(creatorSubscriptions),
	})
}

// Handlers portefeuilles
func handleGetWallet(c *fiber.Ctx) error {
	userID := c.Params("userId")
	
	for _, wallet := range wallets {
		if wallet.UserID == userID {
			return c.JSON(wallet)
		}
	}

	// Créer un portefeuille par défaut
	newWallet := Wallet{
		ID:        generateID("wallet"),
		UserID:    userID,
		Balance:   0.0,
		Currency:  "XOF",
		UpdatedAt: time.Now().Format(time.RFC3339),
	}
	
	wallets = append(wallets, newWallet)
	
	return c.JSON(newWallet)
}

func handleDeposit(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Dépôt en développement",
	})
}

func handleWithdraw(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Retrait en développement",
	})
}

func handleGetWalletTransactions(c *fiber.Ctx) error {
	userID := c.Params("userId")
	var userTransactions []Transaction
	
	for _, transaction := range transactions {
		if transaction.UserID == userID {
			userTransactions = append(userTransactions, transaction)
		}
	}

	return c.JSON(fiber.Map{
		"transactions": userTransactions,
		"total":        len(userTransactions),
	})
}

// Handlers providers
func handleGetExchangeRates(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"rates": fiber.Map{
			"XOF_USD": 0.0016,
			"XAF_USD": 0.0016,
			"GHS_USD": 0.082,
			"NGN_USD": 0.0013,
			"USD_XOF": 625.0,
		},
		"lastUpdated": time.Now().Format(time.RFC3339),
	})
}

func handleGetPaymentMethods(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"methods": []fiber.Map{
			{
				"id":       "orange_money",
				"name":     "Orange Money",
				"type":     "mobile_money",
				"currency": "XOF",
				"enabled":  true,
			},
			{
				"id":       "moov_money",
				"name":     "Moov Money",
				"type":     "mobile_money",
				"currency": "XOF",
				"enabled":  true,
			},
			{
				"id":       "mtn_money",
				"name":     "MTN Mobile Money",
				"type":     "mobile_money",
				"currency": "XAF",
				"enabled":  true,
			},
			{
				"id":       "visa_card",
				"name":     "Carte Visa",
				"type":     "card",
				"currency": "multi",
				"enabled":  true,
			},
		},
	})
}

func handleWebhook(c *fiber.Ctx) error {
	// Simuler la réception d'un webhook
	return c.JSON(fiber.Map{
		"message": "Webhook reçu (simulation)",
		"status":  "processed",
	})
}

// Handlers statistiques
func handleGetRevenueStats(c *fiber.Ctx) error {
	totalRevenue := 0.0
	completedTransactions := 0
	
	for _, transaction := range transactions {
		if transaction.Status == "completed" {
			totalRevenue += transaction.Amount
			completedTransactions++
		}
	}

	return c.JSON(fiber.Map{
		"stats": fiber.Map{
			"totalRevenue":         totalRevenue,
			"completedTransactions": completedTransactions,
			"averageTransaction":   totalRevenue / float64(completedTransactions),
			"currency":            "XOF",
		},
	})
}

func handleGetTransactionStats(c *fiber.Ctx) error {
	stats := map[string]int{
		"pending":   0,
		"completed": 0,
		"failed":    0,
		"cancelled": 0,
	}
	
	for _, transaction := range transactions {
		stats[transaction.Status]++
	}

	return c.JSON(fiber.Map{
		"stats": stats,
		"total": len(transactions),
	})
}

// Utilitaires
func generateID(prefix string) string {
	return prefix + "_" + strconv.FormatInt(time.Now().UnixNano(), 36)
}
