package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func Env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func EnvInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func EnvBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	return value == "1" || value == "true" || value == "yes" || value == "on"
}

func EnvDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func IsProduction() bool {
	env := strings.ToLower(Env("APP_ENV", "development"))
	return env == "production" || env == "prod"
}

func CookieSecure() bool {
	return EnvBool("COOKIE_SECURE", IsProduction())
}

func CookieSameSite() string {
	value := strings.ToLower(Env("COOKIE_SAMESITE", "Lax"))
	switch value {
	case "strict":
		return "Strict"
	case "none":
		return "None"
	default:
		return "Lax"
	}
}

func ValidateSecurityConfig() error {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	weak := map[string]bool{
		"":                       true,
		"change-me":              true,
		"change-me-super-secret": true,
		"secret":                 true,
		"jwt-secret":             true,
	}
	strict := IsProduction() || EnvBool("REQUIRE_STRONG_SECRETS", false)
	if !strict {
		return nil
	}
	if weak[secret] || len(secret) < EnvInt("JWT_SECRET_MIN_LENGTH", 32) {
		return fmt.Errorf("JWT_SECRET belum aman. Gunakan secret acak minimal %d karakter untuk production", EnvInt("JWT_SECRET_MIN_LENGTH", 32))
	}
	return nil
}
