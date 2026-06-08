package controller

import (
	"manajemen_message/dto"
	"manajemen_message/helper"
	"manajemen_message/middleware"
	"manajemen_message/model"
	"manajemen_message/repository"
	"manajemen_message/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type PetugasController struct {
	repo    *repository.PetugasRepository
	subRepo *repository.SubscriptionRepository
}

func NewPetugasController(repo *repository.PetugasRepository, subRepo *repository.SubscriptionRepository) *PetugasController {
	return &PetugasController{repo: repo, subRepo: subRepo}
}

func (c *PetugasController) Create(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	req, ok := ctx.Locals(middleware.BodyKey).(dto.CreatePetugasRequest)
	if !ok {
		return helper.Error(ctx, 400, "invalid request body")
	}
	if user.Level != "super_admin" {
		req.InstansiID = user.InstansiID
	}
	if c.subRepo != nil {
		if err := c.subRepo.EnsureCanCreatePetugas(req.InstansiID); err != nil {
			if repository.IsSubscriptionBusinessError(err) {
				return helper.Error(ctx, fiber.StatusPaymentRequired, err.Error())
			}
			return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal memvalidasi paket langganan")
		}
	}
	exists, err := c.repo.IsNikExists(req.NikPetugas, req.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "internal server error")
	}
	if exists {
		return helper.Error(ctx, 409, "NIK sudah digunakan")
	}
	petugas := model.Petugas{InstansiID: req.InstansiID, NamaPetugas: req.NamaPetugas, NikPetugas: req.NikPetugas, TeleponPetugas: req.TeleponPetugas, StatusPetugas: req.StatusPetugas}
	if err := c.repo.Create(petugas); err != nil {
		return helper.Error(ctx, 500, "gagal menambahkan data")
	}
	return helper.Success(ctx, 201, "data berhasil ditambahkan", petugas)
}

func (c *PetugasController) GetAll(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	data, err := c.repo.GetAll(user.Level, user.InstansiID, p.Limit, p.Offset, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil data")
	}
	total, err := c.repo.CountAll(user.Level, user.InstansiID, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal menghitung data")
	}
	return helper.Success(ctx, 200, "success", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *PetugasController) GetByID(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid id")
	}
	data, found, err := c.repo.GetByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "database error")
	}
	if !found {
		return helper.Error(ctx, 404, "data tidak ditemukan")
	}
	return helper.Success(ctx, 200, "success", data)
}

func (c *PetugasController) Update(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid id")
	}
	req, ok := ctx.Locals(middleware.BodyKey).(dto.UpdatePetugasRequest)
	if !ok {
		return helper.Error(ctx, 400, "invalid request body")
	}
	_, found, err := c.repo.GetByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "database error")
	}
	if !found {
		return helper.Error(ctx, 404, "data tidak ditemukan")
	}
	instansiID := user.InstansiID
	petugas := model.Petugas{StatusPetugas: -1}
	if user.Level == "super_admin" && req.InstansiID != nil {
		instansiID = *req.InstansiID
		petugas.InstansiID = *req.InstansiID
	}
	if req.NikPetugas != "" {
		exists, err := c.repo.IsNikExistsExceptID(req.NikPetugas, id, instansiID)
		if err != nil {
			return helper.Error(ctx, 500, "internal server error")
		}
		if exists {
			return helper.Error(ctx, 409, "NIK sudah digunakan")
		}
		petugas.NikPetugas = req.NikPetugas
	}
	petugas.NamaPetugas = req.NamaPetugas
	petugas.TeleponPetugas = req.TeleponPetugas
	if req.StatusPetugas != nil {
		petugas.StatusPetugas = *req.StatusPetugas
	}
	if err := c.repo.Update(id, petugas, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, 500, "gagal update data")
	}
	return helper.Success(ctx, 200, "data berhasil diupdate", nil)
}

func (c *PetugasController) Delete(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid id")
	}
	if err := c.repo.Delete(id, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, 500, "gagal menghapus data")
	}
	return helper.Success(ctx, 200, "data berhasil dihapus", nil)
}

func (c *PetugasController) CountAllNoCondition(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	total, err := c.repo.CountAllNoCondition(user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "gagal menghitung total data")
	}
	return helper.Success(ctx, 200, "success", fiber.Map{"total": total})
}
