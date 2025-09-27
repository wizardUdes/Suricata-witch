package services

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"suricata-api/internal/config"
	"suricata-api/internal/logger"
	"suricata-api/internal/models"
)

var appLogger *logger.Logger

// RuleService 规则服务
type RuleService struct {
	config     *config.Manager
	mu         sync.RWMutex
	ruleCache  map[int]*models.Rule
	lastUpdate int64
}

func (rs *RuleService) GetDeployableRules(ds []int) (any, any) {
	panic("unimplemented")
}

func (rs *RuleService) ValidateRulesBeforeDeploy(param any) any {
	panic("unimplemented")
}

// NewRuleService 创建规则服务
func NewRuleService(configManager *config.Manager) *RuleService {
	// 获取全局日志记录器
	appLogger = logger.GetGlobalLogger()

	return &RuleService{
		config:    configManager,
		ruleCache: make(map[int]*models.Rule),
	}
}

// LoadRules 加载规则
func (rs *RuleService) LoadRules() ([]*models.Rule, error) {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	ruleDir := rs.config.GetRuleDirectory()

	// 检查规则目录是否存在
	if _, err := os.Stat(ruleDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("规则目录不存在: %s", ruleDir)
	}

	var rules []*models.Rule

	// 遍历规则目录
	err := filepath.Walk(ruleDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 只处理.rules文件
		if !info.IsDir() && strings.HasSuffix(path, ".rules") {
			fileRules, err := rs.parseRuleFile(path)
			if err != nil {
				// 记录错误但继续处理其他文件
				return nil
			}
			rules = append(rules, fileRules...)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("遍历规则目录失败: %w", err)
	}

	// 更新缓存
	rs.ruleCache = make(map[int]*models.Rule)
	for _, rule := range rules {
		rs.ruleCache[rule.Sid] = rule
	}

	return rules, nil
}

// parseRuleFile 解析规则文件
func (rs *RuleService) parseRuleFile(filePath string) ([]*models.Rule, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开规则文件失败: %w", err)
	}
	defer file.Close()

	var rules []*models.Rule
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// 跳过注释和空行
		if strings.HasPrefix(strings.TrimSpace(line), "#") || strings.TrimSpace(line) == "" {
			continue
		}

		// 解析规则
		if rule := rs.parseRuleLine(line, filepath.Base(filePath), lineNum); rule != nil {
			rules = append(rules, rule)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取规则文件失败: %w", err)
	}

	return rules, nil
}

// parseRuleLine 解析规则行
func (rs *RuleService) parseRuleLine(line, fileName string, lineNum int) *models.Rule {
	// 检查规则是否启用
	enabled := !strings.HasPrefix(strings.TrimSpace(line), "#")
	if !enabled {
		line = strings.TrimSpace(line[1:]) // 移除注释符号
	}

	// 检查是否为有效规则
	if !strings.Contains(line, "alert") && !strings.Contains(line, "drop") {
		return nil
	}

	rule := &models.Rule{
		Enabled: enabled,
		File:    fileName,
		Line:    lineNum,
		Content: line,
	}

	// 提取SID
	sidMatch := regexp.MustCompile(`sid\s*:\s*(\d+)`).FindStringSubmatch(line)
	if len(sidMatch) > 1 {
		if sid, err := strconv.Atoi(sidMatch[1]); err == nil {
			rule.Sid = sid
		} else {
			return nil // 没有有效SID的规则不处理
		}
	} else {
		return nil
	}

	// 提取消息
	msgMatch := regexp.MustCompile(`msg\s*:\s*"([^"]+)"`).FindStringSubmatch(line)
	if len(msgMatch) > 1 {
		rule.Message = msgMatch[1]
	}

	// 提取类型
	classtypeMatch := regexp.MustCompile(`classtype\s*:\s*(\w[\w-]*)`).FindStringSubmatch(line)
	if len(classtypeMatch) > 1 {
		rule.Classtype = classtypeMatch[1]
	}

	// 提取修订版本
	revMatch := regexp.MustCompile(`rev\s*:\s*(\d+)`).FindStringSubmatch(line)
	if len(revMatch) > 1 {
		if rev, err := strconv.Atoi(revMatch[1]); err == nil {
			rule.Revision = rev
		}
	}

	// 根据classtype推断类别
	rule.Category = rs.inferCategory(rule.Classtype)

	return rule
}

// inferCategory 根据classtype推断类别
func (rs *RuleService) inferCategory(classtype string) string {
	switch {
	case strings.Contains(classtype, "admin"):
		return "attempted-admin"
	case strings.Contains(classtype, "dos"):
		return "attempted-dos"
	case strings.Contains(classtype, "user"):
		return "attempted-user"
	case strings.Contains(classtype, "recon"):
		return "attempted-recon"
	case strings.Contains(classtype, "web"):
		return "web-application-attack"
	case strings.Contains(classtype, "trojan"):
		return "trojan-activity"
	case strings.Contains(classtype, "policy"):
		return "policy-violation"
	default:
		return "misc-activity"
	}
}

// GetRuleByID 根据SID获取规则
func (rs *RuleService) GetRuleByID(sid int) (*models.Rule, error) {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	if rule, exists := rs.ruleCache[sid]; exists {
		return rule, nil
	}

	return nil, fmt.Errorf("规则 %d 不存在", sid)
}

// UpdateRuleStatus 更新规则状态
func (rs *RuleService) UpdateRuleStatus(sid int, enabled bool) error {
	rule, err := rs.GetRuleByID(sid)
	if err != nil {
		return err
	}

	// 读取规则文件
	ruleFilePath := filepath.Join(rs.config.GetRuleDirectory(), rule.File)
	content, err := os.ReadFile(ruleFilePath)
	if err != nil {
		return fmt.Errorf("读取规则文件失败: %w", err)
	}

	// 分割为行
	lines := strings.Split(string(content), "\n")

	// 查找并修改规则
	sidPattern := fmt.Sprintf(`sid\s*:\s*%d`, sid)
	sidRegex := regexp.MustCompile(sidPattern)

	modified := false
	for i, line := range lines {
		if sidRegex.MatchString(line) {
			currentlyEnabled := !strings.HasPrefix(strings.TrimSpace(line), "#")

			if currentlyEnabled != enabled {
				if enabled {
					// 启用规则：移除注释符号
					lines[i] = strings.TrimLeft(strings.TrimSpace(line), "#")
				} else {
					// 禁用规则：添加注释符号
					if !strings.HasPrefix(strings.TrimSpace(line), "#") {
						lines[i] = "# " + line
					}
				}
				modified = true
			}
			break
		}
	}

	if !modified {
		return fmt.Errorf("未找到指定SID的规则或规则状态已经是请求的状态")
	}

	// 写入修改后的内容
	newContent := strings.Join(lines, "\n")
	if err := os.WriteFile(ruleFilePath, []byte(newContent), 0644); err != nil {
		return fmt.Errorf("写入规则文件失败: %w", err)
	}

	// 更新缓存
	rs.mu.Lock()
	if cachedRule, exists := rs.ruleCache[sid]; exists {
		cachedRule.Enabled = enabled
	}
	rs.mu.Unlock()

	return nil
}

// SearchRules 搜索规则
func (rs *RuleService) SearchRules(keyword string) ([]*models.Rule, error) {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	var results []*models.Rule
	keyword = strings.ToLower(keyword)

	for _, rule := range rs.ruleCache {
		if strings.Contains(strings.ToLower(rule.Message), keyword) ||
			strings.Contains(strings.ToLower(rule.Classtype), keyword) ||
			strings.Contains(strings.ToLower(rule.Category), keyword) {
			results = append(results, rule)
		}
	}

	return results, nil
}

// GetRulesByCategory 根据类别获取规则
func (rs *RuleService) GetRulesByCategory(category string) ([]*models.Rule, error) {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	var results []*models.Rule

	for _, rule := range rs.ruleCache {
		if rule.Category == category {
			results = append(results, rule)
		}
	}

	return results, nil
}

// GetRuleStatistics 获取规则统计信息
func (rs *RuleService) GetRuleStatistics() map[string]interface{} {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	stats := map[string]interface{}{
		"total":    len(rs.ruleCache),
		"enabled":  0,
		"disabled": 0,
	}

	categories := make(map[string]int)

	for _, rule := range rs.ruleCache {
		if rule.Enabled {
			stats["enabled"] = stats["enabled"].(int) + 1
		} else {
			stats["disabled"] = stats["disabled"].(int) + 1
		}

		categories[rule.Category]++
	}

	stats["categories"] = categories

	return stats
}

// UpdateRuleFile 更新规则文件
func (rs *RuleService) UpdateRuleFile(fileName string, content string) (string, error) {
	ruleDir := rs.config.GetRuleDirectory()

	// 确保文件名安全
	if fileName == "" {
		fileName = "custom.rules"
	}
	fileName = filepath.Base(fileName)
	if filepath.Ext(fileName) != ".rules" {
		fileName += ".rules"
	}

	ruleFilePath := filepath.Join(ruleDir, fileName)

	// 检查规则目录是否存在，不存在则创建
	if _, err := os.Stat(ruleDir); os.IsNotExist(err) {
		if err := os.MkdirAll(ruleDir, 0755); err != nil {
			appLogger.Fatal("创建规则目录失败: %v", err)
			return "", fmt.Errorf("创建规则目录失败: %w", err)
		}
	}

	// 备份原规则文件（如果存在）
	if _, err := os.Stat(ruleFilePath); err == nil {
		backupPath := ruleFilePath + ".bak." + time.Now().Format("20060102150405")
		appLogger.Info("备份规则文件: %s", backupPath)
		originalContent, err := os.ReadFile(ruleFilePath)
		if err == nil {
			err = os.WriteFile(backupPath, originalContent, 0644)
			if err != nil {
				// 记录备份失败但不中断流程
				appLogger.Error("备份规则文件失败: %v", err)
			}
		}
	}

	// 写入新规则内容
	err := os.WriteFile(ruleFilePath, []byte(content), 0644)
	if err != nil {
		appLogger.Error("写入规则文件失败: %v", err)
		return "", fmt.Errorf("写入规则文件失败: %w", err)
	}

	// 更新缓存
	rs.reloadCache()

	return ruleFilePath, nil
}

// reloadCache 重新加载规则缓存
func (rs *RuleService) reloadCache() {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	// 清空缓存
	rs.ruleCache = make(map[int]*models.Rule)

	// 重新加载规则
	ruleDir := rs.config.GetRuleDirectory()
	filepath.Walk(ruleDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".rules") {
			fileRules, _ := rs.parseRuleFile(path)
			for _, rule := range fileRules {
				if rule.Sid > 0 {
					rs.ruleCache[rule.Sid] = rule
				}
			}
		}
		return nil
	})
}
