-- =========================================================
-- MIGRATION: Fix latest table structure for Reminder App
-- Target DB: manajemen_message
-- Focus:
-- 1) Remove duplicated akun.level / role_level_mappings access model.
-- 2) Use roles + akun_role_assignments + role_permissions as single RBAC source.
-- 3) Add production monitoring tables/columns/indexes.
-- 4) Strengthen tenant integrity, worker status, audit log, and soft-delete support.
-- Safe/idempotent for MariaDB/MySQL: can be executed more than once.
-- =========================================================

CREATE DATABASE IF NOT EXISTS `manajemen_message`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;
USE `manajemen_message`;

SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS;
SET FOREIGN_KEY_CHECKS=0;

-- =========================================================
-- 1) CORE PRODUCTION TABLES
-- =========================================================

CREATE TABLE IF NOT EXISTS `roles` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `code` varchar(50) NOT NULL,
  `name` varchar(100) NOT NULL,
  `scope` enum('system','tenant') NOT NULL DEFAULT 'tenant',
  `description` text DEFAULT NULL,
  `is_system` tinyint(4) NOT NULL DEFAULT 0,
  `is_active` tinyint(4) NOT NULL DEFAULT 1,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_roles_code` (`code`),
  KEY `idx_roles_scope_active` (`scope`,`is_active`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `permissions` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `code` varchar(100) NOT NULL,
  `name` varchar(150) NOT NULL,
  `module` varchar(80) NOT NULL,
  `action` varchar(50) NOT NULL,
  `description` text DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_permissions_code` (`code`),
  KEY `idx_permissions_module_action` (`module`,`action`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `role_permissions` (
  `role_id` bigint(20) NOT NULL,
  `permission_id` bigint(20) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`role_id`,`permission_id`),
  KEY `idx_role_permissions_permission` (`permission_id`),
  CONSTRAINT `fk_role_permissions_role` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_role_permissions_permission` FOREIGN KEY (`permission_id`) REFERENCES `permissions` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `audit_logs` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) DEFAULT NULL,
  `user_id` bigint(20) DEFAULT NULL,
  `action` varchar(150) NOT NULL,
  `entity` varchar(100) NOT NULL,
  `entity_id` varchar(100) DEFAULT NULL,
  `old_value` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`old_value`)),
  `new_value` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`new_value`)),
  `ip_address` varchar(80) DEFAULT NULL,
  `user_agent` varchar(255) DEFAULT NULL,
  `request_id` varchar(120) DEFAULT NULL,
  `duration_ms` bigint(20) NOT NULL DEFAULT 0,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `idx_audit_logs_instansi_created` (`instansi_id`,`created_at`),
  KEY `idx_audit_logs_user_created` (`user_id`,`created_at`),
  KEY `idx_audit_logs_entity` (`entity`,`entity_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `notification_delivery_logs` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `reminder_id` bigint(20) NOT NULL,
  `instansi_id` bigint(20) NOT NULL,
  `channel` enum('whatsapp','telegram') NOT NULL,
  `target` varchar(100) NOT NULL,
  `status` enum('queued','sent','failed') NOT NULL DEFAULT 'queued',
  `response_code` varchar(50) DEFAULT NULL,
  `response_body` text DEFAULT NULL,
  `error_message` text DEFAULT NULL,
  `attempt` int(11) NOT NULL DEFAULT 1,
  `duration_ms` bigint(20) NOT NULL DEFAULT 0,
  `sent_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `idx_delivery_logs_reminder` (`reminder_id`),
  KEY `idx_delivery_logs_tenant_status` (`instansi_id`,`status`,`created_at`),
  KEY `idx_delivery_logs_channel_status_created` (`channel`,`status`,`created_at`),
  KEY `idx_delivery_logs_instansi_channel_created` (`instansi_id`,`channel`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- =========================================================
-- 2) SEED SYSTEM ROLES + PRODUCTION PERMISSIONS
-- =========================================================

INSERT INTO `roles` (`code`, `name`, `scope`, `description`, `is_system`, `is_active`, `created_at`, `updated_at`)
VALUES
  ('super_admin', 'Super Admin', 'system', 'Akses penuh seluruh sistem, seluruh instansi, konfigurasi, role, dan langganan.', 1, 1, NOW(), NOW()),
  ('admin', 'Admin Instansi', 'tenant', 'Pengelola utama dalam satu instansi.', 1, 1, NOW(), NOW()),
  ('petugas', 'Petugas', 'tenant', 'Petugas yang mengelola contact dan reminder dalam instansinya.', 1, 1, NOW(), NOW()),
  ('operator_reminder', 'Operator Reminder', 'tenant', 'Role tambahan khusus membuat, menjadwalkan, dan memonitor reminder.', 0, 1, NOW(), NOW()),
  ('viewer', 'Viewer / Auditor', 'tenant', 'Role baca saja untuk audit data dan laporan.', 0, 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `scope` = VALUES(`scope`),
  `description` = VALUES(`description`),
  `is_system` = VALUES(`is_system`),
  `is_active` = 1,
  `updated_at` = NOW();

INSERT INTO `permissions` (`code`, `name`, `module`, `action`, `description`, `created_at`, `updated_at`)
VALUES
  ('reminder.monitor', 'Monitoring Pengiriman Reminder', 'reminder', 'monitor', 'Melihat ringkasan dan log delivery reminder per channel.', NOW(), NOW()),
  ('reminder.realtime', 'Realtime Reminder', 'reminder', 'realtime', 'Mengakses event realtime reminder dan delivery log.', NOW(), NOW()),
  ('audit.list', 'Lihat Audit Log', 'audit', 'list', 'Melihat audit log aktivitas sistem.', NOW(), NOW()),
  ('audit.detail', 'Detail Audit Log', 'audit', 'detail', 'Melihat detail audit log.', NOW(), NOW())
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `module` = VALUES(`module`),
  `action` = VALUES(`action`),
  `description` = VALUES(`description`),
  `updated_at` = NOW();

-- Super admin mendapat permission production baru.
INSERT IGNORE INTO `role_permissions` (`role_id`, `permission_id`, `created_at`)
SELECT r.id, p.id, NOW()
FROM `roles` r
JOIN `permissions` p ON p.code IN ('reminder.monitor','reminder.realtime','audit.list','audit.detail')
WHERE r.code = 'super_admin';

-- Role yang sudah punya reminder.list/reminder.manage mendapat monitoring/realtime.
INSERT IGNORE INTO `role_permissions` (`role_id`, `permission_id`, `created_at`)
SELECT DISTINCT rp.role_id, p_new.id, NOW()
FROM `role_permissions` rp
JOIN `permissions` p_old ON p_old.id = rp.permission_id AND p_old.code IN ('reminder.list', 'reminder.manage')
JOIN `permissions` p_new ON p_new.code IN ('reminder.monitor', 'reminder.realtime');

-- =========================================================
-- 3) SAFE STRUCTURE PATCH PROCEDURE
-- =========================================================

DROP PROCEDURE IF EXISTS `sp_fix_latest_table_structure`;
DELIMITER //
CREATE PROCEDURE `sp_fix_latest_table_structure`()
BEGIN
  DECLARE v_exists INT DEFAULT 0;
  DECLARE v_has_level INT DEFAULT 0;
  DECLARE v_has_idx INT DEFAULT 0;

  -- -------------------------------------------------------
  -- Akun: remove duplicated level column and use role assignments.
  -- -------------------------------------------------------
  SELECT COUNT(*) INTO v_exists
  FROM INFORMATION_SCHEMA.TABLES
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'akun';

  IF v_exists > 0 THEN
    SELECT COUNT(*) INTO v_exists
    FROM INFORMATION_SCHEMA.TABLES
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'akun_role_assignments';

    IF v_exists = 0 THEN
      SET @sql = 'CREATE TABLE `akun_role_assignments` (
        `akun_id` bigint(20) NOT NULL,
        `role_id` bigint(20) NOT NULL,
        `created_at` datetime NOT NULL DEFAULT current_timestamp(),
        PRIMARY KEY (`akun_id`,`role_id`),
        KEY `idx_akun_role_assignments_role` (`role_id`),
        CONSTRAINT `fk_akun_role_assignments_akun` FOREIGN KEY (`akun_id`) REFERENCES `akun` (`id`) ON DELETE CASCADE,
        CONSTRAINT `fk_akun_role_assignments_role` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE
      ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci';
      PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
    END IF;

    SELECT COUNT(*) INTO v_exists
    FROM INFORMATION_SCHEMA.TABLES
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'akun_permission_overrides';

    IF v_exists = 0 THEN
      SET @sql = 'CREATE TABLE `akun_permission_overrides` (
        `akun_id` bigint(20) NOT NULL,
        `permission_id` bigint(20) NOT NULL,
        `effect` enum(''allow'',''deny'') NOT NULL,
        `created_at` datetime NOT NULL DEFAULT current_timestamp(),
        PRIMARY KEY (`akun_id`,`permission_id`),
        KEY `fk_akun_permission_overrides_permission` (`permission_id`),
        CONSTRAINT `fk_akun_permission_overrides_akun` FOREIGN KEY (`akun_id`) REFERENCES `akun` (`id`) ON DELETE CASCADE,
        CONSTRAINT `fk_akun_permission_overrides_permission` FOREIGN KEY (`permission_id`) REFERENCES `permissions` (`id`) ON DELETE CASCADE
      ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci';
      PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
    END IF;

    SELECT COUNT(*) INTO v_has_level
    FROM INFORMATION_SCHEMA.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'akun'
      AND COLUMN_NAME = 'level';

    IF v_has_level > 0 THEN
      INSERT IGNORE INTO `akun_role_assignments` (`akun_id`, `role_id`, `created_at`)
      SELECT a.id, r.id, NOW()
      FROM `akun` a
      JOIN `roles` r ON r.code = a.level
      WHERE a.level IS NOT NULL;
    END IF;

    INSERT IGNORE INTO `akun_role_assignments` (`akun_id`, `role_id`, `created_at`)
    SELECT a.id, r.id, NOW()
    FROM `akun` a
    JOIN `roles` r ON r.code = 'petugas'
    WHERE NOT EXISTS (
      SELECT 1 FROM `akun_role_assignments` ar WHERE ar.akun_id = a.id
    );

    SELECT COUNT(*) INTO v_has_idx
    FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'akun'
      AND INDEX_NAME = 'idx_akun_instansi_level';

    IF v_has_idx > 0 THEN
      ALTER TABLE `akun` DROP INDEX `idx_akun_instansi_level`;
    END IF;

    IF v_has_level > 0 THEN
      ALTER TABLE `akun` DROP COLUMN `level`;
    END IF;

    SELECT COUNT(*) INTO v_has_idx
    FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'akun'
      AND INDEX_NAME = 'idx_akun_instansi';

    IF v_has_idx = 0 THEN
      ALTER TABLE `akun` ADD INDEX `idx_akun_instansi` (`instansi_id`);
    END IF;
  END IF;

  -- Remove old level mapping feature.
  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'permissions';
  IF v_exists > 0 THEN
    DELETE rp FROM `role_permissions` rp
    JOIN `permissions` p ON p.id = rp.permission_id
    WHERE p.code = 'role.map_level';

    DELETE apo FROM `akun_permission_overrides` apo
    JOIN `permissions` p ON p.id = apo.permission_id
    WHERE p.code = 'role.map_level';

    DELETE FROM `permissions` WHERE `code` = 'role.map_level';
  END IF;

  DROP TABLE IF EXISTS `role_level_mappings`;

  -- -------------------------------------------------------
  -- Reminder: production statuses, monitoring columns, indexes.
  -- -------------------------------------------------------
  SELECT COUNT(*) INTO v_exists
  FROM INFORMATION_SCHEMA.TABLES
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder';

  IF v_exists > 0 THEN
    SELECT COUNT(*) INTO v_exists
    FROM INFORMATION_SCHEMA.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'reminder'
      AND COLUMN_NAME = 'status_reminder'
      AND COLUMN_TYPE LIKE '%processing%';

    IF v_exists = 0 THEN
      ALTER TABLE `reminder`
        MODIFY COLUMN `status_reminder` enum('pending','processing','send','partial','failed','cancelled') DEFAULT 'pending';
    END IF;

    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder' AND INDEX_NAME = 'idx_reminder_worker_due';
    IF v_has_idx = 0 THEN
      ALTER TABLE `reminder` ADD INDEX `idx_reminder_worker_due` (`status_reminder`,`waktu_kirim_reminder`,`id_reminder`);
    END IF;

    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder' AND INDEX_NAME = 'idx_reminder_tenant_list';
    IF v_has_idx = 0 THEN
      ALTER TABLE `reminder` ADD INDEX `idx_reminder_tenant_list` (`instansi_id`,`status_reminder`,`waktu_kirim_reminder`,`id_reminder`);
    END IF;

    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder' AND INDEX_NAME = 'idx_reminder_contact_schedule';
    IF v_has_idx = 0 THEN
      ALTER TABLE `reminder` ADD INDEX `idx_reminder_contact_schedule` (`instansi_id`,`id_contact`,`waktu_kirim_reminder`);
    END IF;

    UPDATE `reminder`
    SET `status_reminder` = 'pending', `updated_at` = NOW()
    WHERE `status_reminder` = 'processing'
      AND `updated_at` IS NOT NULL
      AND `updated_at` < DATE_SUB(NOW(), INTERVAL 10 MINUTE);

    UPDATE `reminder`
    SET `status_reminder` = 'failed', `updated_at` = NOW()
    WHERE `status_reminder` IN ('pending','processing')
      AND `waktu_kirim_reminder` < DATE_SUB(NOW(), INTERVAL 48 HOUR);
  END IF;

  -- -------------------------------------------------------
  -- Delivery log: add fields required by monitoring worker.
  -- -------------------------------------------------------
  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND COLUMN_NAME = 'error_message';
  IF v_exists = 0 THEN
    ALTER TABLE `notification_delivery_logs` ADD COLUMN `error_message` text DEFAULT NULL AFTER `response_body`;
  END IF;

  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND COLUMN_NAME = 'duration_ms';
  IF v_exists = 0 THEN
    ALTER TABLE `notification_delivery_logs` ADD COLUMN `duration_ms` bigint(20) NOT NULL DEFAULT 0 AFTER `attempt`;
  END IF;

  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND COLUMN_NAME = 'updated_at';
  IF v_exists = 0 THEN
    ALTER TABLE `notification_delivery_logs` ADD COLUMN `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp() AFTER `created_at`;
  END IF;

  SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND INDEX_NAME = 'idx_delivery_logs_channel_status_created';
  IF v_has_idx = 0 THEN
    ALTER TABLE `notification_delivery_logs` ADD INDEX `idx_delivery_logs_channel_status_created` (`channel`,`status`,`created_at`);
  END IF;

  SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND INDEX_NAME = 'idx_delivery_logs_instansi_channel_created';
  IF v_has_idx = 0 THEN
    ALTER TABLE `notification_delivery_logs` ADD INDEX `idx_delivery_logs_instansi_channel_created` (`instansi_id`,`channel`,`created_at`);
  END IF;

  -- -------------------------------------------------------
  -- Tenant/data integrity indexes. Unique indexes are only added if data has no duplicates.
  -- -------------------------------------------------------
  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts';
  IF v_exists > 0 THEN
    UPDATE `contacts`
    SET `chat_id` = '0', `updated_at` = NOW()
    WHERE `chat_id` IS NULL OR TRIM(`chat_id`) = '';

    UPDATE `contacts`
    SET `phone` = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(`phone`, ' ', ''), '-', ''), '+', ''), '(', ''), ')', ''), '.', ''),
        `updated_at` = NOW()
    WHERE `phone` IS NOT NULL;

    UPDATE `contacts` SET `phone` = CONCAT('62', SUBSTRING(`phone`, 2)), `updated_at` = NOW() WHERE `phone` LIKE '08%';
    UPDATE `contacts` SET `phone` = CONCAT('62', `phone`), `updated_at` = NOW() WHERE `phone` LIKE '8%';
    UPDATE `contacts` SET `phone` = CONCAT('62', SUBSTRING(`phone`, 4)), `updated_at` = NOW() WHERE `phone` LIKE '620%';

    UPDATE `contacts`
    SET `status` = 0, `updated_at` = NOW()
    WHERE `status` = 1
      AND (`phone` IS NULL OR `phone` NOT REGEXP '^62[0-9]{8,15}$');

    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND INDEX_NAME = 'idx_contacts_instansi_status_name';
    IF v_has_idx = 0 THEN
      ALTER TABLE `contacts` ADD INDEX `idx_contacts_instansi_status_name` (`instansi_id`,`status`,`name`);
    END IF;

    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND INDEX_NAME = 'idx_contacts_instansi_identifier';
    IF v_has_idx = 0 THEN
      ALTER TABLE `contacts` ADD INDEX `idx_contacts_instansi_identifier` (`instansi_id`,`identifier`);
    END IF;

    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND INDEX_NAME = 'uq_contacts_instansi_identifier';
    IF v_has_idx = 0 AND NOT EXISTS (
      SELECT 1 FROM (SELECT `instansi_id`, `identifier` FROM `contacts` WHERE `identifier` IS NOT NULL AND `identifier` <> '' GROUP BY `instansi_id`, `identifier` HAVING COUNT(*) > 1) d
    ) THEN
      ALTER TABLE `contacts` ADD UNIQUE KEY `uq_contacts_instansi_identifier` (`instansi_id`,`identifier`);
    END IF;
  END IF;

  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'petugas';
  IF v_exists > 0 THEN
    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'petugas' AND INDEX_NAME = 'idx_petugas_instansi_status_name';
    IF v_has_idx = 0 THEN
      ALTER TABLE `petugas` ADD INDEX `idx_petugas_instansi_status_name` (`instansi_id`,`status_petugas`,`nama_petugas`);
    END IF;

    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'petugas' AND INDEX_NAME = 'uq_petugas_instansi_nik';
    IF v_has_idx = 0 AND NOT EXISTS (
      SELECT 1 FROM (SELECT `instansi_id`, `nik_petugas` FROM `petugas` WHERE `nik_petugas` IS NOT NULL AND `nik_petugas` <> '' GROUP BY `instansi_id`, `nik_petugas` HAVING COUNT(*) > 1) d
    ) THEN
      ALTER TABLE `petugas` ADD UNIQUE KEY `uq_petugas_instansi_nik` (`instansi_id`,`nik_petugas`);
    END IF;
  END IF;

  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'instansi';
  IF v_exists > 0 THEN
    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'instansi' AND INDEX_NAME = 'uq_instansi_token';
    IF v_has_idx = 0 AND NOT EXISTS (
      SELECT 1 FROM (SELECT `token_instansi` FROM `instansi` WHERE `token_instansi` IS NOT NULL AND `token_instansi` <> '' GROUP BY `token_instansi` HAVING COUNT(*) > 1) d
    ) THEN
      ALTER TABLE `instansi` ADD UNIQUE KEY `uq_instansi_token` (`token_instansi`);
    END IF;
  END IF;

  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'template_messages';
  IF v_exists > 0 THEN
    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'template_messages' AND INDEX_NAME = 'idx_template_messages_instansi_status';
    IF v_has_idx = 0 THEN
      ALTER TABLE `template_messages` ADD INDEX `idx_template_messages_instansi_status` (`instansi_id`,`status`,`id_jenis_template`);
    END IF;
  END IF;

  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'instansi_subscriptions';
  IF v_exists > 0 THEN
    SELECT COUNT(*) INTO v_has_idx FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'instansi_subscriptions' AND INDEX_NAME = 'idx_instansi_subscriptions_active';
    IF v_has_idx = 0 THEN
      ALTER TABLE `instansi_subscriptions` ADD INDEX `idx_instansi_subscriptions_active` (`instansi_id`,`status`,`end_at`);
    END IF;
  END IF;

  -- Mark future/pending invalid cross-tenant reminders as failed.
  SELECT COUNT(*) INTO v_exists FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder';
  IF v_exists > 0 THEN
    UPDATE `reminder` r
    LEFT JOIN `contacts` c ON c.id = r.id_contact AND c.instansi_id = r.instansi_id AND c.status = 1
    LEFT JOIN `instansi` i ON i.id = r.instansi_id AND i.status = 1
    SET r.status_reminder = 'failed', r.updated_at = NOW()
    WHERE r.status_reminder IN ('pending','processing')
      AND (c.id IS NULL OR i.id IS NULL);
  END IF;
END//
DELIMITER ;

CALL `sp_fix_latest_table_structure`();
DROP PROCEDURE IF EXISTS `sp_fix_latest_table_structure`;

SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS;

-- =========================================================
-- 4) TRIGGERS: keep derived/snapshot data correct
-- =========================================================

DROP TRIGGER IF EXISTS `akun_before_insert`;
DROP TRIGGER IF EXISTS `akun_after_insert`;
DROP TRIGGER IF EXISTS `akun_after_update`;
DROP TRIGGER IF EXISTS `akun_after_delete`;
DROP TRIGGER IF EXISTS `petugas_before_update`;
DROP TRIGGER IF EXISTS `reminder_before_insert`;
DROP TRIGGER IF EXISTS `reminder_before_update`;

DELIMITER //
CREATE TRIGGER `akun_after_insert` AFTER INSERT ON `akun` FOR EACH ROW
BEGIN
  UPDATE `petugas`
  SET `is_have_account` = 1,
      `updated_at` = NOW()
  WHERE `id` = NEW.`id_petugas`;
END//

CREATE TRIGGER `akun_after_update` AFTER UPDATE ON `akun` FOR EACH ROW
BEGIN
  IF OLD.`id_petugas` <> NEW.`id_petugas` THEN
    UPDATE `petugas`
    SET `is_have_account` = CASE WHEN EXISTS (SELECT 1 FROM `akun` a WHERE a.`id_petugas` = OLD.`id_petugas`) THEN 1 ELSE 0 END,
        `updated_at` = NOW()
    WHERE `id` = OLD.`id_petugas`;

    UPDATE `petugas`
    SET `is_have_account` = 1,
        `updated_at` = NOW()
    WHERE `id` = NEW.`id_petugas`;
  END IF;
END//

CREATE TRIGGER `akun_after_delete` AFTER DELETE ON `akun` FOR EACH ROW
BEGIN
  UPDATE `petugas`
  SET `is_have_account` = CASE WHEN EXISTS (SELECT 1 FROM `akun` a WHERE a.`id_petugas` = OLD.`id_petugas`) THEN 1 ELSE 0 END,
      `updated_at` = NOW()
  WHERE `id` = OLD.`id_petugas`;
END//

CREATE TRIGGER `reminder_before_insert` BEFORE INSERT ON `reminder` FOR EACH ROW
BEGIN
  DECLARE v_contact_count INT DEFAULT 0;
  DECLARE v_instansi_count INT DEFAULT 0;
  DECLARE v_name VARCHAR(60) DEFAULT '';
  DECLARE v_phone VARCHAR(50) DEFAULT '';
  DECLARE v_chat_id VARCHAR(50) DEFAULT '0';
  DECLARE v_token VARCHAR(100) DEFAULT '';

  SELECT COUNT(*) INTO v_instansi_count
  FROM `instansi`
  WHERE `id` = NEW.`instansi_id`
    AND `status` = 1;

  IF v_instansi_count = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Instansi tidak aktif atau tidak ditemukan';
  END IF;

  SELECT COUNT(*) INTO v_contact_count
  FROM `contacts`
  WHERE `id` = NEW.`id_contact`
    AND `instansi_id` = NEW.`instansi_id`
    AND `status` = 1;

  IF v_contact_count = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Contact tidak aktif, tidak ditemukan, atau beda instansi';
  END IF;

  SELECT IFNULL(`name`, ''), IFNULL(`phone`, ''), IFNULL(`chat_id`, '0')
  INTO v_name, v_phone, v_chat_id
  FROM `contacts`
  WHERE `id` = NEW.`id_contact`
    AND `instansi_id` = NEW.`instansi_id`
    AND `status` = 1
  LIMIT 1;

  SELECT IFNULL(`token_instansi`, '')
  INTO v_token
  FROM `instansi`
  WHERE `id` = NEW.`instansi_id`
  LIMIT 1;

  SET v_phone = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(v_phone, ' ', ''), '-', ''), '+', ''), '(', ''), ')', ''), '.', '');

  IF LEFT(v_phone, 2) = '08' THEN
    SET v_phone = CONCAT('62', SUBSTRING(v_phone, 2));
  ELSEIF LEFT(v_phone, 1) = '8' THEN
    SET v_phone = CONCAT('62', v_phone);
  ELSEIF LEFT(v_phone, 3) = '620' THEN
    SET v_phone = CONCAT('62', SUBSTRING(v_phone, 4));
  END IF;

  IF v_phone NOT REGEXP '^62[0-9]{8,15}$' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Nomor contact tidak valid';
  END IF;

  SET NEW.`name` = v_name;
  SET NEW.`phone` = v_phone;
  SET NEW.`chat_id` = IFNULL(v_chat_id, '0');
  SET NEW.`token_instansi` = v_token;
END//

CREATE TRIGGER `reminder_before_update` BEFORE UPDATE ON `reminder` FOR EACH ROW
BEGIN
  DECLARE v_contact_count INT DEFAULT 0;
  DECLARE v_instansi_count INT DEFAULT 0;
  DECLARE v_name VARCHAR(60) DEFAULT '';
  DECLARE v_phone VARCHAR(50) DEFAULT '';
  DECLARE v_chat_id VARCHAR(50) DEFAULT '0';
  DECLARE v_token VARCHAR(100) DEFAULT '';

  IF OLD.`id_contact` <> NEW.`id_contact` OR OLD.`instansi_id` <> NEW.`instansi_id` THEN
    SELECT COUNT(*) INTO v_instansi_count
    FROM `instansi`
    WHERE `id` = NEW.`instansi_id`
      AND `status` = 1;

    IF v_instansi_count = 0 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Instansi tidak aktif atau tidak ditemukan';
    END IF;

    SELECT COUNT(*) INTO v_contact_count
    FROM `contacts`
    WHERE `id` = NEW.`id_contact`
      AND `instansi_id` = NEW.`instansi_id`
      AND `status` = 1;

    IF v_contact_count = 0 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Contact tidak aktif, tidak ditemukan, atau beda instansi';
    END IF;

    SELECT IFNULL(`name`, ''), IFNULL(`phone`, ''), IFNULL(`chat_id`, '0')
    INTO v_name, v_phone, v_chat_id
    FROM `contacts`
    WHERE `id` = NEW.`id_contact`
      AND `instansi_id` = NEW.`instansi_id`
      AND `status` = 1
    LIMIT 1;

    SELECT IFNULL(`token_instansi`, '')
    INTO v_token
    FROM `instansi`
    WHERE `id` = NEW.`instansi_id`
    LIMIT 1;

    SET v_phone = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(v_phone, ' ', ''), '-', ''), '+', ''), '(', ''), ')', ''), '.', '');

    IF LEFT(v_phone, 2) = '08' THEN
      SET v_phone = CONCAT('62', SUBSTRING(v_phone, 2));
    ELSEIF LEFT(v_phone, 1) = '8' THEN
      SET v_phone = CONCAT('62', v_phone);
    ELSEIF LEFT(v_phone, 3) = '620' THEN
      SET v_phone = CONCAT('62', SUBSTRING(v_phone, 4));
    END IF;

    IF v_phone NOT REGEXP '^62[0-9]{8,15}$' THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Nomor contact tidak valid';
    END IF;

    SET NEW.`name` = v_name;
    SET NEW.`phone` = v_phone;
    SET NEW.`chat_id` = IFNULL(v_chat_id, '0');
    SET NEW.`token_instansi` = v_token;
  END IF;
END//
DELIMITER ;

-- Final sync derived account flag.
UPDATE `petugas` p
SET p.`is_have_account` = CASE WHEN EXISTS (SELECT 1 FROM `akun` a WHERE a.`id_petugas` = p.`id`) THEN 1 ELSE 0 END,
    p.`updated_at` = NOW();

/*!40101 SET SQL_NOTES=IFNULL(@OLD_SQL_NOTES, 1) */;
