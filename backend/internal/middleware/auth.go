package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	// SessionCookieName adalah cookie sesi HttpOnly yang menyimpan JWT.
	SessionCookieName = "gs_session"
	// CSRFCookieName adalah cookie double-submit yang dapat dibaca JavaScript.
	CSRFCookieName = "XSRF-TOKEN"
	// TokenIssuer dan TokenAudience memvalidasi asal token.
	TokenIssuer   = "gs-game-store"
	TokenAudience = "gs-game-store-web"
)

type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// JTI mengembalikan JWT ID (RegisteredClaims.ID) sebagai identitas token.
func (c *JWTClaims) JTI() string {
	return c.ID
}

func newJTI() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func GenerateToken(userID uint, email, role, secret string) (string, error) {
	jti, err := newJTI()
	if err != nil {
		return "", err
	}
	now := time.Now()
	claims := JWTClaims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Subject:   strconvFormatUint(userID),
			Issuer:    TokenIssuer,
			Audience:  jwt.ClaimStrings{TokenAudience},
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func strconvFormatUint(v uint) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

// extractToken membaca token dari header Authorization (kompatibilitas API)
// atau dari cookie sesi HttpOnly yang dipakai frontend browser.
func extractToken(c *gin.Context) (string, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
			return "", errors.New("format header Authorization tidak valid")
		}
		return parts[1], nil
	}

	cookieToken, err := c.Cookie(SessionCookieName)
	if err != nil || cookieToken == "" {
		return "", errors.New("token otentikasi tidak ditemukan")
	}
	return cookieToken, nil
}

func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := extractToken(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token otentikasi tidak ditemukan"})
			c.Abort()
			return
		}

		claims := &JWTClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("metode penandatanganan tidak valid")
			}
			return []byte(secret), nil
		},
			jwt.WithValidMethods([]string{"HS256"}),
			jwt.WithIssuer(TokenIssuer),
			jwt.WithAudience(TokenAudience),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
		)

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau telah kedaluwarsa"})
			c.Abort()
			return
		}

		// Revalidasi pengguna dan role dari DB agar perubahan role/penghapusan
		// akun langsung berlaku tanpa menunggu token kedaluwarsa (read-only).
		var user models.User
		if err := database.DB.Select("id", "email", "role").First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi tidak valid, silakan masuk kembali"})
			c.Abort()
			return
		}

		if IsRevoked(claims.JTI()) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token telah dicabut, silakan masuk kembali"})
			c.Abort()
			return
		}
		if claims.IssuedAt != nil && IsUserTokenRevoked(user.ID, claims.IssuedAt.Time) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi telah dicabut, silakan masuk kembali"})
			c.Abort()
			return
		}

		expiry := time.Time{}
		if claims.ExpiresAt != nil {
			expiry = claims.ExpiresAt.Time
		}
		c.Set("userID", user.ID)
		c.Set("userEmail", user.Email)
		c.Set("userRole", user.Role)
		c.Set("tokenJTI", claims.JTI())
		c.Set("tokenExpiresAt", expiry)
		c.Next()
	}
}

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("userRole")
		if !exists || roleVal.(string) != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Hanya admin yang diizinkan"})
			c.Abort()
			return
		}
		c.Next()
	}
}
