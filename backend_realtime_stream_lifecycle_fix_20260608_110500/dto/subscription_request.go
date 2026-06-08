package dto

type AssignSubscriptionRequest struct {
	InstansiID int64  `json:"instansi_id" validate:"required,gt=0"`
	PlanID     int64  `json:"plan_id" validate:"required,gt=0"`
	Status     string `json:"status" validate:"required,oneof=trial active past_due expired cancelled"`
	StartAt    string `json:"start_at" validate:"omitempty"`
	EndAt      string `json:"end_at" validate:"omitempty"`
	TrialEndAt string `json:"trial_end_at" validate:"omitempty"`
	Notes      string `json:"notes" validate:"omitempty"`
}

type CreateSubscriptionPlanRequest struct {
	Code                        string  `json:"code" validate:"required,min=2,max=50"`
	Name                        string  `json:"name" validate:"required,min=2,max=100"`
	Description                 string  `json:"description" validate:"omitempty,max=500"`
	PriceMonthly                float64 `json:"price_monthly" validate:"omitempty,gte=0"`
	PriceYearly                 float64 `json:"price_yearly" validate:"omitempty,gte=0"`
	MaxContacts                 int     `json:"max_contacts" validate:"omitempty,gte=0"`
	MaxPetugas                  int     `json:"max_petugas" validate:"omitempty,gte=0"`
	MaxRemindersPerMonth        int     `json:"max_reminders_per_month" validate:"omitempty,gte=0"`
	MaxMessagesPerDay           int     `json:"max_messages_per_day" validate:"omitempty,gte=0"`
	MaxWhatsappMessagesPerMonth int     `json:"max_whatsapp_messages_per_month" validate:"omitempty,gte=0"`
	MaxTelegramMessagesPerMonth int     `json:"max_telegram_messages_per_month" validate:"omitempty,gte=0"`
	CanUseWhatsapp              *bool   `json:"can_use_whatsapp" validate:"omitempty"`
	CanUseTelegram              *bool   `json:"can_use_telegram" validate:"omitempty"`
	CanUseAPI                   *bool   `json:"can_use_api" validate:"omitempty"`
	Status                      *int    `json:"status" validate:"omitempty,oneof=0 1"`
}

type UpdateSubscriptionPlanRequest struct {
	Code                        *string  `json:"code" validate:"omitempty,min=2,max=50"`
	Name                        *string  `json:"name" validate:"omitempty,min=2,max=100"`
	Description                 *string  `json:"description" validate:"omitempty,max=500"`
	PriceMonthly                *float64 `json:"price_monthly" validate:"omitempty,gte=0"`
	PriceYearly                 *float64 `json:"price_yearly" validate:"omitempty,gte=0"`
	MaxContacts                 *int     `json:"max_contacts" validate:"omitempty,gte=0"`
	MaxPetugas                  *int     `json:"max_petugas" validate:"omitempty,gte=0"`
	MaxRemindersPerMonth        *int     `json:"max_reminders_per_month" validate:"omitempty,gte=0"`
	MaxMessagesPerDay           *int     `json:"max_messages_per_day" validate:"omitempty,gte=0"`
	MaxWhatsappMessagesPerMonth *int     `json:"max_whatsapp_messages_per_month" validate:"omitempty,gte=0"`
	MaxTelegramMessagesPerMonth *int     `json:"max_telegram_messages_per_month" validate:"omitempty,gte=0"`
	CanUseWhatsapp              *bool    `json:"can_use_whatsapp" validate:"omitempty"`
	CanUseTelegram              *bool    `json:"can_use_telegram" validate:"omitempty"`
	CanUseAPI                   *bool    `json:"can_use_api" validate:"omitempty"`
	Status                      *int     `json:"status" validate:"omitempty,oneof=0 1"`
}

type UpdateSubscriptionRequest struct {
	PlanID     *int64  `json:"plan_id" validate:"omitempty,gt=0"`
	Status     *string `json:"status" validate:"omitempty,oneof=trial active past_due expired cancelled"`
	StartAt    *string `json:"start_at" validate:"omitempty"`
	EndAt      *string `json:"end_at" validate:"omitempty"`
	TrialEndAt *string `json:"trial_end_at" validate:"omitempty"`
	Notes      *string `json:"notes" validate:"omitempty"`
}

type RegisterSubscriptionRequest struct {
	NamaInstansi    string `json:"nama_instansi" form:"nama_instansi" validate:"required,min=2,max=100"`
	AlamatInstansi  string `json:"alamat_instansi" form:"alamat_instansi" validate:"omitempty,max=500"`
	TeleponInstansi string `json:"telepon_instansi" form:"telepon_instansi" validate:"required,max=30"`
	NamaPengguna    string `json:"nama_pengguna" form:"nama_pengguna" validate:"required,min=2,max=80"`
	NikPengguna     string `json:"nik_pengguna" form:"nik_pengguna" validate:"omitempty,max=60"`
	TeleponPengguna string `json:"telepon_pengguna" form:"telepon_pengguna" validate:"required,max=30"`
	Username        string `json:"username" form:"username" validate:"required,min=3,max=50"`
	Password        string `json:"password" form:"password" validate:"required,min=6,max=100"`
	PlanID          int64  `json:"plan_id" form:"plan_id" validate:"required,gt=0"`
	Notes           string `json:"notes" form:"notes" validate:"omitempty,max=500"`
}

type VerifyPaymentRequest struct {
	PaymentStatus string `json:"payment_status" validate:"required,oneof=pending verified rejected"`
	Notes         string `json:"notes" validate:"omitempty,max=500"`
}
