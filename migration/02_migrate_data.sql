-- 数据迁移脚本第二部分：数据迁移和UUID生成
-- 执行前确保第一部分脚本已成功执行

USE `netwatch`;
SET FOREIGN_KEY_CHECKS = 0;

-- 1. 迁移rule_categories数据并生成UUID映射
INSERT INTO `id_mapping` (`old_id`, `new_uuid`, `table_name`)
SELECT 
    rc.id,
    generate_uuid(),
    'rule_categories'
FROM `suricata_admin`.`rule_categories` rc;

-- 迁移rule_categories数据
INSERT INTO `rule_categories_new` (
    `id`, `name`, `description`, `parent_id`, `enabled`, `create_time`, `update_time`
)
SELECT 
    im.new_uuid,
    rc.name,
    rc.description,
    CASE 
        WHEN rc.parent_id IS NOT NULL THEN (
            SELECT im2.new_uuid 
            FROM `id_mapping` im2 
            WHERE im2.old_id = rc.parent_id 
            AND im2.table_name = 'rule_categories'
        )
        ELSE NULL
    END,
    rc.enabled,
    rc.create_time,
    rc.update_time
FROM `suricata_admin`.`rule_categories` rc
JOIN `id_mapping` im ON rc.id = im.old_id AND im.table_name = 'rule_categories';

-- 2. 迁移users数据（如果存在）
INSERT INTO `id_mapping` (`old_id`, `new_uuid`, `table_name`)
SELECT 
    u.id,
    generate_uuid(),
    'users'
FROM `suricata_admin`.`users` u
WHERE EXISTS (SELECT 1 FROM information_schema.tables 
              WHERE table_schema = 'suricata_admin' 
              AND table_name = 'users');

INSERT INTO `users_new` (
    `id`, `username`, `password`, `email`, `enabled`, `create_time`, `update_time`
)
SELECT 
    im.new_uuid,
    u.username,
    u.password,
    u.email,
    u.enabled,
    u.create_time,
    u.update_time
FROM `suricata_admin`.`users` u
JOIN `id_mapping` im ON u.id = im.old_id AND im.table_name = 'users'
WHERE EXISTS (SELECT 1 FROM information_schema.tables 
              WHERE table_schema = 'suricata_admin' 
              AND table_name = 'users');

-- 3. 迁移nodes数据
INSERT INTO `id_mapping` (`old_id`, `new_uuid`, `table_name`)
SELECT 
    n.id,
    generate_uuid(),
    'nodes'
FROM `suricata_admin`.`nodes` n;

INSERT INTO `nodes_new` (
    `id`, `name`, `ip`, `port`, `status`, `version`, `description`, 
    `config_path`, `nids_status`, `last_seen`, `create_time`, `update_time`
)
SELECT 
    im.new_uuid,
    n.name,
    n.ip,
    n.port,
    n.status,
    n.version,
    n.description,
    n.config_path,
    n.nids_status,
    n.last_seen,
    n.create_time,
    n.update_time
FROM `suricata_admin`.`nodes` n
JOIN `id_mapping` im ON n.id = im.old_id AND im.table_name = 'nodes';

-- 4. 迁移rules数据并生成UUID映射
INSERT INTO `id_mapping` (`old_id`, `new_uuid`, `table_name`)
SELECT 
    r.id,
    generate_uuid(),
    'rules'
FROM `suricata_admin`.`rules` r;

-- 迁移rules数据
INSERT INTO `rules_new` (
    `id`, `sid`, `msg`, `content`, `category_id`, `enabled`, `create_time`, `update_time`
)
SELECT 
    im.new_uuid,
    r.sid,
    r.msg,
    r.content,
    CASE 
        WHEN r.category_id IS NOT NULL THEN (
            SELECT im2.new_uuid 
            FROM `id_mapping` im2 
            WHERE im2.old_id = r.category_id 
            AND im2.table_name = 'rule_categories'
        )
        ELSE NULL
    END,
    r.enabled,
    r.create_time,
    r.update_time
FROM `suricata_admin`.`rules` r
JOIN `id_mapping` im ON r.id = im.old_id AND im.table_name = 'rules';

-- 5. 迁移白名单数据
INSERT INTO `id_mapping` (`old_id`, `new_uuid`, `table_name`)
SELECT 
    iw.id,
    generate_uuid(),
    'ip_whitelist'
FROM `suricata_admin`.`ip_whitelist` iw;

INSERT INTO `ip_whitelist_new` (
    `id`, `ip`, `description`, `expire_time`, `create_time`, `update_time`
)
SELECT 
    im.new_uuid,
    iw.ip,
    iw.description,
    iw.expire_time,
    iw.create_time,
    iw.update_time
FROM `suricata_admin`.`ip_whitelist` iw
JOIN `id_mapping` im ON iw.id = im.old_id AND im.table_name = 'ip_whitelist';

INSERT INTO `id_mapping` (`old_id`, `new_uuid`, `table_name`)
SELECT 
    sw.id,
    generate_uuid(),
    'sid_whitelist'
FROM `suricata_admin`.`sid_whitelist` sw;

INSERT INTO `sid_whitelist_new` (
    `id`, `sid`, `description`, `expire_time`, `create_time`, `update_time`
)
SELECT 
    im.new_uuid,
    sw.sid,
    sw.description,
    sw.expire_time,
    sw.create_time,
    sw.update_time
FROM `suricata_admin`.`sid_whitelist` sw
JOIN `id_mapping` im ON sw.id = im.old_id AND im.table_name = 'sid_whitelist';

COMMIT;