package controller

import (
	"database/sql"
	"fmt"
	"manajemen_message/helper"
	"manajemen_message/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type OptionsController struct {
	db *sql.DB
}

type OptionItem struct {
	Value       int64                  `json:"value"`
	Label       string                 `json:"label"`
	Description string                 `json:"description,omitempty"`
	Badge       string                 `json:"badge,omitempty"`
	Disabled    bool                   `json:"disabled"`
	Meta        map[string]interface{} `json:"meta,omitempty"`
}

func NewOptionsController(db *sql.DB) *OptionsController {
	return &OptionsController{db: db}
}

func optionBadge(status int64) string {
	if status == 1 {
		return "Aktif"
	}
	return "Nonaktif"
}

func selectedID(ctx *fiber.Ctx) int64 {
	return int64(ctx.QueryInt("selected_id", 0))
}

func searchLike(ctx *fiber.Ctx) string {
	return "%" + strings.TrimSpace(ctx.Query("search", "")) + "%"
}

func (o *OptionsController) send(ctx *fiber.Ctx, message string, data []OptionItem) error {
	if data == nil {
		data = []OptionItem{}
	}
	return helper.Success(ctx, fiber.StatusOK, message, data)
}

func (o *OptionsController) Instansi(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	selected := selectedID(ctx)
	activeOnly := ctx.QueryBool("active_only", true)
	query := `
		SELECT id, nama_instansi, COALESCE(telepon_instansi, ''), status
		FROM instansi
		WHERE (nama_instansi LIKE ? OR COALESCE(telepon_instansi, '') LIKE ?)
	`
	args := []interface{}{searchLike(ctx), searchLike(ctx)}
	if !strings.EqualFold(user.Level, "super_admin") {
		query += ` AND id = ?`
		args = append(args, user.InstansiID)
	}
	if activeOnly {
		query += ` AND (status = 1 OR id = ?)`
		args = append(args, selected)
	}
	query += ` ORDER BY status DESC, nama_instansi ASC LIMIT 50`
	return o.querySimple(ctx, query, args, "Options instansi berhasil diambil", func(value int64, label, desc string, status int64) OptionItem {
		return OptionItem{Value: value, Label: label, Description: desc, Badge: optionBadge(status), Disabled: status != 1, Meta: map[string]interface{}{"status": status}}
	})
}

func (o *OptionsController) Contacts(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	selected := selectedID(ctx)
	activeOnly := ctx.QueryBool("active_only", false)
	query := `
		SELECT c.id, c.name, CONCAT('Identifier: ', c.identifier, ' • WA: ', c.phone), c.status
		FROM contacts c
		WHERE (c.name LIKE ? OR c.identifier LIKE ? OR c.phone LIKE ? OR COALESCE(c.chat_id, '') LIKE ?)
	`
	like := searchLike(ctx)
	args := []interface{}{like, like, like, like}
	if !strings.EqualFold(user.Level, "super_admin") {
		query += ` AND c.instansi_id = ?`
		args = append(args, user.InstansiID)
	}
	if activeOnly {
		query += ` AND (c.status = 1 OR c.id = ?)`
		args = append(args, selected)
	}
	query += ` ORDER BY c.status DESC, c.name ASC LIMIT 50`
	return o.querySimple(ctx, query, args, "Options contacts berhasil diambil", func(value int64, label, desc string, status int64) OptionItem {
		return OptionItem{Value: value, Label: label, Description: desc, Badge: optionBadge(status), Disabled: activeOnly && status != 1 && value != selected, Meta: map[string]interface{}{"status": status}}
	})
}

func (o *OptionsController) Petugas(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	selected := selectedID(ctx)
	activeOnly := ctx.QueryBool("active_only", true)
	availableAccount := ctx.QueryBool("available_account", false)
	query := `
		SELECT p.id, p.nama_petugas, CONCAT('NIK: ', p.nik_petugas, ' • Telp: ', p.telepon_petugas), p.status_petugas
		FROM petugas p
		WHERE (p.nama_petugas LIKE ? OR p.nik_petugas LIKE ? OR p.telepon_petugas LIKE ?)
	`
	like := searchLike(ctx)
	args := []interface{}{like, like, like}
	if !strings.EqualFold(user.Level, "super_admin") {
		query += ` AND p.instansi_id = ?`
		args = append(args, user.InstansiID)
	}
	if activeOnly {
		query += ` AND (p.status_petugas = 1 OR p.id = ?)`
		args = append(args, selected)
	}
	if availableAccount {
		query += ` AND (p.id = ? OR NOT EXISTS (SELECT 1 FROM akun a WHERE a.id_petugas = p.id))`
		args = append(args, selected)
	}
	query += ` ORDER BY p.status_petugas DESC, p.nama_petugas ASC LIMIT 50`
	return o.querySimple(ctx, query, args, "Options petugas berhasil diambil", func(value int64, label, desc string, status int64) OptionItem {
		return OptionItem{Value: value, Label: label, Description: desc, Badge: optionBadge(status), Disabled: activeOnly && status != 1 && value != selected, Meta: map[string]interface{}{"status": status}}
	})
}

func (o *OptionsController) Akun(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	query := `
		SELECT a.id, a.username, COALESCE(p.nama_petugas, ''), 1 AS status
		FROM akun a
		LEFT JOIN petugas p ON p.id = a.id_petugas
		WHERE (a.username LIKE ? OR COALESCE(p.nama_petugas, '') LIKE ?)
	`
	like := searchLike(ctx)
	args := []interface{}{like, like}
	if !strings.EqualFold(user.Level, "super_admin") {
		query += ` AND a.instansi_id = ?`
		args = append(args, user.InstansiID)
	}
	query += ` ORDER BY a.username ASC LIMIT 50`
	return o.querySimple(ctx, query, args, "Options akun berhasil diambil", func(value int64, label, desc string, status int64) OptionItem {
		return OptionItem{Value: value, Label: label, Description: desc, Badge: "Aktif", Disabled: false}
	})
}

func (o *OptionsController) JenisTemplate(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	selected := selectedID(ctx)
	activeOnly := ctx.QueryBool("active_only", false)
	query := `SELECT id, nama_template, CONCAT('Template instansi #', instansi_id), status FROM jenis_template WHERE nama_template LIKE ?`
	args := []interface{}{searchLike(ctx)}
	if !strings.EqualFold(user.Level, "super_admin") {
		query += ` AND instansi_id = ?`
		args = append(args, user.InstansiID)
	}
	if activeOnly {
		query += ` AND (status = 1 OR id = ?)`
		args = append(args, selected)
	}
	query += ` ORDER BY status DESC, nama_template ASC LIMIT 50`
	return o.querySimple(ctx, query, args, "Options jenis template berhasil diambil", func(value int64, label, desc string, status int64) OptionItem {
		return OptionItem{Value: value, Label: label, Description: desc, Badge: optionBadge(status), Disabled: activeOnly && status != 1 && value != selected, Meta: map[string]interface{}{"status": status}}
	})
}

func (o *OptionsController) JenisAplikasi(ctx *fiber.Ctx) error {
	selected := selectedID(ctx)
	activeOnly := ctx.QueryBool("active_only", false)
	query := `SELECT id, nama_aplikasi, 'Channel aplikasi', status FROM jenis_aplikasi WHERE nama_aplikasi LIKE ?`
	args := []interface{}{searchLike(ctx)}
	if activeOnly {
		query += ` AND (status = 1 OR id = ?)`
		args = append(args, selected)
	}
	query += ` ORDER BY status DESC, nama_aplikasi ASC LIMIT 50`
	return o.querySimple(ctx, query, args, "Options jenis aplikasi berhasil diambil", func(value int64, label, desc string, status int64) OptionItem {
		return OptionItem{Value: value, Label: label, Description: desc, Badge: optionBadge(status), Disabled: activeOnly && status != 1 && value != selected, Meta: map[string]interface{}{"status": status}}
	})
}

func (o *OptionsController) Roles(ctx *fiber.Ctx) error {
	query := `SELECT id, name, CONCAT(code, ' • ', scope), is_active FROM roles WHERE (name LIKE ? OR code LIKE ? OR scope LIKE ?) ORDER BY is_system DESC, scope ASC, name ASC LIMIT 100`
	like := searchLike(ctx)
	return o.querySimple(ctx, query, []interface{}{like, like, like}, "Options roles berhasil diambil", func(value int64, label, desc string, status int64) OptionItem {
		return OptionItem{Value: value, Label: label, Description: desc, Badge: optionBadge(status), Disabled: status != 1, Meta: map[string]interface{}{"status": status}}
	})
}

func (o *OptionsController) Permissions(ctx *fiber.Ctx) error {
	query := `SELECT id, name, CONCAT(code, ' • ', module, '.', action), 1 AS status FROM permissions WHERE (name LIKE ? OR code LIKE ? OR module LIKE ? OR action LIKE ?) ORDER BY module ASC, action ASC LIMIT 200`
	like := searchLike(ctx)
	return o.querySimple(ctx, query, []interface{}{like, like, like, like}, "Options permissions berhasil diambil", func(value int64, label, desc string, status int64) OptionItem {
		return OptionItem{Value: value, Label: label, Description: desc, Badge: "Aktif", Disabled: false}
	})
}

func (o *OptionsController) SubscriptionPlans(ctx *fiber.Ctx) error {
	selected := selectedID(ctx)
	activeOnly := ctx.QueryBool("active_only", true)
	query := `SELECT id, name, CONCAT(code, ' • Rp ', FORMAT(price_monthly, 0), '/bulan'), status FROM subscription_plans WHERE (name LIKE ? OR code LIKE ?)`
	like := searchLike(ctx)
	args := []interface{}{like, like}
	if activeOnly {
		query += ` AND (status = 1 OR id = ?)`
		args = append(args, selected)
	}
	query += ` ORDER BY status DESC, price_monthly ASC, name ASC LIMIT 50`
	return o.querySimple(ctx, query, args, "Options subscription plans berhasil diambil", func(value int64, label, desc string, status int64) OptionItem {
		return OptionItem{Value: value, Label: label, Description: desc, Badge: optionBadge(status), Disabled: activeOnly && status != 1 && value != selected, Meta: map[string]interface{}{"status": status}}
	})
}

func (o *OptionsController) querySimple(ctx *fiber.Ctx, query string, args []interface{}, message string, mapper func(value int64, label, desc string, status int64) OptionItem) error {
	rows, err := o.db.Query(query, args...)
	if err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, fmt.Sprintf("Gagal mengambil options: %s", err.Error()))
	}
	defer rows.Close()

	items := make([]OptionItem, 0)
	for rows.Next() {
		var value int64
		var label sql.NullString
		var desc sql.NullString
		var status sql.NullInt64
		if err := rows.Scan(&value, &label, &desc, &status); err != nil {
			return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal membaca options")
		}
		items = append(items, mapper(value, label.String, desc.String, status.Int64))
	}
	if err := rows.Err(); err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal membaca options")
	}
	return o.send(ctx, message, items)
}
