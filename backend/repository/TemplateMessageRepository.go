package repository

import (
	"database/sql"
	"manajemen_message/model"
	"strings"
)

type TemplateMessageRepository struct {
	db *sql.DB
}

func NewTemplateMessageRepository(
	db *sql.DB,
) *TemplateMessageRepository {

	return &TemplateMessageRepository{
		db: db,
	}
}

// ========================
// CREATE
// ========================

func (r *TemplateMessageRepository) Create(
	t model.TemplateMessage,
) error {

	query := `
		INSERT INTO template_messages (
			instansi_id,
			id_jenis_template,
			message,
			status,
			created_at,
			updated_at
		)
		VALUES (?, ?, ?, ?, NOW(), NOW())
	`

	_, err := r.db.Exec(
		query,
		t.InstansiID,
		t.IDJenisTemplate,
		t.Message,
		t.Status,
	)

	return err
}

// ========================
// GET ALL
// ========================

func (r *TemplateMessageRepository) GetAll(
	level string,
	instansiID int64,
	limit int,
	offset int,
	search string,
) ([]model.TemplateMessage, error) {

	query := `
		SELECT
			tm.id,
			tm.instansi_id,
			tm.id_jenis_template,
			jt.nama_template,
			tm.message,
			tm.status,
			tm.created_at,
			tm.updated_at
		FROM template_messages tm
		LEFT JOIN jenis_template jt
			ON jt.id = tm.id_jenis_template
		WHERE 1 = 1
	`

	var args []interface{}

	// ========================
	// FILTER SEARCH
	// ========================
	if search != "" {

		query += `
			AND (
				LOWER(jt.nama_template) LIKE ?
				OR LOWER(tm.message) LIKE ?
			)
		`

		keyword := "%" + strings.ToLower(search) + "%"

		args = append(
			args,
			keyword,
			keyword,
		)
	}

	// ========================
	// FILTER INSTANSI
	// ========================
	if level != "super_admin" {

		query += `
			AND tm.instansi_id = ?
		`

		args = append(args, instansiID)
	}

	query += `
		ORDER BY tm.id DESC
		LIMIT ? OFFSET ?
	`

	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var list []model.TemplateMessage

	for rows.Next() {

		var t model.TemplateMessage

		err := rows.Scan(
			&t.ID,
			&t.InstansiID,
			&t.IDJenisTemplate,
			&t.NamaTemplate,
			&t.Message,
			&t.Status,
			&t.CreatedAt,
			&t.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		list = append(list, t)
	}

	return list, nil
}

// ========================
// GET BY ID
// ========================

func (r *TemplateMessageRepository) GetByID(
	level string,
	instansiID int64,
	id int64,
) (model.TemplateMessage, bool, error) {

	query := `
		SELECT
			tm.id,
			tm.instansi_id,
			tm.id_jenis_template,
			jt.nama_template,
			tm.message,
			tm.status,
			tm.created_at,
			tm.updated_at
		FROM template_messages tm
		LEFT JOIN jenis_template jt
			ON jt.id = tm.id_jenis_template
		WHERE tm.id = ?
	`

	args := []interface{}{id}

	// ========================
	// FILTER INSTANSI
	// ========================
	if level != "super_admin" {

		query += `
			AND tm.instansi_id = ?
		`

		args = append(args, instansiID)
	}

	var t model.TemplateMessage

	err := r.db.QueryRow(query, args...).Scan(
		&t.ID,
		&t.InstansiID,
		&t.IDJenisTemplate,
		&t.NamaTemplate,
		&t.Message,
		&t.Status,
		&t.CreatedAt,
		&t.UpdatedAt,
	)

	if err != nil {

		if err == sql.ErrNoRows {
			return model.TemplateMessage{}, false, nil
		}

		return model.TemplateMessage{}, false, err
	}

	return t, true, nil
}

// ========================
// UPDATE
// ========================

func (r *TemplateMessageRepository) Update(
	level string,
	instansiID int64,
	id int64,
	t model.TemplateMessage,
) error {

	query := `
		UPDATE template_messages
		SET
			id_jenis_template = ?,
			message = ?,
			status = ?,
			updated_at = NOW()
		WHERE id = ?
	`

	args := []interface{}{
		t.IDJenisTemplate,
		t.Message,
		t.Status,
		id,
	}

	// ========================
	// FILTER INSTANSI
	// ========================
	if level != "super_admin" {

		query += `
			AND instansi_id = ?
		`

		args = append(args, instansiID)
	}

	_, err := r.db.Exec(query, args...)

	return err
}

// ========================
// DELETE
// ========================

func (r *TemplateMessageRepository) Delete(
	level string,
	instansiID int64,
	id int64,
) error {

	query := `
		UPDATE template_messages
		SET status = 0, updated_at = NOW()
		WHERE id = ?
	`

	args := []interface{}{id}

	// ========================
	// FILTER INSTANSI
	// ========================
	if level != "super_admin" {

		query += `
			AND instansi_id = ?
		`

		args = append(args, instansiID)
	}

	_, err := r.db.Exec(query, args...)

	return err
}

// ========================
// COUNT
// ========================

func (r *TemplateMessageRepository) CountAll(
	level string,
	instansiID int64,
	search string,
) (int, error) {

	query := `
		SELECT COUNT(*)
		FROM template_messages tm
		LEFT JOIN jenis_template jt
			ON jt.id = tm.id_jenis_template
		WHERE 1 = 1
	`

	var args []interface{}

	// ========================
	// FILTER SEARCH
	// ========================
	if search != "" {

		query += `
			AND (
				LOWER(jt.nama_template) LIKE ?
				OR LOWER(tm.message) LIKE ?
			)
		`

		keyword := "%" + strings.ToLower(search) + "%"

		args = append(
			args,
			keyword,
			keyword,
		)
	}

	// ========================
	// FILTER INSTANSI
	// ========================
	if level != "super_admin" {

		query += `
			AND tm.instansi_id = ?
		`

		args = append(args, instansiID)
	}

	var total int

	err := r.db.QueryRow(
		query,
		args...,
	).Scan(&total)

	if err != nil {
		return 0, err
	}

	return total, nil
}

// ========================
// GET BY JENIS TEMPLATE
// ========================

func (r *TemplateMessageRepository) GetByJenisTemplateID(
	level string,
	instansiID int64,
	idJenis int64,
) (model.TemplateMessage, error) {

	query := `
		SELECT
			tm.id,
			tm.instansi_id,
			tm.id_jenis_template,
			jt.nama_template,
			tm.message,
			tm.status,
			tm.created_at,
			tm.updated_at
		FROM template_messages tm
		LEFT JOIN jenis_template jt
			ON jt.id = tm.id_jenis_template
		WHERE tm.id_jenis_template = ?
		AND tm.status = 1
	`

	args := []interface{}{
		idJenis,
	}

	// ========================
	// FILTER INSTANSI
	// ========================
	if level != "super_admin" {

		query += `
			AND tm.instansi_id = ?
		`

		args = append(args, instansiID)
	}

	query += `
		ORDER BY tm.id ASC
		LIMIT 1
	`

	var t model.TemplateMessage

	err := r.db.QueryRow(query, args...).Scan(
		&t.ID,
		&t.InstansiID,
		&t.IDJenisTemplate,
		&t.NamaTemplate,
		&t.Message,
		&t.Status,
		&t.CreatedAt,
		&t.UpdatedAt,
	)

	if err != nil {
		return model.TemplateMessage{}, err
	}

	return t, nil
}

// ========================
// CHECK EXIST
// ========================

func (r *TemplateMessageRepository) IsJenisTemplateAvailable(level string, instansiID int64, idJenis int64) (bool, error) {
	query := `SELECT COUNT(*) FROM jenis_template WHERE id = ? AND status = 1`
	args := []interface{}{idJenis}
	if level != "super_admin" {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count > 0, err
}

func (r *TemplateMessageRepository) IsExistByJenisTemplateID(
	instansiID int64,
	idJenis int64,
) (bool, error) {

	query := `
		SELECT COUNT(*)
		FROM template_messages
		WHERE instansi_id = ?
		AND id_jenis_template = ?
	`

	var count int

	err := r.db.QueryRow(
		query,
		instansiID,
		idJenis,
	).Scan(&count)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
