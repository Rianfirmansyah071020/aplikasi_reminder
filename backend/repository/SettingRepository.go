package repository

import (
	"database/sql"
	"encoding/json"
	"manajemen_message/model"
	"strings"
)

type SettingRepository struct{ db *sql.DB }

func NewSettingRepository(db *sql.DB) *SettingRepository { return &SettingRepository{db: db} }

type RuntimeSettings struct {
	SendStart                      string
	SendEnd                        string
	Timezone                       string
	WhatsappPerSecond              int
	TelegramPerSecond              int
	BatchSize                      int
	AppMode                        string
	MaintenanceMessage             string
	AllowLogin                     bool
	AllowWrite                     bool
	StorageProvider                string
	StorageBasePath                string
	StoragePublicBaseURL           string
	StorageMaxFileSizeMB           int
	StorageAllowedExtensions       []string
	BillingGraceDays               int
	ExpireCheckEnabled             bool
	BlockWhenExpired               bool
	ReminderAutoGenerateCount      int
	ReminderDefaultIntervalDays    int
	AppWhatsappNumber              string
	AppWhatsappMessage             string
	WorkerEnabled                  bool
	WorkerIntervalSeconds          int
	MaxRetry                       int
	RealtimeEnabled                bool
	RealtimeMode                   string
	RealtimeTransport              string
	RealtimeDebounceMs             int
	RealtimeFallbackPollingMs      int
	RealtimeCoalesceWhileFetching  bool
	RealtimeSingleConnectionPerTab bool
	RealtimePreflightEnabled       bool
	RealtimeManualReconnect        bool
	RealtimeReconnectMinMs         int
	RealtimeReconnectMaxMs         int
	MessageSafeMode                bool
	MessageMaxChars                int
	MessageMaxLinks                int
	MessageMaxRepeatedChar         int
	MessageAppendOptOutNote        bool
	MessageOptOutText              string
	MessageCollapseWhitespace      bool
	MessageSoftenSpammyLanguage    bool
}

func DefaultRuntimeSettings() RuntimeSettings {
	return RuntimeSettings{
		SendStart:                      "06:30",
		SendEnd:                        "21:00",
		Timezone:                       "Asia/Jakarta",
		WhatsappPerSecond:              1,
		TelegramPerSecond:              3,
		BatchSize:                      100,
		AppMode:                        "normal",
		MaintenanceMessage:             "Aplikasi sedang maintenance. Silakan coba kembali beberapa saat lagi.",
		AllowLogin:                     true,
		AllowWrite:                     true,
		StorageProvider:                "local",
		StorageBasePath:                "./storage",
		StoragePublicBaseURL:           "/storage",
		StorageMaxFileSizeMB:           5,
		StorageAllowedExtensions:       []string{".jpg", ".jpeg", ".png", ".pdf", ".webp"},
		BillingGraceDays:               3,
		ExpireCheckEnabled:             true,
		BlockWhenExpired:               true,
		ReminderAutoGenerateCount:      1,
		ReminderDefaultIntervalDays:    1,
		AppWhatsappNumber:              "6280000000000",
		AppWhatsappMessage:             "Halo Admin, saya ingin bertanya tentang langganan aplikasi.",
		WorkerEnabled:                  true,
		WorkerIntervalSeconds:          30,
		MaxRetry:                       2,
		RealtimeEnabled:                true,
		RealtimeMode:                   "instant",
		RealtimeTransport:              "sse",
		RealtimeDebounceMs:             0,
		RealtimeFallbackPollingMs:      60000,
		RealtimeCoalesceWhileFetching:  true,
		RealtimeSingleConnectionPerTab: true,
		RealtimePreflightEnabled:       true,
		RealtimeManualReconnect:        true,
		RealtimeReconnectMinMs:         2000,
		RealtimeReconnectMaxMs:         60000,
		MessageSafeMode:                true,
		MessageMaxChars:                900,
		MessageMaxLinks:                1,
		MessageMaxRepeatedChar:         3,
		MessageAppendOptOutNote:        true,
		MessageOptOutText:              "Jika pesan ini tidak relevan, balas STOP agar kami dapat meninjau kembali daftar penerima.",
		MessageCollapseWhitespace:      true,
		MessageSoftenSpammyLanguage:    true,
	}
}

func applyRuntimeSetting(settings *RuntimeSettings, key string, raw sql.NullString) {
	if !raw.Valid {
		return
	}
	switch key {
	case "send_window":
		var v struct {
			Start    string `json:"start"`
			End      string `json:"end"`
			Timezone string `json:"timezone"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			if v.Start != "" {
				settings.SendStart = v.Start
			}
			if v.End != "" {
				settings.SendEnd = v.End
			}
			if v.Timezone != "" {
				settings.Timezone = v.Timezone
			}
		}
	case "rate_limit":
		var v struct {
			WhatsappPerSecond int `json:"whatsapp_per_second"`
			TelegramPerSecond int `json:"telegram_per_second"`
			BatchSize         int `json:"batch_size"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			if v.WhatsappPerSecond > 0 {
				settings.WhatsappPerSecond = v.WhatsappPerSecond
			}
			if v.TelegramPerSecond > 0 {
				settings.TelegramPerSecond = v.TelegramPerSecond
			}
			if v.BatchSize > 0 && v.BatchSize <= 1000 {
				settings.BatchSize = v.BatchSize
			}
		}
	case "app_mode":
		var v struct {
			Mode       string `json:"mode"`
			Message    string `json:"message"`
			AllowLogin *bool  `json:"allow_login"`
			AllowWrite *bool  `json:"allow_write"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			mode := strings.ToLower(strings.TrimSpace(v.Mode))
			if mode == "normal" || mode == "maintenance" || mode == "read_only" {
				settings.AppMode = mode
			}
			if strings.TrimSpace(v.Message) != "" {
				settings.MaintenanceMessage = v.Message
			}
			if v.AllowLogin != nil {
				settings.AllowLogin = *v.AllowLogin
			}
			if v.AllowWrite != nil {
				settings.AllowWrite = *v.AllowWrite
			}
		}
	case "storage":
		var v struct {
			Provider          string   `json:"provider"`
			BasePath          string   `json:"base_path"`
			PublicBaseURL     string   `json:"public_base_url"`
			MaxFileSizeMB     int      `json:"max_file_size_mb"`
			AllowedExtensions []string `json:"allowed_extensions"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			provider := strings.ToLower(strings.TrimSpace(v.Provider))
			if provider == "local" || provider == "path" || provider == "drive" {
				settings.StorageProvider = provider
			}
			if strings.TrimSpace(v.BasePath) != "" {
				settings.StorageBasePath = v.BasePath
			}
			if strings.TrimSpace(v.PublicBaseURL) != "" {
				settings.StoragePublicBaseURL = strings.TrimRight(v.PublicBaseURL, "/")
			}
			if v.MaxFileSizeMB > 0 && v.MaxFileSizeMB <= 100 {
				settings.StorageMaxFileSizeMB = v.MaxFileSizeMB
			}
			if len(v.AllowedExtensions) > 0 {
				settings.StorageAllowedExtensions = v.AllowedExtensions
			}
		}
	case "billing_policy":
		var v struct {
			GraceDays          int   `json:"grace_days"`
			ExpireCheckEnabled *bool `json:"expire_check_enabled"`
			BlockWhenExpired   *bool `json:"block_when_expired"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			if v.GraceDays >= 0 && v.GraceDays <= 90 {
				settings.BillingGraceDays = v.GraceDays
			}
			if v.ExpireCheckEnabled != nil {
				settings.ExpireCheckEnabled = *v.ExpireCheckEnabled
			}
			if v.BlockWhenExpired != nil {
				settings.BlockWhenExpired = *v.BlockWhenExpired
			}
		}
	case "reminder_policy":
		var v struct {
			AutoGenerateCount   int `json:"auto_generate_count"`
			DefaultIntervalDays int `json:"default_interval_days"`
			MaxRetry            int `json:"max_retry"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			if v.AutoGenerateCount > 0 && v.AutoGenerateCount <= 365 {
				settings.ReminderAutoGenerateCount = v.AutoGenerateCount
			}
			if v.DefaultIntervalDays > 0 && v.DefaultIntervalDays <= 365 {
				settings.ReminderDefaultIntervalDays = v.DefaultIntervalDays
			}
			if v.MaxRetry >= 0 && v.MaxRetry <= 10 {
				settings.MaxRetry = v.MaxRetry
			}
		}

	case "worker":
		var v struct {
			Enabled         *bool `json:"enabled"`
			IntervalSeconds int   `json:"interval_seconds"`
			MaxRetry        int   `json:"max_retry"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			if v.Enabled != nil {
				settings.WorkerEnabled = *v.Enabled
			}
			if v.IntervalSeconds > 0 && v.IntervalSeconds <= 3600 {
				settings.WorkerIntervalSeconds = v.IntervalSeconds
			}
			if v.MaxRetry >= 0 && v.MaxRetry <= 10 {
				settings.MaxRetry = v.MaxRetry
			}
		}
	case "realtime":
		var v struct {
			Enabled                *bool  `json:"enabled"`
			Mode                   string `json:"mode"`
			Transport              string `json:"transport"`
			DebounceMs             *int   `json:"debounce_ms"`
			FallbackPollingMs      *int   `json:"fallback_polling_ms"`
			CoalesceWhileFetching  *bool  `json:"coalesce_while_fetching"`
			SingleConnectionPerTab *bool  `json:"single_connection_per_tab"`
			PreflightEnabled       *bool  `json:"preflight_enabled"`
			ManualReconnect        *bool  `json:"manual_reconnect"`
			ReconnectMinMs         *int   `json:"reconnect_min_ms"`
			ReconnectMaxMs         *int   `json:"reconnect_max_ms"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			if v.Enabled != nil {
				settings.RealtimeEnabled = *v.Enabled
			}
			mode := strings.ToLower(strings.TrimSpace(v.Mode))
			if mode == "instant" || mode == "debounce" {
				settings.RealtimeMode = mode
			}
			transport := strings.ToLower(strings.TrimSpace(v.Transport))
			if transport == "sse" {
				settings.RealtimeTransport = transport
			}
			if v.DebounceMs != nil && *v.DebounceMs >= 0 && *v.DebounceMs <= 10000 {
				settings.RealtimeDebounceMs = *v.DebounceMs
			}
			if settings.RealtimeMode == "instant" {
				settings.RealtimeDebounceMs = 0
			}
			if v.FallbackPollingMs != nil {
				fallbackPollingMs := *v.FallbackPollingMs
				if fallbackPollingMs == 0 || (fallbackPollingMs >= 5000 && fallbackPollingMs <= 3600000) {
					settings.RealtimeFallbackPollingMs = fallbackPollingMs
				}
			}
			if v.CoalesceWhileFetching != nil {
				settings.RealtimeCoalesceWhileFetching = *v.CoalesceWhileFetching
			}
			if v.SingleConnectionPerTab != nil {
				settings.RealtimeSingleConnectionPerTab = *v.SingleConnectionPerTab
			}
			if v.PreflightEnabled != nil {
				settings.RealtimePreflightEnabled = *v.PreflightEnabled
			}
			if v.ManualReconnect != nil {
				settings.RealtimeManualReconnect = *v.ManualReconnect
			}
			if v.ReconnectMinMs != nil && *v.ReconnectMinMs >= 1000 && *v.ReconnectMinMs <= 60000 {
				settings.RealtimeReconnectMinMs = *v.ReconnectMinMs
			}
			if v.ReconnectMaxMs != nil && *v.ReconnectMaxMs >= settings.RealtimeReconnectMinMs && *v.ReconnectMaxMs <= 300000 {
				settings.RealtimeReconnectMaxMs = *v.ReconnectMaxMs
			}
		}

	case "message_policy":
		var v struct {
			SafeMode             *bool  `json:"safe_mode"`
			MaxChars             int    `json:"max_chars"`
			MaxLinks             *int   `json:"max_links"`
			MaxRepeatedChar      int    `json:"max_repeated_char"`
			AppendOptOutNote     *bool  `json:"append_opt_out_note"`
			OptOutText           string `json:"opt_out_text"`
			CollapseWhitespace   *bool  `json:"collapse_whitespace"`
			SoftenSpammyLanguage *bool  `json:"soften_spammy_language"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			if v.SafeMode != nil {
				settings.MessageSafeMode = *v.SafeMode
			}
			if v.MaxChars >= 200 && v.MaxChars <= 4000 {
				settings.MessageMaxChars = v.MaxChars
			}
			if v.MaxLinks != nil && *v.MaxLinks >= 0 && *v.MaxLinks <= 5 {
				settings.MessageMaxLinks = *v.MaxLinks
			}
			if v.MaxRepeatedChar >= 2 && v.MaxRepeatedChar <= 10 {
				settings.MessageMaxRepeatedChar = v.MaxRepeatedChar
			}
			if v.AppendOptOutNote != nil {
				settings.MessageAppendOptOutNote = *v.AppendOptOutNote
			}
			if strings.TrimSpace(v.OptOutText) != "" {
				settings.MessageOptOutText = strings.TrimSpace(v.OptOutText)
			}
			if v.CollapseWhitespace != nil {
				settings.MessageCollapseWhitespace = *v.CollapseWhitespace
			}
			if v.SoftenSpammyLanguage != nil {
				settings.MessageSoftenSpammyLanguage = *v.SoftenSpammyLanguage
			}
		}

	case "app_contact":
		var v struct {
			WhatsappNumber  string `json:"whatsapp_number"`
			WhatsappMessage string `json:"whatsapp_message"`
		}
		if json.Unmarshal([]byte(raw.String), &v) == nil {
			if strings.TrimSpace(v.WhatsappNumber) != "" {
				settings.AppWhatsappNumber = v.WhatsappNumber
			}
			if strings.TrimSpace(v.WhatsappMessage) != "" {
				settings.AppWhatsappMessage = v.WhatsappMessage
			}
		}
	}
}

func (r *SettingRepository) GetRuntimeSettings() RuntimeSettings {
	return r.GetRuntimeSettingsForInstansi(0)
}

func (r *SettingRepository) GetRuntimeSettingsForInstansi(instansiID int64) RuntimeSettings {
	settings := DefaultRuntimeSettings()
	query := `
		SELECT setting_key, CAST(setting_value AS CHAR)
		FROM app_settings
		WHERE setting_key IN ('send_window','rate_limit','app_mode','storage','billing_policy','reminder_policy','worker','realtime','message_policy','app_contact')
		AND (instansi_id IS NULL OR instansi_id = ?)
		ORDER BY instansi_id IS NOT NULL ASC
	`
	rows, err := r.db.Query(query, instansiID)
	if err != nil {
		return settings
	}
	defer rows.Close()

	for rows.Next() {
		var key string
		var raw sql.NullString
		if err := rows.Scan(&key, &raw); err != nil {
			continue
		}
		applyRuntimeSetting(&settings, key, raw)
	}
	return settings
}

func (r *SettingRepository) GetAll(level string, instansiID int64, limit, offset int, search string) ([]model.AppSetting, error) {
	query := `SELECT id, instansi_id, setting_key, IFNULL(CAST(setting_value AS CHAR),''), IFNULL(value_text,''), is_encrypted, created_at, updated_at FROM app_settings WHERE (? = '' OR setting_key LIKE ? OR value_text LIKE ?)`
	like := "%" + search + "%"
	args := []interface{}{search, like, like}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND (instansi_id IS NULL OR instansi_id = ?)`
		args = append(args, instansiID)
	}
	query += ` ORDER BY instansi_id IS NOT NULL DESC, setting_key ASC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.AppSetting
	for rows.Next() {
		var item model.AppSetting
		var tenant sql.NullInt64
		var updatedAt sql.NullTime
		if err := rows.Scan(&item.ID, &tenant, &item.SettingKey, &item.SettingValue, &item.ValueText, &item.IsEncrypted, &item.CreatedAt, &updatedAt); err != nil {
			return nil, err
		}
		if tenant.Valid {
			item.InstansiID = &tenant.Int64
		}
		if updatedAt.Valid {
			item.UpdatedAt = &updatedAt.Time
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *SettingRepository) CountAll(level string, instansiID int64, search string) (int, error) {
	query := `SELECT COUNT(*) FROM app_settings WHERE (? = '' OR setting_key LIKE ? OR value_text LIKE ?)`
	like := "%" + search + "%"
	args := []interface{}{search, like, like}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND (instansi_id IS NULL OR instansi_id = ?)`
		args = append(args, instansiID)
	}
	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	return total, err
}

func (r *SettingRepository) Upsert(instansiID *int64, key, settingValue, valueText string) error {
	if instansiID == nil {
		var id int64
		err := r.db.QueryRow(`SELECT id FROM app_settings WHERE instansi_id IS NULL AND setting_key = ? LIMIT 1`, key).Scan(&id)
		if err == sql.ErrNoRows {
			_, err = r.db.Exec(`INSERT INTO app_settings (instansi_id, setting_key, setting_value, value_text, created_at) VALUES (NULL, ?, ?, ?, NOW())`, key, settingValue, valueText)
			return err
		}
		if err != nil {
			return err
		}
		_, err = r.db.Exec(`UPDATE app_settings SET setting_value = ?, value_text = ?, updated_at = NOW() WHERE id = ?`, settingValue, valueText, id)
		return err
	}
	_, err := r.db.Exec(`
		INSERT INTO app_settings (instansi_id, setting_key, setting_value, value_text, created_at)
		VALUES (?, ?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE setting_value = VALUES(setting_value), value_text = VALUES(value_text), updated_at = NOW()
	`, *instansiID, key, settingValue, valueText)
	return err
}
