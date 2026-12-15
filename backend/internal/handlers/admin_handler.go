package handlers

import (
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct{}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{}
}

// GetDashboardStats menampilkan ringkasan metrik untuk panel admin
func (h *AdminHandler) GetDashboardStats(c *gin.Context) {
	var totalUsers int64
	var totalGames int64
	var totalTransactions int64
	var totalRevenue float64

	var recentTransactions []models.GameTransaction
	db := database.DB
	if db.Model(&models.User{}).Count(&totalUsers).Error != nil ||
		db.Model(&models.Game{}).Count(&totalGames).Error != nil ||
		db.Model(&models.GameTransaction{}).Count(&totalTransactions).Error != nil ||
		db.Model(&models.GameTransaction{}).Where("status = ?", "paid").
			Select("COALESCE(SUM(total_amount), 0)").Scan(&totalRevenue).Error != nil ||
		db.Preload("User").Order("id desc").Limit(5).Find(&recentTransactions).Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}

	// Pertahankan kontrak respons dashboard yang sudah dipakai frontend.
	recent := make([]gin.H, 0, len(recentTransactions))
	for _, order := range recentTransactions {
		name, phone := "-", "-"
		if order.User != nil {
			name, phone = order.User.Name, order.User.Phone
		}
		recent = append(recent, gin.H{
			"id": order.ID, "invoice_number": order.InvoiceNumber,
			"customer_name": name, "customer_phone": phone,
			"payment_method": order.PaymentMethod, "grand_total": order.TotalAmount,
			"status": order.Status, "created_at": order.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"stats": gin.H{
			"total_users":        totalUsers,
			"total_products":     totalGames,
			"total_transactions": totalTransactions,
			"total_revenue":      totalRevenue,
		},
		"recent_transactions": recent,
	})
}

// GetAllTransactions mengambil seluruh transaksi pelanggan untuk admin
func (h *AdminHandler) GetAllTransactions(c *gin.Context) {
	// Membaca filter status dari permintaan halaman admin
	status := c.Query("status")

	// Membaca kata kunci pencarian invoice atau pelanggan
	search := strings.ToLower(strings.TrimSpace(c.Query("q")))

	// Menyiapkan tempat untuk menampung transaksi game dari database
	var gameTransactions []models.GameTransaction

	// Menyiapkan query transaksi game beserta data pengguna dan item game
	gameQuery := database.DB.
		Preload("User").
		Preload("Items").
		Order("created_at DESC")

	// Memfilter transaksi berdasarkan status yang dipilih admin
	if status != "" && status != "all" {
		gameQuery = gameQuery.Where("status = ?", status)
	}

	// Mengambil transaksi game dari database
	if err := gameQuery.Find(&gameTransactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil transaksi game"})
		return
	}

	// Menyiapkan daftar hasil yang akan dikirim ke halaman admin
	results := make([]gin.H, 0, len(gameTransactions))

	// Memproses setiap transaksi game agar sesuai dengan format halaman admin
	for _, transaction := range gameTransactions {
		// Menyiapkan nama dan email pelanggan
		customerName := ""
		customerEmail := ""

		// Mengambil identitas pelanggan jika data pengguna tersedia
		if transaction.User != nil {
			customerName = transaction.User.Name
			customerEmail = transaction.User.Email
		}

		// Memeriksa apakah invoice atau identitas pelanggan cocok dengan pencarian
		if search != "" &&
			!strings.Contains(strings.ToLower(transaction.InvoiceNumber), search) &&
			!strings.Contains(strings.ToLower(customerName), search) &&
			!strings.Contains(strings.ToLower(customerEmail), search) {
			continue
		}

		// Menyiapkan daftar item game dalam transaksi
		items := make([]gin.H, 0, len(transaction.Items))

		// Mengubah setiap item game ke format yang dibaca halaman admin
		for _, game := range transaction.Items {
			items = append(items, gin.H{
				"id":            game.ID,
				"game_name":     game.GameName,
				"product_name":  game.GameName,
				"game_price":    game.GamePrice,
				"product_price": game.GamePrice,
				"quantity":      game.Quantity,
				"subtotal":      game.Subtotal,
			})
		}

		// Menambahkan transaksi game ke daftar hasil
		results = append(results, gin.H{
			"id":                  transaction.ID,
			"transaction_type":    "game",
			"invoice_number":      transaction.InvoiceNumber,
			"customer_name":       customerName,
			"customer_email":      customerEmail,
			"customer_phone":      "",
			"payment_method":      transaction.PaymentMethod,
			"shipping_address":    "",
			"shipping_method":     "",
			"shipping_cost":       0,
			"grand_total":         transaction.TotalAmount,
			"total_amount":        transaction.TotalAmount,
			"total_product_price": transaction.TotalAmount,
			"status":              transaction.Status,
			"notes":               transaction.Notes,
			"payment_deadline":    transaction.PaymentDeadline,
			"payment_proof":       transaction.PaymentProof,
			"items":               items,
			"created_at":          transaction.CreatedAt,
		})
	}

	// Mengirim daftar transaksi game ke halaman admin
	c.JSON(http.StatusOK, gin.H{"data": results})
}

type UpdateStatusInput struct {
	Status string `json:"status" binding:"required"` // pending, processing, shipped, completed, cancelled
}

// UpdateTransactionStatus memperbarui status suatu transaksi oleh admin
func (h *AdminHandler) UpdateTransactionStatus(c *gin.Context) {
	id := c.Param("id")

	var transaction models.Transaction
	if err := database.DB.First(&transaction, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi tidak ditemukan"})
		return
	}

	var input UpdateStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status transaksi wajib diisi"})
		return
	}

	transaction.Status = input.Status
	if err := database.DB.Save(&transaction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status transaksi berhasil diperbarui",
		"data":    transaction,
	})
}

// GetAllUsers menampilkan daftar seluruh pengguna yang terdaftar
func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	var users []models.User
	query := database.DB.Order("id desc")

	if search := c.Query("q"); search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where("name LIKE ? OR email LIKE ?", searchTerm, searchTerm)
	}

	if err := query.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar pengguna"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": users})
}
