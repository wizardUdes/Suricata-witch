package handlers

import (
	"netwatch/internal/ai"
	"netwatch/internal/config"
	"netwatch/internal/ml"
	"netwatch/internal/rbac"
	"netwatch/internal/services"
	"netwatch/internal/threatintel"
)

// Handlers 处理器集合，整合所有模块化的处理器
type Handlers struct {
	Auth            *AuthHandler
	Dashboard       *DashboardHandler
	Node            *NodeHandler
	Alert           *AlertHandler
	Rule            *RuleHandler
	RuleCategory    *RuleCategoryHandler
	DailyRule       *DailyRuleHandler
	Whitelist       *WhitelistHandler
	Analysis        *AnalysisHandler
	System          *SystemHandler
	AdminUser       *AdminUserHandler
	AdminRole       *AdminRoleHandler
	AdminPermission *AdminPermissionHandler
}

// NewHandlers 创建处理器集合
func NewHandlers(
	cfg *config.Config,
	userService *services.UserService,
	alertService *services.AlertService,
	nodeService *services.NodeService,
	ruleService *services.RuleService,
	dashboardService *services.DashboardService,
	analysisService *services.AnalysisService,
	whitelistService *services.WhitelistService,
	ruleCategoryService *services.RuleCategoryService,
	dailyRuleService *services.DailyRuleService,
	systemService *services.SystemService,
	aiService *ai.AIService,
	mlService *ml.MLService,
	threatService *threatintel.ThreatIntelService,
	rbacService *rbac.RBAC,
) *Handlers {
	// 创建基础处理器
	base := NewBaseHandler(
		cfg,
		userService,
		alertService,
		nodeService,
		ruleService,
		dashboardService,
		analysisService,
		whitelistService,
		ruleCategoryService,
		dailyRuleService,
		systemService,
		aiService,
		mlService,
		threatService,
		rbacService,
	)

	// 创建各个模块化的处理器
	return &Handlers{
		Auth:            NewAuthHandler(base),
		Dashboard:       NewDashboardHandler(base),
		Node:            NewNodeHandler(base),
		Alert:           NewAlertHandler(base),
		Rule:            NewRuleHandler(base),
		RuleCategory:    NewRuleCategoryHandler(base),
		DailyRule:       NewDailyRuleHandler(base),
		Whitelist:       NewWhitelistHandler(base),
		Analysis:        NewAnalysisHandler(base),
		System:          NewSystemHandler(base),
		AdminUser:       NewAdminUserHandler(base),
		AdminRole:       NewAdminRoleHandler(base),
		AdminPermission: NewAdminPermissionHandler(base),
	}
}
