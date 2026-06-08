package repository

import (
	"database/sql"
	"fmt"
	"manajemen_message/model"
	"strings"
)

type RBACRepository struct{ db *sql.DB }

func NewRBACRepository(db *sql.DB) *RBACRepository { return &RBACRepository{db: db} }

func normalizeRoleCode(code string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	code = strings.ReplaceAll(code, " ", "_")
	code = strings.ReplaceAll(code, "-", "_")
	return code
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (r *RBACRepository) Roles(limit, offset int, search string) ([]model.Role, error) {
	query := `
		SELECT id, code, name, scope, description, is_system, is_active, created_at, updated_at
		FROM roles
		WHERE (? = '' OR code LIKE ? OR name LIKE ? OR scope LIKE ? OR COALESCE(description, '') LIKE ?)
		ORDER BY is_system DESC, scope, code
		LIMIT ? OFFSET ?
	`
	like := "%" + strings.TrimSpace(search) + "%"
	rows, err := r.db.Query(query, search, like, like, like, like, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Role
	for rows.Next() {
		var item model.Role
		var isSystem, isActive int
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Scope, &item.Description, &isSystem, &isActive, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.IsSystem = isSystem == 1
		item.IsActive = isActive == 1
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *RBACRepository) CountRoles(search string) (int, error) {
	query := `SELECT COUNT(*) FROM roles WHERE (? = '' OR code LIKE ? OR name LIKE ? OR scope LIKE ? OR COALESCE(description, '') LIKE ?)`
	like := "%" + strings.TrimSpace(search) + "%"
	var count int
	err := r.db.QueryRow(query, search, like, like, like, like).Scan(&count)
	return count, err
}

func (r *RBACRepository) RoleByID(id int64) (model.Role, bool, error) {
	var item model.Role
	var isSystem, isActive int
	err := r.db.QueryRow(`
		SELECT id, code, name, scope, description, is_system, is_active, created_at, updated_at
		FROM roles
		WHERE id = ?
	`, id).Scan(&item.ID, &item.Code, &item.Name, &item.Scope, &item.Description, &isSystem, &isActive, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Role{}, false, nil
		}
		return model.Role{}, false, err
	}
	item.IsSystem = isSystem == 1
	item.IsActive = isActive == 1
	return item, true, nil
}

func (r *RBACRepository) CreateRole(role model.Role) (int64, error) {
	if strings.TrimSpace(role.Scope) == "" {
		role.Scope = "tenant"
	}
	code := normalizeRoleCode(role.Code)
	res, err := r.db.Exec(`
		INSERT INTO roles (code, name, scope, description, is_system, is_active, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW())
	`, code, strings.TrimSpace(role.Name), role.Scope, role.Description, boolInt(role.IsSystem), boolInt(role.IsActive))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *RBACRepository) UpdateRole(id int64, role model.Role) error {
	current, ok, err := r.RoleByID(id)
	if err != nil {
		return err
	}
	if !ok {
		return sql.ErrNoRows
	}
	if current.IsSystem && role.Code != "" && normalizeRoleCode(role.Code) != current.Code {
		return fmt.Errorf("role system tidak boleh mengubah kode")
	}

	var sets []string
	var args []interface{}
	if strings.TrimSpace(role.Code) != "" {
		sets = append(sets, "code = ?")
		args = append(args, normalizeRoleCode(role.Code))
	}
	if strings.TrimSpace(role.Name) != "" {
		sets = append(sets, "name = ?")
		args = append(args, strings.TrimSpace(role.Name))
	}
	if strings.TrimSpace(role.Scope) != "" {
		sets = append(sets, "scope = ?")
		args = append(args, role.Scope)
	}
	if role.Description != nil {
		sets = append(sets, "description = ?")
		args = append(args, *role.Description)
	}
	sets = append(sets, "is_active = ?", "updated_at = NOW()")
	args = append(args, boolInt(role.IsActive), id)

	query := fmt.Sprintf("UPDATE roles SET %s WHERE id = ?", strings.Join(sets, ", "))
	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *RBACRepository) DeleteRole(id int64) error {
	current, ok, err := r.RoleByID(id)
	if err != nil {
		return err
	}
	if !ok {
		return sql.ErrNoRows
	}
	if current.IsSystem {
		return fmt.Errorf("role system tidak boleh dihapus")
	}
	res, err := r.db.Exec(`UPDATE roles SET is_active = 0, updated_at = NOW() WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *RBACRepository) Permissions(limit, offset int, search string) ([]model.Permission, error) {
	query := `
		SELECT id, code, name, module, action, description, created_at, updated_at
		FROM permissions
		WHERE (? = '' OR code LIKE ? OR name LIKE ? OR module LIKE ? OR action LIKE ? OR COALESCE(description, '') LIKE ?)
		ORDER BY module, FIELD(action,'list','detail','view','create','update','delete','assign_role','assign_permission','send','export','import','manage'), code
		LIMIT ? OFFSET ?
	`
	like := "%" + strings.TrimSpace(search) + "%"
	rows, err := r.db.Query(query, search, like, like, like, like, like, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Permission
	for rows.Next() {
		var item model.Permission
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Module, &item.Action, &item.Description, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *RBACRepository) CountPermissions(search string) (int, error) {
	query := `SELECT COUNT(*) FROM permissions WHERE (? = '' OR code LIKE ? OR name LIKE ? OR module LIKE ? OR action LIKE ? OR COALESCE(description, '') LIKE ?)`
	like := "%" + strings.TrimSpace(search) + "%"
	var count int
	err := r.db.QueryRow(query, search, like, like, like, like, like).Scan(&count)
	return count, err
}

func (r *RBACRepository) RolePermissions(roleID int64) ([]model.RolePermission, error) {
	rows, err := r.db.Query(`
		SELECT ?, p.id, p.code, p.name, p.module, p.action, p.description,
		       CASE WHEN rp.permission_id IS NULL THEN 0 ELSE 1 END AS is_allowed
		FROM permissions p
		LEFT JOIN role_permissions rp ON rp.permission_id = p.id AND rp.role_id = ?
		ORDER BY p.module, FIELD(p.action,'list','detail','view','create','update','delete','assign_role','assign_permission','send','export','import','manage'), p.code
	`, roleID, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.RolePermission
	for rows.Next() {
		var item model.RolePermission
		var isAllowed int
		if err := rows.Scan(&item.RoleID, &item.PermissionID, &item.Code, &item.Name, &item.Module, &item.Action, &item.Description, &isAllowed); err != nil {
			return nil, err
		}
		item.IsAllowed = isAllowed == 1
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *RBACRepository) ReplaceRolePermissions(roleID int64, permissionIDs []int64) error {
	_, ok, err := r.RoleByID(roleID)
	if err != nil {
		return err
	}
	if !ok {
		return sql.ErrNoRows
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM roles WHERE id = ?`, roleID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return sql.ErrNoRows
	}

	if _, err := tx.Exec(`DELETE FROM role_permissions WHERE role_id = ?`, roleID); err != nil {
		return err
	}
	if len(permissionIDs) == 0 {
		return tx.Commit()
	}

	query := fmt.Sprintf(`
		INSERT IGNORE INTO role_permissions (role_id, permission_id)
		SELECT ?, p.id FROM permissions p
		WHERE p.id IN (%s)
	`, strings.TrimSuffix(strings.Repeat("?,", len(permissionIDs)), ","))

	args := []interface{}{roleID}
	for _, id := range permissionIDs {
		args = append(args, id)
	}
	if _, err := tx.Exec(query, args...); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *RBACRepository) AccountRoles(level string, instansiID int64, search string, limit, offset int) ([]model.AccountRoleSummary, error) {
	query := `
		SELECT a.id, a.username, ` + akunPrimaryRoleSelect + ` AS primary_role, a.instansi_id, a.created_at
		FROM akun a
		WHERE (? = '' OR a.username LIKE ? OR EXISTS (
			SELECT 1 FROM akun_role_assignments ar
			JOIN roles rr ON rr.id = ar.role_id
			WHERE ar.akun_id = a.id AND (rr.code LIKE ? OR rr.name LIKE ?)
		))
	`
	like := "%" + search + "%"
	args := []interface{}{search, like, like, like}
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

	var accounts []model.AccountRoleSummary
	ids := make([]interface{}, 0)
	for rows.Next() {
		var item model.AccountRoleSummary
		if err := rows.Scan(&item.AkunID, &item.Username, &item.Level, &item.InstansiID, &item.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, item)
		ids = append(ids, item.AkunID)
	}
	if err := rows.Err(); err != nil || len(accounts) == 0 {
		return accounts, err
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	roleRows, err := r.db.Query(fmt.Sprintf(`
		SELECT ar.akun_id, r.id, r.code, r.name, r.scope, r.description, r.is_system, r.is_active, r.created_at, r.updated_at
		FROM akun_role_assignments ar
		JOIN roles r ON r.id = ar.role_id
		WHERE ar.akun_id IN (%s)
		ORDER BY r.is_system DESC, r.code
	`, placeholders), ids...)
	if err != nil {
		return nil, err
	}
	defer roleRows.Close()

	index := map[int64]int{}
	for i, account := range accounts {
		index[account.AkunID] = i
	}
	for roleRows.Next() {
		var akunID int64
		var role model.Role
		var isSystem, isActive int
		if err := roleRows.Scan(&akunID, &role.ID, &role.Code, &role.Name, &role.Scope, &role.Description, &isSystem, &isActive, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		role.IsSystem = isSystem == 1
		role.IsActive = isActive == 1
		if pos, ok := index[akunID]; ok {
			accounts[pos].Roles = append(accounts[pos].Roles, role)
		}
	}
	return accounts, roleRows.Err()
}

func (r *RBACRepository) CountAccountRoles(level string, instansiID int64, search string) (int, error) {
	query := `SELECT COUNT(*) FROM akun a WHERE (? = '' OR a.username LIKE ? OR EXISTS (
		SELECT 1 FROM akun_role_assignments ar
		JOIN roles rr ON rr.id = ar.role_id
		WHERE ar.akun_id = a.id AND (rr.code LIKE ? OR rr.name LIKE ?)
	))`
	like := "%" + search + "%"
	args := []interface{}{search, like, like, like}
	if !isSystemAdmin(level) {
		query += ` AND a.instansi_id = ?`
		args = append(args, instansiID)
	}
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func (r *RBACRepository) ReplaceAccountRoles(akunID int64, roleIDs []int64, requesterLevel string, requesterInstansiID int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int
	query := `SELECT COUNT(*) FROM akun WHERE id = ?`
	args := []interface{}{akunID}
	if !isSystemAdmin(requesterLevel) {
		query += ` AND instansi_id = ?`
		args = append(args, requesterInstansiID)
	}
	if err := tx.QueryRow(query, args...).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return sql.ErrNoRows
	}

	if _, err := tx.Exec(`DELETE FROM akun_role_assignments WHERE akun_id = ?`, akunID); err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		if _, err := tx.Exec(`
			INSERT IGNORE INTO akun_role_assignments (akun_id, role_id)
			SELECT ?, id FROM roles WHERE code = 'petugas' AND is_active = 1 LIMIT 1
		`, akunID); err != nil {
			return err
		}
		return tx.Commit()
	}
	roleFilter := "r.is_active = 1"
	if !isSystemAdmin(requesterLevel) {
		roleFilter += " AND r.scope = 'tenant' AND r.is_system = 0"
	}
	insertQuery := fmt.Sprintf(`
		INSERT IGNORE INTO akun_role_assignments (akun_id, role_id)
		SELECT ?, r.id FROM roles r WHERE r.id IN (%s) AND `+roleFilter+`
	`, strings.TrimSuffix(strings.Repeat("?,", len(roleIDs)), ","))
	insertArgs := []interface{}{akunID}
	for _, id := range roleIDs {
		insertArgs = append(insertArgs, id)
	}
	if _, err := tx.Exec(insertQuery, insertArgs...); err != nil {
		return err
	}
	var assigned int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM akun_role_assignments WHERE akun_id = ?`, akunID).Scan(&assigned); err != nil {
		return err
	}
	if assigned == 0 {
		if _, err := tx.Exec(`
			INSERT IGNORE INTO akun_role_assignments (akun_id, role_id)
			SELECT ?, id FROM roles WHERE code = 'petugas' AND is_active = 1 LIMIT 1
		`, akunID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *RBACRepository) UserPermissions(akunID int64) ([]string, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT p.code
		FROM akun_role_assignments ar
		JOIN role_permissions rp ON rp.role_id = ar.role_id
		JOIN permissions p ON p.id = rp.permission_id
		JOIN roles r ON r.id = ar.role_id AND r.is_active = 1
		WHERE ar.akun_id = ?
		AND NOT EXISTS (
			SELECT 1 FROM akun_permission_overrides o
			WHERE o.akun_id = ar.akun_id AND o.permission_id = p.id AND o.effect = 'deny'
		)
		UNION
		SELECT p.code
		FROM akun_permission_overrides o
		JOIN permissions p ON p.id = o.permission_id
		WHERE o.akun_id = ? AND o.effect = 'allow'
		ORDER BY code
	`, akunID, akunID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		list = append(list, code)
	}
	return list, rows.Err()
}
