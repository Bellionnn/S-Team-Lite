package handlers

import (
	"net/http"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
)

type CartHandler struct{}

func NewCartHandler() *CartHandler {
	return &CartHandler{}
}

// GetCart mengambil semua item di keranjang milik user yang sedang login
func (h *CartHandler) GetCart(c *gin.Context) {
	userID, _ := c.Get("userID")

	var items []models.CartItem
	if err := database.DB.Where("user_id = ?", userID).Preload("Product").Preload("Product.Category").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil keranjang belanja"})
		return
	}

	var subtotal float64
	for _, item := range items {
		itemPrice := item.Product.Price
		if item.Product.DiscountPrice > 0 {
			itemPrice = item.Product.DiscountPrice
		}
		subtotal += itemPrice * float64(item.Quantity)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     items,
		"subtotal": subtotal,
		"count":    len(items),
	})
}

type AddToCartInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity"`
}

// AddToCart menambahkan produk ke keranjang
func (h *CartHandler) AddToCart(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var input AddToCartInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID produk wajib disertakan"})
		return
	}

	qty := input.Quantity
	if qty <= 0 {
		qty = 1
	}

	// Cek apakah produk valid & stok cukup
	var product models.Product
	if err := database.DB.First(&product, input.ProductID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	if product.Stock < qty {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stok produk tidak mencukupi"})
		return
	}

	// Cek apakah produk sudah ada di keranjang user
	var cartItem models.CartItem
	err := database.DB.Where("user_id = ? AND product_id = ?", userID, input.ProductID).First(&cartItem).Error
	if err == nil {
		// Update kuantitas
		newQty := cartItem.Quantity + qty
		if product.Stock < newQty {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Total kuantitas melebihi stok yang tersedia"})
			return
		}
		cartItem.Quantity = newQty
		database.DB.Save(&cartItem)
	} else {
		// Buat item baru
		cartItem = models.CartItem{
			UserID:    userID,
			ProductID: input.ProductID,
			Quantity:  qty,
		}
		if err := database.DB.Create(&cartItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan produk ke keranjang"})
			return
		}
	}

	// Ambil kembali data lengkap dengan relasi produk
	database.DB.Preload("Product").First(&cartItem, cartItem.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Produk berhasil ditambahkan ke keranjang!",
		"data":    cartItem,
	})
}

type UpdateQuantityInput struct {
	Quantity int `json:"quantity" binding:"required,min=1"`
}

// UpdateQuantity mengubah kuantitas suatu item keranjang
func (h *CartHandler) UpdateQuantity(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	id := c.Param("id")

	var cartItem models.CartItem
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).Preload("Product").First(&cartItem).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item keranjang tidak ditemukan"})
		return
	}

	var input UpdateQuantityInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kuantitas minimal 1"})
		return
	}

	if cartItem.Product.Stock < input.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kuantitas melebihi stok yang tersedia"})
		return
	}

	cartItem.Quantity = input.Quantity
	if err := database.DB.Save(&cartItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui kuantitas"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Kuantitas berhasil diperbarui", "data": cartItem})
}

// DeleteCartItem menghapus satu item dari keranjang
func (h *CartHandler) DeleteCartItem(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	id := c.Param("id")

	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus item dari keranjang"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item berhasil dihapus dari keranjang"})
}
