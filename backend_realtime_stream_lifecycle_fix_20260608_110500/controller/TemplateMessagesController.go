package controller

import (
	"manajemen_message/dto"
	"manajemen_message/helper"
	"manajemen_message/middleware"
	"manajemen_message/model"
	"manajemen_message/repository"
	"manajemen_message/utils"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type TemplateMessagesController struct {
	repo *repository.TemplateMessageRepository
}

func NewTemplateMessagesController(
	repo *repository.TemplateMessageRepository,
) *TemplateMessagesController {

	return &TemplateMessagesController{
		repo: repo,
	}
}

// ========================
// CREATE
// ========================

func (c *TemplateMessagesController) Create(
	ctx *fiber.Ctx,
) error {

	// ========================
	// GET USER JWT
	// ========================
	user := ctx.Locals("user").(*utils.Claims)

	// ========================
	// GET VALIDATED BODY
	// ========================
	req, ok := ctx.Locals(
		middleware.BodyKey,
	).(dto.CreateTemplateMessageRequest)

	if !ok {
		return helper.Error(ctx, 400, "invalid request")
	}

	available, err := c.repo.IsJenisTemplateAvailable(user.Level, user.InstansiID, req.IDJenisTemplate)
	if err != nil {
		return helper.Error(ctx, 500, "gagal validasi jenis template")
	}
	if !available {
		return helper.Error(ctx, 404, "jenis template tidak ditemukan, tidak aktif, atau bukan milik instansi login")
	}

	// ========================
	// CHECK EXIST
	// ========================
	exists, err := c.repo.IsExistByJenisTemplateID(
		user.InstansiID,
		req.IDJenisTemplate,
	)

	if err != nil {
		return helper.Error(
			ctx,
			500,
			"gagal validasi template",
		)
	}

	if exists {
		return helper.Error(
			ctx,
			409,
			"template sudah terdaftar",
		)
	}

	// ========================
	// MAPPING
	// ========================
	template := model.TemplateMessage{
		InstansiID:      user.InstansiID,
		IDJenisTemplate: req.IDJenisTemplate,
		Message:         req.Message,
		Status:          req.Status,
	}

	// ========================
	// INSERT
	// ========================
	if err := c.repo.Create(template); err != nil {
		return helper.Error(
			ctx,
			500,
			"gagal menambahkan data",
		)
	}

	return helper.Success(
		ctx,
		201,
		"data berhasil ditambahkan",
		template,
	)
}

// ========================
// GET ALL
// ========================

func (c *TemplateMessagesController) GetAll(
	ctx *fiber.Ctx,
) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	p.Search = strings.ToLower(p.Search)

	data, err := c.repo.GetAll(
		user.Level,
		user.InstansiID,
		p.Limit,
		p.Offset,
		p.Search,
	)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil data")
	}

	total, err := c.repo.CountAll(user.Level, user.InstansiID, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal menghitung data")
	}

	return helper.Success(ctx, 200, "success", fiber.Map{
		"data": data,
		"meta": helper.PaginationMeta(p, total),
	})
}

// ========================
// GET BY ID
// ========================

func (c *TemplateMessagesController) GetByID(
	ctx *fiber.Ctx,
) error {

	user := ctx.Locals("user").(*utils.Claims)

	id, err := strconv.ParseInt(
		ctx.Params("id"),
		10,
		64,
	)

	if err != nil {
		return helper.Error(ctx, 400, "invalid id")
	}

	data, found, err := c.repo.GetByID(
		user.Level,
		user.InstansiID,
		id,
	)

	if err != nil {
		return helper.Error(ctx, 500, "database error")
	}

	if !found {
		return helper.Error(
			ctx,
			404,
			"data tidak ditemukan",
		)
	}

	return helper.Success(ctx, 200, "success", data)
}

// ========================
// UPDATE
// ========================

func (c *TemplateMessagesController) Update(
	ctx *fiber.Ctx,
) error {

	user := ctx.Locals("user").(*utils.Claims)

	id, err := strconv.ParseInt(
		ctx.Params("id"),
		10,
		64,
	)

	if err != nil {
		return helper.Error(ctx, 400, "invalid id")
	}

	req, ok := ctx.Locals(
		middleware.BodyKey,
	).(dto.UpdateTemplateMessageRequest)

	if !ok {
		return helper.Error(ctx, 400, "invalid request")
	}

	existing, found, err := c.repo.GetByID(
		user.Level,
		user.InstansiID,
		id,
	)

	if err != nil {
		return helper.Error(ctx, 500, "database error")
	}

	if !found {
		return helper.Error(
			ctx,
			404,
			"data tidak ditemukan",
		)
	}

	// ========================
	// PARTIAL UPDATE
	// ========================

	if req.IDJenisTemplate != nil {
		available, err := c.repo.IsJenisTemplateAvailable(user.Level, user.InstansiID, *req.IDJenisTemplate)
		if err != nil {
			return helper.Error(ctx, 500, "gagal validasi jenis template")
		}
		if !available {
			return helper.Error(ctx, 404, "jenis template tidak ditemukan, tidak aktif, atau bukan milik instansi login")
		}
		existing.IDJenisTemplate = *req.IDJenisTemplate
	}

	if req.Message != "" {
		existing.Message = req.Message
	}

	if req.Status != nil {
		existing.Status = *req.Status
	}

	// ========================
	// UPDATE
	// ========================

	if err := c.repo.Update(
		user.Level,
		user.InstansiID,
		id,
		existing,
	); err != nil {

		return helper.Error(
			ctx,
			500,
			"gagal update data",
		)
	}

	return helper.Success(
		ctx,
		200,
		"data berhasil diupdate",
		existing,
	)
}

// ========================
// DELETE
// ========================

func (c *TemplateMessagesController) Delete(
	ctx *fiber.Ctx,
) error {

	user := ctx.Locals("user").(*utils.Claims)

	id, err := strconv.ParseInt(
		ctx.Params("id"),
		10,
		64,
	)

	if err != nil {
		return helper.Error(ctx, 400, "invalid id")
	}

	if err := c.repo.Delete(
		user.Level,
		user.InstansiID,
		id,
	); err != nil {

		return helper.Error(
			ctx,
			500,
			"gagal menghapus data",
		)
	}

	return helper.Success(
		ctx,
		200,
		"data berhasil dihapus",
		nil,
	)
}

// ========================
// GET BY TYPE
// ========================

func (c *TemplateMessagesController) GetByType(
	ctx *fiber.Ctx,
) error {

	user := ctx.Locals("user").(*utils.Claims)

	idJenis, err := strconv.ParseInt(
		ctx.Query("type"),
		10,
		64,
	)

	if err != nil {
		return helper.Error(
			ctx,
			400,
			"type harus angka",
		)
	}

	data, err := c.repo.GetByJenisTemplateID(
		user.Level,
		user.InstansiID,
		idJenis,
	)

	if err != nil {
		return helper.Error(
			ctx,
			404,
			"template tidak ditemukan",
		)
	}

	return helper.Success(
		ctx,
		200,
		"success",
		data,
	)
}
