package model

import "time"

type Contact struct {
	ID            int64      `json:"id"`
	InstansiID    int64      `json:"instansi_id"`
	NamaInstansi  string     `json:"nama_instansi,omitempty"`
	InstansiLabel string     `json:"instansi_label,omitempty"`
	Name          string     `json:"name"`
	Identifier    string     `json:"identifier"`
	Phone         string     `json:"phone"`
	ChatID        *string    `json:"chat_id"`
	Status        int        `json:"status"`
	CreatedAt     *time.Time `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at"`
}
