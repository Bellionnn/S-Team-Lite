package handlers

import (
	"net/http"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct{}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{}
}

// GetDashboardStats menampilkan ringkasan metrik untuk panel admin
func (h *AdminHandler) GetDashboardStats(c *gin.Context) {
	var totalUsers int64
	var totalProducts int64
	var totalTransactions int64
	var totalRevenue float64

	database.DB.Model(&models.User{}).Count(&totalUsers)
	database.DB.Model(&models.Product{}).Count(&totalProducts)
	database.DB.Model(&models.Transaction{}).Count(&totalTransactions)

	// Hitung total pendapatan dari transaksi yang tidak dibatalkan
	database.DB.Model(&models.Transaction{}).
		Where("status != ?", "cancelled").
		Select("COALESCE(SUM(grand_total), 0)").
		Scan(&totalRevenue)

	var recentTransactions []models.Transaction
	database.DB.Preload("User").Order("id desc").Limit(5).Find(&recentTransactions)

	c.JSON(http.StatusOK, gin.H{
		"stats": gin.H{
			"total_users":        totalUsers,
			"total_products":     totalProducts,
			"total_transactions": totalTransactions,
			"total_revenue":      totalRevenue,
		},
		"recent_transactions": recentTransactions,
	})
}

// GetAllTransactions mengambil seluruh transaksi pelanggan untuk admin
func (h *AdminHandler) GetAllTransactions(c *gin.Context) {
	var transactions []models.Transaction
	query := database.DB.Preload("User").Preload("Items").Preload("Items.Product").Order("id desc")

	if status := c.Query("status"); status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	if search := c.Query("q"); search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where("invoice_number LIKE ? OR customer_name LIKE ?", searchTerm, searchTerm)
	}

	if err := query.Find(&transactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": transactions})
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
