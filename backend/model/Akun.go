package model

import "time"

type Akun struct {
	ID         int64      `json:"id"`
	InstansiID int64      `json:"instansi_id"`
	IDPetugas  int64      `json:"id_petugas"`
	Username   string     `json:"username"`
	Password   string     `json:"password,omitempty"`
	Level      string     `json:"level"` // kompatibilitas response: primary role turunan, bukan kolom tabel akun
	RoleIDs    []int64    `json:"role_ids,omitempty"`
	Roles      []Role     `json:"roles,omitempty"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`
}
