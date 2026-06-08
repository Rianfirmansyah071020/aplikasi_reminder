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
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type SubscriptionController struct {
	repo        *repository.SubscriptionRepository
	settingRepo *repository.SettingRepository
}

func NewSubscriptionController(repo *repository.SubscriptionRepository, settingRepo ...*repository.SettingRepository) *SubscriptionController {
	var sr *repository.SettingRepository
	if len(settingRepo) > 0 {
		sr = settingRepo[0]
	}
	return &SubscriptionController{repo: repo, settingRepo: sr}
}

func parseOptionalDate(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func parseDatePtr(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	return parseOptionalDate(*value)
}

func (c *SubscriptionController) Plans(ctx *fiber.Ctx) error {
	p := helper.ParsePagination(ctx)
	data, err := c.repo.GetPlans(p.Limit, p.Offset, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil paket langganan")
	}
	total, err := c.repo.CountPlans(p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal menghitung paket langganan")
	}
	return helper.Success(ctx, 200, "success", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *SubscriptionController) PublicPlans(ctx *fiber.Ctx) error {
	p := helper.ParsePagination(ctx)
	data, err := c.repo.GetPlans(p.Limit, p.Offset, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil paket langganan")
	}
	total, err := c.repo.CountPlans(p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal menghitung paket langganan")
	}
	return helper.Success(ctx, 200, "success", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *SubscriptionController) PlanDetail(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid plan id")
	}
	data, found, err := c.repo.GetPlanByID(id)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil detail plan")
	}
	if !found {
		return helper.NotFound(ctx, "Plan")
	}
	return helper.Success(ctx, 200, "success", data)
}

func planFromCreate(req dto.CreateSubscriptionPlanRequest) model.SubscriptionPlan {
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	wa, tg, api := true, false, false
	if req.CanUseWhatsapp != nil {
		wa = *req.CanUseWhatsapp
	}
	if req.CanUseTelegram != nil {
		tg = *req.CanUseTelegram
	}
	if req.CanUseAPI != nil {
		api = *req.CanUseAPI
	}
	return model.SubscriptionPlan{Code: req.Code, Name: req.Name, Description: req.Description, PriceMonthly: req.PriceMonthly, PriceYearly: req.PriceYearly, MaxContacts: req.MaxContacts, MaxPetugas: req.MaxPetugas, MaxRemindersPerMonth: req.MaxRemindersPerMonth, MaxMessagesPerDay: req.MaxMessagesPerDay, MaxWhatsappMessagesPerMonth: req.MaxWhatsappMessagesPerMonth, MaxTelegramMessagesPerMonth: req.MaxTelegramMessagesPerMonth, CanUseWhatsapp: wa, CanUseTelegram: tg, CanUseAPI: api, Status: status}
}

func mergePlan(current model.SubscriptionPlan, req dto.UpdateSubscriptionPlanRequest) model.SubscriptionPlan {
	if req.Code != nil {
		current.Code = *req.Code
	}
	if req.Name != nil {
		current.Name = *req.Name
	}
	if req.Description != nil {
		current.Description = *req.Description
	}
	if req.PriceMonthly != nil {
		current.PriceMonthly = *req.PriceMonthly
	}
	if req.PriceYearly != nil {
		current.PriceYearly = *req.PriceYearly
	}
	if req.MaxContacts != nil {
		current.MaxContacts = *req.MaxContacts
	}
	if req.MaxPetugas != nil {
		current.MaxPetugas = *req.MaxPetugas
	}
	if req.MaxRemindersPerMonth != nil {
		current.MaxRemindersPerMonth = *req.MaxRemindersPerMonth
	}
	if req.MaxMessagesPerDay != nil {
		current.MaxMessagesPerDay = *req.MaxMessagesPerDay
	}
	if req.MaxWhatsappMessagesPerMonth != nil {
		current.MaxWhatsappMessagesPerMonth = *req.MaxWhatsappMessagesPerMonth
	}
	if req.MaxTelegramMessagesPerMonth != nil {
		current.MaxTelegramMessagesPerMonth = *req.MaxTelegramMessagesPerMonth
	}
	if req.CanUseWhatsapp != nil {
		current.CanUseWhatsapp = *req.CanUseWhatsapp
	}
	if req.CanUseTelegram != nil {
		current.CanUseTelegram = *req.CanUseTelegram
	}
	if req.CanUseAPI != nil {
		current.CanUseAPI = *req.CanUseAPI
	}
	if req.Status != nil {
		current.Status = *req.Status
	}
	return current
}

func (c *SubscriptionController) CreatePlan(ctx *fiber.Ctx) error {
	req, ok := ctx.Locals(middleware.BodyKey).(dto.CreateSubscriptionPlanRequest)
	if !ok {
		return helper.Error(ctx, 400, "invalid request body")
	}
	id, err := c.repo.CreatePlan(planFromCreate(req))
	if err != nil {
		return helper.Error(ctx, 500, "gagal membuat plan")
	}
	return helper.Success(ctx, 201, "plan berhasil dibuat", fiber.Map{"id": id})
}

func (c *SubscriptionController) UpdatePlan(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid plan id")
	}
	req, ok := ctx.Locals(middleware.BodyKey).(dto.UpdateSubscriptionPlanRequest)
	if !ok {
		return helper.Error(ctx, 400, "invalid request body")
	}
	current, found, err := c.repo.GetPlanByID(id)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil plan")
	}
	if !found {
		return helper.NotFound(ctx, "Plan")
	}
	if err := c.repo.UpdatePlan(id, mergePlan(current, req)); err != nil {
		return helper.Error(ctx, 500, "gagal update plan")
	}
	return helper.Success(ctx, 200, "plan berhasil diupdate", nil)
}

func (c *SubscriptionController) DeletePlan(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid plan id")
	}
	if err := c.repo.DeletePlan(id); err != nil {
		return helper.Error(ctx, 500, "gagal hapus plan")
	}
	return helper.Success(ctx, 200, "plan berhasil dinonaktifkan", nil)
}

func (c *SubscriptionController) Active(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	overview, found, err := c.repo.GetOverview(user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil langganan aktif")
	}
	if !found {
		return helper.Error(ctx, 404, "langganan aktif tidak ditemukan")
	}
	return helper.Success(ctx, 200, "success", overview)
}

func (c *SubscriptionController) Subscriptions(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	data, err := c.repo.GetSubscriptions(user.Level, user.InstansiID, p.Limit, p.Offset, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil data langganan")
	}
	total, err := c.repo.CountSubscriptions(user.Level, user.InstansiID, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal menghitung data langganan")
	}
	return helper.Success(ctx, 200, "success", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *SubscriptionController) SubscriptionDetail(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid subscription id")
	}
	data, found, err := c.repo.GetSubscriptionByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil detail langganan")
	}
	if !found {
		return helper.NotFound(ctx, "Langganan")
	}
	return helper.Success(ctx, 200, "success", data)
}

func (c *SubscriptionController) Assign(ctx *fiber.Ctx) error {
	req, ok := ctx.Locals(middleware.BodyKey).(dto.AssignSubscriptionRequest)
	if !ok {
		return helper.Error(ctx, 400, "invalid request body")
	}
	startAt := time.Now()
	if req.StartAt != "" {
		parsed, err := time.Parse("2006-01-02", req.StartAt)
		if err != nil {
			return helper.Error(ctx, 400, "format start_at harus YYYY-MM-DD")
		}
		startAt = parsed
	}
	endAt, err := parseOptionalDate(req.EndAt)
	if err != nil {
		return helper.Error(ctx, 400, "format end_at harus YYYY-MM-DD")
	}
	trialEndAt, err := parseOptionalDate(req.TrialEndAt)
	if err != nil {
		return helper.Error(ctx, 400, "format trial_end_at harus YYYY-MM-DD")
	}
	if err := c.repo.AssignSubscription(req.InstansiID, req.PlanID, req.Status, startAt, endAt, trialEndAt, req.Notes); err != nil {
		return helper.Error(ctx, 500, "gagal assign langganan")
	}
	return helper.Success(ctx, 200, "langganan berhasil disimpan", nil)
}

func (c *SubscriptionController) UpdateSubscription(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid subscription id")
	}
	req, ok := ctx.Locals(middleware.BodyKey).(dto.UpdateSubscriptionRequest)
	if !ok {
		return helper.Error(ctx, 400, "invalid request body")
	}
	startAt, err := parseDatePtr(req.StartAt)
	if err != nil {
		return helper.Error(ctx, 400, "format start_at harus YYYY-MM-DD")
	}
	endAt, err := parseDatePtr(req.EndAt)
	if err != nil {
		return helper.Error(ctx, 400, "format end_at harus YYYY-MM-DD")
	}
	trialEndAt, err := parseDatePtr(req.TrialEndAt)
	if err != nil {
		return helper.Error(ctx, 400, "format trial_end_at harus YYYY-MM-DD")
	}
	if err := c.repo.UpdateSubscription(id, req.PlanID, req.Status, startAt, endAt, trialEndAt, req.Notes); err != nil {
		return helper.Error(ctx, 500, "gagal update langganan")
	}
	return helper.Success(ctx, 200, "langganan berhasil diupdate", nil)
}

func (c *SubscriptionController) DeleteSubscription(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid subscription id")
	}
	if err := c.repo.DeleteSubscription(id); err != nil {
		return helper.Error(ctx, 500, "gagal hapus langganan")
	}
	return helper.Success(ctx, 200, "langganan berhasil dibatalkan", nil)
}

func (c *SubscriptionController) storage() *service.StorageService {
	settings := repository.DefaultRuntimeSettings()
	if c.settingRepo != nil {
		settings = c.settingRepo.GetRuntimeSettings()
	}
	return service.NewStorageService(settings)
}

func (c *SubscriptionController) UploadPaymentProof(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	subID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid subscription id")
	}
	sub, found, err := c.repo.GetSubscriptionByID(subID, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil subscription")
	}
	if !found {
		return helper.NotFound(ctx, "Langganan")
	}
	stored, err := c.storage().SaveFiberFile(ctx, "proof", "subscription-payments")
	if err != nil {
		return helper.Error(ctx, 400, "gagal upload bukti pembayaran")
	}
	amount, _ := strconv.ParseFloat(ctx.FormValue("amount", "0"), 64)
	method := strings.TrimSpace(ctx.FormValue("payment_method", "transfer"))
	notes := strings.TrimSpace(ctx.FormValue("notes", ""))
	paymentID, err := c.repo.CreatePayment(sub.ID, sub.InstansiID, amount, method, stored.Path, stored.PublicURL, notes)
	if err != nil {
		return helper.Error(ctx, 500, "gagal menyimpan data pembayaran")
	}
	return helper.Success(ctx, 201, "bukti pembayaran berhasil diupload", fiber.Map{"payment_id": paymentID, "file": stored})
}

func (c *SubscriptionController) Payments(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	data, err := c.repo.GetPayments(user.Level, user.InstansiID, p.Limit, p.Offset, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal mengambil data pembayaran")
	}
	total, err := c.repo.CountPayments(user.Level, user.InstansiID, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "gagal menghitung pembayaran")
	}
	return helper.Success(ctx, 200, "success", fiber.Map{"data": data, "meta": helper.PaginationMeta(p, total)})
}

func (c *SubscriptionController) VerifyPayment(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return helper.Error(ctx, 400, "invalid payment id")
	}
	req, ok := ctx.Locals(middleware.BodyKey).(dto.VerifyPaymentRequest)
	if !ok {
		return helper.Error(ctx, 400, "invalid request body")
	}
	if err := c.repo.VerifyPayment(id, req.PaymentStatus, req.Notes, user.UserID); err != nil {
		return helper.Error(ctx, 500, "gagal verifikasi pembayaran")
	}
	return helper.Success(ctx, 200, "status pembayaran berhasil diupdate", nil)
}

func (c *SubscriptionController) Register(ctx *fiber.Ctx) error {
	var req dto.RegisterSubscriptionRequest
	if err := ctx.BodyParser(&req); err != nil {
		return helper.Error(ctx, 400, "request berlangganan tidak valid")
	}
	if strings.TrimSpace(req.NamaInstansi) == "" || strings.TrimSpace(req.NamaPengguna) == "" || strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" || req.PlanID <= 0 {
		return helper.Error(ctx, 400, "nama instansi, data pengguna, username, password, dan plan wajib diisi")
	}
	if len(req.Password) < 6 {
		return helper.Error(ctx, 400, "password minimal 6 karakter")
	}

	proofPath, proofURL := "", ""
	if file, err := ctx.FormFile("proof"); err == nil && file != nil {
		stored, err := c.storage().SaveMultipartFile(ctx, file, "subscription-payments")
		if err != nil {
			return helper.Error(ctx, 400, "gagal upload bukti pembayaran")
		}
		proofPath, proofURL = stored.Path, stored.PublicURL
	}
	instansiID, petugasID, akunID, subscriptionID, err := c.repo.RegisterTenant(req, proofPath, proofURL)
	if err != nil {
		return helper.Error(ctx, 500, "gagal membuat langganan")
	}
	return helper.Success(ctx, 201, "pendaftaran langganan berhasil", fiber.Map{"instansi_id": instansiID, "petugas_id": petugasID, "akun_id": akunID, "subscription_id": subscriptionID})
}

func (c *SubscriptionController) ChatWhatsapp(ctx *fiber.Ctx) error {
	settings := repository.DefaultRuntimeSettings()
	if c.settingRepo != nil {
		settings = c.settingRepo.GetRuntimeSettings()
	}
	number := helper.NormalizeIndonesianPhone(settings.AppWhatsappNumber)
	message := strings.TrimSpace(ctx.Query("message", settings.AppWhatsappMessage))
	if number == "" {
		return helper.Error(ctx, 404, "nomor WhatsApp aplikasi belum dikonfigurasi")
	}
	link := fmt.Sprintf("https://wa.me/%s?text=%s", number, url.QueryEscape(message))
	return helper.Success(ctx, 200, "success", fiber.Map{"number": number, "message": message, "url": link})
}
