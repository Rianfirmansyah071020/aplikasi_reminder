package controller

import (
	"database/sql"
	"strings"
	"time"

	"manajemen_message/helper"
	"manajemen_message/utils"

	"github.com/gofiber/fiber/v2"
)

type LogController struct{ db *sql.DB }

func NewLogController(db *sql.DB) *LogController { return &LogController{db: db} }

func (c *LogController) AuditLogs(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	module := strings.TrimSpace(ctx.Query("module"))
	action := strings.TrimSpace(ctx.Query("action"))
	where := " WHERE 1=1"
	args := []interface{}{}
	if !strings.EqualFold(user.Level, "super_admin") {
		where += " AND (instansi_id IS NULL OR instansi_id = ?)"
		args = append(args, user.InstansiID)
	}
	if module != "" {
		where += " AND entity = ?"
		args = append(args, module)
	}
	if action != "" {
		where += " AND action LIKE ?"
		args = append(args, "%"+action+"%")
	}
	if p.Search != "" {
		where += " AND (action LIKE ? OR entity LIKE ? OR ip_address LIKE ? OR user_agent LIKE ?)"
		like := "%" + p.Search + "%"
		args = append(args, like, like, like, like)
	}
	var total int
	_ = c.db.QueryRow("SELECT COUNT(*) FROM audit_logs"+where, args...).Scan(&total)
	rows, err := c.db.Query(`
		SELECT id, instansi_id, user_id, IFNULL(action,''), IFNULL(entity,''), IFNULL(entity_id,''), IFNULL(ip_address,''), IFNULL(user_agent,''), IFNULL(request_id,''), IFNULL(duration_ms,0), created_at
		FROM audit_logs`+where+`
		ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?
	`, append(args, p.Limit, p.Offset)...)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil audit log")
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id int64
		var instansiID, userID sql.NullInt64
		var action, entity, entityID, ip, ua, rid string
		var duration int64
		var createdAt time.Time
		if rows.Scan(&id, &instansiID, &userID, &action, &entity, &entityID, &ip, &ua, &rid, &duration, &createdAt) == nil {
			items = append(items, fiber.Map{"id": id, "instansi_id": instansiID.Int64, "user_id": userID.Int64, "action": action, "module": entity, "entity_id": entityID, "ip_address": ip, "user_agent": ua, "request_id": rid, "duration_ms": duration, "created_at": createdAt})
		}
	}
	return helper.Success(ctx, 200, "Audit log berhasil dimuat", fiber.Map{"data": items, "meta": helper.PaginationMeta(p, total)})
}
