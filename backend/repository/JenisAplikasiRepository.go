package repository

import (
	"database/sql"
	"fmt"
	"manajemen_message/model"
	"strings"
)

type JenisAplikasiRepository struct {
	db *sql.DB
}

func NewJenisAplikasiRepository(db *sql.DB) *JenisAplikasiRepository {
	return &JenisAplikasiRepository{db: db}
}
func (r *JenisAplikasiRepository) Create(p model.JenisAplikasi) error {

	query := `
		INSERT INTO jenis_aplikasi (nama_aplikasi, status, created_at)
		VALUES (?, ?, NOW())
	`

	_, err := r.db.Exec(query, p.NamaAplikasi, p.Status)
	return err
}

func (r *JenisAplikasiRepository) GetAll(limit int, offset int, search string, activeOnly bool) ([]model.JenisAplikasi, error) {

	query := `
		SELECT id, nama_aplikasi, status, created_at, updated_at
		FROM jenis_aplikasi
		WHERE (? = '' OR nama_aplikasi LIKE ?)`

	searchLike := "%" + search + "%"
	args := []interface{}{search, searchLike}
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

	var list []model.JenisAplikasi

	for rows.Next() {
		var (
			p         model.JenisAplikasi
			createdAt sql.NullTime
			updatedAt sql.NullTime
		)

		err := rows.Scan(
			&p.ID,
			&p.NamaAplikasi,
			&p.Status,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, err
		}

		if createdAt.Valid {
			p.CreatedAt = createdAt.Time
		}

		if updatedAt.Valid {
			p.UpdatedAt = updatedAt.Time
		}

		list = append(list, p)
	}

	return list, nil
}

func (r *JenisAplikasiRepository) GetByID(id int) (model.JenisAplikasi, bool, error) {

	query := `
		SELECT id, nama_aplikasi, status, created_at, updated_at
		FROM jenis_aplikasi WHERE id = ?
	`

	var (
		p         model.JenisAplikasi
		createdAt sql.NullTime
		updatedAt sql.NullTime
	)

	err := r.db.QueryRow(query, id).Scan(
		&p.ID,
		&p.NamaAplikasi,
		&p.Status,
		&createdAt,
		&updatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return model.JenisAplikasi{}, false, nil
		}
		return model.JenisAplikasi{}, false, err
	}

	if createdAt.Valid {
		p.CreatedAt = createdAt.Time
	}

	if updatedAt.Valid {
		p.UpdatedAt = updatedAt.Time
	}

	return p, true, nil
}

func (r *JenisAplikasiRepository) Update(id int, p model.JenisAplikasi) error {
	var sets []string
	var args []interface{}
	if strings.TrimSpace(p.NamaAplikasi) != "" {
		sets = append(sets, "nama_aplikasi = ?")
		args = append(args, p.NamaAplikasi)
	}
	if p.Status == 0 || p.Status == 1 {
		sets = append(sets, "status = ?")
		args = append(args, p.Status)
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at = NOW()")
	query := fmt.Sprintf(`UPDATE jenis_aplikasi SET %s WHERE id = ?`, strings.Join(sets, ", "))
	args = append(args, id)
	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("jenis aplikasi tidak ditemukan")
	}
	return nil
}

func (r *JenisAplikasiRepository) Delete(id int) error {

	query := `UPDATE jenis_aplikasi SET status = 0, updated_at = NOW() WHERE id=?`

	_, err := r.db.Exec(query, id)
	return err
}

func (r *JenisAplikasiRepository) CountAll(search string, activeOnly bool) (int, error) {
	query := `SELECT COUNT(*) FROM jenis_aplikasi WHERE (? = '' OR nama_aplikasi LIKE ?)`
	searchLike := "%" + search + "%"
	args := []interface{}{search, searchLike}
	if activeOnly {
		query += ` AND status = 1`
	}

	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func (r *JenisAplikasiRepository) GetActive() ([]model.JenisAplikasi, error) {

	query := `SELECT id, nama_aplikasi FROM jenis_aplikasi WHERE status = 1`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.JenisAplikasi

	for rows.Next() {
		var j model.JenisAplikasi

		err := rows.Scan(&j.ID, &j.NamaAplikasi)
		if err != nil {
			return nil, err
		}

		list = append(list, j)
	}

	return list, nil
}
