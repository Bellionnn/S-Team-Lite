package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ecommerce-backend/internal/config"
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/middleware"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const sessionMaxAgeSeconds = 7 * 24 * 60 * 60

const (
	minPhoneDigits  = 12
	maxPhoneDigits  = 13
	maxNameRunes    = 100
	maxAddressRunes = 1000
)

// isValidPhoneDigits memastikan nomor telepon hanya berisi 12–13 digit angka.
func isValidPhoneDigits(value string) bool {
	if len(value) < minPhoneDigits || len(value) > maxPhoneDigits {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

type AuthHandler struct {
	cfg *config.Config
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

// NormalizedEmail men-trim dan menormalkan email sebelum validasi binding,
// sehingga email dengan spasi di awal/akhir tetap diterima dan diproses konsisten.
type NormalizedEmail string

func (e *NormalizedEmail) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*e = NormalizedEmail(normalizeEmail(raw))
	return nil
}

type RegisterRequest struct {
	Name     string          `json:"name" binding:"required"`
	Email    NormalizedEmail `json:"email" binding:"required,email"`
	Password string          `json:"password" binding:"required,min=8"`
	Phone    string          `json:"phone"`
	Address  string          `json:"address"`
}

type LoginRequest struct {
	Email    NormalizedEmail `json:"email" binding:"required,email"`
	Password string          `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	DisplayName *string `json:"display_name"`
	Avatar      *string `json:"avatar"`
	Phone       *string `json:"phone"`
	Address     *string `json:"address"`
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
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

func (h *AuthHandler) secureCookie(c *gin.Context) bool {
	return h.cfg.CookieSecure || c.Request.TLS != nil
}

// setSessionCookie menyetel cookie sesi HttpOnly (token tidak dapat dibaca JS).
func (h *AuthHandler) setSessionCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(middleware.SessionCookieName, token, sessionMaxAgeSeconds, "/", "", h.secureCookie(c), true)
}

// setCSRFCookie menyetel cookie double-submit yang memang dapat dibaca JS.
func (h *AuthHandler) setCSRFCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(middleware.CSRFCookieName, token, sessionMaxAgeSeconds, "/", "", h.secureCookie(c), false)
}

// clearLegacyCookies menghapus cookie auth lama yang sebelumnya dapat dibaca JS.
func (h *AuthHandler) clearLegacyCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	for _, name := range []string{"duka_token", "duka_user", "shopee_token", "shopee_user"} {
		c.SetCookie(name, "", -1, "/", "", h.secureCookie(c), false)
	}
}

func (h *AuthHandler) clearAuthCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(middleware.SessionCookieName, "", -1, "/", "", h.secureCookie(c), true)
	c.SetCookie(middleware.CSRFCookieName, "", -1, "/", "", h.secureCookie(c), false)
	h.clearLegacyCookies(c)
}

// issueSession membuat token + rotasi token CSRF, lalu menyetel cookie.
func (h *AuthHandler) issueSession(c *gin.Context, user models.User) error {
	token, err := middleware.GenerateToken(user.ID, user.Email, user.Role, h.cfg.JWTSecret)
	if err != nil {
		return err
	}
	csrf, err := middleware.GenerateCSRFToken()
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	h.setSessionCookie(c, token)
	h.setCSRFCookie(c, csrf)
	h.clearLegacyCookies(c)
	return nil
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
	if len([]rune(req.Name)) > maxNameRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama akun maksimal 100 karakter"})
		return
	}

	email := normalizeEmail(string(req.Email))
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email wajib diisi"})
		return
	}

	req.Phone = strings.TrimSpace(req.Phone)
	if req.Phone != "" && !isValidPhoneDigits(req.Phone) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor telepon harus terdiri dari 12 sampai 13 digit angka"})
		return
	}

	req.Address = strings.TrimSpace(req.Address)
	if len([]rune(req.Address)) > maxAddressRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Alamat maksimal 1000 karakter"})
		return
	}

	var existingUser models.User
	if err := database.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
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
		Email:       email,
		Password:    string(hashedPassword),
		Phone:       req.Phone,
		Address:     req.Address,
		Role:        "user",
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan akun baru"})
		return
	}

	if err := h.issueSession(c, user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat sesi akses"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Registrasi berhasil!",
		"user":    userPayload(user),
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email dan kata sandi wajib diisi"})
		return
	}
	email := normalizeEmail(string(req.Email))

	var user models.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email atau kata sandi tidak sesuai"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email atau kata sandi tidak sesuai"})
		return
	}

	if err := h.issueSession(c, user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat sesi akses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil!",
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

	// Cabut seluruh sesi pengguna setelah password berubah.
	middleware.RevokeUserTokens(user.ID, time.Now())
	h.clearAuthCookies(c)

	c.JSON(http.StatusOK, gin.H{"message": "Password berhasil diperbarui. Silakan masuk kembali."})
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
			if len([]rune(value)) > 500 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "URL foto profil maksimal 500 karakter"})
				return
			}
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
		if value != "" && !isValidPhoneDigits(value) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor telepon harus terdiri dari 12 sampai 13 digit angka"})
			return
		}
		updates["phone"] = value
	}

	if req.Address != nil {
		value := strings.TrimSpace(*req.Address)
		if len([]rune(value)) > maxAddressRunes {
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

// Logout mencabut token aktif (in-memory revocation) dan menghapus cookie sesi.
// POST /api/auth/logout.
func (h *AuthHandler) Logout(c *gin.Context) {
	if jtiVal, ok := c.Get("tokenJTI"); ok {
		if jti, _ := jtiVal.(string); jti != "" {
			if expVal, ok := c.Get("tokenExpiresAt"); ok {
				if exp, ok := expVal.(time.Time); ok {
					middleware.RevokeToken(jti, exp)
				}
			}
		}
	}
	h.clearAuthCookies(c)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"message": "Berhasil keluar"})
}

// CSRFToken memberikan token CSRF baru untuk double-submit cookie protection.
// GET /api/auth/csrf-token.
func (h *AuthHandler) CSRFToken(c *gin.Context) {
	token, err := middleware.GenerateCSRFToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghasilkan token CSRF"})
		return
	}
	h.setCSRFCookie(c, token)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"message": "Token CSRF siap digunakan", "csrf_token": token})
}
