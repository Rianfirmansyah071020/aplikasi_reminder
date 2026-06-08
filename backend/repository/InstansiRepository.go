package repository

import (
	"database/sql"
	"fmt"
	"manajemen_message/model"
	"manajemen_message/utils"
	"strings"
)

type InstansiRepository struct{ db *sql.DB }

func NewInstansiRepository(db *sql.DB) *InstansiRepository { return &InstansiRepository{db: db} }

func (r *InstansiRepository) Create(data model.Instansi) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO instansi (nama_instansi, token_instansi, token_telegram_bot, alamat_instansi, telepon_instansi, status, created_at) VALUES (?, ?, ?, ?, ?, ?, NOW())`, data.NamaInstansi, data.TokenInstansi, utils.NormalizeTelegramBotToken(data.TokenTelegramBot), data.AlamatInstansi, data.TeleponInstansi, data.Status)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	// Instansi baru otomatis mendapat paket free agar modul contact/petugas/reminder langsung memiliki quota dasar.
	_, _ = tx.Exec(`
		INSERT INTO instansi_subscriptions (instansi_id, plan_id, status, start_at, notes, created_at)
		SELECT ?, p.id, 'active', NOW(), 'Auto assigned on instansi creation', NOW()
		FROM subscription_plans p
		WHERE p.code = 'free'
		LIMIT 1
	`, id)

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *InstansiRepository) GetAll(level string, instansiID int64, limit int, offset int, search string, activeOnly bool) ([]model.Instansi, error) {
	query := `
		SELECT id, nama_instansi, token_instansi, COALESCE(token_telegram_bot, '') AS token_telegram_bot, alamat_instansi, telepon_instansi, status, created_at, updated_at
		FROM instansi
		WHERE (? = '' OR nama_instansi LIKE ? OR token_instansi LIKE ? OR token_telegram_bot LIKE ? OR telepon_instansi LIKE ?)
	`
	searchParam := "%" + search + "%"
	args := []interface{}{search, searchParam, searchParam, searchParam, searchParam}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND id = ?`
		args = append(args, instansiID)
	}
	if activeOnly {
		query += ` AND status = 1`
	}
	query += ` ORDER BY id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Instansi
	for rows.Next() {
		var item model.Instansi
		if err := rows.Scan(&item.ID, &item.NamaInstansi, &item.TokenInstansi, &item.TokenTelegramBot, &item.AlamatInstansi, &item.TeleponInstansi, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.TokenTelegramBot = utils.MaskTelegramBotToken(item.TokenTelegramBot)
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *InstansiRepository) GetByID(id int64) (model.Instansi, bool, error) {
	return r.GetByIDScoped(id, "super_admin", 0)
}

func (r *InstansiRepository) GetByIDScoped(id int64, level string, instansiID int64) (model.Instansi, bool, error) {
	query := `SELECT id, nama_instansi, token_instansi, COALESCE(token_telegram_bot, '') AS token_telegram_bot, alamat_instansi, telepon_instansi, status, created_at, updated_at FROM instansi WHERE id = ?`
	args := []interface{}{id}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND id = ?`
		args = append(args, instansiID)
	}
	var item model.Instansi
	err := r.db.QueryRow(query, args...).Scan(&item.ID, &item.NamaInstansi, &item.TokenInstansi, &item.TokenTelegramBot, &item.AlamatInstansi, &item.TeleponInstansi, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Instansi{}, false, nil
		}
		return model.Instansi{}, false, err
	}
	item.TokenTelegramBot = utils.MaskTelegramBotToken(item.TokenTelegramBot)
	return item, true, nil
}

func (r *InstansiRepository) Update(id int64, data model.Instansi) error {
	var sets []string
	var args []interface{}
	if data.NamaInstansi != "" {
		sets = append(sets, "nama_instansi = ?")
		args = append(args, data.NamaInstansi)
	}
	if data.TokenInstansi != "" {
		sets = append(sets, "token_instansi = ?")
		args = append(args, data.TokenInstansi)
	}
	if data.TokenTelegramBot != "" {
		sets = append(sets, "token_telegram_bot = ?")
		args = append(args, utils.NormalizeTelegramBotToken(data.TokenTelegramBot))
	}
	if data.AlamatInstansi != nil {
		sets = append(sets, "alamat_instansi = ?")
		args = append(args, *data.AlamatInstansi)
	}
	if data.TeleponInstansi != nil {
		sets = append(sets, "telepon_instansi = ?")
		args = append(args, *data.TeleponInstansi)
	}
	if data.Status == 0 || data.Status == 1 {
		sets = append(sets, "status = ?")
		args = append(args, data.Status)
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at = NOW()")
	query := fmt.Sprintf(`UPDATE instansi SET %s WHERE id = ?`, strings.Join(sets, ", "))
	args = append(args, id)
	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("instansi tidak ditemukan")
	}
	return nil
}

func (r *InstansiRepository) Delete(id int64) error {
	res, err := r.db.Exec(`UPDATE instansi SET status = 0, updated_at = NOW() WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("instansi tidak ditemukan")
	}
	return nil
}

func (r *InstansiRepository) IsTokenExists(token string) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM instansi WHERE token_instansi = ?`, token).Scan(&count)
	return count > 0, err
}

func (r *InstansiRepository) IsTokenExistsExceptID(token string, id int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM instansi WHERE token_instansi = ? AND id != ?`, token, id).Scan(&count)
	return count > 0, err
}

func (r *InstansiRepository) CountAll(level string, instansiID int64, search string, activeOnly bool) (int, error) {
	query := `SELECT COUNT(*) FROM instansi WHERE (? = '' OR nama_instansi LIKE ? OR token_instansi LIKE ? OR token_telegram_bot LIKE ? OR telepon_instansi LIKE ?)`
	searchParam := "%" + search + "%"
	args := []interface{}{search, searchParam, searchParam, searchParam, searchParam}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND id = ?`
		args = append(args, instansiID)
	}
	if activeOnly {
		query += ` AND status = 1`
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func (r *InstansiRepository) GetTelegramTokenByIDScoped(id int64, level string, instansiID int64) (string, bool, error) {
	query := `SELECT COALESCE(token_telegram_bot, '') FROM instansi WHERE id = ?`
	args := []interface{}{id}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND id = ?`
		args = append(args, instansiID)
	}
	var token string
	err := r.db.QueryRow(query, args...).Scan(&token)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", false, nil
		}
		return "", false, err
	}
	return utils.NormalizeTelegramBotToken(token), true, nil
}

func (r *InstansiRepository) CountAllNoCondition(level string, instansiID int64) (int, error) {
	query := `SELECT COUNT(*) FROM instansi WHERE 1=1`
	args := []interface{}{}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND id = ?`
		args = append(args, instansiID)
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}
