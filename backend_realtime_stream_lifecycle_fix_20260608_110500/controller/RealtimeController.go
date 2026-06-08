package controller

import (
	"bufio"
	"fmt"
	"manajemen_message/helper"
	"manajemen_message/repository"
	"manajemen_message/service"
	"manajemen_message/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

type RealtimeController struct {
	hub          *service.EventHub
	settingsRepo *repository.SettingRepository
}

func NewRealtimeController(hub *service.EventHub, settingsRepo *repository.SettingRepository) *RealtimeController {
	return &RealtimeController{hub: hub, settingsRepo: settingsRepo}
}

func (c *RealtimeController) runtimeFor(instansiID int64) repository.RuntimeSettings {
	if c.settingsRepo == nil {
		return repository.DefaultRuntimeSettings()
	}
	return c.settingsRepo.GetRuntimeSettingsForInstansi(instansiID)
}

func (c *RealtimeController) Status(ctx *fiber.Ctx) error {
	claims, ok := ctx.Locals("user").(*utils.Claims)
	if !ok || claims == nil {
		return helper.Error(ctx, fiber.StatusUnauthorized, "Sesi realtime tidak valid")
	}
	settings := c.runtimeFor(claims.InstansiID)
	if c.hub == nil {
		return helper.Success(ctx, fiber.StatusOK, "Realtime hub belum aktif", fiber.Map{
			"enabled": false,
			"status":  "unavailable",
		})
	}
	return helper.Success(ctx, fiber.StatusOK, "Realtime siap", fiber.Map{
		"enabled":                   settings.RealtimeEnabled,
		"status":                    "ready",
		"transport":                 settings.RealtimeTransport,
		"mode":                      settings.RealtimeMode,
		"connected_clients":         c.hub.Count(),
		"reconnect_min_ms":          settings.RealtimeReconnectMinMs,
		"reconnect_max_ms":          settings.RealtimeReconnectMaxMs,
		"single_connection_per_tab": settings.RealtimeSingleConnectionPerTab,
		"preflight_enabled":         settings.RealtimePreflightEnabled,
		"manual_reconnect":          settings.RealtimeManualReconnect,
		"fallback_polling_ms":       settings.RealtimeFallbackPollingMs,
	})
}

func (c *RealtimeController) Stream(ctx *fiber.Ctx) error {
	claims, ok := ctx.Locals("user").(*utils.Claims)
	if !ok || claims == nil {
		return helper.Error(ctx, fiber.StatusUnauthorized, "Sesi realtime tidak valid")
	}
	if c.hub == nil {
		return helper.Error(ctx, fiber.StatusServiceUnavailable, "Realtime hub belum aktif")
	}
	settings := c.runtimeFor(claims.InstansiID)
	if !settings.RealtimeEnabled {
		return helper.Error(ctx, fiber.StatusServiceUnavailable, "Realtime sedang dinonaktifkan di konfigurasi")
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

		_, _ = fmt.Fprintf(w, "retry: 60000\nevent: connected\ndata: {\"status\":\"connected\",\"stream\":\"global\",\"transport\":\"sse\"}\n\n")
		_ = w.Flush()

		ping := time.NewTicker(25 * time.Second)
		defer ping.Stop()

		for {
			select {
			case msg, ok := <-sub.C:
				if !ok {
					return
				}
				if _, err := fmt.Fprintf(w, "event: realtime\ndata: %s\n\n", msg); err != nil {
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
