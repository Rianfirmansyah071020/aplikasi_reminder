package repository

import (
	"database/sql"
	"fmt"
	"manajemen_message/model"
	"strings"
)

type AkunRepository struct{ db *sql.DB }

func NewAkunRepository(db *sql.DB) *AkunRepository { return &AkunRepository{db: db} }

func isSystemAdmin(level string) bool { return strings.EqualFold(level, "super_admin") }

const akunPrimaryRoleSelect = `COALESCE((
	SELECT r.code
	FROM akun_role_assignments ar
	JOIN roles r ON r.id = ar.role_id AND r.is_active = 1
	WHERE ar.akun_id = a.id
	ORDER BY CASE r.code WHEN 'super_admin' THEN 1 WHEN 'admin' THEN 2 WHEN 'petugas' THEN 3 ELSE 4 END, r.is_system DESC, r.code
	LIMIT 1
), 'petugas')`

func (r *AkunRepository) hydrateRoles(a *model.Akun) error {
	if a == nil || a.ID == 0 {
		return nil
	}
	rows, err := r.db.Query(`
		SELECT r.id, r.code, r.name, r.scope, r.description, r.is_system, r.is_active, r.created_at, r.updated_at
		FROM akun_role_assignments ar
		JOIN roles r ON r.id = ar.role_id
		WHERE ar.akun_id = ?
		ORDER BY CASE r.code WHEN 'super_admin' THEN 1 WHEN 'admin' THEN 2 WHEN 'petugas' THEN 3 ELSE 4 END, r.code
	`, a.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var role model.Role
		var isSystem, isActive int
		if err := rows.Scan(&role.ID, &role.Code, &role.Name, &role.Scope, &role.Description, &isSystem, &isActive, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return err
		}
		role.IsSystem = isSystem == 1
		role.IsActive = isActive == 1
		a.RoleIDs = append(a.RoleIDs, role.ID)
		a.Roles = append(a.Roles, role)
	}
	return rows.Err()
}

func (r *AkunRepository) assignRolesTx(tx *sql.Tx, akunID int64, roleIDs []int64, requesterLevel string) error {
	if len(roleIDs) == 0 {
		_, err := tx.Exec(`
			INSERT IGNORE INTO akun_role_assignments (akun_id, role_id)
			SELECT ?, id FROM roles WHERE code = 'petugas' AND is_active = 1 LIMIT 1
		`, akunID)
		return err
	}

	roleFilter := "is_active = 1"
	if !isSystemAdmin(requesterLevel) {
		roleFilter += " AND scope = 'tenant' AND is_system = 0 AND code <> 'super_admin'"
	}

	query := fmt.Sprintf(`
		INSERT IGNORE INTO akun_role_assignments (akun_id, role_id)
		SELECT ?, id FROM roles WHERE id IN (%s) AND `+roleFilter+`
	`, strings.TrimSuffix(strings.Repeat("?,", len(roleIDs)), ","))
	args := []interface{}{akunID}
	for _, id := range roleIDs {
		args = append(args, id)
	}
	if _, err := tx.Exec(query, args...); err != nil {
		return err
	}
	var assigned int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM akun_role_assignments WHERE akun_id = ?`, akunID).Scan(&assigned); err != nil {
		return err
	}
	if assigned == 0 {
		_, err := tx.Exec(`
			INSERT IGNORE INTO akun_role_assignments (akun_id, role_id)
			SELECT ?, id FROM roles WHERE code = 'petugas' AND is_active = 1 LIMIT 1
		`, akunID)
		return err
	}
	return nil
}

func (r *AkunRepository) Create(a model.Akun, roleIDs []int64, requesterLevel string) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		INSERT INTO akun (instansi_id, id_petugas, username, password, created_at)
		VALUES (?, ?, ?, ?, NOW())
	`, a.InstansiID, a.IDPetugas, a.Username, a.Password)
	if err != nil {
		return 0, err
	}
	akunID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := r.assignRolesTx(tx, akunID, roleIDs, requesterLevel); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`UPDATE petugas SET is_have_account = 1, updated_at = NOW() WHERE id = ?`, a.IDPetugas); err != nil {
		return 0, err
	}
	return akunID, tx.Commit()
}

func (r *AkunRepository) GetAll(level string, instansiID int64, limit, offset int, search string) ([]model.Akun, error) {
	query := `
		SELECT a.id, a.instansi_id, a.id_petugas, a.username, ` + akunPrimaryRoleSelect + ` AS level, a.created_at, a.updated_at
		FROM akun a
		WHERE (? = '' OR a.username LIKE ? OR EXISTS (
			SELECT 1 FROM akun_role_assignments ar
			JOIN roles rr ON rr.id = ar.role_id
			WHERE ar.akun_id = a.id AND rr.code LIKE ?
		))
	`
	like := "%" + search + "%"
	args := []interface{}{search, like, like}
	if !isSystemAdmin(level) {
		query += ` AND a.instansi_id = ?`
		args = append(args, instansiID)
	}
	query += ` ORDER BY a.id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Akun
	for rows.Next() {
		var item model.Akun
		if err := rows.Scan(&item.ID, &item.InstansiID, &item.IDPetugas, &item.Username, &item.Level, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *AkunRepository) GetByID(id int64, level string, instansiID int64) (model.Akun, bool, error) {
	query := `SELECT a.id, a.instansi_id, a.id_petugas, a.username, ` + akunPrimaryRoleSelect + ` AS level, a.created_at, a.updated_at FROM akun a WHERE a.id = ?`
	args := []interface{}{id}
	if !isSystemAdmin(level) {
		query += ` AND a.instansi_id = ?`
		args = append(args, instansiID)
	}
	var item model.Akun
	err := r.db.QueryRow(query, args...).Scan(&item.ID, &item.InstansiID, &item.IDPetugas, &item.Username, &item.Level, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Akun{}, false, nil
		}
		return model.Akun{}, false, err
	}
	if err := r.hydrateRoles(&item); err != nil {
		return model.Akun{}, false, err
	}
	return item, true, nil
}

func (r *AkunRepository) GetByIDWithPassword(id int64, level string, instansiID int64) (model.Akun, bool, error) {
	query := `SELECT a.id, a.instansi_id, a.id_petugas, a.username, a.password, ` + akunPrimaryRoleSelect + ` AS level, a.created_at, a.updated_at FROM akun a WHERE a.id = ?`
	args := []interface{}{id}
	if !isSystemAdmin(level) {
		query += ` AND a.instansi_id = ?`
		args = append(args, instansiID)
	}
	var item model.Akun
	err := r.db.QueryRow(query, args...).Scan(&item.ID, &item.InstansiID, &item.IDPetugas, &item.Username, &item.Password, &item.Level, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Akun{}, false, nil
		}
		return model.Akun{}, false, err
	}
	if err := r.hydrateRoles(&item); err != nil {
		return model.Akun{}, false, err
	}
	return item, true, nil
}

func (r *AkunRepository) GetByPetugasID(petugasID int64, level string, instansiID int64) (model.Akun, bool, error) {
	query := `SELECT a.id, a.instansi_id, a.id_petugas, a.username, ` + akunPrimaryRoleSelect + ` AS level, a.created_at, a.updated_at FROM akun a WHERE a.id_petugas = ?`
	args := []interface{}{petugasID}
	if !isSystemAdmin(level) {
		query += ` AND a.instansi_id = ?`
		args = append(args, instansiID)
	}
	query += ` LIMIT 1`
	var item model.Akun
	err := r.db.QueryRow(query, args...).Scan(&item.ID, &item.InstansiID, &item.IDPetugas, &item.Username, &item.Level, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Akun{}, false, nil
		}
		return model.Akun{}, false, err
	}
	if err := r.hydrateRoles(&item); err != nil {
		return model.Akun{}, false, err
	}
	return item, true, nil
}

func (r *AkunRepository) Update(id int64, data model.Akun, roleIDs []int64, roleIDsProvided bool, level string, instansiID int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var oldPetugasID int64
	selectQuery := `SELECT id_petugas FROM akun WHERE id = ?`
	selectArgs := []interface{}{id}
	if !isSystemAdmin(level) {
		selectQuery += ` AND instansi_id = ?`
		selectArgs = append(selectArgs, instansiID)
	}
	if err := tx.QueryRow(selectQuery, selectArgs...).Scan(&oldPetugasID); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("akun tidak ditemukan atau bukan milik instansi login")
		}
		return err
	}

	var sets []string
	var args []interface{}
	if data.InstansiID != 0 && isSystemAdmin(level) {
		sets = append(sets, "instansi_id = ?")
		args = append(args, data.InstansiID)
	}
	if data.IDPetugas != 0 {
		sets = append(sets, "id_petugas = ?")
		args = append(args, data.IDPetugas)
	}
	if data.Username != "" {
		sets = append(sets, "username = ?")
		args = append(args, data.Username)
	}
	if data.Password != "" {
		sets = append(sets, "password = ?")
		args = append(args, data.Password)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = NOW()")
		query := fmt.Sprintf(`UPDATE akun SET %s WHERE id = ?`, strings.Join(sets, ", "))
		args = append(args, id)
		if !isSystemAdmin(level) {
			query += ` AND instansi_id = ?`
			args = append(args, instansiID)
		}
		res, err := tx.Exec(query, args...)
		if err != nil {
			return err
		}
		rows, _ := res.RowsAffected()
		if rows == 0 {
			return fmt.Errorf("akun tidak ditemukan atau bukan milik instansi login")
		}
	}
	if roleIDsProvided {
		if !isSystemAdmin(level) {
			var targetHasSystemRole int
			if err := tx.QueryRow(`
				SELECT COUNT(*)
				FROM akun_role_assignments ar
				JOIN roles r ON r.id = ar.role_id
				WHERE ar.akun_id = ? AND (r.scope = 'system' OR r.code = 'super_admin')
			`, id).Scan(&targetHasSystemRole); err != nil {
				return err
			}
			if targetHasSystemRole > 0 {
				return fmt.Errorf("role system hanya boleh diubah super admin")
			}
		}
		if _, err := tx.Exec(`DELETE FROM akun_role_assignments WHERE akun_id = ?`, id); err != nil {
			return err
		}
		if err := r.assignRolesTx(tx, id, roleIDs, level); err != nil {
			return err
		}
	}
	if data.IDPetugas != 0 && data.IDPetugas != oldPetugasID {
		if oldPetugasID > 0 {
			_, _ = tx.Exec(`UPDATE petugas SET is_have_account = 0, updated_at = NOW() WHERE id = ? AND NOT EXISTS (SELECT 1 FROM akun WHERE id_petugas = ?)`, oldPetugasID, oldPetugasID)
		}
		_, _ = tx.Exec(`UPDATE petugas SET is_have_account = 1, updated_at = NOW() WHERE id = ?`, data.IDPetugas)
	}
	return tx.Commit()
}

func (r *AkunRepository) Delete(id int64, level string, instansiID int64) error {
	var petugasID int64
	querySelect := `SELECT id_petugas FROM akun WHERE id = ?`
	selectArgs := []interface{}{id}
	if !isSystemAdmin(level) {
		querySelect += ` AND instansi_id = ?`
		selectArgs = append(selectArgs, instansiID)
	}
	if err := r.db.QueryRow(querySelect, selectArgs...).Scan(&petugasID); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("akun tidak ditemukan atau bukan milik instansi login")
		}
		return err
	}

	query := `DELETE FROM akun WHERE id = ?`
	args := []interface{}{id}
	if !isSystemAdmin(level) {
		query += ` AND instansi_id = ?`
		args = append(args, instansiID)
	}
	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("akun tidak ditemukan atau bukan milik instansi login")
	}
	_, _ = r.db.Exec(`UPDATE petugas SET is_have_account = 0, updated_at = NOW() WHERE id = ? AND NOT EXISTS (SELECT 1 FROM akun WHERE id_petugas = ?)`, petugasID, petugasID)
	return nil
}

func (r *AkunRepository) CountAll(level string, instansiID int64, search string) (int, error) {
	query := `SELECT COUNT(*) FROM akun a WHERE (? = '' OR a.username LIKE ? OR EXISTS (
		SELECT 1 FROM akun_role_assignments ar
		JOIN roles rr ON rr.id = ar.role_id
		WHERE ar.akun_id = a.id AND rr.code LIKE ?
	))`
	like := "%" + search + "%"
	args := []interface{}{search, like, like}
	if !isSystemAdmin(level) {
		query += ` AND a.instansi_id = ?`
		args = append(args, instansiID)
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func (r *AkunRepository) IsUsernameExists(username string) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM akun WHERE username = ?`, username).Scan(&count)
	return count > 0, err
}

func (r *AkunRepository) IsUsernameExistsExceptID(username string, id int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM akun WHERE username = ? AND id != ?`, username, id).Scan(&count)
	return count > 0, err
}

func (r *AkunRepository) IsInstansiExists(id int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM instansi WHERE id = ?`, id).Scan(&count)
	return count > 0, err
}

func (r *AkunRepository) IsPetugasExists(id int64, instansiID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM petugas WHERE id = ? AND instansi_id = ?`, id, instansiID).Scan(&count)
	return count > 0, err
}

func (r *AkunRepository) GetByUsername(username string) (model.Akun, bool, error) {
	query := `
		SELECT a.id, a.instansi_id, a.id_petugas, a.username, a.password, ` + akunPrimaryRoleSelect + ` AS level, a.created_at, a.updated_at
		FROM akun a
		WHERE a.username = ?
		LIMIT 1
	`
	var item model.Akun
	err := r.db.QueryRow(query, username).Scan(&item.ID, &item.InstansiID, &item.IDPetugas, &item.Username, &item.Password, &item.Level, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Akun{}, false, nil
		}
		return model.Akun{}, false, err
	}
	if err := r.hydrateRoles(&item); err != nil {
		return model.Akun{}, false, err
	}
	return item, true, nil
}
