package handlers

import (
	"crypto/rand"
	"encoding/hex"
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

// newInvoiceNumber menghasilkan nomor invoice dengan waktu, ID pengguna, dan
// komponen acak kriptografis 64-bit. Unik secara aplikasi; constraint UNIQUE di
// database tetap memerlukan perubahan skema (paket persetujuan DB).
func newInvoiceNumber(prefix string, userID uint) string {
	now := time.Now()
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return fmt.Sprintf("%s-%s-%d-%d", prefix, now.Format("20060102150405"), userID, now.UnixNano())
	}
	return fmt.Sprintf("%s-%s-%d-%s", prefix, now.Format("20060102150405"), userID, strings.ToUpper(hex.EncodeToString(random)))
}

// AutoExpireOrders mengubah transaksi pending yang melewati payment
// deadline menjadi expired. Idempotent: hanya baris pending yang berubah,
// status terminal lain (paid/cancelled/failed/refunded/expired) tidak
// tersentuh. Dipanggil oleh satu ticker terpusat di main.go.
func (h *GameTransactionHandler) AutoExpireOrders() {
	var stale []models.GameTransaction
	if err := database.DB.Select("id, user_id").
		Where("status = ? AND payment_deadline <= ?", StatusPending, time.Now()).
		Find(&stale).Error; err != nil {
		log.Printf("Gagal memeriksa transaksi kedaluwarsa: %v", err)
		return
	}

	for _, candidate := range stale {
		order := candidate
		err := database.DB.Transaction(func(tx *gorm.DB) error {
			result := tx.Model(&models.GameTransaction{}).
				Where("id = ? AND status = ?", order.ID, StatusPending).
				Update("status", StatusExpired)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return nil
			}
			if err := releaseVoucherRedemption(tx, order.ID); err != nil {
				return err
			}
			return recordStatusHistory(tx, order.ID, StatusPending, StatusExpired, "auto_expired", 0, "")
		})
		if err != nil {
			log.Printf("Gagal meng-expire transaksi %d: %v", candidate.ID, err)
		}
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
		VoucherCode   string `json:"voucher_code"`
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
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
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
	lines := make([]voucherCartLine, 0, len(cartItems))
	items := make([]models.GameTransactionItem, 0, len(cartItems))

	for _, cart := range cartItems {
		if cart.Game == nil || cart.Game.Status != "published" {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"message": "Ada game yang tidak tersedia"})
			return
		}

		if cart.Game.IsDemo() {
			tx.Rollback()
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "Demo tidak dapat dibeli via checkout. Tambahkan Demo ke Library tanpa pembayaran.",
			})
			return
		}

		if cart.Game.IsFree {
			tx.Rollback()
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "Game gratis tidak dapat dibeli via checkout. Klaim langsung dari halaman game.",
			})
			return
		}

		price := effectiveGamePrice(cart.Game, time.Now())
		basePrice := cart.Game.Price
		if cart.Game.IsFree {
			basePrice = 0
		}
		discountAmount := basePrice - price
		if discountAmount > basePrice {
			discountAmount = basePrice
		}
		subtotal := price * uint64(cart.Quantity)
		total += subtotal
		lines = append(lines, voucherCartLine{GameID: cart.GameID, Subtotal: subtotal})

		items = append(items, models.GameTransactionItem{
			GameID:         cart.GameID,
			GameName:       cart.Game.Name,
			BasePrice:      basePrice,
			GamePrice:      price,
			DiscountAmount: discountAmount,
			Quantity:       cart.Quantity,
			Subtotal:       subtotal,
		})
	}

	reservation, voucherMessage, voucherStatus := reserveVoucher(tx, userID, input.VoucherCode, lines)
	if voucherMessage != "" {
		tx.Rollback()
		c.JSON(voucherStatus, gin.H{"message": voucherMessage})
		return
	}
	voucherCode := ""
	var discountAmount uint64
	if reservation != nil {
		voucherCode = reservation.Voucher.Code
		discountAmount = reservation.Discount
	}
	finalTotal := total - discountAmount

	invoice := newInvoiceNumber("GME", userID)
	transaction := models.GameTransaction{
		InvoiceNumber:   invoice,
		UserID:          userID,
		PaymentMethod:   input.PaymentMethod,
		TotalAmount:     finalTotal,
		VoucherCode:     voucherCode,
		DiscountAmount:  discountAmount,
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

	if reservation != nil {
		itemIDs := make([]uint, len(items))
		for i, item := range items {
			itemIDs[i] = item.ID
		}
		if err := createVoucherRedemption(tx, userID, reservation, transaction.ID, itemIDs, finalTotal == 0); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mencatat penggunaan voucher"})
			return
		}
	}

	if finalTotal == 0 {
		transaction.Status = "paid"
		if err := tx.Save(&transaction).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui status transaksi"})
			return
		}
		if err := recordStatusHistory(tx, transaction.ID, StatusPending, StatusPaid, "checkout_free", userID, ""); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mencatat riwayat status transaksi"})
			return
		}
		// Zero-total transactions don't earn points (TotalAmount == 0)
		if err := earnPointsForTransaction(tx, &transaction); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memproses poin reward"})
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

	// Validasi isi file (MIME sniffing), bukan hanya ekstensi/nama dari klien.
	opened, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "File bukti pembayaran tidak dapat dibaca"})
		return
	}
	sniff := make([]byte, 512)
	readCount, _ := opened.Read(sniff)
	_ = opened.Close()
	expectedMime := map[string]string{
		".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp",
	}[ext]
	if readCount == 0 || http.DetectContentType(sniff[:readCount]) != expectedMime {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Isi file bukan gambar JPG, PNG, atau WEBP yang valid"})
		return
	}

	if err := os.MkdirAll("private/payment-proofs", 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyiapkan penyimpanan"})
		return
	}

	filename := fmt.Sprintf("game-payment-%d-%d%s", order.ID, time.Now().UnixNano(), ext)
	savePath := filepath.Join("private/payment-proofs", filename)
	storedPath := "/private/payment-proofs/" + filename

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan bukti pembayaran"})
		return
	}

	if err := database.DB.Model(&order).Update("payment_proof", storedPath).Error; err != nil {
		_ = os.Remove(savePath)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan data bukti pembayaran"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bukti pembayaran berhasil diunggah",
		"data":    gin.H{"payment_proof": storedPath},
	})
}
func (h *GameTransactionHandler) GetOrders(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	var orders []models.GameTransaction

	if err := database.DB.Preload("Items").Preload("RefundRequests").Preload("StatusHistory").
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
	err = database.DB.Preload("Items").Preload("RefundRequests").Preload("StatusHistory").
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

// resolveProofPath memetakan path tersimpan ke file di disk tanpa memercayai
// input frontend: hanya basename yang dipakai, dicari di direktori privat
// (upload baru) dengan fallback direktori lama.
func resolveProofPath(stored string) (string, bool) {
	base := filepath.Base(stored)
	if base == "." || base == "/" || base == "" || strings.Contains(base, "..") {
		return "", false
	}
	for _, candidate := range []string{
		filepath.Join("private/payment-proofs", base),
		filepath.Join("uploads/payment-proofs", base),
	} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, true
		}
	}
	return "", false
}

func userIsAdmin(c *gin.Context) bool {
	role, exists := c.Get("userRole")
	return exists && role.(string) == "admin"
}

// GetPaymentProof menyajikan gambar bukti pembayaran hanya kepada pemilik
// transaksi atau admin. Tidak ada URL publik untuk bukti pembayaran.
func (h *GameTransactionHandler) GetPaymentProof(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID transaksi tidak valid"})
		return
	}

	var order models.GameTransaction
	if err := database.DB.Select("id", "user_id", "payment_proof").First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Bukti pembayaran tidak ditemukan"})
		return
	}
	if order.UserID != userID && !userIsAdmin(c) {
		c.JSON(http.StatusNotFound, gin.H{"message": "Bukti pembayaran tidak ditemukan"})
		return
	}
	if strings.TrimSpace(order.PaymentProof) == "" {
		c.JSON(http.StatusNotFound, gin.H{"message": "Bukti pembayaran belum diunggah"})
		return
	}
	resolved, ok := resolveProofPath(order.PaymentProof)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"message": "File bukti pembayaran tidak ditemukan"})
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(resolved)
}

// AdminPaymentProofMeta mengembalikan metadata bukti + konteks transaksi
// untuk payment proof viewer admin. Ukuran & waktu dari stat file nyata.
func (h *GameTransactionHandler) AdminPaymentProofMeta(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID transaksi tidak valid"})
		return
	}

	var order models.GameTransaction
	if err := database.DB.Preload("User").Preload("Items").First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaksi tidak ditemukan"})
		return
	}
	if strings.TrimSpace(order.PaymentProof) == "" {
		c.JSON(http.StatusNotFound, gin.H{"message": "Bukti pembayaran belum diunggah"})
		return
	}
	resolved, ok := resolveProofPath(order.PaymentProof)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"message": "File bukti pembayaran tidak ditemukan"})
		return
	}
	info, err := os.Stat(resolved)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "File bukti pembayaran tidak ditemukan"})
		return
	}

	userName, userEmail := "-", "-"
	if order.User != nil {
		userName, userEmail = order.User.Name, order.User.Email
	}
	gameNames := make([]string, 0, len(order.Items))
	for _, item := range order.Items {
		gameNames = append(gameNames, item.GameName)
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"transaction_id":   order.ID,
		"invoice_number":   order.InvoiceNumber,
		"user_name":        userName,
		"user_email":       userEmail,
		"game_name":        strings.Join(gameNames, ", "),
		"total_amount":     order.TotalAmount,
		"payment_method":   order.PaymentMethod,
		"status":           order.Status,
		"filename":         filepath.Base(resolved),
		"extension":        strings.TrimPrefix(strings.ToLower(filepath.Ext(resolved)), "."),
		"size_bytes":       info.Size(),
		"uploaded_at":      info.ModTime(),
		"created_at":       order.CreatedAt,
		"payment_deadline": order.PaymentDeadline,
	}})
}

// SimulatePayment adalah pembayaran otomatis SIMULASI lokal (Stage J):
// tidak ada gateway, webhook, atau uang sungguhan. Backend memvalidasi
// kepemilikan, metode, status pending, dan deadline dari database lalu
// menjalankan transisi resmi. Pemanggilan ulang pada transaksi terminal
// hasil simulasi mengembalikan keadaan terakhir (idempotent per transaksi).
// Endpoint ini terbatas pada admin agar pengguna tidak dapat mengonfirmasi
// pembayaran sendiri tanpa bukti pembayaran yang sah.
func (h *GameTransactionHandler) SimulatePayment(c *gin.Context) {
	actorID := c.MustGet("userID").(uint)
	isAdmin := userIsAdmin(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID transaksi tidak valid"})
		return
	}

	if !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"message": "Pembayaran simulasi hanya dapat dilakukan oleh admin"})
		return
	}

	var input struct {
		Scenario string `json:"scenario" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Skenario pembayaran simulasi wajib diisi"})
		return
	}
	input.Scenario = strings.ToLower(strings.TrimSpace(input.Scenario))
	if input.Scenario != "success" && input.Scenario != "failure" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Skenario simulasi harus success atau failure"})
		return
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai pembayaran simulasi"})
		return
	}
	defer tx.Rollback()

	var order models.GameTransaction
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").
		Where("id = ?", id).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaksi tidak ditemukan"})
		return
	}

	if order.Status != StatusPending {
		var lastSimulated models.GameTransactionStatusHistory
		err := tx.Where("game_transaction_id = ? AND source IN ?", order.ID,
			[]string{"simulated_payment_success", "simulated_payment_failure"}).
			Order("id DESC").First(&lastSimulated).Error
		if err == nil {
			c.JSON(http.StatusOK, gin.H{"message": "Hasil pembayaran simulasi sebelumnya", "data": order, "replayed": true})
			return
		}
		c.JSON(http.StatusConflict, gin.H{"message": "Transaksi tidak berada dalam status pending"})
		return
	}

	if order.PaymentMethod != "simulated_card" && order.PaymentMethod != "simulated_ewallet" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Automatic Payment hanya untuk metode pembayaran simulasi otomatis"})
		return
	}
	if order.TotalAmount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Transaksi gratis tidak menggunakan pembayaran simulasi"})
		return
	}

	if time.Now().After(order.PaymentDeadline) {
		if err := transitionTransactionStatus(tx, &order, StatusExpired, "auto_expired", 0, ""); err != nil {
			c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
			return
		}
		if err := releaseVoucherRedemption(tx, order.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal melepaskan reservasi voucher"})
			return
		}
		if err := tx.Commit().Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui status transaksi"})
			return
		}
		c.JSON(http.StatusConflict, gin.H{"message": "Batas waktu pembayaran telah berakhir", "data": order})
		return
	}

	if input.Scenario == "failure" {
		if err := transitionTransactionStatus(tx, &order, StatusFailed, "simulated_payment_failure", actorID, "Pembayaran simulasi ditolak oleh penyedia simulasi (DEMO)"); err != nil {
			c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
			return
		}
		if err := releaseVoucherRedemption(tx, order.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal melepaskan reservasi voucher"})
			return
		}
		if err := tx.Commit().Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan hasil pembayaran simulasi"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Pembayaran simulasi gagal (DEMO)", "data": order})
		return
	}

	if err := transitionTransactionStatus(tx, &order, StatusPaid, "simulated_payment_success", actorID, "Pembayaran simulasi berhasil (DEMO)"); err != nil {
		c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
		return
	}
	if err := consumeVoucherRedemption(tx, order.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengonsumsi voucher"})
		return
	}
	if err := earnPointsForTransaction(tx, &order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memberikan poin reward"})
		return
	}
	for _, item := range order.Items {
		libraryItem := models.GameLibrary{
			UserID: order.UserID,
			GameID: item.GameID,
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&libraryItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menambahkan game ke Library"})
			return
		}
	}
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Pembayaran simulasi gagal disimpan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Pembayaran simulasi berhasil (DEMO)", "data": order})
}
