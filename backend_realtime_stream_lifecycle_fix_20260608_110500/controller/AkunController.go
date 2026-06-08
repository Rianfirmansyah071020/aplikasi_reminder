package controller

import (
	"manajemen_message/dto"
	"manajemen_message/helper"
	"manajemen_message/model"
	"manajemen_message/repository"
	"manajemen_message/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type AkunController struct{ repo *repository.AkunRepository }

func NewAkunController(repo *repository.AkunRepository) *AkunController {
	return &AkunController{repo: repo}
}

func (c *AkunController) Create(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	var req dto.CreateAkunRequest
	if err := ctx.BodyParser(&req); err != nil {
		return helper.Error(ctx, 400, "Invalid request body")
	}
	if user.Level != "super_admin" {
		req.InstansiID = user.InstansiID
	}
	exists, err := c.repo.IsUsernameExists(req.Username)
	if err != nil {
		return helper.Error(ctx, 500, "Internal server error")
	}
	if exists {
		return helper.Error(ctx, 409, "Username sudah digunakan")
	}
	existsInstansi, err := c.repo.IsInstansiExists(req.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Internal server error")
	}
	if !existsInstansi {
		return helper.Error(ctx, 404, "Instansi tidak ditemukan")
	}
	existsPetugas, err := c.repo.IsPetugasExists(req.IDPetugas, req.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Internal server error")
	}
	if !existsPetugas {
		return helper.Error(ctx, 404, "Petugas tidak ditemukan dalam instansi tersebut")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal hash password")
	}
	data := model.Akun{InstansiID: req.InstansiID, IDPetugas: req.IDPetugas, Username: req.Username, Password: string(hashed)}
	akunID, err := c.repo.Create(data, req.RoleIDs, user.Level)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal membuat akun")
	}
	created, _, _ := c.repo.GetByID(akunID, user.Level, user.InstansiID)
	return helper.Success(ctx, 201, "Akun berhasil dibuat", created)
}

func (c *AkunController) GetAll(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	data, err := c.repo.GetAll(user.Level, user.InstansiID, p.Limit, p.Offset, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil data")
	}
	total, err := c.repo.CountAll(user.Level, user.InstansiID, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung data")
	}
	return helper.Success(ctx, 200, "Success", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *AkunController) GetByID(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}
	data, found, err := c.repo.GetByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Internal server error")
	}
	if !found {
		return helper.Error(ctx, 404, "Akun tidak ditemukan")
	}
	return helper.Success(ctx, 200, "Success", data)
}

func (c *AkunController) GetByPetugas(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("petugas_id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID petugas")
	}
	data, found, err := c.repo.GetByPetugasID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Internal server error")
	}
	if !found {
		return helper.Error(ctx, 404, "Akun untuk petugas tersebut tidak ditemukan")
	}
	return helper.Success(ctx, 200, "Success", data)
}

func (c *AkunController) Update(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}
	var req dto.UpdateAkunRequest
	if err := ctx.BodyParser(&req); err != nil {
		return helper.Error(ctx, 400, "Invalid request body")
	}
	var data model.Akun
	current, found, err := c.repo.GetByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Internal server error")
	}
	if !found {
		return helper.Error(ctx, 404, "Akun tidak ditemukan")
	}

	instansiID := current.InstansiID
	if user.Level == "super_admin" && req.InstansiID != nil {
		instansiID = *req.InstansiID
		data.InstansiID = *req.InstansiID
	}

	petugasID := current.IDPetugas
	if req.IDPetugas != nil {
		petugasID = *req.IDPetugas
		data.IDPetugas = *req.IDPetugas
	}
	if req.IDPetugas != nil || req.InstansiID != nil {
		existsPetugas, err := c.repo.IsPetugasExists(petugasID, instansiID)
		if err != nil {
			return helper.Error(ctx, 500, "Internal server error")
		}
		if !existsPetugas {
			return helper.Error(ctx, 404, "Petugas tidak ditemukan dalam instansi tersebut")
		}
	}
	if req.Username != nil {
		exists, err := c.repo.IsUsernameExistsExceptID(*req.Username, id)
		if err != nil {
			return helper.Error(ctx, 500, "Internal server error")
		}
		if exists {
			return helper.Error(ctx, 409, "Username sudah digunakan")
		}
		data.Username = *req.Username
	}
	if req.Password != nil && *req.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return helper.Error(ctx, 500, "Gagal hash password")
		}
		data.Password = string(hashed)
	}
	roleIDsProvided := req.RoleIDs != nil
	if err := c.repo.Update(id, data, req.RoleIDs, roleIDsProvided, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, 500, "Gagal update akun")
	}
	return helper.Success(ctx, 200, "Akun berhasil diupdate", nil)
}

func (c *AkunController) Delete(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}
	if id == user.UserID {
		return helper.Error(ctx, 400, "akun login tidak boleh menghapus dirinya sendiri")
	}
	if err := c.repo.Delete(id, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, 500, "Gagal menghapus akun")
	}
	return helper.Success(ctx, 200, "Akun berhasil dihapus", nil)
}
