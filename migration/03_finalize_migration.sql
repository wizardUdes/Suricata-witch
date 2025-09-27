-- 数据迁移脚本第三部分：添加外键约束和最终化
-- 执行前确保前两部分脚本已成功执行

USE `netwatch`;

-- 1. 添加外键约束
-- rule_categories的自引用外键
ALTER TABLE `rule_categories_new` 
ADD CONSTRAINT `fk_rule_categories_parent` 
FOREIGN KEY (`parent_id`) REFERENCES `rule_categories_new` (`id`) 
ON DELETE SET NULL ON UPDATE CASCADE;

-- rules表的category_id外键
ALTER TABLE `rules_new` 
ADD CONSTRAINT `fk_rules_category` 
FOREIGN KEY (`category_id`) REFERENCES `rule_categories_new` (`id`) 
ON DELETE SET NULL ON UPDATE CASCADE;

-- 2. 重命名表（完成迁移）
-- 备份原表
RENAME TABLE `rule_categories_new` TO `rule_categories`;
RENAME TABLE `rules_new` TO `rules`;
RENAME TABLE `users_new` TO `users`;
RENAME TABLE `nodes_new` TO `nodes`;
RENAME TABLE `operation_logs_new` TO `operation_logs`;
RENAME TABLE `ip_whitelist_new` TO `ip_whitelist`;
RENAME TABLE `sid_whitelist_new` TO `sid_whitelist`;

-- 3. 创建系统配置表（新增）
CREATE TABLE IF NOT EXISTS `system_config` (
    `id` VARCHAR(36) NOT NULL,
    `config_key` VARCHAR(100) NOT NULL,
    `config_value` TEXT,
    `description` VARCHAR(200) DEFAULT NULL,
    `create_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_config_key` (`config_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. 创建角色和权限表（新增）
CREATE TABLE IF NOT EXISTS `roles` (
    `id` VARCHAR(36) NOT NULL,
    `name` VARCHAR(50) NOT NULL,
    `description` VARCHAR(200) DEFAULT NULL,
    `create_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `permissions` (
    `id` VARCHAR(36) NOT NULL,
    `name` VARCHAR(50) NOT NULL,
    `resource` VARCHAR(50) NOT NULL,
    `action` VARCHAR(50) NOT NULL,
    `description` VARCHAR(200) DEFAULT NULL,
    `create_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_permission` (`resource`, `action`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `user_roles` (
    `user_id` VARCHAR(36) NOT NULL,
    `role_id` VARCHAR(36) NOT NULL,
    `create_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`user_id`, `role_id`),
    CONSTRAINT `fk_user_roles_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_user_roles_role` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `role_permissions` (
    `role_id` VARCHAR(36) NOT NULL,
    `permission_id` VARCHAR(36) NOT NULL,
    `create_time` TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`role_id`, `permission_id`),
    CONSTRAINT `fk_role_permissions_role` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_role_permissions_permission` FOREIGN KEY (`permission_id`) REFERENCES `permissions` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. 插入默认数据
-- 插入默认角色
INSERT INTO `roles` (`id`, `name`, `description`) VALUES
(generate_uuid(), 'admin', '系统管理员'),
(generate_uuid(), 'operator', '操作员'),
(generate_uuid(), 'viewer', '查看者');

-- 插入默认权限
INSERT INTO `permissions` (`id`, `name`, `resource`, `action`, `description`) VALUES
(generate_uuid(), '查看规则', 'rules', 'read', '查看规则列表和详情'),
(generate_uuid(), '创建规则', 'rules', 'create', '创建新规则'),
(generate_uuid(), '更新规则', 'rules', 'update', '修改规则'),
(generate_uuid(), '删除规则', 'rules', 'delete', '删除规则'),
(generate_uuid(), '查看分类', 'categories', 'read', '查看规则分类'),
(generate_uuid(), '管理分类', 'categories', 'manage', '创建、修改、删除规则分类'),
(generate_uuid(), '查看节点', 'nodes', 'read', '查看节点信息'),
(generate_uuid(), '管理节点', 'nodes', 'manage', '管理节点配置'),
(generate_uuid(), '系统管理', 'system', 'admin', '系统配置和用户管理');

-- 6. 数据验证查询（用于检查迁移结果）
SELECT 
    '迁移统计' as type,
    'rule_categories' as table_name,
    COUNT(*) as count
FROM rule_categories
UNION ALL
SELECT 
    '迁移统计' as type,
    'rules' as table_name,
    COUNT(*) as count
FROM rules
UNION ALL
SELECT 
    '外键检查' as type,
    'rules_with_invalid_category' as table_name,
    COUNT(*) as count
FROM rules r
LEFT JOIN rule_categories rc ON r.category_id = rc.id
WHERE r.category_id IS NOT NULL AND rc.id IS NULL;

-- 7. 清理
-- DROP TABLE `id_mapping`;  -- 保留映射表以备后续参考
DROP FUNCTION IF EXISTS generate_uuid;

SET FOREIGN_KEY_CHECKS = 1;

-- 完成提示
SELECT 'UUID迁移完成！请检查上述统计数据确认迁移结果。' as message;

COMMIT;