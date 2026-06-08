package repository

import (
	"database/sql"
	"fmt"
	"manajemen_message/model"
	"strings"
	"time"
)

type ReminderRepository struct {
	db *sql.DB
}

type reminderContactSnapshot struct {
	ContactID     int
	InstansiID    int
	Name          string
	Phone         string
	ChatID        string
	TokenInstansi string
}

func NewReminderRepository(db *sql.DB) *ReminderRepository {
	return &ReminderRepository{db: db}
}

func isSuperAdmin(level string) bool {
	return strings.EqualFold(level, "super_admin")
}

func normalizeDateOnly(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", false
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return "", false
	}
	return parsed.Format("2006-01-02"), true
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	items := make([]string, n)
	for i := range items {
		items[i] = "?"
	}
	return strings.Join(items, ",")
}

// ResolveContactIDs memastikan target reminder selalu milik instansi login.
func (r *ReminderRepository) ResolveContactIDs(instansiID int64, targetMode string, idContact int, ids []int) ([]int, error) {
	mode := strings.ToLower(strings.TrimSpace(targetMode))
	if mode == "" {
		mode = "one"
	}

	if mode == "all" {
		rows, err := r.db.Query(`
			SELECT id
			FROM contacts
			WHERE instansi_id = ?
			AND status = 1
			ORDER BY name ASC
		`, instansiID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var result []int
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err != nil {
				return nil, err
			}
			result = append(result, id)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		if len(result) == 0 {
			return nil, fmt.Errorf("contact aktif tidak ditemukan")
		}
		return result, nil
	}

	seen := map[int]bool{}
	var wanted []int
	if idContact > 0 {
		seen[idContact] = true
		wanted = append(wanted, idContact)
	}
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			wanted = append(wanted, id)
		}
	}
	if len(wanted) == 0 {
		return nil, fmt.Errorf("minimal satu contact wajib dipilih")
	}

	args := []interface{}{instansiID}
	for _, id := range wanted {
		args = append(args, id)
	}

	query := fmt.Sprintf(`
		SELECT id
		FROM contacts
		WHERE instansi_id = ?
		AND status = 1
		AND id IN (%s)
		ORDER BY name ASC
	`, placeholders(len(wanted)))

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(result) != len(wanted) {
		return nil, fmt.Errorf("sebagian contact tidak ditemukan, tidak aktif, atau bukan milik instansi login")
	}

	return result, nil
}

func (r *ReminderRepository) loadReminderContactSnapshots(tx *sql.Tx, instansiID int64, contactIDs []int) (map[int]reminderContactSnapshot, error) {
	if len(contactIDs) == 0 {
		return map[int]reminderContactSnapshot{}, nil
	}

	args := []interface{}{instansiID}
	for _, id := range contactIDs {
		args = append(args, id)
	}

	query := fmt.Sprintf(`
		SELECT
			c.id,
			c.instansi_id,
			COALESCE(NULLIF(c.name, ''), 'Bapak/Ibu') AS name,
			COALESCE(NULLIF(c.phone, ''), '') AS phone,
			COALESCE(NULLIF(c.chat_id, ''), '0') AS chat_id,
			COALESCE(NULLIF(i.token_instansi, ''), '0') AS token_instansi
		FROM contacts c
		INNER JOIN instansi i ON i.id = c.instansi_id
		WHERE c.instansi_id = ?
		AND c.status = 1
		AND c.id IN (%s)
	`, placeholders(len(contactIDs)))

	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int]reminderContactSnapshot, len(contactIDs))
	for rows.Next() {
		var item reminderContactSnapshot
		if err := rows.Scan(&item.ContactID, &item.InstansiID, &item.Name, &item.Phone, &item.ChatID, &item.TokenInstansi); err != nil {
			return nil, err
		}
		result[item.ContactID] = item
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(result) != len(contactIDs) {
		return nil, fmt.Errorf("sebagian contact tidak ditemukan, tidak aktif, atau bukan milik instansi login")
	}

	return result, nil
}

func (r *ReminderRepository) CreateBatchAndReminders(instansiID int64, createdBy int64, targetMode string, contactIDs []int, scheduleStart time.Time, repeatCount int, intervalDays int, reminders []model.Reminder) (int64, error) {
	if len(reminders) == 0 {
		return 0, fmt.Errorf("tidak ada reminder yang bisa dibuat")
	}
	if instansiID == 0 {
		instansiID = int64(reminders[0].InstansiID)
	}
	if targetMode == "" {
		targetMode = "one"
	}

	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var createdByArg interface{}
	if createdBy > 0 {
		createdByArg = createdBy
	}

	res, err := tx.Exec(`
		INSERT INTO reminder_batches (instansi_id, created_by, target_mode, contact_count, schedule_start, repeat_count, interval_days, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'queued', NOW())
	`, instansiID, createdByArg, targetMode, len(contactIDs), scheduleStart, repeatCount, intervalDays)
	if err != nil {
		return 0, err
	}
	batchID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	contactSnapshots, err := r.loadReminderContactSnapshots(tx, instansiID, contactIDs)
	if err != nil {
		return 0, err
	}

	if len(contactIDs) > 0 {
		stmtBatch, err := tx.Prepare(`INSERT IGNORE INTO reminder_batch_contacts (batch_id, contact_id, created_at) VALUES (?, ?, NOW())`)
		if err != nil {
			return 0, err
		}
		defer stmtBatch.Close()
		for _, id := range contactIDs {
			if _, err := stmtBatch.Exec(batchID, id); err != nil {
				return 0, err
			}
		}
	}

	stmt, err := tx.Prepare(`
		INSERT INTO reminder (
			batch_id,
			id_contact,
			instansi_id,
			token_instansi,
			phone,
			chat_id,
			name,
			pesan_reminder,
			waktu_kirim_reminder,
			status_reminder,
			created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	for _, rm := range reminders {
		snapshot, ok := contactSnapshots[rm.IDContact]
		if !ok {
			return 0, fmt.Errorf("snapshot contact %d tidak ditemukan", rm.IDContact)
		}
		if _, err := stmt.Exec(
			batchID,
			rm.IDContact,
			rm.InstansiID,
			snapshot.TokenInstansi,
			snapshot.Phone,
			snapshot.ChatID,
			snapshot.Name,
			rm.PesanReminder,
			rm.WaktuKirimReminder,
			rm.StatusReminder,
		); err != nil {
			return 0, err
		}
	}

	period := scheduleStart.Format("2006-01")
	_, _ = tx.Exec(`
		INSERT INTO subscription_usages (instansi_id, period_ym, reminders_created, created_at)
		VALUES (?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE reminders_created = reminders_created + VALUES(reminders_created), updated_at = NOW()
	`, instansiID, period, len(reminders))

	return batchID, tx.Commit()
}

func (r *ReminderRepository) GetAll(level string, instansiID int64, limit int, offset int, search string, dateFrom string, dateTo string) ([]model.Reminder, error) {
	query := `
		SELECT
			r.id_reminder,
			r.id_contact,
			r.instansi_id,
			r.pesan_reminder,
			r.waktu_kirim_reminder,
			r.status_reminder,
			COALESCE(c.name, r.name),
			COALESCE(NULLIF(c.phone, ''), r.phone),
			COALESCE(NULLIF(c.chat_id, ''), r.chat_id),
			COALESCE(i.token_instansi, r.token_instansi),
			COALESCE(i.token_telegram_bot, '')
		FROM reminder r
		LEFT JOIN contacts c ON c.id = r.id_contact AND c.instansi_id = r.instansi_id
		LEFT JOIN instansi i ON i.id = r.instansi_id
		WHERE (
			COALESCE(c.name, r.name) LIKE ?
			OR COALESCE(c.phone, r.phone) LIKE ?
			OR r.pesan_reminder LIKE ?
			OR r.status_reminder LIKE ?
			OR DATE(r.waktu_kirim_reminder) LIKE ?
		)
	`

	searchParam := "%" + search + "%"
	args := []interface{}{searchParam, searchParam, searchParam, searchParam, searchParam}

	if !isSuperAdmin(level) {
		query += ` AND r.instansi_id = ?`
		args = append(args, instansiID)
	}
	if startDate, ok := normalizeDateOnly(dateFrom); ok {
		query += ` AND DATE(r.waktu_kirim_reminder) >= ?`
		args = append(args, startDate)
	}
	if endDate, ok := normalizeDateOnly(dateTo); ok {
		query += ` AND DATE(r.waktu_kirim_reminder) <= ?`
		args = append(args, endDate)
	}

	query += `
		ORDER BY r.waktu_kirim_reminder DESC, r.id_reminder DESC
		LIMIT ? OFFSET ?
	`
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Reminder
	for rows.Next() {
		var rm model.Reminder
		var chatID, token, telegramToken sql.NullString
		if err := rows.Scan(&rm.IDReminder, &rm.IDContact, &rm.InstansiID, &rm.PesanReminder, &rm.WaktuKirimReminder, &rm.StatusReminder, &rm.Name, &rm.Phone, &chatID, &token, &telegramToken); err != nil {
			return nil, err
		}
		if chatID.Valid {
			rm.ChatID = chatID.String
		}
		if token.Valid {
			rm.TokenInstansi = token.String
		}
		if telegramToken.Valid {
			rm.TokenTelegramBot = telegramToken.String
		}
		list = append(list, rm)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ReminderRepository) GetByID(id int, level string, instansiID int64) (model.Reminder, bool, error) {
	query := `
		SELECT
			r.id_reminder,
			r.id_contact,
			r.instansi_id,
			r.pesan_reminder,
			r.waktu_kirim_reminder,
			r.status_reminder,
			COALESCE(NULLIF(c.phone, ''), r.phone),
			COALESCE(NULLIF(c.chat_id, ''), r.chat_id),
			COALESCE(c.name, r.name),
			COALESCE(i.token_instansi, r.token_instansi),
			COALESCE(i.token_telegram_bot, '')
		FROM reminder r
		LEFT JOIN contacts c ON c.id = r.id_contact AND c.instansi_id = r.instansi_id
		LEFT JOIN instansi i ON i.id = r.instansi_id
		WHERE r.id_reminder = ?
	`
	args := []interface{}{id}
	if !isSuperAdmin(level) {
		query += ` AND r.instansi_id = ?`
		args = append(args, instansiID)
	}

	var rm model.Reminder
	var phone, chatID, name, token, telegramToken sql.NullString
	err := r.db.QueryRow(query, args...).Scan(&rm.IDReminder, &rm.IDContact, &rm.InstansiID, &rm.PesanReminder, &rm.WaktuKirimReminder, &rm.StatusReminder, &phone, &chatID, &name, &token, &telegramToken)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Reminder{}, false, nil
		}
		return model.Reminder{}, false, err
	}
	if phone.Valid {
		rm.Phone = phone.String
	}
	if chatID.Valid {
		rm.ChatID = chatID.String
	}
	if name.Valid {
		rm.Name = name.String
	}
	if token.Valid {
		rm.TokenInstansi = token.String
	}
	if telegramToken.Valid {
		rm.TokenTelegramBot = telegramToken.String
	}
	return rm, true, nil
}

func (r *ReminderRepository) Update(id int, rm model.Reminder, level string, instansiID int64) error {
	var sets []string
	var args []interface{}

	if rm.IDContact != 0 {
		sets = append(sets, "id_contact = ?")
		args = append(args, rm.IDContact)
	}
	if rm.PesanReminder != "" {
		sets = append(sets, "pesan_reminder = ?")
		args = append(args, rm.PesanReminder)
	}
	if !rm.WaktuKirimReminder.IsZero() {
		sets = append(sets, "waktu_kirim_reminder = ?")
		args = append(args, rm.WaktuKirimReminder)
	}
	if rm.StatusReminder != "" {
		sets = append(sets, "status_reminder = ?")
		args = append(args, rm.StatusReminder)
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at = NOW()")

	query := fmt.Sprintf(`UPDATE reminder SET %s WHERE id_reminder = ?`, strings.Join(sets, ", "))
	args = append(args, id)
	if !isSuperAdmin(level) {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("reminder tidak ditemukan atau bukan milik instansi login")
	}
	return nil
}

func (r *ReminderRepository) Delete(id int, level string, instansiID int64) error {
	query := `UPDATE reminder SET status_reminder = 'failed', updated_at = NOW() WHERE id_reminder = ?`
	args := []interface{}{id}
	if !isSuperAdmin(level) {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}
	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("reminder tidak ditemukan atau bukan milik instansi login")
	}
	return nil
}

func (r *ReminderRepository) CountAll(level string, instansiID int64, search string, dateFrom string, dateTo string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM reminder r
		LEFT JOIN contacts c ON c.id = r.id_contact AND c.instansi_id = r.instansi_id
		WHERE (
			COALESCE(c.name, r.name) LIKE ?
			OR COALESCE(c.phone, r.phone) LIKE ?
			OR r.pesan_reminder LIKE ?
			OR r.status_reminder LIKE ?
			OR DATE(r.waktu_kirim_reminder) LIKE ?
		)
	`
	searchParam := "%" + search + "%"
	args := []interface{}{searchParam, searchParam, searchParam, searchParam, searchParam}
	if !isSuperAdmin(level) {
		query += ` AND r.instansi_id = ?`
		args = append(args, instansiID)
	}
	if startDate, ok := normalizeDateOnly(dateFrom); ok {
		query += ` AND DATE(r.waktu_kirim_reminder) >= ?`
		args = append(args, startDate)
	}
	if endDate, ok := normalizeDateOnly(dateTo); ok {
		query += ` AND DATE(r.waktu_kirim_reminder) <= ?`
		args = append(args, endDate)
	}

	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	return total, err
}

func (r *ReminderRepository) GetPending(limit int) ([]model.Reminder, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	query := `
		SELECT
			r.id_reminder,
			r.id_contact,
			r.instansi_id,
			r.pesan_reminder,
			r.waktu_kirim_reminder,
			r.status_reminder,
			COALESCE(NULLIF(c.phone, ''), r.phone),
			COALESCE(NULLIF(c.chat_id, ''), r.chat_id),
			COALESCE(c.name, r.name),
			COALESCE(i.token_instansi, r.token_instansi),
			COALESCE(i.token_telegram_bot, '')
		FROM reminder r
		LEFT JOIN contacts c ON c.id = r.id_contact AND c.instansi_id = r.instansi_id AND c.status = 1
		LEFT JOIN instansi i ON i.id = r.instansi_id AND i.status = 1
		WHERE r.status_reminder = 'pending'
		AND DATE(r.waktu_kirim_reminder) = CURRENT_DATE()
		AND r.waktu_kirim_reminder <= NOW()
		AND c.id IS NOT NULL
		AND i.id IS NOT NULL
		ORDER BY r.waktu_kirim_reminder ASC, r.id_reminder ASC
		LIMIT ?
	`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Reminder
	for rows.Next() {
		var rm model.Reminder
		var phone, chatID, name, token, telegramToken sql.NullString
		if err := rows.Scan(&rm.IDReminder, &rm.IDContact, &rm.InstansiID, &rm.PesanReminder, &rm.WaktuKirimReminder, &rm.StatusReminder, &phone, &chatID, &name, &token, &telegramToken); err != nil {
			return nil, err
		}
		if phone.Valid {
			rm.Phone = phone.String
		}
		if chatID.Valid {
			rm.ChatID = chatID.String
		}
		if name.Valid {
			rm.Name = name.String
		}
		if token.Valid {
			rm.TokenInstansi = token.String
		}
		if telegramToken.Valid {
			rm.TokenTelegramBot = telegramToken.String
		}
		list = append(list, rm)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ReminderRepository) UpdateStatus(id int, status string) error {
	_, err := r.db.Exec(`
		UPDATE reminder
		SET status_reminder = ?, updated_at = NOW()
		WHERE id_reminder = ?
	`, status, id)
	return err
}

func (r *ReminderRepository) CountAllNoCondition(level string, instansiID int64) (int, error) {
	query := `SELECT COUNT(*) FROM reminder WHERE 1=1`
	args := []interface{}{}
	if !isSuperAdmin(level) {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func (r *ReminderRepository) CountReminderByStatus(status string, level string, instansiID int64) (int, error) {
	query := `SELECT COUNT(*) FROM reminder WHERE status_reminder = ?`
	args := []interface{}{status}
	if !isSuperAdmin(level) {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func (r *ReminderRepository) SetProcessing(id int) error {
	res, err := r.db.Exec(`
		UPDATE reminder
		SET status_reminder = 'processing', updated_at = NOW()
		WHERE id_reminder = ? AND status_reminder = 'pending'
	`, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("reminder sudah diproses worker lain atau status bukan pending")
	}
	return nil
}

func (r *ReminderRepository) CreateDeliveryLog(input model.DeliveryLogInput) (int64, error) {
	if input.Attempt <= 0 {
		input.Attempt = 1
	}
	var sentAt interface{}
	if input.SentAt != nil {
		sentAt = *input.SentAt
	}

	res, err := r.db.Exec(`
		INSERT INTO notification_delivery_logs (
			reminder_id, instansi_id, channel, target, status,
			response_code, response_body, error_message, attempt, duration_ms, sent_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`, input.ReminderID, input.InstansiID, input.Channel, input.Target, input.Status, input.ResponseCode, input.ResponseBody, input.ErrorMessage, input.Attempt, input.DurationMS, sentAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ReminderRepository) IncrementMessageUsage(instansiID int, channel string, sent int, failed int) error {
	period := time.Now().Format("2006-01")
	waSent, waFailed, tgSent, tgFailed := 0, 0, 0, 0
	switch strings.ToLower(strings.TrimSpace(channel)) {
	case "whatsapp":
		waSent, waFailed = sent, failed
	case "telegram":
		tgSent, tgFailed = sent, failed
	}
	_, err := r.db.Exec(`
		INSERT INTO subscription_usages (
			instansi_id, period_ym, messages_sent, messages_failed,
			whatsapp_sent, whatsapp_failed, telegram_sent, telegram_failed, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE
			messages_sent = messages_sent + VALUES(messages_sent),
			messages_failed = messages_failed + VALUES(messages_failed),
			whatsapp_sent = whatsapp_sent + VALUES(whatsapp_sent),
			whatsapp_failed = whatsapp_failed + VALUES(whatsapp_failed),
			telegram_sent = telegram_sent + VALUES(telegram_sent),
			telegram_failed = telegram_failed + VALUES(telegram_failed),
			updated_at = NOW()
	`, instansiID, period, sent, failed, waSent, waFailed, tgSent, tgFailed)
	return err
}

func (r *ReminderRepository) GetDeliverySummary(level string, instansiID int64) (model.DeliverySummary, error) {
	var summary model.DeliverySummary
	reminderWhere := `WHERE 1=1`
	logWhere := `WHERE 1=1`
	argsReminder := []interface{}{}
	argsLog := []interface{}{}
	if !isSuperAdmin(level) {
		reminderWhere += ` AND instansi_id = ?`
		logWhere += ` AND instansi_id = ?`
		argsReminder = append(argsReminder, instansiID)
		argsLog = append(argsLog, instansiID)
	}

	queryReminder := `
		SELECT
			COUNT(*),
			COALESCE(SUM(status_reminder = 'pending'), 0),
			COALESCE(SUM(status_reminder = 'processing'), 0),
			COALESCE(SUM(status_reminder = 'send'), 0),
			COALESCE(SUM(status_reminder = 'partial'), 0),
			COALESCE(SUM(status_reminder = 'failed'), 0)
		FROM reminder ` + reminderWhere
	if err := r.db.QueryRow(queryReminder, argsReminder...).Scan(&summary.TotalReminders, &summary.Pending, &summary.Processing, &summary.Sent, &summary.Partial, &summary.Failed); err != nil {
		return summary, err
	}

	queryLog := `
		SELECT
			COUNT(*),
			COALESCE(SUM(status = 'sent'), 0),
			COALESCE(SUM(status = 'failed'), 0),
			COALESCE(SUM(channel = 'whatsapp' AND status = 'sent'), 0),
			COALESCE(SUM(channel = 'whatsapp' AND status = 'failed'), 0),
			COALESCE(SUM(channel = 'telegram' AND status = 'sent'), 0),
			COALESCE(SUM(channel = 'telegram' AND status = 'failed'), 0),
			COALESCE(AVG(NULLIF(duration_ms, 0)), 0),
			MAX(sent_at)
		FROM notification_delivery_logs ` + logWhere
	var lastDelivery sql.NullTime
	if err := r.db.QueryRow(queryLog, argsLog...).Scan(
		&summary.DeliveryLogs,
		&summary.MessagesSent,
		&summary.MessagesFailed,
		&summary.WhatsappSent,
		&summary.WhatsappFailed,
		&summary.TelegramSent,
		&summary.TelegramFailed,
		&summary.AvgDurationMS,
		&lastDelivery,
	); err != nil {
		return summary, err
	}
	if lastDelivery.Valid {
		summary.LastDeliveryAt = &lastDelivery.Time
	}
	processed := summary.MessagesSent + summary.MessagesFailed
	if processed > 0 {
		summary.SuccessRate = (float64(summary.MessagesSent) / float64(processed)) * 100
	}
	return summary, nil
}

func (r *ReminderRepository) GetDeliveryLogs(level string, instansiID int64, limit int, offset int, status string, channel string, search string) ([]model.NotificationDeliveryLog, error) {
	if limit <= 0 {
		limit = 25
	}
	if limit > 200 {
		limit = 200
	}
	query := `
		SELECT
			l.id, l.reminder_id, l.instansi_id, l.channel, l.target, l.status,
			IFNULL(l.response_code, ''), IFNULL(l.response_body, ''), IFNULL(l.error_message, ''),
			l.attempt, IFNULL(l.duration_ms, 0), l.sent_at, l.created_at, l.updated_at,
			r.id_contact, r.pesan_reminder, r.waktu_kirim_reminder, r.status_reminder,
			IFNULL(r.phone, ''), IFNULL(r.chat_id, ''), IFNULL(r.name, '')
		FROM notification_delivery_logs l
		LEFT JOIN reminder r ON r.id_reminder = l.reminder_id
		WHERE 1=1
	`
	args := []interface{}{}
	if !isSuperAdmin(level) {
		query += ` AND l.instansi_id = ?`
		args = append(args, instansiID)
	}
	if strings.TrimSpace(status) != "" {
		query += ` AND l.status = ?`
		args = append(args, status)
	}
	if strings.TrimSpace(channel) != "" {
		query += ` AND l.channel = ?`
		args = append(args, channel)
	}
	if strings.TrimSpace(search) != "" {
		like := "%" + search + "%"
		query += ` AND (l.target LIKE ? OR l.response_body LIKE ? OR l.error_message LIKE ? OR r.name LIKE ? OR r.phone LIKE ? OR r.pesan_reminder LIKE ?)`
		args = append(args, like, like, like, like, like, like)
	}
	query += ` ORDER BY l.created_at DESC, l.id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.NotificationDeliveryLog
	for rows.Next() {
		var logItem model.NotificationDeliveryLog
		var sentAt, updatedAt sql.NullTime
		var rm model.Reminder
		if err := rows.Scan(
			&logItem.ID,
			&logItem.ReminderID,
			&logItem.InstansiID,
			&logItem.Channel,
			&logItem.Target,
			&logItem.Status,
			&logItem.ResponseCode,
			&logItem.ResponseBody,
			&logItem.ErrorMessage,
			&logItem.Attempt,
			&logItem.DurationMS,
			&sentAt,
			&logItem.CreatedAt,
			&updatedAt,
			&rm.IDContact,
			&rm.PesanReminder,
			&rm.WaktuKirimReminder,
			&rm.StatusReminder,
			&rm.Phone,
			&rm.ChatID,
			&rm.Name,
		); err != nil {
			return nil, err
		}
		if sentAt.Valid {
			logItem.SentAt = &sentAt.Time
		}
		if updatedAt.Valid {
			logItem.UpdatedAt = &updatedAt.Time
		}
		rm.IDReminder = logItem.ReminderID
		rm.InstansiID = logItem.InstansiID
		logItem.Reminder = &rm
		list = append(list, logItem)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ReminderRepository) CountDeliveryLogs(level string, instansiID int64, status string, channel string, search string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM notification_delivery_logs l
		LEFT JOIN reminder r ON r.id_reminder = l.reminder_id
		WHERE 1=1
	`
	args := []interface{}{}
	if !isSuperAdmin(level) {
		query += ` AND l.instansi_id = ?`
		args = append(args, instansiID)
	}
	if strings.TrimSpace(status) != "" {
		query += ` AND l.status = ?`
		args = append(args, status)
	}
	if strings.TrimSpace(channel) != "" {
		query += ` AND l.channel = ?`
		args = append(args, channel)
	}
	if strings.TrimSpace(search) != "" {
		like := "%" + search + "%"
		query += ` AND (l.target LIKE ? OR l.response_body LIKE ? OR l.error_message LIKE ? OR r.name LIKE ? OR r.phone LIKE ? OR r.pesan_reminder LIKE ?)`
		args = append(args, like, like, like, like, like, like)
	}
	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	return total, err
}

func (r *ReminderRepository) Retry(id int, level string, instansiID int64) error {
	query := `
		UPDATE reminder
		SET status_reminder = 'pending', updated_at = NOW()
		WHERE id_reminder = ? AND status_reminder IN ('failed','partial')
	`
	args := []interface{}{id}
	if !isSuperAdmin(level) {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}
	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("reminder tidak ditemukan, bukan milik instansi login, atau status tidak bisa retry")
	}
	return nil
}

func (r *ReminderRepository) Cancel(id int, level string, instansiID int64) error {
	query := `
		UPDATE reminder
		SET status_reminder = 'cancelled', updated_at = NOW()
		WHERE id_reminder = ? AND status_reminder IN ('pending','processing')
	`
	args := []interface{}{id}
	if !isSuperAdmin(level) {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}
	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("reminder tidak ditemukan, bukan milik instansi login, atau status tidak bisa dibatalkan")
	}
	return nil
}

func (r *ReminderRepository) RecoverStaleProcessing(timeout time.Duration) (int64, error) {
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	res, err := r.db.Exec(`
		UPDATE reminder
		SET status_reminder = 'pending', updated_at = NOW()
		WHERE status_reminder = 'processing'
		AND updated_at IS NOT NULL
		AND updated_at < DATE_SUB(NOW(), INTERVAL ? SECOND)
	`, int(timeout.Seconds()))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *ReminderRepository) ExpireOldPending(expireAfter time.Duration) (int64, error) {
	if expireAfter <= 0 {
		return 0, nil
	}
	res, err := r.db.Exec(`
		UPDATE reminder
		SET status_reminder = 'failed', updated_at = NOW()
		WHERE status_reminder IN ('pending','processing')
		AND waktu_kirim_reminder < DATE_SUB(NOW(), INTERVAL ? SECOND)
	`, int(expireAfter.Seconds()))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *ReminderRepository) NextDeliveryAttempt(reminderID int, channel string) int {
	var maxAttempt int
	_ = r.db.QueryRow(`
		SELECT COALESCE(MAX(attempt), 0)
		FROM notification_delivery_logs
		WHERE reminder_id = ? AND channel = ?
	`, reminderID, channel).Scan(&maxAttempt)
	return maxAttempt + 1
}
