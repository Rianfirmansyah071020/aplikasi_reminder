package controller

import (
	"bufio"
	"fmt"
	"log"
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
	"github.com/valyala/fasthttp"
)

type ReminderController struct {
	repo         *repository.ReminderRepository
	instansiRepo *repository.InstansiRepository
	subRepo      *repository.SubscriptionRepository
	settingRepo  *repository.SettingRepository
	hub          *service.EventHub
}

func NewReminderController(repo *repository.ReminderRepository, instansiRepo *repository.InstansiRepository, subRepo *repository.SubscriptionRepository, settingRepo *repository.SettingRepository, hub ...*service.EventHub) *ReminderController {
	var h *service.EventHub
	if len(hub) > 0 {
		h = hub[0]
	}
	return &ReminderController{repo: repo, instansiRepo: instansiRepo, subRepo: subRepo, settingRepo: settingRepo, hub: h}
}

func (c *ReminderController) Create(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)

	req, ok := ctx.Locals(middleware.BodyKey).(dto.CreateReminderRequest)
	if !ok {
		return helper.Error(ctx, 400, "Invalid request context")
	}
	if req.TargetMode == "" {
		req.TargetMode = "one"
	}

	tanggalMulai, err := time.Parse("2006-01-02", req.TanggalMulai)
	if err != nil {
		return helper.Error(ctx, 400, "Format tanggal salah")
	}

	contactIDs, err := c.repo.ResolveContactIDs(user.InstansiID, req.TargetMode, req.IDContact, req.IDContacts)
	if err != nil {
		return helper.Error(ctx, 400, err.Error())
	}

	runtime := repository.DefaultRuntimeSettings()
	if c.settingRepo != nil {
		runtime = c.settingRepo.GetRuntimeSettingsForInstansi(user.InstansiID)
	}
	intervalHari := req.IntervalHari
	if intervalHari <= 0 {
		intervalHari = runtime.ReminderDefaultIntervalDays
	}

	modelReq := model.CreateReminderRequest{
		IDContact:         req.IDContact,
		IDContacts:        contactIDs,
		InstansiID:        int(user.InstansiID),
		Pesan:             req.Pesan,
		TanggalMulai:      tanggalMulai,
		JumlahPengulangan: req.JumlahPengulangan,
		IntervalHari:      intervalHari,
		AutoGenerateCount: runtime.ReminderAutoGenerateCount,
	}

	reminders, err := service.GenerateReminders(modelReq, c.instansiRepo)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal membuat data reminder")
	}

	if c.subRepo != nil {
		if err := c.subRepo.EnsureCanCreateReminders(user.InstansiID, len(reminders)); err != nil {
			if repository.IsSubscriptionBusinessError(err) {
				return helper.Error(ctx, fiber.StatusPaymentRequired, err.Error())
			}
			return helper.Error(ctx, fiber.StatusInternalServerError, "Gagal memvalidasi paket langganan")
		}
	}

	batchID, err := c.repo.CreateBatchAndReminders(user.InstansiID, user.UserID, req.TargetMode, contactIDs, tanggalMulai, req.JumlahPengulangan, req.IntervalHari, reminders)
	if err != nil {
		log.Printf("request_id=%v instansi_id=%d user_id=%d gagal menyimpan reminder: %v", ctx.Locals("requestid"), user.InstansiID, user.UserID, err)
		return helper.Error(ctx, 500, "Gagal menyimpan reminder. Periksa data contact, instansi, dan struktur tabel reminder.")
	}

	return helper.Success(ctx, 201, "Reminder berhasil dibuat", fiber.Map{
		"batch_id":            batchID,
		"target_mode":         req.TargetMode,
		"contacts":            len(contactIDs),
		"created":             len(reminders),
		"auto_generate_count": runtime.ReminderAutoGenerateCount,
		"interval_hari":       intervalHari,
		"data":                reminders,
	})
}

func (c *ReminderController) GetAll(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)
	dateFrom := strings.TrimSpace(ctx.Query("date_from"))
	if dateFrom == "" {
		dateFrom = strings.TrimSpace(ctx.Query("tanggal_mulai"))
	}
	dateTo := strings.TrimSpace(ctx.Query("date_to"))
	if dateTo == "" {
		dateTo = strings.TrimSpace(ctx.Query("tanggal_sampai"))
	}

	data, err := c.repo.GetAll(user.Level, user.InstansiID, p.Limit, p.Offset, p.Search, dateFrom, dateTo)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil data")
	}

	total, err := c.repo.CountAll(user.Level, user.InstansiID, p.Search, dateFrom, dateTo)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung total data")
	}

	return helper.Success(ctx, 200, "Success", fiber.Map{
		"data": data,
		"meta": helper.PaginationMeta(p, total),
	})
}

func (c *ReminderController) GetByID(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)

	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}

	data, found, err := c.repo.GetByID(id, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Database error")
	}
	if !found {
		return helper.Error(ctx, 404, "Data tidak ditemukan")
	}

	return helper.Success(ctx, 200, "Success", data)
}

func (c *ReminderController) Update(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)

	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}

	req, ok := ctx.Locals(middleware.BodyKey).(dto.UpdateReminderRequest)
	if !ok {
		return helper.Error(ctx, 400, "Invalid request context")
	}

	var rm model.Reminder
	if req.IDContact != 0 {
		ids, err := c.repo.ResolveContactIDs(user.InstansiID, "one", req.IDContact, nil)
		if err != nil || len(ids) == 0 {
			return helper.Error(ctx, 400, "contact tidak ditemukan, tidak aktif, atau bukan milik instansi login")
		}
		rm.IDContact = req.IDContact
	}
	if req.Pesan != "" {
		rm.PesanReminder = req.Pesan
	}
	if req.Status != nil {
		rm.StatusReminder = *req.Status
	}
	if req.TanggalMulai != "" {
		tanggal, err := time.Parse("2006-01-02", req.TanggalMulai)
		if err != nil {
			return helper.Error(ctx, 400, "Format tanggal salah")
		}
		rm.WaktuKirimReminder = tanggal
	}

	if err := c.repo.Update(id, rm, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, 500, "Gagal update reminder")
	}

	return helper.Success(ctx, 200, "Reminder berhasil diupdate", nil)
}

func (c *ReminderController) Delete(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)

	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}

	if err := c.repo.Delete(id, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, 500, "Gagal delete")
	}

	return helper.Success(ctx, 200, "Berhasil dihapus", nil)
}

func (c *ReminderController) CountAllNoCondition(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)

	total, err := c.repo.CountAllNoCondition(user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung total data")
	}

	return helper.Success(ctx, 200, "Success", fiber.Map{"total": total})
}

func (c *ReminderController) CountReminderByStatus(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	status := ctx.Params("status")

	total, err := c.repo.CountReminderByStatus(status, user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung total data")
	}

	return helper.Success(ctx, 200, "Success", fiber.Map{"total": total})
}

func (c *ReminderController) Retry(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}
	if err := c.repo.Retry(id, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, 400, err.Error())
	}
	if c.hub != nil {
		c.hub.Broadcast(user.InstansiID, "reminder.retry", fiber.Map{"id_reminder": id, "status_reminder": "pending"})
	}
	return helper.Success(ctx, 200, "Reminder gagal berhasil dimasukkan ulang ke antrian", nil)
}

func (c *ReminderController) Cancel(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return helper.Error(ctx, 400, "Invalid ID")
	}
	if err := c.repo.Cancel(id, user.Level, user.InstansiID); err != nil {
		return helper.Error(ctx, 400, err.Error())
	}
	if c.hub != nil {
		c.hub.Broadcast(user.InstansiID, "reminder.cancelled", fiber.Map{"id_reminder": id, "status_reminder": "cancelled"})
	}
	return helper.Success(ctx, 200, "Reminder berhasil dibatalkan", nil)
}

func (c *ReminderController) DeliverySummary(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)

	data, err := c.repo.GetDeliverySummary(user.Level, user.InstansiID)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil ringkasan monitoring pengiriman")
	}
	return helper.Success(ctx, 200, "Success", data)
}

func (c *ReminderController) DeliveryLogs(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*utils.Claims)
	p := helper.ParsePagination(ctx)

	status := strings.TrimSpace(ctx.Query("status"))
	channel := strings.TrimSpace(ctx.Query("channel"))

	data, err := c.repo.GetDeliveryLogs(user.Level, user.InstansiID, p.Limit, p.Offset, status, channel, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal mengambil log pengiriman")
	}

	total, err := c.repo.CountDeliveryLogs(user.Level, user.InstansiID, status, channel, p.Search)
	if err != nil {
		return helper.Error(ctx, 500, "Gagal menghitung log pengiriman")
	}

	return helper.Success(ctx, 200, "Success", fiber.Map{
		"data": data,
		"meta": helper.PaginationMeta(p, total),
	})
}

func (c *ReminderController) StreamEvents(ctx *fiber.Ctx) error {
	claims, ok := ctx.Locals("user").(*utils.Claims)
	if !ok || claims == nil {
		return helper.Error(ctx, fiber.StatusUnauthorized, "Sesi realtime tidak valid")
	}

	if c.hub == nil {
		return helper.Error(ctx, fiber.StatusServiceUnavailable, "Realtime hub belum aktif")
	}

	ctx.Set("Content-Type", "text/event-stream")
	ctx.Set("Cache-Control", "no-cache, no-transform")
	ctx.Set("Connection", "keep-alive")
	ctx.Set("X-Accel-Buffering", "no")
	ctx.Set("Content-Encoding", "identity")
	ctx.Set("Access-Control-Allow-Credentials", "true")

	ctx.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		sub := c.hub.Subscribe(claims.InstansiID, claims.Level == "super_admin")
		defer c.hub.Unsubscribe(sub)

		_, _ = fmt.Fprintf(w, "retry: 60000\nevent: connected\ndata: {\"status\":\"connected\",\"stream\":\"reminder\",\"transport\":\"sse\"}\n\n")
		_ = w.Flush()

		ping := time.NewTicker(25 * time.Second)
		defer ping.Stop()

		for {
			select {
			case msg, ok := <-sub.C:
				if !ok {
					return
				}
				if _, err := fmt.Fprintf(w, "event: reminder\ndata: %s\n\n", msg); err != nil {
					return
				}
			case <-ping.C:
				if _, err := fmt.Fprintf(w, ": ping\n\n"); err != nil {
					return
				}
			}
			if err := w.Flush(); err != nil {
				return
			}
		}
	}))
	return nil
}
