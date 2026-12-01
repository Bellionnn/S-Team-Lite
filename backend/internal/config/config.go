package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DBUser      string
	DBPassword  string
	DBHost      string
	DBPort      string
	DBName      string
	JWTSecret   string
	FrontendURL string
}

func LoadConfig() *Config {
	_ = godotenv.Load()

	port := getEnv("PORT", "8080")
	dbUser := getEnv("DB_USER", "root")
	dbPassword := getEnv("DB_PASSWORD", "Sandibaru2025")
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "ecommerce_db")
	jwtSecret := getEnv("JWT_SECRET", "shopee_perkuliahan_secret_key_2026_go_gin")
	frontendURL := getEnv("FRONTEND_URL", "http://localhost:3000")

	return &Config{
		Port:        port,
		DBUser:      dbUser,
		DBPassword:  dbPassword,
		DBHost:      dbHost,
		DBPort:      dbPort,
		DBName:      dbName,
		JWTSecret:   jwtSecret,
		FrontendURL: frontendURL,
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

