package middleware

import (
	"database/sql"
	"encoding/json"
	"strings"

	"manajemen_message/helper"
	"manajemen_message/utils"

	"github.com/gofiber/fiber/v2"
)

type appModeConfig struct {
	Mode       string `json:"mode"`
	Message    string `json:"message"`
	AllowLogin *bool  `json:"allow_login"`
	AllowWrite *bool  `json:"allow_write"`
}

func readAppMode(db *sql.DB) appModeConfig {
	cfg := appModeConfig{Mode: "normal", Message: "Aplikasi sedang maintenance. Silakan coba kembali beberapa saat lagi."}
	var raw sql.NullString
	if err := db.QueryRow(`SELECT CAST(setting_value AS CHAR) FROM app_settings WHERE instansi_id IS NULL AND setting_key = 'app_mode' LIMIT 1`).Scan(&raw); err != nil || !raw.Valid {
		return cfg
	}
	_ = json.Unmarshal([]byte(raw.String), &cfg)
	cfg.Mode = strings.ToLower(strings.TrimSpace(cfg.Mode))
	if cfg.Mode == "" {
		cfg.Mode = "normal"
	}
	if strings.TrimSpace(cfg.Message) == "" {
		cfg.Message = "Aplikasi sedang maintenance. Silakan coba kembali beberapa saat lagi."
	}
	return cfg
}

func appModeSkip(path string) bool {
	path = strings.ToLower(path)
	return strings.HasPrefix(path, "/api/public") || path == "/api/logout" || path == "/health" || path == "/ready" || path == "/metrics"
}

func isWriteMethod(method string) bool {
	switch strings.ToUpper(method) {
	case fiber.MethodPost, fiber.MethodPut, fiber.MethodPatch, fiber.MethodDelete:
		return true
	default:
		return false
	}
}

func claimsFromOptionalToken(c *fiber.Ctx) *utils.Claims {
	token := tokenFromRequest(c)
	if token == "" {
		return nil
	}
	claims, err := utils.ParseToken(token)
	if err != nil {
		return nil
	}
	return claims
}

func ApplicationModeMiddleware(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if db == nil || appModeSkip(c.Path()) {
			return c.Next()
		}
		cfg := readAppMode(db)
		if cfg.Mode == "normal" || cfg.Mode == "" {
			return c.Next()
		}

		claims := claimsFromOptionalToken(c)
		if claims != nil && strings.EqualFold(claims.Level, "super_admin") {
			return c.Next()
		}

		if c.Path() == "/api/login" {
			if cfg.AllowLogin != nil && *cfg.AllowLogin {
				return c.Next()
			}
			return helper.Error(c, fiber.StatusServiceUnavailable, cfg.Message)
		}

		if cfg.Mode == "maintenance" {
			return helper.Error(c, fiber.StatusServiceUnavailable, cfg.Message)
		}
		if cfg.Mode == "read_only" && isWriteMethod(c.Method()) {
			if cfg.AllowWrite != nil && *cfg.AllowWrite {
				return c.Next()
			}
			return helper.Error(c, fiber.StatusLocked, "Aplikasi sedang mode read-only. Aksi simpan/update/delete sementara dinonaktifkan.")
		}
		return c.Next()
	}
}
