-- Patch: permission tambahan untuk menu realtime/monitoring.
-- Aman dijalankan berulang kali pada database manajemen_message.

CREATE DATABASE IF NOT EXISTS manajemen_message;
USE manajemen_message;

CREATE TABLE IF NOT EXISTS permissions (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  code VARCHAR(100) NOT NULL UNIQUE,
  name VARCHAR(150) NOT NULL,
  module VARCHAR(80) NOT NULL,
  action VARCHAR(80) NOT NULL,
  description TEXT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NULL ON UPDATE CURRENT_TIMESTAMP
);

INSERT INTO permissions (code, name, module, action, description, created_at)
VALUES
  ('system_status.view', 'Lihat System Status', 'system_status', 'view', 'Melihat status service dan kesehatan sistem.', NOW()),
  ('delivery_logs.view', 'Lihat Delivery Logs', 'delivery_logs', 'view', 'Melihat log pengiriman reminder.', NOW()),
  ('reminder.manage', 'Kelola Reminder', 'reminder', 'manage', 'Akses penuh untuk modul reminder.', NOW()),
  ('petugas.manage', 'Kelola Petugas', 'petugas', 'manage', 'Akses penuh untuk modul petugas.', NOW()),
  ('role.manage', 'Kelola Role', 'role', 'manage', 'Akses penuh untuk role dan permission.', NOW()),
  ('settings.manage', 'Kelola Konfigurasi', 'settings', 'manage', 'Akses penuh untuk konfigurasi aplikasi.', NOW())
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  module = VALUES(module),
  action = VALUES(action),
  description = VALUES(description),
  updated_at = NOW();

CREATE TABLE IF NOT EXISTS role_permissions (
  role_id BIGINT NOT NULL,
  permission_id BIGINT NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (role_id, permission_id)
);

-- Beri super_admin semua permission baru bila role super_admin tersedia.
INSERT IGNORE INTO role_permissions (role_id, permission_id, created_at)
SELECT r.id, p.id, NOW()
FROM roles r
JOIN permissions p ON p.code IN (
  'system_status.view',
  'delivery_logs.view',
  'reminder.manage',
  'petugas.manage',
  'role.manage',
  'settings.manage'
)
WHERE r.code = 'super_admin';

-- Admin tenant dapat melihat monitoring umum dan delivery logs bila role admin tersedia.
INSERT IGNORE INTO role_permissions (role_id, permission_id, created_at)
SELECT r.id, p.id, NOW()
FROM roles r
JOIN permissions p ON p.code IN ('delivery_logs.view', 'system_status.view')
WHERE r.code = 'admin';
