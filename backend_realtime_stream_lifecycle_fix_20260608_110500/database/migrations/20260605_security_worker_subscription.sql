-- Production hardening patch: security, worker reliability, subscription enforcement, audit log, and indexes.
-- Safe/idempotent for MariaDB/MySQL.

CREATE DATABASE IF NOT EXISTS `manajemen_message`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;
USE `manajemen_message`;

SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS;
SET FOREIGN_KEY_CHECKS=0;

-- -----------------------------------------------------------------------------
-- 1) Audit log for production accountability.
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `audit_logs` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) DEFAULT NULL,
  `user_id` bigint(20) DEFAULT NULL,
  `action` varchar(150) NOT NULL,
  `entity` varchar(100) NOT NULL,
  `entity_id` varchar(100) DEFAULT NULL,
  `old_value` json DEFAULT NULL,
  `new_value` json DEFAULT NULL,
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

-- Fallback for older MariaDB that does not like JSON default checks can be adapted manually.

-- -----------------------------------------------------------------------------
-- 2) Delivery log and reminder worker reliability.
-- -----------------------------------------------------------------------------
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
  KEY `idx_delivery_logs_tenant_status` (`instansi_id`,`status`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND COLUMN_NAME = 'error_message') = 0,
  'ALTER TABLE `notification_delivery_logs` ADD COLUMN `error_message` text DEFAULT NULL AFTER `response_body`',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND COLUMN_NAME = 'duration_ms') = 0,
  'ALTER TABLE `notification_delivery_logs` ADD COLUMN `duration_ms` bigint(20) NOT NULL DEFAULT 0 AFTER `attempt`',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder' AND COLUMN_NAME = 'status_reminder' AND COLUMN_TYPE LIKE '%processing%') = 0,
  'ALTER TABLE `reminder` MODIFY COLUMN `status_reminder` enum(''pending'',''processing'',''send'',''partial'',''failed'') DEFAULT ''pending''',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- Recover stale jobs when migration is applied.
UPDATE `reminder`
SET `status_reminder` = 'pending', `updated_at` = NOW()
WHERE `status_reminder` = 'processing'
  AND `updated_at` IS NOT NULL
  AND `updated_at` < DATE_SUB(NOW(), INTERVAL 10 MINUTE);

-- Expire very old pending reminders so worker queue remains clean.
UPDATE `reminder`
SET `status_reminder` = 'failed', `updated_at` = NOW()
WHERE `status_reminder` IN ('pending','processing')
  AND `waktu_kirim_reminder` < DATE_SUB(NOW(), INTERVAL 48 HOUR);

-- -----------------------------------------------------------------------------
-- 3) Indexes for fast tenant scoped dashboard, worker, realtime monitoring.
-- -----------------------------------------------------------------------------
SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder' AND INDEX_NAME = 'idx_reminder_worker_due') = 0,
  'ALTER TABLE `reminder` ADD INDEX `idx_reminder_worker_due` (`status_reminder`,`waktu_kirim_reminder`,`id_reminder`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder' AND INDEX_NAME = 'idx_reminder_tenant_list') = 0,
  'ALTER TABLE `reminder` ADD INDEX `idx_reminder_tenant_list` (`instansi_id`,`status_reminder`,`waktu_kirim_reminder`,`id_reminder`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND INDEX_NAME = 'idx_delivery_logs_channel_status_created') = 0,
  'ALTER TABLE `notification_delivery_logs` ADD INDEX `idx_delivery_logs_channel_status_created` (`channel`,`status`,`created_at`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND INDEX_NAME = 'idx_delivery_logs_instansi_channel_created') = 0,
  'ALTER TABLE `notification_delivery_logs` ADD INDEX `idx_delivery_logs_instansi_channel_created` (`instansi_id`,`channel`,`created_at`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND INDEX_NAME = 'idx_contacts_instansi_status_name') = 0,
  'ALTER TABLE `contacts` ADD INDEX `idx_contacts_instansi_status_name` (`instansi_id`,`status`,`name`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'template_messages' AND INDEX_NAME = 'idx_template_messages_instansi_status') = 0,
  'ALTER TABLE `template_messages` ADD INDEX `idx_template_messages_instansi_status` (`instansi_id`,`status`,`id_jenis_template`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'instansi_subscriptions' AND INDEX_NAME = 'idx_instansi_subscriptions_active') = 0,
  'ALTER TABLE `instansi_subscriptions` ADD INDEX `idx_instansi_subscriptions_active` (`instansi_id`,`status`,`end_at`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- Unique constraints only when no duplicate exists; duplicates should be fixed manually first.
SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'akun' AND INDEX_NAME = 'uk_akun_username') = 0
  AND NOT EXISTS (SELECT 1 FROM (SELECT username FROM akun GROUP BY username HAVING COUNT(*) > 1) d),
  'ALTER TABLE `akun` ADD UNIQUE KEY `uk_akun_username` (`username`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'instansi' AND INDEX_NAME = 'uk_instansi_token') = 0
  AND NOT EXISTS (SELECT 1 FROM (SELECT token_instansi FROM instansi WHERE token_instansi IS NOT NULL AND token_instansi <> '''' GROUP BY token_instansi HAVING COUNT(*) > 1) d),
  'ALTER TABLE `instansi` ADD UNIQUE KEY `uk_instansi_token` (`token_instansi`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND INDEX_NAME = 'uk_contacts_instansi_identifier') = 0
  AND NOT EXISTS (SELECT 1 FROM (SELECT instansi_id, identifier FROM contacts WHERE identifier IS NOT NULL AND identifier <> '''' AND status = 1 GROUP BY instansi_id, identifier HAVING COUNT(*) > 1) d),
  'ALTER TABLE `contacts` ADD UNIQUE KEY `uk_contacts_instansi_identifier` (`instansi_id`,`identifier`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- -----------------------------------------------------------------------------
-- 4) Normalize/clean old data to protect worker.
-- -----------------------------------------------------------------------------
UPDATE `contacts`
SET `chat_id` = '0', `updated_at` = NOW()
WHERE `chat_id` IS NULL OR TRIM(`chat_id`) = '';

UPDATE `contacts`
SET `phone` = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(`phone`, ' ', ''), '-', ''), '+', ''), '(', ''), ')', ''), '.', ''),
    `updated_at` = NOW()
WHERE `phone` IS NOT NULL;

UPDATE `contacts`
SET `phone` = CONCAT('62', SUBSTRING(`phone`, 2)), `updated_at` = NOW()
WHERE `phone` LIKE '08%';

UPDATE `contacts`
SET `phone` = CONCAT('62', `phone`), `updated_at` = NOW()
WHERE `phone` LIKE '8%';

UPDATE `contacts`
SET `phone` = CONCAT('62', SUBSTRING(`phone`, 4)), `updated_at` = NOW()
WHERE `phone` LIKE '620%';

UPDATE `contacts`
SET `status` = 0, `updated_at` = NOW()
WHERE `status` = 1
  AND (`phone` IS NULL OR `phone` NOT REGEXP '^62[0-9]{8,15}$');

UPDATE `reminder` r
LEFT JOIN `contacts` c ON c.id = r.id_contact AND c.instansi_id = r.instansi_id AND c.status = 1
LEFT JOIN `instansi` i ON i.id = r.instansi_id AND i.status = 1
SET r.status_reminder = 'failed', r.updated_at = NOW()
WHERE r.status_reminder IN ('pending','processing')
  AND (c.id IS NULL OR i.id IS NULL);

-- -----------------------------------------------------------------------------
-- 5) Permissions for monitoring/realtime and secure operations.
-- -----------------------------------------------------------------------------
INSERT INTO `permissions` (`code`, `name`, `module`, `action`, `description`, `created_at`, `updated_at`)
VALUES
  ('reminder.monitor', 'Monitoring Pengiriman Reminder', 'reminder', 'monitor', 'Melihat ringkasan dan log delivery reminder per channel.', NOW(), NOW()),
  ('reminder.realtime', 'Realtime Reminder', 'reminder', 'realtime', 'Mengakses event realtime reminder dan delivery log.', NOW(), NOW())
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `module` = VALUES(`module`),
  `action` = VALUES(`action`),
  `description` = VALUES(`description`),
  `updated_at` = NOW();

INSERT IGNORE INTO `role_permissions` (`role_id`, `permission_id`, `created_at`)
SELECT DISTINCT rp.role_id, p_new.id, NOW()
FROM `role_permissions` rp
JOIN `permissions` p_old ON p_old.id = rp.permission_id AND p_old.code IN ('reminder.list', 'reminder.manage')
JOIN `permissions` p_new ON p_new.code IN ('reminder.monitor', 'reminder.realtime');

SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS;
