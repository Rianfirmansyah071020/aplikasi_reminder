package middleware

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"manajemen_message/helper"
	"manajemen_message/utils"

	"github.com/gofiber/fiber/v2"
)

var authDB *sql.DB

func SetAuthDB(db *sql.DB) {
	authDB = db
}

type billingPolicyConfig struct {
	GraceDays          int   `json:"grace_days"`
	ExpireCheckEnabled *bool `json:"expire_check_enabled"`
	BlockWhenExpired   *bool `json:"block_when_expired"`
}

func activeBillingPolicy(instansiID int64) (int, bool, bool) {
	graceDays := 3
	expireCheckEnabled := true
	blockWhenExpired := true
	if authDB == nil {
		return graceDays, expireCheckEnabled, blockWhenExpired
	}
	rows, err := authDB.Query(`
		SELECT CAST(setting_value AS CHAR)
		FROM app_settings
		WHERE setting_key = 'billing_policy' AND (instansi_id IS NULL OR instansi_id = ?)
		ORDER BY instansi_id IS NOT NULL ASC
	`, instansiID)
	if err != nil {
		return graceDays, expireCheckEnabled, blockWhenExpired
	}
	defer rows.Close()
	for rows.Next() {
		var raw sql.NullString
		if err := rows.Scan(&raw); err != nil || !raw.Valid {
			continue
		}
		var cfg billingPolicyConfig
		if json.Unmarshal([]byte(raw.String), &cfg) != nil {
			continue
		}
		if cfg.GraceDays >= 0 && cfg.GraceDays <= 90 {
			graceDays = cfg.GraceDays
		}
		if cfg.ExpireCheckEnabled != nil {
			expireCheckEnabled = *cfg.ExpireCheckEnabled
		}
		if cfg.BlockWhenExpired != nil {
			blockWhenExpired = *cfg.BlockWhenExpired
		}
	}
	return graceDays, expireCheckEnabled, blockWhenExpired
}

func validateSubscriptionAccess(instansiID int64) error {
	if authDB == nil || instansiID <= 0 {
		return nil
	}
	graceDays, expireCheckEnabled, blockWhenExpired := activeBillingPolicy(instansiID)
	if !expireCheckEnabled || !blockWhenExpired {
		return nil
	}
	var status string
	var endAt sql.NullTime
	err := authDB.QueryRow(`
		SELECT status, end_at
		FROM instansi_subscriptions
		WHERE instansi_id = ?
		ORDER BY id DESC
		LIMIT 1
	`, instansiID).Scan(&status, &endAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("akses ditolak: instansi belum memiliki langganan")
		}
		return err
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "expired" || status == "cancelled" {
		return fmt.Errorf("akses ditolak: status langganan %s", status)
	}
	if status != "trial" && status != "active" && status != "past_due" {
		return fmt.Errorf("akses ditolak: status langganan tidak valid")
	}
	if endAt.Valid {
		graceUntil := endAt.Time.AddDate(0, 0, graceDays)
		if time.Now().After(graceUntil) {
			return fmt.Errorf("akses ditolak: masa aktif langganan sudah berakhir pada %s dan masa tenggang %d hari sudah lewat", endAt.Time.Format("2006-01-02"), graceDays)
		}
	}
	return nil
}

func tokenFromRequest(c *fiber.Ctx) string {
	authHeader := strings.TrimSpace(c.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	if authHeader != "" {
		return authHeader
	}
	return strings.TrimSpace(c.Cookies("token"))
}

func validateActiveSession(claims *utils.Claims) error {
	if authDB == nil || claims == nil {
		return nil
	}

	var akunLevel string
	var akunInstansiID int64
	var petugasStatus sql.NullInt64
	var instansiStatus sql.NullInt64
	err := authDB.QueryRow(`
		SELECT COALESCE((
			SELECT r.code
			FROM akun_role_assignments ar
			JOIN roles r ON r.id = ar.role_id AND r.is_active = 1
			WHERE ar.akun_id = a.id
			ORDER BY CASE r.code WHEN 'super_admin' THEN 1 WHEN 'admin' THEN 2 WHEN 'petugas' THEN 3 ELSE 4 END, r.is_system DESC, r.code
			LIMIT 1
		), 'petugas') AS level, a.instansi_id, p.status_petugas, i.status
		FROM akun a
		LEFT JOIN petugas p ON p.id = a.id_petugas
		LEFT JOIN instansi i ON i.id = a.instansi_id
		WHERE a.id = ?
		LIMIT 1
	`, claims.UserID).Scan(&akunLevel, &akunInstansiID, &petugasStatus, &instansiStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("akun tidak aktif atau sudah dihapus")
		}
		return err
	}
	if akunLevel != claims.Level || akunInstansiID != claims.InstansiID {
		return fmt.Errorf("sesi sudah tidak sinkron dengan data akun terbaru")
	}
	if !strings.EqualFold(claims.Level, "super_admin") {
		if petugasStatus.Valid && petugasStatus.Int64 != 1 {
			return fmt.Errorf("petugas tidak aktif")
		}
		if instansiStatus.Valid && instansiStatus.Int64 != 1 {
			return fmt.Errorf("instansi tidak aktif")
		}
		if err := validateSubscriptionAccess(claims.InstansiID); err != nil {
			return err
		}
	}
	return nil
}

func AuthMiddleware(requiredRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tokenString := tokenFromRequest(c)
		if tokenString == "" {
			return helper.Error(c, fiber.StatusUnauthorized, "Sesi tidak valid atau sudah berakhir. Silakan login ulang.")
		}

		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			return helper.Error(c, fiber.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa.")
		}
		if err := validateActiveSession(claims); err != nil {
			return helper.Error(c, fiber.StatusUnauthorized, err.Error())
		}

		if len(requiredRoles) > 0 {
			allowed := false
			for _, role := range requiredRoles {
				if strings.EqualFold(claims.Level, role) {
					allowed = true
					break
				}
			}
			if !allowed {
				return helper.Error(c, fiber.StatusForbidden, "Forbidden - role tidak diizinkan")
			}
		}

		c.Locals("user", claims)
		return c.Next()
	}
}
