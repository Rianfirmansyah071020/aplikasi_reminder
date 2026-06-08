package dto

type CreateAkunRequest struct {
	InstansiID int64   `json:"instansi_id" validate:"required,gt=0"`
	IDPetugas  int64   `json:"id_petugas" validate:"required,gt=0"`
	Username   string  `json:"username" validate:"required,min=3,max=50"`
	Password   string  `json:"password" validate:"required,max=100"`
	RoleIDs    []int64 `json:"role_ids" validate:"omitempty,dive,gt=0"`
}

type UpdateAkunRequest struct {
	InstansiID *int64  `json:"instansi_id" validate:"omitempty,gt=0"`
	IDPetugas  *int64  `json:"id_petugas" validate:"omitempty,gt=0"`
	Username   *string `json:"username" validate:"omitempty,min=3,max=50"`
	Password   *string `json:"password" validate:"omitempty,max=100"`
	RoleIDs    []int64 `json:"role_ids" validate:"omitempty,dive,gt=0"`
}
