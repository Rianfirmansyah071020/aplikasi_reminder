package helper

import "strings"

// NormalizeIndonesianPhone menyimpan nomor dalam format yang konsisten untuk gateway WhatsApp.
// Contoh: 0853-6406-0618 -> 6285364060618.
func NormalizeIndonesianPhone(phone string) string {
	p := strings.TrimSpace(phone)
	replacer := strings.NewReplacer(" ", "", "-", "", "+", "", "(", "", ")", "", ".", "")
	p = replacer.Replace(p)

	if strings.HasPrefix(p, "08") {
		return "62" + p[1:]
	}
	if strings.HasPrefix(p, "8") {
		return "62" + p
	}
	if strings.HasPrefix(p, "620") {
		return "62" + p[3:]
	}
	return p
}

func NormalizeChatID(chatID string) string {
	chatID = strings.TrimSpace(chatID)
	if chatID == "" {
		return "0"
	}
	return chatID
}

func IsValidIndonesianPhone(phone string) bool {
	phone = strings.TrimSpace(phone)
	if len(phone) < 10 || len(phone) > 16 {
		return false
	}
	if !strings.HasPrefix(phone, "62") {
		return false
	}
	for _, r := range phone {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
