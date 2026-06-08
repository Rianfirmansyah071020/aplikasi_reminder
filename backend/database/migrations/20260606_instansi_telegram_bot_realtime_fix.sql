CREATE DATABASE IF NOT EXISTS `manajemen_message`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE `manajemen_message`;

DELIMITER $$

DROP PROCEDURE IF EXISTS `mm_add_column_if_missing`$$
CREATE PROCEDURE `mm_add_column_if_missing`(
  IN p_table_name VARCHAR(128),
  IN p_column_name VARCHAR(128),
  IN p_column_definition TEXT
)
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = p_table_name
      AND COLUMN_NAME = p_column_name
  ) THEN
    SET @sql = CONCAT('ALTER TABLE `', p_table_name, '` ADD COLUMN `', p_column_name, '` ', p_column_definition);
    PREPARE stmt FROM @sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
  END IF;
END$$

DROP PROCEDURE IF EXISTS `mm_add_index_if_missing`$$
CREATE PROCEDURE `mm_add_index_if_missing`(
  IN p_table_name VARCHAR(128),
  IN p_index_name VARCHAR(128),
  IN p_index_definition TEXT
)
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = p_table_name
      AND INDEX_NAME = p_index_name
  ) THEN
    SET @sql = CONCAT('ALTER TABLE `', p_table_name, '` ADD INDEX `', p_index_name, '` ', p_index_definition);
    PREPARE stmt FROM @sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
  END IF;
END$$

DELIMITER ;

CALL `mm_add_column_if_missing`('instansi', 'token_telegram_bot', 'VARCHAR(255) NULL AFTER `token_instansi`');
CALL `mm_add_index_if_missing`('instansi', 'idx_instansi_token_telegram_bot', '(`token_telegram_bot`)');

-- Normalisasi token lama yang sempat disimpan dengan prefix bot.
UPDATE `instansi` SET `token_telegram_bot` = TRIM(SUBSTRING(TRIM(`token_telegram_bot`), 4)) WHERE `token_telegram_bot` IS NOT NULL AND LOWER(TRIM(`token_telegram_bot`)) LIKE 'bot%';

DROP PROCEDURE IF EXISTS `mm_add_column_if_missing`;
DROP PROCEDURE IF EXISTS `mm_add_index_if_missing`;
