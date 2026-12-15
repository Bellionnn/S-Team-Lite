package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (h *GameTransactionHandler) AutoCancelExpiredOrders() {
	result := database.DB.Model(&models.GameTransaction{}).
		Where("status = ? AND payment_deadline <= ?", "pending", time.Now()).
		Update("status", "cancelled")

	if result.Error != nil {
		log.Printf("Gagal auto-cancel game orders: %v", result.Error)
	}
}

type GameTransactionHandler struct{}

func NewGameTransactionHandler() *GameTransactionHandler {
	return &GameTransactionHandler{}
}

func gamePrice(game *models.Game) uint64 {
	if game.IsFree {
		return 0
	}
	if game.DiscountPrice > 0 && game.DiscountPrice < game.Price {
		return game.DiscountPrice
	}
	return game.Price
}

func (h *GameTransactionHandler) Checkout(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var input struct {
		PaymentMethod string `json:"payment_method" binding:"required"`
		Notes         string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Metode pembayaran wajib diisi"})
		return
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai checkout"})
		return
	}

	var cartItems []models.GameCartItem
	if err := tx.Set("gorm:query_option", "FOR UPDATE").
		Preload("Game").
		Where("user_id = ?", userID).
		Find(&cartItems).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil keranjang"})
		return
	}
	if len(cartItems) == 0 {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"message": "Keranjang game masih kosong"})
		return
	}

	var total uint64
	items := make([]models.GameTransactionItem, 0, len(cartItems))

	for _, cart := range cartItems {
		if cart.Game == nil || cart.Game.Status != "published" {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"message": "Ada game yang tidak tersedia"})
			return
		}

		price := gamePrice(cart.Game)
		subtotal := price * uint64(cart.Quantity)
		total += subtotal

		items = append(items, models.GameTransactionItem{
			GameID:    cart.GameID,
			GameName:  cart.Game.Name,
			GamePrice: price,
			Quantity:  cart.Quantity,
			Subtotal:  subtotal,
		})
	}

	invoice := fmt.Sprintf("GME-%s-%d", time.Now().Format("20060102150405"), userID)
	transaction := models.GameTransaction{
		InvoiceNumber:   invoice,
		UserID:          userID,
		PaymentMethod:   input.PaymentMethod,
		TotalAmount:     total,
		Status:          "pending",
		PaymentDeadline: time.Now().Add(24 * time.Hour),
		Notes:           input.Notes,
		Items:           items,
	}

	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat transaksi"})
		return
	}

	if total == 0 {
		transaction.Status = "paid"
		if err := tx.Save(&transaction).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui status transaksi"})
			return
		}
		for _, item := range items {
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

	if err := tx.Where("user_id = ?", userID).Delete(&models.GameCartItem{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengosongkan keranjang"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Checkout gagal disimpan"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Checkout game berhasil dibuat",
		"data":    transaction,
	})
}

func (h *GameTransactionHandler) UploadPaymentProof(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID transaksi tidak valid"})
		return
	}

	var order models.GameTransaction
	err = database.DB.Where("id = ? AND user_id = ?", id, userID).First(&order).Error
	if err == gorm.ErrRecordNotFound {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaksi tidak ditemukan"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil transaksi"})
		return
	}
	if order.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Transaksi tidak lagi menerima bukti pembayaran"})
		return
	}
	if time.Now().After(order.PaymentDeadline) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Batas waktu pembayaran telah berakhir"})
		return
	}

	file, err := c.FormFile("payment_proof")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Bukti pembayaran wajib diunggah"})
		return
	}
	if file.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Ukuran file maksimal 5 MB"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Format file harus JPG, PNG, atau WEBP"})
		return
	}

	if err := os.MkdirAll("uploads/payment-proofs", 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyiapkan penyimpanan"})
		return
	}

	filename := fmt.Sprintf("game-payment-%d-%d%s", order.ID, time.Now().UnixNano(), ext)
	savePath := filepath.Join("uploads/payment-proofs", filename)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan bukti pembayaran"})
		return
	}

	if err := database.DB.Model(&order).Update("payment_proof", "/uploads/payment-proofs/"+filename).Error; err != nil {
		_ = os.Remove(savePath)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan data bukti pembayaran"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bukti pembayaran berhasil diunggah",
		"data":    gin.H{"payment_proof": "/uploads/payment-proofs/" + filename},
	})
}
func (h *GameTransactionHandler) GetOrders(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	var orders []models.GameTransaction

	if err := database.DB.Preload("Items").
		Where("user_id = ?", userID).
		Order("created_at DESC").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil riwayat transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orders})
}

func (h *GameTransactionHandler) GetOrderDetail(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID transaksi tidak valid"})
		return
	}

	var order models.GameTransaction
	err = database.DB.Preload("Items").
		Where("id = ? AND user_id = ?", id, userID).
		First(&order).Error

	if err == gorm.ErrRecordNotFound {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaksi tidak ditemukan"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil detail transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": order})
}
