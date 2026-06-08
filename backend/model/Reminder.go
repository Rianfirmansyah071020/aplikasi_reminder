package model

import "time"

type Reminder struct {
	IDReminder         int       `json:"id_reminder"`
	IDContact          int       `json:"id_contact"`
	InstansiID         int       `json:"instansi_id"`
	PesanReminder      string    `json:"pesan_reminder"`
	WaktuKirimReminder time.Time `json:"waktu_kirim_reminder"`
	StatusReminder     string    `json:"status_reminder"` // pending, send, failed
	Phone              string    `json:"phone"`
	ChatID             string    `json:"chat_id"`
	Name               string    `json:"name"`
	TokenInstansi      string    `json:"token_instansi"`
	TokenTelegramBot   string    `json:"token_telegram_bot,omitempty"`
}

type CreateReminderRequest struct {
	IDContact         int       `json:"id_contact"`
	IDContacts        []int     `json:"id_contacts"`
	InstansiID        int       `json:"instansi_id"`
	Pesan             string    `json:"pesan_reminder"`
	TanggalMulai      time.Time `json:"tanggal_mulai"`
	JumlahPengulangan int       `json:"jumlah_pengulangan"`
	IntervalHari      int       `json:"interval_hari"`
	AutoGenerateCount int       `json:"auto_generate_count"`
}
