package main

import (
	"fmt"
	"log"
	"time"

	"ecommerce-backend/internal/config"
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/handlers"
	"ecommerce-backend/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	// Inisialisasi Database & Seeder
	database.ConnectDB(cfg)

	r := gin.Default()

	r.Static("/uploads", "./uploads")
	// Konfigurasi CORS agar frontend Nuxt dapat mengakses API
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	r.Use(cors.New(corsConfig))

	// Inisialisasi Handler
	authHandler := handlers.NewAuthHandler(cfg)
	slideHandler := handlers.NewSlideHandler()
	categoryHandler := handlers.NewCategoryHandler()
	productHandler := handlers.NewProductHandler()
	cartHandler := handlers.NewCartHandler()
	wishlistHandler := handlers.NewWishlistHandler()
	transactionHandler := handlers.NewTransactionHandler()
	gameCartHandler := handlers.NewGameCartHandler()
	gameTransactionHandler := handlers.NewGameTransactionHandler()
	gameLibraryHandler := handlers.NewGameLibraryHandler()
	adminGameTransactionHandler := handlers.NewAdminGameTransactionHandler()
	adminHandler := handlers.NewAdminHandler()
	gameHandler := handlers.NewGameHandler()
	adminGameHandler := handlers.NewAdminGameHandler()
	adminGenreHandler := handlers.NewAdminGenreHandler()
	adminTagHandler := handlers.NewAdminTagHandler()
	adminGameMediaHandler := handlers.NewAdminGameMediaHandler()
	adminGameRequirementHandler := handlers.NewAdminGameRequirementHandler()

	// Route root / health check
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Shopee E-Commerce API Golang Gin is running!",
			"version": "1.0.0",
		})
	})

	api := r.Group("/api")
	{
		// 1. Auth Publik
		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)

		// 2. Banner Slide Publik
		api.GET("/slides", slideHandler.GetSlides)

		// 3. Kategori Publik
		api.GET("/categories", categoryHandler.GetCategories)

		// 4. Produk Publik
		api.GET("/products", productHandler.GetProducts)
		api.GET("/products/:id", productHandler.GetProductDetail)

		// Game Store Publik
		api.GET("/games", gameHandler.GetGames)
		api.GET("/games/featured", gameHandler.GetFeaturedGames)
		api.GET("/games/:slug", gameHandler.GetGameDetail)

		api.GET("/games/:slug/reviews", gameHandler.GetGameReviews)
		// Genre dan Tag
		api.GET("/genres", gameHandler.GetGenres)
		api.GET("/tags", gameHandler.GetTags)

		// 5. Route User Terotentikasi
		userGroup := api.Group("")
		userGroup.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			userGroup.GET("/auth/me", authHandler.Me)
			userGroup.PATCH("/auth/profile", authHandler.UpdateProfile)
                        userGroup.POST("/auth/change-password", authHandler.ChangePassword)
			// Wishlist Game
			userGroup.GET("/wishlist", wishlistHandler.GetWishlist)
			userGroup.POST("/wishlist/:gameId", wishlistHandler.AddToWishlist)
			userGroup.DELETE("/wishlist/:gameId", wishlistHandler.RemoveFromWishlist)

			userGroup.POST("/games/:slug/reviews", gameHandler.CreateOrUpdateGameReview)
			userGroup.DELETE("/game-reviews/:id", gameHandler.DeleteGameReview)
			// Keranjang Belanja (Cart)
			userGroup.GET("/cart", cartHandler.GetCart)
			userGroup.POST("/cart", cartHandler.AddToCart)
			userGroup.PUT("/cart/:id", cartHandler.UpdateQuantity)
			userGroup.DELETE("/cart/:id", cartHandler.DeleteCartItem)

			// Checkout & Transaksi Pengguna
			userGroup.GET("/game-cart", gameCartHandler.GetCart)
			userGroup.POST("/game-cart", gameCartHandler.AddToCart)
			userGroup.PUT("/game-cart/:id", gameCartHandler.UpdateQuantity)
			userGroup.DELETE("/game-cart/:id", gameCartHandler.DeleteCartItem)
			userGroup.POST("/game-checkout", gameTransactionHandler.Checkout)
			userGroup.GET("/game-orders", gameTransactionHandler.GetOrders)
			userGroup.GET("/game-orders/:id", gameTransactionHandler.GetOrderDetail)
			userGroup.POST("/game-orders/:id/payment-proof", gameTransactionHandler.UploadPaymentProof)
			userGroup.GET("/game-library", gameLibraryHandler.GetLibrary)
			userGroup.POST("/checkout", transactionHandler.Checkout)
			userGroup.GET("/orders", transactionHandler.GetUserTransactions)
			userGroup.GET("/orders/:id", transactionHandler.GetTransactionDetail)
		}

		// 6. Route Admin Panel
		adminGroup := api.Group("/admin")
		adminGroup.Use(middleware.AuthMiddleware(cfg.JWTSecret), middleware.AdminMiddleware())
		adminGroup.DELETE("/game-reviews/:id", gameHandler.AdminDeleteGameReview)
		{
			// Overview Dashboard
			adminGroup.GET("/stats", adminHandler.GetDashboardStats)

			// Transaksi Admin
			adminGroup.GET("/transactions", adminHandler.GetAllTransactions)
			adminGroup.GET("/game-orders", adminGameTransactionHandler.GetAllGameOrders)
			adminGroup.PUT("/transactions/:id/status", adminHandler.UpdateTransactionStatus)
			adminGroup.PUT("/game-orders/:id/status", adminGameTransactionHandler.UpdateStatus)

			// User Admin
			adminGroup.GET("/users", adminHandler.GetAllUsers)

			// Master Slide
			adminGroup.GET("/slides", slideHandler.AdminGetSlides)
			adminGroup.POST("/slides", slideHandler.AdminCreateSlide)
			adminGroup.PUT("/slides/:id", slideHandler.AdminUpdateSlide)
			adminGroup.DELETE("/slides/:id", slideHandler.AdminDeleteSlide)

			// Master Kategori
			adminGroup.GET("/categories", categoryHandler.GetCategories)
			adminGroup.POST("/categories", categoryHandler.AdminCreateCategory)
			adminGroup.PUT("/categories/:id", categoryHandler.AdminUpdateCategory)
			adminGroup.DELETE("/categories/:id", categoryHandler.AdminDeleteCategory)

			// Master Product
			adminGroup.GET("/products", productHandler.GetProducts)
			adminGroup.POST("/products", productHandler.AdminCreateProduct)
			adminGroup.PUT("/products/:id", productHandler.AdminUpdateProduct)
			adminGroup.DELETE("/products/:id", productHandler.AdminDeleteProduct)

			// Master Game Store
			adminGroup.GET("/games", adminGameHandler.GetGames)
			adminGroup.GET("/games/:id", adminGameHandler.GetGame)
			adminGroup.POST("/games", adminGameHandler.CreateGame)
			adminGroup.PUT("/games/:id", adminGameHandler.UpdateGame)
			adminGroup.PATCH("/games/:id/status", adminGameHandler.UpdateGameStatus)
			adminGroup.DELETE("/games/:id", adminGameHandler.DeleteGame)

			// Master Genre Game
			adminGroup.GET("/genres", adminGenreHandler.GetGenres)
			adminGroup.POST("/genres", adminGenreHandler.CreateGenre)
			adminGroup.PUT("/genres/:id", adminGenreHandler.UpdateGenre)
			adminGroup.DELETE("/genres/:id", adminGenreHandler.DeleteGenre)

			// Master Tag Game
			adminGroup.GET("/tags", adminTagHandler.GetTags)
			adminGroup.POST("/tags", adminTagHandler.CreateTag)
			adminGroup.PUT("/tags/:id", adminTagHandler.UpdateTag)
			adminGroup.DELETE("/tags/:id", adminTagHandler.DeleteTag)

			// Master Game Media
			adminGroup.GET("/games/:id/media", adminGameMediaHandler.GetGameMedia)
			adminGroup.POST("/games/:id/media", adminGameMediaHandler.CreateGameMedia)
			adminGroup.PUT("/media/:id", adminGameMediaHandler.UpdateGameMedia)
			adminGroup.PATCH("/media/:id/order", adminGameMediaHandler.UpdateGameMediaOrder)
			adminGroup.DELETE("/media/:id", adminGameMediaHandler.DeleteGameMedia)

			// Admin Game Requirements
			adminGroup.GET(
				"/games/:id/requirements",
				adminGameRequirementHandler.GetGameRequirements,
			)

			adminGroup.POST(
				"/games/:id/requirements",
				adminGameRequirementHandler.CreateGameRequirement,
			)

			adminGroup.PUT(
				"/requirements/:id",
				adminGameRequirementHandler.UpdateGameRequirement,
			)

			adminGroup.DELETE(
				"/requirements/:id",
				adminGameRequirementHandler.DeleteGameRequirement,
			)
		}
	}

	go func() {
		gameTransactionHandler.AutoCancelExpiredOrders()

		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			gameTransactionHandler.AutoCancelExpiredOrders()
		}
	}()
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server backend berjalan di http://localhost%s\n", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
