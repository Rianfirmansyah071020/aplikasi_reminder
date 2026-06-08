-- =========================================================
-- MIGRATION: Remove duplicated akun.level access column
-- Reason: akses akun sekarang memakai roles + akun_role_assignments.
-- Safe/idempotent for MySQL/MariaDB.
-- =========================================================

CREATE DATABASE IF NOT EXISTS manajemen_message
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;
USE manajemen_message;

-- Pastikan role system utama tersedia.
CREATE TABLE IF NOT EXISTS roles (
  id BIGINT NOT NULL AUTO_INCREMENT,
  code VARCHAR(50) NOT NULL,
  name VARCHAR(100) NOT NULL,
  scope ENUM('system','tenant') NOT NULL DEFAULT 'tenant',
  description TEXT NULL,
  is_system TINYINT NOT NULL DEFAULT 0,
  is_active TINYINT NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_roles_code (code),
  KEY idx_roles_scope_active (scope, is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

INSERT INTO roles (code, name, scope, description, is_system, is_active, created_at)
VALUES
  ('super_admin', 'Super Admin', 'system', 'Akses penuh seluruh sistem.', 1, 1, NOW()),
  ('admin', 'Admin Instansi', 'tenant', 'Pengelola utama dalam satu instansi.', 1, 1, NOW()),
  ('petugas', 'Petugas', 'tenant', 'Petugas operasional instansi.', 1, 1, NOW())
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  scope = VALUES(scope),
  is_system = VALUES(is_system),
  is_active = 1,
  updated_at = NOW();

CREATE TABLE IF NOT EXISTS akun_role_assignments (
  akun_id BIGINT NOT NULL,
  role_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (akun_id, role_id),
  KEY idx_akun_role_assignments_role (role_id),
  CONSTRAINT fk_akun_role_assignments_akun FOREIGN KEY (akun_id) REFERENCES akun(id) ON DELETE CASCADE,
  CONSTRAINT fk_akun_role_assignments_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

DROP PROCEDURE IF EXISTS sp_remove_akun_level;
DELIMITER //
CREATE PROCEDURE sp_remove_akun_level()
BEGIN
  DECLARE v_has_level INT DEFAULT 0;
  DECLARE v_has_idx INT DEFAULT 0;
  DECLARE v_has_perm INT DEFAULT 0;

  SELECT COUNT(*) INTO v_has_level
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'akun'
    AND COLUMN_NAME = 'level';

  IF v_has_level > 0 THEN
    -- Migrasi data lama dari akun.level ke assignment role sebelum kolom dihapus.
    INSERT IGNORE INTO akun_role_assignments (akun_id, role_id, created_at)
    SELECT a.id, r.id, NOW()
    FROM akun a
    JOIN roles r ON r.code = a.level
    WHERE a.level IS NOT NULL;
  END IF;

  -- Fallback: akun yang belum punya role diberi role petugas.
  INSERT IGNORE INTO akun_role_assignments (akun_id, role_id, created_at)
  SELECT a.id, r.id, NOW()
  FROM akun a
  JOIN roles r ON r.code = 'petugas'
  WHERE NOT EXISTS (
    SELECT 1 FROM akun_role_assignments ar WHERE ar.akun_id = a.id
  );

  -- Hapus permission legacy mapping level agar tidak muncul sebagai fitur ganda.
  SELECT COUNT(*) INTO v_has_perm FROM permissions WHERE code = 'role.map_level';
  IF v_has_perm > 0 THEN
    DELETE rp FROM role_permissions rp
    JOIN permissions p ON p.id = rp.permission_id
    WHERE p.code = 'role.map_level';

    DELETE apo FROM akun_permission_overrides apo
    JOIN permissions p ON p.id = apo.permission_id
    WHERE p.code = 'role.map_level';

    DELETE FROM permissions WHERE code = 'role.map_level';
  END IF;

  -- Table mapping level lama sudah tidak dipakai.
  SET FOREIGN_KEY_CHECKS = 0;
  DROP TABLE IF EXISTS role_level_mappings;
  SET FOREIGN_KEY_CHECKS = 1;

  SELECT COUNT(*) INTO v_has_idx
  FROM INFORMATION_SCHEMA.STATISTICS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'akun'
    AND INDEX_NAME = 'idx_akun_instansi_level';

  IF v_has_idx > 0 THEN
    ALTER TABLE akun DROP INDEX idx_akun_instansi_level;
  END IF;

  IF v_has_level > 0 THEN
    ALTER TABLE akun DROP COLUMN level;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'akun'
      AND INDEX_NAME = 'idx_akun_instansi'
  ) THEN
    ALTER TABLE akun ADD INDEX idx_akun_instansi (instansi_id);
  END IF;
END//
DELIMITER ;

CALL sp_remove_akun_level();
DROP PROCEDURE IF EXISTS sp_remove_akun_level;
