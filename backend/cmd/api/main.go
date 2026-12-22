package main

import (
	"fmt"
	"log"
	"os"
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

	if err := cfg.Validate(); err != nil {
		log.Fatalf("Konfigurasi tidak valid: %v", err)
	}

	// Inisialisasi Database (AutoMigrate & seeder hanya jika diminta eksplisit)
	database.ConnectDB(cfg)

	r := gin.Default()

	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatalf("Gagal mengatur trusted proxies: %v", err)
	}

	// Konfigurasi CORS dengan allowlist dari environment (tidak boleh AllowAllOrigins pada production)
	corsConfig := cors.DefaultConfig()
	frontendURL := cfg.FrontendURL
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}
	corsConfig.AllowOrigins = []string{
		frontendURL,
	}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization", "X-CSRF-Token"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	corsConfig.ExposeHeaders = []string{"X-CSRF-Token"}
	corsConfig.AllowCredentials = true
	r.Use(cors.New(corsConfig))

	// Header keamanan global
	r.Use(middleware.SecurityHeaders())

	// Rate limiter untuk endpoint publik (login/register): 10 req per menit per IP
	authRateLimiter := middleware.NewRateLimiter(10, time.Minute)

	// CSRF protection untuk metode state-changing; exempt endpoint publik
	csrfExemptPaths := []string{
		"/api/auth/register",
		"/api/auth/login",
		"/api/auth/csrf-token",
	}
	r.Use(middleware.CSRFMiddleware(csrfExemptPaths...))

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
	refundHandler := handlers.NewRefundHandler()
	voucherHandler := handlers.NewVoucherHandler()
	rewardHandler := handlers.NewRewardHandler()
	gameLibraryHandler := handlers.NewGameLibraryHandler()
	adminGameTransactionHandler := handlers.NewAdminGameTransactionHandler()
	adminHandler := handlers.NewAdminHandler()
	gameHandler := handlers.NewGameHandler()
	exploreHandler := handlers.NewExploreHandler()
	adminGameHandler := handlers.NewAdminGameHandler()
	adminGenreHandler := handlers.NewAdminGenreHandler()
	adminTagHandler := handlers.NewAdminTagHandler()
	adminGameMediaHandler := handlers.NewAdminGameMediaHandler()
	adminGameRequirementHandler := handlers.NewAdminGameRequirementHandler()
	gameEventHandler := handlers.NewGameEventHandler()
	seasonalSaleHandler := handlers.NewSeasonalSaleHandler()
	bugReportHandler := handlers.NewBugReportHandler()

	// Route root / health check
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "[GS] Game Store API is running!",
			"version": "1.0.0",
		})
	})

	api := r.Group("/api")
	{
		// 1. Auth Publik
		api.POST("/auth/register", middleware.RateLimitMiddleware(authRateLimiter), authHandler.Register)
		api.POST("/auth/login", middleware.RateLimitMiddleware(authRateLimiter), authHandler.Login)
		api.POST("/auth/logout", middleware.AuthMiddleware(cfg.JWTSecret), authHandler.Logout)
		api.GET("/auth/csrf-token", authHandler.CSRFToken)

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

		// Halaman eksplorasi publik
		api.GET("/demos", exploreHandler.GetDemos)
		api.GET("/similar-games", exploreHandler.GetSimilarGames)
		api.GET("/studios", exploreHandler.GetStudios)
		api.GET("/community/reviews", exploreHandler.GetCommunityReviews)

		// Game Events (publik)
		api.GET("/game-events", gameEventHandler.GetGameEventsPublic)
		api.GET("/game-events/:slug", gameEventHandler.GetGameEventDetailPublic)

		// Seasonal Sales (publik)
		api.GET("/seasonal-sales", seasonalSaleHandler.GetSeasonalSalesPublic)
		api.GET("/seasonal-sales/:slug", seasonalSaleHandler.GetSeasonalSaleDetailPublic)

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
			userGroup.POST("/vouchers/preview", voucherHandler.PreviewVoucher)
			userGroup.POST("/vouchers/redeem", voucherHandler.RedeemVoucher)
			userGroup.GET("/vouchers/my", voucherHandler.ListMyVouchers)
			userGroup.POST("/bug-reports", bugReportHandler.CreateBugReport)
			userGroup.GET("/game-orders", gameTransactionHandler.GetOrders)
			userGroup.GET("/game-orders/:id", gameTransactionHandler.GetOrderDetail)
			userGroup.POST("/game-orders/:id/payment-proof", gameTransactionHandler.UploadPaymentProof)
			userGroup.GET("/game-orders/:id/payment-proof", gameTransactionHandler.GetPaymentProof)
			userGroup.POST("/game-orders/:id/simulate-payment", gameTransactionHandler.SimulatePayment)
			userGroup.POST("/game-orders/:id/refund-requests", refundHandler.CreateRefundRequest)
			userGroup.GET("/game-orders/:id/refund-requests", refundHandler.ListMyRefundRequests)
			userGroup.GET("/rewards/account", rewardHandler.GetAccount)
			userGroup.GET("/rewards/ledger", rewardHandler.GetLedger)
			userGroup.GET("/rewards/items", rewardHandler.GetRewardItems)
			userGroup.GET("/rewards/items/:id", rewardHandler.GetRewardItem)
			userGroup.POST("/rewards/redeem", rewardHandler.RedeemReward)
			userGroup.GET("/rewards/redemptions", rewardHandler.GetRedemptions)
			userGroup.GET("/rewards/badges", rewardHandler.GetMyBadges)
			userGroup.GET("/game-library", gameLibraryHandler.GetLibrary)
			userGroup.POST("/game-library/claim", gameLibraryHandler.ClaimFreeGame)
			userGroup.POST("/game-library/demos", gameLibraryHandler.AddDemoToLibrary)
			userGroup.DELETE("/game-library/demos/:demoId", gameLibraryHandler.RemoveDemoFromLibrary)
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
			adminGroup.GET("/game-orders/:id/payment-proof", gameTransactionHandler.GetPaymentProof)
			adminGroup.GET("/game-orders/:id/payment-proof/meta", gameTransactionHandler.AdminPaymentProofMeta)

			// Refund Management (Stage I)
			adminGroup.GET("/refund-requests", refundHandler.AdminListRefundRequests)
			adminGroup.GET("/refund-requests/:id", refundHandler.AdminGetRefundRequest)
			adminGroup.POST("/refund-requests/:id/review", refundHandler.AdminStartRefundReview)
			adminGroup.PUT("/refund-requests/:id/decision", refundHandler.AdminDecideRefundRequest)
			adminGroup.POST("/refund-requests/:id/process", refundHandler.AdminProcessRefundRequest)
			adminGroup.POST("/refund-requests/:id/complete", refundHandler.AdminCompleteRefundRequest)

			// Voucher Management (Stage J-D2)
			adminGroup.GET("/vouchers", voucherHandler.AdminListVouchers)
			adminGroup.POST("/vouchers", voucherHandler.AdminCreateVoucher)
			adminGroup.GET("/vouchers/:id", voucherHandler.AdminGetVoucher)
			adminGroup.PUT("/vouchers/:id", voucherHandler.AdminUpdateVoucher)
			adminGroup.PATCH("/vouchers/:id/status", voucherHandler.AdminSetVoucherStatus)
			adminGroup.GET("/vouchers/:id/redemptions", voucherHandler.AdminListVoucherRedemptions)

			// Reward Management (Stage J-D4)
			adminGroup.GET("/rewards/items", rewardHandler.AdminListRewardItems)
			adminGroup.POST("/rewards/items", rewardHandler.AdminCreateRewardItem)
			adminGroup.GET("/rewards/items/:id", rewardHandler.AdminGetRewardItem)
			adminGroup.PUT("/rewards/items/:id", rewardHandler.AdminUpdateRewardItem)
			adminGroup.PATCH("/rewards/items/:id/status", rewardHandler.AdminSetRewardItemStatus)
			adminGroup.GET("/rewards/redemptions", rewardHandler.AdminListRedemptions)
			adminGroup.GET("/rewards/accounts", rewardHandler.AdminListPointAccounts)
			adminGroup.GET("/rewards/accounts/:userId/ledger", rewardHandler.AdminGetPointAccountLedger)
			adminGroup.POST("/rewards/accounts/:userId/adjust", rewardHandler.AdminAdjustPoints)

			// Bug Reports (admin)
			adminGroup.GET("/bug-reports", bugReportHandler.AdminListBugReports)
			adminGroup.GET("/bug-reports/:id", bugReportHandler.AdminGetBugReport)
			adminGroup.PATCH("/bug-reports/:id/status", bugReportHandler.AdminUpdateBugReportStatus)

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

			// Game Events (admin)
			adminGroup.GET("/game-events", gameEventHandler.AdminGetGameEvents)
			adminGroup.GET("/game-events/:id", gameEventHandler.AdminGetGameEvent)
			adminGroup.POST("/game-events", gameEventHandler.AdminCreateGameEvent)
			adminGroup.PUT("/game-events/:id", gameEventHandler.AdminUpdateGameEvent)
			adminGroup.PATCH("/game-events/:id/status", gameEventHandler.AdminSetGameEventStatus)
			adminGroup.DELETE("/game-events/:id", gameEventHandler.AdminDeleteGameEvent)
			adminGroup.POST("/game-events/:id/games", gameEventHandler.AdminAddGameEventGame)
			adminGroup.DELETE("/game-events/:id/games/:game_id", gameEventHandler.AdminRemoveGameEventGame)

			// Seasonal Sales (admin)
			adminGroup.GET("/seasonal-sales", seasonalSaleHandler.AdminGetSeasonalSales)
			adminGroup.GET("/seasonal-sales/:id", seasonalSaleHandler.AdminGetSeasonalSale)
			adminGroup.POST("/seasonal-sales", seasonalSaleHandler.AdminCreateSeasonalSale)
			adminGroup.PUT("/seasonal-sales/:id", seasonalSaleHandler.AdminUpdateSeasonalSale)
			adminGroup.PATCH("/seasonal-sales/:id/status", seasonalSaleHandler.AdminSetSeasonalSaleStatus)
			adminGroup.DELETE("/seasonal-sales/:id", seasonalSaleHandler.AdminDeleteSeasonalSale)
			adminGroup.POST("/seasonal-sales/:id/games", seasonalSaleHandler.AdminAddSeasonalSaleGame)
			adminGroup.DELETE("/seasonal-sales/:id/games/:game_id", seasonalSaleHandler.AdminRemoveSeasonalSaleGame)
		}
	}

	if os.Getenv("DISABLE_AUTO_EXPIRE") != "true" {
		go func() {
			gameTransactionHandler.AutoExpireOrders()

			ticker := time.NewTicker(time.Minute)
			defer ticker.Stop()

			for range ticker.C {
				gameTransactionHandler.AutoExpireOrders()
				middleware.PurgeExpiredMembers(time.Now())
			}
		}()
	}
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server backend berjalan di http://localhost%s\n", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
