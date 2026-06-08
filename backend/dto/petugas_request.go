package dto

// ========================
// CREATE REQUEST
// ========================

type CreatePetugasRequest struct {
	InstansiID     int64  `json:"instansi_id" validate:"required,gt=0"`
	NamaPetugas    string `json:"nama_petugas" validate:"required,max=60"`
	NikPetugas     string `json:"nik_petugas" validate:"required,max=60"`
	TeleponPetugas string `json:"telepon_petugas" validate:"required,max=20"`
	StatusPetugas  int    `json:"status_petugas" validate:"required,oneof=0 1"`
}

// ========================
// UPDATE REQUEST
// ========================

type UpdatePetugasRequest struct {
	InstansiID     *int64 `json:"instansi_id" validate:"omitempty,gt=0"`
	NamaPetugas    string `json:"nama_petugas" validate:"omitempty,max=60"`
	NikPetugas     string `json:"nik_petugas" validate:"omitempty,max=60"`
	TeleponPetugas string `json:"telepon_petugas" validate:"omitempty,max=20"`
	StatusPetugas  *int   `json:"status_petugas" validate:"omitempty,oneof=0 1"`
}
