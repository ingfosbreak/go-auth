package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
    AppPort       string
    PostgresUser  string
    PostgresPass  string
    PostgresDB    string
    PostgresHost  string
    PostgresPort  string
    RedisHost     string
    RedisPort     string
    RedisPassword string
    JWTSecret     string
}

func Load() *Config {
    _ = godotenv.Load() // ignore error if .env missing

    cfg := &Config{
        AppPort:       getEnv("APP_PORT", "8080"),
        PostgresUser:  getEnv("POSTGRES_USER", "postgres"),
        PostgresPass:  getEnv("POSTGRES_PASSWORD", ""),
        PostgresDB:    getEnv("POSTGRES_DB", "go_auth"),
        PostgresHost:  getEnv("POSTGRES_HOST", "localhost"),
        PostgresPort:  getEnv("POSTGRES_PORT", "5432"),
        RedisHost:     getEnv("REDIS_HOST", "localhost"),
        RedisPort:     getEnv("REDIS_PORT", "6379"),
        RedisPassword: getEnv("REDIS_PASSWORD", ""),
        JWTSecret:     getEnv("JWT_SECRET", "changeme"),
    }

    log.Println("✅ Config loaded successfully")
    return cfg
}

func getEnv(key, fallback string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return fallback
}