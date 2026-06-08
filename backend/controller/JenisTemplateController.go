package controller

import (
	"manajemen_message/dto"
	"manajemen_message/helper"
	"manajemen_message/model"
	"manajemen_message/repository"
	"manajemen_message/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type JenisTemplateController struct {
	repo *repository.JenisTemplateRepository
}

func NewJenisTemplateController(
	repo *repository.JenisTemplateRepository,
) *JenisTemplateController {

	return &JenisTemplateController{
		repo: repo,
	}
}

// CREATE
func (c *JenisTemplateController) Create(
	ctx *fiber.Ctx,
) error {

	// =========================
	// AMBIL USER JWT
	// =========================
	user := ctx.Locals("user").(*utils.Claims)

	// =========================
	// PARSE BODY
	// =========================
	var req dto.CreateJenisTemplateRequest

	if err := ctx.BodyParser(&req); err != nil {
		return helper.Error(ctx, 400, "Invalid request body")
	}

	// =========================
	// INSTANSI ID
	// =========================
	instansiID := user.InstansiID

	// =========================
	// MAPPING
	// =========================
	data := model.JenisTemplate{
		InstansiID:   instansiID,
		NamaTemplate: req.NamaTemplate,
		Status:       req.Status,
	}

	// =========================
	// INSERT
	// =========================
	if err := c.repo.Create(data); err != nil {
		return helper.Error(ctx, 500, "Gagal menyimpan data")
	}

	return helper.Success(
		ctx,
		201,
		"Jenis template berhasil dibuat",
		nil,
	)
}

// GET ALL
func (c *JenisTemplateController) GetAll(
	ctx *fiber.Ctx,
) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	activeOnly := ctx.QueryBool("active_only") || ctx.Query("active_only") == "1"

	data, err := c.repo.GetAll(
		user.Level,
		user.InstansiID,
		p.Limit,
		p.Offset,
		p.Search,
		activeOnly,
	)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil data")
	}

	total, err := c.repo.CountAll(user.Level, user.InstansiID, p.Search, activeOnly)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung data")
	}

	return helper.Success(ctx, 200, "Success", fiber.Map{
		"data": data,
		"meta": helper.PaginationMeta(p, total),
	})
}

// GET BY ID
func (c *JenisTemplateController) GetByID(
	ctx *fiber.Ctx,
) error {

	// =========================
	// AMBIL USER JWT
	// =========================
	user := ctx.Locals("user").(*utils.Claims)

	id, err := strconv.ParseInt(
		ctx.Params("id"),
		10,
		64,
	)

	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}

	data, found, err := c.repo.GetByID(
		user.Level,
		user.InstansiID,
		id,
	)

	if err != nil {
		return helper.Error(ctx, 500, "Database error")
	}

	if !found {
		return helper.Error(ctx, 404, "Data tidak ditemukan")
	}

	return helper.Success(ctx, 200, "Success", data)
}

// UPDATE
func (c *JenisTemplateController) Update(
	ctx *fiber.Ctx,
) error {

	user := ctx.Locals("user").(*utils.Claims)

	id, err := strconv.ParseInt(
		ctx.Params("id"),
		10,
		64,
	)

	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}

	var req dto.UpdateJenisTemplateRequest

	if err := ctx.BodyParser(&req); err != nil {
		return helper.Error(ctx, 400, "Invalid request body")
	}

	data := model.JenisTemplate{Status: -1}

	if req.NamaTemplate != nil {
		data.NamaTemplate = *req.NamaTemplate
	}

	if req.Status != nil {
		data.Status = *req.Status
	}

	if err := c.repo.Update(user.Level, user.InstansiID, id, data); err != nil {
		return helper.Error(ctx, 500, "Gagal update data")
	}

	return helper.Success(
		ctx,
		200,
		"Jenis template berhasil diupdate",
		nil,
	)
}

// DELETE
func (c *JenisTemplateController) Delete(
	ctx *fiber.Ctx,
) error {

	user := ctx.Locals("user").(*utils.Claims)

	id, err := strconv.ParseInt(
		ctx.Params("id"),
		10,
		64,
	)

	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}

	if err := c.repo.Delete(user.Level, user.InstansiID, id); err != nil {
		return helper.Error(ctx, 500, "Gagal delete data")
	}

	return helper.Success(
		ctx,
		200,
		"Jenis template berhasil dihapus",
		nil,
	)
}
