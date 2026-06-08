package model

import "time"

type Petugas struct {
	ID             int64     `json:"id"`
	InstansiID     int64     `json:"instansi_id"`
	NamaPetugas    string    `json:"nama_petugas"`
	NikPetugas     string    `json:"nik_petugas"`
	TeleponPetugas string    `json:"telepon_petugas"`
	IsHaveAccount  bool      `json:"is_have_account"`
	StatusPetugas  int       `json:"status_petugas"`
	NamaInstansi   string    `json:"nama_instansi"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
