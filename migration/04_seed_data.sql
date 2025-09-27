-- NetWatch 默认数据与用户（MySQL 8+）
-- 注意：如已存在相同唯一键记录，INSERT 将忽略或自行去重

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- 预置 UUID（固定，便于二次执行幂等）
-- admin 用户与角色
SET @ADMIN_USER_ID = '00000000-0000-0000-0000-000000000001';
SET @ADMIN_ROLE_ID = '00000000-0000-0000-0000-000000000011';
SET @USER_ROLE_ID  = '00000000-0000-0000-0000-000000000012';

-- 权限ID
SET @PERM_VIEW_ALERTS   = '00000000-0000-0000-0000-000000000101';
SET @PERM_MANAGE_ALERTS = '00000000-0000-0000-0000-000000000102';
SET @PERM_MANAGE_RULES  = '00000000-0000-0000-0000-000000000103';
SET @PERM_MANAGE_WHITE  = '00000000-0000-0000-0000-000000000104';
SET @PERM_SYSTEM_ADMIN  = '00000000-0000-0000-0000-000000000105';

-- 1) 角色
INSERT INTO roles (id, created_at, updated_at, name, display_name, description, status)
VALUES
(@ADMIN_ROLE_ID, NOW(), NOW(), 'admin', '系统管理员', '拥有系统全部权限', 1)
ON DUPLICATE KEY UPDATE updated_at = VALUES(updated_at);

INSERT INTO roles (id, created_at, updated_at, name, display_name, description, status)
VALUES
(@USER_ROLE_ID, NOW(), NOW(), 'user', '普通用户', '基础使用权限', 1)
ON DUPLICATE KEY UPDATE updated_at = VALUES(updated_at);

-- 2) 权限（可按需扩展资源/动作）
INSERT INTO permissions (id, created_at, updated_at, name, display_name, description, resource, action, type, status)
VALUES
(@PERM_VIEW_ALERTS,   NOW(), NOW(), 'view_alerts',   '查看告警',   '查看告警与详情',       'alerts', 'read',  2, 1),
(@PERM_MANAGE_ALERTS, NOW(), NOW(), 'manage_alerts', '管理告警',   '处理/忽略/导出告警',   'alerts', 'write', 2, 1),
(@PERM_MANAGE_RULES,  NOW(), NOW(), 'manage_rules',  '规则管理',   '增删改规则/分类',       'rules',  'write', 2, 1),
(@PERM_MANAGE_WHITE,  NOW(), NOW(), 'manage_whitelist', '白名单管理', '管理IP/SID白名单', 'whitelist','write',2, 1),
(@PERM_SYSTEM_ADMIN,  NOW(), NOW(), 'system_admin',  '系统管理',   '配置/用户/威胁情报',     'system', 'admin', 2, 1)
ON DUPLICATE KEY UPDATE updated_at = VALUES(updated_at);

-- 3) 角色-权限 绑定（admin 拥有全部）
INSERT IGNORE INTO role_permissions (role_id, permission_id)
VALUES
(@ADMIN_ROLE_ID, @PERM_VIEW_ALERTS),
(@ADMIN_ROLE_ID, @PERM_MANAGE_ALERTS),
(@ADMIN_ROLE_ID, @PERM_MANAGE_RULES),
(@ADMIN_ROLE_ID, @PERM_MANAGE_WHITE),
(@ADMIN_ROLE_ID, @PERM_SYSTEM_ADMIN);

-- 普通 user 仅查看告警（按需调整）
INSERT IGNORE INTO role_permissions (role_id, permission_id)
VALUES
(@USER_ROLE_ID, @PERM_VIEW_ALERTS);

-- 4) 默认管理员用户（用户名：admin / 密码：admin123）
-- 密码为 bcrypt 哈希（$2y$ 与 $2a$ 在 MySQL 里仅存文本，不影响；此处使用 $2y$ 兼容多数验证器）
-- 该哈希对应明文：admin123（强烈建议首次登录后尽快修改密码）
SET @ADMIN_EMAIL = 'admin@example.com';
SET @ADMIN_NAME  = 'admin';
SET @ADMIN_HASH  = '$2y$10$N9qo8uLOickgx2ZMRZo5e.fJ7fO3M7l8ZzQZC/7gv2Fne5DE5pIWy';

INSERT INTO users (id, created_at, updated_at, username, email, password, real_name, phone, avatar, status)
VALUES (@ADMIN_USER_ID, NOW(), NOW(), @ADMIN_NAME, @ADMIN_EMAIL, @ADMIN_HASH, 'Administrator', NULL, NULL, 1)
ON DUPLICATE KEY UPDATE updated_at = VALUES(updated_at);

-- 5) 用户-角色 绑定
INSERT IGNORE INTO user_roles (user_id, role_id)
VALUES (@ADMIN_USER_ID, @ADMIN_ROLE_ID);

-- 6) 系统配置默认项（按需扩展）
INSERT IGNORE INTO system_configs (id, created_at, updated_at, `key`, `value`, description, type, `group`, is_public)
VALUES
('00000000-0000-0000-0000-000000001001', NOW(), NOW(), 'site.title', 'NetWatch', '站点标题', 'string', 'general', true),
('00000000-0000-0000-0000-000000001002', NOW(), NOW(), 'site.locale', 'zh-CN', '默认语言', 'string', 'general', true),
('00000000-0000-0000-0000-000000001003', NOW(), NOW(), 'threat_intel.otx.enabled', 'true', '启用OTX', 'bool', 'threat_intel', false);

-- 7) 规则分类默认项（可选）
INSERT IGNORE INTO rule_categories (id, created_at, updated_at, name, description, parent_id, enabled)
VALUES
('00000000-0000-0000-0000-000000002001', NOW(), NOW(), 'Policy', '策略类', NULL, true),
('00000000-0000-0000-0000-000000002002', NOW(), NOW(), 'Malware', '恶意软件', NULL, true),
('00000000-0000-0000-0000-000000002003', NOW(), NOW(), 'Recon', '扫描/探测', NULL, true);

SET FOREIGN_KEY_CHECKS = 1;

