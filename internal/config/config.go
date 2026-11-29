package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port, DBDriver, DBDSN, JWTSecret string
	CORSOrigins                      []string
	AdminEmail, AdminPassword        string
}

func Load() *Config {
	_ = godotenv.Load()
	port := os.Getenv("PORT")
	if port == "" {
		port = os.Getenv("APP_PORT")
	}
	if port == "" {
		port = "3000"
	}
	c := &Config{
		Port:          port,
		DBDriver:      os.Getenv("DB_DRIVER"),
		DBDSN:         os.Getenv("DB_DSN"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		CORSOrigins:   strings.Split(os.Getenv("CORS_ORIGINS"), ","),
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}
	if len(c.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET wajib diisi minimal 32 karakter")
	}
	if c.DBDSN == "" {
		log.Fatal("DB_DSN wajib diisi")
	}
	return c
}
