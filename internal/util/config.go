package util

import (
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DBSource            string
	ServerAddress       string
	TokenSymmetricKey   string
	AccessTokenDuration time.Duration
	CORSAllowedOrigins  []string
	SMTPHost            string
	SMTPPort            string
	SMTPUsername        string
	SMTPPassword        string
	SMTPFrom            string
	SMTPFromName        string
}

func LoadConfig() (Config, error) {
	// Load .env file if exists
	godotenv.Load()

	config := Config{
		DBSource:            getEnv("DATABASE_URL", "postgresql://postgres:postgres@localhost:5432/scholarhub?sslmode=disable"),
		ServerAddress:       getEnv("SERVER_ADDRESS", ":8080"),
		TokenSymmetricKey:   getEnv("TOKEN_SYMMETRIC_KEY", "12345678901234567890123456789012"), // 32 bytes for PASETO
		AccessTokenDuration: parseDuration(getEnv("ACCESS_TOKEN_DURATION", "720h")),            // 30 days
		CORSAllowedOrigins:  parseOrigins(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		SMTPHost:            getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:            getEnv("SMTP_PORT", "587"),
		SMTPUsername:        getEnv("SMTP_USERNAME", ""),
		SMTPPassword:        getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:            getEnv("SMTP_FROM", ""),
		SMTPFromName:        getEnv("SMTP_FROM_NAME", "ScholarHub"),
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 720 * time.Hour // default 30 days
	}
	return d
}

func parseOrigins(s string) []string {
	if s == "" {
		return []string{"http://localhost:3000"}
	}
	origins := strings.Split(s, ",")
	for i, origin := range origins {
		origins[i] = strings.TrimSpace(origin)
	}
	return origins
}
