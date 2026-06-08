package model

import "time"

type JenisTemplate struct {
	ID           int64      `json:"id"`
	InstansiID   int64      `json:"instansi_id"`
	NamaTemplate string     `json:"nama_template"`
	Status       int        `json:"status"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}
