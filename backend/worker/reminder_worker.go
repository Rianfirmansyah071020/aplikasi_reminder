package worker

import (
	"context"
	"fmt"
	"log"
	"manajemen_message/config"
	"manajemen_message/model"
	"manajemen_message/repository"
	"manajemen_message/service"
	"manajemen_message/utils"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

type ReminderWorker struct {
	reminderRepo     *repository.ReminderRepository
	appRepo          *repository.JenisAplikasiRepository
	settingRepo      *repository.SettingRepository
	subscriptionRepo *repository.SubscriptionRepository
	hub              *service.EventHub
}

func NewReminderWorker(r *repository.ReminderRepository, a *repository.JenisAplikasiRepository, s *repository.SettingRepository, subscriptionRepo *repository.SubscriptionRepository, hub ...*service.EventHub) *ReminderWorker {
	var h *service.EventHub
	if len(hub) > 0 {
		h = hub[0]
	}
	return &ReminderWorker{reminderRepo: r, appRepo: a, settingRepo: s, subscriptionRepo: subscriptionRepo, hub: h}
}

func parseClock(value string, fallbackHour int, fallbackMinute int) (int, int) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return fallbackHour, fallbackMinute
	}
	h, errH := strconv.Atoi(parts[0])
	m, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return fallbackHour, fallbackMinute
	}
	return h, m
}

func windowBounds(settings repository.RuntimeSettings) (time.Time, time.Time) {
	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		loc = time.Local
	}
	now := time.Now().In(loc)
	sh, sm := parseClock(settings.SendStart, 6, 30)
	eh, em := parseClock(settings.SendEnd, 21, 0)
	start := time.Date(now.Year(), now.Month(), now.Day(), sh, sm, 0, 0, loc)
	end := time.Date(now.Year(), now.Month(), now.Day(), eh, em, 0, 0, loc)
	return start, end
}

func isAllowedToSend(settings repository.RuntimeSettings) bool {
	start, end := windowBounds(settings)
	now := time.Now().In(start.Location())
	return !now.Before(start) && now.Before(end)
}

type RateLimiter struct{ ticker *time.Ticker }

func NewRateLimiter(msgPerSec int) *RateLimiter {
	if msgPerSec <= 0 {
		msgPerSec = 1
	}
	return &RateLimiter{ticker: time.NewTicker(time.Second / time.Duration(msgPerSec))}
}

func (r *RateLimiter) Wait() { <-r.ticker.C }
func (r *RateLimiter) Stop() {
	if r != nil && r.ticker != nil {
		r.ticker.Stop()
	}
}

func (w *ReminderWorker) runtimeSettings() repository.RuntimeSettings {
	if w.settingRepo == nil {
		return repository.DefaultRuntimeSettings()
	}
	return w.settingRepo.GetRuntimeSettings()
}

func (w *ReminderWorker) runtimeSettingsFor(instansiID int64) repository.RuntimeSettings {
	if w.settingRepo == nil {
		return repository.DefaultRuntimeSettings()
	}
	return w.settingRepo.GetRuntimeSettingsForInstansi(instansiID)
}

func (w *ReminderWorker) broadcast(instansiID int, event string, payload interface{}) {
	if w.hub != nil {
		w.hub.Broadcast(int64(instansiID), event, payload)
	}
}

func normalizeChannel(appName string) string {
	return strings.ToLower(strings.TrimSpace(appName))
}

func messagePolicyFromRuntime(settings repository.RuntimeSettings) service.MessageSafetyPolicy {
	policy := service.DefaultMessageSafetyPolicy()
	policy.SafeMode = settings.MessageSafeMode
	if settings.MessageMaxChars > 0 {
		policy.MaxChars = settings.MessageMaxChars
	}
	if settings.MessageMaxLinks >= 0 {
		policy.MaxLinks = settings.MessageMaxLinks
	}
	if settings.MessageMaxRepeatedChar > 0 {
		policy.MaxRepeatedChar = settings.MessageMaxRepeatedChar
	}
	policy.AppendOptOutNote = settings.MessageAppendOptOutNote
	if strings.TrimSpace(settings.MessageOptOutText) != "" {
		policy.OptOutText = settings.MessageOptOutText
	}
	policy.CollapseWhitespace = settings.MessageCollapseWhitespace
	policy.SoftenSpammyLanguage = settings.MessageSoftenSpammyLanguage
	return policy
}

func (w *ReminderWorker) saveDeliveryLog(input model.DeliveryLogInput) {
	if input.Attempt <= 0 {
		input.Attempt = w.reminderRepo.NextDeliveryAttempt(input.ReminderID, input.Channel)
	}
	id, err := w.reminderRepo.CreateDeliveryLog(input)
	if err != nil {
		log.Println("Create delivery log failed:", err)
		return
	}
	w.broadcast(input.InstansiID, "delivery_log.created", map[string]interface{}{
		"id":            id,
		"reminder_id":   input.ReminderID,
		"instansi_id":   input.InstansiID,
		"channel":       input.Channel,
		"target":        input.Target,
		"status":        input.Status,
		"response_code": input.ResponseCode,
		"error_message": input.ErrorMessage,
		"duration_ms":   input.DurationMS,
		"attempt":       input.Attempt,
	})
}

func (w *ReminderWorker) recoverStaleJobs() {
	timeout := time.Duration(config.EnvInt("REMINDER_PROCESSING_TIMEOUT_MIN", 10)) * time.Minute
	if rows, err := w.reminderRepo.RecoverStaleProcessing(timeout); err != nil {
		log.Println("Recover stale processing failed:", err)
	} else if rows > 0 {
		log.Printf("Recovered %d stale processing reminders", rows)
	}

	expireHours := config.EnvInt("REMINDER_EXPIRE_AFTER_HOURS", 48)
	if expireHours > 0 {
		if rows, err := w.reminderRepo.ExpireOldPending(time.Duration(expireHours) * time.Hour); err != nil {
			log.Println("Expire old pending failed:", err)
		} else if rows > 0 {
			log.Printf("Expired %d old pending reminders", rows)
		}
	}
}

func (w *ReminderWorker) checkSubscription(instansiID int, reminderID int, channel string, target string) error {
	if w.subscriptionRepo == nil {
		return nil
	}
	if err := w.subscriptionRepo.EnsureCanSendChannel(int64(instansiID), channel); err != nil {
		w.saveDeliveryLog(model.DeliveryLogInput{
			ReminderID:   reminderID,
			InstansiID:   instansiID,
			Channel:      channel,
			Target:       target,
			Status:       "failed",
			ResponseCode: "SUBSCRIPTION",
			ErrorMessage: err.Error(),
		})
		return err
	}
	return nil
}

func (w *ReminderWorker) sendWithRetry(client service.NotificationClient, target, message, name string, maxAttempts int) (service.SendResult, error, int, int64) {
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	var result service.SendResult
	var sendErr error
	var totalDuration int64
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		started := time.Now()
		result, sendErr = client.SendMessage(target, message, name)
		totalDuration += time.Since(started).Milliseconds()
		if sendErr == nil {
			return result, nil, attempt, totalDuration
		}
		if attempt < maxAttempts {
			time.Sleep(time.Duration(attempt*attempt) * time.Second)
		}
	}
	return result, sendErr, maxAttempts, totalDuration
}

func (w *ReminderWorker) Start(ctx context.Context) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for {
		select {
		case <-ctx.Done():
			log.Println("Reminder worker stopped")
			return
		default:
		}

		w.recoverStaleJobs()

		settings := w.runtimeSettings()
		interval := time.Duration(settings.WorkerIntervalSeconds) * time.Second
		if interval <= 0 {
			interval = time.Duration(config.EnvInt("WORKER_INTERVAL_SECONDS", 30)) * time.Second
		}
		if !settings.WorkerEnabled {
			time.Sleep(interval)
			continue
		}
		maxSendAttempts := settings.MaxRetry + 1
		if maxSendAttempts <= 0 {
			maxSendAttempts = config.EnvInt("WA_RETRY_LIMIT", 2) + 1
		}

		reminders, err := w.reminderRepo.GetPending(settings.BatchSize)
		if err != nil {
			log.Println("Fetch reminder error:", err)
			time.Sleep(interval)
			continue
		}
		if len(reminders) == 0 {
			time.Sleep(interval)
			continue
		}

		apps, err := w.appRepo.GetActive()
		if err != nil {
			log.Println("Fetch app error:", err)
			time.Sleep(interval)
			continue
		}
		if len(apps) == 0 {
			for _, reminder := range reminders {
				_ = w.reminderRepo.UpdateStatus(reminder.IDReminder, "failed")
				w.broadcast(reminder.InstansiID, "reminder.failed", map[string]interface{}{"id_reminder": reminder.IDReminder, "status_reminder": "failed", "reason": "tidak ada channel aktif"})
			}
			time.Sleep(interval)
			continue
		}

		for _, reminder := range reminders {
			reminderSettings := w.runtimeSettingsFor(int64(reminder.InstansiID))
			if !isAllowedToSend(reminderSettings) {
				continue
			}
			if err := w.reminderRepo.SetProcessing(reminder.IDReminder); err != nil {
				if strings.Contains(err.Error(), "status bukan pending") || strings.Contains(err.Error(), "worker lain") {
					continue
				}
				log.Println("Set processing status skipped:", err)
			} else {
				w.broadcast(reminder.InstansiID, "reminder.processing", map[string]interface{}{"id_reminder": reminder.IDReminder, "status_reminder": "processing"})
			}

			deliveredCount := 0
			failedCount := 0

			waLimiter := NewRateLimiter(reminderSettings.WhatsappPerSecond)
			tgLimiter := NewRateLimiter(reminderSettings.TelegramPerSecond)
			messagePolicy := messagePolicyFromRuntime(reminderSettings)

			for _, app := range apps {
				channel := normalizeChannel(app.NamaAplikasi)
				if channel != "whatsapp" && channel != "telegram" {
					continue
				}
				client := service.GetClient(channel, reminder.TokenInstansi, reminder.TokenTelegramBot)
				if client == nil {
					failedCount++
					w.saveDeliveryLog(model.DeliveryLogInput{ReminderID: reminder.IDReminder, InstansiID: reminder.InstansiID, Channel: channel, Target: "", Status: "failed", ResponseCode: "CONFIG", ErrorMessage: "client not found"})
					_ = w.reminderRepo.IncrementMessageUsage(reminder.InstansiID, channel, 0, 1)
					continue
				}

				var target string
				switch channel {
				case "whatsapp":
					if strings.TrimSpace(reminder.TokenInstansi) == "" {
						failedCount++
						w.saveDeliveryLog(model.DeliveryLogInput{ReminderID: reminder.IDReminder, InstansiID: reminder.InstansiID, Channel: channel, Target: reminder.Phone, Status: "failed", ResponseCode: "CONFIG", ErrorMessage: "token WhatsApp instansi kosong"})
						_ = w.reminderRepo.IncrementMessageUsage(reminder.InstansiID, channel, 0, 1)
						continue
					}
					if reminder.Phone == "" {
						failedCount++
						w.saveDeliveryLog(model.DeliveryLogInput{ReminderID: reminder.IDReminder, InstansiID: reminder.InstansiID, Channel: channel, Target: "", Status: "failed", ResponseCode: "TARGET", ErrorMessage: "nomor WhatsApp kosong"})
						_ = w.reminderRepo.IncrementMessageUsage(reminder.InstansiID, channel, 0, 1)
						continue
					}
					target = reminder.Phone
					waLimiter.Wait()
				case "telegram":
					reminder.TokenTelegramBot = utils.NormalizeTelegramBotToken(reminder.TokenTelegramBot)
					if strings.TrimSpace(reminder.TokenTelegramBot) == "" {
						failedCount++
						w.saveDeliveryLog(model.DeliveryLogInput{ReminderID: reminder.IDReminder, InstansiID: reminder.InstansiID, Channel: channel, Target: reminder.ChatID, Status: "failed", ResponseCode: "CONFIG_ERROR_TOKEN_EMPTY", ErrorMessage: "token bot Telegram instansi kosong"})
						_ = w.reminderRepo.IncrementMessageUsage(reminder.InstansiID, channel, 0, 1)
						continue
					}
					if !utils.IsValidTelegramBotToken(reminder.TokenTelegramBot) {
						failedCount++
						w.saveDeliveryLog(model.DeliveryLogInput{ReminderID: reminder.IDReminder, InstansiID: reminder.InstansiID, Channel: channel, Target: reminder.ChatID, Status: "failed", ResponseCode: "CONFIG_ERROR_TOKEN_INVALID", ErrorMessage: "format token bot Telegram instansi tidak valid"})
						_ = w.reminderRepo.IncrementMessageUsage(reminder.InstansiID, channel, 0, 1)
						continue
					}
					if reminder.ChatID == "" || reminder.ChatID == "0" {
						failedCount++
						w.saveDeliveryLog(model.DeliveryLogInput{ReminderID: reminder.IDReminder, InstansiID: reminder.InstansiID, Channel: channel, Target: reminder.ChatID, Status: "failed", ResponseCode: "TARGET_CHAT_ID_EMPTY", ErrorMessage: "chat_id telegram kosong"})
						_ = w.reminderRepo.IncrementMessageUsage(reminder.InstansiID, channel, 0, 1)
						continue
					}
					target = reminder.ChatID
					tgLimiter.Wait()
				}

				if err := w.checkSubscription(reminder.InstansiID, reminder.IDReminder, channel, target); err != nil {
					failedCount++
					continue
				}

				outboundMessage := service.PrepareOutboundMessage(service.PersonalizeMessage(reminder.PesanReminder, reminder.Name), channel, messagePolicy)
				time.Sleep(time.Duration(rng.Intn(1500)+500) * time.Millisecond)
				result, sendErr, attempts, durationMS := w.sendWithRetry(client, target, outboundMessage, "", maxSendAttempts)
				code := ""
				if result.StatusCode > 0 {
					code = strconv.Itoa(result.StatusCode)
				}

				if sendErr != nil {
					failedCount++
					w.saveDeliveryLog(model.DeliveryLogInput{ReminderID: reminder.IDReminder, InstansiID: reminder.InstansiID, Channel: channel, Target: target, Status: "failed", ResponseCode: code, ResponseBody: result.ResponseBody, ErrorMessage: sendErr.Error(), Attempt: attempts, DurationMS: durationMS})
					_ = w.reminderRepo.IncrementMessageUsage(reminder.InstansiID, channel, 0, 1)
					log.Println("Send failed:", sendErr)
					continue
				}

				deliveredCount++
				sentAt := time.Now()
				w.saveDeliveryLog(model.DeliveryLogInput{ReminderID: reminder.IDReminder, InstansiID: reminder.InstansiID, Channel: channel, Target: target, Status: "sent", ResponseCode: code, ResponseBody: result.ResponseBody, Attempt: attempts, DurationMS: durationMS, SentAt: &sentAt})
				_ = w.reminderRepo.IncrementMessageUsage(reminder.InstansiID, channel, 1, 0)
				log.Printf("Reminder sent => ID=%d App=%s Target=%s", reminder.IDReminder, channel, target)
			}

			waLimiter.Stop()
			tgLimiter.Stop()

			status := "failed"
			if deliveredCount > 0 && failedCount == 0 {
				status = "send"
			} else if deliveredCount > 0 && failedCount > 0 {
				status = "partial"
			}

			if err := w.reminderRepo.UpdateStatus(reminder.IDReminder, status); err != nil {
				if status == "partial" {
					status = "failed"
					_ = w.reminderRepo.UpdateStatus(reminder.IDReminder, status)
				} else {
					log.Println("Update status failed:", err)
				}
			}
			eventName := "reminder.failed"
			if status == "send" {
				eventName = "reminder.sent"
			} else if status == "partial" {
				eventName = "reminder.failed"
			}
			w.broadcast(reminder.InstansiID, eventName, map[string]interface{}{"id_reminder": reminder.IDReminder, "status_reminder": status, "delivered_count": deliveredCount, "failed_count": failedCount, "delivery_message": fmt.Sprintf("%d sukses, %d gagal", deliveredCount, failedCount)})
		}

		time.Sleep(interval)
	}
}
