package repository

import (
	"database/sql"
	"fmt"
	"manajemen_message/model"
	"strings"
)

type JenisTemplateRepository struct {
	db *sql.DB
}

func NewJenisTemplateRepository(
	db *sql.DB,
) *JenisTemplateRepository {

	return &JenisTemplateRepository{
		db: db,
	}
}

// CREATE
func (r *JenisTemplateRepository) Create(
	data model.JenisTemplate,
) error {

	query := `
		INSERT INTO jenis_template (
			instansi_id,
			nama_template,
			status,
			created_at
		)
		VALUES (?, ?, ?, NOW())
	`

	_, err := r.db.Exec(
		query,
		data.InstansiID,
		data.NamaTemplate,
		data.Status,
	)

	return err
}

// GET ALL
func (r *JenisTemplateRepository) GetAll(
	level string,
	instansiID int64,
	limit int,
	offset int,
	search string,
	activeOnly bool,
) ([]model.JenisTemplate, error) {

	query := `
		SELECT
			id,
			instansi_id,
			nama_template,
			status,
			created_at,
			updated_at
		FROM jenis_template
		WHERE nama_template LIKE ?
	`

	searchParam := "%" + search + "%"

	args := []interface{}{
		searchParam,
	}

	// =========================
	// FILTER INSTANSI
	// =========================
	if level != "super_admin" {

		query += ` AND instansi_id = ?`

		args = append(args, instansiID)
	}
	if activeOnly {
		query += ` AND status = 1`
	}

	query += `
		ORDER BY id DESC
		LIMIT ? OFFSET ?
	`

	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var list []model.JenisTemplate

	for rows.Next() {

		var item model.JenisTemplate

		err := rows.Scan(
			&item.ID,
			&item.InstansiID,
			&item.NamaTemplate,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		list = append(list, item)
	}

	return list, nil
}

// GET BY ID
func (r *JenisTemplateRepository) GetByID(
	level string,
	instansiID int64,
	id int64,
) (model.JenisTemplate, bool, error) {

	query := `
		SELECT
			id,
			instansi_id,
			nama_template,
			status,
			created_at,
			updated_at
		FROM jenis_template
		WHERE id = ?
	`

	args := []interface{}{id}

	// =========================
	// FILTER INSTANSI
	// =========================
	if level != "super_admin" {

		query += ` AND instansi_id = ?`

		args = append(args, instansiID)
	}

	var item model.JenisTemplate

	err := r.db.QueryRow(query, args...).Scan(
		&item.ID,
		&item.InstansiID,
		&item.NamaTemplate,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)

	if err != nil {

		if err == sql.ErrNoRows {
			return model.JenisTemplate{}, false, nil
		}

		return model.JenisTemplate{}, false, err
	}

	return item, true, nil
}

// UPDATE
func (r *JenisTemplateRepository) Update(
	level string,
	instansiID int64,
	id int64,
	data model.JenisTemplate,
) error {

	var sets []string
	var args []interface{}

	if data.InstansiID != 0 {
		sets = append(sets, "instansi_id = ?")
		args = append(args, data.InstansiID)
	}

	if data.NamaTemplate != "" {
		sets = append(sets, "nama_template = ?")
		args = append(args, data.NamaTemplate)
	}

	if data.Status == 0 || data.Status == 1 {
		sets = append(sets, "status = ?")
		args = append(args, data.Status)
	}

	sets = append(sets, "updated_at = NOW()")

	query := fmt.Sprintf(`
		UPDATE jenis_template
		SET %s
		WHERE id = ?
	`, strings.Join(sets, ", "))

	args = append(args, id)
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("jenis template tidak ditemukan atau bukan milik instansi login")
	}
	return nil
}

// DELETE
func (r *JenisTemplateRepository) Delete(
	level string,
	instansiID int64,
	id int64,
) error {

	query := `
		UPDATE jenis_template
		SET status = 0, updated_at = NOW()
		WHERE id = ?
	`
	args := []interface{}{id}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("jenis template tidak ditemukan atau bukan milik instansi login")
	}
	return nil
}

// COUNT ALL
// COUNT ALL
func (r *JenisTemplateRepository) CountAll(
	level string,
	instansiID int64,
	search string,
	activeOnly bool,
) (int, error) {

	query := `
		SELECT COUNT(*)
		FROM jenis_template
		WHERE nama_template LIKE ?
	`

	searchParam := "%" + search + "%"

	args := []interface{}{
		searchParam,
	}

	// =========================
	// FILTER INSTANSI
	// =========================
	if level != "super_admin" {

		query += ` AND instansi_id = ?`

		args = append(args, instansiID)
	}
	if activeOnly {
		query += ` AND status = 1`
	}

	var count int

	err := r.db.QueryRow(
		query,
		args...,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

// GET ACTIVE
func (r *JenisTemplateRepository) GetActive(
	level string,
	instansiID int64,
) ([]model.JenisTemplate, error) {

	query := `
		SELECT
			id,
			instansi_id,
			nama_template
		FROM jenis_template
		WHERE status = 1
	`

	args := []interface{}{}

	// =========================
	// FILTER INSTANSI
	// =========================
	if level != "super_admin" {

		query += ` AND instansi_id = ?`

		args = append(args, instansiID)
	}

	rows, err := r.db.Query(query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var list []model.JenisTemplate

	for rows.Next() {

		var item model.JenisTemplate

		err := rows.Scan(
			&item.ID,
			&item.InstansiID,
			&item.NamaTemplate,
		)

		if err != nil {
			return nil, err
		}

		list = append(list, item)
	}

	return list, nil
}
