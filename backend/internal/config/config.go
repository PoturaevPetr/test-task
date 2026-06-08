package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type CORSConfig struct {
	AllowedOrigins string
	AllowedMethods string
	AllowedHeaders string
}

type Config struct {
	DatabaseURL string
	Port        string
	CORS        CORSConfig
}

func Load() Config {
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")

	port := envOrDefault("PORT", "8080")
	dbURL := os.Getenv("DATABASE_URL")

	if dbURL == "" {
		dbURL = buildDatabaseURL()
	}

	return Config{
		DatabaseURL: dbURL,
		Port:        port,
		CORS: CORSConfig{
			AllowedOrigins: envOrDefault("CORS_ALLOWED_ORIGINS", "*"),
			AllowedMethods: envOrDefault("CORS_ALLOWED_METHODS", "GET, POST, PUT, DELETE, OPTIONS"),
			AllowedHeaders: envOrDefault("CORS_ALLOWED_HEADERS", "Content-Type, Authorization"),
		},
	}
}

func buildDatabaseURL() string {
	host := envOrDefault("POSTGRES_HOST", "localhost")
	port := envOrDefault("POSTGRES_PORT", "5432")
	user := envOrDefault("POSTGRES_USER", "hr")
	password := envOrDefault("POSTGRES_PASSWORD", "hr")
	db := envOrDefault("POSTGRES_DB", "hr")

	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user, password, host, port, db,
	)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
