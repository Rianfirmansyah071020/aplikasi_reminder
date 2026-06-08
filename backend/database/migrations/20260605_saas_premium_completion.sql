-- =============================================================
-- Manajemen Message SaaS Premium Completion Migration
-- Safe/idempotent for MySQL/MariaDB. Can be rerun safely.
-- =============================================================

CREATE DATABASE IF NOT EXISTS `manajemen_message`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;
USE `manajemen_message`;

SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS;
SET FOREIGN_KEY_CHECKS=0;

DROP PROCEDURE IF EXISTS `mm_add_column_if_missing`;
DELIMITER //
CREATE PROCEDURE `mm_add_column_if_missing`(IN p_table VARCHAR(64), IN p_column VARCHAR(64), IN p_definition TEXT)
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

DROP PROCEDURE IF EXISTS `mm_add_index_if_missing`;
DELIMITER //
CREATE PROCEDURE `mm_add_index_if_missing`(IN p_table VARCHAR(64), IN p_index VARCHAR(64), IN p_definition TEXT)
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

CREATE TABLE IF NOT EXISTS `instansi` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `nama_instansi` VARCHAR(150) NOT NULL,
  `kode_instansi` VARCHAR(60) DEFAULT NULL,
  `token_instansi` VARCHAR(150) DEFAULT NULL,
  `alamat_instansi` TEXT DEFAULT NULL,
  `alamat` TEXT DEFAULT NULL,
  `telepon_instansi` VARCHAR(40) DEFAULT NULL,
  `telepon` VARCHAR(40) DEFAULT NULL,
  `email` VARCHAR(150) DEFAULT NULL,
  `logo` VARCHAR(500) DEFAULT NULL,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_instansi_kode` (`kode_instansi`),
  UNIQUE KEY `uq_instansi_token` (`token_instansi`),
  KEY `idx_instansi_status_created` (`status`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `petugas` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `nama_petugas` VARCHAR(150) NOT NULL,
  `nik_petugas` VARCHAR(80) DEFAULT NULL,
  `jabatan` VARCHAR(120) DEFAULT NULL,
  `telepon_petugas` VARCHAR(40) DEFAULT NULL,
  `no_hp` VARCHAR(40) DEFAULT NULL,
  `email` VARCHAR(150) DEFAULT NULL,
  `alamat` TEXT DEFAULT NULL,
  `status_petugas` TINYINT NOT NULL DEFAULT 1,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_petugas_instansi_nik` (`instansi_id`,`nik_petugas`),
  KEY `idx_petugas_instansi_status` (`instansi_id`,`status_petugas`),
  KEY `idx_petugas_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `contacts` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `name` VARCHAR(150) NOT NULL,
  `nama` VARCHAR(150) DEFAULT NULL,
  `identifier` VARCHAR(120) DEFAULT NULL,
  `phone` VARCHAR(40) NOT NULL,
  `nomor_whatsapp` VARCHAR(40) DEFAULT NULL,
  `chat_id` VARCHAR(120) DEFAULT '0',
  `telegram_id` VARCHAR(120) DEFAULT NULL,
  `email` VARCHAR(150) DEFAULT NULL,
  `kategori` VARCHAR(100) DEFAULT NULL,
  `alamat` TEXT DEFAULT NULL,
  `catatan` TEXT DEFAULT NULL,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_contacts_instansi_identifier` (`instansi_id`,`identifier`),
  KEY `idx_contacts_instansi_status_name` (`instansi_id`,`status`,`name`),
  KEY `idx_contacts_nomor_whatsapp` (`nomor_whatsapp`),
  KEY `idx_contacts_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `akun` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `id_petugas` BIGINT NOT NULL,
  `petugas_id` BIGINT DEFAULT NULL,
  `role_id` BIGINT DEFAULT NULL,
  `name` VARCHAR(150) DEFAULT NULL,
  `username` VARCHAR(100) NOT NULL,
  `email` VARCHAR(150) DEFAULT NULL,
  `password` VARCHAR(255) NOT NULL,
  `status` TINYINT NOT NULL DEFAULT 1,
  `last_login_at` DATETIME DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_akun_username` (`username`),
  UNIQUE KEY `uq_akun_petugas` (`id_petugas`),
  KEY `idx_akun_instansi_status` (`instansi_id`,`status`),
  KEY `idx_akun_email` (`email`),
  KEY `idx_akun_role_id` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `roles` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(80) NOT NULL,
  `name` VARCHAR(120) NOT NULL,
  `scope` VARCHAR(30) NOT NULL DEFAULT 'tenant',
  `description` TEXT DEFAULT NULL,
  `is_system` TINYINT NOT NULL DEFAULT 0,
  `is_active` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_roles_code` (`code`),
  KEY `idx_roles_scope_active` (`scope`,`is_active`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `permissions` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(160) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `module` VARCHAR(80) NOT NULL,
  `action` VARCHAR(50) NOT NULL DEFAULT 'view',
  `description` TEXT DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_permissions_code` (`code`),
  KEY `idx_permissions_module_action` (`module`,`action`)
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

CREATE TABLE IF NOT EXISTS `akun_permission_overrides` (
  `akun_id` BIGINT NOT NULL,
  `permission_id` BIGINT NOT NULL,
  `effect` ENUM('allow','deny') NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`akun_id`,`permission_id`),
  KEY `idx_akun_permission_overrides_permission` (`permission_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `jenis_aplikasi` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `nama_aplikasi` VARCHAR(100) NOT NULL,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jenis_aplikasi_nama` (`nama_aplikasi`),
  KEY `idx_jenis_aplikasi_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `jenis_template` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `nama_jenis_template` VARCHAR(100) NOT NULL,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jenis_template_nama` (`nama_jenis_template`),
  KEY `idx_jenis_template_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `template_messages` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT DEFAULT NULL,
  `id_jenis_aplikasi` BIGINT DEFAULT NULL,
  `jenis_aplikasi_id` BIGINT DEFAULT NULL,
  `id_jenis_template` BIGINT DEFAULT NULL,
  `jenis_template_id` BIGINT DEFAULT NULL,
  `nama_template` VARCHAR(150) NOT NULL,
  `subject` VARCHAR(200) DEFAULT NULL,
  `message` LONGTEXT NOT NULL,
  `body` LONGTEXT DEFAULT NULL,
  `variables` JSON DEFAULT NULL,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_template_instansi_status` (`instansi_id`,`status`),
  KEY `idx_template_jenis_aplikasi` (`id_jenis_aplikasi`),
  KEY `idx_template_jenis_template` (`id_jenis_template`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `reminder_batches` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `created_by` BIGINT DEFAULT NULL,
  `target_mode` VARCHAR(20) NOT NULL DEFAULT 'one',
  `contact_count` INT NOT NULL DEFAULT 0,
  `schedule_start` DATETIME DEFAULT NULL,
  `repeat_count` INT NOT NULL DEFAULT 1,
  `interval_days` INT NOT NULL DEFAULT 1,
  `status` VARCHAR(30) NOT NULL DEFAULT 'queued',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_reminder_batches_instansi_status` (`instansi_id`,`status`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `reminder_batch_contacts` (
  `batch_id` BIGINT NOT NULL,
  `contact_id` BIGINT NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`batch_id`,`contact_id`),
  KEY `idx_reminder_batch_contacts_contact` (`contact_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `reminder` (
  `id_reminder` BIGINT NOT NULL AUTO_INCREMENT,
  `batch_id` BIGINT DEFAULT NULL,
  `id_contact` BIGINT NOT NULL,
  `contact_id` BIGINT DEFAULT NULL,
  `instansi_id` BIGINT NOT NULL,
  `template_message_id` BIGINT DEFAULT NULL,
  `jenis_aplikasi_id` BIGINT DEFAULT NULL,
  `title` VARCHAR(200) DEFAULT NULL,
  `pesan_reminder` LONGTEXT NOT NULL,
  `message` LONGTEXT DEFAULT NULL,
  `channel` VARCHAR(30) DEFAULT 'whatsapp',
  `waktu_kirim_reminder` DATETIME NOT NULL,
  `scheduled_at` DATETIME DEFAULT NULL,
  `status_reminder` VARCHAR(30) NOT NULL DEFAULT 'pending',
  `status` VARCHAR(30) DEFAULT NULL,
  `priority` INT NOT NULL DEFAULT 3,
  `retry_count` INT NOT NULL DEFAULT 0,
  `max_retry` INT NOT NULL DEFAULT 2,
  `last_error` TEXT DEFAULT NULL,
  `phone` VARCHAR(40) DEFAULT NULL,
  `chat_id` VARCHAR(120) DEFAULT NULL,
  `name` VARCHAR(150) DEFAULT NULL,
  `token_instansi` VARCHAR(150) DEFAULT NULL,
  `sent_at` DATETIME DEFAULT NULL,
  `created_by` BIGINT DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL,
  PRIMARY KEY (`id_reminder`),
  KEY `idx_reminder_instansi_status` (`instansi_id`,`status_reminder`),
  KEY `idx_reminder_due` (`status_reminder`,`waktu_kirim_reminder`),
  KEY `idx_reminder_contact` (`id_contact`),
  KEY `idx_reminder_created_at` (`created_at`),
  KEY `idx_reminder_batch` (`batch_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `notification_delivery_logs` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `reminder_id` BIGINT NOT NULL,
  `contact_id` BIGINT DEFAULT NULL,
  `instansi_id` BIGINT NOT NULL,
  `channel` VARCHAR(30) NOT NULL,
  `provider` VARCHAR(80) DEFAULT NULL,
  `target` VARCHAR(150) DEFAULT NULL,
  `destination` VARCHAR(150) DEFAULT NULL,
  `message` LONGTEXT DEFAULT NULL,
  `status` VARCHAR(30) NOT NULL,
  `response_code` VARCHAR(40) DEFAULT NULL,
  `response_body` LONGTEXT DEFAULT NULL,
  `error_message` TEXT DEFAULT NULL,
  `attempt` INT NOT NULL DEFAULT 1,
  `duration_ms` BIGINT NOT NULL DEFAULT 0,
  `sent_at` DATETIME DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_delivery_instansi_status_created` (`instansi_id`,`status`,`created_at`),
  KEY `idx_delivery_reminder` (`reminder_id`),
  KEY `idx_delivery_contact` (`contact_id`),
  KEY `idx_delivery_channel` (`channel`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `audit_logs` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT DEFAULT NULL,
  `instansi_id` BIGINT DEFAULT NULL,
  `module` VARCHAR(80) DEFAULT NULL,
  `action` VARCHAR(180) NOT NULL,
  `description` TEXT DEFAULT NULL,
  `old_value` LONGTEXT DEFAULT NULL,
  `new_value` LONGTEXT DEFAULT NULL,
  `entity` VARCHAR(80) DEFAULT NULL,
  `entity_id` VARCHAR(80) DEFAULT NULL,
  `ip_address` VARCHAR(80) DEFAULT NULL,
  `user_agent` TEXT DEFAULT NULL,
  `request_id` VARCHAR(120) DEFAULT NULL,
  `duration_ms` BIGINT DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_audit_instansi_created` (`instansi_id`,`created_at`),
  KEY `idx_audit_user_created` (`user_id`,`created_at`),
  KEY `idx_audit_entity_action` (`entity`,`action`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `subscription_plans` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(60) NOT NULL,
  `name` VARCHAR(120) NOT NULL,
  `description` TEXT DEFAULT NULL,
  `price_monthly` DECIMAL(14,2) NOT NULL DEFAULT 0,
  `price_yearly` DECIMAL(14,2) NOT NULL DEFAULT 0,
  `price` DECIMAL(14,2) NOT NULL DEFAULT 0,
  `duration_days` INT NOT NULL DEFAULT 30,
  `quota_whatsapp` INT NOT NULL DEFAULT 0,
  `quota_telegram` INT NOT NULL DEFAULT 0,
  `quota_email` INT NOT NULL DEFAULT 0,
  `max_contacts` INT NOT NULL DEFAULT 100,
  `max_users` INT NOT NULL DEFAULT 5,
  `max_petugas` INT NOT NULL DEFAULT 5,
  `max_templates` INT NOT NULL DEFAULT 20,
  `max_reminders_per_month` INT NOT NULL DEFAULT 1000,
  `max_messages_per_day` INT NOT NULL DEFAULT 500,
  `max_whatsapp_messages_per_month` INT NOT NULL DEFAULT 3000,
  `max_telegram_messages_per_month` INT NOT NULL DEFAULT 1000,
  `can_use_whatsapp` TINYINT NOT NULL DEFAULT 1,
  `can_use_telegram` TINYINT NOT NULL DEFAULT 0,
  `can_use_api` TINYINT NOT NULL DEFAULT 0,
  `features` JSON DEFAULT NULL,
  `status` TINYINT NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_subscription_plans_code` (`code`),
  KEY `idx_subscription_plans_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `instansi_subscriptions` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NOT NULL,
  `plan_id` BIGINT NOT NULL,
  `status` ENUM('trial','active','past_due','expired','cancelled') NOT NULL DEFAULT 'trial',
  `start_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `started_at` DATETIME DEFAULT NULL,
  `end_at` DATETIME DEFAULT NULL,
  `expired_at` DATETIME DEFAULT NULL,
  `trial_end_at` DATETIME DEFAULT NULL,
  `last_payment_at` DATETIME DEFAULT NULL,
  `next_billing_at` DATETIME DEFAULT NULL,
  `quota_whatsapp_used` INT NOT NULL DEFAULT 0,
  `quota_telegram_used` INT NOT NULL DEFAULT 0,
  `quota_email_used` INT NOT NULL DEFAULT 0,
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
  `period_ym` CHAR(7) NOT NULL,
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
  UNIQUE KEY `uq_subscription_usages_tenant_period` (`instansi_id`,`period_ym`),
  KEY `idx_subscription_usages_period` (`period_ym`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE IF NOT EXISTS `subscription_payments` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `subscription_id` BIGINT NOT NULL,
  `instansi_id` BIGINT NOT NULL,
  `amount` DECIMAL(14,2) NOT NULL DEFAULT 0,
  `payment_method` VARCHAR(50) NOT NULL DEFAULT 'transfer',
  `payment_status` ENUM('pending','verified','rejected') NOT NULL DEFAULT 'pending',
  `status` VARCHAR(30) DEFAULT NULL,
  `payment_at` DATETIME DEFAULT NULL,
  `proof_file_path` VARCHAR(500) DEFAULT NULL,
  `proof_public_url` VARCHAR(500) DEFAULT NULL,
  `proof_image` VARCHAR(500) DEFAULT NULL,
  `notes` TEXT DEFAULT NULL,
  `note` TEXT DEFAULT NULL,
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
  `setting_key` VARCHAR(120) NOT NULL,
  `setting_value` LONGTEXT DEFAULT NULL CHECK (JSON_VALID(`setting_value`)),
  `value_text` TEXT DEFAULT NULL,
  `is_encrypted` TINYINT NOT NULL DEFAULT 0,
  `type` VARCHAR(40) DEFAULT 'json',
  `group_name` VARCHAR(80) DEFAULT 'general',
  `label` VARCHAR(150) DEFAULT NULL,
  `description` TEXT DEFAULT NULL,
  `is_public` TINYINT NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_app_settings_scope_key` (`instansi_id`,`setting_key`),
  KEY `idx_app_settings_key` (`setting_key`),
  KEY `idx_app_settings_group` (`group_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Ensure required columns exist when migrating old dumps.
CALL `mm_add_column_if_missing`('roles','scope','VARCHAR(30) NOT NULL DEFAULT ''tenant'' AFTER `name`');
CALL `mm_add_column_if_missing`('permissions','action','VARCHAR(50) NOT NULL DEFAULT ''view'' AFTER `module`');
CALL `mm_add_column_if_missing`('contacts','deleted_at','DATETIME DEFAULT NULL AFTER `updated_at`');
CALL `mm_add_column_if_missing`('petugas','deleted_at','DATETIME DEFAULT NULL AFTER `updated_at`');
CALL `mm_add_column_if_missing`('akun','deleted_at','DATETIME DEFAULT NULL AFTER `updated_at`');
CALL `mm_add_column_if_missing`('akun','status','TINYINT NOT NULL DEFAULT 1 AFTER `password`');
CALL `mm_add_column_if_missing`('reminder','retry_count','INT NOT NULL DEFAULT 0 AFTER `priority`');
CALL `mm_add_column_if_missing`('reminder','max_retry','INT NOT NULL DEFAULT 2 AFTER `retry_count`');
CALL `mm_add_column_if_missing`('reminder','last_error','TEXT DEFAULT NULL AFTER `max_retry`');
CALL `mm_add_column_if_missing`('reminder','sent_at','DATETIME DEFAULT NULL AFTER `token_instansi`');
CALL `mm_add_column_if_missing`('notification_delivery_logs','provider','VARCHAR(80) DEFAULT NULL AFTER `channel`');
CALL `mm_add_column_if_missing`('notification_delivery_logs','destination','VARCHAR(150) DEFAULT NULL AFTER `target`');
CALL `mm_add_column_if_missing`('notification_delivery_logs','message','LONGTEXT DEFAULT NULL AFTER `destination`');
CALL `mm_add_column_if_missing`('audit_logs','module','VARCHAR(80) DEFAULT NULL AFTER `instansi_id`');
CALL `mm_add_column_if_missing`('audit_logs','description','TEXT DEFAULT NULL AFTER `action`');
CALL `mm_add_column_if_missing`('audit_logs','old_value','LONGTEXT DEFAULT NULL AFTER `description`');
CALL `mm_add_column_if_missing`('audit_logs','new_value','LONGTEXT DEFAULT NULL AFTER `old_value`');
CALL `mm_add_column_if_missing`('instansi','kode_instansi','VARCHAR(60) DEFAULT NULL AFTER `nama_instansi`');
CALL `mm_add_column_if_missing`('instansi','alamat','TEXT DEFAULT NULL AFTER `alamat_instansi`');
CALL `mm_add_column_if_missing`('instansi','telepon','VARCHAR(40) DEFAULT NULL AFTER `telepon_instansi`');
CALL `mm_add_column_if_missing`('instansi','email','VARCHAR(150) DEFAULT NULL AFTER `telepon`');
CALL `mm_add_column_if_missing`('instansi','logo','VARCHAR(500) DEFAULT NULL AFTER `email`');
CALL `mm_add_column_if_missing`('instansi','deleted_at','DATETIME DEFAULT NULL AFTER `updated_at`');
CALL `mm_add_column_if_missing`('petugas','jabatan','VARCHAR(120) DEFAULT NULL AFTER `nik_petugas`');
CALL `mm_add_column_if_missing`('petugas','no_hp','VARCHAR(40) DEFAULT NULL AFTER `telepon_petugas`');
CALL `mm_add_column_if_missing`('petugas','email','VARCHAR(150) DEFAULT NULL AFTER `no_hp`');
CALL `mm_add_column_if_missing`('petugas','alamat','TEXT DEFAULT NULL AFTER `email`');
CALL `mm_add_column_if_missing`('petugas','status','TINYINT NOT NULL DEFAULT 1 AFTER `status_petugas`');
CALL `mm_add_column_if_missing`('contacts','nama','VARCHAR(150) DEFAULT NULL AFTER `name`');
CALL `mm_add_column_if_missing`('contacts','nomor_whatsapp','VARCHAR(40) DEFAULT NULL AFTER `phone`');
CALL `mm_add_column_if_missing`('contacts','telegram_id','VARCHAR(120) DEFAULT NULL AFTER `chat_id`');
CALL `mm_add_column_if_missing`('contacts','email','VARCHAR(150) DEFAULT NULL AFTER `telegram_id`');
CALL `mm_add_column_if_missing`('contacts','kategori','VARCHAR(100) DEFAULT NULL AFTER `email`');
CALL `mm_add_column_if_missing`('contacts','alamat','TEXT DEFAULT NULL AFTER `kategori`');
CALL `mm_add_column_if_missing`('contacts','catatan','TEXT DEFAULT NULL AFTER `alamat`');
CALL `mm_add_column_if_missing`('akun','petugas_id','BIGINT DEFAULT NULL AFTER `id_petugas`');
CALL `mm_add_column_if_missing`('akun','role_id','BIGINT DEFAULT NULL AFTER `petugas_id`');
CALL `mm_add_column_if_missing`('akun','name','VARCHAR(150) DEFAULT NULL AFTER `role_id`');
CALL `mm_add_column_if_missing`('akun','email','VARCHAR(150) DEFAULT NULL AFTER `username`');
CALL `mm_add_column_if_missing`('akun','last_login_at','DATETIME DEFAULT NULL AFTER `status`');
CALL `mm_add_column_if_missing`('template_messages','jenis_aplikasi_id','BIGINT DEFAULT NULL AFTER `id_jenis_aplikasi`');
CALL `mm_add_column_if_missing`('template_messages','jenis_template_id','BIGINT DEFAULT NULL AFTER `id_jenis_template`');
CALL `mm_add_column_if_missing`('template_messages','subject','VARCHAR(200) DEFAULT NULL AFTER `nama_template`');
CALL `mm_add_column_if_missing`('template_messages','body','LONGTEXT DEFAULT NULL AFTER `message`');
CALL `mm_add_column_if_missing`('template_messages','variables','JSON DEFAULT NULL AFTER `body`');
CALL `mm_add_column_if_missing`('template_messages','deleted_at','DATETIME DEFAULT NULL AFTER `updated_at`');
CALL `mm_add_column_if_missing`('reminder','contact_id','BIGINT DEFAULT NULL AFTER `id_contact`');
CALL `mm_add_column_if_missing`('reminder','template_message_id','BIGINT DEFAULT NULL AFTER `instansi_id`');
CALL `mm_add_column_if_missing`('reminder','jenis_aplikasi_id','BIGINT DEFAULT NULL AFTER `template_message_id`');
CALL `mm_add_column_if_missing`('reminder','title','VARCHAR(200) DEFAULT NULL AFTER `jenis_aplikasi_id`');
CALL `mm_add_column_if_missing`('reminder','message','LONGTEXT DEFAULT NULL AFTER `pesan_reminder`');
CALL `mm_add_column_if_missing`('reminder','channel','VARCHAR(30) DEFAULT ''whatsapp'' AFTER `message`');
CALL `mm_add_column_if_missing`('reminder','scheduled_at','DATETIME DEFAULT NULL AFTER `waktu_kirim_reminder`');
CALL `mm_add_column_if_missing`('reminder','status','VARCHAR(30) DEFAULT NULL AFTER `status_reminder`');
CALL `mm_add_column_if_missing`('reminder','priority','INT NOT NULL DEFAULT 3 AFTER `status`');
CALL `mm_add_column_if_missing`('reminder','created_by','BIGINT DEFAULT NULL AFTER `sent_at`');
CALL `mm_add_column_if_missing`('reminder','deleted_at','DATETIME DEFAULT NULL AFTER `updated_at`');
CALL `mm_add_column_if_missing`('subscription_plans','price','DECIMAL(14,2) NOT NULL DEFAULT 0 AFTER `price_yearly`');
CALL `mm_add_column_if_missing`('subscription_plans','duration_days','INT NOT NULL DEFAULT 30 AFTER `price`');
CALL `mm_add_column_if_missing`('subscription_plans','quota_whatsapp','INT NOT NULL DEFAULT 0 AFTER `duration_days`');
CALL `mm_add_column_if_missing`('subscription_plans','quota_telegram','INT NOT NULL DEFAULT 0 AFTER `quota_whatsapp`');
CALL `mm_add_column_if_missing`('subscription_plans','quota_email','INT NOT NULL DEFAULT 0 AFTER `quota_telegram`');
CALL `mm_add_column_if_missing`('subscription_plans','max_users','INT NOT NULL DEFAULT 5 AFTER `max_contacts`');
CALL `mm_add_column_if_missing`('subscription_plans','max_templates','INT NOT NULL DEFAULT 20 AFTER `max_petugas`');
CALL `mm_add_column_if_missing`('subscription_plans','features','JSON DEFAULT NULL AFTER `can_use_api`');
CALL `mm_add_column_if_missing`('instansi_subscriptions','started_at','DATETIME DEFAULT NULL AFTER `start_at`');
CALL `mm_add_column_if_missing`('instansi_subscriptions','expired_at','DATETIME DEFAULT NULL AFTER `end_at`');
CALL `mm_add_column_if_missing`('instansi_subscriptions','quota_whatsapp_used','INT NOT NULL DEFAULT 0 AFTER `trial_end_at`');
CALL `mm_add_column_if_missing`('instansi_subscriptions','quota_telegram_used','INT NOT NULL DEFAULT 0 AFTER `quota_whatsapp_used`');
CALL `mm_add_column_if_missing`('instansi_subscriptions','quota_email_used','INT NOT NULL DEFAULT 0 AFTER `quota_telegram_used`');
CALL `mm_add_column_if_missing`('subscription_payments','status','VARCHAR(30) DEFAULT NULL AFTER `payment_status`');
CALL `mm_add_column_if_missing`('subscription_payments','proof_image','VARCHAR(500) DEFAULT NULL AFTER `proof_public_url`');
CALL `mm_add_column_if_missing`('subscription_payments','note','TEXT DEFAULT NULL AFTER `notes`');
CALL `mm_add_column_if_missing`('app_settings','type','VARCHAR(40) DEFAULT ''json'' AFTER `is_encrypted`');
CALL `mm_add_column_if_missing`('app_settings','group_name','VARCHAR(80) DEFAULT ''general'' AFTER `type`');
CALL `mm_add_column_if_missing`('app_settings','label','VARCHAR(150) DEFAULT NULL AFTER `group_name`');
CALL `mm_add_column_if_missing`('app_settings','description','TEXT DEFAULT NULL AFTER `label`');
CALL `mm_add_column_if_missing`('app_settings','is_public','TINYINT NOT NULL DEFAULT 0 AFTER `description`');

CALL `mm_add_index_if_missing`('reminder','idx_reminder_due','INDEX `idx_reminder_due` (`status_reminder`,`waktu_kirim_reminder`)');
CALL `mm_add_index_if_missing`('reminder','idx_reminder_instansi_status','INDEX `idx_reminder_instansi_status` (`instansi_id`,`status_reminder`)');
CALL `mm_add_index_if_missing`('notification_delivery_logs','idx_delivery_instansi_status_created','INDEX `idx_delivery_instansi_status_created` (`instansi_id`,`status`,`created_at`)');
CALL `mm_add_index_if_missing`('audit_logs','idx_audit_instansi_created','INDEX `idx_audit_instansi_created` (`instansi_id`,`created_at`)');

INSERT INTO `roles` (`code`,`name`,`scope`,`description`,`is_system`,`is_active`,`created_at`) VALUES
('super_admin','Super Admin','global','Akses penuh semua instansi',1,1,NOW()),
('admin','Admin Instansi','tenant','Mengelola data dalam instansinya',1,1,NOW()),
('petugas','Petugas','tenant','Operator contact, template, dan reminder terbatas',1,1,NOW())
ON DUPLICATE KEY UPDATE `name`=VALUES(`name`), `scope`=VALUES(`scope`), `description`=VALUES(`description`), `is_system`=1, `is_active`=1, `updated_at`=NOW();

INSERT INTO `permissions` (`code`,`name`,`module`,`action`,`description`,`created_at`,`updated_at`) VALUES
('dashboard.view','Lihat Dashboard','dashboard','view','Melihat dashboard summary',NOW(),NOW()),
('instansi.list','List Instansi','instansi','view','Melihat daftar instansi',NOW(),NOW()),('instansi.view','Lihat Instansi','instansi','view','Melihat instansi',NOW(),NOW()),('instansi.detail','Detail Instansi','instansi','view','Detail instansi',NOW(),NOW()),('instansi.create','Tambah Instansi','instansi','create','Tambah instansi',NOW(),NOW()),('instansi.update','Update Instansi','instansi','update','Update instansi',NOW(),NOW()),('instansi.delete','Hapus Instansi','instansi','delete','Hapus instansi',NOW(),NOW()),
('akun.list','List Akun','akun','view','Melihat daftar akun',NOW(),NOW()),('akun.view','Lihat Akun','akun','view','Melihat akun',NOW(),NOW()),('akun.detail','Detail Akun','akun','view','Detail akun',NOW(),NOW()),('akun.create','Tambah Akun','akun','create','Tambah akun',NOW(),NOW()),('akun.update','Update Akun','akun','update','Update akun',NOW(),NOW()),('akun.delete','Hapus Akun','akun','delete','Hapus akun',NOW(),NOW()),('akun.assign_role','Assign Role Akun','akun','update','Assign role akun',NOW(),NOW()),
('petugas.list','List Petugas','petugas','view','Melihat daftar petugas',NOW(),NOW()),('petugas.view','Lihat Petugas','petugas','view','Melihat petugas',NOW(),NOW()),('petugas.detail','Detail Petugas','petugas','view','Detail petugas',NOW(),NOW()),('petugas.create','Tambah Petugas','petugas','create','Tambah petugas',NOW(),NOW()),('petugas.update','Update Petugas','petugas','update','Update petugas',NOW(),NOW()),('petugas.delete','Hapus Petugas','petugas','delete','Hapus petugas',NOW(),NOW()),
('contact.list','List Contact','contacts','view','Melihat daftar kontak',NOW(),NOW()),('contact.detail','Detail Contact','contacts','view','Detail kontak',NOW(),NOW()),('contact.create','Tambah Contact','contacts','create','Tambah kontak',NOW(),NOW()),('contact.update','Update Contact','contacts','update','Update kontak',NOW(),NOW()),('contact.delete','Hapus Contact','contacts','delete','Hapus kontak',NOW(),NOW()),('contacts.view','Lihat Contacts','contacts','view','Melihat contacts',NOW(),NOW()),('contacts.create','Tambah Contacts','contacts','create','Tambah contacts',NOW(),NOW()),('contacts.update','Update Contacts','contacts','update','Update contacts',NOW(),NOW()),('contacts.delete','Hapus Contacts','contacts','delete','Hapus contacts',NOW(),NOW()),('contacts.import','Import Contacts','contacts','import','Import contacts',NOW(),NOW()),('contacts.export','Export Contacts','contacts','export','Export contacts',NOW(),NOW()),
('reminder.list','List Reminder','reminder','view','Melihat reminder',NOW(),NOW()),('reminder.view','Lihat Reminder','reminder','view','Melihat reminder',NOW(),NOW()),('reminder.detail','Detail Reminder','reminder','view','Detail reminder',NOW(),NOW()),('reminder.create','Tambah Reminder','reminder','create','Tambah reminder',NOW(),NOW()),('reminder.update','Update Reminder','reminder','update','Update reminder',NOW(),NOW()),('reminder.delete','Hapus Reminder','reminder','delete','Hapus reminder',NOW(),NOW()),('reminder.cancel','Cancel Reminder','reminder','cancel','Membatalkan reminder pending',NOW(),NOW()),('reminder.retry','Retry Reminder','reminder','retry','Retry reminder gagal',NOW(),NOW()),('reminder.batch','Batch Reminder','reminder','create','Membuat batch reminder',NOW(),NOW()),('reminder.monitor','Monitor Reminder','reminder','view','Monitoring delivery reminder',NOW(),NOW()),('reminder.realtime','Realtime Reminder','reminder','view','Realtime event reminder',NOW(),NOW()),
('template.list','List Template','template','view','Melihat template',NOW(),NOW()),('template.view','Lihat Template','template','view','Melihat template',NOW(),NOW()),('template.detail','Detail Template','template','view','Detail template',NOW(),NOW()),('template.create','Tambah Template','template','create','Tambah template',NOW(),NOW()),('template.update','Update Template','template','update','Update template',NOW(),NOW()),('template.delete','Hapus Template','template','delete','Hapus template',NOW(),NOW()),('template.preview','Preview Template','template','view','Preview template',NOW(),NOW()),
('jenis_aplikasi.list','List Jenis Aplikasi','jenis_aplikasi','view','List jenis aplikasi',NOW(),NOW()),('jenis_aplikasi.detail','Detail Jenis Aplikasi','jenis_aplikasi','view','Detail jenis aplikasi',NOW(),NOW()),('jenis_aplikasi.create','Tambah Jenis Aplikasi','jenis_aplikasi','create','Tambah jenis aplikasi',NOW(),NOW()),('jenis_aplikasi.update','Update Jenis Aplikasi','jenis_aplikasi','update','Update jenis aplikasi',NOW(),NOW()),('jenis_aplikasi.delete','Hapus Jenis Aplikasi','jenis_aplikasi','delete','Hapus jenis aplikasi',NOW(),NOW()),
('jenis_template.list','List Jenis Template','jenis_template','view','List jenis template',NOW(),NOW()),('jenis_template.detail','Detail Jenis Template','jenis_template','view','Detail jenis template',NOW(),NOW()),('jenis_template.create','Tambah Jenis Template','jenis_template','create','Tambah jenis template',NOW(),NOW()),('jenis_template.update','Update Jenis Template','jenis_template','update','Update jenis template',NOW(),NOW()),('jenis_template.delete','Hapus Jenis Template','jenis_template','delete','Hapus jenis template',NOW(),NOW()),
('subscription.list','List Subscription','subscription','view','List subscription',NOW(),NOW()),('subscription.view','Lihat Subscription','subscription','view','Lihat subscription',NOW(),NOW()),('subscription.detail','Detail Subscription','subscription','view','Detail subscription',NOW(),NOW()),('subscription.create','Tambah Subscription','subscription','create','Tambah subscription',NOW(),NOW()),('subscription.update','Update Subscription','subscription','update','Update subscription',NOW(),NOW()),('subscription.delete','Hapus Subscription','subscription','delete','Hapus subscription',NOW(),NOW()),('subscription.verify_payment','Verifikasi Payment','subscription','verify','Verifikasi payment subscription',NOW(),NOW()),('subscription.assign','Assign Subscription','subscription','update','Assign subscription tenant',NOW(),NOW()),('subscription.plan.create','Tambah Plan','subscription','create','Tambah plan',NOW(),NOW()),('subscription.plan.update','Update Plan','subscription','update','Update plan',NOW(),NOW()),('subscription.plan.delete','Hapus Plan','subscription','delete','Hapus plan',NOW(),NOW()),('subscription.payment.list','List Payment','subscription','view','List payment',NOW(),NOW()),('subscription.payment.upload','Upload Payment','subscription','create','Upload bukti payment',NOW(),NOW()),('subscription.payment.verify','Verify Payment','subscription','verify','Verify payment',NOW(),NOW()),
('payment.view','Lihat Payment','payment','view','Lihat payment',NOW(),NOW()),('payment.create','Tambah Payment','payment','create','Tambah payment',NOW(),NOW()),('payment.update','Update Payment','payment','update','Update payment',NOW(),NOW()),('payment.verify','Verify Payment','payment','verify','Verify payment',NOW(),NOW()),('payment.reject','Reject Payment','payment','reject','Reject payment',NOW(),NOW()),
('role.list','List Role','role','view','List role',NOW(),NOW()),('role.view','Lihat Role','role','view','Lihat role',NOW(),NOW()),('role.detail','Detail Role','role','view','Detail role',NOW(),NOW()),('role.create','Tambah Role','role','create','Tambah role',NOW(),NOW()),('role.update','Update Role','role','update','Update role',NOW(),NOW()),('role.delete','Hapus Role','role','delete','Hapus role',NOW(),NOW()),('role.assign_permission','Assign Permission','role','update','Assign permission role',NOW(),NOW()),
('permission.view','Lihat Permission','permission','view','Lihat permission',NOW(),NOW()),('permission.assign','Assign Permission','permission','assign','Assign permission',NOW(),NOW()),
('settings.list','List Settings','settings','view','List settings',NOW(),NOW()),('settings.view','Lihat Settings','settings','view','Lihat settings',NOW(),NOW()),('settings.update','Update Settings','settings','update','Update settings',NOW(),NOW()),
('audit_logs.view','Lihat Audit Logs','audit_logs','view','Lihat audit logs',NOW(),NOW()),('delivery_logs.view','Lihat Delivery Logs','delivery_logs','view','Lihat delivery logs',NOW(),NOW()),('delivery_logs.retry','Retry Delivery Logs','delivery_logs','retry','Retry delivery failed',NOW(),NOW()),('system_status.view','Lihat System Status','system_status','view','Lihat system status',NOW(),NOW())
ON DUPLICATE KEY UPDATE `name`=VALUES(`name`), `module`=VALUES(`module`), `action`=VALUES(`action`), `description`=VALUES(`description`), `updated_at`=NOW();

INSERT INTO `subscription_plans` (`code`,`name`,`description`,`price_monthly`,`price_yearly`,`price`,`duration_days`,`quota_whatsapp`,`quota_telegram`,`quota_email`,`max_contacts`,`max_users`,`max_petugas`,`max_templates`,`max_reminders_per_month`,`max_messages_per_day`,`max_whatsapp_messages_per_month`,`max_telegram_messages_per_month`,`can_use_whatsapp`,`can_use_telegram`,`can_use_api`,`features`,`status`,`created_at`) VALUES
('free','Free','Starter untuk uji coba instansi kecil',0,0,0,30,300,0,0,100,3,3,10,500,100,300,0,1,0,0,JSON_ARRAY('Dashboard','Contact','Reminder basic'),1,NOW()),
('basic','Basic','Operasional rutin satu instansi',49000,490000,49000,30,1500,500,0,1000,10,10,30,10000,500,1500,500,1,1,0,JSON_ARRAY('Reminder','Template','Delivery log'),1,NOW()),
('pro','Pro','Quota besar dengan monitoring dan role permission lengkap',99000,990000,99000,30,6000,3000,0,5000,25,25,100,50000,3000,6000,3000,1,1,0,JSON_ARRAY('Reminder batch','Realtime','Audit log'),1,NOW()),
('enterprise','Enterprise','Multi-cabang, integrasi API, dan quota tinggi',0,0,0,365,100000,50000,100000,100000,500,500,1000,1000000,50000,100000,50000,1,1,1,JSON_ARRAY('API','Dedicated support','Custom integration'),1,NOW())
ON DUPLICATE KEY UPDATE `name`=VALUES(`name`),`description`=VALUES(`description`),`price_monthly`=VALUES(`price_monthly`),`price_yearly`=VALUES(`price_yearly`),`price`=VALUES(`price`),`duration_days`=VALUES(`duration_days`),`quota_whatsapp`=VALUES(`quota_whatsapp`),`quota_telegram`=VALUES(`quota_telegram`),`quota_email`=VALUES(`quota_email`),`max_contacts`=VALUES(`max_contacts`),`max_users`=VALUES(`max_users`),`max_petugas`=VALUES(`max_petugas`),`max_templates`=VALUES(`max_templates`),`max_reminders_per_month`=VALUES(`max_reminders_per_month`),`max_messages_per_day`=VALUES(`max_messages_per_day`),`max_whatsapp_messages_per_month`=VALUES(`max_whatsapp_messages_per_month`),`max_telegram_messages_per_month`=VALUES(`max_telegram_messages_per_month`),`can_use_whatsapp`=VALUES(`can_use_whatsapp`),`can_use_telegram`=VALUES(`can_use_telegram`),`can_use_api`=VALUES(`can_use_api`),`features`=VALUES(`features`),`status`=1,`updated_at`=NOW();

INSERT INTO `jenis_aplikasi` (`nama_aplikasi`,`status`,`created_at`) VALUES ('WhatsApp',1,NOW()),('Telegram',1,NOW()),('Email',1,NOW())
ON DUPLICATE KEY UPDATE `status`=1, `updated_at`=NOW();
INSERT INTO `jenis_template` (`nama_jenis_template`,`status`,`created_at`) VALUES ('Reminder',1,NOW()),('Promo',1,NOW()),('Informasi',1,NOW()),('Tagihan',1,NOW()),('Jadwal',1,NOW()),('Custom',1,NOW())
ON DUPLICATE KEY UPDATE `status`=1, `updated_at`=NOW();

DROP PROCEDURE IF EXISTS `mm_upsert_global_setting`;
DELIMITER //
CREATE PROCEDURE `mm_upsert_global_setting`(IN p_key VARCHAR(120), IN p_value LONGTEXT, IN p_group VARCHAR(80), IN p_label VARCHAR(150), IN p_public TINYINT)
BEGIN
  IF EXISTS (SELECT 1 FROM `app_settings` WHERE `instansi_id` IS NULL AND `setting_key` = p_key LIMIT 1) THEN
    UPDATE `app_settings` SET `setting_value`=p_value, `group_name`=p_group, `label`=p_label, `is_public`=p_public, `updated_at`=NOW()
    WHERE `instansi_id` IS NULL AND `setting_key` = p_key;
  ELSE
    INSERT INTO `app_settings` (`instansi_id`,`setting_key`,`setting_value`,`value_text`,`is_encrypted`,`type`,`group_name`,`label`,`is_public`,`created_at`)
    VALUES (NULL,p_key,p_value,NULL,0,'json',p_group,p_label,p_public,NOW());
  END IF;
END//
DELIMITER ;

CALL `mm_upsert_global_setting`('app_general', JSON_OBJECT('app_name','Manajemen Message','timezone','Asia/Jakarta','app_mode','normal'), 'general', 'General Application', 1);
CALL `mm_upsert_global_setting`('send_window', JSON_OBJECT('start','06:30','end','21:00','timezone','Asia/Jakarta'), 'worker', 'Window Pengiriman', 0);
CALL `mm_upsert_global_setting`('worker', JSON_OBJECT('enabled',true,'interval_seconds',30,'max_retry',2), 'worker', 'Worker Reminder', 0);
CALL `mm_upsert_global_setting`('rate_limit', JSON_OBJECT('whatsapp_per_second',1,'telegram_per_second',3,'batch_size',100), 'worker', 'Rate Limit Channel', 0);
CALL `mm_upsert_global_setting`('reminder_policy', JSON_OBJECT('auto_generate_count',1,'default_interval_days',1,'max_retry',2,'skip_past_date',true), 'worker', 'Reminder Policy', 0);
CALL `mm_upsert_global_setting`('whatsapp', JSON_OBJECT('enabled',false,'provider','','api_url','','token',''), 'whatsapp', 'WhatsApp Provider', 0);
CALL `mm_upsert_global_setting`('telegram', JSON_OBJECT('enabled',false,'bot_token','','chat_id',''), 'telegram', 'Telegram Provider', 0);
CALL `mm_upsert_global_setting`('billing_policy', JSON_OBJECT('grace_days',3,'expire_check_enabled',true,'block_when_expired',true,'quota_behavior','block'), 'subscription', 'Billing Policy', 0);
CALL `mm_upsert_global_setting`('storage', JSON_OBJECT('provider','local','base_path','./storage','public_base_url','/storage','max_file_size_mb',5,'allowed_extensions',JSON_ARRAY('.jpg','.jpeg','.png','.pdf','.webp')), 'general', 'Storage', 0);
CALL `mm_upsert_global_setting`('app_mode', JSON_OBJECT('mode','normal','message','Aplikasi sedang maintenance. Silakan coba kembali beberapa saat lagi.','allow_login',true,'allow_write',true), 'maintenance', 'Application Mode', 1);
CALL `mm_upsert_global_setting`('app_contact', JSON_OBJECT('whatsapp_number','6280000000000','whatsapp_message','Halo Admin, saya ingin bertanya tentang langganan aplikasi.'), 'general', 'Contact Support', 1);
DROP PROCEDURE IF EXISTS `mm_upsert_global_setting`;

-- Default tenant + super admin seed. Password default: admin123. Ganti segera sebelum production.
INSERT INTO `instansi` (`id`,`nama_instansi`,`kode_instansi`,`token_instansi`,`status`,`created_at`) VALUES (1,'Super Admin Workspace','SUPER','SUPER',1,NOW())
ON DUPLICATE KEY UPDATE `nama_instansi`=VALUES(`nama_instansi`), `status`=1, `updated_at`=NOW();
INSERT INTO `petugas` (`id`,`instansi_id`,`nama_petugas`,`nik_petugas`,`telepon_petugas`,`status_petugas`,`status`,`created_at`) VALUES (1,1,'Super Admin','SUPER-001','6280000000000',1,1,NOW())
ON DUPLICATE KEY UPDATE `nama_petugas`=VALUES(`nama_petugas`), `status_petugas`=1, `status`=1, `updated_at`=NOW();
INSERT INTO `akun` (`id`,`instansi_id`,`id_petugas`,`petugas_id`,`name`,`username`,`email`,`password`,`status`,`created_at`) VALUES (1,1,1,1,'Super Admin','admin','admin@example.test','$2a$10$cp5qwTo7yc/P.P32M.bhl.uDYDfQOc47/qMQNdjxSnXrtVTnzMoyG',1,NOW())
ON DUPLICATE KEY UPDATE `instansi_id`=VALUES(`instansi_id`), `id_petugas`=VALUES(`id_petugas`), `petugas_id`=VALUES(`petugas_id`), `name`=VALUES(`name`), `status`=1, `updated_at`=NOW();

INSERT IGNORE INTO `akun_role_assignments` (`akun_id`,`role_id`,`created_at`)
SELECT 1, r.id, NOW() FROM `roles` r WHERE r.code='super_admin';

INSERT IGNORE INTO `role_permissions` (`role_id`,`permission_id`,`created_at`)
SELECT r.id, p.id, NOW() FROM `roles` r JOIN `permissions` p WHERE r.code='super_admin';

INSERT IGNORE INTO `role_permissions` (`role_id`,`permission_id`,`created_at`)
SELECT r.id, p.id, NOW()
FROM `roles` r JOIN `permissions` p ON p.code IN (
  'dashboard.view','petugas.list','petugas.view','petugas.detail','petugas.create','petugas.update','petugas.delete',
  'contact.list','contact.detail','contact.create','contact.update','contact.delete','contacts.view','contacts.create','contacts.update','contacts.delete','contacts.import','contacts.export',
  'reminder.list','reminder.view','reminder.detail','reminder.create','reminder.update','reminder.delete','reminder.cancel','reminder.retry','reminder.batch','reminder.monitor','reminder.realtime',
  'template.list','template.view','template.detail','template.create','template.update','template.delete','template.preview',
  'jenis_aplikasi.list','jenis_template.list','jenis_template.detail','subscription.detail','subscription.payment.upload','settings.list','settings.view','audit_logs.view','delivery_logs.view','system_status.view'
) WHERE r.code='admin';

INSERT IGNORE INTO `role_permissions` (`role_id`,`permission_id`,`created_at`)
SELECT r.id, p.id, NOW()
FROM `roles` r JOIN `permissions` p ON p.code IN (
  'dashboard.view','contact.list','contact.detail','contact.create','contact.update','contacts.view','contacts.create','contacts.update',
  'reminder.list','reminder.view','reminder.detail','reminder.create','template.list','template.view','template.preview','delivery_logs.view','reminder.realtime'
) WHERE r.code='petugas';

-- Auto assign free plan to every instansi without subscription.
INSERT INTO `instansi_subscriptions` (`instansi_id`,`plan_id`,`status`,`start_at`,`started_at`,`end_at`,`expired_at`,`notes`,`created_at`)
SELECT i.id, p.id, 'active', NOW(), NOW(), DATE_ADD(NOW(), INTERVAL 30 DAY), DATE_ADD(NOW(), INTERVAL 30 DAY), 'Auto assigned by SaaS premium migration', NOW()
FROM `instansi` i JOIN `subscription_plans` p ON p.code='free'
WHERE NOT EXISTS (SELECT 1 FROM `instansi_subscriptions` s WHERE s.instansi_id=i.id);

-- Compatibility views for prompt-friendly names.
DROP VIEW IF EXISTS `delivery_logs`;
CREATE VIEW `delivery_logs` AS
SELECT id, reminder_id, contact_id, instansi_id, channel, provider, COALESCE(destination,target) AS destination, message, status, attempt, error_message, sent_at, created_at
FROM `notification_delivery_logs`;

DROP VIEW IF EXISTS `settings`;
CREATE VIEW `settings` AS
SELECT id, setting_key AS `key`, setting_value AS `value`, type, group_name, label, description, is_public, created_at, updated_at
FROM `app_settings`;

DROP VIEW IF EXISTS `payments`;
CREATE VIEW `payments` AS
SELECT id, instansi_id, subscription_id, amount, payment_method, COALESCE(proof_image,proof_public_url,proof_file_path) AS proof_image, COALESCE(status,payment_status) AS status, verified_by, verified_at, COALESCE(note,notes) AS note, created_at, updated_at
FROM `subscription_payments`;

DROP VIEW IF EXISTS `subscriptions`;
CREATE VIEW `subscriptions` AS
SELECT id, instansi_id, plan_id, status, COALESCE(started_at,start_at) AS started_at, COALESCE(expired_at,end_at) AS expired_at, quota_whatsapp_used, quota_telegram_used, quota_email_used, created_at, updated_at
FROM `instansi_subscriptions`;

DROP PROCEDURE IF EXISTS `mm_add_column_if_missing`;
DROP PROCEDURE IF EXISTS `mm_add_index_if_missing`;
SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS;
