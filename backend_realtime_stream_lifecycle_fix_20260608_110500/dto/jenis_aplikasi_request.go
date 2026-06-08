package dto

// ========================
// CREATE
// ========================
type CreateJenisAplikasiRequest struct {
	NamaAplikasi string `json:"nama_aplikasi" validate:"required"`
	Status       int    `json:"status" validate:"required,oneof=0 1"`
}

// ========================
// UPDATE
// ========================
type UpdateJenisAplikasiRequest struct {
	NamaAplikasi string `json:"nama_aplikasi" validate:"omitempty"`
	Status       *int   `json:"status" validate:"omitempty,oneof=0 1"`
}
