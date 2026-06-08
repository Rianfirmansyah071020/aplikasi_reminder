-- Patch: Default chat-style message policy for safe WhatsApp/broadcast delivery
-- Date: 2026-06-08
-- Purpose:
-- 1) Add/update global message_policy setting used by backend worker.
-- 2) Keep message format conversational-professional and reduce spam-like patterns.
--
-- Usage:
--   mysql -u root -p < database/patches/patch_20260608_message_policy_chat_template.sql

CREATE TABLE IF NOT EXISTS `app_settings` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `instansi_id` BIGINT NULL,
  `setting_key` VARCHAR(100) NOT NULL,
  `setting_value` JSON NULL,
  `value_text` TEXT NULL,
  `is_encrypted` TINYINT(1) NOT NULL DEFAULT 0,
  `created_at` DATETIME NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_app_settings_key` (`setting_key`),
  KEY `idx_app_settings_instansi_key` (`instansi_id`, `setting_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

SET @message_policy_value = JSON_OBJECT(
  'safe_mode', true,
  'max_chars', 900,
  'max_links', 1,
  'max_repeated_char', 3,
  'append_opt_out_note', true,
  'opt_out_text', 'Jika pesan ini tidak relevan, balas STOP agar kami dapat meninjau kembali daftar penerima.',
  'collapse_whitespace', true,
  'soften_spammy_language', true
);

INSERT INTO `app_settings` (`instansi_id`, `setting_key`, `setting_value`, `value_text`, `is_encrypted`, `created_at`)
SELECT NULL,
       'message_policy',
       @message_policy_value,
       'Kebijakan format pesan chat massal agar lebih natural dan mengurangi risiko dianggap spam.',
       0,
       NOW()
WHERE NOT EXISTS (
  SELECT 1 FROM `app_settings` WHERE `instansi_id` IS NULL AND `setting_key` = 'message_policy'
);

UPDATE `app_settings`
SET `setting_value` = @message_policy_value,
    `value_text` = 'Kebijakan format pesan chat massal agar lebih natural dan mengurangi risiko dianggap spam.',
    `updated_at` = NOW()
WHERE `instansi_id` IS NULL
  AND `setting_key` = 'message_policy';
