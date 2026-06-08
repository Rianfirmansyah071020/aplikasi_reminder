-- =========================================================
-- MIGRATION: Telegram per-instansi, permission, dan data fix
-- Aman/idempotent untuk MariaDB/MySQL.
-- =========================================================
CREATE DATABASE IF NOT EXISTS `manajemen_message`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;
USE `manajemen_message`;

SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS;
SET FOREIGN_KEY_CHECKS=0;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'instansi' AND COLUMN_NAME = 'token_telegram_bot') = 0,
  'ALTER TABLE `instansi` ADD COLUMN `token_telegram_bot` VARCHAR(255) NULL AFTER `token_instansi`',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT CHARACTER_MAXIMUM_LENGTH FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'instansi' AND COLUMN_NAME = 'token_telegram_bot') < 255,
  'ALTER TABLE `instansi` MODIFY COLUMN `token_telegram_bot` VARCHAR(255) NULL',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

UPDATE `instansi`
SET `token_telegram_bot` = TRIM(SUBSTRING(TRIM(`token_telegram_bot`), 4))
WHERE `token_telegram_bot` IS NOT NULL
  AND LOWER(TRIM(`token_telegram_bot`)) LIKE 'bot%';

INSERT INTO `permissions` (`code`, `name`, `module`, `action`, `description`, `created_at`, `updated_at`) VALUES
  ('audit_logs.view', 'Lihat Audit Logs', 'audit_logs', 'view', 'Melihat audit log aktivitas sistem.', NOW(), NOW()),
  ('delivery_logs.view', 'Lihat Delivery Logs', 'delivery_logs', 'view', 'Melihat log pengiriman notifikasi.', NOW(), NOW()),
  ('reminder.retry', 'Retry Reminder', 'reminder', 'retry', 'Mengirim ulang reminder gagal/partial.', NOW(), NOW()),
  ('reminder.cancel', 'Cancel Reminder', 'reminder', 'cancel', 'Membatalkan reminder pending/processing.', NOW(), NOW())
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `module` = VALUES(`module`),
  `action` = VALUES(`action`),
  `description` = VALUES(`description`),
  `updated_at` = NOW();

INSERT IGNORE INTO `role_permissions` (`role_id`, `permission_id`, `created_at`)
SELECT r.id, p.id, NOW()
FROM `roles` r
JOIN `permissions` p ON p.code IN ('audit_logs.view','delivery_logs.view','reminder.retry','reminder.cancel')
WHERE r.code IN ('super_admin','admin','operator_reminder');

SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS;
