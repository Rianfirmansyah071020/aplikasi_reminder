package repository

import (
	"database/sql"
	"fmt"
	"manajemen_message/model"
	"strings"
)

type PetugasRepository struct{ db *sql.DB }

func NewPetugasRepository(db *sql.DB) *PetugasRepository { return &PetugasRepository{db: db} }

func (r *PetugasRepository) Create(p model.Petugas) error {
	_, err := r.db.Exec(`
		INSERT INTO petugas (instansi_id, nama_petugas, nik_petugas, telepon_petugas, status_petugas, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
	`, p.InstansiID, p.NamaPetugas, p.NikPetugas, p.TeleponPetugas, p.StatusPetugas)
	return err
}

func (r *PetugasRepository) GetAll(level string, instansiID int64, limit int, offset int, search string) ([]model.Petugas, error) {
	query := `
		SELECT p.id, p.instansi_id, p.nama_petugas, p.nik_petugas, p.telepon_petugas,
			p.is_have_account, p.status_petugas, i.nama_instansi, p.created_at, p.updated_at
		FROM petugas p
		LEFT JOIN instansi i ON p.instansi_id = i.id
		WHERE (? = '' OR LOWER(p.nama_petugas) LIKE ? OR LOWER(p.nik_petugas) LIKE ? OR LOWER(p.telepon_petugas) LIKE ?)
	`
	keyword := "%" + strings.ToLower(search) + "%"
	args := []interface{}{search, keyword, keyword, keyword}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND p.instansi_id = ?`
		args = append(args, instansiID)
	}
	query += ` ORDER BY p.id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []model.Petugas
	for rows.Next() {
		var p model.Petugas
		var isHaveAccount int
		if err := rows.Scan(&p.ID, &p.InstansiID, &p.NamaPetugas, &p.NikPetugas, &p.TeleponPetugas, &isHaveAccount, &p.StatusPetugas, &p.NamaInstansi, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.IsHaveAccount = isHaveAccount == 1
		result = append(result, p)
	}
	return result, rows.Err()
}

func (r *PetugasRepository) GetByID(id int64, level string, instansiID int64) (model.Petugas, bool, error) {
	query := `
		SELECT p.id, p.instansi_id, p.nama_petugas, p.nik_petugas, p.telepon_petugas,
			p.is_have_account, p.status_petugas, i.nama_instansi, p.created_at, p.updated_at
		FROM petugas p
		LEFT JOIN instansi i ON p.instansi_id = i.id
		WHERE p.id = ?
	`
	args := []interface{}{id}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND p.instansi_id = ?`
		args = append(args, instansiID)
	}
	var p model.Petugas
	var isHaveAccount int
	err := r.db.QueryRow(query, args...).Scan(&p.ID, &p.InstansiID, &p.NamaPetugas, &p.NikPetugas, &p.TeleponPetugas, &isHaveAccount, &p.StatusPetugas, &p.NamaInstansi, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Petugas{}, false, nil
		}
		return model.Petugas{}, false, err
	}
	p.IsHaveAccount = isHaveAccount == 1
	return p, true, nil
}

func (r *PetugasRepository) Update(id int64, p model.Petugas, level string, instansiID int64) error {
	var sets []string
	var args []interface{}
	if p.InstansiID != 0 && strings.EqualFold(level, "super_admin") {
		sets = append(sets, "instansi_id = ?")
		args = append(args, p.InstansiID)
	}
	if p.NamaPetugas != "" {
		sets = append(sets, "nama_petugas = ?")
		args = append(args, p.NamaPetugas)
	}
	if p.NikPetugas != "" {
		sets = append(sets, "nik_petugas = ?")
		args = append(args, p.NikPetugas)
	}
	if p.TeleponPetugas != "" {
		sets = append(sets, "telepon_petugas = ?")
		args = append(args, p.TeleponPetugas)
	}
	if p.StatusPetugas == 0 || p.StatusPetugas == 1 {
		sets = append(sets, "status_petugas = ?")
		args = append(args, p.StatusPetugas)
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at = NOW()")
	query := fmt.Sprintf(`UPDATE petugas SET %s WHERE id = ?`, strings.Join(sets, ", "))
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
		return fmt.Errorf("petugas tidak ditemukan atau bukan milik instansi login")
	}
	return nil
}

func (r *PetugasRepository) Delete(id int64, level string, instansiID int64) error {
	query := `UPDATE petugas SET status_petugas = 0, updated_at = NOW() WHERE id = ?`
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
		return fmt.Errorf("petugas tidak ditemukan atau bukan milik instansi login")
	}
	return nil
}

func (r *PetugasRepository) CountAll(level string, instansiID int64, search string) (int, error) {
	query := `SELECT COUNT(*) FROM petugas p WHERE (? = '' OR LOWER(p.nama_petugas) LIKE ? OR LOWER(p.nik_petugas) LIKE ? OR LOWER(p.telepon_petugas) LIKE ?)`
	keyword := "%" + strings.ToLower(search) + "%"
	args := []interface{}{search, keyword, keyword, keyword}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND p.instansi_id = ?`
		args = append(args, instansiID)
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func (r *PetugasRepository) IsNikExists(nik string, instansiID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM petugas WHERE nik_petugas = ? AND instansi_id = ?`, nik, instansiID).Scan(&count)
	return count > 0, err
}

func (r *PetugasRepository) IsNikExistsExceptID(nik string, id int64, instansiID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM petugas WHERE nik_petugas = ? AND id != ? AND instansi_id = ?`, nik, id, instansiID).Scan(&count)
	return count > 0, err
}

func (r *PetugasRepository) CountAllNoCondition(level string, instansiID int64) (int, error) {
	query := `SELECT COUNT(*) FROM petugas WHERE 1=1`
	args := []interface{}{}
	if !strings.EqualFold(level, "super_admin") {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}
