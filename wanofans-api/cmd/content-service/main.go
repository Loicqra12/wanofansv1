package main

import (
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

// Structures de données temporaires
type Post struct {
	ID           string   `json:"id"`
	CreatorID    string   `json:"creatorId"`
	Title        string   `json:"title,omitempty"`
	Content      string   `json:"content"`
	MediaUrls    []string `json:"mediaUrls"`
	MediaTypes   []string `json:"mediaTypes"`
	IsLocked     bool     `json:"isLocked"`
	Price        float64  `json:"price,omitempty"`
	Currency     string   `json:"currency,omitempty"`
	LikesCount   int      `json:"likesCount"`
	CommentsCount int     `json:"commentsCount"`
	CreatedAt    string   `json:"createdAt"`
	UpdatedAt    string   `json:"updatedAt"`
}

type Media struct {
	ID          string `json:"id"`
	OwnerID     string `json:"ownerId"`
	Filename    string `json:"filename"`
	OriginalName string `json:"originalName"`
	MimeType    string `json:"mimeType"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
	ThumbnailURL string `json:"thumbnailUrl,omitempty"`
	Status      string `json:"status"` // uploading, processing, ready, failed
	CreatedAt   string `json:"createdAt"`
}

type CreatePostRequest struct {
	Title     string   `json:"title,omitempty"`
	Content   string   `json:"content"`
	MediaIds  []string `json:"mediaIds"`
	IsLocked  bool     `json:"isLocked"`
	Price     float64  `json:"price,omitempty"`
	Currency  string   `json:"currency,omitempty"`
}

type UploadResponse struct {
	MediaID   string `json:"mediaId"`
	UploadURL string `json:"uploadUrl"`
	Message   string `json:"message"`
}

// Base de données temporaire en mémoire
var posts []Post
var medias []Media

func main() {
	// Charger les variables d'environnement
	if err := godotenv.Load(); err != nil {
		log.Println("Aucun fichier .env trouvé")
	}

	// Configuration du port
	port := os.Getenv("CONTENT_SERVICE_PORT")
	if port == "" {
		port = "8083"
	}

	// Initialiser Fiber
	app := fiber.New(fiber.Config{
		AppName: "WanoFans Content Service v1.0.0",
		BodyLimit: 100 * 1024 * 1024, // 100MB pour les uploads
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
			"service": "WanoFans Content Service",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
			"storage": fiber.Map{
				"s3":     "not_connected", // À implémenter
				"wasabi": "not_connected", // À implémenter
			},
			"processing": fiber.Map{
				"ffmpeg": "not_installed", // À implémenter
			},
		})
	})

	// Routes API v1
	v1 := app.Group("/api/v1")

	// Routes posts
	posts := v1.Group("/posts")
	posts.Get("/", handleGetPosts)
	posts.Post("/", handleCreatePost)
	posts.Get("/:id", handleGetPost)
	posts.Put("/:id", handleUpdatePost)
	posts.Delete("/:id", handleDeletePost)
	posts.Post("/:id/like", handleLikePost)
	posts.Delete("/:id/like", handleUnlikePost)

	// Routes par créateur
	creators := v1.Group("/creators")
	creators.Get("/:id/posts", handleGetCreatorPosts)
	creators.Get("/:id/media", handleGetCreatorMedia)
	creators.Get("/:id/stats", handleGetCreatorContentStats)

	// Routes upload médias
	media := v1.Group("/media")
	media.Post("/upload", handleUploadMedia)
	media.Get("/:id", handleGetMedia)
	media.Delete("/:id", handleDeleteMedia)
	media.Post("/:id/process", handleProcessMedia)

	// Routes feed
	feed := v1.Group("/feed")
	feed.Get("/public", handleGetPublicFeed)
	feed.Get("/subscriptions/:userId", handleGetSubscriptionFeed)
	feed.Get("/trending", handleGetTrendingContent)

	// Routes recherche
	search := v1.Group("/search")
	search.Get("/posts", handleSearchPosts)
	search.Get("/creators", handleSearchCreators)

	log.Printf("🚀 WanoFans Content Service démarré sur le port %s", port)
	log.Printf("📍 Health check: http://localhost:%s/health", port)
	log.Printf("📍 Upload endpoint: http://localhost:%s/api/v1/media/upload", port)

	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Erreur lors du démarrage du serveur:", err)
	}
}

// Handlers posts
func handleGetPosts(c *fiber.Ctx) error {
	// Pagination
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	
	start := (page - 1) * limit
	end := start + limit
	
	if start > len(posts) {
		start = len(posts)
	}
	if end > len(posts) {
		end = len(posts)
	}

	paginatedPosts := posts[start:end]

	return c.JSON(fiber.Map{
		"posts": paginatedPosts,
		"pagination": fiber.Map{
			"currentPage": page,
			"totalPages":  (len(posts) + limit - 1) / limit,
			"totalItems":  len(posts),
			"itemsPerPage": limit,
		},
	})
}

func handleCreatePost(c *fiber.Ctx) error {
	var req CreatePostRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Données invalides",
		})
	}

	// Validation
	if req.Content == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Le contenu est requis",
		})
	}

	// Créer un nouveau post
	newPost := Post{
		ID:           generateID("post"),
		CreatorID:    c.Get("X-User-ID", "creator_123"), // À récupérer du JWT
		Title:        req.Title,
		Content:      req.Content,
		MediaUrls:    []string{}, // À mapper depuis MediaIds
		MediaTypes:   []string{},
		IsLocked:     req.IsLocked,
		Price:        req.Price,
		Currency:     req.Currency,
		LikesCount:   0,
		CommentsCount: 0,
		CreatedAt:    "2024-01-01T00:00:00Z",
		UpdatedAt:    "2024-01-01T00:00:00Z",
	}

	posts = append(posts, newPost)

	return c.Status(201).JSON(fiber.Map{
		"message": "Post créé avec succès",
		"post":    newPost,
	})
}

func handleGetPost(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for _, post := range posts {
		if post.ID == id {
			return c.JSON(post)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Post non trouvé",
	})
}

func handleUpdatePost(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Mise à jour post en développement",
	})
}

func handleDeletePost(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Suppression post en développement",
	})
}

func handleLikePost(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for i, post := range posts {
		if post.ID == id {
			posts[i].LikesCount++
			return c.JSON(fiber.Map{
				"message": "Post liké",
				"likes":   posts[i].LikesCount,
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Post non trouvé",
	})
}

func handleUnlikePost(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for i, post := range posts {
		if post.ID == id && posts[i].LikesCount > 0 {
			posts[i].LikesCount--
			return c.JSON(fiber.Map{
				"message": "Like retiré",
				"likes":   posts[i].LikesCount,
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Post non trouvé",
	})
}

// Handlers créateurs
func handleGetCreatorPosts(c *fiber.Ctx) error {
	creatorId := c.Params("id")
	var creatorPosts []Post
	
	for _, post := range posts {
		if post.CreatorID == creatorId {
			creatorPosts = append(creatorPosts, post)
		}
	}

	return c.JSON(fiber.Map{
		"posts": creatorPosts,
		"total": len(creatorPosts),
	})
}

func handleGetCreatorMedia(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Médias créateur en développement",
	})
}

func handleGetCreatorContentStats(c *fiber.Ctx) error {
	creatorId := c.Params("id")
	
	totalPosts := 0
	totalLikes := 0
	totalComments := 0
	
	for _, post := range posts {
		if post.CreatorID == creatorId {
			totalPosts++
			totalLikes += post.LikesCount
			totalComments += post.CommentsCount
		}
	}

	return c.JSON(fiber.Map{
		"stats": fiber.Map{
			"totalPosts":    totalPosts,
			"totalLikes":    totalLikes,
			"totalComments": totalComments,
			"engagement":    float64(totalLikes+totalComments) / float64(totalPosts),
		},
	})
}

// Handlers upload
func handleUploadMedia(c *fiber.Ctx) error {
	// Simulation d'upload
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Aucun fichier fourni",
		})
	}

	// Validation du fichier
	if file.Size > 100*1024*1024 { // 100MB
		return c.Status(413).JSON(fiber.Map{
			"error": "Fichier trop volumineux (max 100MB)",
		})
	}

	// Créer un média
	newMedia := Media{
		ID:           generateID("media"),
		OwnerID:      c.Get("X-User-ID", "user_123"),
		Filename:     generateID("file") + ".jpg",
		OriginalName: file.Filename,
		MimeType:     file.Header.Get("Content-Type"),
		Size:         file.Size,
		URL:          "https://cdn.wanofans.com/" + generateID("file") + ".jpg",
		ThumbnailURL: "https://cdn.wanofans.com/thumbs/" + generateID("file") + ".jpg",
		Status:       "ready",
		CreatedAt:    "2024-01-01T00:00:00Z",
	}

	medias = append(medias, newMedia)

	return c.Status(201).JSON(fiber.Map{
		"message": "Fichier uploadé avec succès",
		"media":   newMedia,
	})
}

func handleGetMedia(c *fiber.Ctx) error {
	id := c.Params("id")
	
	for _, media := range medias {
		if media.ID == id {
			return c.JSON(media)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "Média non trouvé",
	})
}

func handleDeleteMedia(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Suppression média en développement",
	})
}

func handleProcessMedia(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Traitement média en développement",
	})
}

// Handlers feed
func handleGetPublicFeed(c *fiber.Ctx) error {
	var publicPosts []Post
	
	for _, post := range posts {
		if !post.IsLocked {
			publicPosts = append(publicPosts, post)
		}
	}

	return c.JSON(fiber.Map{
		"posts": publicPosts,
		"total": len(publicPosts),
	})
}

func handleGetSubscriptionFeed(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Feed abonnements en développement",
	})
}

func handleGetTrendingContent(c *fiber.Ctx) error {
	// Simuler du contenu tendance (posts avec le plus de likes)
	trendingPosts := make([]Post, len(posts))
	copy(trendingPosts, posts)
	
	// Tri simple par likes (à améliorer)
	for i := 0; i < len(trendingPosts)-1; i++ {
		for j := i + 1; j < len(trendingPosts); j++ {
			if trendingPosts[i].LikesCount < trendingPosts[j].LikesCount {
				trendingPosts[i], trendingPosts[j] = trendingPosts[j], trendingPosts[i]
			}
		}
	}

	// Limiter à 10 posts
	if len(trendingPosts) > 10 {
		trendingPosts = trendingPosts[:10]
	}

	return c.JSON(fiber.Map{
		"posts": trendingPosts,
		"total": len(trendingPosts),
	})
}

// Handlers recherche
func handleSearchPosts(c *fiber.Ctx) error {
	query := c.Query("q")
	if query == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Paramètre de recherche requis",
		})
	}

	return c.Status(501).JSON(fiber.Map{
		"message": "Recherche posts en développement",
		"query":   query,
	})
}

func handleSearchCreators(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{
		"message": "Recherche créateurs en développement",
	})
}

// Utilitaires
func generateID(prefix string) string {
	return prefix + "_" + "12345"
}
