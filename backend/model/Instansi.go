package model

import "time"

type Instansi struct {
	ID               int64      `json:"id"`
	NamaInstansi     string     `json:"nama_instansi"`
	TokenInstansi    string     `json:"token_instansi"`
	TokenTelegramBot string     `json:"token_telegram_bot,omitempty"`
	AlamatInstansi   *string    `json:"alamat_instansi"`
	TeleponInstansi  *string    `json:"telepon_instansi"`
	Status           int        `json:"status"`
	CreatedAt        *time.Time `json:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at"`
}
