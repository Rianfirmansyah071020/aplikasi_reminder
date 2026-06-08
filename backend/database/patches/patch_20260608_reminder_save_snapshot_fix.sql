-- Patch: Fix penyimpanan reminder agar kompatibel dengan tabel reminder lama
-- Tanggal: 2026-06-08 11:35:00
-- Aman dijalankan berulang.

CREATE DATABASE IF NOT EXISTS `manajemen_message`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;

USE `manajemen_message`;

DELIMITER $$

DROP PROCEDURE IF EXISTS `sp_add_column_if_not_exists`$$
CREATE PROCEDURE `sp_add_column_if_not_exists`(
  IN p_table_name VARCHAR(128),
  IN p_column_name VARCHAR(128),
  IN p_column_definition TEXT
)
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = p_table_name
      AND COLUMN_NAME = p_column_name
  ) THEN
    SET @ddl = CONCAT('ALTER TABLE `', p_table_name, '` ADD COLUMN ', p_column_definition);
    PREPARE stmt FROM @ddl;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
  END IF;
END$$

DROP PROCEDURE IF EXISTS `sp_modify_column_if_exists`$$
CREATE PROCEDURE `sp_modify_column_if_exists`(
  IN p_table_name VARCHAR(128),
  IN p_column_name VARCHAR(128),
  IN p_column_definition TEXT
)
BEGIN
  IF EXISTS (
    SELECT 1
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = p_table_name
      AND COLUMN_NAME = p_column_name
  ) THEN
    SET @ddl = CONCAT('ALTER TABLE `', p_table_name, '` MODIFY COLUMN ', p_column_definition);
    PREPARE stmt FROM @ddl;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
  END IF;
END$$

DELIMITER ;

CALL `sp_add_column_if_not_exists`('reminder', 'token_instansi', '`token_instansi` varchar(100) NOT NULL DEFAULT ''0'' AFTER `id_contact`');
CALL `sp_add_column_if_not_exists`('reminder', 'phone', '`phone` varchar(50) NOT NULL DEFAULT '''' AFTER `token_instansi`');
CALL `sp_add_column_if_not_exists`('reminder', 'chat_id', '`chat_id` varchar(50) NOT NULL DEFAULT ''0'' AFTER `phone`');
CALL `sp_add_column_if_not_exists`('reminder', 'name', '`name` varchar(100) NOT NULL DEFAULT ''Bapak/Ibu'' AFTER `chat_id`');

CALL `sp_modify_column_if_exists`('reminder', 'token_instansi', '`token_instansi` varchar(100) NOT NULL DEFAULT ''0''');
CALL `sp_modify_column_if_exists`('reminder', 'phone', '`phone` varchar(50) NOT NULL DEFAULT ''''');
CALL `sp_modify_column_if_exists`('reminder', 'chat_id', '`chat_id` varchar(50) NOT NULL DEFAULT ''0''');
CALL `sp_modify_column_if_exists`('reminder', 'name', '`name` varchar(100) NOT NULL DEFAULT ''Bapak/Ibu''');

UPDATE `reminder` r
LEFT JOIN `contacts` c ON c.id = r.id_contact AND c.instansi_id = r.instansi_id
LEFT JOIN `instansi` i ON i.id = r.instansi_id
SET
  r.name = COALESCE(NULLIF(r.name, ''), NULLIF(c.name, ''), 'Bapak/Ibu'),
  r.phone = COALESCE(NULLIF(r.phone, ''), NULLIF(c.phone, ''), ''),
  r.chat_id = COALESCE(NULLIF(r.chat_id, ''), NULLIF(c.chat_id, ''), '0'),
  r.token_instansi = COALESCE(NULLIF(r.token_instansi, ''), NULLIF(i.token_instansi, ''), '0')
WHERE r.id_reminder IS NOT NULL;

DROP PROCEDURE IF EXISTS `sp_add_column_if_not_exists`;
DROP PROCEDURE IF EXISTS `sp_modify_column_if_exists`;
