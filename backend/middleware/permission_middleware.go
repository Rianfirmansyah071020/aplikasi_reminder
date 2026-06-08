package middleware

import (
	"database/sql"
	"manajemen_message/helper"
	"manajemen_message/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

var permissionAliases = map[string][]string{
	"dashboard.view":           {"dashboard.view", "dashboard.read"},
	"system_status.view":       {"system_status.view", "dashboard.view", "dashboard.read"},
	"settings.list":            {"settings.list", "settings.view", "settings.manage"},
	"settings.update":          {"settings.update", "settings.manage"},
	"role.list":                {"role.list", "role.manage"},
	"role.detail":              {"role.detail", "role.list", "role.manage"},
	"role.create":              {"role.create", "role.manage"},
	"role.update":              {"role.update", "role.manage"},
	"role.delete":              {"role.delete", "role.manage"},
	"role.assign_permission":   {"role.assign_permission", "role.manage"},
	"akun.assign_role":         {"akun.assign_role", "akun.manage", "role.assign_permission", "role.manage"},
	"petugas.list":             {"petugas.list", "petugas.manage"},
	"petugas.detail":           {"petugas.detail", "petugas.list", "petugas.manage"},
	"petugas.create":           {"petugas.create", "petugas.manage"},
	"petugas.update":           {"petugas.update", "petugas.manage"},
	"petugas.delete":           {"petugas.delete", "petugas.manage"},
	"reminder.list":            {"reminder.list", "reminder.manage"},
	"reminder.detail":          {"reminder.detail", "reminder.list", "reminder.manage"},
	"reminder.create":          {"reminder.create", "reminder.manage"},
	"reminder.update":          {"reminder.update", "reminder.manage"},
	"reminder.delete":          {"reminder.delete", "reminder.manage"},
	"reminder.cancel":          {"reminder.cancel", "reminder.update", "reminder.manage"},
	"reminder.retry":           {"reminder.retry", "reminder.update", "reminder.manage"},
	"delivery_logs.view":       {"delivery_logs.view", "reminder.monitor"},
	"audit_logs.view":          {"audit_logs.view", "audit.list", "audit.detail"},
	"contacts.view":            {"contacts.view", "contact.list", "contact.detail"},
	"contacts.create":          {"contacts.create", "contact.create"},
	"contacts.update":          {"contacts.update", "contact.update"},
	"contacts.delete":          {"contacts.delete", "contact.delete"},
	"contacts.import":          {"contacts.import", "contact.import"},
	"contacts.export":          {"contacts.export", "contact.export"},
	"contact.list":             {"contacts.view", "contact.list"},
	"contact.detail":           {"contacts.view", "contact.detail", "contact.list"},
	"contact.create":           {"contacts.create", "contact.create"},
	"contact.update":           {"contacts.update", "contact.update"},
	"contact.delete":           {"contacts.delete", "contact.delete"},
	"template_messages.view":   {"template_messages.view", "template.list", "template.detail"},
	"template_messages.create": {"template_messages.create", "template.create"},
	"template_messages.update": {"template_messages.update", "template.update"},
	"template_messages.delete": {"template_messages.delete", "template.delete"},
	"template.list":            {"template_messages.view", "template.list"},
	"template.detail":          {"template_messages.view", "template.detail", "template.list"},
	"template.create":          {"template_messages.create", "template.create"},
	"template.update":          {"template_messages.update", "template.update"},
	"template.delete":          {"template_messages.delete", "template.delete"},
}

func permissionCandidates(permissionCode string) []string {
	permissionCode = strings.TrimSpace(permissionCode)
	if permissionCode == "" {
		return []string{""}
	}
	if aliases, ok := permissionAliases[permissionCode]; ok {
		return aliases
	}
	return []string{permissionCode}
}

func PermissionMiddleware(db *sql.DB, permissionCode string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals("user").(*utils.Claims)
		if !ok || claims == nil {
			return helper.Error(c, fiber.StatusUnauthorized, "Sesi tidak valid atau sudah berakhir. Silakan login ulang.")
		}
		if claims.Level == "super_admin" || permissionCode == "" {
			return c.Next()
		}

		codes := permissionCandidates(permissionCode)
		placeholders := strings.TrimRight(strings.Repeat("?,", len(codes)), ",")
		argsDenied := []interface{}{claims.UserID}
		for _, code := range codes {
			argsDenied = append(argsDenied, code)
		}

		var denied int
		err := db.QueryRow(`
			SELECT COUNT(*)
			FROM akun_permission_overrides o
			JOIN permissions p ON p.id = o.permission_id
			WHERE o.akun_id = ? AND p.code IN (`+placeholders+`) AND o.effect = 'deny'
		`, argsDenied...).Scan(&denied)
		if err == nil && denied > 0 {
			return helper.Error(c, fiber.StatusForbidden, "Akses ditolak oleh override permission user.")
		}

		argsAllowed := []interface{}{}
		for _, code := range codes {
			argsAllowed = append(argsAllowed, code)
		}
		argsAllowed = append(argsAllowed, claims.UserID, claims.UserID)

		var allowed int
		err = db.QueryRow(`
			SELECT COUNT(*)
			FROM permissions p
			WHERE p.code IN (`+placeholders+`)
			AND (
				EXISTS (
					SELECT 1
					FROM akun_role_assignments ar
					JOIN role_permissions rp ON rp.role_id = ar.role_id
					WHERE ar.akun_id = ? AND rp.permission_id = p.id
				)
				OR EXISTS (
					SELECT 1
					FROM akun_permission_overrides o
					WHERE o.akun_id = ? AND o.permission_id = p.id AND o.effect = 'allow'
				)
			)
		`, argsAllowed...).Scan(&allowed)
		if err != nil || allowed == 0 {
			return helper.Error(c, fiber.StatusForbidden, "Anda tidak memiliki permission: "+permissionCode)
		}
		return c.Next()
	}
}
