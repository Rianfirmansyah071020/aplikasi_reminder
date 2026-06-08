package dto

type CreateContactRequest struct {
	InstansiID *int64 `json:"instansi_id" validate:"omitempty,gt=0"`
	Name       string `json:"name" validate:"required,max=60"`
	Identifier string `json:"identifier" validate:"required,max=60"`
	Phone      string `json:"phone" validate:"required,max=20"`
	ChatID     string `json:"chat_id" validate:"omitempty,max=50"`
	Status     int    `json:"status" validate:"oneof=0 1"`
}

type UpdateContactRequest struct {
	InstansiID *int64  `json:"instansi_id" validate:"omitempty,gt=0"`
	Name       *string `json:"name" validate:"omitempty,max=60"`
	Identifier *string `json:"identifier" validate:"omitempty,max=60"`
	Phone      *string `json:"phone" validate:"omitempty,max=20"`
	ChatID     *string `json:"chat_id" validate:"omitempty,max=50"`
	Status     *int    `json:"status" validate:"omitempty,oneof=0 1"`
}

type TestContactMessageRequest struct {
	Message string `json:"message" validate:"omitempty,max=1000"`
}
