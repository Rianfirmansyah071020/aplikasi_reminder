package service

import (
	"os"
	"strings"
)

// GetClient membuat client pengiriman berdasarkan channel.
// Token WhatsApp dan token bot Telegram dipisah agar setiap instansi dapat
// memakai gateway WhatsApp dan bot Telegram yang berbeda.
func GetClient(appName string, tokenInstansi string, tokenTelegramBot string) NotificationClient {
	switch strings.ToLower(strings.TrimSpace(appName)) {
	case "telegram":
		return &TelegramClient{Token: tokenTelegramBot}
	case "whatsapp":
		return &WhatsAppClient{ApiKey: tokenInstansi, BaseURL: os.Getenv("WA_BASE_URL")}
	}
	return nil
}
