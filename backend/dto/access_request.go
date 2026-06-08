package dto

type UpdateRolePermissionsRequest struct {
	PermissionIDs []int64 `json:"permission_ids" validate:"required"`
}

type CreateRoleRequest struct {
	Code        string `json:"code" validate:"required,min=3,max=50"`
	Name        string `json:"name" validate:"required,min=3,max=100"`
	Scope       string `json:"scope" validate:"omitempty,oneof=system tenant"`
	Description string `json:"description" validate:"omitempty,max=500"`
	IsActive    *bool  `json:"is_active"`
}

type UpdateRoleRequest struct {
	Code        string `json:"code" validate:"omitempty,min=3,max=50"`
	Name        string `json:"name" validate:"omitempty,min=3,max=100"`
	Scope       string `json:"scope" validate:"omitempty,oneof=system tenant"`
	Description string `json:"description" validate:"omitempty,max=500"`
	IsActive    *bool  `json:"is_active"`
}

type UpdateAccountRolesRequest struct {
	RoleIDs []int64 `json:"role_ids" validate:"required"`
}
