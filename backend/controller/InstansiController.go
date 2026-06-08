package controller

import (
	"manajemen_message/dto"
	"manajemen_message/helper"
	"manajemen_message/middleware"
	"manajemen_message/model"
	"manajemen_message/repository"
	"manajemen_message/service"
	"manajemen_message/utils"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type InstansiController struct {
	repo *repository.InstansiRepository
}

func NewInstansiController(repo *repository.InstansiRepository) *InstansiController {
	return &InstansiController{repo: repo}
}

func (c *InstansiController) Create(ctx *fiber.Ctx) error {
	req, ok := ctx.Locals(middleware.BodyKey).(dto.CreateInstansiRequest)
	if !ok {
		return helper.Error(ctx, 400, "Invalid request body")
	}
	exists, err := c.repo.IsTokenExists(req.TokenInstansi)
	if err != nil {
		return helper.Error(ctx, 500, "Internal server error")
	}
	if exists {
		return helper.Error(ctx, 409, "Token instansi sudah digunakan")
	}
	data := model.Instansi{NamaInstansi: req.NamaInstansi, TokenInstansi: req.TokenInstansi, AlamatInstansi: req.AlamatInstansi, TeleponInstansi: req.TeleponInstansi, Status: req.Status}
	if req.TokenTelegramBot != nil {
		normalizedToken := utils.NormalizeTelegramBotToken(*req.TokenTelegramBot)
		if normalizedToken != "" && !utils.IsValidTelegramBotToken(normalizedToken) {
			return helper.Error(ctx, 400, "Format token Telegram tidak valid. Gunakan token mentah dari BotFather tanpa awalan bot.")
		}
		data.TokenTelegramBot = normalizedToken
	}
	id, err := c.repo.Create(data)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menambahkan data")
	}
	data.ID = id
	data.TokenTelegramBot = utils.MaskTelegramBotToken(data.TokenTelegramBot)
	return helper.Success(ctx, 201, "Data berhasil ditambahkan", data)
}

func (c *InstansiController) GetAll(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	activeOnly := ctx.QueryBool("active_only") || ctx.Query("active_only") == "1"
	data, err := c.repo.GetAll(user.Level, user.InstansiID, p.Limit, p.Offset, p.Search, activeOnly)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil data")
	}
	total, err := c.repo.CountAll(user.Level, user.InstansiID, p.Search, activeOnly)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung total data")
	}
	return helper.Success(ctx, 200, "Success", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *InstansiController) GetByID(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}
	data, found, err := c.repo.GetByIDScoped(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Database error")
	}
	if !found {
		return helper.Error(ctx, 404, "Data tidak ditemukan")
	}
	return helper.Success(ctx, 200, "Success", data)
}

func (c *InstansiController) Update(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}
	req, ok := ctx.Locals(middleware.BodyKey).(dto.UpdateInstansiRequest)
	if !ok {
		return helper.Error(ctx, 400, "Invalid request body")
	}
	data := model.Instansi{Status: -1}
	if req.NamaInstansi != nil {
		data.NamaInstansi = *req.NamaInstansi
	}
	if req.TokenInstansi != nil {
		exists, err := c.repo.IsTokenExistsExceptID(*req.TokenInstansi, id)
		if err != nil {
			return helper.Error(ctx, 500, "Internal server error")
		}
		if exists {
			return helper.Error(ctx, 409, "Token instansi sudah digunakan")
		}
		data.TokenInstansi = *req.TokenInstansi
	}
	if req.TokenTelegramBot != nil {
		normalizedToken := utils.NormalizeTelegramBotToken(*req.TokenTelegramBot)
		if normalizedToken != "" && !utils.IsValidTelegramBotToken(normalizedToken) {
			return helper.Error(ctx, 400, "Format token Telegram tidak valid. Gunakan token mentah dari BotFather tanpa awalan bot.")
		}
		data.TokenTelegramBot = normalizedToken
	}
	if req.AlamatInstansi != nil {
		data.AlamatInstansi = req.AlamatInstansi
	}
	if req.TeleponInstansi != nil {
		data.TeleponInstansi = req.TeleponInstansi
	}
	if req.Status != nil {
		data.Status = *req.Status
	}
	if err := c.repo.Update(id, data); err != nil {
		return helper.Error(ctx, 500, "Gagal update data")
	}
	return helper.Success(ctx, 200, "Data berhasil diupdate", nil)
}

func (c *InstansiController) Delete(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}
	if err := c.repo.Delete(id); err != nil {
		return helper.Error(ctx, 500, "Gagal menghapus data")
	}
	return helper.Success(ctx, 200, "Data berhasil dihapus", nil)
}

func (c *InstansiController) TestTelegram(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}
	req, ok := ctx.Locals(middleware.BodyKey).(dto.TestTelegramRequest)
	if !ok {
		return helper.Error(ctx, 400, "Invalid request body")
	}

	token, found, err := c.repo.GetTelegramTokenByIDScoped(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Database error")
	}
	if !found {
		return helper.Error(ctx, 404, "Instansi tidak ditemukan")
	}
	if strings.TrimSpace(token) == "" {
		return helper.ErrorWithDetails(ctx, 400, "Token Telegram instansi belum dikonfigurasi", fiber.Map{"code": "CONFIG_ERROR_TOKEN_EMPTY"})
	}
	if !utils.IsValidTelegramBotToken(token) {
		return helper.ErrorWithDetails(ctx, 400, "Format token Telegram instansi tidak valid", fiber.Map{"code": "CONFIG_ERROR_TOKEN_INVALID"})
	}

	client := &service.TelegramClient{Token: token}
	started := time.Now()
	getMeResult, err := client.GetMe()
	if err != nil {
		return helper.ErrorWithDetails(ctx, 400, "Validasi bot Telegram gagal", fiber.Map{
			"code":          utils.TelegramErrorCode(getMeResult.StatusCode, getMeResult.ResponseBody),
			"response_code": getMeResult.StatusCode,
			"response_body": getMeResult.ResponseBody,
			"duration_ms":   time.Since(started).Milliseconds(),
		})
	}

	chatID := strings.TrimSpace(req.ChatID)
	message := strings.TrimSpace(req.Message)
	if message == "" {
		message = "✅ Test Telegram berhasil. Bot instansi sudah terhubung dengan aplikasi Manajemen Message."
	}

	payload := fiber.Map{
		"bot": fiber.Map{
			"status":        "valid",
			"response_code": getMeResult.StatusCode,
			"response_body": getMeResult.ResponseBody,
		},
		"token": fiber.Map{
			"masked": utils.MaskTelegramBotToken(token),
		},
	}

	if chatID != "" {
		sendStarted := time.Now()
		sendResult, sendErr := client.SendMessage(chatID, message, "Test Telegram")
		payload["message"] = fiber.Map{
			"target":        chatID,
			"response_code": sendResult.StatusCode,
			"response_body": sendResult.ResponseBody,
			"duration_ms":   time.Since(sendStarted).Milliseconds(),
		}
		if sendErr != nil {
			return helper.ErrorWithDetails(ctx, 400, "Bot valid, tetapi pengiriman pesan test gagal", fiber.Map{
				"code":    utils.TelegramErrorCode(sendResult.StatusCode, sendResult.ResponseBody),
				"message": sendErr.Error(),
				"result":  payload,
			})
		}
	}

	return helper.Success(ctx, 200, "Konfigurasi Telegram valid", payload)
}

func (c *InstansiController) CountAllNoCondition(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	total, err := c.repo.CountAllNoCondition(user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung total data")
	}
	return helper.Success(ctx, 200, "Success", fiber.Map{"total": total})
}
