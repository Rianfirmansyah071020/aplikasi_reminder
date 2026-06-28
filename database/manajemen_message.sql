-- --------------------------------------------------------
-- Host:                         127.0.0.1
-- Server version:               10.4.32-MariaDB - mariadb.org binary distribution
-- Server OS:                    Win64
-- HeidiSQL Version:             12.15.0.7171
-- --------------------------------------------------------

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET NAMES utf8 */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

-- Dumping structure for table manajemen_message.akun
CREATE TABLE IF NOT EXISTS `akun` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) NOT NULL,
  `id_petugas` bigint(20) NOT NULL,
  `username` varchar(100) NOT NULL,
  `password` varchar(255) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_akun_username` (`username`),
  UNIQUE KEY `uq_akun_petugas` (`id_petugas`),
  UNIQUE KEY `uk_akun_username` (`username`),
  KEY `idx_akun_instansi` (`instansi_id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.akun: ~4 rows (approximately)
INSERT INTO `akun` (`id`, `instansi_id`, `id_petugas`, `username`, `password`, `created_at`, `updated_at`) VALUES
	(1, 1, 1, 'admin', '$2a$10$.7uhOjQZvw24aS/J3giCoewmNN0N9T4EVH5NGQ9on5HV4knjeUBEi', '2026-05-11 20:47:01', '2026-06-05 14:35:42'),
	(2, 2, 2, 'silvi', '$2a$10$lEQajdwQpQeugSAdefYUr.1LYNulHRS4NU6qBYkuj8MsA46UxuJDa', '2026-05-12 09:16:51', '2026-06-06 12:20:57'),
	(3, 3, 3, '1111', '$2a$14$EvGA/lJWQpscICzcTwM6TeZleTcEoCUyL7EL7zh/bZ342pizygbLy', '2026-06-05 23:01:01', '2026-06-06 09:06:07'),
	(4, 2, 4, '11111', '$2a$10$LfcLSuzAFNP55VeZoRufRe8CevJYoAgI3kDrhVKuRY8JmGtkdds6e', '2026-06-06 09:49:00', '2026-06-06 12:17:03');

-- Dumping structure for table manajemen_message.akun_permission_overrides
CREATE TABLE IF NOT EXISTS `akun_permission_overrides` (
  `akun_id` bigint(20) NOT NULL,
  `permission_id` bigint(20) NOT NULL,
  `effect` enum('allow','deny') NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`akun_id`,`permission_id`),
  KEY `fk_akun_permission_overrides_permission` (`permission_id`),
  CONSTRAINT `fk_akun_permission_overrides_akun` FOREIGN KEY (`akun_id`) REFERENCES `akun` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_akun_permission_overrides_permission` FOREIGN KEY (`permission_id`) REFERENCES `permissions` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.akun_permission_overrides: ~0 rows (approximately)

-- Dumping structure for table manajemen_message.akun_role_assignments
CREATE TABLE IF NOT EXISTS `akun_role_assignments` (
  `akun_id` bigint(20) NOT NULL,
  `role_id` bigint(20) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`akun_id`,`role_id`),
  KEY `idx_akun_role_assignments_role` (`role_id`),
  CONSTRAINT `fk_akun_role_assignments_akun` FOREIGN KEY (`akun_id`) REFERENCES `akun` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_akun_role_assignments_role` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.akun_role_assignments: ~7 rows (approximately)
INSERT INTO `akun_role_assignments` (`akun_id`, `role_id`, `created_at`) VALUES
	(1, 1, '2026-06-06 09:28:45'),
	(1, 2, '2026-06-06 09:28:45'),
	(1, 3, '2026-06-06 09:28:45'),
	(1, 4, '2026-06-06 09:28:45'),
	(1, 5, '2026-06-06 09:28:45'),
	(2, 2, '2026-06-06 12:20:57'),
	(3, 2, '2026-06-06 09:06:07'),
	(4, 2, '2026-06-06 09:49:00');

-- Dumping structure for table manajemen_message.app_settings
CREATE TABLE IF NOT EXISTS `app_settings` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) DEFAULT NULL COMMENT 'NULL = global default, isi = override instansi',
  `setting_key` varchar(100) NOT NULL,
  `setting_value` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`setting_value`)),
  `value_text` text DEFAULT NULL,
  `is_encrypted` tinyint(4) NOT NULL DEFAULT 0,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_app_settings_scope_key` (`instansi_id`,`setting_key`),
  KEY `idx_app_settings_key` (`setting_key`),
  KEY `idx_app_settings_scope_key_lookup` (`setting_key`,`instansi_id`),
  CONSTRAINT `fk_app_settings_instansi` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB AUTO_INCREMENT=11 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.app_settings: ~10 rows (approximately)
INSERT INTO `app_settings` (`id`, `instansi_id`, `setting_key`, `setting_value`, `value_text`, `is_encrypted`, `created_at`, `updated_at`) VALUES
	(1, NULL, 'send_window', '{\n  "start": "06:00",\n  "end": "21:00",\n  "timezone": "Asia/Jakarta"\n}', 'Mengatur window pengiriman worker reminder.', 0, '2026-06-05 14:32:51', '2026-06-06 12:08:13'),
	(2, NULL, 'rate_limit', '{\n  "whatsapp_per_second": 3,\n  "telegram_per_second": 1,\n  "batch_size": 100\n}', 'Mengatur jumlah pengiriman per detik dan ukuran batch pending reminder.', 0, '2026-06-05 14:32:51', '2026-06-08 09:46:01'),
	(3, NULL, 'reminder_policy', '{\n  "auto_generate_count": 4,\n  "default_interval_days": 1\n}', 'Jumlah reminder otomatis saat create reminder. 1 = hanya satu data; 4 = pola H-3 sampai H.', 0, '2026-06-05 14:32:51', '2026-06-06 12:10:40'),
	(4, NULL, 'pagination', '{"default_limit": 10, "max_limit": 100}', NULL, 0, '2026-06-05 14:32:51', '2026-06-05 14:32:51'),
	(5, NULL, 'billing_policy', '{"grace_days": 3, "expire_check_enabled": true, "block_when_expired": true}', 'Masa tenggang pembayaran dan blokir akses subscription expired.', 0, '2026-06-05 21:31:19', '2026-06-05 15:22:26'),
	(6, NULL, 'storage', '{"provider": "local", "base_path": "./storage", "public_base_url": "/storage", "max_file_size_mb": 5, "allowed_extensions": [".jpg", ".jpeg", ".png", ".pdf", ".webp"]}', 'Storage upload. Gunakan public_base_url absolut pada production, contoh https://api.domain.com/storage.', 0, '2026-06-05 21:31:19', '2026-06-05 15:22:26'),
	(7, NULL, 'app_mode', '{"mode": "normal", "message": "Aplikasi sedang maintenance. Silakan coba kembali beberapa saat lagi.", "allow_login": true, "allow_write": true}', 'Mode aplikasi benar-benar diterapkan middleware: normal, maintenance, read_only.', 0, '2026-06-05 21:31:19', '2026-06-05 15:22:26'),
	(8, NULL, 'app_contact', '{\n  "whatsapp_number": "085364060618",\n  "whatsapp_message": "Halo Admin, saya ingin bertanya tentang langganan aplikasi."\n}', 'Nomor WhatsApp aplikasi, terpisah dari nomor WhatsApp instansi.', 0, '2026-06-05 21:31:19', '2026-06-05 22:30:14'),
	(9, NULL, 'realtime', '{"enabled":true,"mode":"instant","transport":"sse","debounce_ms":0,"fallback_polling_ms":60000,"coalesce_while_fetching":true,"single_connection_per_tab":true,"preflight_enabled":true,"manual_reconnect":true,"reconnect_min_ms":2000,"reconnect_max_ms":60000}', 'Realtime stream lifecycle fix: SSE tetap terbuka, refresh instant saat event masuk, reconnect manual, fallback polling hanya saat stream putus.', 0, '2026-06-08 10:50:54', '2026-06-08 11:16:48'),
	(10, NULL, 'message_policy', '{"safe_mode": true, "max_chars": 900, "max_links": 1, "max_repeated_char": 3, "append_opt_out_note": true, "opt_out_text": "Jika pesan ini tidak relevan, balas STOP agar kami dapat meninjau kembali daftar penerima.", "collapse_whitespace": true, "soften_spammy_language": true}', 'Kebijakan format pesan chat massal agar lebih natural dan mengurangi risiko dianggap spam.', 0, '2026-06-08 11:52:00', '2026-06-08 11:52:00');

-- Dumping structure for table manajemen_message.audit_logs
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
) ENGINE=InnoDB AUTO_INCREMENT=77 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.audit_logs: ~76 rows (approximately)
INSERT INTO `audit_logs` (`id`, `instansi_id`, `user_id`, `action`, `entity`, `entity_id`, `old_value`, `new_value`, `ip_address`, `user_agent`, `request_id`, `duration_ms`, `created_at`) VALUES
	(1, 1, 1, 'put /api/akun/2', 'akun', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36', '15ee95a1-ecfb-47b3-91e6-6001a8161794', 29, '2026-06-05 16:37:27'),
	(2, 1, 1, 'delete /api/contact/5', 'contact', '5', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36', '26ee95a1-ecfb-47b3-91e6-6001a8161794', 11, '2026-06-05 16:39:01'),
	(3, 1, 1, 'put /api/access/account-roles/1', 'access', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36', '42ee95a1-ecfb-47b3-91e6-6001a8161794', 14, '2026-06-05 16:41:51'),
	(4, 1, 1, 'put /api/subscription/1', 'subscription', '1', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '20055f3f-9469-42ca-9062-bbcb5ca802a8', 10, '2026-06-05 21:38:06'),
	(5, 1, 1, 'post /api/settings', 'settings', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '46055f3f-9469-42ca-9062-bbcb5ca802a8', 12, '2026-06-05 21:41:31'),
	(6, 1, 1, 'post /api/subscription/1/payment-proof', 'subscription', '1', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '8eb0c652-35dd-45db-9f55-c8e0407bfd2a', 26, '2026-06-05 22:26:04'),
	(7, 1, 1, 'post /api/settings', 'settings', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '1eb1c652-35dd-45db-9f55-c8e0407bfd2a', 11, '2026-06-05 22:30:14'),
	(8, 1, 1, 'post /api/subscription/payments/2/verify', 'subscription', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'ee9a3088-7d00-4dca-8764-0a390c05603a', 14, '2026-06-05 23:01:31'),
	(9, 1, 1, 'post /api/subscription/payments/2/verify', 'subscription', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'f69a3088-7d00-4dca-8764-0a390c05603a', 11, '2026-06-05 23:01:54'),
	(10, 1, 1, 'delete /api/jenis_template/2', 'jenis_template', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '239b3088-7d00-4dca-8764-0a390c05603a', 11, '2026-06-05 23:06:11'),
	(11, 1, 1, 'post /api/jenis_template', 'jenis_template', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '78639c7e-a4c4-483f-a238-cd93ed3e3b58', 12, '2026-06-05 23:37:55'),
	(12, 1, 1, 'delete /api/jenis_template/4', 'jenis_template', '4', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '7c639c7e-a4c4-483f-a238-cd93ed3e3b58', 11, '2026-06-05 23:37:58'),
	(13, 1, 1, 'post /api/jenis_aplikasi', 'jenis_aplikasi', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '9e639c7e-a4c4-483f-a238-cd93ed3e3b58', 12, '2026-06-05 23:38:51'),
	(14, 1, 1, 'delete /api/jenis_aplikasi/13', 'jenis_aplikasi', '13', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'a2639c7e-a4c4-483f-a238-cd93ed3e3b58', 62, '2026-06-05 23:38:54'),
	(15, 1, 1, 'post /api/subscription/payments/2/verify', 'subscription', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'b3639c7e-a4c4-483f-a238-cd93ed3e3b58', 14, '2026-06-05 23:39:02'),
	(16, 1, 1, 'post /api/subscription/payments/2/verify', 'subscription', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'bc639c7e-a4c4-483f-a238-cd93ed3e3b58', 4, '2026-06-05 23:39:07'),
	(17, 1, 1, 'put /api/instansi/3', 'instansi', '3', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'd7639c7e-a4c4-483f-a238-cd93ed3e3b58', 13, '2026-06-05 23:39:47'),
	(18, 1, 1, 'delete /api/instansi/3', 'instansi', '3', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'b6e057a2-0ea9-4ac4-a454-fdf727d522f7', 10, '2026-06-06 09:05:32'),
	(19, 1, 1, 'put /api/akun/3', 'akun', '3', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'd7e057a2-0ea9-4ac4-a454-fdf727d522f7', 20, '2026-06-06 09:06:07'),
	(20, 1, 1, 'delete /api/petugas/3', 'petugas', '3', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '05e157a2-0ea9-4ac4-a454-fdf727d522f7', 11, '2026-06-06 09:06:58'),
	(21, 1, 1, 'put /api/contact/5', 'contact', '5', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '60e157a2-0ea9-4ac4-a454-fdf727d522f7', 13, '2026-06-06 09:08:51'),
	(22, 1, 1, 'delete /api/contact/5', 'contact', '5', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '68e157a2-0ea9-4ac4-a454-fdf727d522f7', 3, '2026-06-06 09:09:00'),
	(23, 1, 1, 'post /api/jenis_template', 'jenis_template', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'e8e157a2-0ea9-4ac4-a454-fdf727d522f7', 7, '2026-06-06 09:10:23'),
	(24, 1, 1, 'post /api/template_message', 'template_message', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '19e257a2-0ea9-4ac4-a454-fdf727d522f7', 12, '2026-06-06 09:11:01'),
	(25, 1, 1, 'delete /api/jenis_aplikasi/13', 'jenis_aplikasi', '13', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '24e257a2-0ea9-4ac4-a454-fdf727d522f7', 3, '2026-06-06 09:11:07'),
	(26, 1, 1, 'put /api/jenis_aplikasi/13', 'jenis_aplikasi', '13', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '2be257a2-0ea9-4ac4-a454-fdf727d522f7', 2, '2026-06-06 09:11:11'),
	(27, 1, 1, 'post /api/jenis_aplikasi', 'jenis_aplikasi', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '33e257a2-0ea9-4ac4-a454-fdf727d522f7', 11, '2026-06-06 09:11:16'),
	(28, 1, 1, 'put /api/subscription/plans/1', 'subscription', '1', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '55e257a2-0ea9-4ac4-a454-fdf727d522f7', 12, '2026-06-06 09:11:35'),
	(29, 1, 1, 'put /api/subscription/plans/1', 'subscription', '1', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '67e257a2-0ea9-4ac4-a454-fdf727d522f7', 12, '2026-06-06 09:11:46'),
	(30, 1, 1, 'put /api/access/account-roles/1', 'access', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'aee657a2-0ea9-4ac4-a454-fdf727d522f7', 7, '2026-06-06 09:28:45'),
	(31, 1, 1, 'post /api/petugas', 'petugas', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '44eb0708-3b4d-4b5d-8d75-e1e34847e6e4', 43, '2026-06-06 09:48:47'),
	(32, 1, 1, 'post /api/akun', 'akun', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '52eb0708-3b4d-4b5d-8d75-e1e34847e6e4', 138, '2026-06-06 09:49:00'),
	(33, 1, 1, 'delete /api/petugas/4', 'petugas', '4', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '67eb0708-3b4d-4b5d-8d75-e1e34847e6e4', 14, '2026-06-06 09:49:22'),
	(34, 1, 1, 'put /api/petugas/4', 'petugas', '4', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '8beb0708-3b4d-4b5d-8d75-e1e34847e6e4', 7, '2026-06-06 09:49:52'),
	(35, 1, 1, 'put /api/contact/5', 'contact', '5', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'd1eb0708-3b4d-4b5d-8d75-e1e34847e6e4', 6, '2026-06-06 09:50:39'),
	(36, 1, 1, 'put /api/jenis-aplikasi/11', 'jenis-aplikasi', '11', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'd1a265f1-d9d0-4cd2-bbcf-f66adc4b1b2f', 5, '2026-06-06 11:13:43'),
	(37, 1, 1, 'delete /api/jenis-aplikasi/13', 'jenis-aplikasi', '13', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'd7a265f1-d9d0-4cd2-bbcf-f66adc4b1b2f', 1, '2026-06-06 11:13:48'),
	(38, 1, 1, 'delete /api/jenis-aplikasi/14', 'jenis-aplikasi', '14', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'dca265f1-d9d0-4cd2-bbcf-f66adc4b1b2f', 12, '2026-06-06 11:13:51'),
	(39, 1, 1, 'put /api/jenis-aplikasi/12', 'jenis-aplikasi', '12', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'e3a265f1-d9d0-4cd2-bbcf-f66adc4b1b2f', 4, '2026-06-06 11:13:57'),
	(40, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '00a365f1-d9d0-4cd2-bbcf-f66adc4b1b2f', 32, '2026-06-06 11:14:19'),
	(41, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '6ea465f1-d9d0-4cd2-bbcf-f66adc4b1b2f', 29, '2026-06-06 11:22:42'),
	(42, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'd1a465f1-d9d0-4cd2-bbcf-f66adc4b1b2f', 33, '2026-06-06 11:24:44'),
	(43, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'a3053581-8ca8-4b35-9537-8799d4854446', 34, '2026-06-06 11:47:43'),
	(44, 1, 1, 'put /api/petugas/1', 'petugas', '1', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '1d063581-8ca8-4b35-9537-8799d4854446', 13, '2026-06-06 11:50:20'),
	(45, 1, 1, 'put /api/petugas/1', 'petugas', '1', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '30063581-8ca8-4b35-9537-8799d4854446', 4, '2026-06-06 11:50:35'),
	(46, 1, 1, 'post /api/settings', 'settings', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '014fd406-d5cc-4789-aa31-93ba3215ce68', 12, '2026-06-06 12:08:13'),
	(47, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '374fd406-d5cc-4789-aa31-93ba3215ce68', 25, '2026-06-06 12:09:08'),
	(48, 1, 1, 'delete /api/reminders/12', 'reminders', '12', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '504fd406-d5cc-4789-aa31-93ba3215ce68', 3, '2026-06-06 12:09:24'),
	(49, 1, 1, 'post /api/settings', 'settings', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '8d4fd406-d5cc-4789-aa31-93ba3215ce68', 4, '2026-06-06 12:10:40'),
	(50, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'a94fd406-d5cc-4789-aa31-93ba3215ce68', 33, '2026-06-06 12:10:59'),
	(51, 1, 1, 'put /api/akun/4', 'akun', '4', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'c250d406-d5cc-4789-aa31-93ba3215ce68', 27, '2026-06-06 12:17:03'),
	(52, 1, 1, 'put /api/akun/2', 'akun', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'dd50d406-d5cc-4789-aa31-93ba3215ce68', 81, '2026-06-06 12:17:31'),
	(53, 2, 2, 'post /api/contacts', 'contacts', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '3b51d406-d5cc-4789-aa31-93ba3215ce68', 30, '2026-06-06 12:18:36'),
	(54, 2, 2, 'post /api/template-messages', 'template-messages', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '7451d406-d5cc-4789-aa31-93ba3215ce68', 16, '2026-06-06 12:19:03'),
	(55, 2, 2, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '9551d406-d5cc-4789-aa31-93ba3215ce68', 26, '2026-06-06 12:19:15'),
	(56, 1, 1, 'put /api/akun/2', 'akun', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'dc51d406-d5cc-4789-aa31-93ba3215ce68', 27, '2026-06-06 12:19:56'),
	(57, 1, 1, 'put /api/akun/2', 'akun', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '0352d406-d5cc-4789-aa31-93ba3215ce68', 28, '2026-06-06 12:20:16'),
	(58, 1, 1, 'put /api/akun/2', 'akun', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '1c52d406-d5cc-4789-aa31-93ba3215ce68', 27, '2026-06-06 12:20:32'),
	(59, 1, 1, 'put /api/akun/2', 'akun', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '4652d406-d5cc-4789-aa31-93ba3215ce68', 29, '2026-06-06 12:20:57'),
	(60, 1, 1, 'post /api/contacts/2/test-telegram', 'contacts', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'c168ec9f-50ac-4f8b-bc18-8326f8de875b', 1180, '2026-06-06 12:35:37'),
	(61, 1, 1, 'post /api/contacts/2/test-telegram', 'contacts', '2', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '0a6fec9f-50ac-4f8b-bc18-8326f8de875b', 1212, '2026-06-06 13:15:10'),
	(62, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'c1b0c7b6-f1f4-498e-b0a1-c1f50d63e12d', 31, '2026-06-08 08:13:20'),
	(63, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'b74db463-2f61-45da-9aee-97c560146ea4', 32, '2026-06-08 08:57:47'),
	(64, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '144eb463-2f61-45da-9aee-97c560146ea4', 32, '2026-06-08 08:59:35'),
	(65, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '414eb463-2f61-45da-9aee-97c560146ea4', 23, '2026-06-08 09:00:21'),
	(66, 1, 1, 'post /api/settings', 'settings', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '914eb463-2f61-45da-9aee-97c560146ea4', 12, '2026-06-08 09:02:02'),
	(67, 1, 1, 'post /api/settings', 'settings', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'f254b463-2f61-45da-9aee-97c560146ea4', 5, '2026-06-08 09:46:01'),
	(68, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '3255b463-2f61-45da-9aee-97c560146ea4', 26, '2026-06-08 09:47:07'),
	(69, 1, 1, 'delete /api/reminders/16', 'reminders', '16', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'e355b463-2f61-45da-9aee-97c560146ea4', 13, '2026-06-08 09:51:02'),
	(70, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '2a57b463-2f61-45da-9aee-97c560146ea4', 31, '2026-06-08 09:58:14'),
	(71, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '7dd25ff4-bc24-49ef-ac38-03a6e4ac1261', 33, '2026-06-08 10:51:36'),
	(72, 1, 1, 'post /api/settings', 'settings', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', 'e6d25ff4-bc24-49ef-ac38-03a6e4ac1261', 3, '2026-06-08 10:53:09'),
	(73, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '08d35ff4-bc24-49ef-ac38-03a6e4ac1261', 27, '2026-06-08 10:53:27'),
	(74, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '587ae8e8-fa76-4472-b447-878e58e754f7', 33, '2026-06-08 11:19:00'),
	(75, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '69990bcb-9206-486a-8902-1a8c09eea035', 26, '2026-06-08 11:42:05'),
	(76, 1, 1, 'post /api/reminders', 'reminders', '', NULL, NULL, '127.0.0.1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36', '049ec9dc-12fd-4a11-93da-5ce91b5bc9d2', 35, '2026-06-08 12:03:40');

-- Dumping structure for table manajemen_message.contacts
CREATE TABLE IF NOT EXISTS `contacts` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) NOT NULL,
  `name` varchar(60) NOT NULL,
  `identifier` varchar(60) NOT NULL,
  `phone` varchar(20) NOT NULL,
  `chat_id` varchar(50) NOT NULL DEFAULT '0',
  `status` tinyint(4) DEFAULT 1,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_contacts_instansi_identifier` (`instansi_id`,`identifier`),
  UNIQUE KEY `uk_contacts_instansi_identifier` (`instansi_id`,`identifier`),
  KEY `instansi_id` (`instansi_id`),
  KEY `idx_contacts_instansi_status_name` (`instansi_id`,`status`,`name`),
  KEY `idx_contacts_instansi_identifier` (`instansi_id`,`identifier`),
  KEY `idx_contacts_tenant_search` (`instansi_id`,`status`,`name`,`identifier`),
  CONSTRAINT `contacts_ibfk_1` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.contacts: ~3 rows (approximately)
INSERT INTO `contacts` (`id`, `instansi_id`, `name`, `identifier`, `phone`, `chat_id`, `status`, `created_at`, `updated_at`) VALUES
	(2, 1, 'Rian Firmansyah', '1305010710000002', '6285364060618', '5992219759', 1, '2026-05-11 08:43:05', '2026-06-05 15:22:26'),
	(5, 1, 'aaaa', 'aaaa', '628171717271', '2222', 1, '2026-06-05 07:36:21', '2026-06-06 02:50:39'),
	(6, 2, 'Rian Firmansyah', '1305010710000002', '6285364060618', '2222', 1, '2026-06-06 05:18:36', NULL);

-- Dumping structure for view manajemen_message.delivery_logs
-- Creating temporary table to overcome VIEW dependency errors
CREATE TABLE `delivery_logs` (
	`id` BIGINT(20) NOT NULL,
	`reminder_id` BIGINT(20) NOT NULL,
	`instansi_id` BIGINT(20) NOT NULL,
	`channel` ENUM('whatsapp','telegram') NOT NULL COLLATE 'utf8mb4_general_ci',
	`target` VARCHAR(1) NOT NULL COLLATE 'utf8mb4_general_ci',
	`status` ENUM('queued','sent','failed') NOT NULL COLLATE 'utf8mb4_general_ci',
	`response_code` VARCHAR(1) NULL COLLATE 'utf8mb4_general_ci',
	`response_body` TEXT NULL COLLATE 'utf8mb4_general_ci',
	`error_message` TEXT NULL COLLATE 'utf8mb4_general_ci',
	`attempt` INT(11) NOT NULL,
	`duration_ms` BIGINT(20) NOT NULL,
	`sent_at` DATETIME NULL,
	`created_at` DATETIME NOT NULL,
	`updated_at` DATETIME NULL
);

-- Dumping structure for table manajemen_message.instansi
CREATE TABLE IF NOT EXISTS `instansi` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `nama_instansi` varchar(100) NOT NULL,
  `token_instansi` varchar(100) DEFAULT NULL,
  `token_telegram_bot` varchar(100) DEFAULT NULL,
  `alamat_instansi` text DEFAULT NULL,
  `telepon_instansi` varchar(30) DEFAULT NULL,
  `status` tinyint(4) NOT NULL DEFAULT 1,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_instansi_token` (`token_instansi`),
  UNIQUE KEY `uk_instansi_token` (`token_instansi`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.instansi: ~3 rows (approximately)
INSERT INTO `instansi` (`id`, `nama_instansi`, `token_instansi`, `token_telegram_bot`, `alamat_instansi`, `telepon_instansi`, `status`, `created_at`, `updated_at`) VALUES
	(1, 'RSUD Prof M Yamin S.H', 'aaUEZYbNhnatSwpDp6RS', '7718496011:AAH67UoJq7r7oo7ebzC0LLveBDkMrsiFGDU', 'Pariaman', '0876545434', 1, '2026-05-11 02:15:16', '2026-06-06 04:22:23'),
	(2, 'Sepeda Listrik Tarusan', '12342', NULL, 'Pariaman', '0876545434', 1, '2026-05-11 14:23:48', '2026-05-12 06:53:04'),
	(3, '111', 'TENANT-1780675260315621800', NULL, '111eeeee', '111', 0, '2026-06-05 23:01:00', '2026-06-06 09:05:32');

-- Dumping structure for table manajemen_message.instansi_subscriptions
CREATE TABLE IF NOT EXISTS `instansi_subscriptions` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) NOT NULL,
  `plan_id` bigint(20) NOT NULL,
  `status` enum('trial','active','past_due','expired','cancelled') NOT NULL DEFAULT 'trial',
  `start_at` datetime NOT NULL DEFAULT current_timestamp(),
  `end_at` datetime DEFAULT NULL,
  `trial_end_at` datetime DEFAULT NULL,
  `last_payment_at` datetime DEFAULT NULL,
  `next_billing_at` datetime DEFAULT NULL,
  `notes` text DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `idx_instansi_subscriptions_instansi_status` (`instansi_id`,`status`,`end_at`),
  KEY `idx_instansi_subscriptions_plan` (`plan_id`),
  KEY `idx_instansi_subscriptions_active` (`instansi_id`,`status`,`end_at`),
  CONSTRAINT `fk_instansi_subscriptions_instansi` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`),
  CONSTRAINT `fk_instansi_subscriptions_plan` FOREIGN KEY (`plan_id`) REFERENCES `subscription_plans` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.instansi_subscriptions: ~3 rows (approximately)
INSERT INTO `instansi_subscriptions` (`id`, `instansi_id`, `plan_id`, `status`, `start_at`, `end_at`, `trial_end_at`, `last_payment_at`, `next_billing_at`, `notes`, `created_at`, `updated_at`) VALUES
	(1, 1, 3, 'trial', '2026-06-05 07:00:00', NULL, '2026-06-19 07:00:00', NULL, NULL, '', '2026-06-05 14:32:51', '2026-06-05 21:38:06'),
	(2, 2, 1, 'trial', '2026-06-05 14:32:51', NULL, '2026-06-19 14:32:51', NULL, NULL, NULL, '2026-06-05 14:32:51', NULL),
	(4, 3, 2, 'active', '2026-06-05 23:01:01', '2026-07-05 23:01:01', NULL, '2026-06-05 23:39:02', '2026-07-05 23:01:01', '11111', '2026-06-05 23:01:01', '2026-06-05 23:39:02');

-- Dumping structure for table manajemen_message.jenis_aplikasi
CREATE TABLE IF NOT EXISTS `jenis_aplikasi` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `nama_aplikasi` varchar(50) NOT NULL,
  `status` tinyint(4) NOT NULL COMMENT 'jika 1 maka, aplikasi itu akan digunakan untuk pengiriman notifikasi',
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=15 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.jenis_aplikasi: ~4 rows (approximately)
INSERT INTO `jenis_aplikasi` (`id`, `nama_aplikasi`, `status`, `created_at`, `updated_at`) VALUES
	(11, 'whatsapp', 0, '2026-05-12 10:14:13', '2026-06-06 11:13:43'),
	(12, 'telegram', 1, '2026-05-12 10:14:20', '2026-06-06 11:13:57'),
	(13, '111111', 0, '2026-06-05 23:38:51', '2026-06-06 11:13:48'),
	(14, '433433', 0, '2026-06-06 09:11:16', '2026-06-06 11:13:51');

-- Dumping structure for table manajemen_message.jenis_template
CREATE TABLE IF NOT EXISTS `jenis_template` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) NOT NULL,
  `nama_template` varchar(50) NOT NULL,
  `status` tinyint(4) NOT NULL COMMENT 'aktif untuk pengiriman',
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_jenis_template_instansi_nama` (`instansi_id`,`nama_template`),
  KEY `instansi_id` (`instansi_id`),
  KEY `idx_jenis_template_tenant_status` (`instansi_id`,`status`),
  CONSTRAINT `jenis_template_ibfk_1` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.jenis_template: ~5 rows (approximately)
INSERT INTO `jenis_template` (`id`, `instansi_id`, `nama_template`, `status`, `created_at`, `updated_at`) VALUES
	(1, 2, 'utd', 1, '2026-05-11 15:45:08', '2026-05-12 11:18:58'),
	(2, 2, 'farmasi', 0, '2026-05-12 11:19:59', '2026-06-05 23:06:11'),
	(3, 1, 'Farmasi', 1, '2026-06-05 14:38:32', NULL),
	(4, 1, '111111', 0, '2026-06-05 23:37:55', '2026-06-05 23:37:58'),
	(5, 1, '333', 1, '2026-06-06 09:10:23', NULL);

-- Dumping structure for table manajemen_message.notification_delivery_logs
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
  KEY `idx_delivery_logs_instansi_channel_created` (`instansi_id`,`channel`,`created_at`),
  KEY `idx_delivery_daily_limit` (`instansi_id`,`created_at`,`status`),
  KEY `idx_delivery_logs_tenant_channel_status` (`instansi_id`,`channel`,`status`,`created_at`),
  CONSTRAINT `fk_delivery_logs_instansi` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`),
  CONSTRAINT `fk_delivery_logs_reminder` FOREIGN KEY (`reminder_id`) REFERENCES `reminder` (`id_reminder`)
) ENGINE=InnoDB AUTO_INCREMENT=20 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.notification_delivery_logs: ~3 rows (approximately)
INSERT INTO `notification_delivery_logs` (`id`, `reminder_id`, `instansi_id`, `channel`, `target`, `status`, `response_code`, `response_body`, `error_message`, `attempt`, `duration_ms`, `sent_at`, `created_at`, `updated_at`) VALUES
	(17, 26, 1, 'telegram', '5992219759', 'sent', '200', '{"ok":true,"result":{"message_id":1665,"from":{"id":7718496011,"is_bot":true,"first_name":"inventory","username":"inventory98765bot"},"chat":{"id":5992219759,"first_name":"Rian Firmansyah","last_name":"1306015-RSUD Prof, H, Muhammad Yamin, S. H","username":"rianfirmansyah071020","type":"private"},"date":1780892369,"text":"\\ud83d\\udc64 Rian Firmansyah\\n\\n\\ud83d\\udce2 *Pengingat*\\n\\n\\ud83d\\udc4b Yth. Bapak/Ibu,\\n\\nDengan hormat, kami dari Apotek RSUD Prof. H. Muhammad Yamin, S.H menyampaikan pengingat bahwa Bapak/Ibu memiliki jadwal kontrol ulang pada tanggal yang telah ditentukan. Kami mengharapkan kehadiran Bapak/Ibu tepat waktu sesuai jadwal kontrol agar proses pemantauan dan pemulihan kesehatan dapat berjalan dengan optimal. Terima kasih atas perhatian dan kerja samanya.\\n\\n\\ud83d\\udcc5 Tanggal : 08-06-26\\n\\u23f0 Status  : \\ud83d\\udccd Hari ini\\n\\n\\n\\n\\ud83d\\ude4f Terima kasih atas perhatian Anda.\\n\\n\\ud83c\\udfe2 RSUD Prof M Yamin S.H"}}', '', 1, 876, '2026-06-08 11:19:28', '2026-06-08 11:19:28', '2026-06-08 11:19:28'),
	(18, 27, 1, 'telegram', '5992219759', 'sent', '200', '{"ok":true,"result":{"message_id":1666,"from":{"id":7718496011,"is_bot":true,"first_name":"inventory","username":"inventory98765bot"},"chat":{"id":5992219759,"first_name":"Rian Firmansyah","last_name":"1306015-RSUD Prof, H, Muhammad Yamin, S. H","username":"rianfirmansyah071020","type":"private"},"date":1780893737,"text":"\\ud83d\\udc64 Rian Firmansyah\\n\\n\\ud83d\\udc4b Yth. Bapak/Ibu,\\n\\nDengan hormat, kami dari Apotek RSUD Prof. H. Muhammad Yamin, S.H menyampaikan pengingat bahwa Bapak/Ibu memiliki jadwal kontrol ulang pada tanggal yang telah ditentukan. Kami mengharapkan kehadiran Bapak/Ibu tepat waktu sesuai jadwal kontrol agar proses pemantauan dan pemulihan kesehatan dapat berjalan dengan optimal. Terima kasih atas perhatian dan kerja samanya.\\n\\n\\ud83d\\udcc5 Tanggal : 08-06-26\\n\\u23f0 Status  : \\ud83d\\udccd Hari ini\\n\\n\\n\\n\\ud83d\\ude4f Terima kasih atas perhatian Anda.\\n\\n\\ud83c\\udfe2 RSUD Prof M Yamin S.H"}}', '', 1, 783, '2026-06-08 11:42:16', '2026-06-08 11:42:16', '2026-06-08 11:42:16'),
	(19, 28, 1, 'telegram', '5992219759', 'sent', '200', '{"ok":true,"result":{"message_id":1667,"from":{"id":7718496011,"is_bot":true,"first_name":"inventory","username":"inventory98765bot"},"chat":{"id":5992219759,"first_name":"Rian Firmansyah","last_name":"1306015-RSUD Prof, H, Muhammad Yamin, S. H","username":"rianfirmansyah071020","type":"private"},"date":1780895031,"text":"Halo Rian Firmansyah,\\n\\nDengan hormat, kami dari Apotek RSUD Prof. H. Muhammad Yamin, S.H menyampaikan pengingat bahwa Bapak/Ibu memiliki jadwal kontrol ulang pada tanggal yang telah ditentukan. Kami mengharapkan kehadiran Bapak/Ibu tepat waktu sesuai jadwal kontrol agar proses pemantauan dan pemulihan kesehatan dapat berjalan dengan optimal. Terima kasih atas perhatian dan kerja samanya.\\n\\nJadwal: 08-06-26\\nStatus: Hari ini\\n\\nTerima kasih,\\nRSUD Prof M Yamin S.H"}}', '', 1, 787, '2026-06-08 12:03:51', '2026-06-08 12:03:51', '2026-06-08 12:03:51');

-- Dumping structure for table manajemen_message.permissions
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
) ENGINE=InnoDB AUTO_INCREMENT=152 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.permissions: ~85 rows (approximately)
INSERT INTO `permissions` (`id`, `code`, `name`, `module`, `action`, `description`, `created_at`, `updated_at`) VALUES
	(1, 'dashboard.view', 'Lihat Dashboard', 'dashboard', 'view', 'Melihat ringkasan dashboard.', '2026-06-05 14:32:12', NULL),
	(2, 'instansi.list', 'Lihat Daftar Instansi', 'instansi', 'list', 'Melihat daftar instansi.', '2026-06-05 14:32:12', NULL),
	(3, 'instansi.detail', 'Detail Instansi', 'instansi', 'detail', 'Melihat detail instansi.', '2026-06-05 14:32:12', NULL),
	(4, 'instansi.create', 'Tambah Instansi', 'instansi', 'create', 'Membuat instansi baru.', '2026-06-05 14:32:12', NULL),
	(5, 'instansi.update', 'Ubah Instansi', 'instansi', 'update', 'Mengubah data instansi.', '2026-06-05 14:32:12', NULL),
	(6, 'instansi.delete', 'Hapus Instansi', 'instansi', 'delete', 'Menghapus instansi.', '2026-06-05 14:32:12', NULL),
	(7, 'petugas.list', 'Lihat Daftar Petugas', 'petugas', 'list', 'Melihat daftar petugas.', '2026-06-05 14:32:12', NULL),
	(8, 'petugas.detail', 'Detail Petugas', 'petugas', 'detail', 'Melihat detail petugas.', '2026-06-05 14:32:12', NULL),
	(9, 'petugas.create', 'Tambah Petugas', 'petugas', 'create', 'Membuat petugas.', '2026-06-05 14:32:12', NULL),
	(10, 'petugas.update', 'Ubah Petugas', 'petugas', 'update', 'Mengubah petugas.', '2026-06-05 14:32:12', NULL),
	(11, 'petugas.delete', 'Hapus Petugas', 'petugas', 'delete', 'Menghapus petugas.', '2026-06-05 14:32:12', NULL),
	(12, 'akun.list', 'Lihat Daftar Akun', 'akun', 'list', 'Melihat daftar akun.', '2026-06-05 14:32:12', NULL),
	(13, 'akun.detail', 'Detail Akun', 'akun', 'detail', 'Melihat detail akun.', '2026-06-05 14:32:12', NULL),
	(14, 'akun.create', 'Tambah Akun', 'akun', 'create', 'Membuat akun.', '2026-06-05 14:32:12', NULL),
	(15, 'akun.update', 'Ubah Akun', 'akun', 'update', 'Mengubah akun.', '2026-06-05 14:32:12', NULL),
	(16, 'akun.delete', 'Hapus Akun', 'akun', 'delete', 'Menghapus akun.', '2026-06-05 14:32:12', NULL),
	(17, 'akun.assign_role', 'Mapping Role Akun', 'akun', 'assign_role', 'Mengatur role yang dimiliki akun.', '2026-06-05 14:32:12', NULL),
	(18, 'role.list', 'Lihat Daftar Role', 'role', 'list', 'Melihat daftar role.', '2026-06-05 14:32:12', NULL),
	(19, 'role.detail', 'Detail Role', 'role', 'detail', 'Melihat detail role.', '2026-06-05 14:32:12', NULL),
	(20, 'role.create', 'Tambah Role', 'role', 'create', 'Membuat role khusus.', '2026-06-05 14:32:12', NULL),
	(21, 'role.update', 'Ubah Role', 'role', 'update', 'Mengubah role.', '2026-06-05 14:32:12', NULL),
	(22, 'role.delete', 'Hapus Role', 'role', 'delete', 'Menghapus role non-system.', '2026-06-05 14:32:12', NULL),
	(23, 'role.assign_permission', 'Mapping Permission Role', 'role', 'assign_permission', 'Mengatur permission role.', '2026-06-05 14:32:12', NULL),
	(25, 'contact.list', 'Lihat Daftar Contact', 'contact', 'list', 'Melihat daftar contact.', '2026-06-05 14:32:12', NULL),
	(26, 'contact.detail', 'Detail Contact', 'contact', 'detail', 'Melihat detail contact.', '2026-06-05 14:32:12', NULL),
	(27, 'contact.create', 'Tambah Contact', 'contact', 'create', 'Membuat contact.', '2026-06-05 14:32:12', NULL),
	(28, 'contact.update', 'Ubah Contact', 'contact', 'update', 'Mengubah contact.', '2026-06-05 14:32:12', NULL),
	(29, 'contact.delete', 'Hapus Contact', 'contact', 'delete', 'Menghapus contact.', '2026-06-05 14:32:12', NULL),
	(30, 'contact.export', 'Export Contact', 'contact', 'export', 'Export data contact.', '2026-06-05 14:32:12', NULL),
	(31, 'contact.import', 'Import Contact', 'contact', 'import', 'Import data contact.', '2026-06-05 14:32:12', NULL),
	(32, 'reminder.list', 'Lihat Daftar Reminder', 'reminder', 'list', 'Melihat daftar reminder.', '2026-06-05 14:32:12', NULL),
	(33, 'reminder.detail', 'Detail Reminder', 'reminder', 'detail', 'Melihat detail reminder.', '2026-06-05 14:32:12', NULL),
	(34, 'reminder.create', 'Tambah Reminder', 'reminder', 'create', 'Membuat reminder.', '2026-06-05 14:32:12', NULL),
	(35, 'reminder.update', 'Ubah Reminder', 'reminder', 'update', 'Mengubah reminder.', '2026-06-05 14:32:12', NULL),
	(36, 'reminder.delete', 'Hapus Reminder', 'reminder', 'delete', 'Menghapus reminder.', '2026-06-05 14:32:12', NULL),
	(37, 'reminder.send', 'Kirim Reminder', 'reminder', 'send', 'Menjalankan pengiriman reminder.', '2026-06-05 14:32:12', NULL),
	(38, 'template.list', 'Lihat Template Message', 'template', 'list', 'Melihat daftar template.', '2026-06-05 14:32:12', NULL),
	(39, 'template.detail', 'Detail Template Message', 'template', 'detail', 'Melihat detail template.', '2026-06-05 14:32:12', NULL),
	(40, 'template.create', 'Tambah Template Message', 'template', 'create', 'Membuat template.', '2026-06-05 14:32:12', NULL),
	(41, 'template.update', 'Ubah Template Message', 'template', 'update', 'Mengubah template.', '2026-06-05 14:32:12', NULL),
	(42, 'template.delete', 'Hapus Template Message', 'template', 'delete', 'Menghapus template.', '2026-06-05 14:32:12', NULL),
	(43, 'jenis_template.list', 'Lihat Jenis Template', 'jenis_template', 'list', 'Melihat jenis template.', '2026-06-05 14:32:12', NULL),
	(44, 'jenis_template.detail', 'Detail Jenis Template', 'jenis_template', 'detail', 'Melihat detail jenis template.', '2026-06-05 14:32:12', NULL),
	(45, 'jenis_template.create', 'Tambah Jenis Template', 'jenis_template', 'create', 'Membuat jenis template.', '2026-06-05 14:32:12', NULL),
	(46, 'jenis_template.update', 'Ubah Jenis Template', 'jenis_template', 'update', 'Mengubah jenis template.', '2026-06-05 14:32:12', NULL),
	(47, 'jenis_template.delete', 'Hapus Jenis Template', 'jenis_template', 'delete', 'Menghapus jenis template.', '2026-06-05 14:32:12', NULL),
	(48, 'jenis_aplikasi.list', 'Lihat Jenis Aplikasi', 'jenis_aplikasi', 'list', 'Melihat channel aplikasi.', '2026-06-05 14:32:12', NULL),
	(49, 'jenis_aplikasi.detail', 'Detail Jenis Aplikasi', 'jenis_aplikasi', 'detail', 'Melihat detail channel aplikasi.', '2026-06-05 14:32:12', NULL),
	(50, 'jenis_aplikasi.create', 'Tambah Jenis Aplikasi', 'jenis_aplikasi', 'create', 'Membuat channel aplikasi.', '2026-06-05 14:32:12', NULL),
	(51, 'jenis_aplikasi.update', 'Ubah Jenis Aplikasi', 'jenis_aplikasi', 'update', 'Mengubah channel aplikasi.', '2026-06-05 14:32:12', NULL),
	(52, 'jenis_aplikasi.delete', 'Hapus Jenis Aplikasi', 'jenis_aplikasi', 'delete', 'Menghapus channel aplikasi.', '2026-06-05 14:32:12', NULL),
	(53, 'subscription.list', 'Lihat Langganan', 'subscription', 'list', 'Melihat daftar langganan', '2026-06-05 14:32:12', '2026-06-05 21:31:19'),
	(54, 'subscription.detail', 'Detail Langganan', 'subscription', 'detail', 'Melihat detail/overview langganan', '2026-06-05 14:32:12', '2026-06-05 21:31:19'),
	(55, 'subscription.assign', 'Assign Langganan', 'subscription', 'assign', 'Assign paket ke instansi', '2026-06-05 14:32:12', '2026-06-05 21:31:19'),
	(56, 'settings.list', 'Lihat Konfigurasi', 'settings', 'list', 'Melihat konfigurasi aplikasi', '2026-06-05 14:32:12', '2026-06-05 21:31:19'),
	(57, 'settings.update', 'Update Konfigurasi', 'settings', 'update', 'Mengubah konfigurasi aplikasi', '2026-06-05 14:32:12', '2026-06-05 21:31:19'),
	(58, 'report.view', 'Lihat Laporan', 'report', 'view', 'Melihat laporan.', '2026-06-05 14:32:12', NULL),
	(59, 'report.export', 'Export Laporan', 'report', 'export', 'Export laporan.', '2026-06-05 14:32:12', NULL),
	(60, 'profile.view', 'Lihat Profil', 'profile', 'view', 'Melihat profil sendiri.', '2026-06-05 14:32:12', NULL),
	(61, 'profile.update', 'Ubah Profil', 'profile', 'update', 'Mengubah profil sendiri.', '2026-06-05 14:32:12', NULL),
	(62, 'dashboard.read', 'Lihat Dashboard', 'dashboard', 'read', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(63, 'instansi.manage', 'Kelola Instansi', 'instansi', 'manage', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(64, 'petugas.manage', 'Kelola Petugas', 'petugas', 'manage', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(65, 'akun.manage', 'Kelola Akun', 'akun', 'manage', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(66, 'contact.manage', 'Kelola Contact', 'contact', 'manage', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(67, 'template.manage', 'Kelola Template', 'template', 'manage', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(68, 'reminder.manage', 'Kelola Reminder', 'reminder', 'manage', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(69, 'subscription.manage', 'Kelola Langganan', 'subscription', 'manage', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(70, 'settings.manage', 'Kelola Konfigurasi', 'settings', 'manage', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(71, 'report.read', 'Lihat Laporan', 'report', 'read', 'Kompatibilitas permission lama.', '2026-06-05 14:32:12', '2026-06-05 14:32:51'),
	(82, 'reminder.monitor', 'Monitoring Pengiriman Reminder', 'reminder', 'monitor', 'Melihat ringkasan dan log delivery reminder per channel.', '2026-06-05 09:17:47', '2026-06-05 15:22:26'),
	(83, 'reminder.realtime', 'Realtime Reminder', 'reminder', 'realtime', 'Mengakses event realtime reminder dan delivery log.', '2026-06-05 09:17:47', '2026-06-05 15:22:26'),
	(84, 'audit.list', 'Lihat Audit Log', 'audit', 'list', 'Melihat audit log aktivitas sistem.', '2026-06-05 09:17:47', '2026-06-05 15:22:26'),
	(85, 'audit.detail', 'Detail Audit Log', 'audit', 'detail', 'Melihat detail audit log.', '2026-06-05 09:17:47', '2026-06-05 15:22:26'),
	(86, 'subscription.update', 'Update Langganan', 'subscription', '', 'Mengubah masa aktif/status langganan', '2026-06-05 21:31:19', NULL),
	(87, 'subscription.delete', 'Batalkan Langganan', 'subscription', '', 'Membatalkan langganan', '2026-06-05 21:31:19', NULL),
	(88, 'subscription.plan.create', 'Buat Plan', 'subscription', '', 'Membuat paket langganan', '2026-06-05 21:31:19', NULL),
	(89, 'subscription.plan.update', 'Update Plan', 'subscription', '', 'Mengubah paket langganan', '2026-06-05 21:31:19', NULL),
	(90, 'subscription.plan.delete', 'Nonaktifkan Plan', 'subscription', '', 'Menonaktifkan paket langganan', '2026-06-05 21:31:19', NULL),
	(91, 'subscription.payment.list', 'Lihat Pembayaran', 'subscription', '', 'Melihat pembayaran langganan', '2026-06-05 21:31:19', NULL),
	(92, 'subscription.payment.upload', 'Upload Bukti Pembayaran', 'subscription', '', 'Upload bukti pembayaran langganan', '2026-06-05 21:31:19', NULL),
	(93, 'subscription.payment.verify', 'Verifikasi Pembayaran', 'subscription', '', 'Verifikasi bukti pembayaran', '2026-06-05 21:31:19', NULL),
	(139, 'settings.detail', 'Detail Konfigurasi', 'settings', 'detail', 'Melihat detail konfigurasi aplikasi.', '2026-06-05 15:22:26', '2026-06-05 15:22:26'),
	(140, 'settings.delete', 'Hapus Konfigurasi', 'settings', 'delete', 'Menghapus konfigurasi tenant/global agar kembali memakai default.', '2026-06-05 15:22:26', '2026-06-05 15:22:26'),
	(141, 'realtime.stream', 'Realtime Aplikasi', 'realtime', 'stream', 'Mengakses stream realtime global untuk semua tabel.', '2026-06-05 15:22:26', '2026-06-05 15:22:26'),
	(142, 'contacts.view', 'Lihat Contacts', 'contacts', 'view', 'Melihat list/detail contacts canonical', '2026-06-06 04:07:47', '2026-06-06 04:07:47'),
	(143, 'contacts.create', 'Tambah Contacts', 'contacts', 'create', 'Membuat contact canonical', '2026-06-06 04:07:47', '2026-06-06 04:07:47'),
	(144, 'contacts.update', 'Ubah Contacts', 'contacts', 'update', 'Mengubah contact canonical', '2026-06-06 04:07:47', '2026-06-06 04:07:47'),
	(145, 'contacts.delete', 'Hapus Contacts', 'contacts', 'delete', 'Menonaktifkan/menghapus contact canonical', '2026-06-06 04:07:47', '2026-06-06 04:07:47'),
	(146, 'contacts.import', 'Import Contacts', 'contacts', 'import', 'Import contact CSV/Excel', '2026-06-06 04:07:47', '2026-06-06 04:07:47'),
	(147, 'contacts.export', 'Export Contacts', 'contacts', 'export', 'Export contact CSV/Excel', '2026-06-06 04:07:47', '2026-06-06 04:07:47'),
	(148, 'template_messages.view', 'Lihat Template Message', 'template_messages', 'view', 'Melihat template message canonical', '2026-06-06 04:07:47', '2026-06-06 04:07:47'),
	(149, 'template_messages.create', 'Tambah Template Message', 'template_messages', 'create', 'Membuat template message canonical', '2026-06-06 04:07:47', '2026-06-06 04:07:47'),
	(150, 'template_messages.update', 'Ubah Template Message', 'template_messages', 'update', 'Mengubah template message canonical', '2026-06-06 04:07:47', '2026-06-06 04:07:47'),
	(151, 'template_messages.delete', 'Hapus Template Message', 'template_messages', 'delete', 'Menghapus template message canonical', '2026-06-06 04:07:47', '2026-06-06 04:07:47');

-- Dumping structure for table manajemen_message.petugas
CREATE TABLE IF NOT EXISTS `petugas` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) NOT NULL,
  `nama_petugas` varchar(100) NOT NULL,
  `nik_petugas` varchar(60) NOT NULL,
  `telepon_petugas` varchar(30) DEFAULT NULL,
  `is_have_account` tinyint(4) NOT NULL DEFAULT 0,
  `status_petugas` tinyint(4) NOT NULL DEFAULT 1,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_petugas_instansi_nik` (`instansi_id`,`nik_petugas`),
  KEY `idx_petugas_instansi_id` (`instansi_id`),
  KEY `idx_petugas_instansi_status_name` (`instansi_id`,`status_petugas`,`nama_petugas`),
  KEY `idx_petugas_instansi_nik` (`instansi_id`,`nik_petugas`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.petugas: ~4 rows (approximately)
INSERT INTO `petugas` (`id`, `instansi_id`, `nama_petugas`, `nik_petugas`, `telepon_petugas`, `is_have_account`, `status_petugas`, `created_at`, `updated_at`) VALUES
	(1, 1, 'Rian Firmansyah', '1212121212', '085364060618', 1, 1, '2026-05-11 08:43:57', '2026-06-06 11:55:29'),
	(2, 2, 'Silvi Julika', '121121212', '0917817812', 1, 1, '2026-05-12 01:03:12', '2026-06-05 15:22:26'),
	(3, 3, '111', '111', '111', 1, 0, '2026-06-05 23:01:00', '2026-06-06 09:06:58'),
	(4, 2, '111111', '11111', '0129812981982', 1, 1, '2026-06-06 09:48:47', '2026-06-06 09:49:52');

-- Dumping structure for table manajemen_message.reminder
CREATE TABLE IF NOT EXISTS `reminder` (
  `id_reminder` bigint(20) NOT NULL AUTO_INCREMENT,
  `batch_id` bigint(20) DEFAULT NULL,
  `instansi_id` bigint(20) NOT NULL,
  `id_contact` bigint(20) NOT NULL,
  `token_instansi` varchar(50) NOT NULL DEFAULT '0',
  `phone` varchar(50) NOT NULL,
  `chat_id` varchar(50) DEFAULT NULL,
  `name` varchar(50) NOT NULL,
  `pesan_reminder` text NOT NULL,
  `waktu_kirim_reminder` datetime NOT NULL,
  `status_reminder` enum('pending','processing','send','partial','failed','cancelled') NOT NULL DEFAULT 'pending',
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id_reminder`),
  KEY `instansi_id` (`instansi_id`),
  KEY `status_reminder` (`status_reminder`),
  KEY `waktu_kirim_reminder` (`waktu_kirim_reminder`),
  KEY `id_contact` (`id_contact`),
  KEY `idx_reminder_tenant_list` (`instansi_id`,`status_reminder`,`waktu_kirim_reminder`,`id_reminder`),
  KEY `idx_reminder_worker_due` (`status_reminder`,`waktu_kirim_reminder`,`id_reminder`),
  KEY `idx_reminder_contact_schedule` (`instansi_id`,`id_contact`,`waktu_kirim_reminder`),
  KEY `idx_reminder_batch` (`batch_id`),
  KEY `idx_reminder_tenant_status_date` (`instansi_id`,`status_reminder`,`waktu_kirim_reminder`,`id_reminder`),
  CONSTRAINT `fk_reminder_batch` FOREIGN KEY (`batch_id`) REFERENCES `reminder_batches` (`id`) ON DELETE SET NULL,
  CONSTRAINT `reminder_ibfk_1` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`),
  CONSTRAINT `reminder_ibfk_2` FOREIGN KEY (`id_contact`) REFERENCES `contacts` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=29 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.reminder: ~3 rows (approximately)
INSERT INTO `reminder` (`id_reminder`, `batch_id`, `instansi_id`, `id_contact`, `token_instansi`, `phone`, `chat_id`, `name`, `pesan_reminder`, `waktu_kirim_reminder`, `status_reminder`, `created_at`, `updated_at`) VALUES
	(26, 17, 1, 2, 'aaUEZYbNhnatSwpDp6RS', '6285364060618', '5992219759', 'Rian Firmansyah', '📢 *Pengingat*\n\n👋 Yth. Bapak/Ibu,\n\nDengan hormat, kami dari Apotek RSUD Prof. H. Muhammad Yamin, S.H menyampaikan pengingat bahwa Bapak/Ibu memiliki jadwal kontrol ulang pada tanggal yang telah ditentukan. Kami mengharapkan kehadiran Bapak/Ibu tepat waktu sesuai jadwal kontrol agar proses pemantauan dan pemulihan kesehatan dapat berjalan dengan optimal. Terima kasih atas perhatian dan kerja samanya.\n\n📅 Tanggal : 08-06-26\n⏰ Status  : 📍 Hari ini\n\n\n\n🙏 Terima kasih atas perhatian Anda.\n\n🏢 RSUD Prof M Yamin S.H\n\n', '2026-06-08 07:00:00', 'send', '2026-06-08 04:19:00', '2026-06-08 04:19:28'),
	(27, 18, 1, 2, 'aaUEZYbNhnatSwpDp6RS', '6285364060618', '5992219759', 'Rian Firmansyah', '\n\n👋 Yth. Bapak/Ibu,\n\nDengan hormat, kami dari Apotek RSUD Prof. H. Muhammad Yamin, S.H menyampaikan pengingat bahwa Bapak/Ibu memiliki jadwal kontrol ulang pada tanggal yang telah ditentukan. Kami mengharapkan kehadiran Bapak/Ibu tepat waktu sesuai jadwal kontrol agar proses pemantauan dan pemulihan kesehatan dapat berjalan dengan optimal. Terima kasih atas perhatian dan kerja samanya.\n\n📅 Tanggal : 08-06-26\n⏰ Status  : 📍 Hari ini\n\n\n\n🙏 Terima kasih atas perhatian Anda.\n\n🏢 RSUD Prof M Yamin S.H\n\n', '2026-06-08 07:00:00', 'send', '2026-06-08 04:42:05', '2026-06-08 04:42:16'),
	(28, 19, 1, 2, 'aaUEZYbNhnatSwpDp6RS', '6285364060618', '5992219759', 'Rian Firmansyah', 'Halo Bapak/Ibu,\n\nDengan hormat, kami dari Apotek RSUD Prof. H. Muhammad Yamin, S.H menyampaikan pengingat bahwa Bapak/Ibu memiliki jadwal kontrol ulang pada tanggal yang telah ditentukan. Kami mengharapkan kehadiran Bapak/Ibu tepat waktu sesuai jadwal kontrol agar proses pemantauan dan pemulihan kesehatan dapat berjalan dengan optimal. Terima kasih atas perhatian dan kerja samanya.\n\nJadwal: 08-06-26\nStatus: Hari ini\n\nTerima kasih,\nRSUD Prof M Yamin S.H', '2026-06-08 07:00:00', 'send', '2026-06-08 05:03:40', '2026-06-08 05:03:51');

-- Dumping structure for table manajemen_message.reminder_batch_contacts
CREATE TABLE IF NOT EXISTS `reminder_batch_contacts` (
  `batch_id` bigint(20) NOT NULL,
  `contact_id` bigint(20) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`batch_id`,`contact_id`),
  KEY `fk_reminder_batch_contacts_contact` (`contact_id`),
  CONSTRAINT `fk_reminder_batch_contacts_batch` FOREIGN KEY (`batch_id`) REFERENCES `reminder_batches` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_reminder_batch_contacts_contact` FOREIGN KEY (`contact_id`) REFERENCES `contacts` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.reminder_batch_contacts: ~3 rows (approximately)
INSERT INTO `reminder_batch_contacts` (`batch_id`, `contact_id`, `created_at`) VALUES
	(17, 2, '2026-06-08 11:19:00'),
	(18, 2, '2026-06-08 11:42:05'),
	(19, 2, '2026-06-08 12:03:40');

-- Dumping structure for table manajemen_message.reminder_batches
CREATE TABLE IF NOT EXISTS `reminder_batches` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) NOT NULL,
  `created_by` bigint(20) DEFAULT NULL,
  `target_mode` enum('one','many','all') NOT NULL DEFAULT 'one',
  `contact_count` int(11) NOT NULL DEFAULT 0,
  `schedule_start` date NOT NULL,
  `repeat_count` int(11) NOT NULL DEFAULT 1,
  `interval_days` int(11) NOT NULL DEFAULT 1,
  `status` enum('draft','queued','processing','done','cancelled') NOT NULL DEFAULT 'queued',
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `idx_reminder_batches_tenant_status` (`instansi_id`,`status`,`created_at`),
  KEY `fk_reminder_batches_akun` (`created_by`),
  CONSTRAINT `fk_reminder_batches_akun` FOREIGN KEY (`created_by`) REFERENCES `akun` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_reminder_batches_instansi` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=20 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.reminder_batches: ~3 rows (approximately)
INSERT INTO `reminder_batches` (`id`, `instansi_id`, `created_by`, `target_mode`, `contact_count`, `schedule_start`, `repeat_count`, `interval_days`, `status`, `created_at`, `updated_at`) VALUES
	(17, 1, 1, 'one', 1, '2026-06-08', 1, 1, 'queued', '2026-06-08 11:19:00', NULL),
	(18, 1, 1, 'one', 1, '2026-06-08', 1, 1, 'queued', '2026-06-08 11:42:05', NULL),
	(19, 1, 1, 'one', 1, '2026-06-08', 1, 1, 'queued', '2026-06-08 12:03:40', NULL);

-- Dumping structure for view manajemen_message.reminders
-- Creating temporary table to overcome VIEW dependency errors
CREATE TABLE `reminders` (
	`id_reminder` BIGINT(20) NOT NULL,
	`batch_id` BIGINT(20) NULL,
	`instansi_id` BIGINT(20) NOT NULL,
	`id_contact` BIGINT(20) NOT NULL,
	`token_instansi` VARCHAR(1) NOT NULL COLLATE 'utf8mb4_general_ci',
	`phone` VARCHAR(1) NOT NULL COLLATE 'utf8mb4_general_ci',
	`chat_id` VARCHAR(1) NULL COLLATE 'utf8mb4_general_ci',
	`name` VARCHAR(1) NOT NULL COLLATE 'utf8mb4_general_ci',
	`pesan_reminder` TEXT NOT NULL COLLATE 'utf8mb4_general_ci',
	`waktu_kirim_reminder` DATETIME NOT NULL,
	`status_reminder` ENUM('pending','processing','send','partial','failed','cancelled') NOT NULL COLLATE 'utf8mb4_general_ci',
	`created_at` TIMESTAMP NULL,
	`updated_at` TIMESTAMP NULL
);

-- Dumping structure for table manajemen_message.role_permissions
CREATE TABLE IF NOT EXISTS `role_permissions` (
  `role_id` bigint(20) NOT NULL,
  `permission_id` bigint(20) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`role_id`,`permission_id`),
  KEY `idx_role_permissions_permission` (`permission_id`),
  CONSTRAINT `fk_role_permissions_permission` FOREIGN KEY (`permission_id`) REFERENCES `permissions` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_role_permissions_role` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.role_permissions: ~235 rows (approximately)
INSERT INTO `role_permissions` (`role_id`, `permission_id`, `created_at`) VALUES
	(1, 1, '2026-06-05 14:32:12'),
	(1, 2, '2026-06-05 14:32:12'),
	(1, 3, '2026-06-05 14:32:12'),
	(1, 4, '2026-06-05 14:32:12'),
	(1, 5, '2026-06-05 14:32:12'),
	(1, 6, '2026-06-05 14:32:12'),
	(1, 7, '2026-06-05 14:32:12'),
	(1, 8, '2026-06-05 14:32:12'),
	(1, 9, '2026-06-05 14:32:12'),
	(1, 10, '2026-06-05 14:32:12'),
	(1, 11, '2026-06-05 14:32:12'),
	(1, 12, '2026-06-05 14:32:12'),
	(1, 13, '2026-06-05 14:32:12'),
	(1, 14, '2026-06-05 14:32:12'),
	(1, 15, '2026-06-05 14:32:12'),
	(1, 16, '2026-06-05 14:32:12'),
	(1, 17, '2026-06-05 14:32:12'),
	(1, 18, '2026-06-05 14:32:12'),
	(1, 19, '2026-06-05 14:32:12'),
	(1, 20, '2026-06-05 14:32:12'),
	(1, 21, '2026-06-05 14:32:12'),
	(1, 22, '2026-06-05 14:32:12'),
	(1, 23, '2026-06-05 14:32:12'),
	(1, 25, '2026-06-05 14:32:12'),
	(1, 26, '2026-06-05 14:32:12'),
	(1, 27, '2026-06-05 14:32:12'),
	(1, 28, '2026-06-05 14:32:12'),
	(1, 29, '2026-06-05 14:32:12'),
	(1, 30, '2026-06-05 14:32:12'),
	(1, 31, '2026-06-05 14:32:12'),
	(1, 32, '2026-06-05 14:32:12'),
	(1, 33, '2026-06-05 14:32:12'),
	(1, 34, '2026-06-05 14:32:12'),
	(1, 35, '2026-06-05 14:32:12'),
	(1, 36, '2026-06-05 14:32:12'),
	(1, 37, '2026-06-05 14:32:12'),
	(1, 38, '2026-06-05 14:32:12'),
	(1, 39, '2026-06-05 14:32:12'),
	(1, 40, '2026-06-05 14:32:12'),
	(1, 41, '2026-06-05 14:32:12'),
	(1, 42, '2026-06-05 14:32:12'),
	(1, 43, '2026-06-05 14:32:12'),
	(1, 44, '2026-06-05 14:32:12'),
	(1, 45, '2026-06-05 14:32:12'),
	(1, 46, '2026-06-05 14:32:12'),
	(1, 47, '2026-06-05 14:32:12'),
	(1, 48, '2026-06-05 14:32:12'),
	(1, 49, '2026-06-05 14:32:12'),
	(1, 50, '2026-06-05 14:32:12'),
	(1, 51, '2026-06-05 14:32:12'),
	(1, 52, '2026-06-05 14:32:12'),
	(1, 53, '2026-06-05 14:32:12'),
	(1, 54, '2026-06-05 14:32:12'),
	(1, 55, '2026-06-05 14:32:12'),
	(1, 56, '2026-06-05 14:32:12'),
	(1, 57, '2026-06-05 14:32:12'),
	(1, 58, '2026-06-05 14:32:12'),
	(1, 59, '2026-06-05 14:32:12'),
	(1, 60, '2026-06-05 14:32:12'),
	(1, 61, '2026-06-05 14:32:12'),
	(1, 62, '2026-06-05 14:32:12'),
	(1, 63, '2026-06-05 14:32:12'),
	(1, 64, '2026-06-05 14:32:12'),
	(1, 65, '2026-06-05 14:32:12'),
	(1, 66, '2026-06-05 14:32:12'),
	(1, 67, '2026-06-05 14:32:12'),
	(1, 68, '2026-06-05 14:32:12'),
	(1, 69, '2026-06-05 14:32:12'),
	(1, 70, '2026-06-05 14:32:12'),
	(1, 71, '2026-06-05 14:32:12'),
	(1, 82, '2026-06-05 09:17:47'),
	(1, 83, '2026-06-05 09:17:47'),
	(1, 84, '2026-06-05 09:17:47'),
	(1, 85, '2026-06-05 09:17:47'),
	(1, 86, '2026-06-05 21:31:19'),
	(1, 87, '2026-06-05 21:31:19'),
	(1, 88, '2026-06-05 21:31:19'),
	(1, 89, '2026-06-05 21:31:19'),
	(1, 90, '2026-06-05 21:31:19'),
	(1, 91, '2026-06-05 21:31:19'),
	(1, 92, '2026-06-05 21:31:19'),
	(1, 93, '2026-06-05 21:31:19'),
	(1, 139, '2026-06-05 15:22:26'),
	(1, 140, '2026-06-05 15:22:26'),
	(1, 141, '2026-06-05 15:22:26'),
	(1, 142, '2026-06-06 04:07:47'),
	(1, 143, '2026-06-06 04:07:47'),
	(1, 144, '2026-06-06 04:07:47'),
	(1, 145, '2026-06-06 04:07:47'),
	(1, 146, '2026-06-06 04:07:47'),
	(1, 147, '2026-06-06 04:07:47'),
	(1, 148, '2026-06-06 04:07:47'),
	(1, 149, '2026-06-06 04:07:47'),
	(1, 150, '2026-06-06 04:07:47'),
	(1, 151, '2026-06-06 04:07:47'),
	(2, 1, '2026-06-05 14:32:12'),
	(2, 7, '2026-06-05 14:32:12'),
	(2, 8, '2026-06-05 14:32:12'),
	(2, 9, '2026-06-05 14:32:12'),
	(2, 10, '2026-06-05 14:32:12'),
	(2, 11, '2026-06-05 14:32:12'),
	(2, 12, '2026-06-05 14:32:12'),
	(2, 13, '2026-06-05 14:32:12'),
	(2, 14, '2026-06-05 14:32:12'),
	(2, 15, '2026-06-05 14:32:12'),
	(2, 16, '2026-06-05 14:32:12'),
	(2, 17, '2026-06-05 14:32:12'),
	(2, 18, '2026-06-05 14:32:12'),
	(2, 19, '2026-06-05 14:32:12'),
	(2, 23, '2026-06-05 14:32:12'),
	(2, 25, '2026-06-05 14:32:12'),
	(2, 26, '2026-06-05 14:32:12'),
	(2, 27, '2026-06-05 14:32:12'),
	(2, 28, '2026-06-05 14:32:12'),
	(2, 29, '2026-06-05 14:32:12'),
	(2, 30, '2026-06-05 14:32:12'),
	(2, 31, '2026-06-05 14:32:12'),
	(2, 32, '2026-06-05 14:32:12'),
	(2, 33, '2026-06-05 14:32:12'),
	(2, 34, '2026-06-05 14:32:12'),
	(2, 35, '2026-06-05 14:32:12'),
	(2, 36, '2026-06-05 14:32:12'),
	(2, 37, '2026-06-05 14:32:12'),
	(2, 38, '2026-06-05 14:32:12'),
	(2, 39, '2026-06-05 14:32:12'),
	(2, 40, '2026-06-05 14:32:12'),
	(2, 41, '2026-06-05 14:32:12'),
	(2, 42, '2026-06-05 14:32:12'),
	(2, 43, '2026-06-05 14:32:12'),
	(2, 44, '2026-06-05 14:32:12'),
	(2, 45, '2026-06-05 14:32:12'),
	(2, 46, '2026-06-05 14:32:12'),
	(2, 47, '2026-06-05 14:32:12'),
	(2, 48, '2026-06-05 14:32:12'),
	(2, 49, '2026-06-05 14:32:12'),
	(2, 53, '2026-06-05 21:31:19'),
	(2, 54, '2026-06-05 14:32:12'),
	(2, 56, '2026-06-05 14:32:12'),
	(2, 57, '2026-06-05 14:32:12'),
	(2, 58, '2026-06-05 14:32:12'),
	(2, 59, '2026-06-05 14:32:12'),
	(2, 60, '2026-06-05 14:32:12'),
	(2, 61, '2026-06-05 14:32:12'),
	(2, 62, '2026-06-05 14:32:12'),
	(2, 64, '2026-06-05 14:32:12'),
	(2, 65, '2026-06-05 14:32:12'),
	(2, 66, '2026-06-05 14:32:12'),
	(2, 67, '2026-06-05 14:32:12'),
	(2, 68, '2026-06-05 14:32:12'),
	(2, 70, '2026-06-05 14:32:12'),
	(2, 71, '2026-06-05 14:32:12'),
	(2, 82, '2026-06-05 09:17:47'),
	(2, 83, '2026-06-05 09:17:47'),
	(2, 91, '2026-06-06 04:07:47'),
	(2, 92, '2026-06-05 21:31:19'),
	(2, 139, '2026-06-05 15:22:26'),
	(2, 141, '2026-06-05 15:22:26'),
	(2, 142, '2026-06-06 04:07:47'),
	(2, 143, '2026-06-06 04:07:47'),
	(2, 144, '2026-06-06 04:07:47'),
	(2, 145, '2026-06-06 04:07:47'),
	(2, 146, '2026-06-06 04:07:47'),
	(2, 147, '2026-06-06 04:07:47'),
	(2, 148, '2026-06-06 04:07:47'),
	(2, 149, '2026-06-06 04:07:47'),
	(2, 150, '2026-06-06 04:07:47'),
	(2, 151, '2026-06-06 04:07:47'),
	(3, 1, '2026-06-05 14:32:12'),
	(3, 25, '2026-06-05 14:32:12'),
	(3, 26, '2026-06-05 14:32:12'),
	(3, 27, '2026-06-05 14:32:12'),
	(3, 28, '2026-06-05 14:32:12'),
	(3, 32, '2026-06-05 14:32:12'),
	(3, 33, '2026-06-05 14:32:12'),
	(3, 34, '2026-06-05 14:32:12'),
	(3, 35, '2026-06-05 14:32:12'),
	(3, 37, '2026-06-05 14:32:12'),
	(3, 38, '2026-06-05 14:32:12'),
	(3, 39, '2026-06-05 14:32:12'),
	(3, 43, '2026-06-05 14:32:12'),
	(3, 44, '2026-06-05 14:32:12'),
	(3, 54, '2026-06-05 14:32:12'),
	(3, 58, '2026-06-05 14:32:12'),
	(3, 60, '2026-06-05 14:32:12'),
	(3, 61, '2026-06-05 14:32:12'),
	(3, 62, '2026-06-05 14:32:12'),
	(3, 66, '2026-06-05 14:32:12'),
	(3, 68, '2026-06-05 14:32:12'),
	(3, 71, '2026-06-05 14:32:12'),
	(3, 82, '2026-06-05 09:17:47'),
	(3, 83, '2026-06-05 09:17:47'),
	(4, 1, '2026-06-05 14:32:12'),
	(4, 25, '2026-06-05 14:32:12'),
	(4, 26, '2026-06-05 14:32:12'),
	(4, 32, '2026-06-05 14:32:12'),
	(4, 33, '2026-06-05 14:32:12'),
	(4, 34, '2026-06-05 14:32:12'),
	(4, 35, '2026-06-05 14:32:12'),
	(4, 37, '2026-06-05 14:32:12'),
	(4, 38, '2026-06-05 14:32:12'),
	(4, 39, '2026-06-05 14:32:12'),
	(4, 43, '2026-06-05 14:32:12'),
	(4, 44, '2026-06-05 14:32:12'),
	(4, 58, '2026-06-05 14:32:12'),
	(4, 60, '2026-06-05 14:32:12'),
	(4, 82, '2026-06-05 09:17:47'),
	(4, 83, '2026-06-05 09:17:47'),
	(5, 1, '2026-06-05 14:32:12'),
	(5, 2, '2026-06-05 14:32:12'),
	(5, 3, '2026-06-05 14:32:12'),
	(5, 7, '2026-06-05 14:32:12'),
	(5, 8, '2026-06-05 14:32:12'),
	(5, 12, '2026-06-05 14:32:12'),
	(5, 13, '2026-06-05 14:32:12'),
	(5, 18, '2026-06-05 14:32:12'),
	(5, 19, '2026-06-05 14:32:12'),
	(5, 25, '2026-06-05 14:32:12'),
	(5, 26, '2026-06-05 14:32:12'),
	(5, 32, '2026-06-05 14:32:12'),
	(5, 33, '2026-06-05 14:32:12'),
	(5, 38, '2026-06-05 14:32:12'),
	(5, 39, '2026-06-05 14:32:12'),
	(5, 43, '2026-06-05 14:32:12'),
	(5, 44, '2026-06-05 14:32:12'),
	(5, 48, '2026-06-05 14:32:12'),
	(5, 49, '2026-06-05 14:32:12'),
	(5, 53, '2026-06-05 14:32:12'),
	(5, 54, '2026-06-05 14:32:12'),
	(5, 56, '2026-06-05 14:32:12'),
	(5, 58, '2026-06-05 14:32:12'),
	(5, 60, '2026-06-05 14:32:12'),
	(5, 62, '2026-06-05 14:32:12'),
	(5, 71, '2026-06-05 14:32:12'),
	(5, 82, '2026-06-05 09:17:47'),
	(5, 83, '2026-06-05 09:17:47');

-- Dumping structure for table manajemen_message.roles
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
) ENGINE=InnoDB AUTO_INCREMENT=30 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.roles: ~5 rows (approximately)
INSERT INTO `roles` (`id`, `code`, `name`, `scope`, `description`, `is_system`, `is_active`, `created_at`, `updated_at`) VALUES
	(1, 'super_admin', 'Super Admin', 'system', 'Akses penuh seluruh sistem, seluruh instansi, konfigurasi, role, dan langganan.', 1, 1, '2026-06-05 14:32:12', '2026-06-05 15:22:26'),
	(2, 'admin', 'Admin Instansi', 'tenant', 'Pengelola utama dalam satu instansi.', 1, 1, '2026-06-05 14:32:12', '2026-06-05 15:22:26'),
	(3, 'petugas', 'Petugas', 'tenant', 'Petugas yang mengelola contact dan reminder dalam instansinya.', 1, 1, '2026-06-05 14:32:12', '2026-06-05 15:22:26'),
	(4, 'operator_reminder', 'Operator Reminder', 'tenant', 'Role tambahan khusus membuat, menjadwalkan, dan memonitor reminder.', 0, 1, '2026-06-05 14:32:12', '2026-06-05 15:22:26'),
	(5, 'viewer', 'Viewer / Auditor', 'tenant', 'Role baca saja untuk audit data dan laporan.', 0, 1, '2026-06-05 14:32:12', '2026-06-05 15:22:26');

-- Dumping structure for table manajemen_message.subscription_payments
CREATE TABLE IF NOT EXISTS `subscription_payments` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `subscription_id` bigint(20) NOT NULL,
  `instansi_id` bigint(20) NOT NULL,
  `amount` decimal(14,2) NOT NULL DEFAULT 0.00,
  `payment_method` varchar(50) NOT NULL DEFAULT 'transfer',
  `payment_status` enum('pending','verified','rejected') NOT NULL DEFAULT 'pending',
  `payment_at` datetime DEFAULT NULL,
  `proof_file_path` varchar(500) DEFAULT NULL,
  `proof_public_url` varchar(500) DEFAULT NULL,
  `notes` text DEFAULT NULL,
  `verified_by` bigint(20) DEFAULT NULL,
  `verified_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `idx_subscription_payments_subscription` (`subscription_id`),
  KEY `idx_subscription_payments_instansi_status` (`instansi_id`,`payment_status`,`created_at`),
  KEY `idx_subscription_payments_verified_by` (`verified_by`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.subscription_payments: ~2 rows (approximately)
INSERT INTO `subscription_payments` (`id`, `subscription_id`, `instansi_id`, `amount`, `payment_method`, `payment_status`, `payment_at`, `proof_file_path`, `proof_public_url`, `notes`, `verified_by`, `verified_at`, `created_at`, `updated_at`) VALUES
	(1, 1, 1, 0.00, 'transfer', 'pending', '2026-06-05 22:26:04', 'storage\\subscription-payments\\20260605222604_79fe056885e2.jpeg', 'http://localhost:8000/storage/subscription-payments/20260605222604_79fe056885e2.jpeg', '', NULL, NULL, '2026-06-05 22:26:04', '2026-06-05 22:26:04'),
	(2, 4, 3, 99000.00, 'transfer', 'rejected', '2026-06-05 23:01:01', 'storage\\subscription-payments\\20260605230100_eca81ad7d6fd.png', '/storage/subscription-payments/20260605230100_eca81ad7d6fd.png', '', 1, '2026-06-05 23:39:07', '2026-06-05 23:01:01', '2026-06-05 23:39:07');

-- Dumping structure for table manajemen_message.subscription_plans
CREATE TABLE IF NOT EXISTS `subscription_plans` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `code` varchar(50) NOT NULL,
  `name` varchar(100) NOT NULL,
  `description` text DEFAULT NULL,
  `price_monthly` decimal(14,2) NOT NULL DEFAULT 0.00,
  `price_yearly` decimal(14,2) NOT NULL DEFAULT 0.00,
  `max_contacts` int(11) NOT NULL DEFAULT 100,
  `max_petugas` int(11) NOT NULL DEFAULT 5,
  `max_reminders_per_month` int(11) NOT NULL DEFAULT 1000,
  `max_messages_per_day` int(11) NOT NULL DEFAULT 500,
  `max_whatsapp_messages_per_month` int(11) NOT NULL DEFAULT 3000,
  `max_telegram_messages_per_month` int(11) NOT NULL DEFAULT 1000,
  `can_use_whatsapp` tinyint(4) NOT NULL DEFAULT 1,
  `can_use_telegram` tinyint(4) NOT NULL DEFAULT 0,
  `can_use_api` tinyint(4) NOT NULL DEFAULT 0,
  `status` tinyint(4) NOT NULL DEFAULT 1,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_subscription_plans_code` (`code`)
) ENGINE=InnoDB AUTO_INCREMENT=12 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.subscription_plans: ~4 rows (approximately)
INSERT INTO `subscription_plans` (`id`, `code`, `name`, `description`, `price_monthly`, `price_yearly`, `max_contacts`, `max_petugas`, `max_reminders_per_month`, `max_messages_per_day`, `max_whatsapp_messages_per_month`, `max_telegram_messages_per_month`, `can_use_whatsapp`, `can_use_telegram`, `can_use_api`, `status`, `created_at`, `updated_at`) VALUES
	(1, 'free', 'Free', 'Uji coba instansi kecil. 1 reminder otomatis per jadwal.', 0.00, 0.00, 100, 3, 500, 100, 300, 1000, 1, 0, 0, 1, '2026-06-05 14:32:51', '2026-06-06 09:11:46'),
	(2, 'pro', 'Pro', 'Operasional rutin multi-petugas dengan WA dan Telegram.', 99000.00, 990000.00, 5000, 25, 50000, 3000, 6000, 3000, 1, 1, 0, 1, '2026-06-05 14:32:51', '2026-06-05 15:22:26'),
	(3, 'enterprise', 'Enterprise', 'Banyak cabang, integrasi API, dan quota tinggi.', 0.00, 0.00, 100000, 500, 1000000, 50000, 100000, 50000, 1, 1, 1, 1, '2026-06-05 14:32:51', '2026-06-05 15:22:26'),
	(11, 'basic', 'Basic', 'Paket awal untuk instansi kecil yang mulai rutin menggunakan reminder.', 49000.00, 490000.00, 1000, 10, 5000, 500, 1500, 500, 1, 1, 0, 1, '2026-06-06 04:07:47', '2026-06-06 04:07:47');

-- Dumping structure for table manajemen_message.subscription_usages
CREATE TABLE IF NOT EXISTS `subscription_usages` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) NOT NULL,
  `period_ym` char(7) NOT NULL COMMENT 'YYYY-MM',
  `contacts_count` int(11) NOT NULL DEFAULT 0,
  `petugas_count` int(11) NOT NULL DEFAULT 0,
  `reminders_created` int(11) NOT NULL DEFAULT 0,
  `messages_sent` int(11) NOT NULL DEFAULT 0,
  `messages_failed` int(11) NOT NULL DEFAULT 0,
  `whatsapp_sent` int(11) NOT NULL DEFAULT 0,
  `whatsapp_failed` int(11) NOT NULL DEFAULT 0,
  `telegram_sent` int(11) NOT NULL DEFAULT 0,
  `telegram_failed` int(11) NOT NULL DEFAULT 0,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime DEFAULT NULL ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_subscription_usages_tenant_period` (`instansi_id`,`period_ym`),
  KEY `idx_subscription_usages_period` (`period_ym`),
  CONSTRAINT `fk_subscription_usages_instansi` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=39 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.subscription_usages: ~1 rows (approximately)
INSERT INTO `subscription_usages` (`id`, `instansi_id`, `period_ym`, `contacts_count`, `petugas_count`, `reminders_created`, `messages_sent`, `messages_failed`, `whatsapp_sent`, `whatsapp_failed`, `telegram_sent`, `telegram_failed`, `created_at`, `updated_at`) VALUES
	(1, 1, '2026-06', 0, 0, 22, 17, 1, 0, 0, 17, 1, '2026-06-05 14:39:16', '2026-06-08 12:03:51'),
	(13, 2, '2026-06', 0, 0, 1, 0, 1, 0, 0, 0, 1, '2026-06-06 12:19:15', '2026-06-06 12:19:19');

-- Dumping structure for table manajemen_message.template_messages
CREATE TABLE IF NOT EXISTS `template_messages` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `instansi_id` bigint(20) NOT NULL,
  `id_jenis_template` bigint(20) NOT NULL,
  `message` longtext NOT NULL,
  `status` tinyint(4) DEFAULT 1,
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `instansi_id` (`instansi_id`,`id_jenis_template`),
  KEY `id_jenis_template` (`id_jenis_template`),
  KEY `idx_template_messages_tenant_status` (`instansi_id`,`status`),
  KEY `idx_template_messages_instansi_status` (`instansi_id`,`status`,`id_jenis_template`),
  CONSTRAINT `template_messages_ibfk_1` FOREIGN KEY (`instansi_id`) REFERENCES `instansi` (`id`),
  CONSTRAINT `template_messages_ibfk_2` FOREIGN KEY (`id_jenis_template`) REFERENCES `jenis_template` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- Dumping data for table manajemen_message.template_messages: ~3 rows (approximately)
INSERT INTO `template_messages` (`id`, `instansi_id`, `id_jenis_template`, `message`, `status`, `created_at`, `updated_at`) VALUES
	(4, 1, 1, 'Dengan hormat, kami dari Unit Transfusi Darah RSUD Prof. H. Muhammad Yamin, S.H menyampaikan permohonan maaf atas gangguan waktunya. Melalui pesan ini, kami mengingatkan kembali jadwal Bapak/Ibu untuk kegiatan donor darah yang telah dijadwalkan pada tanggal yang telah ditentukan. Kami sangat mengharapkan kehadiran Bapak/Ibu tepat waktu sesuai jadwal, guna mendukung ketersediaan stok darah bagi pasien yang membutuhkan. Atas perhatian dan kerja sama Bapak/Ibu, kami ucapkan terima kasih.', 1, '2026-05-12 11:19:51', '2026-05-12 11:19:51'),
	(5, 1, 3, 'Dengan hormat, kami dari Apotek RSUD Prof. H. Muhammad Yamin, S.H menyampaikan pengingat bahwa Bapak/Ibu memiliki jadwal kontrol ulang pada tanggal yang telah ditentukan. Kami mengharapkan kehadiran Bapak/Ibu tepat waktu sesuai jadwal kontrol agar proses pemantauan dan pemulihan kesehatan dapat berjalan dengan optimal. Terima kasih atas perhatian dan kerja samanya.', 1, '2026-05-12 11:20:12', '2026-06-05 14:38:46'),
	(6, 1, 5, '3434343434343', 1, '2026-06-06 09:11:01', '2026-06-06 09:11:01'),
	(7, 2, 1, 'asasasasasas', 1, '2026-06-06 12:19:03', '2026-06-06 12:19:03');

-- Dumping structure for trigger manajemen_message.akun_after_delete
SET @OLDTMP_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO';
DELIMITER //
CREATE TRIGGER `akun_after_delete` AFTER DELETE ON `akun` FOR EACH ROW
BEGIN
  UPDATE `petugas`
  SET `is_have_account` = IF(EXISTS (SELECT 1 FROM `akun` a WHERE a.`id_petugas` = OLD.`id_petugas`), 1, 0),
      `updated_at` = NOW()
  WHERE `id` = OLD.`id_petugas`;
END//
DELIMITER ;
SET SQL_MODE=@OLDTMP_SQL_MODE;

-- Dumping structure for trigger manajemen_message.akun_after_insert
SET @OLDTMP_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO';
DELIMITER //
CREATE TRIGGER `akun_after_insert` AFTER INSERT ON `akun` FOR EACH ROW
BEGIN
  UPDATE `petugas`
  SET `is_have_account` = 1,
      `updated_at` = NOW()
  WHERE `id` = NEW.`id_petugas`;
END//
DELIMITER ;
SET SQL_MODE=@OLDTMP_SQL_MODE;

-- Dumping structure for trigger manajemen_message.akun_after_update
SET @OLDTMP_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO';
DELIMITER //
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
DELIMITER ;
SET SQL_MODE=@OLDTMP_SQL_MODE;

-- Dumping structure for trigger manajemen_message.reminder_before_insert
SET @OLDTMP_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO';
DELIMITER //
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
DELIMITER ;
SET SQL_MODE=@OLDTMP_SQL_MODE;

-- Dumping structure for trigger manajemen_message.reminder_before_update
SET @OLDTMP_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO';
DELIMITER //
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
SET SQL_MODE=@OLDTMP_SQL_MODE;

-- Removing temporary table and create final VIEW structure
DROP TABLE IF EXISTS `delivery_logs`;
CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `delivery_logs` AS SELECT * FROM `notification_delivery_logs` 
;

-- Removing temporary table and create final VIEW structure
DROP TABLE IF EXISTS `reminders`;
CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `reminders` AS SELECT * FROM `reminder` 
;

/*!40103 SET TIME_ZONE=IFNULL(@OLD_TIME_ZONE, 'system') */;
/*!40101 SET SQL_MODE=IFNULL(@OLD_SQL_MODE, '') */;
/*!40014 SET FOREIGN_KEY_CHECKS=IFNULL(@OLD_FOREIGN_KEY_CHECKS, 1) */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40111 SET SQL_NOTES=IFNULL(@OLD_SQL_NOTES, 1) */;
