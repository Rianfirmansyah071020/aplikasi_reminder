package controller

import (
	"encoding/json"
	"manajemen_message/dto"
	"manajemen_message/helper"
	"manajemen_message/middleware"
	"manajemen_message/repository"
	"manajemen_message/utils"

	"github.com/gofiber/fiber/v2"
)

type SettingsController struct{ repo *repository.SettingRepository }

func NewSettingsController(repo *repository.SettingRepository) *SettingsController {
	return &SettingsController{repo: repo}
}

func (c *SettingsController) GetAll(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	data, err := c.repo.GetAll(user.Level, user.InstansiID, p.Limit, p.Offset, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil konfigurasi")
	}
	total, err := c.repo.CountAll(user.Level, user.InstansiID, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal menghitung konfigurasi")
	}
	return helper.Success(ctx, 200, "success", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *SettingsController) Runtime(ctx *fiber.Ctx) error {
	if user, ok := ctx.Locals("user").(*utils.Claims); ok && user != nil {
		return helper.Success(ctx, 200, "success", c.repo.GetRuntimeSettingsForInstansi(user.InstansiID))
	}
	return helper.Success(ctx, 200, "success", c.repo.GetRuntimeSettings())
}

func (c *SettingsController) Upsert(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	req, ok := ctx.Locals(middleware.BodyKey).(dto.UpsertSettingRequest)
	if !ok {
		return helper.Error(ctx, 400, "invalid request body")
	}

	instansiID := req.InstansiID
	if user.Level != "super_admin" || req.UseTenantScope {
		instansiID = &user.InstansiID
	}

	if req.SettingValue == "" {
		req.SettingValue = "{}"
	}
	if !json.Valid([]byte(req.SettingValue)) {
		return helper.Error(ctx, 400, "setting_value harus JSON valid")
	}
	if err := c.repo.Upsert(instansiID, req.SettingKey, req.SettingValue, req.ValueText); err != nil {
		return helper.Error(ctx, 500, "gagal menyimpan konfigurasi")
	}
	return helper.Success(ctx, 200, "konfigurasi berhasil disimpan", nil)
}
