package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	DBUser       string
	DBPassword   string
	DBHost       string
	DBPort       string
	DBName       string
	JWTSecret    string
	FrontendURL  string
	CookieSecure bool
}

func LoadConfig() *Config {
	_ = godotenv.Load()

	port := getEnv("PORT", "8080")
	dbUser := getEnv("DB_USER", "root")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "ecommerce_demo_db")
	jwtSecret := os.Getenv("JWT_SECRET")
	frontendURL := getEnv("FRONTEND_URL", "http://localhost:3000")
	cookieSecure := strings.HasPrefix(strings.ToLower(strings.TrimSpace(frontendURL)), "https://")
	if raw := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); raw != "" {
		cookieSecure = strings.EqualFold(raw, "true") || raw == "1"
	}

	return &Config{
		Port:         port,
		DBUser:       dbUser,
		DBPassword:   dbPassword,
		DBHost:       dbHost,
		DBPort:       dbPort,
		DBName:       dbName,
		JWTSecret:    jwtSecret,
		FrontendURL:  frontendURL,
		CookieSecure: cookieSecure,
	}
}

func (c *Config) GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func getEnv(key, defaultValue string) string {
	val, exists := os.LookupEnv(key)
	if exists {
		return val
	}
	return defaultValue
}

// Validate memastikan konfigurasi penting (termasuk JWT secret) tersedia
// sebelum server mulai, mencegah penggunaan kosong yang memungkinkan token
// ditandatangani dengan kunci nol.
func (c *Config) Validate() error {
	if strings.TrimSpace(c.JWTSecret) == "" {
		return errors.New("JWT_SECRET harus diisi dan tidak boleh kosong")
	}
	if len([]rune(c.JWTSecret)) < 32 {
		return errors.New("JWT_SECRET minimal 32 karakter")
	}
	return nil
}
