package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerAddr  string
	DatabaseURL string

	BatchSize       int
	BatchIntervalMs int
	ChannelBuffer   int

	MaxConns int
	MinConns int
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		ServerAddr:      getEnv("SERVER_ADDR", ":8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/events?sslmode=disable"),
		BatchSize:       getEnvInt("BATCH_SIZE", 500),
		BatchIntervalMs: getEnvInt("BATCH_INTERVAL_MS", 100),
		ChannelBuffer:   getEnvInt("CHANNEL_BUFFER", 50000),
		MaxConns:        getEnvInt("DB_MAX_CONNS", 20),
		MinConns:        getEnvInt("DB_MIN_CONNS", 4),
	}

	log.Printf("[config] server=%s batch_size=%d interval_ms=%d buffer=%d",
		cfg.ServerAddr, cfg.BatchSize, cfg.BatchIntervalMs, cfg.ChannelBuffer)

	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
