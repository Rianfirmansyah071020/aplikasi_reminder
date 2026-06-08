package utils

import (
	"regexp"
	"strings"
)

var telegramBotTokenPattern = regexp.MustCompile(`^\d+:[A-Za-z0-9_-]{20,}$`)

// NormalizeTelegramBotToken menyimpan token dalam bentuk mentah tanpa prefix "bot".
// Telegram API URL sudah menambahkan prefix /bot sendiri, jadi token di DB tidak boleh "botbot...".
func NormalizeTelegramBotToken(token string) string {
	cleaned := strings.TrimSpace(token)
	if len(cleaned) >= 3 && strings.EqualFold(cleaned[:3], "bot") {
		cleaned = strings.TrimSpace(cleaned[3:])
	}
	return cleaned
}

func IsValidTelegramBotToken(token string) bool {
	return telegramBotTokenPattern.MatchString(NormalizeTelegramBotToken(token))
}

func MaskTelegramBotToken(token string) string {
	cleaned := NormalizeTelegramBotToken(token)
	if cleaned == "" {
		return ""
	}
	parts := strings.SplitN(cleaned, ":", 2)
	if len(parts) != 2 {
		if len(cleaned) <= 10 {
			return "••••"
		}
		return cleaned[:4] + "..." + cleaned[len(cleaned)-4:]
	}
	secret := parts[1]
	if len(secret) <= 8 {
		return parts[0] + ":••••"
	}
	return parts[0] + ":" + secret[:4] + "..." + secret[len(secret)-4:]
}

func TelegramErrorCode(statusCode int, responseBody string) string {
	body := strings.ToLower(responseBody)
	switch {
	case statusCode == 404:
		return "TELEGRAM_404_INVALID_TOKEN"
	case statusCode == 403:
		return "TELEGRAM_403_BOT_BLOCKED_OR_NOT_STARTED"
	case statusCode == 400 && strings.Contains(body, "chat"):
		return "TELEGRAM_400_BAD_CHAT_ID"
	case statusCode == 400:
		return "TELEGRAM_400_BAD_REQUEST"
	case statusCode == 401:
		return "TELEGRAM_401_UNAUTHORIZED"
	case statusCode >= 500:
		return "TELEGRAM_5XX_UPSTREAM"
	case statusCode > 0:
		return "TELEGRAM_HTTP_ERROR"
	default:
		return "TELEGRAM_NETWORK_ERROR"
	}
}
