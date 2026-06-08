package model

import "time"

type SubscriptionPlan struct {
	ID                          int64     `json:"id"`
	Code                        string    `json:"code"`
	Name                        string    `json:"name"`
	Description                 string    `json:"description"`
	PriceMonthly                float64   `json:"price_monthly"`
	PriceYearly                 float64   `json:"price_yearly"`
	MaxContacts                 int       `json:"max_contacts"`
	MaxPetugas                  int       `json:"max_petugas"`
	MaxRemindersPerMonth        int       `json:"max_reminders_per_month"`
	MaxMessagesPerDay           int       `json:"max_messages_per_day"`
	MaxWhatsappMessagesPerMonth int       `json:"max_whatsapp_messages_per_month"`
	MaxTelegramMessagesPerMonth int       `json:"max_telegram_messages_per_month"`
	CanUseWhatsapp              bool      `json:"can_use_whatsapp"`
	CanUseTelegram              bool      `json:"can_use_telegram"`
	CanUseAPI                   bool      `json:"can_use_api"`
	Status                      int       `json:"status"`
	CreatedAt                   time.Time `json:"created_at"`
	UpdatedAt                   time.Time `json:"updated_at"`
}

type InstansiSubscription struct {
	ID                int64      `json:"id"`
	InstansiID        int64      `json:"instansi_id"`
	NamaInstansi      string     `json:"nama_instansi,omitempty"`
	PlanID            int64      `json:"plan_id"`
	PlanCode          string     `json:"plan_code,omitempty"`
	PlanName          string     `json:"plan_name,omitempty"`
	Status            string     `json:"status"`
	StartAt           time.Time  `json:"start_at"`
	EndAt             *time.Time `json:"end_at"`
	TrialEndAt        *time.Time `json:"trial_end_at"`
	LastPaymentAt     *time.Time `json:"last_payment_at"`
	NextBillingAt     *time.Time `json:"next_billing_at"`
	PaymentGraceUntil *time.Time `json:"payment_grace_until,omitempty"`
	DaysRemaining     int        `json:"days_remaining"`
	IsAccessAllowed   bool       `json:"is_access_allowed"`
	AccessBlockReason string     `json:"access_block_reason,omitempty"`
	Notes             string     `json:"notes"`
	ContactsCount     int        `json:"contacts_count,omitempty"`
	PetugasCount      int        `json:"petugas_count,omitempty"`
	ReminderCreated   int        `json:"reminders_created,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type SubscriptionUsage struct {
	ID               int64     `json:"id"`
	InstansiID       int64     `json:"instansi_id"`
	PeriodYM         string    `json:"period_ym"`
	ContactsCount    int       `json:"contacts_count"`
	PetugasCount     int       `json:"petugas_count"`
	RemindersCreated int       `json:"reminders_created"`
	MessagesSent     int       `json:"messages_sent"`
	MessagesFailed   int       `json:"messages_failed"`
	WhatsappSent     int       `json:"whatsapp_sent"`
	WhatsappFailed   int       `json:"whatsapp_failed"`
	TelegramSent     int       `json:"telegram_sent"`
	TelegramFailed   int       `json:"telegram_failed"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type ChannelQuota struct {
	Channel string `json:"channel"`
	Limit   int    `json:"limit"`
	Used    int    `json:"used"`
	Remain  int    `json:"remain"`
}

type SubscriptionOverview struct {
	Plan         SubscriptionPlan        `json:"plan"`
	Subscription InstansiSubscription    `json:"subscription"`
	Usage        SubscriptionUsage       `json:"usage"`
	Quotas       map[string]ChannelQuota `json:"quotas"`
	Billing      BillingPolicy           `json:"billing"`
}

type BillingPolicy struct {
	GraceDays          int  `json:"grace_days"`
	ExpireCheckEnabled bool `json:"expire_check_enabled"`
	BlockWhenExpired   bool `json:"block_when_expired"`
}

type SubscriptionPayment struct {
	ID             int64      `json:"id"`
	SubscriptionID int64      `json:"subscription_id"`
	InstansiID     int64      `json:"instansi_id"`
	NamaInstansi   string     `json:"nama_instansi,omitempty"`
	PlanName       string     `json:"plan_name,omitempty"`
	Amount         float64    `json:"amount"`
	PaymentMethod  string     `json:"payment_method"`
	PaymentStatus  string     `json:"payment_status"`
	PaymentAt      *time.Time `json:"payment_at"`
	ProofFilePath  string     `json:"proof_file_path"`
	ProofPublicURL string     `json:"proof_public_url"`
	Notes          string     `json:"notes"`
	VerifiedBy     *int64     `json:"verified_by"`
	VerifiedAt     *time.Time `json:"verified_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
