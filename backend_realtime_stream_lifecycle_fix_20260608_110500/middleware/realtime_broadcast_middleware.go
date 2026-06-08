package middleware

import (
	"manajemen_message/service"
	"manajemen_message/utils"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func RealtimeBroadcastMiddleware(hub *service.EventHub) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		err := ctx.Next()
		if err != nil || hub == nil {
			return err
		}
		method := ctx.Method()
		if method != fiber.MethodPost && method != fiber.MethodPut && method != fiber.MethodPatch && method != fiber.MethodDelete {
			return nil
		}
		if ctx.Response().StatusCode() >= 400 {
			return nil
		}
		claims, ok := ctx.Locals("user").(*utils.Claims)
		if !ok || claims == nil {
			return nil
		}
		instansiScope := realtimeScopeFromRequest(ctx, claims)
		hub.Broadcast(instansiScope, eventNameFromRequest(ctx), fiber.Map{
			"method":    method,
			"path":      ctx.Path(),
			"status":    ctx.Response().StatusCode(),
			"record_id": recordIDFromRequest(ctx),
		})
		return nil
	}
}

func recordIDFromRequest(ctx *fiber.Ctx) interface{} {
	for _, key := range []string{"id", "role_id", "akun_id"} {
		if raw := strings.TrimSpace(ctx.Params(key)); raw != "" {
			if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
				return id
			}
			return raw
		}
	}
	return nil
}

func eventNameFromRequest(ctx *fiber.Ctx) string {
	path := strings.Trim(ctx.Path(), "/")
	parts := strings.Split(path, "/")
	module := "app"
	if len(parts) >= 2 && parts[0] == "api" {
		module = normalizeModuleFromPath(parts[1])
		if module == "subscription" && len(parts) >= 3 && strings.HasPrefix(parts[2], "payment") {
			module = "payment"
		}
		if module == "access" && len(parts) >= 3 {
			switch parts[2] {
			case "roles", "role-permissions":
				module = "role"
			case "permissions":
				module = "permission"
			case "account-roles":
				module = "akun"
			}
		}
	}
	action := strings.ToLower(ctx.Method())
	suffix := lastActionFromPath(parts)
	switch ctx.Method() {
	case fiber.MethodPost:
		action = "created"
		if suffix == "retry" {
			action = "retry"
		} else if suffix == "cancel" {
			action = "cancelled"
		} else if suffix == "verify" {
			action = "verified"
		} else if strings.Contains(path, "payment-proof") {
			action = "created"
			module = "payment"
		}
	case fiber.MethodPut, fiber.MethodPatch:
		action = "updated"
	case fiber.MethodDelete:
		action = "deleted"
	}
	return module + "." + action
}

func lastActionFromPath(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(parts[len(parts)-1]))
}

func normalizeModuleFromPath(module string) string {
	switch strings.ToLower(strings.TrimSpace(module)) {
	case "contact", "contacts":
		return "contacts"
	case "reminder", "reminders":
		return "reminder"
	case "template_message", "template-message", "template-messages":
		return "template_message"
	case "jenis_aplikasi", "jenis-aplikasi":
		return "jenis_aplikasi"
	case "jenis_template", "jenis-template":
		return "jenis_template"
	case "delivery-logs", "delivery_log", "notification_delivery_logs":
		return "delivery_log"
	case "audit-logs", "audit_log", "audit_logs":
		return "audit_log"
	case "setting", "settings":
		return "settings"
	case "payments", "payment":
		return "payment"
	case "subscriptions", "subscription":
		return "subscription"
	case "roles", "role":
		return "role"
	case "permissions", "permission":
		return "permission"
	default:
		return strings.ReplaceAll(module, "-", "_")
	}
}

func realtimeScopeFromRequest(ctx *fiber.Ctx, claims *utils.Claims) int64 {
	if claims == nil {
		return 0
	}
	path := strings.ToLower(strings.Trim(ctx.Path(), "/"))
	if strings.EqualFold(claims.Level, "super_admin") {
		globalPrefixes := []string{
			"api/instansi",
			"api/settings",
			"api/setting",
			"api/access",
			"api/roles",
			"api/permissions",
			"api/jenis_aplikasi",
			"api/jenis-aplikasi",
			"api/jenis_template",
			"api/jenis-template",
			"api/subscription",
			"api/payments",
		}
		for _, prefix := range globalPrefixes {
			if strings.HasPrefix(path, prefix) {
				return 0
			}
		}
	}
	return claims.InstansiID
}
