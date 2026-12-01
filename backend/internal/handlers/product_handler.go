package handlers

import (
	"net/http"
	"strings"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct{}

func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

// GetProducts untuk publik dengan filter pencarian, kategori, flash sale, dan sorting
func (h *ProductHandler) GetProducts(c *gin.Context) {
	var products []models.Product
	query := database.DB.Preload("Category")

	// Filter Kategori
	if categoryID := c.Query("category_id"); categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	// Filter Flash Sale
	if flashSale := c.Query("flash_sale"); flashSale == "true" {
		query = query.Where("is_flash_sale = ?", true)
	}

	// Filter Pencarian
	if search := c.Query("q"); search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", searchTerm, searchTerm)
	}

	// Filter Rentang Harga
	if minPrice := c.Query("min_price"); minPrice != "" {
		query = query.Where("price >= ?", minPrice)
	}
	if maxPrice := c.Query("max_price"); maxPrice != "" {
		query = query.Where("price <= ?", maxPrice)
	}

	// Sorting
	sortBy := c.DefaultQuery("sort", "latest")
	switch sortBy {
	case "price_asc":
		query = query.Order("price asc")
	case "price_desc":
		query = query.Order("price desc")
	case "popular":
		query = query.Order("sold_count desc")
	case "rating":
		query = query.Order("rating desc")
	default:
		query = query.Order("id desc")
	}

	if err := query.Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar produk"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": products})
}

// GetProductDetail mengambil detail satu produk berdasarkan ID
func (h *ProductHandler) GetProductDetail(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := database.DB.Preload("Category").First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": product})
}

type ProductInput struct {
	CategoryID    uint    `json:"category_id" binding:"required"`
	Name          string  `json:"name" binding:"required"`
	Slug          string  `json:"slug"`
	Description   string  `json:"description"`
	Price         float64 `json:"price" binding:"required"`
	DiscountPrice float64 `json:"discount_price"`
	Stock         int     `json:"stock"`
	ImageURL      string  `json:"image_url" binding:"required"`
	IsFlashSale   bool    `json:"is_flash_sale"`
}

// AdminCreateProduct menambahkan produk baru oleh admin
func (h *ProductHandler) AdminCreateProduct(c *gin.Context) {
	var input ProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data produk tidak lengkap atau tidak valid"})
		return
	}

	slug := input.Slug
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))
	}

	product := models.Product{
		CategoryID:    input.CategoryID,
		Name:          input.Name,
		Slug:          slug,
		Description:   input.Description,
		Price:         input.Price,
		DiscountPrice: input.DiscountPrice,
		Stock:         input.Stock,
		ImageURL:      input.ImageURL,
		IsFlashSale:   input.IsFlashSale,
		Rating:        5.0,
		SoldCount:     0,
	}

	if err := database.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat produk baru"})
		return
	}

	// Preload kategori untuk balasan respon
	database.DB.Preload("Category").First(&product, product.ID)

	c.JSON(http.StatusCreated, gin.H{"message": "Produk berhasil ditambahkan", "data": product})
}

// AdminUpdateProduct memperbarui data produk
func (h *ProductHandler) AdminUpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	var input ProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data produk tidak valid"})
		return
	}

	slug := input.Slug
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))
	}

	product.CategoryID = input.CategoryID
	product.Name = input.Name
	product.Slug = slug
	product.Description = input.Description
	product.Price = input.Price
	product.DiscountPrice = input.DiscountPrice
	product.Stock = input.Stock
	product.ImageURL = input.ImageURL
	product.IsFlashSale = input.IsFlashSale

	if err := database.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data produk"})
		return
	}

	database.DB.Preload("Category").First(&product, product.ID)

	c.JSON(http.StatusOK, gin.H{"message": "Produk berhasil diperbarui", "data": product})
}

// AdminDeleteProduct menghapus produk
func (h *ProductHandler) AdminDeleteProduct(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.Product{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus produk"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Produk berhasil dihapus"})
}
