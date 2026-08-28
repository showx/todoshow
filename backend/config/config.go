package config

import (
	"os"
	"time"
)

type Config struct {
	Port        string
	JWTSecret   []byte
	JWTExpire   time.Duration
	DBPath      string
	FrontendURL string
}

func Load() *Config {
	port := getenv("PORT", "8080")
	secret := getenv("JWT_SECRET", "todoshow-dev-secret-change-in-prod")
	dbPath := getenv("DB_PATH", "data/todoshow.db")
	frontend := getenv("FRONTEND_URL", "http://localhost:5173")

	return &Config{
		Port:        port,
		JWTSecret:   []byte(secret),
		JWTExpire:   7 * 24 * time.Hour,
		DBPath:      dbPath,
		FrontendURL: frontend,
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
