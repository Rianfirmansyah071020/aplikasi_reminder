package controller

import (
	"database/sql"
	"math"
	"strings"
	"time"

	"manajemen_message/helper"
	"manajemen_message/utils"

	"github.com/gofiber/fiber/v2"
)

type DashboardController struct {
	db        *sql.DB
	startedAt time.Time
}

func NewDashboardController(db *sql.DB) *DashboardController {
	return &DashboardController{db: db, startedAt: time.Now()}
}

func dashboardScope(level string, instansiID int64, alias string) (string, []interface{}) {
	if strings.EqualFold(level, "super_admin") {
		return "", nil
	}
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return " AND " + prefix + "instansi_id = ?", []interface{}{instansiID}
}

func (c *DashboardController) count(table string, where string, args ...interface{}) int {
	if c == nil || c.db == nil {
		return 0
	}
	var total int
	_ = c.db.QueryRow("SELECT COUNT(*) FROM "+table+" WHERE 1=1 "+where, args...).Scan(&total)
	return total
}

func (c *DashboardController) countReminderStatus(status string, level string, instansiID int64) int {
	where := " AND status_reminder = ?"
	args := []interface{}{status}
	if !strings.EqualFold(level, "super_admin") {
		where += " AND instansi_id = ?"
		args = append(args, instansiID)
	}
	return c.count("reminder", where, args...)
}

func (c *DashboardController) recentActivities(level string, instansiID int64) []fiber.Map {
	where := ""
	args := []interface{}{}
	if !strings.EqualFold(level, "super_admin") {
		where = " WHERE (a.instansi_id IS NULL OR a.instansi_id = ?)"
		args = append(args, instansiID)
	}
	rows, err := c.db.Query(`
		SELECT a.id, IFNULL(a.action,''), IFNULL(a.entity,''), IFNULL(a.entity_id,''), IFNULL(a.ip_address,''), a.created_at
		FROM audit_logs a`+where+`
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT 8
	`, args...)
	if err != nil {
		return []fiber.Map{}
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id int64
		var action, entity, entityID, ip string
		var createdAt time.Time
		if rows.Scan(&id, &action, &entity, &entityID, &ip, &createdAt) == nil {
			items = append(items, fiber.Map{"id": id, "action": action, "module": entity, "entity_id": entityID, "ip_address": ip, "created_at": createdAt})
		}
	}
	return items
}

func (c *DashboardController) recentDeliveryLogs(level string, instansiID int64) []fiber.Map {
	where := " WHERE 1=1"
	args := []interface{}{}
	if !strings.EqualFold(level, "super_admin") {
		where += " AND l.instansi_id = ?"
		args = append(args, instansiID)
	}
	rows, err := c.db.Query(`
		SELECT l.id, l.reminder_id, l.instansi_id, l.channel, l.target, l.status, IFNULL(l.error_message,''), l.created_at
		FROM notification_delivery_logs l`+where+`
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT 8
	`, args...)
	if err != nil {
		return []fiber.Map{}
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id int64
		var reminderID, tenantID int
		var channel, target, status, errMsg string
		var createdAt time.Time
		if rows.Scan(&id, &reminderID, &tenantID, &channel, &target, &status, &errMsg, &createdAt) == nil {
			items = append(items, fiber.Map{"id": id, "reminder_id": reminderID, "instansi_id": tenantID, "channel": channel, "destination": target, "status": status, "error_message": errMsg, "created_at": createdAt})
		}
	}
	return items
}

func (c *DashboardController) chartByDay(table, dateColumn, statusColumn string, level string, instansiID int64) []fiber.Map {
	where := " WHERE " + dateColumn + " >= DATE_SUB(CURDATE(), INTERVAL 13 DAY)"
	args := []interface{}{}
	if !strings.EqualFold(level, "super_admin") {
		where += " AND instansi_id = ?"
		args = append(args, instansiID)
	}
	rows, err := c.db.Query(`
		SELECT DATE(`+dateColumn+`) AS day, `+statusColumn+`, COUNT(*) total
		FROM `+table+where+`
		GROUP BY DATE(`+dateColumn+`), `+statusColumn+`
		ORDER BY day ASC
	`, args...)
	if err != nil {
		return []fiber.Map{}
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var day time.Time
		var status string
		var total int
		if rows.Scan(&day, &status, &total) == nil {
			items = append(items, fiber.Map{"date": day.Format("2006-01-02"), "status": status, "total": total})
		}
	}
	return items
}

func (c *DashboardController) quota(level string, instansiID int64) fiber.Map {
	if c == nil || c.db == nil {
		return fiber.Map{"total": 0, "used": 0, "remaining": 0}
	}
	if strings.EqualFold(level, "super_admin") {
		var total, used int
		_ = c.db.QueryRow(`
			SELECT COALESCE(SUM(p.max_whatsapp_messages_per_month + p.max_telegram_messages_per_month),0),
			       COALESCE(SUM(u.whatsapp_sent + u.telegram_sent),0)
			FROM instansi_subscriptions s
			JOIN subscription_plans p ON p.id = s.plan_id
			LEFT JOIN subscription_usages u ON u.instansi_id = s.instansi_id AND u.period_ym = DATE_FORMAT(NOW(), '%Y-%m')
			WHERE s.status IN ('trial','active','past_due')
		`).Scan(&total, &used)
		return fiber.Map{"total": total, "used": used, "remaining": int(math.Max(0, float64(total-used)))}
	}
	var total, used int
	_ = c.db.QueryRow(`
		SELECT COALESCE(p.max_whatsapp_messages_per_month + p.max_telegram_messages_per_month,0),
		       COALESCE(u.whatsapp_sent + u.telegram_sent,0)
		FROM instansi_subscriptions s
		JOIN subscription_plans p ON p.id = s.plan_id
		LEFT JOIN subscription_usages u ON u.instansi_id = s.instansi_id AND u.period_ym = DATE_FORMAT(NOW(), '%Y-%m')
		WHERE s.instansi_id = ? AND s.status IN ('trial','active','past_due')
		ORDER BY s.id DESC LIMIT 1
	`, instansiID).Scan(&total, &used)
	return fiber.Map{"total": total, "used": used, "remaining": int(math.Max(0, float64(total-used)))}
}

func (c *DashboardController) subscriptionStatus(level string, instansiID int64) fiber.Map {
	if strings.EqualFold(level, "super_admin") {
		return fiber.Map{"status": "all_tenants", "expired_at": nil}
	}
	var status string
	var expiredAt sql.NullTime
	_ = c.db.QueryRow(`
		SELECT status, end_at
		FROM instansi_subscriptions
		WHERE instansi_id = ?
		ORDER BY id DESC LIMIT 1
	`, instansiID).Scan(&status, &expiredAt)
	var expired interface{}
	if expiredAt.Valid {
		expired = expiredAt.Time
	}
	return fiber.Map{"status": status, "expired_at": expired}
}

func (c *DashboardController) Summary(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	contactScope, contactArgs := dashboardScope(user.Level, user.InstansiID, "")
	petugasScope, petugasArgs := dashboardScope(user.Level, user.InstansiID, "")
	akunScope, akunArgs := dashboardScope(user.Level, user.InstansiID, "")
	reminderScope, reminderArgs := dashboardScope(user.Level, user.InstansiID, "")

	pending := c.countReminderStatus("pending", user.Level, user.InstansiID)
	processing := c.countReminderStatus("processing", user.Level, user.InstansiID)
	sent := c.countReminderStatus("send", user.Level, user.InstansiID)
	failed := c.countReminderStatus("failed", user.Level, user.InstansiID)
	cancelled := c.countReminderStatus("cancelled", user.Level, user.InstansiID)
	processed := sent + failed
	successRate := 0.0
	failedRate := 0.0
	if processed > 0 {
		successRate = (float64(sent) / float64(processed)) * 100
		failedRate = (float64(failed) / float64(processed)) * 100
	}
	quota := c.quota(user.Level, user.InstansiID)
	sub := c.subscriptionStatus(user.Level, user.InstansiID)

	totalInstansi := 1
	if strings.EqualFold(user.Level, "super_admin") {
		totalInstansi = c.count("instansi", "")
	}

	data := fiber.Map{
		"total_instansi":          totalInstansi,
		"total_akun":              c.count("akun", akunScope, akunArgs...),
		"total_petugas":           c.count("petugas", petugasScope, petugasArgs...),
		"total_contacts":          c.count("contacts", contactScope, contactArgs...),
		"total_reminder":          c.count("reminder", reminderScope, reminderArgs...),
		"reminder_pending":        pending,
		"reminder_processing":     processing,
		"reminder_sent":           sent,
		"reminder_failed":         failed,
		"reminder_cancelled":      cancelled,
		"success_rate":            math.Round(successRate*100) / 100,
		"failed_rate":             math.Round(failedRate*100) / 100,
		"quota_total":             quota["total"],
		"quota_used":              quota["used"],
		"quota_remaining":         quota["remaining"],
		"subscription_status":     sub["status"],
		"subscription_expired_at": sub["expired_at"],
		"worker_status":           "running_when_enabled",
		"realtime_status":         "sse_ready",
		"recent_activities":       c.recentActivities(user.Level, user.InstansiID),
		"recent_delivery_logs":    c.recentDeliveryLogs(user.Level, user.InstansiID),
		"reminder_chart":          c.chartByDay("reminder", "created_at", "status_reminder", user.Level, user.InstansiID),
		"delivery_chart":          c.chartByDay("notification_delivery_logs", "created_at", "status", user.Level, user.InstansiID),
	}
	return helper.Success(ctx, fiber.StatusOK, "Ringkasan dashboard berhasil dimuat", data)
}
