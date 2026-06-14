package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment.
type Config struct {
    Port        string
    DatabaseURL string
    DBHost      string
    DBPort      string
    DBUser      string
    DBPass      string
    DBName      string
    DBSSL       string
}

// Load reads environment variables (and .env) and returns a Config.
func Load() (*Config, error) {
    if err := godotenv.Load(); err != nil {
        log.Println(".env not loaded or missing:", err)
    } else {
        log.Println("loaded .env file")
    }

    cfg := &Config{
        Port:        os.Getenv("PORT"),
        DatabaseURL: os.Getenv("DATABASE_URL"),
        DBHost:      os.Getenv("DB_HOST"),
        DBPort:      os.Getenv("DB_PORT"),
        DBUser:      os.Getenv("DB_USER"),
        DBPass:      os.Getenv("DB_PASS"),
        DBName:      os.Getenv("DB_NAME"),
        DBSSL:       os.Getenv("DB_SSL_MODE"),
    }

    if cfg.Port == "" {
        cfg.Port = "3000"
    }

    return cfg, nil
}
