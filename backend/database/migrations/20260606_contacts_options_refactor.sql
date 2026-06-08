-- =========================================================
-- MIGRATION: Contacts options/refactor support
-- Safe/idempotent for MariaDB/MySQL.
-- =========================================================
CREATE DATABASE IF NOT EXISTS `manajemen_message`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;
USE `manajemen_message`;

SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS;
SET FOREIGN_KEY_CHECKS=0;

-- Pastikan kolom penting contacts tersedia untuk SaaS tenant + options label.
SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND COLUMN_NAME = 'instansi_id') = 0,
  'ALTER TABLE `contacts` ADD COLUMN `instansi_id` BIGINT NOT NULL DEFAULT 1 AFTER `id`',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND COLUMN_NAME = 'chat_id') = 0,
  'ALTER TABLE `contacts` ADD COLUMN `chat_id` VARCHAR(50) NULL AFTER `phone`',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- Safe index creation.
SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND INDEX_NAME = 'idx_contacts_instansi_identifier') = 0,
  'ALTER TABLE `contacts` ADD INDEX `idx_contacts_instansi_identifier` (`instansi_id`, `identifier`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND INDEX_NAME = 'idx_contacts_instansi_status_name') = 0,
  'ALTER TABLE `contacts` ADD INDEX `idx_contacts_instansi_status_name` (`instansi_id`, `status`, `name`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND INDEX_NAME = 'idx_contacts_phone') = 0,
  'ALTER TABLE `contacts` ADD INDEX `idx_contacts_phone` (`phone`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- Permissions canonical untuk Contacts dan options. Tetap idempotent.
INSERT INTO `permissions` (`code`, `name`, `module`, `action`, `description`, `created_at`, `updated_at`) VALUES
  ('contacts.view', 'Lihat Contacts', 'contacts', 'view', 'Melihat daftar dan detail contact.', NOW(), NOW()),
  ('contacts.create', 'Tambah Contacts', 'contacts', 'create', 'Membuat contact baru.', NOW(), NOW()),
  ('contacts.update', 'Ubah Contacts', 'contacts', 'update', 'Mengubah contact.', NOW(), NOW()),
  ('contacts.delete', 'Hapus Contacts', 'contacts', 'delete', 'Menonaktifkan/menghapus contact.', NOW(), NOW()),
  ('contacts.manage', 'Kelola Contacts', 'contacts', 'manage', 'Akses penuh modul contact.', NOW(), NOW())
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `module` = VALUES(`module`),
  `action` = VALUES(`action`),
  `description` = VALUES(`description`),
  `updated_at` = NOW();

INSERT IGNORE INTO `role_permissions` (`role_id`, `permission_id`, `created_at`)
SELECT r.id, p.id, NOW()
FROM `roles` r
JOIN `permissions` p ON p.code IN ('contacts.view','contacts.create','contacts.update','contacts.delete','contacts.manage')
WHERE r.code IN ('super_admin','admin','contact_manager');

INSERT IGNORE INTO `role_permissions` (`role_id`, `permission_id`, `created_at`)
SELECT r.id, p.id, NOW()
FROM `roles` r
JOIN `permissions` p ON p.code IN ('contacts.view')
WHERE r.code IN ('staff_viewer','petugas');

SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS;
