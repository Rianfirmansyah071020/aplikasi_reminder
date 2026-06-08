package model

import "time"

type AppSetting struct {
	ID           int64      `json:"id"`
	InstansiID   *int64     `json:"instansi_id"`
	SettingKey   string     `json:"setting_key"`
	SettingValue string     `json:"setting_value"`
	ValueText    string     `json:"value_text"`
	IsEncrypted  int        `json:"is_encrypted"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}
