package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct{}

func NewTransactionHandler() *TransactionHandler {
	return &TransactionHandler{}
}

type CheckoutInput struct {
	CustomerName    string `json:"customer_name" binding:"required"`
	CustomerPhone   string `json:"customer_phone" binding:"required"`
	ShippingAddress string `json:"shipping_address" binding:"required"`
	ShippingMethod  string `json:"shipping_method"`
	PaymentMethod   string `json:"payment_method" binding:"required"`
	Notes           string `json:"notes"`
}

// Checkout memproses pembelian dari item yang ada di keranjang belanja
func (h *TransactionHandler) Checkout(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var input CheckoutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data pemesanan tidak lengkap (Nama, No HP, Alamat, dan Metode Pembayaran wajib diisi)"})
		return
	}

	input.CustomerName = strings.TrimSpace(input.CustomerName)
	if input.CustomerName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama penerima wajib diisi"})
		return
	}
	if len([]rune(input.CustomerName)) > maxNameRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama penerima maksimal 100 karakter"})
		return
	}

	input.CustomerPhone = strings.TrimSpace(input.CustomerPhone)
	if !isValidPhoneDigits(input.CustomerPhone) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor telepon harus terdiri dari 12 sampai 13 digit angka"})
		return
	}

	input.ShippingAddress = strings.TrimSpace(input.ShippingAddress)
	if input.ShippingAddress == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Alamat pengiriman wajib diisi"})
		return
	}
	if len([]rune(input.ShippingAddress)) > maxAddressRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Alamat maksimal 1000 karakter"})
		return
	}

	input.PaymentMethod = strings.TrimSpace(input.PaymentMethod)
	if input.PaymentMethod == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Metode pembayaran wajib diisi"})
		return
	}
	if len([]rune(input.PaymentMethod)) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Metode pembayaran maksimal 50 karakter"})
		return
	}
	input.ShippingMethod = strings.TrimSpace(input.ShippingMethod)
	if len([]rune(input.ShippingMethod)) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Metode pengiriman maksimal 50 karakter"})
		return
	}

	// Ambil semua item keranjang belanja user
	var cartItems []models.CartItem
	if err := database.DB.Where("user_id = ?", userID).Preload("Product").Find(&cartItems).Error; err != nil || len(cartItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Keranjang belanja Anda masih kosong"})
		return
	}

	// Hitung total harga produk dan periksa stok
	var totalProductPrice float64
	for _, item := range cartItems {
		if item.Product.Stock < item.Quantity {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("Stok produk '%s' tidak mencukupi (sisa %d)", item.Product.Name, item.Product.Stock),
			})
			return
		}
		itemPrice := item.Product.Price
		if item.Product.DiscountPrice > 0 {
			itemPrice = item.Product.DiscountPrice
		}
		totalProductPrice += itemPrice * float64(item.Quantity)
	}

	// Tentukan ongkos kirim berdasarkan metode
	shippingMethod := input.ShippingMethod
	if shippingMethod == "" {
		shippingMethod = "Reguler (J&T Express)"
	}

	var shippingCost float64 = 15000
	if shippingMethod == "Hemat" || shippingMethod == "Hemat (SiCepat HALO)" {
		shippingCost = 10000
	} else if shippingMethod == "Kargo" || shippingMethod == "Kargo (JNE Trucking)" {
		shippingCost = 25000
	}

	grandTotal := totalProductPrice + shippingCost

	// Generate Invoice Number dengan waktu, ID pengguna, dan komponen acak.
	invoiceNumber := newInvoiceNumber("INV", userID)

	tx := database.DB.Begin()

	transaction := models.Transaction{
		InvoiceNumber:     invoiceNumber,
		UserID:            userID,
		CustomerName:      input.CustomerName,
		CustomerPhone:     input.CustomerPhone,
		ShippingAddress:   input.ShippingAddress,
		ShippingMethod:    shippingMethod,
		ShippingCost:      shippingCost,
		PaymentMethod:     input.PaymentMethod,
		TotalProductPrice: totalProductPrice,
		GrandTotal:        grandTotal,
		Status:            "pending",
		Notes:             input.Notes,
	}

	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat transaksi baru"})
		return
	}

	// Simpan setiap item transaksi, kurangi stok, tambah total terjual
	for _, item := range cartItems {
		itemPrice := item.Product.Price
		if item.Product.DiscountPrice > 0 {
			itemPrice = item.Product.DiscountPrice
		}
		subtotal := itemPrice * float64(item.Quantity)

		txItem := models.TransactionItem{
			TransactionID: transaction.ID,
			ProductID:     item.ProductID,
			ProductName:   item.Product.Name,
			ProductPrice:  itemPrice,
			Quantity:      item.Quantity,
			Subtotal:      subtotal,
		}

		if err := tx.Create(&txItem).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan item transaksi"})
			return
		}

		// Kurangi stok produk & update sold_count
		if err := tx.Model(&models.Product{}).Where("id = ?", item.ProductID).
			Updates(map[string]interface{}{
				"stock":      item.Product.Stock - item.Quantity,
				"sold_count": item.Product.SoldCount + item.Quantity,
			}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui stok produk"})
			return
		}
	}

	// Bersihkan keranjang belanja user
	if err := tx.Where("user_id = ?", userID).Delete(&models.CartItem{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membersihkan keranjang"})
		return
	}

	tx.Commit()

	// Ambil data transaksi lengkap
	database.DB.Preload("Items").Preload("Items.Product").First(&transaction, transaction.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Pesanan Anda berhasil dibuat!",
		"data":    transaction,
	})
}

// GetUserTransactions mengambil daftar pesanan milik pengguna
func (h *TransactionHandler) GetUserTransactions(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var transactions []models.Transaction
	query := database.DB.Where("user_id = ?", userID).Preload("Items").Preload("Items.Product").Order("id desc")

	if status := c.Query("status"); status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&transactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": transactions})
}

// GetTransactionDetail mengambil detail satu transaksi pengguna
func (h *TransactionHandler) GetTransactionDetail(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	id := c.Param("id")

	var transaction models.Transaction
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).Preload("Items").Preload("Items.Product").First(&transaction).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": transaction})
}
