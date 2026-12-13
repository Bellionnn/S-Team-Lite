package handlers

import (
	"net/http"
	"strconv"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

type AdminGameTransactionHandler struct{}

func NewAdminGameTransactionHandler() *AdminGameTransactionHandler {
	return &AdminGameTransactionHandler{}
}

func (h *AdminGameTransactionHandler) GetAllGameOrders(c *gin.Context) {
	var transactions []models.GameTransaction

	query := database.DB.
		Preload("User").
		Preload("Items").
		Order("created_at DESC")

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&transactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil transaksi game",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": transactions,
	})
}

func (h *AdminGameTransactionHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID transaksi tidak valid"})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status transaksi wajib diisi"})
		return
	}

	if input.Status != "pending" && input.Status != "paid" && input.Status != "cancelled" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status harus pending, paid, atau cancelled"})
		return
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai pembaruan transaksi"})
		return
	}

	var transaction models.GameTransaction
	if err := tx.Preload("Items").First(&transaction, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaksi game tidak ditemukan"})
		return
	}

	if transaction.Status == "paid" && input.Status != "paid" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"message": "Transaksi yang sudah dibayar tidak dapat dibatalkan melalui perubahan status"})
		return
	}
	// Memperbarui kolom status tanpa menyimpan ulang relasi transaksi
	if err := tx.Model(&models.GameTransaction{}).Where("id = ?", transaction.ID).Update("status", input.Status).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui status transaksi"})
		return
	}
	transaction.Status = input.Status

	if input.Status == "paid" {
		for _, item := range transaction.Items {
			libraryItem := models.GameLibrary{
				UserID: transaction.UserID,
				GameID: item.GameID,
			}

			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&libraryItem).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menambahkan game ke Library"})
				return
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan perubahan transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status transaksi game berhasil diperbarui",
		"data":    transaction,
	})
}
