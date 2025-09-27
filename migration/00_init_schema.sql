-- NetWatch 全量建表（MySQL 8+）
-- 注意：
-- 1) 若不需要外键，可去掉 FOREIGN KEY 子句
-- 2) JSON 字段使用 MySQL 8 的 JSON 类型；若使用老版本需改为 LONGTEXT
-- 3) GORM 带软删除：deleted_at 可索引

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- 通用：基础时间索引宏（可选）
-- CREATE INDEX 通用索引在具体表里已分别声明

-- ========== 用户/角色/权限 ==========

CREATE TABLE IF NOT EXISTS users (
  id              varchar(36)   PRIMARY KEY,
  created_at      datetime      NOT NULL,
  updated_at      datetime      NOT NULL,
  deleted_at      datetime      NULL,
  username        varchar(50)   NOT NULL UNIQUE,
  email           varchar(100)  NOT NULL UNIQUE,
  password        varchar(255)  NOT NULL,
  real_name       varchar(100)  NULL,
  phone           varchar(20)   NULL,
  avatar          varchar(255)  NULL,
  status          int           NOT NULL DEFAULT 1,
  last_login_at   datetime      NULL,
  last_login_ip   varchar(45)   NULL,
  KEY idx_users_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS roles (
  id              varchar(36)   PRIMARY KEY,
  created_at      datetime      NOT NULL,
  updated_at      datetime      NOT NULL,
  deleted_at      datetime      NULL,
  name            varchar(50)   NOT NULL UNIQUE,
  display_name    varchar(100)  NULL,
  description     varchar(255)  NULL,
  status          int           NOT NULL DEFAULT 1,
  KEY idx_roles_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS permissions (
  id              varchar(36)   PRIMARY KEY,
  created_at      datetime      NOT NULL,
  updated_at      datetime      NOT NULL,
  deleted_at      datetime      NULL,
  name            varchar(100)  NOT NULL UNIQUE,
  display_name    varchar(100)  NULL,
  description     varchar(255)  NULL,
  resource        varchar(100)  NOT NULL,
  action          varchar(50)   NOT NULL,
  type            int           NOT NULL DEFAULT 1,
  status          int           NOT NULL DEFAULT 1,
  KEY idx_permissions_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 多对多：user_roles
CREATE TABLE IF NOT EXISTS user_roles (
  user_id         varchar(36)   NOT NULL,
  role_id         varchar(36)   NOT NULL,
  PRIMARY KEY (user_id, role_id),
  CONSTRAINT fk_user_roles_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_user_roles_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 多对多：role_permissions
CREATE TABLE IF NOT EXISTS role_permissions (
  role_id         varchar(36)   NOT NULL,
  permission_id   varchar(36)   NOT NULL,
  PRIMARY KEY (role_id, permission_id),
  CONSTRAINT fk_role_permissions_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
  CONSTRAINT fk_role_permissions_permission FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ========== 操作日志 ==========
CREATE TABLE IF NOT EXISTS operation_logs (
  id            varchar(36)   PRIMARY KEY,
  created_at    datetime      NOT NULL,
  updated_at    datetime      NOT NULL,
  deleted_at    datetime      NULL,
  user_id       varchar(36)   NULL,
  username      varchar(50)   NULL,
  method        varchar(10)   NULL,
  path          varchar(255)  NULL,
  ip           varchar(45)   NULL,
  user_agent    varchar(500)  NULL,
  request_body  longtext      NULL,
  response      longtext      NULL,
  status_code   int           NULL,
  duration      bigint        NULL,
  KEY idx_operation_logs_deleted_at (deleted_at),
  KEY idx_operation_logs_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ========== 系统配置 ==========
CREATE TABLE IF NOT EXISTS system_configs (
  id            varchar(36)   PRIMARY KEY,
  created_at    datetime      NOT NULL,
  updated_at    datetime      NOT NULL,
  deleted_at    datetime      NULL,
  `key`         varchar(100)  NOT NULL UNIQUE,
  `value`       longtext      NULL,
  description   varchar(255)  NULL,
  type          varchar(20)   NULL,
  `group`       varchar(50)   NULL,
  is_public     boolean       NOT NULL DEFAULT false,
  KEY idx_system_configs_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ========== 告警 ==========
CREATE TABLE IF NOT EXISTS alerts (
  id               varchar(36)  PRIMARY KEY,
  created_at       datetime     NOT NULL,
  updated_at       datetime     NOT NULL,
  deleted_at       datetime     NULL,

  timestamp        datetime     NOT NULL,
  src_ip           varchar(45)  NULL,
  src_port         int          NULL,
  dest_ip          varchar(45)  NULL,
  dest_port        int          NULL,
  protocol         varchar(10)  NULL,
  app_protocol     varchar(20)  NULL,
  sid              int          NULL,
  signature        varchar(500) NULL,
  category         varchar(100) NULL,
  severity         int          NULL,
  action           varchar(20)  NULL,
  flow_id          bigint       NULL,
  payload          longtext     NULL,
  packet_info      json         NULL,
  http_info        json         NULL,
  tls_info         json         NULL,
  dns_info         json         NULL,
  event_type       varchar(50)  NULL,
  gid              int          NULL,
  details          json         NULL,
  status           int          NOT NULL DEFAULT 1,
  processed_at     datetime     NULL,
  processed_by     varchar(36)  NULL,
  notes            longtext     NULL,
  threat_level     int          NOT NULL DEFAULT 1,
  is_anomaly       boolean      NOT NULL DEFAULT false,
  ml_score         double       NULL,
  threat_intel_info json        NULL,
  ai_analysis      longtext     NULL,

  KEY idx_alerts_deleted_at (deleted_at),
  KEY idx_alerts_timestamp (timestamp),
  KEY idx_alerts_src_ip (src_ip),
  KEY idx_alerts_dest_ip (dest_ip),
  KEY idx_alerts_category (category),
  KEY idx_alerts_severity (severity),
  KEY idx_alerts_sid (sid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ========== 节点 ==========
CREATE TABLE IF NOT EXISTS nodes (
  id              varchar(36)  PRIMARY KEY,
  created_at      datetime     NOT NULL,
  updated_at      datetime     NOT NULL,
  deleted_at      datetime     NULL,
  name            varchar(100) NOT NULL,
  ip              varchar(45)  NOT NULL,
  port            int          NOT NULL DEFAULT 8080,
  status          int          NOT NULL DEFAULT 1,
  version         varchar(50)  NULL,
  last_seen       datetime     NULL,
  config_path     varchar(255) NULL,
  description     varchar(255) NULL,
  suricata_status int          NOT NULL DEFAULT 0,
  nids_status     int          NOT NULL DEFAULT 0,
  cpu_usage       double       NULL,
  memory_usage    double       NULL,
  disk_usage      double       NULL,
  network_in_rate double       NULL,
  network_out_rate double      NULL,
  alert_count     int          NULL,
  packet_count    bigint       NULL,
  drop_rate       double       NULL,
  UNIQUE KEY uk_nodes_name (name),
  KEY idx_nodes_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ========== 规则/分类/每日规则 ==========
CREATE TABLE IF NOT EXISTS rule_categories (
  id            varchar(36)  PRIMARY KEY,
  created_at    datetime     NOT NULL,
  updated_at    datetime     NOT NULL,
  deleted_at    datetime     NULL,
  name          varchar(50)  NOT NULL,
  description   varchar(200) NULL,
  parent_id     varchar(36)  NULL,
  enabled       boolean      NOT NULL DEFAULT true,
  KEY idx_rule_categories_deleted_at (deleted_at),
  KEY idx_rule_categories_parent_id (parent_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS rules (
  id             varchar(36)   PRIMARY KEY,
  created_at     datetime      NOT NULL,
  updated_at     datetime      NOT NULL,
  deleted_at     datetime      NULL,
  sid            int           NOT NULL UNIQUE,
  message        varchar(500)  NULL,
  classtype      varchar(100)  NULL,
  category       varchar(100)  NULL,
  category_id    varchar(36)   NULL,
  revision       int           NULL,
  file           varchar(255)  NULL,
  line           int           NULL,
  content        longtext      NULL,
  enabled        boolean       NOT NULL DEFAULT true,
  status         int           NOT NULL DEFAULT 1,
  updated_by     varchar(36)   NULL,
  KEY idx_rules_deleted_at (deleted_at),
  KEY idx_rules_category_id (category_id),
  CONSTRAINT fk_rules_category_id FOREIGN KEY (category_id) REFERENCES rule_categories(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS daily_rules (
  id               varchar(36)   PRIMARY KEY,
  created_at       datetime      NOT NULL,
  updated_at       datetime      NOT NULL,
  deleted_at       datetime      NULL,
  sid              int           NOT NULL,
  message          varchar(500)  NULL,
  content          longtext      NULL,
  category_id      varchar(36)   NULL,
  status           int           NOT NULL DEFAULT 0,
  review_comment   varchar(500)  NULL,
  reviewer_id      varchar(36)   NULL,
  reviewed_at      datetime      NULL,
  download_date    datetime      NOT NULL,
  KEY idx_daily_rules_deleted_at (deleted_at),
  KEY idx_daily_rules_category_id (category_id),
  KEY idx_daily_rules_sid (sid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ========== 白名单 ==========
CREATE TABLE IF NOT EXISTS whitelists (
  id                    varchar(36)  PRIMARY KEY,
  created_at            datetime     NOT NULL,
  updated_at            datetime     NOT NULL,
  deleted_at            datetime     NULL,
  type                  int          NOT NULL,
  value                 varchar(255) NOT NULL,
  second_value          varchar(255) NULL,
  description           varchar(500) NULL,
  status                int          NOT NULL DEFAULT 1,
  expires_at            datetime     NULL,
  created_by            varchar(36)  NULL,
  created_by_username   varchar(50)  NULL,
  updated_by            varchar(36)  NULL,
  updated_by_username   varchar(50)  NULL,
  hit_count             bigint       NOT NULL DEFAULT 0,
  last_hit_at           datetime     NULL,
  KEY idx_whitelists_deleted_at (deleted_at),
  KEY idx_whitelists_value (value),
  KEY idx_whitelists_type (type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

SET FOREIGN_KEY_CHECKS = 1;