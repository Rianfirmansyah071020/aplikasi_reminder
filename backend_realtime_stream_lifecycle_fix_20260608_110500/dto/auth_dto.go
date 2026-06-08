package dto

import "manajemen_message/model"

// ========================
// REQUEST
// ========================

type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// ========================
// PROFILE REQUEST
// ========================

type UpdateProfileRequest struct {
	Username       string `json:"username" validate:"omitempty,min=3,max=60"`
	NamaPetugas    string `json:"nama_petugas" validate:"omitempty,max=60"`
	NikPetugas     string `json:"nik_petugas" validate:"omitempty,max=60"`
	TeleponPetugas string `json:"telepon_petugas" validate:"omitempty,max=20"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6"`
}

// ========================
// RESPONSE
// ========================

type LoginResponse struct {
	Token    string         `json:"token,omitempty"`
	Message  string         `json:"message,omitempty"`
	User     model.Akun     `json:"user"`
	Petugas  model.Petugas  `json:"petugas"`
	Instansi model.Instansi `json:"instansi"`
}

// ========================
// CLAIMS RESPONSE (optional untuk frontend)
// ========================

type UserResponse struct {
	ID    int64  `json:"id"`
	Level string `json:"level"`
}
