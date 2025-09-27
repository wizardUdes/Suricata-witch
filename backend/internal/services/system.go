package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"

	"gorm.io/gorm"
)

// SystemService 系统管理服务
type SystemService struct {
	db *gorm.DB
}

// NewSystemService 创建系统服务
func NewSystemService(db *gorm.DB) *SystemService {
	return &SystemService{
		db: db,
	}
}

// SystemInfo 系统信息结构
type SystemInfo struct {
	Hostname     string            `json:"hostname"`
	OS           string            `json:"os"`
	Arch         string            `json:"arch"`
	CPUCount     int               `json:"cpu_count"`
	GoVersion    string            `json:"go_version"`
	Version      string            `json:"version"`
	BuildTime    string            `json:"build_time"`
	Uptime       string            `json:"uptime"`
	MemoryUsage  map[string]uint64 `json:"memory_usage"`
	DiskUsage    map[string]uint64 `json:"disk_usage"`
	DatabaseInfo map[string]string `json:"database_info"`
}

// SystemConfigKey 系统配置键枚举
const (
	ConfigKeySystemName        = "system_name"
	ConfigKeySystemDescription = "system_description"
	ConfigKeyMaintenanceMode   = "maintenance_mode"
	ConfigKeyAlertRetention    = "alert_retention_days"
	ConfigKeyLogLevel          = "log_level"
	ConfigKeyMaxConcurrentJobs = "max_concurrent_jobs"
	ConfigKeyEmailEnabled      = "email_enabled"
	ConfigKeyEmailSMTPHost     = "email_smtp_host"
	ConfigKeyEmailSMTPPort     = "email_smtp_port"
	ConfigKeyEmailUsername     = "email_username"
	ConfigKeyEmailPassword     = "email_password"
)

// GetSystemInfo 获取系统信息
func (s *SystemService) GetSystemInfo(ctx context.Context) (*SystemInfo, error) {
	hostname, _ := os.Hostname()
	
	info := &SystemInfo{
		Hostname:     hostname,
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
		CPUCount:     runtime.NumCPU(),
		GoVersion:    runtime.Version(),
		Version:      "1.0.0", // 可以从构建信息中获取
		BuildTime:    "2024-01-01", // 可以从构建信息中获取
		Uptime:       s.getUptime(),
		MemoryUsage:  s.getMemoryUsage(),
		DiskUsage:    s.getDiskUsage(),
		DatabaseInfo: s.getDatabaseInfo(ctx),
	}

	return info, nil
}

// GetSystemConfig 获取系统配置
func (s *SystemService) GetSystemConfig(ctx context.Context) (map[string]interface{}, error) {
	var configs []models.SystemConfig
	if err := s.db.WithContext(ctx).Find(&configs).Error; err != nil {
		return nil, fmt.Errorf("获取系统配置失败: %w", err)
	}

	result := make(map[string]interface{})
	for _, config := range configs {
		// 尝试解析JSON值
		var value interface{}
		if err := json.Unmarshal([]byte(config.Value), &value); err != nil {
			// 如果不是JSON，就作为字符串处理
			value = config.Value
		}
		result[config.Key] = value
	}

	return result, nil
}

// UpdateSystemConfig 更新系统配置
func (s *SystemService) UpdateSystemConfig(ctx context.Context, configs map[string]interface{}) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for key, value := range configs {
			// 将值转换为JSON字符串
			valueBytes, err := json.Marshal(value)
			if err != nil {
				return fmt.Errorf("序列化配置值失败: %w", err)
			}

			// 更新或创建配置
			config := models.SystemConfig{
				Key:   key,
				Value: string(valueBytes),
			}

			if err := tx.Where("key = ?", key).Assign(&config).FirstOrCreate(&config).Error; err != nil {
				return fmt.Errorf("更新配置 %s 失败: %w", key, err)
			}
		}
		return nil
	})
}

// GetSystemLogs 获取系统日志
func (s *SystemService) GetSystemLogs(ctx context.Context, page, pageSize int, level, keyword string) ([]map[string]interface{}, int64, error) {
	// 这里可以实现读取日志文件或从日志系统中获取日志
	// 目前返回操作日志作为示例
	var logs []models.OperationLog
	query := s.db.WithContext(ctx)

	// 添加过滤条件
	if keyword != "" {
		query = query.Where("path LIKE ? OR response LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 获取总数
	var total int64
	if err := query.Model(&models.OperationLog{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取日志总数失败: %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&logs).Error; err != nil {
		return nil, 0, fmt.Errorf("获取日志列表失败: %w", err)
	}

	// 转换为map格式
	result := make([]map[string]interface{}, len(logs))
	for i, log := range logs {
		// 根据状态码判断日志级别
		logLevel := "info"
		if log.StatusCode >= 500 {
			logLevel = "error"
		} else if log.StatusCode >= 400 {
			logLevel = "warn"
		}

		result[i] = map[string]interface{}{
			"id":           log.ID,
			"timestamp":    log.CreatedAt,
			"level":        logLevel,
			"action":       fmt.Sprintf("%s %s", log.Method, log.Path),
			"user_id":      log.UserID,
			"username":     log.Username,
			"ip":           log.IP,
			"status_code":  log.StatusCode,
			"duration":     log.Duration,
			"details":      log.Response,
			"created_at":   log.CreatedAt,
		}
	}

	return result, total, nil
}

// CreateBackup 创建系统备份
func (s *SystemService) CreateBackup(ctx context.Context, backupType string) (*BackupInfo, error) {
	backupDir := "./backups"
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return nil, fmt.Errorf("创建备份目录失败: %w", err)
	}

	timestamp := time.Now().Format("20060102_150405")
	backupFile := filepath.Join(backupDir, fmt.Sprintf("netwatch_backup_%s_%s.sql", backupType, timestamp))

	var cmd *exec.Cmd
	switch backupType {
	case "database":
		// 创建数据库备份
		cmd = exec.CommandContext(ctx, "mysqldump", "--single-transaction", "--routines", "--triggers", "netwatch")
	case "full":
		// 创建完整备份（数据库+配置文件）
		cmd = exec.CommandContext(ctx, "mysqldump", "--single-transaction", "--routines", "--triggers", "netwatch")
	default:
		return nil, fmt.Errorf("不支持的备份类型: %s", backupType)
	}

	// 执行备份命令
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("执行备份命令失败: %w", err)
	}

	// 写入备份文件
	if err := os.WriteFile(backupFile, output, 0644); err != nil {
		return nil, fmt.Errorf("写入备份文件失败: %w", err)
	}

	// 获取文件信息
	fileInfo, err := os.Stat(backupFile)
	if err != nil {
		return nil, fmt.Errorf("获取备份文件信息失败: %w", err)
	}

	backup := &BackupInfo{
		FileName:    filepath.Base(backupFile),
		FilePath:    backupFile,
		Type:        backupType,
		Size:        fileInfo.Size(),
		CreatedAt:   time.Now(),
		Description: fmt.Sprintf("%s backup created at %s", backupType, timestamp),
	}

	return backup, nil
}

// RestoreBackup 恢复系统备份
func (s *SystemService) RestoreBackup(ctx context.Context, backupFile string) error {
	// 检查备份文件是否存在
	if _, err := os.Stat(backupFile); os.IsNotExist(err) {
		return fmt.Errorf("备份文件不存在: %s", backupFile)
	}

	// 执行恢复命令
	cmd := exec.CommandContext(ctx, "mysql", "netwatch")
	
	// 读取备份文件内容
	sqlContent, err := os.ReadFile(backupFile)
	if err != nil {
		return fmt.Errorf("读取备份文件失败: %w", err)
	}

	// 设置命令输入
	cmd.Stdin = strings.NewReader(string(sqlContent))

	// 执行恢复
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("执行恢复命令失败: %w", err)
	}

	logger.Info("数据库恢复完成", logger.String("backup_file", backupFile))
	return nil
}

// ListBackups 获取备份列表
func (s *SystemService) ListBackups(ctx context.Context) ([]BackupInfo, error) {
	backupDir := "./backups"
	
	files, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []BackupInfo{}, nil
		}
		return nil, fmt.Errorf("读取备份目录失败: %w", err)
	}

	var backups []BackupInfo
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		fileInfo, err := file.Info()
		if err != nil {
			continue
		}

		// 解析文件名获取类型和时间
		backupType := "unknown"
		if strings.Contains(file.Name(), "_database_") {
			backupType = "database"
		} else if strings.Contains(file.Name(), "_full_") {
			backupType = "full"
		}

		backup := BackupInfo{
			FileName:    file.Name(),
			FilePath:    filepath.Join(backupDir, file.Name()),
			Type:        backupType,
			Size:        fileInfo.Size(),
			CreatedAt:   fileInfo.ModTime(),
			Description: fmt.Sprintf("%s backup", backupType),
		}

		backups = append(backups, backup)
	}

	return backups, nil
}

// BackupInfo 备份信息
type BackupInfo struct {
	FileName    string    `json:"file_name"`
	FilePath    string    `json:"file_path"`
	Type        string    `json:"type"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
	Description string    `json:"description"`
}

// getUptime 获取系统运行时间
func (s *SystemService) getUptime() string {
	// 这里可以实现获取系统启动时间的逻辑
	// 目前返回固定值
	return "24h30m"
}

// getMemoryUsage 获取内存使用情况
func (s *SystemService) getMemoryUsage() map[string]uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return map[string]uint64{
		"alloc":       m.Alloc,
		"total_alloc": m.TotalAlloc,
		"sys":         m.Sys,
		"num_gc":      uint64(m.NumGC),
	}
}

// getDiskUsage 获取磁盘使用情况
func (s *SystemService) getDiskUsage() map[string]uint64 {
	// 这里可以实现获取磁盘使用情况的逻辑
	// 目前返回模拟数据
	return map[string]uint64{
		"total": 1024 * 1024 * 1024 * 100, // 100GB
		"used":  1024 * 1024 * 1024 * 30,  // 30GB
		"free":  1024 * 1024 * 1024 * 70,  // 70GB
	}
}

// getDatabaseInfo 获取数据库信息
func (s *SystemService) getDatabaseInfo(ctx context.Context) map[string]string {
	info := make(map[string]string)

	// 获取数据库版本
	var version string
	if err := s.db.WithContext(ctx).Raw("SELECT VERSION()").Scan(&version).Error; err == nil {
		info["version"] = version
	}

	// 获取数据库大小
	var size string
	query := `SELECT ROUND(SUM(data_length + index_length) / 1024 / 1024, 2) as size_mb 
			  FROM information_schema.tables 
			  WHERE table_schema = DATABASE()`
	if err := s.db.WithContext(ctx).Raw(query).Scan(&size).Error; err == nil {
		info["size_mb"] = size
	}

	// 获取表数量
	var tableCount int64
	if err := s.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE()").Scan(&tableCount).Error; err == nil {
		info["table_count"] = strconv.FormatInt(tableCount, 10)
	}

	return info
}

// CleanupOldData 清理旧数据
func (s *SystemService) CleanupOldData(ctx context.Context, retentionDays int) error {
	cutoffDate := time.Now().AddDate(0, 0, -retentionDays)

	// 清理旧的告警数据
	if err := s.db.WithContext(ctx).Where("created_at < ?", cutoffDate).Delete(&models.Alert{}).Error; err != nil {
		return fmt.Errorf("清理旧告警数据失败: %w", err)
	}

	// 清理旧的操作日志
	if err := s.db.WithContext(ctx).Where("created_at < ?", cutoffDate).Delete(&models.OperationLog{}).Error; err != nil {
		return fmt.Errorf("清理旧操作日志失败: %w", err)
	}

	logger.Info("数据清理完成", 
		logger.String("cutoff_date", cutoffDate.Format(time.RFC3339)),
		logger.Int("retention_days", retentionDays))

	return nil
}

// GetSystemStats 获取系统统计信息
func (s *SystemService) GetSystemStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 获取告警统计
	var alertCount int64
	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Count(&alertCount).Error; err == nil {
		stats["total_alerts"] = alertCount
	}

	// 获取今日告警数
	today := time.Now().Truncate(24 * time.Hour)
	var todayAlertCount int64
	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Where("created_at >= ?", today).Count(&todayAlertCount).Error; err == nil {
		stats["today_alerts"] = todayAlertCount
	}

	// 获取用户统计
	var userCount int64
	if err := s.db.WithContext(ctx).Model(&models.User{}).Count(&userCount).Error; err == nil {
		stats["total_users"] = userCount
	}

	// 获取节点统计
	var nodeCount int64
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Count(&nodeCount).Error; err == nil {
		stats["total_nodes"] = nodeCount
	}

	// 获取在线节点数
	var onlineNodeCount int64
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("status = ?", models.NodeStatusOnline).Count(&onlineNodeCount).Error; err == nil {
		stats["online_nodes"] = onlineNodeCount
	}

	return stats, nil
}