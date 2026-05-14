package config

import (
	"fmt"
	"os"
)

type Config struct {
	DSN string
}

func Load() Config {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "mediasec")
	password := getEnv("DB_PASSWORD", "secret")
	dbname := getEnv("DB_NAME", "mediasec")
	sslmode := getEnv("DB_SSLMODE", "disable")

	return Config{
		DSN: fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			host, port, user, password, dbname, sslmode,
		),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
