package handlers

import (
	"net/http"
	"net/url"
	"strings"

	"ecommerce-backend/internal/config"
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/middleware"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	cfg *config.Config
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	DisplayName *string `json:"display_name"`
	Avatar      *string `json:"avatar"`
	Phone       *string `json:"phone"`
	Address     *string `json:"address"`
}

func userPayload(user models.User) gin.H {
	displayName := strings.TrimSpace(user.DisplayName)
	if displayName == "" {
		displayName = user.Name
	}

	return gin.H{
		"id":           user.ID,
		"name":         user.Name,
		"display_name": displayName,
		"avatar":       user.Avatar,
		"email":        user.Email,
		"phone":        user.Phone,
		"address":      user.Address,
		"role":         user.Role,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data registrasi tidak lengkap atau format salah"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama akun wajib diisi"})
		return
	}

	req.Phone = strings.TrimSpace(req.Phone)

        // Validasi nomor telepon agar hanya menerima angka.
        if len(req.Phone) > 20 {
                c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor telepon maksimal 20 digit"})
                return
        }
        for _, digit := range req.Phone {
                if digit < '0' || digit > '9' {
                        c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor telepon hanya boleh berisi angka"})
                        return
                }
        }

        var existingUser models.User
	if err := database.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email sudah terdaftar"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi kata sandi"})
		return
	}

	user := models.User{
		Name:        req.Name,
		DisplayName: req.Name,
		Email:       req.Email,
		Password:    string(hashedPassword),
		Phone:       req.Phone,
		Address:     req.Address,
		Role:        "user",
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan akun baru"})
		return
	}

	token, err := middleware.GenerateToken(user.ID, user.Email, user.Role, h.cfg.JWTSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat token akses"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Registrasi berhasil!",
		"token":   token,
		"user":    userPayload(user),
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email dan kata sandi wajib diisi"})
		return
	}

	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email atau kata sandi tidak sesuai"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email atau kata sandi tidak sesuai"})
		return
	}

	token, err := middleware.GenerateToken(user.ID, user.Email, user.Role, h.cfg.JWTSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat token akses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil!",
		"token":   token,
		"user":    userPayload(user),
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Identitas pengguna tidak ditemukan"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": userPayload(user)})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
        var req struct {
                CurrentPassword string `json:"current_password" binding:"required"`
                NewPassword     string `json:"new_password" binding:"required,min=8"`
        }

        if err := c.ShouldBindJSON(&req); err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": "Password lama dan password baru minimal 8 karakter wajib diisi"})
                return
        }

        userID, exists := c.Get("userID")
        if !exists {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "Identitas pengguna tidak ditemukan"})
                return
        }

        var user models.User
        if err := database.DB.First(&user, userID).Error; err != nil {
                c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
                return
        }

        if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "Password lama tidak sesuai"})
                return
        }

        hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
        if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi password baru"})
                return
        }

        if err := database.DB.Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui password"})
                return
        }

        c.JSON(http.StatusOK, gin.H{"message": "Password berhasil diperbarui"})
}
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data profil tidak valid"})
		return
	}

	if req.DisplayName == nil && req.Avatar == nil && req.Phone == nil && req.Address == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak ada data profil yang diperbarui"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Identitas pengguna tidak ditemukan"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
		return
	}

	updates := map[string]interface{}{}

	if req.DisplayName != nil {
		value := strings.TrimSpace(*req.DisplayName)
		if len([]rune(value)) < 2 || len([]rune(value)) > 30 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Nama tampilan harus terdiri dari 2 sampai 30 karakter"})
			return
		}
		updates["display_name"] = value
	}

	if req.Avatar != nil {
		value := strings.TrimSpace(*req.Avatar)
		if value != "" {
			parsed, err := url.ParseRequestURI(value)
			if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
				c.JSON(http.StatusBadRequest, gin.H{"error": "URL foto profil harus menggunakan alamat HTTP atau HTTPS yang valid"})
				return
			}
		}
		updates["avatar"] = value
	}

	if req.Phone != nil {
                value := strings.TrimSpace(*req.Phone)
                if len(value) > 20 {
                        c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor telepon maksimal 20 digit"})
                        return
                }
                for _, digit := range value {
                        if digit < '0' || digit > '9' {
                                c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor telepon hanya boleh berisi angka"})
                                return
                        }
                }
                updates["phone"] = value
        }

	if req.Address != nil {
		value := strings.TrimSpace(*req.Address)
		if len([]rune(value)) > 1000 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Alamat maksimal 1000 karakter"})
			return
		}
		updates["address"] = value
	}

	if err := database.DB.Model(&user).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui profil"})
		return
	}

	if err := database.DB.First(&user, user.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data profil terbaru"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profil berhasil diperbarui",
		"user":    userPayload(user),
	})
}
