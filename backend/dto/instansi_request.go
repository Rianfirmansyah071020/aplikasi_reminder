package dto

type CreateInstansiRequest struct {
	NamaInstansi     string  `json:"nama_instansi" validate:"required,max=100"`
	TokenInstansi    string  `json:"token_instansi" validate:"required,max=100"`
	TokenTelegramBot *string `json:"token_telegram_bot" validate:"omitempty,max=255"`
	AlamatInstansi   *string `json:"alamat_instansi"`
	TeleponInstansi  *string `json:"telepon_instansi"`
	Status           int     `json:"status" validate:"required,oneof=0 1"`
}

type UpdateInstansiRequest struct {
	NamaInstansi     *string `json:"nama_instansi" validate:"omitempty,max=100"`
	TokenInstansi    *string `json:"token_instansi" validate:"omitempty,max=100"`
	TokenTelegramBot *string `json:"token_telegram_bot" validate:"omitempty,max=255"`
	AlamatInstansi   *string `json:"alamat_instansi"`
	TeleponInstansi  *string `json:"telepon_instansi"`
	Status           *int    `json:"status" validate:"omitempty,oneof=0 1"`
}

type TestTelegramRequest struct {
	ChatID  string `json:"chat_id" validate:"omitempty,max=100"`
	Message string `json:"message" validate:"omitempty,max=1000"`
}
