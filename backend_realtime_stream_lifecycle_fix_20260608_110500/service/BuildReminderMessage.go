package service

import (
	"manajemen_message/dto"
	"time"
)

func getStatusLabel(selisihHari int) string {

	switch selisihHari {

	case 3:
		return "⏳ 3 hari lagi"

	case 2:
		return "⏳ 2 hari lagi"

	case 1:
		return "⏳ 1 hari lagi"

	case 0:
		return "📍 Hari ini"

	default:
		return ""
	}
}

func BuildReminderMessage(
	pesan string,
	namaInstansi string,
	waktu time.Time,
	selisihHari int,
) string {

	data := dto.NotificationData{
		Title:        "Pengingat",
		Recipient:    "Bapak/Ibu",
		Message:      pesan,
		Date:         FormatTanggal(waktu),
		Status:       getStatusLabel(selisihHari),
		Organization: namaInstansi,
	}

	result, err := BuildNotificationMessage(data)

	if err != nil {
		return pesan
	}

	return result
}
