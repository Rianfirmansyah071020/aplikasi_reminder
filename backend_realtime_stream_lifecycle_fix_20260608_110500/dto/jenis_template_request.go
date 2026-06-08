package dto

// CREATE
type CreateJenisTemplateRequest struct {
	NamaTemplate string `json:"nama_template" validate:"required,max=50"`
	Status       int    `json:"status" validate:"required,oneof=0 1"`
}

// UPDATE
type UpdateJenisTemplateRequest struct {
	NamaTemplate *string `json:"nama_template" validate:"omitempty,max=50"`
	Status       *int    `json:"status" validate:"omitempty,oneof=0 1"`
}
