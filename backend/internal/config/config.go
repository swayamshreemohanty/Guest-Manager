// Package config loads runtime configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env            string
	HTTPAddr       string
	DatabaseURL    string
	JWTSecret      string
	JWTTTL         time.Duration
	CookieSecure   bool
	PublicBaseURL  string
	MediaDir       string
	MigrateOnStart bool
	SwaggerEnabled bool
	WhatsAppMode   string // "whatsmeow" | "link"
	AdminName      string
	AdminEmail     string
	AdminPassword  string
	DefaultRegion  string
	Timezone       string
	SendRatePerHr  int
	QuietHours     string // "21:30-08:00"
	CORSOrigins    []string
}

func Load() (Config, error) {
	c := Config{
		Env:            env("APP_ENV", "development"),
		HTTPAddr:       env("HTTP_ADDR", ":8080"),
		DatabaseURL:    env("DATABASE_URL", "postgres://guests:guests@localhost:5432/guests?sslmode=disable"),
		JWTSecret:      env("JWT_SECRET", ""),
		JWTTTL:         envDuration("JWT_TTL", 7*24*time.Hour),
		CookieSecure:   envBool("COOKIE_SECURE", false),
		PublicBaseURL:  strings.TrimRight(env("PUBLIC_BASE_URL", "http://localhost:8080"), "/"),
		MediaDir:       env("MEDIA_DIR", "./media"),
		MigrateOnStart: envBool("MIGRATE_ON_START", true),
		SwaggerEnabled: envBool("SWAGGER_ENABLED", true),
		WhatsAppMode:   env("WHATSAPP_MODE", "link"),
		AdminName:      env("ADMIN_NAME", "Admin"),
		AdminEmail:     env("ADMIN_EMAIL", ""),
		AdminPassword:  env("ADMIN_PASSWORD", ""),
		DefaultRegion:  strings.ToUpper(env("DEFAULT_REGION", "IN")),
		Timezone:       env("TZ", "Asia/Kolkata"),
		SendRatePerHr:  envInt("SEND_RATE_PER_HOUR", 150),
		QuietHours:     env("QUIET_HOURS", "21:30-08:00"),
		CORSOrigins:    splitCSV(env("CORS_ORIGINS", "http://localhost:5173")),
	}
	if c.JWTSecret == "" {
		if c.Env == "production" {
			return c, fmt.Errorf("JWT_SECRET is required in production")
		}
		c.JWTSecret = "dev-only-insecure-secret-change-me"
	}
	if c.WhatsAppMode != "whatsmeow" && c.WhatsAppMode != "link" {
		return c, fmt.Errorf("WHATSAPP_MODE must be whatsmeow or link, got %q", c.WhatsAppMode)
	}
	return c, nil
}

func env(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}

func envBool(k string, def bool) bool {
	v, err := strconv.ParseBool(env(k, strconv.FormatBool(def)))
	if err != nil {
		return def
	}
	return v
}

func envInt(k string, def int) int {
	v, err := strconv.Atoi(env(k, strconv.Itoa(def)))
	if err != nil {
		return def
	}
	return v
}

func envDuration(k string, def time.Duration) time.Duration {
	v, err := time.ParseDuration(env(k, def.String()))
	if err != nil {
		return def
	}
	return v
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
