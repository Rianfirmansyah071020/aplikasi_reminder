-- Patch 2026-06-08: instant realtime dengan SSE event-driven.
-- Aman dijalankan berulang. Global app_settings memakai UPDATE + INSERT WHERE NOT EXISTS
-- karena UNIQUE KEY dengan instansi_id NULL pada MySQL/MariaDB tetap dapat menyimpan duplikasi NULL.

CREATE DATABASE IF NOT EXISTS manajemen_message CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE manajemen_message;

CREATE TABLE IF NOT EXISTS app_settings (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  instansi_id BIGINT UNSIGNED NULL,
  setting_key VARCHAR(100) NOT NULL,
  setting_value JSON NULL,
  value_text TEXT NULL,
  is_encrypted TINYINT(1) NOT NULL DEFAULT 0,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_app_settings_scope_key (instansi_id, setting_key),
  KEY idx_app_settings_key (setting_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Setting realtime terbaik: instant SSE.
-- debounce_ms = 0 berarti frontend melakukan refetch langsung setelah menerima event perubahan.
-- coalesce_while_fetching = true mencegah request refresh bertumpuk ketika event datang beruntun.
UPDATE app_settings
SET
  setting_value = JSON_OBJECT(
    'enabled', TRUE,
    'mode', 'instant',
    'debounce_ms', 0,
    'fallback_polling_ms', 60000,
    'coalesce_while_fetching', TRUE
  ),
  value_text = 'Instant realtime via SSE. Data direfresh langsung saat event perubahan diterima; fallback polling hanya aktif saat SSE putus.',
  updated_at = NOW()
WHERE instansi_id IS NULL AND setting_key = 'realtime';

INSERT INTO app_settings (instansi_id, setting_key, setting_value, value_text, is_encrypted, created_at, updated_at)
SELECT
  NULL,
  'realtime',
  JSON_OBJECT(
    'enabled', TRUE,
    'mode', 'instant',
    'debounce_ms', 0,
    'fallback_polling_ms', 60000,
    'coalesce_while_fetching', TRUE
  ),
  'Instant realtime via SSE. Data direfresh langsung saat event perubahan diterima; fallback polling hanya aktif saat SSE putus.',
  0,
  NOW(),
  NOW()
WHERE NOT EXISTS (
  SELECT 1 FROM app_settings WHERE instansi_id IS NULL AND setting_key = 'realtime' LIMIT 1
);
