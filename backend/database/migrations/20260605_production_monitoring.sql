-- Production patch: reminder delivery monitoring, realtime status support, and safe indexes.
-- Safe to run multiple times on MariaDB/MySQL.

CREATE DATABASE IF NOT EXISTS `manajemen_message`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;
USE `manajemen_message`;

SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS;
SET FOREIGN_KEY_CHECKS=0;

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
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notification_delivery_logs' AND COLUMN_NAME = 'updated_at') = 0,
  'ALTER TABLE `notification_delivery_logs` ADD COLUMN `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp() AFTER `created_at`',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder' AND COLUMN_NAME = 'status_reminder' AND COLUMN_TYPE LIKE '%processing%') = 0,
  'ALTER TABLE `reminder` MODIFY COLUMN `status_reminder` enum(''pending'',''processing'',''send'',''partial'',''failed'') DEFAULT ''pending''',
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
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder' AND INDEX_NAME = 'idx_reminder_worker_due') = 0,
  'ALTER TABLE `reminder` ADD INDEX `idx_reminder_worker_due` (`status_reminder`,`waktu_kirim_reminder`,`id_reminder`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND CONSTRAINT_NAME = 'fk_delivery_logs_instansi') = 0,
  'ALTER TABLE `notification_delivery_logs` ADD CONSTRAINT `fk_delivery_logs_instansi` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND CONSTRAINT_NAME = 'fk_delivery_logs_reminder') = 0,
  'ALTER TABLE `notification_delivery_logs` ADD CONSTRAINT `fk_delivery_logs_reminder` FOREIGN KEY (`reminder_id`) REFERENCES `reminder` (`id_reminder`) ON DELETE CASCADE',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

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


-- -----------------------------------------------------------------------------
-- Integritas data produksi: contact, reminder, dan akun.
-- -----------------------------------------------------------------------------

-- Pastikan chat_id tidak NULL/kosong agar worker Telegram tidak gagal scan.
UPDATE `contacts`
SET `chat_id` = '0', `updated_at` = NOW()
WHERE `chat_id` IS NULL OR TRIM(`chat_id`) = '';

-- Normalisasi nomor WhatsApp lama ke format gateway: 62xxxxxxxx.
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

SET @sql := IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contacts' AND COLUMN_NAME = 'chat_id') = 1,
  'ALTER TABLE `contacts` MODIFY COLUMN `chat_id` varchar(50) NOT NULL DEFAULT ''0''',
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
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reminder' AND INDEX_NAME = 'idx_reminder_tenant_list') = 0,
  'ALTER TABLE `reminder` ADD INDEX `idx_reminder_tenant_list` (`instansi_id`,`status_reminder`,`waktu_kirim_reminder`,`id_reminder`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- Tandai data reminder lama yang kontaknya tidak sesuai instansi/instansi tidak aktif sebagai failed.
-- Ini mencegah worker mengirim pesan dari tenant yang salah.
UPDATE `reminder` r
LEFT JOIN `contacts` c ON c.id = r.id_contact AND c.instansi_id = r.instansi_id AND c.status = 1
LEFT JOIN `instansi` i ON i.id = r.instansi_id AND i.status = 1
SET r.status_reminder = 'failed', r.updated_at = NOW()
WHERE r.status_reminder IN ('pending','processing')
  AND (c.id IS NULL OR i.id IS NULL);

-- Sinkronkan flag akun petugas dari sumber utama tabel akun.
UPDATE `petugas` p
SET p.is_have_account = IF(EXISTS (SELECT 1 FROM `akun` a WHERE a.id_petugas = p.id), 1, 0),
    p.updated_at = NOW();

DROP TRIGGER IF EXISTS `akun_before_insert`;
DROP TRIGGER IF EXISTS `akun_after_insert`;
DROP TRIGGER IF EXISTS `akun_after_update`;
DROP TRIGGER IF EXISTS `akun_after_delete`;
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
    SET `is_have_account` = IF(EXISTS (SELECT 1 FROM `akun` a WHERE a.`id_petugas` = OLD.`id_petugas`), 1, 0),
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
  SET `is_have_account` = IF(EXISTS (SELECT 1 FROM `akun` a WHERE a.`id_petugas` = OLD.`id_petugas`), 1, 0),
      `updated_at` = NOW()
  WHERE `id` = OLD.`id_petugas`;
END//

CREATE TRIGGER `reminder_before_insert` BEFORE INSERT ON `reminder` FOR EACH ROW
BEGIN
  DECLARE v_name VARCHAR(60) DEFAULT NULL;
  DECLARE v_phone VARCHAR(50) DEFAULT NULL;
  DECLARE v_chat_id VARCHAR(50) DEFAULT NULL;
  DECLARE v_token VARCHAR(100) DEFAULT NULL;

  SELECT c.`name`, c.`phone`, IFNULL(NULLIF(c.`chat_id`, ''), '0'), i.`token_instansi`
  INTO v_name, v_phone, v_chat_id, v_token
  FROM `contacts` c
  JOIN `instansi` i ON i.`id` = c.`instansi_id` AND i.`status` = 1
  WHERE c.`id` = NEW.`id_contact`
    AND c.`instansi_id` = NEW.`instansi_id`
    AND c.`status` = 1
  LIMIT 1;

  IF v_name IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Contact tidak aktif atau bukan milik instansi reminder';
  END IF;

  SET v_phone = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(IFNULL(v_phone, ''), ' ', ''), '-', ''), '+', ''), '(', ''), ')', ''), '.', '');
  IF LEFT(v_phone, 2) = '08' THEN
    SET v_phone = CONCAT('62', SUBSTRING(v_phone, 2));
  ELSEIF LEFT(v_phone, 1) = '8' THEN
    SET v_phone = CONCAT('62', v_phone);
  ELSEIF LEFT(v_phone, 3) = '620' THEN
    SET v_phone = CONCAT('62', SUBSTRING(v_phone, 4));
  END IF;

  SET NEW.`name` = v_name;
  SET NEW.`phone` = v_phone;
  SET NEW.`chat_id` = v_chat_id;
  SET NEW.`token_instansi` = IFNULL(v_token, '');
END//

CREATE TRIGGER `reminder_before_update` BEFORE UPDATE ON `reminder` FOR EACH ROW
BEGIN
  DECLARE v_name VARCHAR(60) DEFAULT NULL;
  DECLARE v_phone VARCHAR(50) DEFAULT NULL;
  DECLARE v_chat_id VARCHAR(50) DEFAULT NULL;
  DECLARE v_token VARCHAR(100) DEFAULT NULL;

  IF OLD.`id_contact` <> NEW.`id_contact` OR OLD.`instansi_id` <> NEW.`instansi_id` THEN
    SELECT c.`name`, c.`phone`, IFNULL(NULLIF(c.`chat_id`, ''), '0'), i.`token_instansi`
    INTO v_name, v_phone, v_chat_id, v_token
    FROM `contacts` c
    JOIN `instansi` i ON i.`id` = c.`instansi_id` AND i.`status` = 1
    WHERE c.`id` = NEW.`id_contact`
      AND c.`instansi_id` = NEW.`instansi_id`
      AND c.`status` = 1
    LIMIT 1;

    IF v_name IS NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Contact tidak aktif atau bukan milik instansi reminder';
    END IF;

    SET v_phone = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(IFNULL(v_phone, ''), ' ', ''), '-', ''), '+', ''), '(', ''), ')', ''), '.', '');
    IF LEFT(v_phone, 2) = '08' THEN
      SET v_phone = CONCAT('62', SUBSTRING(v_phone, 2));
    ELSEIF LEFT(v_phone, 1) = '8' THEN
      SET v_phone = CONCAT('62', v_phone);
    ELSEIF LEFT(v_phone, 3) = '620' THEN
      SET v_phone = CONCAT('62', SUBSTRING(v_phone, 4));
    END IF;

    SET NEW.`name` = v_name;
    SET NEW.`phone` = v_phone;
    SET NEW.`chat_id` = v_chat_id;
    SET NEW.`token_instansi` = IFNULL(v_token, '');
  END IF;
END//
DELIMITER ;

SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS;
