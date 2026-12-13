package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminGameRequirementHandler struct{}

func NewAdminGameRequirementHandler() *AdminGameRequirementHandler {
	return &AdminGameRequirementHandler{}
}

type AdminGameRequirementInput struct {
	Platform        string `json:"platform"`
	RequirementType string `json:"requirement_type"`
	OperatingSystem string `json:"operating_system"`
	Processor       string `json:"processor"`
	Memory          string `json:"memory"`
	Graphics        string `json:"graphics"`
	DirectX         string `json:"direct_x"`
	Storage         string `json:"storage"`
	AdditionalNotes string `json:"additional_notes"`
}

func parseRequirementID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID requirement tidak valid",
		})
		return 0, false
	}

	return uint(id), true
}

func validateRequirementInput(input *AdminGameRequirementInput) string {
	input.Platform = strings.ToLower(strings.TrimSpace(input.Platform))
	input.RequirementType = strings.ToLower(strings.TrimSpace(input.RequirementType))

	switch input.Platform {
	case "windows", "mac", "linux":
	default:
		return "Platform harus windows, mac, atau linux"
	}

	switch input.RequirementType {
	case "minimum", "recommended":
	default:
		return "Requirement type harus minimum atau recommended"
	}

	input.OperatingSystem = strings.TrimSpace(input.OperatingSystem)
	input.Processor = strings.TrimSpace(input.Processor)
	input.Memory = strings.TrimSpace(input.Memory)
	input.Graphics = strings.TrimSpace(input.Graphics)
	input.DirectX = strings.TrimSpace(input.DirectX)
	input.Storage = strings.TrimSpace(input.Storage)
	input.AdditionalNotes = strings.TrimSpace(input.AdditionalNotes)

	return ""
}

func requirementExists(db *gorm.DB, id uint) bool {
	var requirement models.GameRequirement
	return db.Select("id").First(&requirement, id).Error == nil
}

// GET /api/admin/games/:id/requirements
func (h *AdminGameRequirementHandler) GetGameRequirements(c *gin.Context) {
	gameID, ok := parseRequirementID(c)
	if !ok {
		return
	}

	db := database.DB

	var game models.Game
	if err := db.Select("id").First(&game, gameID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Game tidak ditemukan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal memeriksa game",
		})
		return
	}

	var requirements []models.GameRequirement
	if err := db.Where("game_id = ?", gameID).
		Order("platform ASC").
		Order("requirement_type ASC").
		Find(&requirements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil requirements game",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  requirements,
		"total": len(requirements),
	})
}

// POST /api/admin/games/:id/requirements
func (h *AdminGameRequirementHandler) CreateGameRequirement(c *gin.Context) {
	gameID, ok := parseRequirementID(c)
	if !ok {
		return
	}

	var input AdminGameRequirementInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Format data tidak valid",
			"error":   err.Error(),
		})
		return
	}

	if message := validateRequirementInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}

	db := database.DB

	var game models.Game
	if err := db.Select("id").First(&game, gameID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Game tidak ditemukan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal memeriksa game",
		})
		return
	}

	requirement := models.GameRequirement{
		GameID:          gameID,
		Platform:        input.Platform,
		RequirementType: input.RequirementType,
		OperatingSystem: input.OperatingSystem,
		Processor:       input.Processor,
		Memory:          input.Memory,
		Graphics:        input.Graphics,
		DirectX:         input.DirectX,
		Storage:         input.Storage,
		AdditionalNotes: input.AdditionalNotes,
	}

	if err := db.Create(&requirement).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"message": "Requirement gagal ditambahkan. Kombinasi platform dan tipe mungkin sudah tersedia.",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Requirement game berhasil ditambahkan",
		"data":    requirement,
	})
}

// PUT /api/admin/requirements/:id
func (h *AdminGameRequirementHandler) UpdateGameRequirement(c *gin.Context) {
	id, ok := parseRequirementID(c)
	if !ok {
		return
	}

	var input AdminGameRequirementInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Format data tidak valid",
			"error":   err.Error(),
		})
		return
	}

	if message := validateRequirementInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}

	db := database.DB

	var requirement models.GameRequirement
	if err := db.First(&requirement, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Requirement tidak ditemukan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil requirement",
		})
		return
	}

	requirement.Platform = input.Platform
	requirement.RequirementType = input.RequirementType
	requirement.OperatingSystem = input.OperatingSystem
	requirement.Processor = input.Processor
	requirement.Memory = input.Memory
	requirement.Graphics = input.Graphics
	requirement.DirectX = input.DirectX
	requirement.Storage = input.Storage
	requirement.AdditionalNotes = input.AdditionalNotes

	if err := db.Model(&requirement).Select("Platform", "RequirementType", "OperatingSystem", "Processor", "Memory", "Graphics", "DirectX", "Storage", "AdditionalNotes").Updates(&requirement).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"message": "Requirement gagal diperbarui. Kombinasi platform dan tipe mungkin sudah digunakan.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Requirement game berhasil diperbarui",
		"data":    requirement,
	})
}

// DELETE /api/admin/requirements/:id
func (h *AdminGameRequirementHandler) DeleteGameRequirement(c *gin.Context) {
	id, ok := parseRequirementID(c)
	if !ok {
		return
	}

	db := database.DB

	if !requirementExists(db, id) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Requirement tidak ditemukan",
		})
		return
	}

	if err := db.Delete(&models.GameRequirement{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menghapus requirement",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Requirement game berhasil dihapus",
	})
}
