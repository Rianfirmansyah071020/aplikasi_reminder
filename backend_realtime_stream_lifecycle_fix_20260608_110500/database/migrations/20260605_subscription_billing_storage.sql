-- =============================================================
-- Manajemen Message - Subscription/Billing/Storage/App Mode Fix
-- Safe/idempotent: dapat dijalankan walau database/tabel belum ada.
-- Target MariaDB/MySQL.
-- =============================================================

CREATE DATABASE IF NOT EXISTS `manajemen_message`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;
USE `manajemen_message`;

SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS;
SET FOREIGN_KEY_CHECKS=0;

CREATE TABLE IF NOT EXISTS `instansi` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `nama_instansi` VARCHAR(100) NOT NULL,
  `token_instansi` VARCHAR(100) DEFAULT NULL,
  `alamat_instansi` TEXT DEFAULT NULL,
  `telepon_instansi` VARCHAR(30) DEFAULT NULL,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_instansi_token` (`token_instansi`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `petugas` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `nama_petugas` VARCHAR(80) NOT NULL,
  `nik_petugas` VARCHAR(60) NOT NULL,
  `telepon_petugas` VARCHAR(30) NOT NULL,
  `status_petugas` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_petugas_instansi_nik` (`instansi_id`,`nik_petugas`),
  KEY `idx_petugas_instansi` (`instansi_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `contacts` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `name` VARCHAR(120) NOT NULL,
  `identifier` VARCHAR(100) NOT NULL,
  `phone` VARCHAR(30) NOT NULL,
  `chat_id` VARCHAR(100) DEFAULT '0',
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_contacts_instansi_identifier` (`instansi_id`,`identifier`),
  KEY `idx_contacts_instansi_status_name` (`instansi_id`,`status`,`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `akun` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `id_petugas` BIGINT NOT NULL,
  `username` VARCHAR(100) NOT NULL,
  `password` VARCHAR(255) NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_akun_username` (`username`),
  UNIQUE KEY `uq_akun_petugas` (`id_petugas`),
  KEY `idx_akun_instansi` (`instansi_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `roles` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(50) NOT NULL,
  `name` VARCHAR(100) NOT NULL,
  `description` TEXT DEFAULT NULL,
  `is_system` TINYINT NOT NULL DEFAULT 0,
  `is_active` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_roles_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `permissions` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(120) NOT NULL,
  `name` VARCHAR(120) NOT NULL,
  `module` VARCHAR(80) NOT NULL,
  `description` TEXT DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_permissions_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `role_permissions` (
  `role_id` BIGINT NOT NULL,
  `permission_id` BIGINT NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`role_id`,`permission_id`),
  KEY `idx_role_permissions_permission` (`permission_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `akun_role_assignments` (
  `akun_id` BIGINT NOT NULL,
  `role_id` BIGINT NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`akun_id`,`role_id`),
  KEY `idx_akun_role_assignments_role` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `subscription_plans` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(50) NOT NULL,
  `name` VARCHAR(100) NOT NULL,
  `description` TEXT DEFAULT NULL,
  `price_monthly` DECIMAL(14,2) NOT NULL DEFAULT 0,
  `price_yearly` DECIMAL(14,2) NOT NULL DEFAULT 0,
  `max_contacts` INT NOT NULL DEFAULT 100,
  `max_petugas` INT NOT NULL DEFAULT 5,
  `max_reminders_per_month` INT NOT NULL DEFAULT 1000,
  `max_messages_per_day` INT NOT NULL DEFAULT 500,
  `max_whatsapp_messages_per_month` INT NOT NULL DEFAULT 3000,
  `max_telegram_messages_per_month` INT NOT NULL DEFAULT 1000,
  `can_use_whatsapp` TINYINT NOT NULL DEFAULT 1,
  `can_use_telegram` TINYINT NOT NULL DEFAULT 0,
  `can_use_api` TINYINT NOT NULL DEFAULT 0,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_subscription_plans_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `instansi_subscriptions` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `plan_id` BIGINT NOT NULL,
  `status` ENUM('trial','active','past_due','expired','cancelled') NOT NULL DEFAULT 'trial',
  `start_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `end_at` DATETIME DEFAULT NULL,
  `trial_end_at` DATETIME DEFAULT NULL,
  `last_payment_at` DATETIME DEFAULT NULL,
  `next_billing_at` DATETIME DEFAULT NULL,
  `notes` TEXT DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_instansi_subscriptions_instansi_status` (`instansi_id`,`status`,`end_at`),
  KEY `idx_instansi_subscriptions_plan` (`plan_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `subscription_usages` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `period_ym` CHAR(7) NOT NULL COMMENT 'YYYY-MM',
  `contacts_count` INT NOT NULL DEFAULT 0,
  `petugas_count` INT NOT NULL DEFAULT 0,
  `reminders_created` INT NOT NULL DEFAULT 0,
  `messages_sent` INT NOT NULL DEFAULT 0,
  `messages_failed` INT NOT NULL DEFAULT 0,
  `whatsapp_sent` INT NOT NULL DEFAULT 0,
  `whatsapp_failed` INT NOT NULL DEFAULT 0,
  `telegram_sent` INT NOT NULL DEFAULT 0,
  `telegram_failed` INT NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_subscription_usages_tenant_period` (`instansi_id`,`period_ym`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `subscription_payments` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `subscription_id` BIGINT NOT NULL,
  `instansi_id` BIGINT NOT NULL,
  `amount` DECIMAL(14,2) NOT NULL DEFAULT 0,
  `payment_method` VARCHAR(50) NOT NULL DEFAULT 'transfer',
  `payment_status` ENUM('pending','verified','rejected') NOT NULL DEFAULT 'pending',
  `payment_at` DATETIME DEFAULT NULL,
  `proof_file_path` VARCHAR(500) DEFAULT NULL,
  `proof_public_url` VARCHAR(500) DEFAULT NULL,
  `notes` TEXT DEFAULT NULL,
  `verified_by` BIGINT DEFAULT NULL,
  `verified_at` DATETIME DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_subscription_payments_subscription` (`subscription_id`),
  KEY `idx_subscription_payments_instansi_status` (`instansi_id`,`payment_status`,`created_at`),
  KEY `idx_subscription_payments_verified_by` (`verified_by`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `app_settings` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT DEFAULT NULL,
  `setting_key` VARCHAR(100) NOT NULL,
  `setting_value` LONGTEXT DEFAULT NULL CHECK (JSON_VALID(`setting_value`)),
  `value_text` TEXT DEFAULT NULL,
  `is_encrypted` TINYINT NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_app_settings_scope_key` (`instansi_id`,`setting_key`),
  KEY `idx_app_settings_key` (`setting_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

DROP PROCEDURE IF EXISTS `sp_add_column_if_missing`;
DELIMITER //
CREATE PROCEDURE `sp_add_column_if_missing`(
  IN p_table VARCHAR(64),
  IN p_column VARCHAR(64),
  IN p_definition TEXT
)
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM INFORMATION_SCHEMA.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = p_table AND COLUMN_NAME = p_column
  ) THEN
    SET @ddl = CONCAT('ALTER TABLE `', p_table, '` ADD COLUMN `', p_column, '` ', p_definition);
    PREPARE stmt FROM @ddl;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
  END IF;
END//
DELIMITER ;

CALL `sp_add_column_if_missing`('subscription_plans', 'max_whatsapp_messages_per_month', 'INT NOT NULL DEFAULT 3000 AFTER `max_messages_per_day`');
CALL `sp_add_column_if_missing`('subscription_plans', 'max_telegram_messages_per_month', 'INT NOT NULL DEFAULT 1000 AFTER `max_whatsapp_messages_per_month`');
CALL `sp_add_column_if_missing`('subscription_usages', 'whatsapp_sent', 'INT NOT NULL DEFAULT 0 AFTER `messages_failed`');
CALL `sp_add_column_if_missing`('subscription_usages', 'whatsapp_failed', 'INT NOT NULL DEFAULT 0 AFTER `whatsapp_sent`');
CALL `sp_add_column_if_missing`('subscription_usages', 'telegram_sent', 'INT NOT NULL DEFAULT 0 AFTER `whatsapp_failed`');
CALL `sp_add_column_if_missing`('subscription_usages', 'telegram_failed', 'INT NOT NULL DEFAULT 0 AFTER `telegram_sent`');

DROP PROCEDURE IF EXISTS `sp_add_index_if_missing`;
DELIMITER //
CREATE PROCEDURE `sp_add_index_if_missing`(
  IN p_table VARCHAR(64),
  IN p_index VARCHAR(64),
  IN p_definition TEXT
)
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = p_table AND INDEX_NAME = p_index
  ) THEN
    SET @ddl = CONCAT('ALTER TABLE `', p_table, '` ADD ', p_definition);
    PREPARE stmt FROM @ddl;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
  END IF;
END//
DELIMITER ;

CALL `sp_add_index_if_missing`('subscription_payments', 'idx_subscription_payments_subscription', 'INDEX `idx_subscription_payments_subscription` (`subscription_id`)');
CALL `sp_add_index_if_missing`('subscription_payments', 'idx_subscription_payments_instansi_status', 'INDEX `idx_subscription_payments_instansi_status` (`instansi_id`,`payment_status`,`created_at`)');
CALL `sp_add_index_if_missing`('instansi_subscriptions', 'idx_instansi_subscriptions_instansi_status', 'INDEX `idx_instansi_subscriptions_instansi_status` (`instansi_id`,`status`,`end_at`)');

INSERT INTO `roles` (`code`, `name`, `description`, `is_system`, `is_active`, `created_at`)
VALUES
  ('super_admin','Super Admin','Akses penuh aplikasi',1,1,NOW()),
  ('admin','Admin Instansi','Admin tenant/instansi',1,1,NOW()),
  ('petugas','Petugas','Operator reminder',1,1,NOW())
ON DUPLICATE KEY UPDATE `name`=VALUES(`name`), `description`=VALUES(`description`), `is_active`=1, `updated_at`=NOW();

INSERT INTO `subscription_plans` (
  `code`, `name`, `description`, `price_monthly`, `price_yearly`, `max_contacts`, `max_petugas`,
  `max_reminders_per_month`, `max_messages_per_day`, `max_whatsapp_messages_per_month`, `max_telegram_messages_per_month`,
  `can_use_whatsapp`, `can_use_telegram`, `can_use_api`, `status`, `created_at`
) VALUES
  ('free', 'Free', 'Uji coba instansi kecil. 1 reminder otomatis per jadwal.', 0, 0, 100, 3, 500, 100, 300, 0, 1, 0, 0, 1, NOW()),
  ('pro', 'Pro', 'Operasional rutin multi-petugas dengan WA dan Telegram.', 99000, 990000, 5000, 25, 50000, 3000, 6000, 3000, 1, 1, 0, 1, NOW()),
  ('enterprise', 'Enterprise', 'Banyak cabang, integrasi API, dan quota tinggi.', 0, 0, 100000, 500, 1000000, 50000, 100000, 50000, 1, 1, 1, 1, NOW())
ON DUPLICATE KEY UPDATE
  `name`=VALUES(`name`),
  `description`=VALUES(`description`),
  `price_monthly`=VALUES(`price_monthly`),
  `price_yearly`=VALUES(`price_yearly`),
  `max_contacts`=VALUES(`max_contacts`),
  `max_petugas`=VALUES(`max_petugas`),
  `max_reminders_per_month`=VALUES(`max_reminders_per_month`),
  `max_messages_per_day`=VALUES(`max_messages_per_day`),
  `max_whatsapp_messages_per_month`=VALUES(`max_whatsapp_messages_per_month`),
  `max_telegram_messages_per_month`=VALUES(`max_telegram_messages_per_month`),
  `can_use_whatsapp`=VALUES(`can_use_whatsapp`),
  `can_use_telegram`=VALUES(`can_use_telegram`),
  `can_use_api`=VALUES(`can_use_api`),
  `status`=VALUES(`status`),
  `updated_at`=NOW();

-- Upsert global app_settings secara aman. MySQL menganggap NULL berbeda pada UNIQUE KEY,
-- sehingga ON DUPLICATE KEY tidak cukup untuk scope global.
DROP PROCEDURE IF EXISTS `sp_upsert_global_setting`;
DELIMITER //
CREATE PROCEDURE `sp_upsert_global_setting`(
  IN p_key VARCHAR(100),
  IN p_value LONGTEXT,
  IN p_text TEXT
)
BEGIN
  IF EXISTS (SELECT 1 FROM `app_settings` WHERE `instansi_id` IS NULL AND `setting_key` = p_key LIMIT 1) THEN
    UPDATE `app_settings`
    SET `setting_value` = p_value, `value_text` = p_text, `updated_at` = NOW()
    WHERE `instansi_id` IS NULL AND `setting_key` = p_key;
  ELSE
    INSERT INTO `app_settings` (`instansi_id`, `setting_key`, `setting_value`, `value_text`, `is_encrypted`, `created_at`)
    VALUES (NULL, p_key, p_value, p_text, 0, NOW());
  END IF;
END//
DELIMITER ;

CALL `sp_upsert_global_setting`('send_window', JSON_OBJECT('start','06:30','end','21:00','timezone','Asia/Jakarta'), 'Window pengiriman worker reminder');
CALL `sp_upsert_global_setting`('rate_limit', JSON_OBJECT('whatsapp_per_second',1,'telegram_per_second',3,'batch_size',100), 'Rate limit worker per channel');
CALL `sp_upsert_global_setting`('billing_policy', JSON_OBJECT('grace_days',3,'expire_check_enabled',true,'block_when_expired',true), 'Masa tenggang pembayaran dan policy blokir akses');
CALL `sp_upsert_global_setting`('reminder_policy', JSON_OBJECT('auto_generate_count',1,'default_interval_days',1,'skip_past_date',true), 'Jumlah reminder otomatis per jadwal. 1 = hanya hari-H; 4 = H-3,H-2,H-1,H.');
CALL `sp_upsert_global_setting`('storage', JSON_OBJECT('provider','local','base_path','./storage','public_base_url','/storage','max_file_size_mb',5,'allowed_extensions',JSON_ARRAY('.jpg','.jpeg','.png','.pdf','.webp')), 'Konfigurasi storage upload bukti pembayaran. Provider drive memakai folder Drive yang dimount/sync.');
CALL `sp_upsert_global_setting`('app_mode', JSON_OBJECT('mode','normal','message','Aplikasi sedang maintenance. Silakan coba kembali beberapa saat lagi.','allow_login',true,'allow_write',true), 'Mode aplikasi: normal, maintenance, read_only');
CALL `sp_upsert_global_setting`('app_contact', JSON_OBJECT('whatsapp_number','6280000000000','whatsapp_message','Halo Admin, saya ingin bertanya tentang langganan aplikasi.'), 'Nomor WhatsApp aplikasi, terpisah dari nomor instansi');

DROP PROCEDURE IF EXISTS `sp_upsert_global_setting`;

INSERT INTO `permissions` (`code`, `name`, `module`, `description`, `created_at`)
VALUES
  ('subscription.list','Lihat Langganan','subscription','Melihat daftar langganan',NOW()),
  ('subscription.detail','Detail Langganan','subscription','Melihat detail/overview langganan',NOW()),
  ('subscription.assign','Assign Langganan','subscription','Assign paket ke instansi',NOW()),
  ('subscription.update','Update Langganan','subscription','Mengubah masa aktif/status langganan',NOW()),
  ('subscription.delete','Batalkan Langganan','subscription','Membatalkan langganan',NOW()),
  ('subscription.plan.create','Buat Plan','subscription','Membuat paket langganan',NOW()),
  ('subscription.plan.update','Update Plan','subscription','Mengubah paket langganan',NOW()),
  ('subscription.plan.delete','Nonaktifkan Plan','subscription','Menonaktifkan paket langganan',NOW()),
  ('subscription.payment.list','Lihat Pembayaran','subscription','Melihat pembayaran langganan',NOW()),
  ('subscription.payment.upload','Upload Bukti Pembayaran','subscription','Upload bukti pembayaran langganan',NOW()),
  ('subscription.payment.verify','Verifikasi Pembayaran','subscription','Verifikasi bukti pembayaran',NOW()),
  ('settings.list','Lihat Konfigurasi','settings','Melihat konfigurasi aplikasi',NOW()),
  ('settings.update','Update Konfigurasi','settings','Mengubah konfigurasi aplikasi',NOW())
ON DUPLICATE KEY UPDATE `name`=VALUES(`name`), `module`=VALUES(`module`), `description`=VALUES(`description`);

INSERT IGNORE INTO `role_permissions` (`role_id`, `permission_id`, `created_at`)
SELECT r.id, p.id, NOW()
FROM `roles` r
JOIN `permissions` p
WHERE r.code = 'super_admin';

INSERT IGNORE INTO `role_permissions` (`role_id`, `permission_id`, `created_at`)
SELECT r.id, p.id, NOW()
FROM `roles` r
JOIN `permissions` p ON p.code IN (
  'subscription.list','subscription.detail','subscription.payment.upload','settings.list'
)
WHERE r.code = 'admin';

-- Jika sudah ada instansi tanpa langganan, berikan paket free supaya aplikasi tetap bisa diakses.
INSERT INTO `instansi_subscriptions` (`instansi_id`, `plan_id`, `status`, `start_at`, `end_at`, `notes`, `created_at`)
SELECT i.id, p.id, 'active', NOW(), DATE_ADD(NOW(), INTERVAL 30 DAY), 'Auto assigned by subscription fix SQL', NOW()
FROM `instansi` i
JOIN `subscription_plans` p ON p.code='free'
WHERE NOT EXISTS (
  SELECT 1 FROM `instansi_subscriptions` s WHERE s.instansi_id = i.id
);

DROP PROCEDURE IF EXISTS `sp_add_column_if_missing`;
DROP PROCEDURE IF EXISTS `sp_add_index_if_missing`;

SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS;
