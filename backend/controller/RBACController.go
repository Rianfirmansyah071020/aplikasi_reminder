package controller

import (
	"database/sql"
	"errors"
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

type RBACController struct{ repo *repository.RBACRepository }

func NewRBACController(repo *repository.RBACRepository) *RBACController {
	return &RBACController{repo: repo}
}

func (c *RBACController) Roles(ctx *fiber.Ctx) error {
	p := helper.ParsePagination(ctx)
	data, err := c.repo.Roles(p.Limit, p.Offset, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil daftar role")
	}
	total, err := c.repo.CountRoles(p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung daftar role")
	}
	return helper.Success(ctx, 200, "Daftar role berhasil diambil", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *RBACController) CreateRole(ctx *fiber.Ctx) error {
	body, ok := ctx.Locals(middleware.BodyKey).(dto.CreateRoleRequest)
	if !ok {
		return helper.Error(ctx, fiber.StatusBadRequest, "Request role tidak valid")
	}
	isActive := true
	if body.IsActive != nil {
		isActive = *body.IsActive
	}
	description := strings.TrimSpace(body.Description)
	role := model.Role{
		Code:        body.Code,
		Name:        body.Name,
		Scope:       body.Scope,
		Description: &description,
		IsSystem:    false,
		IsActive:    isActive,
	}
	id, err := c.repo.CreateRole(role)
	if err != nil {
		return helper.Error(ctx, fiber.StatusConflict, "Gagal membuat role. Pastikan kode role belum digunakan.")
	}
	data, _, _ := c.repo.RoleByID(id)
	return helper.Success(ctx, fiber.StatusCreated, "Role berhasil dibuat", data)
}

func (c *RBACController) RoleDetail(ctx *fiber.Ctx) error {
	roleID, err := parsePositiveInt(ctx.Params("role_id"))
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Role tidak valid")
	}
	data, found, err := c.repo.RoleByID(roleID)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil detail role")
	}
	if !found {
		return helper.NotFound(ctx, "Role")
	}
	return helper.Success(ctx, 200, "Detail role berhasil diambil", data)
}

func (c *RBACController) UpdateRole(ctx *fiber.Ctx) error {
	roleID, err := parsePositiveInt(ctx.Params("role_id"))
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Role tidak valid")
	}
	body, ok := ctx.Locals(middleware.BodyKey).(dto.UpdateRoleRequest)
	if !ok {
		return helper.Error(ctx, fiber.StatusBadRequest, "Request role tidak valid")
	}
	description := strings.TrimSpace(body.Description)
	role := model.Role{
		Code:        body.Code,
		Name:        body.Name,
		Scope:       body.Scope,
		Description: &description,
		IsActive:    true,
	}
	if body.IsActive != nil {
		role.IsActive = *body.IsActive
	}
	err = c.repo.UpdateRole(roleID, role)
	if errors.Is(err, sql.ErrNoRows) {
		return helper.NotFound(ctx, "Role")
	}
	if err != nil {
		return helper.Error(ctx, fiber.StatusConflict, err.Error())
	}
	data, _, _ := c.repo.RoleByID(roleID)
	return helper.Success(ctx, 200, "Role berhasil diperbarui", data)
}

func (c *RBACController) DeleteRole(ctx *fiber.Ctx) error {
	roleID, err := parsePositiveInt(ctx.Params("role_id"))
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Role tidak valid")
	}
	err = c.repo.DeleteRole(roleID)
	if errors.Is(err, sql.ErrNoRows) {
		return helper.NotFound(ctx, "Role")
	}
	if err != nil {
		return helper.Error(ctx, fiber.StatusConflict, err.Error())
	}
	return helper.Success(ctx, 200, "Role berhasil dihapus", nil)
}

func (c *RBACController) Permissions(ctx *fiber.Ctx) error {
	p := helper.ParsePagination(ctx)
	data, err := c.repo.Permissions(p.Limit, p.Offset, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil daftar permission")
	}
	total, err := c.repo.CountPermissions(p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung daftar permission")
	}
	return helper.Success(ctx, 200, "Daftar permission berhasil diambil", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *RBACController) RolePermissions(ctx *fiber.Ctx) error {
	roleID, err := parsePositiveInt(ctx.Params("role_id"))
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Role tidak valid")
	}
	data, err := c.repo.RolePermissions(roleID)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil permission role")
	}
	return helper.Success(ctx, 200, "Permission role berhasil diambil", data)
}

func (c *RBACController) UpdateRolePermissions(ctx *fiber.Ctx) error {
	roleID, err := parsePositiveInt(ctx.Params("role_id"))
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Role tidak valid")
	}

	body, ok := ctx.Locals(middleware.BodyKey).(dto.UpdateRolePermissionsRequest)
	if !ok {
		return helper.Error(ctx, fiber.StatusBadRequest, "Request permission role tidak valid")
	}

	err = c.repo.ReplaceRolePermissions(roleID, body.PermissionIDs)
	if errors.Is(err, sql.ErrNoRows) {
		return helper.NotFound(ctx, "Role")
	}
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menyimpan permission role")
	}
	return helper.Success(ctx, 200, "Permission role berhasil diperbarui", nil)
}

func (c *RBACController) AccountRoles(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	pagination := helper.ParsePagination(ctx)
	data, err := c.repo.AccountRoles(user.Level, user.InstansiID, pagination.Search, pagination.Limit, pagination.Offset)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil daftar role akun")
	}
	total, err := c.repo.CountAccountRoles(user.Level, user.InstansiID, pagination.Search)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung daftar role akun")
	}
	return helper.Success(ctx, 200, "Daftar role akun berhasil diambil", fiber.Map{"data": data, "meta": helper.PaginationMeta(pagination, total)})
}

func (c *RBACController) UpdateAccountRoles(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	akunID, err := parsePositiveInt(ctx.Params("akun_id"))
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Akun tidak valid")
	}
	body, ok := ctx.Locals(middleware.BodyKey).(dto.UpdateAccountRolesRequest)
	if !ok {
		return helper.Error(ctx, fiber.StatusBadRequest, "Request role akun tidak valid")
	}
	err = c.repo.ReplaceAccountRoles(akunID, body.RoleIDs, user.Level, user.InstansiID)
	if errors.Is(err, sql.ErrNoRows) {
		return helper.NotFound(ctx, "Akun")
	}
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menyimpan role akun")
	}
	return helper.Success(ctx, 200, "Role akun berhasil diperbarui", nil)
}

func (c *RBACController) MyPermissions(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	if user.Level == "super_admin" {
		return helper.Success(ctx, 200, "Permission aktif berhasil diambil", fiber.Map{"level": user.Level, "permissions": []string{"*"}})
	}
	data, err := c.repo.UserPermissions(user.UserID)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil permission user")
	}
	return helper.Success(ctx, 200, "Permission aktif berhasil diambil", fiber.Map{"level": user.Level, "permissions": data})
}

func parsePositiveInt(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, fiber.ErrBadRequest
	}
	return id, nil
}
