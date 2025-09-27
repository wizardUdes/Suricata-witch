-- NetWatch 数据库UUID迁移脚本
-- 目标：将bigint自增ID迁移为UUID字符串
-- 执行前请确保已备份数据库

SET FOREIGN_KEY_CHECKS = 0;
SET SQL_MODE = 'NO_AUTO_VALUE_ON_ZERO';

-- 创建新数据库
CREATE DATABASE IF NOT EXISTS `netwatch` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `netwatch`;

-- 1. 创建UUID生成函数
DELIMITER $$
CREATE FUNCTION IF NOT EXISTS generate_uuid() RETURNS CHAR(36)
READS SQL DATA DETERMINISTIC
BEGIN
    RETURN UPPER(CONCAT(
        SUBSTRING(UUID(), 1, 8), '-',
        SUBSTRING(UUID(), 10, 4), '-',
        SUBSTRING(UUID(), 15, 4), '-',
        SUBSTRING(UUID(), 20, 4), '-',
        SUBSTRING(UUID(), 25, 12)
    ));
END$$
DELIMITER ;

-- 2. 创建临时映射表存储ID对应关系
CREATE TABLE IF NOT EXISTS `id_mapping` (
    `old_id` BIGINT(20) NOT NULL,
    `new_uuid` VARCHAR(36) NOT NULL,
    `table_name` VARCHAR(50) NOT NULL,
    PRIMARY KEY (`old_id`, `table_name`)
) ENGINE=InnoDB;

-- 3. 创建新的rule_categories表（UUID版本）
DROP TABLE IF EXISTS `rule_categories_new`;
CREATE TABLE `rule_categories_new` (
    `id` VARCHAR(36) NOT NULL,
    `name` VARCHAR(50) NOT NULL,
    `description` VARCHAR(200) DEFAULT NULL,
    `parent_id` VARCHAR(36) DEFAULT NULL,
    `enabled` TINYINT(1) NOT NULL DEFAULT 1,
    `create_time` TIMESTAMP NULL DEFAULT NULL,
    `update_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    INDEX `idx_parent_id` (`parent_id`),
    INDEX `idx_enabled` (`enabled`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. 创建新的rules表（UUID版本）
DROP TABLE IF EXISTS `rules_new`;
CREATE TABLE `rules_new` (
    `id` VARCHAR(36) NOT NULL,
    `sid` INT(11) NOT NULL,
    `msg` VARCHAR(500) DEFAULT NULL,
    `content` TEXT NOT NULL,
    `category_id` VARCHAR(36) DEFAULT NULL,
    `enabled` TINYINT(1) NOT NULL DEFAULT 1,
    `create_time` TIMESTAMP NULL DEFAULT NULL,
    `update_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_sid` (`sid`),
    INDEX `idx_category_id` (`category_id`),
    INDEX `idx_enabled` (`enabled`),
    INDEX `idx_sid` (`sid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. 创建新的users表（UUID版本）
DROP TABLE IF EXISTS `users_new`;
CREATE TABLE `users_new` (
    `id` VARCHAR(36) NOT NULL,
    `username` VARCHAR(50) NOT NULL,
    `password` VARCHAR(255) NOT NULL,
    `email` VARCHAR(100) DEFAULT NULL,
    `enabled` TINYINT(1) NOT NULL DEFAULT 1,
    `create_time` TIMESTAMP NULL DEFAULT NULL,
    `update_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`),
    INDEX `idx_enabled` (`enabled`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 6. 创建新的nodes表（UUID版本）
DROP TABLE IF EXISTS `nodes_new`;
CREATE TABLE `nodes_new` (
    `id` VARCHAR(36) NOT NULL,
    `name` VARCHAR(50) NOT NULL,
    `ip` VARCHAR(50) NOT NULL,
    `port` INT(11) NOT NULL,
    `status` INT(11) NOT NULL DEFAULT 0,
    `version` VARCHAR(20) DEFAULT NULL,
    `description` VARCHAR(255) DEFAULT NULL,
    `config_path` VARCHAR(200) DEFAULT NULL,
    `nids_status` INT(11) DEFAULT 0,
    `last_seen` TIMESTAMP NULL DEFAULT NULL,
    `create_time` TIMESTAMP NULL DEFAULT NULL,
    `update_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_name` (`name`),
    INDEX `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 7. 创建其他支持表（UUID版本）
DROP TABLE IF EXISTS `operation_logs_new`;
CREATE TABLE `operation_logs_new` (
    `id` VARCHAR(36) NOT NULL,
    `user_id` VARCHAR(36) DEFAULT NULL,
    `operation` VARCHAR(100) NOT NULL,
    `resource_type` VARCHAR(50) DEFAULT NULL,
    `resource_id` VARCHAR(36) DEFAULT NULL,
    `details` TEXT DEFAULT NULL,
    `ip_address` VARCHAR(45) DEFAULT NULL,
    `user_agent` VARCHAR(500) DEFAULT NULL,
    `create_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    INDEX `idx_user_id` (`user_id`),
    INDEX `idx_operation` (`operation`),
    INDEX `idx_create_time` (`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `ip_whitelist_new`;
CREATE TABLE `ip_whitelist_new` (
    `id` VARCHAR(36) NOT NULL,
    `ip` VARCHAR(50) NOT NULL,
    `description` VARCHAR(200) DEFAULT NULL,
    `expire_time` TIMESTAMP NULL DEFAULT NULL,
    `create_time` TIMESTAMP NULL DEFAULT NULL,
    `update_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    INDEX `idx_ip` (`ip`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `sid_whitelist_new`;
CREATE TABLE `sid_whitelist_new` (
    `id` VARCHAR(36) NOT NULL,
    `sid` INT(11) NOT NULL,
    `description` VARCHAR(200) DEFAULT NULL,
    `expire_time` TIMESTAMP NULL DEFAULT NULL,
    `create_time` TIMESTAMP NULL DEFAULT NULL,
    `update_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    INDEX `idx_sid` (`sid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

COMMIT;