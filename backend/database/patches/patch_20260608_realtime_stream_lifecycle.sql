CREATE DATABASE IF NOT EXISTS `manajemen_message` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
USE `manajemen_message`;

DROP PROCEDURE IF EXISTS `sp_patch_realtime_stream_lifecycle_20260608`;
DELIMITER //
CREATE PROCEDURE `sp_patch_realtime_stream_lifecycle_20260608`()
BEGIN
  DECLARE v_setting_id BIGINT DEFAULT NULL;
  DECLARE v_table_exists INT DEFAULT 0;

  SELECT COUNT(*) INTO v_table_exists
  FROM information_schema.TABLES
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'app_settings';

  IF v_table_exists > 0 THEN
    SELECT `id` INTO v_setting_id
    FROM `app_settings`
    WHERE `instansi_id` IS NULL AND `setting_key` = 'realtime'
    ORDER BY `id` ASC
    LIMIT 1;

    IF v_setting_id IS NULL THEN
      INSERT INTO `app_settings`
        (`instansi_id`, `setting_key`, `setting_value`, `value_text`, `is_encrypted`, `created_at`, `updated_at`)
      VALUES
        (NULL, 'realtime',
         '{"enabled":true,"mode":"instant","transport":"sse","debounce_ms":0,"fallback_polling_ms":60000,"coalesce_while_fetching":true,"single_connection_per_tab":true,"preflight_enabled":true,"manual_reconnect":true,"reconnect_min_ms":2000,"reconnect_max_ms":60000}',
         'Realtime stream lifecycle fix: SSE tetap terbuka, refresh instant saat event masuk, reconnect manual, fallback polling hanya saat stream putus.',
         0, NOW(), NOW());
    ELSE
      UPDATE `app_settings`
      SET `setting_value` = '{"enabled":true,"mode":"instant","transport":"sse","debounce_ms":0,"fallback_polling_ms":60000,"coalesce_while_fetching":true,"single_connection_per_tab":true,"preflight_enabled":true,"manual_reconnect":true,"reconnect_min_ms":2000,"reconnect_max_ms":60000}',
          `value_text` = 'Realtime stream lifecycle fix: SSE tetap terbuka, refresh instant saat event masuk, reconnect manual, fallback polling hanya saat stream putus.',
          `updated_at` = NOW()
      WHERE `id` = v_setting_id;
    END IF;
  END IF;
END//
DELIMITER ;

CALL `sp_patch_realtime_stream_lifecycle_20260608`();
DROP PROCEDURE IF EXISTS `sp_patch_realtime_stream_lifecycle_20260608`;
