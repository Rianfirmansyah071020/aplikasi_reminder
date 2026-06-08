package repository

import (
	"database/sql"
	"fmt"
	"manajemen_message/model"
	"strings"
)

type ContactRepository struct {
	db *sql.DB
}

func NewContactRepository(db *sql.DB) *ContactRepository {
	return &ContactRepository{db: db}
}

func (r *ContactRepository) Create(data model.Contact) error {
	chatID := "0"
	if data.ChatID != nil && strings.TrimSpace(*data.ChatID) != "" {
		chatID = strings.TrimSpace(*data.ChatID)
	}
	_, err := r.db.Exec(`
		INSERT INTO contacts (instansi_id, name, identifier, phone, chat_id, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW())
	`, data.InstansiID, data.Name, data.Identifier, data.Phone, chatID, data.Status)
	return err
}

func (r *ContactRepository) GetAll(level string, instansiID int64, limit int, offset int, search string, statusFilter string, sortBy string, sortDir string) ([]model.Contact, error) {
	query := `
		SELECT c.id, c.instansi_id, COALESCE(i.nama_instansi, '') AS nama_instansi,
		       c.name, c.identifier, c.phone, c.chat_id, c.status, c.created_at, c.updated_at
		FROM contacts c
		LEFT JOIN instansi i ON i.id = c.instansi_id
		WHERE (? = '' OR c.name LIKE ? OR c.identifier LIKE ? OR c.phone LIKE ? OR COALESCE(c.chat_id, '') LIKE ? OR COALESCE(i.nama_instansi, '') LIKE ?)
	`
	search = strings.TrimSpace(search)
	searchParam := "%" + search + "%"
	args := []interface{}{search, searchParam, searchParam, searchParam, searchParam, searchParam}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND c.instansi_id = ?`
		args = append(args, instansiID)
	}
	if statusFilter == "0" || statusFilter == "1" {
		query += ` AND c.status = ?`
		args = append(args, statusFilter)
	}

	sortColumn := contactSortColumn(sortBy)
	sortDirection := "DESC"
	if strings.EqualFold(sortDir, "asc") {
		sortDirection = "ASC"
	}
	query += fmt.Sprintf(` ORDER BY %s %s, c.id DESC LIMIT ? OFFSET ?`, sortColumn, sortDirection)
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Contact
	for rows.Next() {
		var item model.Contact
		if err := rows.Scan(&item.ID, &item.InstansiID, &item.NamaInstansi, &item.Name, &item.Identifier, &item.Phone, &item.ChatID, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.InstansiLabel = item.NamaInstansi
		if item.InstansiLabel == "" {
			item.InstansiLabel = fmt.Sprintf("Instansi #%d", item.InstansiID)
		}
		list = append(list, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ContactRepository) GetByID(id int64, level string, instansiID int64) (model.Contact, bool, error) {
	query := `
		SELECT c.id, c.instansi_id, COALESCE(i.nama_instansi, '') AS nama_instansi,
		       c.name, c.identifier, c.phone, c.chat_id, c.status, c.created_at, c.updated_at
		FROM contacts c
		LEFT JOIN instansi i ON i.id = c.instansi_id
		WHERE c.id = ?
	`
	args := []interface{}{id}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND c.instansi_id = ?`
		args = append(args, instansiID)
	}

	var item model.Contact
	err := r.db.QueryRow(query, args...).Scan(&item.ID, &item.InstansiID, &item.NamaInstansi, &item.Name, &item.Identifier, &item.Phone, &item.ChatID, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Contact{}, false, nil
		}
		return model.Contact{}, false, err
	}
	item.InstansiLabel = item.NamaInstansi
	if item.InstansiLabel == "" {
		item.InstansiLabel = fmt.Sprintf("Instansi #%d", item.InstansiID)
	}
	return item, true, nil
}

func (r *ContactRepository) Update(id int64, data model.Contact, level string, instansiID int64) error {
	var sets []string
	var args []interface{}
	if data.InstansiID != 0 && strings.EqualFold(level, "super_admin") {
		sets = append(sets, "instansi_id = ?")
		args = append(args, data.InstansiID)
	}
	if data.Name != "" {
		sets = append(sets, "name = ?")
		args = append(args, data.Name)
	}
	if data.Identifier != "" {
		sets = append(sets, "identifier = ?")
		args = append(args, data.Identifier)
	}
	if data.Phone != "" {
		sets = append(sets, "phone = ?")
		args = append(args, data.Phone)
	}
	if data.ChatID != nil {
		sets = append(sets, "chat_id = ?")
		args = append(args, *data.ChatID)
	}
	if data.Status == 0 || data.Status == 1 {
		sets = append(sets, "status = ?")
		args = append(args, data.Status)
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at = NOW()")

	query := fmt.Sprintf(`UPDATE contacts SET %s WHERE id = ?`, strings.Join(sets, ", "))
	args = append(args, id)
	if !strings.EqualFold(level, "super_admin") {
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
		return fmt.Errorf("contact tidak ditemukan atau bukan milik instansi login")
	}
	return nil
}

func (r *ContactRepository) Delete(id int64, level string, instansiID int64) error {
	query := `UPDATE contacts SET status = 0, updated_at = NOW() WHERE id = ?`
	args := []interface{}{id}
	if !strings.EqualFold(level, "super_admin") {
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
		return fmt.Errorf("contact tidak ditemukan atau bukan milik instansi login")
	}
	return nil
}

func (r *ContactRepository) IsIdentifierExists(identifier string, instansiID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM contacts WHERE identifier = ? AND instansi_id = ?`, identifier, instansiID).Scan(&count)
	return count > 0, err
}

func (r *ContactRepository) IsIdentifierExistsExceptID(identifier string, id int64, instansiID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM contacts WHERE identifier = ? AND id != ? AND instansi_id = ?`, identifier, id, instansiID).Scan(&count)
	return count > 0, err
}

func (r *ContactRepository) IsInstansiActive(instansiID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM instansi WHERE id = ? AND status = 1`, instansiID).Scan(&count)
	return count > 0, err
}

func (r *ContactRepository) CountAll(level string, instansiID int64, search string, statusFilter string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM contacts c
		LEFT JOIN instansi i ON i.id = c.instansi_id
		WHERE (? = '' OR c.name LIKE ? OR c.identifier LIKE ? OR c.phone LIKE ? OR COALESCE(c.chat_id, '') LIKE ? OR COALESCE(i.nama_instansi, '') LIKE ?)
	`
	search = strings.TrimSpace(search)
	searchParam := "%" + search + "%"
	args := []interface{}{search, searchParam, searchParam, searchParam, searchParam, searchParam}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND c.instansi_id = ?`
		args = append(args, instansiID)
	}
	if statusFilter == "0" || statusFilter == "1" {
		query += ` AND c.status = ?`
		args = append(args, statusFilter)
	}
	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	return total, err
}

func contactSortColumn(sortBy string) string {
	switch strings.ToLower(strings.TrimSpace(sortBy)) {
	case "name":
		return "c.name"
	case "identifier":
		return "c.identifier"
	case "phone":
		return "c.phone"
	case "chat_id":
		return "c.chat_id"
	case "status":
		return "c.status"
	case "created_at":
		return "c.created_at"
	case "updated_at":
		return "c.updated_at"
	case "instansi", "nama_instansi", "instansi_label":
		return "i.nama_instansi"
	default:
		return "c.id"
	}
}

func (r *ContactRepository) CountAllNoCondition(level string, instansiID int64) (int, error) {
	query := `SELECT COUNT(*) FROM contacts WHERE 1=1`
	args := []interface{}{}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

type ContactDeliveryTarget struct {
	ContactID        int64  `json:"contact_id"`
	InstansiID       int64  `json:"instansi_id"`
	Name             string `json:"name"`
	Identifier       string `json:"identifier"`
	Phone            string `json:"phone"`
	ChatID           string `json:"chat_id"`
	TokenInstansi    string `json:"-"`
	TokenTelegramBot string `json:"-"`
	NamaInstansi     string `json:"nama_instansi"`
}

func (r *ContactRepository) GetDeliveryTargetByID(id int64, level string, instansiID int64) (ContactDeliveryTarget, bool, error) {
	query := `
		SELECT c.id, c.instansi_id, c.name, c.identifier, c.phone, COALESCE(c.chat_id, '') AS chat_id,
		       COALESCE(i.token_instansi, '') AS token_instansi,
		       COALESCE(i.token_telegram_bot, '') AS token_telegram_bot,
		       COALESCE(i.nama_instansi, '') AS nama_instansi
		FROM contacts c
		JOIN instansi i ON i.id = c.instansi_id
		WHERE c.id = ? AND c.status = 1 AND i.status = 1
	`
	args := []interface{}{id}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND c.instansi_id = ?`
		args = append(args, instansiID)
	}

	var target ContactDeliveryTarget
	err := r.db.QueryRow(query, args...).Scan(
		&target.ContactID,
		&target.InstansiID,
		&target.Name,
		&target.Identifier,
		&target.Phone,
		&target.ChatID,
		&target.TokenInstansi,
		&target.TokenTelegramBot,
		&target.NamaInstansi,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return ContactDeliveryTarget{}, false, nil
		}
		return ContactDeliveryTarget{}, false, err
	}
	return target, true, nil
}
