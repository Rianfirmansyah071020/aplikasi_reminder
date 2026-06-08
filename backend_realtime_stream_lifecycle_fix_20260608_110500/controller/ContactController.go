package controller

import (
	"fmt"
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

type ContactController struct {
	repo    *repository.ContactRepository
	subRepo *repository.SubscriptionRepository
}

func NewContactController(repo *repository.ContactRepository, subRepo *repository.SubscriptionRepository) *ContactController {
	return &ContactController{repo: repo, subRepo: subRepo}
}

func contactFieldError(ctx *fiber.Ctx, code int, field string, message string, rule string) error {
	return helper.ErrorWithDetails(ctx, code, message, []helper.FieldError{{Field: field, Message: message, Rule: rule}})
}

func resolveContactInstansiID(ctx *fiber.Ctx, repo *repository.ContactRepository, requested *int64, user *utils.Claims) (int64, error) {
	if user == nil {
		return 0, fmt.Errorf("sesi tidak valid")
	}
	if strings.EqualFold(user.Level, "super_admin") {
		if requested == nil || *requested <= 0 {
			return 0, fmt.Errorf("instansi_id wajib dipilih oleh super admin")
		}
		active, err := repo.IsInstansiActive(*requested)
		if err != nil {
			return 0, err
		}
		if !active {
			return 0, fmt.Errorf("instansi tidak tersedia atau nonaktif")
		}
		return *requested, nil
	}
	return user.InstansiID, nil
}

func (c *ContactController) Create(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)

	var req dto.CreateContactRequest
	if validated, ok := ctx.Locals(middleware.BodyKey).(dto.CreateContactRequest); ok {
		req = validated
	} else if err := ctx.BodyParser(&req); err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	targetInstansiID, err := resolveContactInstansiID(ctx, c.repo, req.InstansiID, user)
	if err != nil {
		return contactFieldError(ctx, fiber.StatusBadRequest, "instansi_id", err.Error(), "relation")
	}

	if c.subRepo != nil {
		if err := c.subRepo.EnsureCanCreateContact(targetInstansiID); err != nil {
			if repository.IsSubscriptionBusinessError(err) {
				return helper.Error(ctx, fiber.StatusPaymentRequired, err.Error())
			}
			return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal memvalidasi paket langganan")
		}
	}

	identifier := strings.TrimSpace(req.Identifier)
	exists, err := c.repo.IsIdentifierExists(identifier, targetInstansiID)
	if err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Internal server error")
	}
	if exists {
		return contactFieldError(ctx, fiber.StatusConflict, "identifier", "Identifier sudah digunakan pada instansi ini", "unique")
	}

	normalizedPhone := helper.NormalizeIndonesianPhone(req.Phone)
	if !helper.IsValidIndonesianPhone(normalizedPhone) {
		return contactFieldError(ctx, fiber.StatusUnprocessableEntity, "phone", "Nomor WhatsApp harus valid, gunakan format 08... atau 62...", "phone_id")
	}

	data := model.Contact{
		InstansiID: targetInstansiID,
		Name:       strings.TrimSpace(req.Name),
		Identifier: identifier,
		Phone:      normalizedPhone,
		Status:     req.Status,
	}
	chatID := helper.NormalizeChatID(req.ChatID)
	data.ChatID = &chatID

	if err := c.repo.Create(data); err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal membuat contact")
	}

	return helper.Success(ctx, fiber.StatusCreated, "Contact berhasil dibuat", nil)
}

func (c *ContactController) GetAll(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	statusFilter := strings.TrimSpace(ctx.Query("status", ""))
	if statusFilter == "" && ctx.QueryBool("active_only", false) {
		statusFilter = "1"
	}
	sortBy := strings.TrimSpace(ctx.Query("sort_by", "id"))
	sortDir := strings.TrimSpace(ctx.Query("sort_dir", "desc"))

	data, err := c.repo.GetAll(user.Level, user.InstansiID, p.Limit, p.Offset, p.Search, statusFilter, sortBy, sortDir)
	if err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal mengambil data")
	}

	total, err := c.repo.CountAll(user.Level, user.InstansiID, p.Search, statusFilter)
	if err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal menghitung data")
	}

	return helper.Success(ctx, fiber.StatusOK, "Success", fiber.Map{
		"data": data,
		"meta": helper.PaginationMeta(p, total),
	})
}

func (c *ContactController) GetByID(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Invalid ID")
	}

	data, found, err := c.repo.GetByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Database error")
	}
	if !found {
		return helper.Error(ctx, fiber.StatusNotFound, "Contact tidak ditemukan")
	}

	return helper.Success(ctx, fiber.StatusOK, "Success", data)
}

func (c *ContactController) Update(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Invalid ID")
	}

	var req dto.UpdateContactRequest
	if validated, ok := ctx.Locals(middleware.BodyKey).(dto.UpdateContactRequest); ok {
		req = validated
	} else if err := ctx.BodyParser(&req); err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	existing, found, err := c.repo.GetByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Database error")
	}
	if !found {
		return helper.NotFound(ctx, "Contact")
	}

	targetInstansiID := existing.InstansiID
	if req.InstansiID != nil {
		resolved, err := resolveContactInstansiID(ctx, c.repo, req.InstansiID, user)
		if err != nil {
			return contactFieldError(ctx, fiber.StatusBadRequest, "instansi_id", err.Error(), "relation")
		}
		targetInstansiID = resolved
	}

	data := model.Contact{Status: -1}
	if req.InstansiID != nil && strings.EqualFold(user.Level, "super_admin") {
		data.InstansiID = targetInstansiID
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return contactFieldError(ctx, fiber.StatusBadRequest, "name", "name wajib diisi", "required")
		}
		data.Name = name
	}
	if req.Identifier != nil {
		identifier := strings.TrimSpace(*req.Identifier)
		if identifier == "" {
			return contactFieldError(ctx, fiber.StatusBadRequest, "identifier", "identifier wajib diisi", "required")
		}
		exists, err := c.repo.IsIdentifierExistsExceptID(identifier, id, targetInstansiID)
		if err != nil {
			return helper.Error(ctx, fiber.StatusInternalServerError, "Internal server error")
		}
		if exists {
			return contactFieldError(ctx, fiber.StatusConflict, "identifier", "Identifier sudah digunakan pada instansi ini", "unique")
		}
		data.Identifier = identifier
	}
	if req.Phone != nil {
		normalizedPhone := helper.NormalizeIndonesianPhone(*req.Phone)
		if !helper.IsValidIndonesianPhone(normalizedPhone) {
			return contactFieldError(ctx, fiber.StatusUnprocessableEntity, "phone", "Nomor WhatsApp harus valid, gunakan format 08... atau 62...", "phone_id")
		}
		data.Phone = normalizedPhone
	}
	if req.ChatID != nil {
		chatID := helper.NormalizeChatID(*req.ChatID)
		data.ChatID = &chatID
	}
	if req.Status != nil {
		data.Status = *req.Status
	}

	if err := c.repo.Update(id, data, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal update contact")
	}

	return helper.Success(ctx, fiber.StatusOK, "Contact berhasil diupdate", nil)
}

func (c *ContactController) Delete(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Invalid ID")
	}

	if err := c.repo.Delete(id, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal menghapus contact")
	}

	return helper.Success(ctx, fiber.StatusOK, "Contact berhasil dihapus", nil)
}

func (c *ContactController) TestTelegram(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Invalid ID")
	}

	req, _ := ctx.Locals(middleware.BodyKey).(dto.TestContactMessageRequest)
	target, found, err := c.repo.GetDeliveryTargetByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Database error")
	}
	if !found {
		return helper.Error(ctx, fiber.StatusNotFound, "Contact aktif tidak ditemukan atau bukan milik instansi login")
	}

	chatID := strings.TrimSpace(target.ChatID)
	if chatID == "" || chatID == "0" {
		return helper.ErrorWithDetails(ctx, fiber.StatusBadRequest, "Chat ID Telegram contact belum diisi", fiber.Map{"code": "TARGET_CHAT_ID_EMPTY"})
	}

	message := strings.TrimSpace(req.Message)
	if message == "" {
		message = "✅ Test Telegram berhasil dari halaman Contact. Data contact dan bot instansi sudah terhubung."
	}

	client := &service.TelegramClient{Token: target.TokenTelegramBot}
	started := time.Now()
	result, sendErr := client.SendMessage(chatID, message, target.Name)
	payload := fiber.Map{
		"channel": "telegram",
		"target": fiber.Map{
			"contact_id":  target.ContactID,
			"name":        target.Name,
			"identifier":  target.Identifier,
			"chat_id":     chatID,
			"instansi_id": target.InstansiID,
		},
		"response_code": result.StatusCode,
		"response_body": result.ResponseBody,
		"duration_ms":   time.Since(started).Milliseconds(),
	}
	if sendErr != nil {
		return helper.ErrorWithDetails(ctx, fiber.StatusBadRequest, "Test Telegram gagal", fiber.Map{"message": sendErr.Error(), "result": payload})
	}

	return helper.Success(ctx, fiber.StatusOK, "Test Telegram berhasil dikirim ke contact", payload)
}

func (c *ContactController) TestWhatsApp(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Invalid ID")
	}

	req, _ := ctx.Locals(middleware.BodyKey).(dto.TestContactMessageRequest)
	target, found, err := c.repo.GetDeliveryTargetByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Database error")
	}
	if !found {
		return helper.Error(ctx, fiber.StatusNotFound, "Contact aktif tidak ditemukan atau bukan milik instansi login")
	}

	phone := helper.NormalizeIndonesianPhone(target.Phone)
	if !helper.IsValidIndonesianPhone(phone) {
		return helper.ErrorWithDetails(ctx, fiber.StatusBadRequest, "Nomor WhatsApp contact tidak valid", fiber.Map{"code": "TARGET_PHONE_INVALID"})
	}

	message := strings.TrimSpace(req.Message)
	if message == "" {
		message = "✅ Test WhatsApp berhasil dari halaman Contact. Nomor contact dan token instansi sudah siap digunakan."
	}

	client := service.GetClient("whatsapp", target.TokenInstansi, target.TokenTelegramBot)
	if client == nil {
		return helper.Error(ctx, fiber.StatusBadRequest, "Client WhatsApp tidak tersedia")
	}

	started := time.Now()
	result, sendErr := client.SendMessage(phone, message, target.Name)
	payload := fiber.Map{
		"channel": "whatsapp",
		"target": fiber.Map{
			"contact_id":  target.ContactID,
			"name":        target.Name,
			"identifier":  target.Identifier,
			"phone":       phone,
			"instansi_id": target.InstansiID,
		},
		"response_code": result.StatusCode,
		"response_body": result.ResponseBody,
		"duration_ms":   time.Since(started).Milliseconds(),
	}
	if sendErr != nil {
		return helper.ErrorWithDetails(ctx, fiber.StatusBadRequest, "Test WhatsApp gagal", fiber.Map{"message": sendErr.Error(), "result": payload})
	}

	return helper.Success(ctx, fiber.StatusOK, "Test WhatsApp berhasil dikirim ke contact", payload)
}

func (c *ContactController) CountAllNoCondition(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	total, err := c.repo.CountAllNoCondition(user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal menghitung total")
	}
	return helper.Success(ctx, fiber.StatusOK, "Success", fiber.Map{"total": total})
}
