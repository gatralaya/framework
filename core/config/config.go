// Package config memuat konfigurasi aplikasi dari environment variables.
package config

import (
	"os"
	"strconv"
	"time"
)

// Config menyimpan pengaturan runtime aplikasi.
type Config struct {
	Port          string
	Env           string
	DatabaseURL   string
	SessionSecret string
	BaseURL       string
	Debug         bool
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
	IdleTimeout   time.Duration
}

// Default mengembalikan konfigurasi dengan nilai default.
func Default() Config {
	return Config{
		Port:          env("PORT", "3000"),
		Env:           env("APP_ENV", "development"),
		DatabaseURL:   env("DATABASE_URL", "data/app.db"),
		SessionSecret: env("SESSION_SECRET", "change-me-in-production"),
		BaseURL:       env("BASE_URL", "http://localhost:3000"),
		Debug:         env("APP_ENV", "") == "development",
		ReadTimeout:   durationEnv("READ_TIMEOUT", "5s"),
		WriteTimeout:  durationEnv("WRITE_TIMEOUT", "10s"),
		IdleTimeout:   durationEnv("IDLE_TIMEOUT", "30s"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func durationEnv(key, def string) time.Duration {
	v := env(key, def)
	d, err := time.ParseDuration(v)
	if err != nil {
		d, _ = time.ParseDuration(def)
	}
	return d
}

// BoolEnv membaca boolean dari env.
func BoolEnv(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
