package app

import (
	"context"
	// "database/sql"
	"fmt"
	"time"

	"netwatch/internal/ai"
	"netwatch/internal/config"
	"netwatch/internal/handlers"
	"netwatch/internal/middleware"
	"netwatch/internal/ml"
	"netwatch/internal/models"
	"netwatch/internal/rbac"
	"netwatch/internal/services"
	"netwatch/internal/threatintel"
	"netwatch/pkg/database"
	"netwatch/pkg/elasticsearch"
	"netwatch/pkg/logger"
	"netwatch/pkg/redis"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// App 应用结构
type App struct {
	Config        *config.Config
	Router        *gin.Engine
	DB            *gorm.DB
	RedisClient   *redis.Client
	ESClient      *elasticsearch.Client
	RBACService   *rbac.RBAC
	AIService     *ai.AIService
	MLService     *ml.MLService
	ThreatService *threatintel.ThreatIntelService

	// 业务服务
	UserService         *services.UserService
	AlertService        *services.AlertService
	NodeService         *services.NodeService
	RuleService         *services.RuleService
	DashboardService    *services.DashboardService
	AnalysisService     *services.AnalysisService
	WhitelistService    *services.WhitelistService
	RuleCategoryService *services.RuleCategoryService
	DailyRuleService    *services.DailyRuleService
	SystemService       *services.SystemService

	// 处理器
	Handlers *handlers.Handlers
}

// NewApp 创建新的应用实例
func NewApp(cfg *config.Config) (*App, error) {
	app := &App{
		Config: cfg,
	}

	// 初始化数据库
	if err := app.initDatabase(); err != nil {
		return nil, fmt.Errorf("初始化数据库失败: %w", err)
	}

	// 初始化Redis
	if err := app.initRedis(); err != nil {
		return nil, fmt.Errorf("初始化Redis失败: %w", err)
	}

	// 初始化Elasticsearch
	if err := app.initElasticsearch(); err != nil {
		return nil, fmt.Errorf("初始化Elasticsearch失败: %w", err)
	}

	// 初始化RBAC
	if err := app.initRBAC(); err != nil {
		return nil, fmt.Errorf("初始化RBAC失败: %w", err)
	}

	// 初始化AI服务
	app.initAIService()

	// 初始化机器学习服务
	if err := app.initMLService(); err != nil {
		return nil, fmt.Errorf("初始化机器学习服务失败: %w", err)
	}

	// 初始化威胁情报服务
	app.initThreatIntelService()

	// 初始化业务服务
	app.initServices()

	// 初始化处理器
	app.initHandlers()

	// 初始化路由
	app.initRouter()

	// 启动后台任务
	app.startBackgroundTasks()

	logger.Info("应用初始化完成")
	return app, nil
}

// initDatabase 初始化数据库
func (app *App) initDatabase() error {
	db, err := database.NewConnection(&app.Config.Database)
	if err != nil {
		return err
	}

	app.DB = db

	// 自动迁移数据库表
	if err := app.migrateDatabase(); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	// 统一表字符集与排序规则，避免排序规则混用
	if err := app.fixTableCollations(); err != nil {
		return fmt.Errorf("修复表字符集失败: %w", err)
	}

	logger.Info("数据库初始化完成")
	return nil
}

// migrateDatabase 数据库迁移
func (app *App) migrateDatabase() error {
	return app.DB.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.OperationLog{},
		&models.SystemConfig{},
		&models.Alert{},
		&models.Node{},
		&models.Rule{},
		&models.RuleCategory{},
		&models.DailyRule{},
		&models.Whitelist{},
	)
}

// initRedis 初始化Redis
func (app *App) initRedis() error {
	client, err := redis.NewClient(&app.Config.Redis)
	if err != nil {
		return err
	}

	app.RedisClient = client
	logger.Info("Redis初始化完成")
	return nil
}

// initElasticsearch 初始化Elasticsearch
func (app *App) initElasticsearch() error {
	client, err := elasticsearch.NewClient(&app.Config.Elasticsearch)
	if err != nil {
		return err
	}

	app.ESClient = client
	logger.Info("Elasticsearch初始化完成")
	return nil
}

// initRBAC 初始化RBAC
func (app *App) initRBAC() error {
	rbacService, err := rbac.NewRBAC(app.Config, app.DB)
	if err != nil {
		return err
	}

	app.RBACService = rbacService

	// 初始化默认数据
	if err := rbacService.InitDefaultData(); err != nil {
		logger.Error("初始化RBAC默认数据失败", logger.Err(err))
	}

	logger.Info("RBAC初始化完成")
	return nil
}

// initAIService 初始化AI服务
func (app *App) initAIService() {
	app.AIService = ai.NewAIService(&app.Config.AI)
	logger.Info("AI服务初始化完成")
}

// initMLService 初始化机器学习服务
func (app *App) initMLService() error {
	mlService, err := ml.NewMLService(&app.Config.ML)
	if err != nil {
		return err
	}

	app.MLService = mlService
	logger.Info("机器学习服务初始化完成")
	return nil
}

// initThreatIntelService 初始化威胁情报服务
func (app *App) initThreatIntelService() {
	app.ThreatService = threatintel.NewThreatIntelService(&app.Config.ThreatIntel)
	logger.Info("威胁情报服务初始化完成")
}

// initServices 初始化业务服务
func (app *App) initServices() {
	app.UserService = services.NewUserService(app.DB, app.RBACService)

	app.AlertService = services.NewAlertService(
		app.DB,
		app.ESClient,
		app.AIService,
		app.MLService,
		app.ThreatService,
	)

	app.NodeService = services.NewNodeService(app.DB, app.RedisClient)
	app.RuleService = services.NewRuleService(app.DB, app.RuleCategoryService, app.Config)
	app.WhitelistService = services.NewWhitelistService(app.DB, app.RedisClient)
	app.RuleCategoryService = services.NewRuleCategoryService(app.DB)
	app.DailyRuleService = services.NewDailyRuleService(app.DB, app.RuleCategoryService)
	app.SystemService = services.NewSystemService(app.DB)
	app.DashboardService = services.NewDashboardService(app.DB, app.ESClient)

	app.AnalysisService = services.NewAnalysisService(
		app.DB,
		app.AIService,
		app.MLService,
		app.ThreatService,
	)

	logger.Info("业务服务初始化完成")
}

// initHandlers 初始化处理器
func (app *App) initHandlers() {
	app.Handlers = handlers.NewHandlers(
		app.Config,
		app.UserService,
		app.AlertService,
		app.NodeService,
		app.RuleService,
		app.DashboardService,
		app.AnalysisService,
		app.WhitelistService,
		app.RuleCategoryService,
		app.DailyRuleService,
		app.SystemService,
		app.AIService,
		app.MLService,
		app.ThreatService,
		app.RBACService,
	)

	logger.Info("处理器初始化完成")
}

// initRouter 初始化路由
func (app *App) initRouter() {
	router := gin.New()

	// 全局中间件
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RequestIDMiddleware())

	// API文档
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 健康检查
	router.GET("/health", app.Handlers.Dashboard.Health)

	// API路由组
	api := router.Group("/api/v1")

	// 公开路由（无需认证）
	public := api.Group("")
	{
		public.POST("/auth/login", app.Handlers.Auth.Login)
		public.POST("/auth/register", app.Handlers.Auth.Register)

		// 节点注册相关公开接口（供suricata-api调用）- 使用不同的路径前缀避免冲突
		public.POST("/node-api/register", app.Handlers.Node.RegisterNode)
		public.POST("/node-api/:name/heartbeat", app.Handlers.Node.NodeHeartbeat)
		public.DELETE("/node-api/:name/unregister", app.Handlers.Node.UnregisterNode)
	}

	// 需要认证的路由
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(app.Config.JWT.Secret))
	{
		// 认证相关（当前用户）
		protected.POST("/auth/logout", app.Handlers.Auth.Logout)
		protected.PUT("/auth/change-password", app.Handlers.Auth.ChangeMyPassword)
		protected.GET("/user/info", app.Handlers.Auth.Me)

		// 用户管理
		users := protected.Group("/users")
		users.Use(middleware.RBACMiddleware(app.RBACService))
		{
			users.GET("", app.Handlers.Auth.ListUsers)
			users.POST("", app.Handlers.Auth.CreateUser)
			users.GET("/:id", app.Handlers.Auth.GetUser)
			users.PUT("/:id", app.Handlers.Auth.UpdateUser)
			users.DELETE("/:id", app.Handlers.Auth.DeleteUser)
			users.PUT("/:id/password", app.Handlers.Auth.ChangePassword)
			users.PUT("/:id/roles", app.Handlers.Auth.AssignRoles)
		}

		// 角色管理
		roles := protected.Group("/roles")
		roles.Use(middleware.RBACMiddleware(app.RBACService))
		{
			roles.GET("", app.Handlers.Auth.ListRoles)
			roles.POST("", app.Handlers.Auth.CreateRole)
			roles.GET("/:id", app.Handlers.Auth.GetRole)
			roles.PUT("/:id", app.Handlers.Auth.UpdateRole)
			roles.DELETE("/:id", app.Handlers.Auth.DeleteRole)
		}

		// 权限管理
		permissions := protected.Group("/permissions")
		permissions.Use(middleware.AdminOnlyMiddleware(app.RBACService))
		{
			permissions.GET("", app.Handlers.Auth.ListPermissions)
			permissions.POST("", app.Handlers.Auth.CreatePermission)
			permissions.PUT("/:id", app.Handlers.Auth.UpdatePermission)
			permissions.DELETE("/:id", app.Handlers.Auth.DeletePermission)
		}

		// 告警管理
		alerts := protected.Group("/alerts")
		alerts.Use(middleware.RBACMiddleware(app.RBACService))
		{
			alerts.GET("", app.Handlers.Alert.ListAlerts)
			alerts.GET("/:id", app.Handlers.Alert.GetAlert)
			alerts.PUT("/:id", app.Handlers.Alert.UpdateAlert)
			alerts.PUT("/:id/status", app.Handlers.Alert.ProcessAlert)
			alerts.POST("/:id/process", app.Handlers.Alert.ProcessAlert)
			alerts.PUT("/batch-handle", app.Handlers.Alert.BatchHandleAlerts)
			alerts.GET("/statistics", app.Handlers.Alert.GetAlertStatistics)
			alerts.GET("/trend", app.Handlers.Alert.GetAlertTrend)
			alerts.GET("/source-ip-stats", app.Handlers.Alert.GetAlertSourceIpStats)
			alerts.GET("/dest-ip-stats", app.Handlers.Alert.GetAlertDestIpStats)
			alerts.GET("/category-stats", app.Handlers.Alert.GetAlertCategoryStats)
			alerts.POST("/search", app.Handlers.Alert.SearchAlerts)
			alerts.GET("/export", app.Handlers.Alert.ExportAlerts)
		}

		// 节点管理
		nodes := protected.Group("/nodes")
		nodes.Use(middleware.RBACMiddleware(app.RBACService))
		{
			nodes.GET("", app.Handlers.Node.ListNodes)
			nodes.GET("/page", app.Handlers.Node.ListNodes)
			nodes.POST("", app.Handlers.Node.CreateNode)
			nodes.GET("/:id", app.Handlers.Node.GetNode)
			nodes.PUT("/:id", app.Handlers.Node.UpdateNode)
			nodes.DELETE("/:id", app.Handlers.Node.DeleteNode)
			nodes.GET("/:id/status", app.Handlers.Node.GetNodeStatus)
			nodes.PUT("/:id/status", app.Handlers.Node.UpdateNodeStatus)
			nodes.GET("/:id/restart", app.Handlers.Node.RestartNode)
			nodes.POST("/:id/restart", app.Handlers.Node.RestartNode)
			nodes.GET("/:id/stats", app.Handlers.Node.GetNodeStats)
			nodes.GET("/:id/config", app.Handlers.Node.GetNodeConfig)
			nodes.POST("/:id/config", app.Handlers.Node.UpdateNodeConfig)
			nodes.GET("/statistics", app.Handlers.Node.GetNodeStatistics)
			nodes.POST("/health-check", app.Handlers.Node.CheckNodesHealth)
		}

		// 规则管理
		rules := protected.Group("/rules")
		rules.Use(middleware.RBACMiddleware(app.RBACService))
		{
			rules.GET("", app.Handlers.Rule.ListRules)
			rules.POST("", app.Handlers.Rule.CreateRule)
			rules.GET("/:id", app.Handlers.Rule.GetRule)
			rules.PUT("/:id", app.Handlers.Rule.UpdateRule)
			rules.DELETE("/:id", app.Handlers.Rule.DeleteRule)
			rules.PUT("/:id/status", app.Handlers.Rule.UpdateRuleStatus)
			rules.PUT("/:id/enable", app.Handlers.Rule.EnableRule)
			rules.PUT("/:id/disable", app.Handlers.Rule.DisableRule)
			rules.GET("/sid/:sid", app.Handlers.Rule.GetRuleBySid)
			rules.PUT("/batch-enable", app.Handlers.Rule.BatchEnableRules)
			rules.PUT("/batch-disable", app.Handlers.Rule.BatchDisableRules)
			rules.POST("/reload", app.Handlers.Rule.ReloadRules)
			rules.POST("/import", app.Handlers.Rule.ImportRules)
			rules.POST("/import-text", app.Handlers.Rule.ImportRulesByText)
			rules.GET("/export", app.Handlers.Rule.ExportRules)
			rules.GET("/statistics", app.Handlers.Rule.GetRuleStatistics)
			rules.POST("/deploy", app.Handlers.Rule.DeployRules)
		}

		// 规则分类管理
		ruleCategories := protected.Group("/rule-categories")
		ruleCategories.Use(middleware.RBACMiddleware(app.RBACService))
		{
			ruleCategories.GET("", app.Handlers.RuleCategory.ListCategories)
			ruleCategories.GET("/all", app.Handlers.RuleCategory.GetAllCategories)
			ruleCategories.GET("/enabled", app.Handlers.RuleCategory.GetEnabledCategories)
			ruleCategories.GET("/tree", app.Handlers.RuleCategory.GetCategoryTree)
			ruleCategories.GET("/top", app.Handlers.RuleCategory.GetTopLevelCategories)
			ruleCategories.GET("/children/:parentId", app.Handlers.RuleCategory.GetChildrenCategories)
			ruleCategories.POST("", app.Handlers.RuleCategory.CreateCategory)
			ruleCategories.GET("/:id", app.Handlers.RuleCategory.GetCategory)
			ruleCategories.PUT("/:id", app.Handlers.RuleCategory.UpdateCategory)
			ruleCategories.DELETE("/:id", app.Handlers.RuleCategory.DeleteCategory)
			ruleCategories.PUT("/:id/enable", app.Handlers.RuleCategory.EnableCategory)
			ruleCategories.PUT("/:id/disable", app.Handlers.RuleCategory.DisableCategory)
			ruleCategories.PUT("/batch-enable", app.Handlers.RuleCategory.BatchEnableCategories)
			ruleCategories.PUT("/batch-disable", app.Handlers.RuleCategory.BatchDisableCategories)
		}

		// 白名单管理
		whitelist := protected.Group("/whitelist")
		whitelist.Use(middleware.RBACMiddleware(app.RBACService))
		{
			whitelist.GET("", app.Handlers.Whitelist.ListWhitelist)
			whitelist.POST("", app.Handlers.Whitelist.CreateWhitelist)
			whitelist.GET("/:id", app.Handlers.Whitelist.GetWhitelist)
			whitelist.PUT("/:id", app.Handlers.Whitelist.UpdateWhitelist)
			whitelist.DELETE("/:id", app.Handlers.Whitelist.DeleteWhitelist)

			// 白名单统计和管理
			whitelist.GET("/statistics", app.Handlers.Whitelist.GetWhitelistStatistics)
			whitelist.POST("/sync-to-redis", app.Handlers.Whitelist.SyncWhitelistToRedis)
			whitelist.POST("/clean-expired", app.Handlers.Whitelist.CleanExpiredWhitelist)
			whitelist.POST("/check-alert", app.Handlers.Whitelist.CheckAlertWhitelist)

			// IP白名单
			whitelist.GET("/ip", app.Handlers.Whitelist.ListIpWhitelist)
			whitelist.GET("/ip/page", app.Handlers.Whitelist.ListIpWhitelist)
			whitelist.POST("/ip", app.Handlers.Whitelist.CreateIpWhitelist)
			whitelist.GET("/ip/:ip_id", app.Handlers.Whitelist.GetIpWhitelist)
			whitelist.PUT("/ip/:ip_id", app.Handlers.Whitelist.UpdateIpWhitelist)
			whitelist.DELETE("/ip/:ip_id", app.Handlers.Whitelist.DeleteIpWhitelist)
			whitelist.GET("/ip/:ip_id/sids", app.Handlers.Whitelist.GetIpSidList)

			// SID白名单
			whitelist.GET("/sid", app.Handlers.Whitelist.ListSidWhitelist)
			whitelist.GET("/sid/page", app.Handlers.Whitelist.ListSidWhitelist)
			whitelist.POST("/sid", app.Handlers.Whitelist.CreateSidWhitelist)
			whitelist.GET("/sid/:id", app.Handlers.Whitelist.GetSidWhitelist)
			whitelist.PUT("/sid/:id", app.Handlers.Whitelist.UpdateSidWhitelist)
			whitelist.DELETE("/sid/:id", app.Handlers.Whitelist.DeleteSidWhitelist)

			// IP-SID关联
			whitelist.POST("/ip/:ip_id/sid/:sid_id", app.Handlers.Whitelist.AddIpSidWhitelist)
			whitelist.DELETE("/ip/:ip_id/sid/:sid_id", app.Handlers.Whitelist.DeleteIpSidWhitelist)
		}

		// 每日新增规则管理
		dailyRules := protected.Group("/daily-rules")
		dailyRules.Use(middleware.RBACMiddleware(app.RBACService))
		{
			dailyRules.GET("", app.Handlers.DailyRule.ListDailyRules)
			dailyRules.GET("/:id", app.Handlers.DailyRule.GetDailyRule)
			dailyRules.POST("/download", app.Handlers.DailyRule.DownloadDailyRules)
			dailyRules.PUT("/:id/review", app.Handlers.DailyRule.ReviewDailyRule)
			dailyRules.PUT("/batch-review", app.Handlers.DailyRule.BatchReviewDailyRules)
			dailyRules.POST("/:id/add-to-library", app.Handlers.DailyRule.AddDailyRuleToLibrary)
			dailyRules.POST("/batch-add-to-library", app.Handlers.DailyRule.BatchAddDailyRulesToLibrary)
			dailyRules.GET("/statistics", app.Handlers.DailyRule.GetDailyRuleStatistics)
			dailyRules.GET("/status/:status", app.Handlers.DailyRule.GetDailyRulesByStatus)
		}

		// 仪表板
		dashboard := protected.Group("/dashboard")
		{
			dashboard.GET("/overview", app.Handlers.Dashboard.GetOverview)
			dashboard.GET("/statistics", app.Handlers.Dashboard.GetStatistics)
			dashboard.GET("/trends", app.Handlers.Dashboard.GetTrends)
			dashboard.GET("/threats", app.Handlers.Dashboard.GetThreatLandscape)
		}

		// AI分析
		analysis := protected.Group("/analysis")
		analysis.Use(middleware.RBACMiddleware(app.RBACService))
		{
			analysis.POST("/alert", app.Handlers.Analysis.AnalyzeAlert)
			analysis.POST("/batch", app.Handlers.Analysis.AnalyzeBatch)
			analysis.POST("/threat-summary", app.Handlers.Analysis.GenerateThreatSummary)
			analysis.GET("/ml/model-info", app.Handlers.Analysis.GetMLModelInfo)
			analysis.POST("/ml/train", app.Handlers.Analysis.TrainMLModel)
			analysis.POST("/ml/predict", app.Handlers.Analysis.PredictAnomaly)
			analysis.GET("/ml/trends", app.Handlers.Analysis.GetAnomalyTrends)
		}

		// 威胁情报
		threatIntel := protected.Group("/threat-intel")
		threatIntel.Use(middleware.RBACMiddleware(app.RBACService))
		{
			threatIntel.POST("/check", app.Handlers.Analysis.CheckIOC)
			threatIntel.POST("/enrich", app.Handlers.Analysis.EnrichAlert)
			threatIntel.POST("/batch-enrich", app.Handlers.Analysis.BatchEnrichAlerts)
			threatIntel.GET("/cache/stats", app.Handlers.Analysis.GetThreatIntelCacheStats)
			threatIntel.DELETE("/cache", app.Handlers.Analysis.ClearThreatIntelCache)
		}

		// 系统管理
		system := protected.Group("/system")
		system.Use(middleware.AdminOnlyMiddleware(app.RBACService))
		{
			system.GET("/info", app.Handlers.System.GetSystemInfo)
			system.GET("/config", app.Handlers.System.GetSystemConfig)
			system.PUT("/config", app.Handlers.System.UpdateSystemConfig)
			system.GET("/logs", app.Handlers.System.GetSystemLogs)
			system.POST("/backup", app.Handlers.System.CreateBackup)
			system.POST("/restore", app.Handlers.System.RestoreBackup)
			system.GET("/backups", app.Handlers.System.ListBackups)
			system.POST("/cleanup", app.Handlers.System.CleanupData)
		}

		// WebSocket端点
		protected.GET("/ws", app.Handlers.Node.WebSocketHandler)
	}

	// 注册系统管理（Admin）路由组，提供 /api/v1/admin/* 接口
	handlers.RegisterAdminRoutes(api, app.Handlers, app.Config.JWT.Secret, app.RBACService)

	app.Router = router
	logger.Info("路由初始化完成")
}

// startBackgroundTasks 启动后台任务
func (app *App) startBackgroundTasks() {
	// 启动告警监控任务
	go app.startAlertMonitor()

	// 启动威胁情报更新任务
	go app.startThreatIntelUpdater()

	// 启动机器学习模型训练任务
	go app.startMLTrainer()

	// 启动节点健康检查任务
	go app.startNodeHealthChecker()

	logger.Info("后台任务启动完成")
}

// startAlertMonitor 启动告警监控
func (app *App) startAlertMonitor() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

			// 获取最新告警并进行智能分析
			alerts, err := app.AlertService.GetRecentAlerts(ctx, 10)
			if err != nil {
				logger.Error("获取最新告警失败", logger.Err(err))
				cancel()
				continue
			}

			// 批量分析告警
			if len(alerts) > 0 {
				go func() {
					defer cancel()

					// AI分析
					if _, err := app.AIService.AnalyzeBatch(ctx, alerts); err != nil {
						logger.Error("AI批量分析失败", logger.Err(err))
					}

					// 机器学习预测
					if _, err := app.MLService.PredictBatch(ctx, alerts); err != nil {
						logger.Error("ML批量预测失败", logger.Err(err))
					}

					// 威胁情报增强
					alertPtrs := make([]*models.Alert, len(alerts))
					for i := range alerts {
						alertPtrs[i] = &alerts[i]
					}
					if _, err := app.ThreatService.EnrichBatch(ctx, alertPtrs); err != nil {
						logger.Error("威胁情报批量增强失败", logger.Err(err))
					}
				}()
			}

			cancel()
		}
	}
}

// startThreatIntelUpdater 启动威胁情报更新器
func (app *App) startThreatIntelUpdater() {
	ticker := time.NewTicker(app.Config.ThreatIntel.UpdateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)

			if err := app.ThreatService.UpdateThreatIntel(ctx); err != nil {
				logger.Error("威胁情报更新失败", logger.Err(err))
			}

			cancel()
		}
	}
}

// startMLTrainer 启动机器学习训练器
func (app *App) startMLTrainer() {
	ticker := time.NewTicker(app.Config.ML.UpdateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)

			// 获取训练数据
			alerts, err := app.AlertService.GetTrainingData(ctx, 1000)
			if err != nil {
				logger.Error("获取ML训练数据失败", logger.Err(err))
				cancel()
				continue
			}

			// 训练模型
			if len(alerts) > 100 { // 至少需要100个样本
				if _, err := app.MLService.Train(ctx, alerts); err != nil {
					logger.Error("ML模型训练失败", logger.Err(err))
				} else {
					logger.Info("ML模型训练完成", logger.Int("samples", len(alerts)))
				}
			}

			cancel()
		}
	}
}

// startNodeHealthChecker 启动节点健康检查器
func (app *App) startNodeHealthChecker() {
	ticker := time.NewTicker(time.Duration(app.Config.Monitoring.HealthCheck))
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)

			if err := app.NodeService.CheckAllNodesHealth(ctx); err != nil {
				logger.Error("节点健康检查失败", logger.Err(err))
			}

			cancel()
		}
	}
}

// Close 关闭应用资源
func (app *App) Close() {
	logger.Info("正在关闭应用资源...")

	// 关闭数据库连接
	if app.DB != nil {
		if sqlDB, err := app.DB.DB(); err == nil {
			sqlDB.Close()
		}
	}

	// 关闭Redis连接
	if app.RedisClient != nil {
		app.RedisClient.Close()
	}

	// 关闭Elasticsearch连接
	if app.ESClient != nil {
		app.ESClient.Close()
	}

	logger.Info("应用资源关闭完成")
}

// fixTableCollations 统一字符集/排序规则（幂等）
func (app *App) fixTableCollations() error {
	stmts := []string{
		"ALTER TABLE users CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci",
		"ALTER TABLE roles CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci",
		"ALTER TABLE permissions CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci",
		"ALTER TABLE user_roles CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci",
		"ALTER TABLE role_permissions CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci",
	}
	for _, sql := range stmts {
		if err := app.DB.Exec(sql).Error; err != nil {
			logger.Warn("调整表字符集失败", logger.String("sql", sql), logger.Err(err))
		}
	}
	return nil
}
