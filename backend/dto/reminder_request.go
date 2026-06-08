package dto

type CreateReminderRequest struct {
	// target_mode: one | many | all. Backward compatible: jika kosong dan id_contact terisi, dianggap one.
	TargetMode        string `json:"target_mode" validate:"omitempty,oneof=one many all"`
	IDContact         int    `json:"id_contact" validate:"omitempty,gt=0"`
	IDContacts        []int  `json:"id_contacts" validate:"omitempty,dive,gt=0"`
	Pesan             string `json:"pesan_reminder" validate:"required"`
	TanggalMulai      string `json:"tanggal_mulai" validate:"required"`
	JumlahPengulangan int    `json:"jumlah_pengulangan" validate:"required,gt=0"`
	IntervalHari      int    `json:"interval_hari" validate:"required,gt=0"`
}

type UpdateReminderRequest struct {
	IDContact    int     `json:"id_contact" validate:"omitempty,gt=0"`
	Pesan        string  `json:"pesan_reminder" validate:"omitempty"`
	Status       *string `json:"status_reminder" validate:"omitempty,oneof=pending processing send partial failed"`
	TanggalMulai string  `json:"tanggal_mulai" validate:"omitempty"`
	Type         string  `json:"type" validate:"omitempty"`
}
