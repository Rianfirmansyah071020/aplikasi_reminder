package dto

type UpsertSettingRequest struct {
	InstansiID     *int64 `json:"instansi_id" validate:"omitempty,gt=0"`
	SettingKey     string `json:"setting_key" validate:"required,max=100"`
	SettingValue   string `json:"setting_value" validate:"omitempty"`
	ValueText      string `json:"value_text" validate:"omitempty"`
	UseTenantScope bool   `json:"use_tenant_scope" validate:"omitempty"`
}
