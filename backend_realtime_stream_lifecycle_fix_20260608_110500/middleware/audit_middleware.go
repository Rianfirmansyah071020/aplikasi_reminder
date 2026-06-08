package middleware

import (
	"database/sql"
	"fmt"
	"manajemen_message/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func AuditMiddleware(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		method := c.Method()
		if db == nil || method == fiber.MethodGet || method == fiber.MethodOptions || c.Response().StatusCode() >= 400 {
			return err
		}

		var userID interface{}
		var instansiID interface{}
		if claims, ok := c.Locals("user").(*utils.Claims); ok && claims != nil {
			userID = claims.UserID
			instansiID = claims.InstansiID
		}

		action := strings.ToLower(method) + " " + c.Path()
		_, _ = db.Exec(`
			INSERT INTO audit_logs (instansi_id, user_id, action, entity, entity_id, ip_address, user_agent, request_id, duration_ms, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
		`, instansiID, userID, action, pathEntity(c.Path()), c.Params("id"), c.IP(), c.Get("User-Agent"), fmt.Sprint(c.Locals("requestid")), time.Since(start).Milliseconds())
		return err
	}
}

func pathEntity(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 2 && parts[0] == "api" {
		return parts[1]
	}
	if len(parts) > 0 {
		return parts[0]
	}
	return "unknown"
}
