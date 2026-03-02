package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	DatabaseURL  string
	RedisURL     string
	Environment  string
	JWT_SECRET   string
	FERNET_KEY   string
	Debug        bool
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func Load() *Config {
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			log.Println("failed to load .env, using OS environment variables")
		}
	}

	port := getEnv("PORT", ":8080")

	readTimeout, _ := strconv.Atoi(getEnv("HTTP_READ_TIMEOUT", "10"))
	writeTimeout, _ := strconv.Atoi(getEnv("HTTP_WRITE_TIMEOUT", "30"))

	cfg := &Config{
		Port:         port,
		DatabaseURL:  getEnv("DATABASE_URL", "postgres://user:pass@localhost:5432/go-auth?sslmode=disable"),
		RedisURL:     getEnv("REDIS_URL", "redis://localhost:6379"),
		JWT_SECRET:   getEnv("JWT_SECRET", "supersecretkey"),
		FERNET_KEY:   getEnv("FERNET_KEY", ""),
		Environment:  getEnv("ENV", "development"),
		Debug:        getEnv("DEBUG", "false") == "true",
		ReadTimeout:  time.Duration(readTimeout) * time.Second,
		WriteTimeout: time.Duration(writeTimeout) * time.Second,
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
