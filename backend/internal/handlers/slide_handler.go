package handlers

import (
	"net/http"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
)

type SlideHandler struct{}

func NewSlideHandler() *SlideHandler {
	return &SlideHandler{}
}

// GetSlides untuk publik (hanya yang aktif)
func (h *SlideHandler) GetSlides(c *gin.Context) {
	var slides []models.Slide
	if err := database.DB.Where("is_active = ?", true).Order("order_num asc").Find(&slides).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data slide"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": slides})
}

// AdminGetSlides mengambil semua slide
func (h *SlideHandler) AdminGetSlides(c *gin.Context) {
	var slides []models.Slide
	if err := database.DB.Order("order_num asc").Find(&slides).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data slide"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": slides})
}

type SlideInput struct {
	Title    string `json:"title" binding:"required"`
	ImageURL string `json:"image_url" binding:"required"`
	LinkURL  string `json:"link_url"`
	OrderNum int    `json:"order_num"`
	IsActive *bool  `json:"is_active"`
}

// AdminCreateSlide membuat slide baru
func (h *SlideHandler) AdminCreateSlide(c *gin.Context) {
	var input SlideInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data slide tidak lengkap"})
		return
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	slide := models.Slide{
		Title:    input.Title,
		ImageURL: input.ImageURL,
		LinkURL:  input.LinkURL,
		OrderNum: input.OrderNum,
		IsActive: isActive,
	}

	if err := database.DB.Create(&slide).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan slide"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Slide berhasil ditambahkan", "data": slide})
}

// AdminUpdateSlide memperbarui slide
func (h *SlideHandler) AdminUpdateSlide(c *gin.Context) {
	id := c.Param("id")
	var slide models.Slide
	if err := database.DB.First(&slide, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Slide tidak ditemukan"})
		return
	}

	var input SlideInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	slide.Title = input.Title
	slide.ImageURL = input.ImageURL
	slide.LinkURL = input.LinkURL
	slide.OrderNum = input.OrderNum
	if input.IsActive != nil {
		slide.IsActive = *input.IsActive
	}

	if err := database.DB.Save(&slide).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui slide"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Slide berhasil diperbarui", "data": slide})
}

// AdminDeleteSlide menghapus slide
func (h *SlideHandler) AdminDeleteSlide(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.Slide{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus slide"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Slide berhasil dihapus"})
}
