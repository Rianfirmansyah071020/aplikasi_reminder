package model

import "time"

type TemplateMessage struct {
	ID              int64     `json:"id"`
	InstansiID      int64     `json:"instansi_id"`
	IDJenisTemplate int64     `json:"id_jenis_template"`
	NamaTemplate    string    `json:"nama_template"`
	Message         string    `json:"message"`
	Status          int       `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
