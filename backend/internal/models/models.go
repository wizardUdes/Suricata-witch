package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel 基础模型
type BaseModel struct {
	ID        string         `json:"id" gorm:"type:varchar(36);primary_key"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// BeforeCreate 创建前钩子
func (base *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if base.ID == "" {
		base.ID = uuid.New().String()
	}
	return nil
}

// User 用户模型
type User struct {
	BaseModel
	Username    string     `json:"username" gorm:"uniqueIndex;not null;size:50" validate:"required,min=3,max=50"`
	Email       string     `json:"email" gorm:"uniqueIndex;not null;size:100" validate:"required,email"`
	Password    string     `json:"-" gorm:"not null;size:255"`
	RealName    string     `json:"real_name" gorm:"size:100"`
	Phone       string     `json:"phone" gorm:"size:20"`
	Avatar      string     `json:"avatar" gorm:"size:255"`
	Status      UserStatus `json:"status" gorm:"default:1"`
	LastLoginAt *time.Time `json:"last_login_at"`
	LastLoginIP string     `json:"last_login_ip" gorm:"size:45"`
	Roles       []Role     `json:"roles" gorm:"many2many:user_roles;"`
}

// UserStatus 用户状态
type UserStatus int

const (
	UserStatusInactive UserStatus = 0 // 未激活
	UserStatusActive   UserStatus = 1 // 激活
	UserStatusLocked   UserStatus = 2 // 锁定
)

// Role 角色模型
type Role struct {
	BaseModel
	Name        string       `json:"name" gorm:"uniqueIndex;not null;size:50" validate:"required"`
	DisplayName string       `json:"display_name" gorm:"size:100"`
	Description string       `json:"description" gorm:"size:255"`
	Status      RoleStatus   `json:"status" gorm:"default:1"`
	Users       []User       `json:"users" gorm:"many2many:user_roles;"`
	Permissions []Permission `json:"permissions" gorm:"many2many:role_permissions;"`
}

// RoleStatus 角色状态
type RoleStatus int

const (
	RoleStatusInactive RoleStatus = 0 // 未激活
	RoleStatusActive   RoleStatus = 1 // 激活
)

// Permission 权限模型
type Permission struct {
	BaseModel
	Name        string           `json:"name" gorm:"uniqueIndex;not null;size:100" validate:"required"`
	DisplayName string           `json:"display_name" gorm:"size:100"`
	Description string           `json:"description" gorm:"size:255"`
	Resource    string           `json:"resource" gorm:"not null;size:100"`
	Action      string           `json:"action" gorm:"not null;size:50"`
	Type        PermissionType   `json:"type" gorm:"default:1"`
	Status      PermissionStatus `json:"status" gorm:"default:1"`
	Roles       []Role           `json:"roles" gorm:"many2many:role_permissions;"`
}

// PermissionType 权限类型
type PermissionType int

const (
	PermissionTypeMenu   PermissionType = 1 // 菜单权限
	PermissionTypeAPI    PermissionType = 2 // API权限
	PermissionTypeButton PermissionType = 3 // 按钮权限
)

// PermissionStatus 权限状态
type PermissionStatus int

const (
	PermissionStatusInactive PermissionStatus = 0 // 未激活
	PermissionStatusActive   PermissionStatus = 1 // 激活
)

// OperationLog 操作日志模型
type OperationLog struct {
	BaseModel
	UserID      string `json:"user_id" gorm:"size:36"`
	Username    string `json:"username" gorm:"size:50"`
	Method      string `json:"method" gorm:"size:10"`
	Path        string `json:"path" gorm:"size:255"`
	IP          string `json:"ip" gorm:"size:45"`
	UserAgent   string `json:"user_agent" gorm:"size:500"`
	RequestBody string `json:"request_body" gorm:"type:text"`
	Response    string `json:"response" gorm:"type:text"`
	StatusCode  int    `json:"status_code"`
	Duration    int64  `json:"duration"` // 毫秒
}

// SystemConfig 系统配置模型
type SystemConfig struct {
	BaseModel
	Key         string `json:"key" gorm:"uniqueIndex;not null;size:100"`
	Value       string `json:"value" gorm:"type:text"`
	Description string `json:"description" gorm:"size:255"`
	Type        string `json:"type" gorm:"size:20"` // string, int, bool, json
	Group       string `json:"group" gorm:"size:50"`
	IsPublic    bool   `json:"is_public" gorm:"default:false"`
}

// Alert 告警模型
type Alert struct {
	BaseModel
	Timestamp       time.Time              `json:"timestamp" gorm:"index"`
	SrcIP           string                 `json:"src_ip" gorm:"size:45;index"`
	SrcPort         int                    `json:"src_port"`
	DestIP          string                 `json:"dest_ip" gorm:"size:45;index"`
	DestPort        int                    `json:"dest_port"`
	Protocol        string                 `json:"protocol" gorm:"size:10"`
	AppProtocol     string                 `json:"app_protocol" gorm:"size:20"`
	Sid             int                    `json:"sid" gorm:"index"`
	Signature       string                 `json:"signature" gorm:"size:500"`
	Category        string                 `json:"category" gorm:"size:100;index"`
	Severity        int                    `json:"severity" gorm:"index"`
	Action          string                 `json:"action" gorm:"size:20"`
	FlowID          int64                  `json:"flow_id"`
	Payload         string                 `json:"payload" gorm:"type:text"`
	PacketInfo      string                 `json:"packet_info" gorm:"type:json"`
	HTTPInfo        string                 `json:"http_info" gorm:"type:json"`
	TLSInfo         string                 `json:"tls_info" gorm:"type:json"`
	DNSInfo         string                 `json:"dns_info" gorm:"type:json"`
	EventType       string                 `json:"event_type" gorm:"size:50"`     // 新增：事件类型
	GID             int                    `json:"gid"`                           // 新增：组ID
	Details         string                 `json:"details" gorm:"type:json"`      // 新增：详细信息JSON
	Status          AlertStatus            `json:"status" gorm:"default:1"`
	ProcessedAt     *time.Time             `json:"processed_at"`
	ProcessedBy     string                 `json:"processed_by" gorm:"size:36"`
	Notes           string                 `json:"notes" gorm:"type:text"`
	ThreatLevel     int                    `json:"threat_level" gorm:"default:1"` // 1-5
	IsAnomaly       bool                   `json:"is_anomaly" gorm:"default:false"`
	MLScore         float64                `json:"ml_score"`
	ThreatIntelInfo string                 `json:"threat_intel_info" gorm:"type:json"`
	AIAnalysis      string                 `json:"ai_analysis" gorm:"type:text"`
}

// AlertStatus 告警状态
type AlertStatus int

const (
	AlertStatusNew        AlertStatus = 1 // 新告警
	AlertStatusProcessing AlertStatus = 2 // 处理中
	AlertStatusResolved   AlertStatus = 3 // 已解决
	AlertStatusIgnored    AlertStatus = 4 // 已忽略
	AlertStatusFalsePositive AlertStatus = 5 // 误报
)

// Node 节点模型
type Node struct {
	BaseModel
	Name            string     `json:"name" gorm:"not null;size:100" validate:"required"`
	IP              string     `json:"ip" gorm:"not null;size:45" validate:"required,ip"`
	Port            int        `json:"port" gorm:"default:8080"`
	Status          NodeStatus `json:"status" gorm:"default:1"`
	Version         string     `json:"version" gorm:"size:50"`
	LastSeen        *time.Time `json:"last_seen"`
	ConfigPath      string     `json:"config_path" gorm:"size:255"`
	Description     string     `json:"description" gorm:"size:255"`        // 从Java版本添加
	SuricataStatus  int        `json:"suricata_status" gorm:"default:0"`
	NidsStatus      int        `json:"nids_status" gorm:"default:0"`       // 从Java版本添加
	CPUUsage        float64    `json:"cpu_usage"`
	MemoryUsage     float64    `json:"memory_usage"`
	DiskUsage       float64    `json:"disk_usage"`
	NetworkInRate   float64    `json:"network_in_rate"`
	NetworkOutRate  float64    `json:"network_out_rate"`
	AlertCount      int        `json:"alert_count"`
	PacketCount     int64      `json:"packet_count"`
	DropRate        float64    `json:"drop_rate"`
}

// NodeStatus 节点状态
type NodeStatus int

const (
	NodeStatusOffline NodeStatus = 0 // 离线
	NodeStatusOnline  NodeStatus = 1 // 在线
	NodeStatusError   NodeStatus = 2 // 错误
)

// Rule 规则模型
type Rule struct {
	BaseModel
	Sid            int           `json:"sid" gorm:"uniqueIndex;not null"`
	Message        string        `json:"message" gorm:"size:500"`
	Classtype      string        `json:"classtype" gorm:"size:100"`
	Category       string        `json:"category" gorm:"size:100"`
	CategoryID     *string       `json:"category_id" gorm:"size:36"`        // 关联规则分类ID，可为空
	RuleCategory   *RuleCategory `json:"rule_category,omitempty" gorm:"foreignKey:CategoryID;references:ID"`
	Revision       int           `json:"revision"`
	File           string        `json:"file" gorm:"size:255"`
	Line           int           `json:"line"`
	Content        string        `json:"content" gorm:"type:text"`
	Enabled        bool          `json:"enabled" gorm:"default:true"`
	Status         RuleStatus    `json:"status" gorm:"default:1"`
	UpdatedBy      string        `json:"updated_by" gorm:"size:36"`
}

// RuleStatus 规则状态
type RuleStatus int

const (
	RuleStatusInactive RuleStatus = 0 // 未激活
	RuleStatusActive   RuleStatus = 1 // 激活
)

// RuleCategory 规则分类模型
type RuleCategory struct {
	BaseModel
	Name        string `json:"name" gorm:"not null;size:50"`
	Description string `json:"description" gorm:"size:200"`
	ParentID    *string `json:"parent_id" gorm:"size:36"`              // 父分类ID，可为空
	Enabled     bool   `json:"enabled" gorm:"default:true"`
}

// DailyRule 每日新增规则模型
type DailyRule struct {
	BaseModel
	Sid           int       `json:"sid" gorm:"not null"`
	Message       string    `json:"message" gorm:"size:500"`
	Content       string    `json:"content" gorm:"type:text"`
	CategoryID    string    `json:"category_id" gorm:"size:36"`
	Status        int       `json:"status" gorm:"default:0"`                    // 0-待审核, 1-通过, 2-拒绝
	ReviewComment string    `json:"review_comment" gorm:"size:500"`
	ReviewerID    string    `json:"reviewer_id" gorm:"size:36"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
	DownloadDate  time.Time `json:"download_date"`
}

// Whitelist 白名单模型
type Whitelist struct {
	BaseModel
	Type        WhitelistType   `json:"type" gorm:"not null"`
	Value       string          `json:"value" gorm:"not null;size:255;index"`
	SecondValue string          `json:"second_value" gorm:"size:255"` // 用于IP+SID关联白名单
	Description string          `json:"description" gorm:"size:500"`
	Status      WhitelistStatus `json:"status" gorm:"default:1"`
	ExpiresAt   *time.Time      `json:"expires_at"`
	CreatedBy   string          `json:"created_by" gorm:"size:36"`
	CreatedByUsername string    `json:"created_by_username" gorm:"size:50"`
	UpdatedBy   string          `json:"updated_by" gorm:"size:36"`
	UpdatedByUsername string    `json:"updated_by_username" gorm:"size:50"`
	HitCount    int64           `json:"hit_count" gorm:"default:0"` // 命中次数统计
	LastHitAt   *time.Time      `json:"last_hit_at"`                // 最后命中时间
}

// WhitelistType 白名单类型
type WhitelistType int

const (
	WhitelistTypeIP      WhitelistType = 1 // IP白名单
	WhitelistTypeSID     WhitelistType = 2 // SID白名单  
	WhitelistTypeIPSID   WhitelistType = 3 // IP+SID关联白名单
	WhitelistTypeUID     WhitelistType = 4 // UID白名单
	WhitelistTypeDomain  WhitelistType = 5 // 域名白名单
	WhitelistTypeURL     WhitelistType = 6 // URL白名单
)

// WhitelistStatus 白名单状态
type WhitelistStatus int

const (
	WhitelistStatusInactive WhitelistStatus = 0 // 未激活
	WhitelistStatusActive   WhitelistStatus = 1 // 激活
)

// WhitelistRule Redis中存储的白名单规则
type WhitelistRule struct {
	ID          string    `json:"id"`
	Type        int       `json:"type"`
	Value       string    `json:"value"`
	SecondValue string    `json:"second_value,omitempty"`
	Description string    `json:"description"`
	ExpiresAt   *int64    `json:"expires_at,omitempty"` // Unix时间戳
	CreatedBy   string    `json:"created_by"`
	CreatedAt   int64     `json:"created_at"`
	HitCount    int64     `json:"hit_count"`
	LastHitAt   *int64    `json:"last_hit_at,omitempty"`
}

// GetWhitelistTypeName 获取白名单类型名称
func (w WhitelistType) String() string {
	switch w {
	case WhitelistTypeIP:
		return "IP白名单"
	case WhitelistTypeSID:
		return "SID白名单"
	case WhitelistTypeIPSID:
		return "IP+SID关联白名单"
	case WhitelistTypeUID:
		return "UID白名单"
	case WhitelistTypeDomain:
		return "域名白名单"
	case WhitelistTypeURL:
		return "URL白名单"
	default:
		return "未知类型"
	}
}

// GetRedisKey 获取Redis存储键
func (w *Whitelist) GetRedisKey() string {
	switch w.Type {
	case WhitelistTypeIP:
		return fmt.Sprintf("whitelist:ip:%s", w.Value)
	case WhitelistTypeSID:
		return fmt.Sprintf("whitelist:sid:%s", w.Value)
	case WhitelistTypeIPSID:
		return fmt.Sprintf("whitelist:ip_sid:%s:%s", w.Value, w.SecondValue)
	case WhitelistTypeUID:
		return fmt.Sprintf("whitelist:uid:%s", w.Value)
	case WhitelistTypeDomain:
		return fmt.Sprintf("whitelist:domain:%s", w.Value)
	case WhitelistTypeURL:
		return fmt.Sprintf("whitelist:url:%s", w.Value)
	default:
		return fmt.Sprintf("whitelist:unknown:%s", w.Value)
	}
}

// IsExpired 检查是否过期
func (w *Whitelist) IsExpired() bool {
	if w.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*w.ExpiresAt)
}

// ToRedisRule 转换为Redis存储格式
func (w *Whitelist) ToRedisRule() *WhitelistRule {
	rule := &WhitelistRule{
		ID:          w.ID,
		Type:        int(w.Type),
		Value:       w.Value,
		SecondValue: w.SecondValue,
		Description: w.Description,
		CreatedBy:   w.CreatedBy,
		CreatedAt:   w.CreatedAt.Unix(),
		HitCount:    w.HitCount,
	}
	
	if w.ExpiresAt != nil {
		expiresAt := w.ExpiresAt.Unix()
		rule.ExpiresAt = &expiresAt
	}
	
	if w.LastHitAt != nil {
		lastHitAt := w.LastHitAt.Unix()
		rule.LastHitAt = &lastHitAt
	}
	
	return rule
}

// ResponsePolicy 响应策略模型
type ResponsePolicy struct {
	BaseModel
	Name         string             `json:"name" gorm:"not null;size:100" validate:"required"`
	Description  string             `json:"description" gorm:"size:500"`
	TriggerType  TriggerType        `json:"trigger_type" gorm:"not null"`
	TriggerValue string             `json:"trigger_value" gorm:"not null;size:255"`
	Conditions   string             `json:"conditions" gorm:"type:json"`      // JSON格式的条件
	Actions      string             `json:"actions" gorm:"type:json"`         // JSON格式的响应动作列表
	Enabled      bool               `json:"enabled" gorm:"default:true"`
	Priority     int                `json:"priority" gorm:"default:0"`        // 优先级，数字越高优先级越高
	CreatedBy    string             `json:"created_by" gorm:"size:36"`
	UpdatedBy    string             `json:"updated_by" gorm:"size:36"`
	ExecuteCount int64              `json:"execute_count" gorm:"default:0"`   // 执行次数
	LastExecuted *time.Time         `json:"last_executed"`                    // 最后执行时间
}

// TriggerType 触发类型
type TriggerType int

const (
	TriggerTypeIP       TriggerType = 1 // 基于源IP触发
	TriggerTypeSID      TriggerType = 2 // 基于规则SID触发
	TriggerTypeCategory TriggerType = 3 // 基于告警类别触发
	TriggerTypeSeverity TriggerType = 4 // 基于严重程度触发
	TriggerTypePattern  TriggerType = 5 // 基于模式匹配触发
	TriggerTypeFrequency TriggerType = 6 // 基于频率触发
)

// ActionType 响应动作类型
type ActionType string

const (
	ActionTypeBlockIP      ActionType = "block_ip"       // 阻断IP
	ActionTypeAddWhitelist ActionType = "add_whitelist"  // 添加白名单
	ActionTypeDisableRule  ActionType = "disable_rule"   // 禁用规则
	ActionTypeEnableRule   ActionType = "enable_rule"    // 启用规则
	ActionTypeNotify       ActionType = "notify"         // 通知
	ActionTypeQuarantine   ActionType = "quarantine"     // 隔离
	ActionTypeLog          ActionType = "log"            // 记录日志
)

// ResponseAction 响应动作
type ResponseAction struct {
	Type       ActionType             `json:"type" validate:"required"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
	Timeout    int                    `json:"timeout,omitempty"`    // 自动解除时间(分钟)，0表示永不解除
	Enabled    bool                   `json:"enabled"`
}

// ResponseExecution 响应执行记录
type ResponseExecution struct {
	BaseModel
	AlertID     string               `json:"alert_id" gorm:"size:36;index"`
	PolicyID    string               `json:"policy_id" gorm:"size:36;index"`
	ActionType  ActionType           `json:"action_type" gorm:"size:50"`
	Parameters  string               `json:"parameters" gorm:"type:json"`
	Status      ExecutionStatus      `json:"status" gorm:"default:1"`
	Result      string               `json:"result" gorm:"type:text"`
	Error       string               `json:"error" gorm:"type:text"`
	ExecutedAt  time.Time            `json:"executed_at"`
	ExecutedBy  string               `json:"executed_by" gorm:"size:36"`
	CompletedAt *time.Time           `json:"completed_at"`
	Duration    int                  `json:"duration"` // 执行耗时(毫秒)
}

// ExecutionStatus 执行状态
type ExecutionStatus int

const (
	ExecutionStatusPending  ExecutionStatus = 1 // 待执行
	ExecutionStatusRunning  ExecutionStatus = 2 // 执行中
	ExecutionStatusSuccess  ExecutionStatus = 3 // 执行成功
	ExecutionStatusFailed   ExecutionStatus = 4 // 执行失败
	ExecutionStatusTimeout  ExecutionStatus = 5 // 执行超时
	ExecutionStatusCanceled ExecutionStatus = 6 // 已取消
)

// ResponseStatistics 响应统计
type ResponseStatistics struct {
	BaseModel
	PolicyID       string    `json:"policy_id" gorm:"size:36;index"`
	Date           time.Time `json:"date" gorm:"type:date;index"`
	TriggerCount   int64     `json:"trigger_count" gorm:"default:0"`   // 触发次数
	ExecuteCount   int64     `json:"execute_count" gorm:"default:0"`   // 执行次数
	SuccessCount   int64     `json:"success_count" gorm:"default:0"`   // 成功次数
	FailureCount   int64     `json:"failure_count" gorm:"default:0"`   // 失败次数
	AvgDuration    int64     `json:"avg_duration" gorm:"default:0"`    // 平均执行时间(毫秒)
	BlockedIPs     int64     `json:"blocked_ips" gorm:"default:0"`     // 阻断IP数量
	WhitelistAdded int64     `json:"whitelist_added" gorm:"default:0"` // 添加白名单数量
}

// GetTriggerTypeName 获取触发类型名称
func (t TriggerType) String() string {
	switch t {
	case TriggerTypeIP:
		return "IP触发"
	case TriggerTypeSID:
		return "SID触发"
	case TriggerTypeCategory:
		return "类别触发"
	case TriggerTypeSeverity:
		return "严重程度触发"
	case TriggerTypePattern:
		return "模式匹配触发"
	case TriggerTypeFrequency:
		return "频率触发"
	default:
		return "未知触发类型"
	}
}

// GetActionTypeName 获取动作类型名称
func (a ActionType) String() string {
	switch a {
	case ActionTypeBlockIP:
		return "阻断IP"
	case ActionTypeAddWhitelist:
		return "添加白名单"
	case ActionTypeDisableRule:
		return "禁用规则"
	case ActionTypeEnableRule:
		return "启用规则"
	case ActionTypeNotify:
		return "通知"
	case ActionTypeQuarantine:
		return "隔离"
	case ActionTypeLog:
		return "记录日志"
	default:
		return "未知动作"
	}
}

// GetExecutionStatusName 获取执行状态名称
func (s ExecutionStatus) String() string {
	switch s {
	case ExecutionStatusPending:
		return "待执行"
	case ExecutionStatusRunning:
		return "执行中"
	case ExecutionStatusSuccess:
		return "执行成功"
	case ExecutionStatusFailed:
		return "执行失败"
	case ExecutionStatusTimeout:
		return "执行超时"
	case ExecutionStatusCanceled:
		return "已取消"
	default:
		return "未知状态"
	}
}