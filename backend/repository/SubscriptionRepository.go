package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"manajemen_message/dto"
	"manajemen_message/helper"
	"manajemen_message/model"
	"manajemen_message/utils"
	"strings"
	"time"
)

type SubscriptionRepository struct {
	db *sql.DB
}

type SubscriptionBusinessError struct{ Message string }

func (e SubscriptionBusinessError) Error() string { return e.Message }

func BusinessSubscriptionError(message string) error {
	return SubscriptionBusinessError{Message: message}
}

func IsSubscriptionBusinessError(err error) bool {
	var target SubscriptionBusinessError
	return errors.As(err, &target)
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func scanPlan(rows interface {
	Scan(dest ...interface{}) error
}) (model.SubscriptionPlan, error) {
	var plan model.SubscriptionPlan
	var wa, tg, api int
	err := rows.Scan(
		&plan.ID,
		&plan.Code,
		&plan.Name,
		&plan.Description,
		&plan.PriceMonthly,
		&plan.PriceYearly,
		&plan.MaxContacts,
		&plan.MaxPetugas,
		&plan.MaxRemindersPerMonth,
		&plan.MaxMessagesPerDay,
		&plan.MaxWhatsappMessagesPerMonth,
		&plan.MaxTelegramMessagesPerMonth,
		&wa,
		&tg,
		&api,
		&plan.Status,
		&plan.CreatedAt,
		&plan.UpdatedAt,
	)
	plan.CanUseWhatsapp = wa == 1
	plan.CanUseTelegram = tg == 1
	plan.CanUseAPI = api == 1
	return plan, err
}

const planSelect = `
	SELECT p.id, p.code, p.name, IFNULL(p.description,''), p.price_monthly, p.price_yearly,
		p.max_contacts, p.max_petugas, p.max_reminders_per_month, p.max_messages_per_day,
		p.max_whatsapp_messages_per_month, p.max_telegram_messages_per_month,
		p.can_use_whatsapp, p.can_use_telegram, p.can_use_api, p.status, p.created_at, IFNULL(p.updated_at, p.created_at)
	FROM subscription_plans p
`

func (r *SubscriptionRepository) GetPlans(limit, offset int, search string) ([]model.SubscriptionPlan, error) {
	query := planSelect + `
		WHERE (? = '' OR p.code LIKE ? OR p.name LIKE ? OR IFNULL(p.description,'') LIKE ?)
		ORDER BY p.id ASC
		LIMIT ? OFFSET ?
	`
	like := "%" + search + "%"
	rows, err := r.db.Query(query, search, like, like, like, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.SubscriptionPlan
	for rows.Next() {
		item, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *SubscriptionRepository) CountPlans(search string) (int, error) {
	like := "%" + search + "%"
	var total int
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM subscription_plans p
		WHERE (? = '' OR p.code LIKE ? OR p.name LIKE ? OR IFNULL(p.description,'') LIKE ?)
	`, search, like, like, like).Scan(&total)
	return total, err
}

func (r *SubscriptionRepository) GetPlanByID(id int64) (model.SubscriptionPlan, bool, error) {
	plan, err := scanPlan(r.db.QueryRow(planSelect+` WHERE p.id = ? LIMIT 1`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return model.SubscriptionPlan{}, false, nil
		}
		return model.SubscriptionPlan{}, false, err
	}
	return plan, true, nil
}

func (r *SubscriptionRepository) CreatePlan(plan model.SubscriptionPlan) (int64, error) {
	res, err := r.db.Exec(`
		INSERT INTO subscription_plans (
			code, name, description, price_monthly, price_yearly, max_contacts, max_petugas,
			max_reminders_per_month, max_messages_per_day, max_whatsapp_messages_per_month,
			max_telegram_messages_per_month, can_use_whatsapp, can_use_telegram, can_use_api, status, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, strings.ToLower(strings.TrimSpace(plan.Code)), plan.Name, plan.Description, plan.PriceMonthly, plan.PriceYearly, plan.MaxContacts, plan.MaxPetugas, plan.MaxRemindersPerMonth, plan.MaxMessagesPerDay, plan.MaxWhatsappMessagesPerMonth, plan.MaxTelegramMessagesPerMonth, boolInt(plan.CanUseWhatsapp), boolInt(plan.CanUseTelegram), boolInt(plan.CanUseAPI), plan.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SubscriptionRepository) UpdatePlan(id int64, plan model.SubscriptionPlan) error {
	res, err := r.db.Exec(`
		UPDATE subscription_plans SET
			code = ?, name = ?, description = ?, price_monthly = ?, price_yearly = ?,
			max_contacts = ?, max_petugas = ?, max_reminders_per_month = ?, max_messages_per_day = ?,
			max_whatsapp_messages_per_month = ?, max_telegram_messages_per_month = ?,
			can_use_whatsapp = ?, can_use_telegram = ?, can_use_api = ?, status = ?, updated_at = NOW()
		WHERE id = ?
	`, strings.ToLower(strings.TrimSpace(plan.Code)), plan.Name, plan.Description, plan.PriceMonthly, plan.PriceYearly, plan.MaxContacts, plan.MaxPetugas, plan.MaxRemindersPerMonth, plan.MaxMessagesPerDay, plan.MaxWhatsappMessagesPerMonth, plan.MaxTelegramMessagesPerMonth, boolInt(plan.CanUseWhatsapp), boolInt(plan.CanUseTelegram), boolInt(plan.CanUseAPI), plan.Status, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("plan tidak ditemukan")
	}
	return nil
}

func (r *SubscriptionRepository) DeletePlan(id int64) error {
	res, err := r.db.Exec(`UPDATE subscription_plans SET status = 0, updated_at = NOW() WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("plan tidak ditemukan")
	}
	return nil
}

func scanSubscription(rows interface {
	Scan(dest ...interface{}) error
}) (model.InstansiSubscription, error) {
	var item model.InstansiSubscription
	var endAt, trialEndAt, lastPaymentAt, nextBillingAt sql.NullTime
	err := rows.Scan(
		&item.ID, &item.InstansiID, &item.NamaInstansi, &item.PlanID, &item.PlanCode, &item.PlanName,
		&item.Status, &item.StartAt, &endAt, &trialEndAt, &lastPaymentAt, &nextBillingAt,
		&item.Notes, &item.ContactsCount, &item.PetugasCount, &item.ReminderCreated, &item.CreatedAt, &item.UpdatedAt,
	)
	if endAt.Valid {
		item.EndAt = &endAt.Time
	}
	if trialEndAt.Valid {
		item.TrialEndAt = &trialEndAt.Time
	}
	if lastPaymentAt.Valid {
		item.LastPaymentAt = &lastPaymentAt.Time
	}
	if nextBillingAt.Valid {
		item.NextBillingAt = &nextBillingAt.Time
	}
	return item, err
}

const subscriptionSelect = `
	SELECT s.id, s.instansi_id, i.nama_instansi, s.plan_id, p.code, p.name, s.status,
		s.start_at, s.end_at, s.trial_end_at, s.last_payment_at, s.next_billing_at,
		IFNULL(s.notes,''),
		(SELECT COUNT(*) FROM contacts c WHERE c.instansi_id = s.instansi_id),
		(SELECT COUNT(*) FROM petugas pt WHERE pt.instansi_id = s.instansi_id),
		IFNULL(u.reminders_created, 0),
		s.created_at, IFNULL(s.updated_at, s.created_at)
	FROM instansi_subscriptions s
	JOIN instansi i ON i.id = s.instansi_id
	JOIN subscription_plans p ON p.id = s.plan_id
	LEFT JOIN subscription_usages u ON u.instansi_id = s.instansi_id AND u.period_ym = DATE_FORMAT(NOW(), '%Y-%m')
`

func (r *SubscriptionRepository) GetActivePlan(instansiID int64) (model.SubscriptionPlan, bool, error) {
	query := planSelect + `
		JOIN instansi_subscriptions s ON p.id = s.plan_id
		WHERE s.instansi_id = ?
		AND s.status IN ('trial','active','past_due')
		AND p.status = 1
		AND (s.end_at IS NULL OR DATE_ADD(s.end_at, INTERVAL ? DAY) >= NOW())
		ORDER BY s.id DESC
		LIMIT 1
	`
	graceDays := r.billingPolicy().GraceDays
	plan, err := scanPlan(r.db.QueryRow(query, instansiID, graceDays))
	if err != nil {
		if err == sql.ErrNoRows {
			return model.SubscriptionPlan{}, false, nil
		}
		return model.SubscriptionPlan{}, false, err
	}
	return plan, true, nil
}

func (r *SubscriptionRepository) GetActiveSubscription(instansiID int64) (model.InstansiSubscription, bool, error) {
	query := subscriptionSelect + `
		WHERE s.instansi_id = ? AND s.status IN ('trial','active','past_due')
		ORDER BY s.id DESC LIMIT 1
	`
	sub, err := scanSubscription(r.db.QueryRow(query, instansiID))
	if err != nil {
		if err == sql.ErrNoRows {
			return model.InstansiSubscription{}, false, nil
		}
		return model.InstansiSubscription{}, false, err
	}
	r.applyAccessStatus(&sub)
	return sub, true, nil
}

func (r *SubscriptionRepository) GetSubscriptions(level string, instansiID int64, limit, offset int, search string) ([]model.InstansiSubscription, error) {
	query := subscriptionSelect + ` WHERE (? = '' OR i.nama_instansi LIKE ? OR p.name LIKE ? OR s.status LIKE ?)`
	like := "%" + search + "%"
	args := []interface{}{search, like, like, like}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND s.instansi_id = ?`
		args = append(args, instansiID)
	}
	query += ` ORDER BY s.id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.InstansiSubscription
	for rows.Next() {
		item, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		r.applyAccessStatus(&item)
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *SubscriptionRepository) CountSubscriptions(level string, instansiID int64, search string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM instansi_subscriptions s
		JOIN instansi i ON i.id = s.instansi_id
		JOIN subscription_plans p ON p.id = s.plan_id
		WHERE (? = '' OR i.nama_instansi LIKE ? OR p.name LIKE ? OR s.status LIKE ?)
	`
	like := "%" + search + "%"
	args := []interface{}{search, like, like, like}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND s.instansi_id = ?`
		args = append(args, instansiID)
	}
	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	return total, err
}

func (r *SubscriptionRepository) GetSubscriptionByID(id int64, level string, instansiID int64) (model.InstansiSubscription, bool, error) {
	query := subscriptionSelect + ` WHERE s.id = ?`
	args := []interface{}{id}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND s.instansi_id = ?`
		args = append(args, instansiID)
	}
	sub, err := scanSubscription(r.db.QueryRow(query, args...))
	if err != nil {
		if err == sql.ErrNoRows {
			return model.InstansiSubscription{}, false, nil
		}
		return model.InstansiSubscription{}, false, err
	}
	r.applyAccessStatus(&sub)
	return sub, true, nil
}

func (r *SubscriptionRepository) AssignSubscription(instansiID, planID int64, status string, startAt time.Time, endAt, trialEndAt *time.Time, notes string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE instansi_subscriptions SET status='cancelled', updated_at=NOW() WHERE instansi_id=? AND status IN ('trial','active','past_due')`, instansiID); err != nil {
		return err
	}
	_, err = tx.Exec(`
		INSERT INTO instansi_subscriptions (instansi_id, plan_id, status, start_at, end_at, trial_end_at, notes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
	`, instansiID, planID, status, startAt, endAt, trialEndAt, notes)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *SubscriptionRepository) UpdateSubscription(id int64, planID *int64, status *string, startAt, endAt, trialEndAt *time.Time, notes *string) error {
	var sets []string
	var args []interface{}
	if planID != nil {
		sets = append(sets, "plan_id = ?")
		args = append(args, *planID)
	}
	if status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *status)
	}
	if startAt != nil {
		sets = append(sets, "start_at = ?")
		args = append(args, *startAt)
	}
	if endAt != nil {
		sets = append(sets, "end_at = ?")
		args = append(args, *endAt)
	}
	if trialEndAt != nil {
		sets = append(sets, "trial_end_at = ?")
		args = append(args, *trialEndAt)
	}
	if notes != nil {
		sets = append(sets, "notes = ?")
		args = append(args, *notes)
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at = NOW()")
	query := fmt.Sprintf(`UPDATE instansi_subscriptions SET %s WHERE id = ?`, strings.Join(sets, ", "))
	args = append(args, id)
	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("langganan tidak ditemukan")
	}
	return nil
}

func (r *SubscriptionRepository) DeleteSubscription(id int64) error {
	res, err := r.db.Exec(`UPDATE instansi_subscriptions SET status = 'cancelled', updated_at = NOW() WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("langganan tidak ditemukan")
	}
	return nil
}

func (r *SubscriptionRepository) EnsureCanCreateContact(instansiID int64) error {
	plan, found, err := r.GetActivePlan(instansiID)
	if err != nil {
		return err
	}
	if !found {
		return BusinessSubscriptionError("instansi belum memiliki langganan aktif")
	}
	if plan.MaxContacts <= 0 {
		return nil
	}
	var total int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM contacts WHERE instansi_id = ?`, instansiID).Scan(&total); err != nil {
		return err
	}
	if total >= plan.MaxContacts {
		return BusinessSubscriptionError(fmt.Sprintf("limit contact paket %s tercapai: %d/%d", plan.Name, total, plan.MaxContacts))
	}
	return nil
}

func (r *SubscriptionRepository) EnsureCanCreatePetugas(instansiID int64) error {
	plan, found, err := r.GetActivePlan(instansiID)
	if err != nil {
		return err
	}
	if !found {
		return BusinessSubscriptionError("instansi belum memiliki langganan aktif")
	}
	if plan.MaxPetugas <= 0 {
		return nil
	}
	var total int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM petugas WHERE instansi_id = ?`, instansiID).Scan(&total); err != nil {
		return err
	}
	if total >= plan.MaxPetugas {
		return BusinessSubscriptionError(fmt.Sprintf("limit petugas paket %s tercapai: %d/%d", plan.Name, total, plan.MaxPetugas))
	}
	return nil
}

func (r *SubscriptionRepository) EnsureCanCreateReminders(instansiID int64, newReminderCount int) error {
	plan, found, err := r.GetActivePlan(instansiID)
	if err != nil {
		return err
	}
	if !found {
		return BusinessSubscriptionError("instansi belum memiliki langganan aktif")
	}
	if plan.MaxRemindersPerMonth <= 0 {
		return nil
	}
	var total int
	err = r.db.QueryRow(`
		SELECT IFNULL(reminders_created, 0)
		FROM subscription_usages
		WHERE instansi_id = ? AND period_ym = DATE_FORMAT(NOW(), '%Y-%m')
	`, instansiID).Scan(&total)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if total+newReminderCount > plan.MaxRemindersPerMonth {
		return BusinessSubscriptionError(fmt.Sprintf("limit reminder bulanan paket %s terlampaui: %d + %d dari %d", plan.Name, total, newReminderCount, plan.MaxRemindersPerMonth))
	}
	return nil
}

func (r *SubscriptionRepository) EnsureCanSendChannel(instansiID int64, channel string) error {
	plan, found, err := r.GetActivePlan(instansiID)
	if err != nil {
		return err
	}
	if !found {
		return BusinessSubscriptionError("instansi belum memiliki langganan aktif")
	}

	channel = strings.ToLower(strings.TrimSpace(channel))
	limit := 0
	used := 0
	switch channel {
	case "whatsapp":
		if !plan.CanUseWhatsapp {
			return BusinessSubscriptionError(fmt.Sprintf("paket %s tidak mengizinkan pengiriman WhatsApp", plan.Name))
		}
		limit = plan.MaxWhatsappMessagesPerMonth
		err = r.db.QueryRow(`
			SELECT IFNULL(whatsapp_sent,0)
			FROM subscription_usages WHERE instansi_id = ? AND period_ym = DATE_FORMAT(NOW(), '%Y-%m')
		`, instansiID).Scan(&used)
	case "telegram":
		if !plan.CanUseTelegram {
			return BusinessSubscriptionError(fmt.Sprintf("paket %s tidak mengizinkan pengiriman Telegram", plan.Name))
		}
		limit = plan.MaxTelegramMessagesPerMonth
		err = r.db.QueryRow(`
			SELECT IFNULL(telegram_sent,0)
			FROM subscription_usages WHERE instansi_id = ? AND period_ym = DATE_FORMAT(NOW(), '%Y-%m')
		`, instansiID).Scan(&used)
	default:
		return BusinessSubscriptionError(fmt.Sprintf("channel %s tidak dikenali", channel))
	}
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if limit <= 0 {
		return nil
	}
	if used >= limit {
		return BusinessSubscriptionError(fmt.Sprintf("limit pesan %s bulanan paket %s tercapai: %d/%d", channel, plan.Name, used, limit))
	}
	return nil
}

func (r *SubscriptionRepository) GetCurrentUsage(instansiID int64) (model.SubscriptionUsage, error) {
	period := time.Now().Format("2006-01")
	var usage model.SubscriptionUsage
	err := r.db.QueryRow(`
		SELECT id, instansi_id, period_ym, contacts_count, petugas_count, reminders_created,
			messages_sent, messages_failed, whatsapp_sent, whatsapp_failed, telegram_sent, telegram_failed,
			created_at, IFNULL(updated_at, created_at)
		FROM subscription_usages
		WHERE instansi_id = ? AND period_ym = ?
	`, instansiID, period).Scan(&usage.ID, &usage.InstansiID, &usage.PeriodYM, &usage.ContactsCount, &usage.PetugasCount, &usage.RemindersCreated, &usage.MessagesSent, &usage.MessagesFailed, &usage.WhatsappSent, &usage.WhatsappFailed, &usage.TelegramSent, &usage.TelegramFailed, &usage.CreatedAt, &usage.UpdatedAt)
	if err == sql.ErrNoRows {
		usage.InstansiID = instansiID
		usage.PeriodYM = period
		return usage, nil
	}
	return usage, err
}

func (r *SubscriptionRepository) GetOverview(instansiID int64) (model.SubscriptionOverview, bool, error) {
	plan, found, err := r.GetActivePlan(instansiID)
	if err != nil || !found {
		return model.SubscriptionOverview{}, found, err
	}
	sub, _, err := r.GetActiveSubscription(instansiID)
	if err != nil {
		return model.SubscriptionOverview{}, false, err
	}
	usage, err := r.GetCurrentUsage(instansiID)
	if err != nil {
		return model.SubscriptionOverview{}, false, err
	}
	waUsed := usage.WhatsappSent + usage.WhatsappFailed
	tgUsed := usage.TelegramSent + usage.TelegramFailed
	return model.SubscriptionOverview{
		Plan:         plan,
		Subscription: sub,
		Usage:        usage,
		Billing:      r.billingPolicy(),
		Quotas: map[string]model.ChannelQuota{
			"whatsapp": {Channel: "whatsapp", Limit: plan.MaxWhatsappMessagesPerMonth, Used: waUsed, Remain: remain(plan.MaxWhatsappMessagesPerMonth, waUsed)},
			"telegram": {Channel: "telegram", Limit: plan.MaxTelegramMessagesPerMonth, Used: tgUsed, Remain: remain(plan.MaxTelegramMessagesPerMonth, tgUsed)},
		},
	}, true, nil
}

func remain(limit, used int) int {
	if limit <= 0 {
		return -1
	}
	if used >= limit {
		return 0
	}
	return limit - used
}

func scanPayment(rows interface {
	Scan(dest ...interface{}) error
}) (model.SubscriptionPayment, error) {
	var p model.SubscriptionPayment
	var paymentAt, verifiedAt, updatedAt sql.NullTime
	var verifiedBy sql.NullInt64
	err := rows.Scan(&p.ID, &p.SubscriptionID, &p.InstansiID, &p.NamaInstansi, &p.PlanName, &p.Amount, &p.PaymentMethod, &p.PaymentStatus, &paymentAt, &p.ProofFilePath, &p.ProofPublicURL, &p.Notes, &verifiedBy, &verifiedAt, &p.CreatedAt, &updatedAt)
	if paymentAt.Valid {
		p.PaymentAt = &paymentAt.Time
	}
	if verifiedBy.Valid {
		p.VerifiedBy = &verifiedBy.Int64
	}
	if verifiedAt.Valid {
		p.VerifiedAt = &verifiedAt.Time
	}
	if updatedAt.Valid {
		p.UpdatedAt = updatedAt.Time
	}
	return p, err
}

const paymentSelect = `
	SELECT py.id, py.subscription_id, py.instansi_id, i.nama_instansi, p.name, py.amount,
		py.payment_method, py.payment_status, py.payment_at, IFNULL(py.proof_file_path,''), IFNULL(py.proof_public_url,''), IFNULL(py.notes,''),
		py.verified_by, py.verified_at, py.created_at, py.updated_at
	FROM subscription_payments py
	JOIN instansi i ON i.id = py.instansi_id
	JOIN instansi_subscriptions s ON s.id = py.subscription_id
	JOIN subscription_plans p ON p.id = s.plan_id
`

func (r *SubscriptionRepository) CreatePayment(subscriptionID, instansiID int64, amount float64, method, proofPath, proofURL, notes string) (int64, error) {
	res, err := r.db.Exec(`
		INSERT INTO subscription_payments (subscription_id, instansi_id, amount, payment_method, payment_status, payment_at, proof_file_path, proof_public_url, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'pending', NOW(), ?, ?, ?, NOW(), NOW())
	`, subscriptionID, instansiID, amount, method, proofPath, proofURL, notes)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SubscriptionRepository) GetPayments(level string, instansiID int64, limit, offset int, search string) ([]model.SubscriptionPayment, error) {
	query := paymentSelect + ` WHERE (? = '' OR i.nama_instansi LIKE ? OR p.name LIKE ? OR py.payment_status LIKE ?)`
	like := "%" + search + "%"
	args := []interface{}{search, like, like, like}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND py.instansi_id = ?`
		args = append(args, instansiID)
	}
	query += ` ORDER BY py.id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.SubscriptionPayment
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *SubscriptionRepository) CountPayments(level string, instansiID int64, search string) (int, error) {
	query := `
		SELECT COUNT(*) FROM subscription_payments py
		JOIN instansi i ON i.id = py.instansi_id
		JOIN instansi_subscriptions s ON s.id = py.subscription_id
		JOIN subscription_plans p ON p.id = s.plan_id
		WHERE (? = '' OR i.nama_instansi LIKE ? OR p.name LIKE ? OR py.payment_status LIKE ?)
	`
	like := "%" + search + "%"
	args := []interface{}{search, like, like, like}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND py.instansi_id = ?`
		args = append(args, instansiID)
	}
	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	return total, err
}

func (r *SubscriptionRepository) VerifyPayment(paymentID int64, status string, notes string, verifiedBy int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var subscriptionID int64
	if err := tx.QueryRow(`SELECT subscription_id FROM subscription_payments WHERE id = ? FOR UPDATE`, paymentID).Scan(&subscriptionID); err != nil {
		return err
	}
	_, err = tx.Exec(`UPDATE subscription_payments SET payment_status = ?, notes = ?, verified_by = ?, verified_at = NOW(), updated_at = NOW() WHERE id = ?`, status, notes, verifiedBy, paymentID)
	if err != nil {
		return err
	}
	if status == "verified" {
		_, err = tx.Exec(`
			UPDATE instansi_subscriptions
			SET status = 'active', last_payment_at = NOW(), next_billing_at = COALESCE(end_at, DATE_ADD(NOW(), INTERVAL 30 DAY)),
				end_at = COALESCE(end_at, DATE_ADD(NOW(), INTERVAL 30 DAY)), updated_at = NOW()
			WHERE id = ?
		`, subscriptionID)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *SubscriptionRepository) RegisterTenant(req dto.RegisterSubscriptionRequest, proofPath, proofURL string) (int64, int64, int64, int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, 0, 0, 0, err
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM akun WHERE username = ?`, req.Username).Scan(&exists); err != nil {
		return 0, 0, 0, 0, err
	}
	if exists > 0 {
		return 0, 0, 0, 0, fmt.Errorf("username sudah digunakan")
	}

	plan, found, err := scanPlanTx(tx, req.PlanID)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	if !found || plan.Status != 1 {
		return 0, 0, 0, 0, fmt.Errorf("plan tidak ditemukan atau tidak aktif")
	}

	token := fmt.Sprintf("TENANT-%d", time.Now().UnixNano())
	res, err := tx.Exec(`INSERT INTO instansi (nama_instansi, token_instansi, alamat_instansi, telepon_instansi, status, created_at) VALUES (?, ?, ?, ?, 1, NOW())`, req.NamaInstansi, token, req.AlamatInstansi, helper.NormalizeIndonesianPhone(req.TeleponInstansi))
	if err != nil {
		return 0, 0, 0, 0, err
	}
	instansiID, err := res.LastInsertId()
	if err != nil {
		return 0, 0, 0, 0, err
	}

	nik := strings.TrimSpace(req.NikPengguna)
	if nik == "" {
		nik = fmt.Sprintf("REG-%d", time.Now().UnixNano())
	}
	res, err = tx.Exec(`INSERT INTO petugas (instansi_id, nama_petugas, nik_petugas, telepon_petugas, status_petugas, created_at) VALUES (?, ?, ?, ?, 1, NOW())`, instansiID, req.NamaPengguna, nik, helper.NormalizeIndonesianPhone(req.TeleponPengguna))
	if err != nil {
		return 0, 0, 0, 0, err
	}
	petugasID, err := res.LastInsertId()
	if err != nil {
		return 0, 0, 0, 0, err
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	res, err = tx.Exec(`INSERT INTO akun (instansi_id, id_petugas, username, password, created_at) VALUES (?, ?, ?, ?, NOW())`, instansiID, petugasID, req.Username, hash)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	akunID, err := res.LastInsertId()
	if err != nil {
		return 0, 0, 0, 0, err
	}

	_, _ = tx.Exec(`
		INSERT IGNORE INTO akun_role_assignments (akun_id, role_id, created_at)
		SELECT ?, id, NOW() FROM roles WHERE code = 'admin' LIMIT 1
	`, akunID)

	status := "active"
	startAt := time.Now()
	endAt := startAt.AddDate(0, 1, 0)
	if plan.PriceMonthly > 0 || plan.PriceYearly > 0 {
		status = "past_due"
	}
	res, err = tx.Exec(`
		INSERT INTO instansi_subscriptions (instansi_id, plan_id, status, start_at, end_at, notes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW())
	`, instansiID, req.PlanID, status, startAt, endAt, req.Notes)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	subscriptionID, err := res.LastInsertId()
	if err != nil {
		return 0, 0, 0, 0, err
	}
	if proofPath != "" || proofURL != "" {
		if _, err := tx.Exec(`
			INSERT INTO subscription_payments (subscription_id, instansi_id, amount, payment_method, payment_status, payment_at, proof_file_path, proof_public_url, notes, created_at, updated_at)
			VALUES (?, ?, ?, 'transfer', 'pending', NOW(), ?, ?, ?, NOW(), NOW())
		`, subscriptionID, instansiID, plan.PriceMonthly, proofPath, proofURL, req.Notes); err != nil {
			return 0, 0, 0, 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, 0, 0, err
	}
	return instansiID, petugasID, akunID, subscriptionID, nil
}

func scanPlanTx(tx *sql.Tx, id int64) (model.SubscriptionPlan, bool, error) {
	plan, err := scanPlan(tx.QueryRow(planSelect+` WHERE p.id = ? LIMIT 1`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return model.SubscriptionPlan{}, false, nil
		}
		return model.SubscriptionPlan{}, false, err
	}
	return plan, true, nil
}

func (r *SubscriptionRepository) billingPolicy() model.BillingPolicy {
	settings := NewSettingRepository(r.db).GetRuntimeSettings()
	return model.BillingPolicy{GraceDays: settings.BillingGraceDays, ExpireCheckEnabled: settings.ExpireCheckEnabled, BlockWhenExpired: settings.BlockWhenExpired}
}

func (r *SubscriptionRepository) applyAccessStatus(sub *model.InstansiSubscription) {
	policy := r.billingPolicy()
	sub.IsAccessAllowed = true
	if sub.EndAt != nil {
		graceUntil := sub.EndAt.AddDate(0, 0, policy.GraceDays)
		sub.PaymentGraceUntil = &graceUntil
		now := time.Now()
		sub.DaysRemaining = int(time.Until(*sub.EndAt).Hours() / 24)
		if policy.ExpireCheckEnabled && policy.BlockWhenExpired && now.After(graceUntil) {
			sub.IsAccessAllowed = false
			sub.AccessBlockReason = "masa aktif langganan dan masa tenggang sudah berakhir"
		}
	}
	if sub.Status == "cancelled" || sub.Status == "expired" {
		sub.IsAccessAllowed = false
		sub.AccessBlockReason = "status langganan tidak aktif"
	}
}
