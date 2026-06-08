package app

import (
	"context"
	"database/sql"
	"fmt"
	"manajemen_message/config"
	"manajemen_message/controller"
	"manajemen_message/dto"
	"manajemen_message/middleware"
	"manajemen_message/repository"
	"manajemen_message/service"
	"manajemen_message/utils"
	"manajemen_message/worker"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

func bearerToken(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(value), "bearer ") {
		return strings.TrimSpace(value[7:])
	}
	return value
}

func metricsGuard() fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := strings.TrimSpace(config.Env("METRICS_TOKEN", ""))
		if token == "" {
			if config.IsProduction() {
				return c.SendStatus(fiber.StatusNotFound)
			}
			return c.Next()
		}
		provided := bearerToken(c.Get("Authorization"))
		if provided == "" {
			provided = strings.TrimSpace(c.Get("X-Metrics-Token"))
		}
		if provided != token {
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		return c.Next()
	}
}

func storageAccessAllowed(c *fiber.Ctx) bool {
	if config.EnvBool("STORAGE_PUBLIC", !config.IsProduction()) {
		return true
	}
	storageToken := strings.TrimSpace(config.Env("STORAGE_ACCESS_TOKEN", ""))
	if storageToken != "" {
		provided := bearerToken(c.Get("Authorization"))
		if provided == "" {
			provided = strings.TrimSpace(c.Get("X-Storage-Token"))
		}
		if provided == storageToken {
			return true
		}
	}
	jwtToken := bearerToken(c.Get("Authorization"))
	if jwtToken == "" {
		jwtToken = strings.TrimSpace(c.Cookies("token"))
	}
	if jwtToken == "" {
		return false
	}
	_, err := utils.ParseToken(jwtToken)
	return err == nil
}

func configuredStorageHandler(repo *repository.SettingRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !storageAccessAllowed(c) {
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		settings := repo.GetRuntimeSettings()
		basePath := strings.TrimSpace(settings.StorageBasePath)
		if basePath == "" {
			basePath = "./storage"
		}
		requested := filepath.Clean(c.Params("*"))
		if requested == "." || strings.HasPrefix(requested, "..") || filepath.IsAbs(requested) {
			return c.SendStatus(fiber.StatusForbidden)
		}
		return c.SendFile(filepath.Join(basePath, requested))
	}
}

func Bootstrap(db *sql.DB) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit:    config.EnvInt("APP_BODY_LIMIT_MB", 10) * 1024 * 1024,
		ErrorHandler: middleware.ErrorHandler,
	})

	app.Use(requestid.New())
	app.Use(recover.New())

	realtimeHub := service.NewEventHub()
	middleware.SetAuthDB(db)

	// ========================
	// DEPENDENCY INJECTION
	// ========================
	repoSetting := repository.NewSettingRepository(db)
	settingsController := controller.NewSettingsController(repoSetting)
	dashboardController := controller.NewDashboardController(db)
	systemController := controller.NewSystemController(db, repoSetting)
	logController := controller.NewLogController(db)
	optionsController := controller.NewOptionsController(db)

	repoSubscription := repository.NewSubscriptionRepository(db)
	subscriptionController := controller.NewSubscriptionController(repoSubscription, repoSetting)
	realtimeController := controller.NewRealtimeController(realtimeHub, repoSetting)

	repoRBAC := repository.NewRBACRepository(db)
	rbacController := controller.NewRBACController(repoRBAC)

	repoContact := repository.NewContactRepository(db)
	contactController := controller.NewContactController(repoContact, repoSubscription)

	repoPetugas := repository.NewPetugasRepository(db)
	petugasController := controller.NewPetugasController(repoPetugas, repoSubscription)

	repoTemplateMessage := repository.NewTemplateMessageRepository(db)
	templateMessageController := controller.NewTemplateMessagesController(repoTemplateMessage)

	repoJenisAplikasi := repository.NewJenisAplikasiRepository(db)
	jenisAplikasiController := controller.NewJenisAplikasiController(repoJenisAplikasi)

	repoInstansi := repository.NewInstansiRepository(db)
	instansiController := controller.NewInstansiController(repoInstansi)

	repoReminder := repository.NewReminderRepository(db)
	reminderController := controller.NewReminderController(repoReminder, repoInstansi, repoSubscription, repoSetting, realtimeHub)

	repoAkun := repository.NewAkunRepository(db)
	akunController := controller.NewAkunController(repoAkun)
	authService := service.NewAuthService(repoAkun, repoPetugas, repoInstansi)
	authController := controller.NewAuthController(authService)

	repoJenisTemplate := repository.NewJenisTemplateRepository(db)
	jenisTemplateController := controller.NewJenisTemplateController(repoJenisTemplate)

	app.Use(cors.New(cors.Config{
		AllowOrigins:     config.Env("CORS_ALLOWED_ORIGINS", "http://localhost:3000"),
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Authorization,Content-Type,Accept,Origin,Cache-Control,Last-Event-ID,X-Requested-With",
		AllowCredentials: true,
	}))

	// ========================
	// WORKER
	// ========================
	if config.EnvBool("AUTO_START_WORKER", !config.IsProduction()) {
		go func() {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			worker.NewReminderWorker(repoReminder, repoJenisAplikasi, repoSetting, repoSubscription, realtimeHub).Start(ctx)
		}()
	}

	app.Get("/health", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	app.Get("/ready", func(c *fiber.Ctx) error {
		if err := db.Ping(); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not_ready", "database": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "ready", "database": "ok"})
	})
	app.Get("/metrics", metricsGuard(), func(c *fiber.Ctx) error {
		stats := db.Stats()
		c.Set("Content-Type", "text/plain; version=0.0.4")
		return c.SendString(fmt.Sprintf("db_open_connections %d\ndb_in_use_connections %d\ndb_idle_connections %d\n", stats.OpenConnections, stats.InUse, stats.Idle))
	})
	app.Get("/storage/*", configuredStorageHandler(repoSetting))

	api := app.Group("/api")
	api.Use(middleware.ApplicationModeMiddleware(db))
	api.Get("/public/subscription/plans", subscriptionController.PublicPlans)
	api.Post("/public/subscription/register", subscriptionController.Register)
	api.Get("/public/subscription/chat-whatsapp", subscriptionController.ChatWhatsapp)
	api.Post("/login", middleware.LoginRateLimiter(config.EnvInt("LOGIN_RATE_LIMIT_MAX", 10), config.EnvDuration("LOGIN_RATE_LIMIT_WINDOW", 5*time.Minute)), authController.Login)
	api.Post("/logout", authController.Logout)
	api.Get("/session", middleware.AuthMiddleware(), authController.Session)
	api.Put("/profile", middleware.AuthMiddleware(), middleware.ValidateRequest[dto.UpdateProfileRequest](), authController.UpdateProfile)
	api.Put("/profile/password", middleware.AuthMiddleware(), middleware.ValidateRequest[dto.ChangePasswordRequest](), authController.ChangePassword)
	api.Get("/dashboard/summary", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "dashboard.view"), dashboardController.Summary)
	api.Get("/system/status", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "system_status.view"), systemController.Status)
	api.Get("/audit-logs", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "audit_logs.view"), logController.AuditLogs)
	api.Get("/delivery-logs", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "delivery_logs.view"), reminderController.DeliveryLogs)
	api.Get("/reminder/stream", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "reminder.realtime"), reminderController.StreamEvents)
	api.Get("/realtime/status", middleware.AuthMiddleware(), realtimeController.Status)
	api.Get("/realtime/stream", middleware.AuthMiddleware(), realtimeController.Stream)

	options := api.Group("/options", middleware.AuthMiddleware())
	options.Get("/instansi", optionsController.Instansi)
	options.Get("/petugas", optionsController.Petugas)
	options.Get("/akun", optionsController.Akun)
	options.Get("/contacts", optionsController.Contacts)
	options.Get("/jenis-template", optionsController.JenisTemplate)
	options.Get("/jenis-aplikasi", optionsController.JenisAplikasi)
	options.Get("/roles", optionsController.Roles)
	options.Get("/permissions", optionsController.Permissions)
	options.Get("/subscription-plans", optionsController.SubscriptionPlans)
	api.Use(middleware.AuditMiddleware(db))
	api.Use(middleware.RealtimeBroadcastMiddleware(realtimeHub))

	// Permission granular: setiap endpoint memakai permission spesifik sesuai aksi.
	contact := api.Group("/contact", middleware.AuthMiddleware())
	contact.Post("", middleware.PermissionMiddleware(db, "contact.create"), middleware.ValidateRequest[dto.CreateContactRequest](), contactController.Create)
	contact.Get("", middleware.PermissionMiddleware(db, "contact.list"), contactController.GetAll)
	contact.Get("/countAllNoCondition", middleware.PermissionMiddleware(db, "contact.list"), contactController.CountAllNoCondition)
	contact.Post("/:id/test-telegram", middleware.PermissionMiddleware(db, "contact.update"), middleware.ValidateRequest[dto.TestContactMessageRequest](), contactController.TestTelegram)
	contact.Post("/:id/test-whatsapp", middleware.PermissionMiddleware(db, "contact.update"), middleware.ValidateRequest[dto.TestContactMessageRequest](), contactController.TestWhatsApp)
	contact.Get("/:id", middleware.PermissionMiddleware(db, "contact.detail"), contactController.GetByID)
	contact.Put("/:id", middleware.PermissionMiddleware(db, "contact.update"), middleware.ValidateRequest[dto.UpdateContactRequest](), contactController.Update)
	contact.Delete("/:id", middleware.PermissionMiddleware(db, "contact.delete"), contactController.Delete)

	petugas := api.Group("/petugas", middleware.AuthMiddleware())
	petugas.Post("", middleware.PermissionMiddleware(db, "petugas.create"), middleware.ValidateRequest[dto.CreatePetugasRequest](), petugasController.Create)
	petugas.Get("", middleware.PermissionMiddleware(db, "petugas.list"), petugasController.GetAll)
	petugas.Get("/countAllNoCondition", middleware.PermissionMiddleware(db, "petugas.list"), petugasController.CountAllNoCondition)
	petugas.Get("/:id", middleware.PermissionMiddleware(db, "petugas.detail"), petugasController.GetByID)
	petugas.Put("/:id", middleware.PermissionMiddleware(db, "petugas.update"), middleware.ValidateRequest[dto.UpdatePetugasRequest](), petugasController.Update)
	petugas.Delete("/:id", middleware.PermissionMiddleware(db, "petugas.delete"), petugasController.Delete)

	template := api.Group("/template_message", middleware.AuthMiddleware())
	template.Post("", middleware.PermissionMiddleware(db, "template.create"), middleware.ValidateRequest[dto.CreateTemplateMessageRequest](), templateMessageController.Create)
	template.Get("", middleware.PermissionMiddleware(db, "template.list"), templateMessageController.GetAll)
	template.Get("/by-type", middleware.PermissionMiddleware(db, "template.detail"), templateMessageController.GetByType)
	template.Get("/:id", middleware.PermissionMiddleware(db, "template.detail"), templateMessageController.GetByID)
	template.Put("/:id", middleware.PermissionMiddleware(db, "template.update"), middleware.ValidateRequest[dto.UpdateTemplateMessageRequest](), templateMessageController.Update)
	template.Delete("/:id", middleware.PermissionMiddleware(db, "template.delete"), templateMessageController.Delete)

	jenis := api.Group("/jenis_aplikasi", middleware.AuthMiddleware())
	jenis.Post("", middleware.PermissionMiddleware(db, "jenis_aplikasi.create"), middleware.ValidateRequest[dto.CreateJenisAplikasiRequest](), jenisAplikasiController.Create)
	jenis.Get("", middleware.PermissionMiddleware(db, "jenis_aplikasi.list"), jenisAplikasiController.GetAll)
	jenis.Get("/:id", middleware.PermissionMiddleware(db, "jenis_aplikasi.detail"), jenisAplikasiController.GetByID)
	jenis.Put("/:id", middleware.PermissionMiddleware(db, "jenis_aplikasi.update"), middleware.ValidateRequest[dto.UpdateJenisAplikasiRequest](), jenisAplikasiController.Update)
	jenis.Delete("/:id", middleware.PermissionMiddleware(db, "jenis_aplikasi.delete"), jenisAplikasiController.Delete)

	reminder := api.Group("/reminder", middleware.AuthMiddleware())
	reminder.Post("", middleware.PermissionMiddleware(db, "reminder.create"), middleware.ValidateRequest[dto.CreateReminderRequest](), reminderController.Create)
	reminder.Get("", middleware.PermissionMiddleware(db, "reminder.list"), reminderController.GetAll)
	reminder.Get("/countAllNoCondition", middleware.PermissionMiddleware(db, "reminder.list"), reminderController.CountAllNoCondition)
	reminder.Get("/CountReminderByStatus/:status", middleware.PermissionMiddleware(db, "reminder.list"), reminderController.CountReminderByStatus)
	reminder.Get("/delivery-summary", middleware.PermissionMiddleware(db, "reminder.monitor"), reminderController.DeliverySummary)
	reminder.Get("/delivery-logs", middleware.PermissionMiddleware(db, "reminder.monitor"), reminderController.DeliveryLogs)
	reminder.Post("/:id/retry", middleware.PermissionMiddleware(db, "reminder.retry"), reminderController.Retry)
	reminder.Post("/:id/cancel", middleware.PermissionMiddleware(db, "reminder.cancel"), reminderController.Cancel)
	reminder.Get("/:id", middleware.PermissionMiddleware(db, "reminder.detail"), reminderController.GetByID)
	reminder.Put("/:id", middleware.PermissionMiddleware(db, "reminder.update"), middleware.ValidateRequest[dto.UpdateReminderRequest](), reminderController.Update)
	reminder.Delete("/:id", middleware.PermissionMiddleware(db, "reminder.delete"), reminderController.Delete)

	jenisTemplate := api.Group("/jenis_template", middleware.AuthMiddleware())
	jenisTemplate.Post("", middleware.PermissionMiddleware(db, "jenis_template.create"), middleware.ValidateRequest[dto.CreateJenisTemplateRequest](), jenisTemplateController.Create)
	jenisTemplate.Get("", middleware.PermissionMiddleware(db, "jenis_template.list"), jenisTemplateController.GetAll)
	jenisTemplate.Get("/:id", middleware.PermissionMiddleware(db, "jenis_template.detail"), jenisTemplateController.GetByID)
	jenisTemplate.Put("/:id", middleware.PermissionMiddleware(db, "jenis_template.update"), middleware.ValidateRequest[dto.UpdateJenisTemplateRequest](), jenisTemplateController.Update)
	jenisTemplate.Delete("/:id", middleware.PermissionMiddleware(db, "jenis_template.delete"), jenisTemplateController.Delete)

	akun := api.Group("/akun", middleware.AuthMiddleware())
	akun.Post("", middleware.PermissionMiddleware(db, "akun.create"), middleware.ValidateRequest[dto.CreateAkunRequest](), akunController.Create)
	akun.Get("", middleware.PermissionMiddleware(db, "akun.list"), akunController.GetAll)
	akun.Get("/by-petugas/:petugas_id", middleware.PermissionMiddleware(db, "akun.detail"), akunController.GetByPetugas)
	akun.Get("/:id", middleware.PermissionMiddleware(db, "akun.detail"), akunController.GetByID)
	akun.Put("/:id", middleware.PermissionMiddleware(db, "akun.update"), middleware.ValidateRequest[dto.UpdateAkunRequest](), akunController.Update)
	akun.Delete("/:id", middleware.PermissionMiddleware(db, "akun.delete"), akunController.Delete)

	instansi := api.Group("/instansi", middleware.AuthMiddleware())
	instansi.Get("", middleware.PermissionMiddleware(db, "instansi.list"), instansiController.GetAll)
	instansi.Post("/:id/test-telegram", middleware.PermissionMiddleware(db, "instansi.update"), middleware.ValidateRequest[dto.TestTelegramRequest](), instansiController.TestTelegram)
	instansi.Get("/:id", middleware.PermissionMiddleware(db, "instansi.detail"), instansiController.GetByID)
	instansi.Post("", middleware.PermissionMiddleware(db, "instansi.create"), middleware.ValidateRequest[dto.CreateInstansiRequest](), instansiController.Create)
	instansi.Put("/:id", middleware.PermissionMiddleware(db, "instansi.update"), middleware.ValidateRequest[dto.UpdateInstansiRequest](), instansiController.Update)
	instansi.Delete("/:id", middleware.PermissionMiddleware(db, "instansi.delete"), instansiController.Delete)

	subscription := api.Group("/subscription", middleware.AuthMiddleware())
	subscription.Get("/plans", middleware.PermissionMiddleware(db, "subscription.detail"), subscriptionController.Plans)
	subscription.Post("/plans", middleware.PermissionMiddleware(db, "subscription.plan.create"), middleware.ValidateRequest[dto.CreateSubscriptionPlanRequest](), subscriptionController.CreatePlan)
	subscription.Get("/plans/:id", middleware.PermissionMiddleware(db, "subscription.detail"), subscriptionController.PlanDetail)
	subscription.Put("/plans/:id", middleware.PermissionMiddleware(db, "subscription.plan.update"), middleware.ValidateRequest[dto.UpdateSubscriptionPlanRequest](), subscriptionController.UpdatePlan)
	subscription.Delete("/plans/:id", middleware.PermissionMiddleware(db, "subscription.plan.delete"), subscriptionController.DeletePlan)
	subscription.Get("/active", middleware.PermissionMiddleware(db, "subscription.detail"), subscriptionController.Active)
	subscription.Get("/payments", middleware.PermissionMiddleware(db, "subscription.payment.list"), subscriptionController.Payments)
	subscription.Post("/payments/:id/verify", middleware.PermissionMiddleware(db, "subscription.payment.verify"), middleware.ValidateRequest[dto.VerifyPaymentRequest](), subscriptionController.VerifyPayment)
	subscription.Get("", middleware.PermissionMiddleware(db, "subscription.list"), subscriptionController.Subscriptions)
	subscription.Post("/assign", middleware.PermissionMiddleware(db, "subscription.assign"), middleware.ValidateRequest[dto.AssignSubscriptionRequest](), subscriptionController.Assign)
	subscription.Get("/:id", middleware.PermissionMiddleware(db, "subscription.detail"), subscriptionController.SubscriptionDetail)
	subscription.Put("/:id", middleware.PermissionMiddleware(db, "subscription.update"), middleware.ValidateRequest[dto.UpdateSubscriptionRequest](), subscriptionController.UpdateSubscription)
	subscription.Delete("/:id", middleware.PermissionMiddleware(db, "subscription.delete"), subscriptionController.DeleteSubscription)
	subscription.Post("/:id/payment-proof", middleware.PermissionMiddleware(db, "subscription.payment.upload"), subscriptionController.UploadPaymentProof)

	settings := api.Group("/settings", middleware.AuthMiddleware())
	settings.Get("", middleware.PermissionMiddleware(db, "settings.list"), settingsController.GetAll)
	settings.Get("/runtime", middleware.PermissionMiddleware(db, "settings.list"), settingsController.Runtime)
	settings.Post("", middleware.PermissionMiddleware(db, "settings.update"), middleware.ValidateRequest[dto.UpsertSettingRequest](), settingsController.Upsert)

	access := api.Group("/access", middleware.AuthMiddleware())
	access.Get("/me", rbacController.MyPermissions)
	access.Get("/roles", middleware.PermissionMiddleware(db, "role.list"), rbacController.Roles)
	access.Post("/roles", middleware.PermissionMiddleware(db, "role.create"), middleware.ValidateRequest[dto.CreateRoleRequest](), rbacController.CreateRole)
	access.Get("/roles/:role_id", middleware.PermissionMiddleware(db, "role.detail"), rbacController.RoleDetail)
	access.Put("/roles/:role_id", middleware.PermissionMiddleware(db, "role.update"), middleware.ValidateRequest[dto.UpdateRoleRequest](), rbacController.UpdateRole)
	access.Delete("/roles/:role_id", middleware.PermissionMiddleware(db, "role.delete"), rbacController.DeleteRole)
	access.Get("/permissions", middleware.PermissionMiddleware(db, "role.list"), rbacController.Permissions)
	access.Get("/role-permissions/:role_id", middleware.PermissionMiddleware(db, "role.detail"), rbacController.RolePermissions)
	access.Put("/role-permissions/:role_id", middleware.PermissionMiddleware(db, "role.assign_permission"), middleware.ValidateRequest[dto.UpdateRolePermissionsRequest](), rbacController.UpdateRolePermissions)
	access.Get("/account-roles", middleware.PermissionMiddleware(db, "akun.assign_role"), rbacController.AccountRoles)
	access.Put("/account-roles/:akun_id", middleware.PermissionMiddleware(db, "akun.assign_role"), middleware.ValidateRequest[dto.UpdateAccountRolesRequest](), rbacController.UpdateAccountRoles)

	// ========================
	// CANONICAL API ALIASES (kebab/plural routes)
	// ========================
	contacts := api.Group("/contacts", middleware.AuthMiddleware())
	contacts.Post("", middleware.PermissionMiddleware(db, "contacts.create"), middleware.ValidateRequest[dto.CreateContactRequest](), contactController.Create)
	contacts.Get("", middleware.PermissionMiddleware(db, "contacts.view"), contactController.GetAll)
	contacts.Get("/countAllNoCondition", middleware.PermissionMiddleware(db, "contacts.view"), contactController.CountAllNoCondition)
	contacts.Post("/:id/test-telegram", middleware.PermissionMiddleware(db, "contacts.update"), middleware.ValidateRequest[dto.TestContactMessageRequest](), contactController.TestTelegram)
	contacts.Post("/:id/test-whatsapp", middleware.PermissionMiddleware(db, "contacts.update"), middleware.ValidateRequest[dto.TestContactMessageRequest](), contactController.TestWhatsApp)
	contacts.Get("/:id", middleware.PermissionMiddleware(db, "contacts.view"), contactController.GetByID)
	contacts.Put("/:id", middleware.PermissionMiddleware(db, "contacts.update"), middleware.ValidateRequest[dto.UpdateContactRequest](), contactController.Update)
	contacts.Delete("/:id", middleware.PermissionMiddleware(db, "contacts.delete"), contactController.Delete)

	reminders := api.Group("/reminders", middleware.AuthMiddleware())
	reminders.Post("", middleware.PermissionMiddleware(db, "reminder.create"), middleware.ValidateRequest[dto.CreateReminderRequest](), reminderController.Create)
	reminders.Get("", middleware.PermissionMiddleware(db, "reminder.list"), reminderController.GetAll)
	reminders.Get("/countAllNoCondition", middleware.PermissionMiddleware(db, "reminder.list"), reminderController.CountAllNoCondition)
	reminders.Get("/CountReminderByStatus/:status", middleware.PermissionMiddleware(db, "reminder.list"), reminderController.CountReminderByStatus)
	reminders.Get("/delivery-summary", middleware.PermissionMiddleware(db, "reminder.monitor"), reminderController.DeliverySummary)
	reminders.Get("/delivery-logs", middleware.PermissionMiddleware(db, "reminder.monitor"), reminderController.DeliveryLogs)
	reminders.Post("/:id/retry", middleware.PermissionMiddleware(db, "reminder.retry"), reminderController.Retry)
	reminders.Post("/:id/cancel", middleware.PermissionMiddleware(db, "reminder.cancel"), reminderController.Cancel)
	reminders.Get("/:id", middleware.PermissionMiddleware(db, "reminder.detail"), reminderController.GetByID)
	reminders.Put("/:id", middleware.PermissionMiddleware(db, "reminder.update"), middleware.ValidateRequest[dto.UpdateReminderRequest](), reminderController.Update)
	reminders.Delete("/:id", middleware.PermissionMiddleware(db, "reminder.delete"), reminderController.Delete)

	templatesCanonical := api.Group("/template-messages", middleware.AuthMiddleware())
	templatesCanonical.Post("", middleware.PermissionMiddleware(db, "template_messages.create"), middleware.ValidateRequest[dto.CreateTemplateMessageRequest](), templateMessageController.Create)
	templatesCanonical.Get("", middleware.PermissionMiddleware(db, "template_messages.view"), templateMessageController.GetAll)
	templatesCanonical.Get("/by-type", middleware.PermissionMiddleware(db, "template_messages.view"), templateMessageController.GetByType)
	templatesCanonical.Get("/:id", middleware.PermissionMiddleware(db, "template_messages.view"), templateMessageController.GetByID)
	templatesCanonical.Put("/:id", middleware.PermissionMiddleware(db, "template_messages.update"), middleware.ValidateRequest[dto.UpdateTemplateMessageRequest](), templateMessageController.Update)
	templatesCanonical.Delete("/:id", middleware.PermissionMiddleware(db, "template_messages.delete"), templateMessageController.Delete)

	jenisAplikasiCanonical := api.Group("/jenis-aplikasi", middleware.AuthMiddleware())
	jenisAplikasiCanonical.Post("", middleware.PermissionMiddleware(db, "jenis_aplikasi.create"), middleware.ValidateRequest[dto.CreateJenisAplikasiRequest](), jenisAplikasiController.Create)
	jenisAplikasiCanonical.Get("", middleware.PermissionMiddleware(db, "jenis_aplikasi.list"), jenisAplikasiController.GetAll)
	jenisAplikasiCanonical.Get("/:id", middleware.PermissionMiddleware(db, "jenis_aplikasi.detail"), jenisAplikasiController.GetByID)
	jenisAplikasiCanonical.Put("/:id", middleware.PermissionMiddleware(db, "jenis_aplikasi.update"), middleware.ValidateRequest[dto.UpdateJenisAplikasiRequest](), jenisAplikasiController.Update)
	jenisAplikasiCanonical.Delete("/:id", middleware.PermissionMiddleware(db, "jenis_aplikasi.delete"), jenisAplikasiController.Delete)

	jenisTemplateCanonical := api.Group("/jenis-template", middleware.AuthMiddleware())
	jenisTemplateCanonical.Post("", middleware.PermissionMiddleware(db, "jenis_template.create"), middleware.ValidateRequest[dto.CreateJenisTemplateRequest](), jenisTemplateController.Create)
	jenisTemplateCanonical.Get("", middleware.PermissionMiddleware(db, "jenis_template.list"), jenisTemplateController.GetAll)
	jenisTemplateCanonical.Get("/:id", middleware.PermissionMiddleware(db, "jenis_template.detail"), jenisTemplateController.GetByID)
	jenisTemplateCanonical.Put("/:id", middleware.PermissionMiddleware(db, "jenis_template.update"), middleware.ValidateRequest[dto.UpdateJenisTemplateRequest](), jenisTemplateController.Update)
	jenisTemplateCanonical.Delete("/:id", middleware.PermissionMiddleware(db, "jenis_template.delete"), jenisTemplateController.Delete)

	api.Get("/payments", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "subscription.payment.list"), subscriptionController.Payments)
	api.Post("/payments/:id/verify", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "subscription.payment.verify"), middleware.ValidateRequest[dto.VerifyPaymentRequest](), subscriptionController.VerifyPayment)
	api.Get("/roles", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "role.list"), rbacController.Roles)
	api.Post("/roles", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "role.create"), middleware.ValidateRequest[dto.CreateRoleRequest](), rbacController.CreateRole)
	api.Get("/roles/:role_id", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "role.detail"), rbacController.RoleDetail)
	api.Put("/roles/:role_id", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "role.update"), middleware.ValidateRequest[dto.UpdateRoleRequest](), rbacController.UpdateRole)
	api.Delete("/roles/:role_id", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "role.delete"), rbacController.DeleteRole)
	api.Get("/permissions", middleware.AuthMiddleware(), middleware.PermissionMiddleware(db, "role.list"), rbacController.Permissions)

	return app
}
