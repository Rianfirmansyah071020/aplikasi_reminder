package model

import "time"

type Role struct {
	ID          int64      `json:"id"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Scope       string     `json:"scope"`
	Description *string    `json:"description,omitempty"`
	IsSystem    bool       `json:"is_system"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   *time.Time `json:"created_at,omitempty"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}

type Permission struct {
	ID          int64      `json:"id"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Module      string     `json:"module"`
	Action      string     `json:"action"`
	Description *string    `json:"description,omitempty"`
	CreatedAt   *time.Time `json:"created_at,omitempty"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}

type RolePermission struct {
	RoleID       int64   `json:"role_id"`
	PermissionID int64   `json:"permission_id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Module       string  `json:"module"`
	Action       string  `json:"action"`
	Description  *string `json:"description,omitempty"`
	IsAllowed    bool    `json:"is_allowed"`
}

type AccountRoleSummary struct {
	AkunID     int64      `json:"akun_id"`
	Username   string     `json:"username"`
	Level      string     `json:"level"`
	InstansiID int64      `json:"instansi_id"`
	Roles      []Role     `json:"roles"`
	CreatedAt  *time.Time `json:"created_at,omitempty"`
}
