package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL      string
	KafkaBrokers     string
	KafkaTopic       string
	JWTSecret        string
	JWTExpiry        time.Duration
	IngestionPort    string
	APIPort          string
	IngestionURL     string
	GeneratorInterval time.Duration
}

func Load() Config {
	expiryHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	intervalSec, _ := strconv.Atoi(getEnv("GENERATOR_INTERVAL_SEC", "5"))

	return Config{
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://monitoring:monitoring_secret@localhost:5432/monitoring?sslmode=disable"),
		KafkaBrokers:      getEnv("KAFKA_BROKERS", "localhost:9092"),
		KafkaTopic:        getEnv("KAFKA_TOPIC", "events"),
		JWTSecret:         getEnv("JWT_SECRET", ""),
		JWTExpiry:         time.Duration(expiryHours) * time.Hour,
		IngestionPort:     getEnv("INGESTION_PORT", "8081"),
		APIPort:           getEnv("API_PORT", "8080"),
		IngestionURL:      getEnv("INGESTION_URL", "http://localhost:8081"),
		GeneratorInterval: time.Duration(intervalSec) * time.Second,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
