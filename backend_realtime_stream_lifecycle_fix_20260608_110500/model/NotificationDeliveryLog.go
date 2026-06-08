package model

import "time"

type NotificationDeliveryLog struct {
	ID           int64      `json:"id"`
	ReminderID   int        `json:"reminder_id"`
	InstansiID   int        `json:"instansi_id"`
	Channel      string     `json:"channel"`
	Target       string     `json:"target"`
	Status       string     `json:"status"`
	ResponseCode string     `json:"response_code"`
	ResponseBody string     `json:"response_body"`
	ErrorMessage string     `json:"error_message"`
	Attempt      int        `json:"attempt"`
	DurationMS   int64      `json:"duration_ms"`
	SentAt       *time.Time `json:"sent_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty"`
	Reminder     *Reminder  `json:"reminder,omitempty"`
}

type DeliveryLogInput struct {
	ReminderID   int
	InstansiID   int
	Channel      string
	Target       string
	Status       string
	ResponseCode string
	ResponseBody string
	ErrorMessage string
	Attempt      int
	DurationMS   int64
	SentAt       *time.Time
}

type DeliverySummary struct {
	TotalReminders int        `json:"total_reminders"`
	Pending        int        `json:"pending"`
	Processing     int        `json:"processing"`
	Sent           int        `json:"sent"`
	Partial        int        `json:"partial"`
	Failed         int        `json:"failed"`
	DeliveryLogs   int        `json:"delivery_logs"`
	MessagesSent   int        `json:"messages_sent"`
	MessagesFailed int        `json:"messages_failed"`
	WhatsappSent   int        `json:"whatsapp_sent"`
	WhatsappFailed int        `json:"whatsapp_failed"`
	TelegramSent   int        `json:"telegram_sent"`
	TelegramFailed int        `json:"telegram_failed"`
	SuccessRate    float64    `json:"success_rate"`
	AvgDurationMS  float64    `json:"avg_duration_ms"`
	LastDeliveryAt *time.Time `json:"last_delivery_at,omitempty"`
}
