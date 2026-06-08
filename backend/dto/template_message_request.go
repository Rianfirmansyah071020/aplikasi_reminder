package dto

// ========================
// CREATE REQUEST
// ========================

type CreateTemplateMessageRequest struct {
	IDJenisTemplate int64  `json:"id_jenis_template" validate:"required,gt=0"`
	Message         string `json:"message" validate:"required"`
	Status          int    `json:"status" validate:"required,oneof=0 1"`
}

// ========================
// UPDATE REQUEST
// ========================

type UpdateTemplateMessageRequest struct {
	IDJenisTemplate *int64 `json:"id_jenis_template" validate:"omitempty,gt=0"`
	Message         string `json:"message" validate:"omitempty"`
	Status          *int   `json:"status" validate:"omitempty,oneof=0 1"`
}
