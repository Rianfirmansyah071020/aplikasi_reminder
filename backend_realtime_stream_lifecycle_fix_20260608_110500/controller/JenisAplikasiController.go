package controller

import (
	"manajemen_message/dto"
	"manajemen_message/helper"
	"manajemen_message/middleware"
	"manajemen_message/model"
	"manajemen_message/repository"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type JenisAplikasiController struct {
	repo *repository.JenisAplikasiRepository
}

func NewJenisAplikasiController(repo *repository.JenisAplikasiRepository) *JenisAplikasiController {
	return &JenisAplikasiController{repo: repo}
}

func (c *JenisAplikasiController) Create(ctx *fiber.Ctx) error {

	req, ok := ctx.Locals(middleware.BodyKey).(dto.CreateJenisAplikasiRequest)
	if !ok {
		return helper.Error(ctx, 400, "Invalid request context")
	}

	p := model.JenisAplikasi{
		NamaAplikasi: req.NamaAplikasi,
		Status:       req.Status,
	}

	if err := c.repo.Create(p); err != nil {
		return helper.Error(ctx, 500, "Gagal menyimpan data")
	}

	return helper.Success(ctx, 201, "Berhasil ditambahkan", p)
}

func (c *JenisAplikasiController) GetAll(ctx *fiber.Ctx) error {
	p := helper.ParsePagination(ctx)
	activeOnly := ctx.QueryBool("active_only") || ctx.Query("active_only") == "1"

	data, err := c.repo.GetAll(p.Limit, p.Offset, p.Search, activeOnly)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil data")
	}

	total, err := c.repo.CountAll(p.Search, activeOnly)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung data")
	}

	return helper.Success(ctx, 200, "Success", fiber.Map{
		"data": data,
		"meta": helper.PaginationMeta(p, total),
	})
}

func (c *JenisAplikasiController) GetByID(ctx *fiber.Ctx) error {

	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}

	data, found, err := c.repo.GetByID(id)
	if err != nil {
		return helper.Error(ctx, 500, "Database error")
	}

	if !found {
		return helper.Error(ctx, 404, "Data tidak ditemukan")
	}

	return helper.Success(ctx, 200, "Success", data)
}

func (c *JenisAplikasiController) Update(ctx *fiber.Ctx) error {

	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}

	req, ok := ctx.Locals(middleware.BodyKey).(dto.UpdateJenisAplikasiRequest)
	if !ok {
		return helper.Error(ctx, 400, "Invalid request context")
	}

	p := model.JenisAplikasi{Status: -1}

	if req.NamaAplikasi != "" {
		p.NamaAplikasi = req.NamaAplikasi
	}

	if req.Status != nil {
		p.Status = *req.Status
	}

	if err := c.repo.Update(id, p); err != nil {
		return helper.Error(ctx, 500, "Gagal update")
	}

	return helper.Success(ctx, 200, "Berhasil update", p)
}

func (c *JenisAplikasiController) Delete(ctx *fiber.Ctx) error {

	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}

	if err := c.repo.Delete(id); err != nil {
		return helper.Error(ctx, 500, "Gagal delete")
	}

	return helper.Success(ctx, 200, "Berhasil dihapus", id)
}
