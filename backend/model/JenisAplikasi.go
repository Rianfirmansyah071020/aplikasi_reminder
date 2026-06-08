package model

import "time"

type JenisAplikasi struct {
	ID           int       `json:"id"`
	NamaAplikasi string    `json:"nama_aplikasi"`
	Status       int       `json:"status"` // 1 = aktif, 0 = nonaktif
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
