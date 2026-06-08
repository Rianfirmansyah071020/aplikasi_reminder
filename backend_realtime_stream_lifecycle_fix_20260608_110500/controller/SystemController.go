package controller

import (
	"database/sql"
	"runtime"
	"time"

	"manajemen_message/config"
	"manajemen_message/helper"
	"manajemen_message/repository"

	"github.com/gofiber/fiber/v2"
)

type SystemController struct {
	db        *sql.DB
	settings  *repository.SettingRepository
	startedAt time.Time
}

func NewSystemController(db *sql.DB, settings *repository.SettingRepository) *SystemController {
	return &SystemController{db: db, settings: settings, startedAt: time.Now()}
}

func (c *SystemController) Status(ctx *fiber.Ctx) error {
	databaseStatus := "ok"
	if c.db == nil || c.db.Ping() != nil {
		databaseStatus = "error"
	}
	settings := repository.DefaultRuntimeSettings()
	if c.settings != nil {
		settings = c.settings.GetRuntimeSettings()
	}
	return helper.Success(ctx, fiber.StatusOK, "Status sistem berhasil dimuat", fiber.Map{
		"app_status":      "ok",
		"database_status": databaseStatus,
		"worker_status":   map[bool]string{true: "enabled", false: "disabled"}[settings.WorkerEnabled],
		"realtime_status": "enabled",
		"version":         config.Env("APP_VERSION", "1.0.0"),
		"environment":     config.Env("APP_ENV", "development"),
		"uptime_seconds":  int(time.Since(c.startedAt).Seconds()),
		"go_version":      runtime.Version(),
	})
}
