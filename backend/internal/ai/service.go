package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"netwatch/internal/config"
	"netwatch/internal/models"
	"netwatch/pkg/logger"

	"github.com/go-resty/resty/v2"
)

// AIService AI分析服务
type AIService struct {
	config *config.AIConfig
	client *resty.Client
}

// NewAIService 创建AI服务实例
func NewAIService(cfg *config.AIConfig) *AIService {
	client := resty.New()
	client.SetTimeout(cfg.Timeout)
	client.SetRetryCount(cfg.RetryAttempts)
	client.SetRetryWaitTime(1 * time.Second)
	client.SetRetryMaxWaitTime(5 * time.Second)

	return &AIService{
		config: cfg,
		client: client,
	}
}

// AlertAnalysisRequest 告警分析请求
type AlertAnalysisRequest struct {
	Alert  *models.Alert `json:"alert"`
	Prompt string        `json:"prompt,omitempty"`
}

// AlertAnalysisResponse 告警分析响应
type AlertAnalysisResponse struct {
	ThreatLevel   int    `json:"threat_level"`   // 威胁等级 1-5
	AttackType    string `json:"attack_type"`    // 攻击类型
	Severity      string `json:"severity"`       // 严重程度
	Confidence    float64 `json:"confidence"`    // 置信度 0-1
	Summary       string `json:"summary"`        // 摘要
	Recommendation string `json:"recommendation"` // 建议措施
	IOCs          []string `json:"iocs"`         // 威胁指标
	MitreTactics  []string `json:"mitre_tactics"` // MITRE ATT&CK 战术
	MitreTechniques []string `json:"mitre_techniques"` // MITRE ATT&CK 技术
	RawResponse   string `json:"raw_response"`   // 原始AI响应
}

// BatchAnalysisRequest 批量分析请求
type BatchAnalysisRequest struct {
	Alerts []models.Alert `json:"alerts"`
	Prompt string         `json:"prompt,omitempty"`
}

// BatchAnalysisResponse 批量分析响应
type BatchAnalysisResponse struct {
	Results []AlertAnalysisResponse `json:"results"`
	Summary string                  `json:"summary"`
	Stats   struct {
		TotalAlerts    int `json:"total_alerts"`
		HighThreat     int `json:"high_threat"`
		MediumThreat   int `json:"medium_threat"`
		LowThreat      int `json:"low_threat"`
		ProcessingTime int `json:"processing_time_ms"`
	} `json:"stats"`
}

// ThreatSummaryRequest 威胁摘要请求
type ThreatSummaryRequest struct {
	TimeRange string `json:"time_range"` // 1h, 24h, 7d, 30d
	Category  string `json:"category,omitempty"`
	MinThreatLevel int `json:"min_threat_level"`
}

// ThreatSummaryResponse 威胁摘要响应
type ThreatSummaryResponse struct {
	Summary        string            `json:"summary"`
	KeyFindings    []string          `json:"key_findings"`
	Trends         map[string]string `json:"trends"`
	Recommendations []string         `json:"recommendations"`
	ThreatLandscape string           `json:"threat_landscape"`
}

// AnalyzeAlert 分析单个告警
func (s *AIService) AnalyzeAlert(ctx context.Context, alert *models.Alert) (*AlertAnalysisResponse, error) {
	// 构造分析提示词
	prompt := s.buildAlertAnalysisPrompt(alert)
	
	// 调用AI API
	response, err := s.callAIAPI(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("调用AI API失败: %w", err)
	}

	// 解析AI响应
	analysis, err := s.parseAlertAnalysisResponse(response)
	if err != nil {
		logger.Error("解析AI响应失败", logger.Err(err), logger.String("response", response))
		// 返回基础分析结果
		return s.generateFallbackAnalysis(alert, response), nil
	}

	analysis.RawResponse = response
	return analysis, nil
}

// AnalyzeBatch 批量分析告警
func (s *AIService) AnalyzeBatch(ctx context.Context, alerts []models.Alert) (*BatchAnalysisResponse, error) {
	if len(alerts) == 0 {
		return &BatchAnalysisResponse{}, nil
	}

	startTime := time.Now()
	results := make([]AlertAnalysisResponse, 0, len(alerts))
	
	// 分批处理
	batchSize := s.config.BatchSize
	if batchSize <= 0 {
		batchSize = 10
	}

	for i := 0; i < len(alerts); i += batchSize {
		end := i + batchSize
		if end > len(alerts) {
			end = len(alerts)
		}

		batch := alerts[i:end]
		batchResults, err := s.processBatch(ctx, batch)
		if err != nil {
			logger.Error("批量处理失败", logger.Err(err))
			// 继续处理下一批
			continue
		}

		results = append(results, batchResults...)
	}

	// 生成摘要
	summary := s.generateBatchSummary(results)
	
	// 统计信息
	stats := s.calculateBatchStats(results, time.Since(startTime))

	return &BatchAnalysisResponse{
		Results: results,
		Summary: summary,
		Stats:   stats,
	}, nil
}

// GenerateThreatSummary 生成威胁摘要
func (s *AIService) GenerateThreatSummary(ctx context.Context, req *ThreatSummaryRequest) (*ThreatSummaryResponse, error) {
	prompt := s.buildThreatSummaryPrompt(req)
	
	response, err := s.callAIAPI(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("生成威胁摘要失败: %w", err)
	}

	summary, err := s.parseThreatSummaryResponse(response)
	if err != nil {
		logger.Error("解析威胁摘要响应失败", logger.Err(err))
		return &ThreatSummaryResponse{
			Summary: response,
		}, nil
	}

	return summary, nil
}

// buildAlertAnalysisPrompt 构建告警分析提示词
func (s *AIService) buildAlertAnalysisPrompt(alert *models.Alert) string {
	basePrompt := s.config.CustomPrompts["alert_analysis"]
	if basePrompt == "" {
		basePrompt = "分析以下网络安全告警，提供威胁等级、攻击类型和建议措施："
	}

	promptBuilder := strings.Builder{}
	promptBuilder.WriteString(basePrompt)
	promptBuilder.WriteString("\n\n")
	promptBuilder.WriteString("告警信息：\n")
	promptBuilder.WriteString(fmt.Sprintf("- 时间: %s\n", alert.Timestamp.Format("2006-01-02 15:04:05")))
	promptBuilder.WriteString(fmt.Sprintf("- 源IP: %s:%d\n", alert.SrcIP, alert.SrcPort))
	promptBuilder.WriteString(fmt.Sprintf("- 目标IP: %s:%d\n", alert.DestIP, alert.DestPort))
	promptBuilder.WriteString(fmt.Sprintf("- 协议: %s\n", alert.Protocol))
	if alert.AppProtocol != "" {
		promptBuilder.WriteString(fmt.Sprintf("- 应用协议: %s\n", alert.AppProtocol))
	}
	promptBuilder.WriteString(fmt.Sprintf("- 规则ID: %d\n", alert.Sid))
	promptBuilder.WriteString(fmt.Sprintf("- 签名: %s\n", alert.Signature))
	promptBuilder.WriteString(fmt.Sprintf("- 类别: %s\n", alert.Category))
	promptBuilder.WriteString(fmt.Sprintf("- 严重程度: %d\n", alert.Severity))
	promptBuilder.WriteString(fmt.Sprintf("- 动作: %s\n", alert.Action))
	
	if alert.Payload != "" {
		promptBuilder.WriteString(fmt.Sprintf("- 载荷: %s\n", alert.Payload))
	}

	promptBuilder.WriteString("\n请以JSON格式返回分析结果，包含以下字段：\n")
	promptBuilder.WriteString("{\n")
	promptBuilder.WriteString("  \"threat_level\": 1-5 (1=低威胁, 5=高威胁),\n")
	promptBuilder.WriteString("  \"attack_type\": \"攻击类型\",\n")
	promptBuilder.WriteString("  \"severity\": \"low|medium|high|critical\",\n")
	promptBuilder.WriteString("  \"confidence\": 0.0-1.0,\n")
	promptBuilder.WriteString("  \"summary\": \"简要分析\",\n")
	promptBuilder.WriteString("  \"recommendation\": \"建议措施\",\n")
	promptBuilder.WriteString("  \"iocs\": [\"威胁指标列表\"],\n")
	promptBuilder.WriteString("  \"mitre_tactics\": [\"MITRE ATT&CK 战术\"],\n")
	promptBuilder.WriteString("  \"mitre_techniques\": [\"MITRE ATT&CK 技术\"]\n")
	promptBuilder.WriteString("}")

	return promptBuilder.String()
}

// buildThreatSummaryPrompt 构建威胁摘要提示词
func (s *AIService) buildThreatSummaryPrompt(req *ThreatSummaryRequest) string {
	basePrompt := s.config.CustomPrompts["threat_summary"]
	if basePrompt == "" {
		basePrompt = "总结以下威胁情报信息："
	}

	promptBuilder := strings.Builder{}
	promptBuilder.WriteString(basePrompt)
	promptBuilder.WriteString(fmt.Sprintf("\n\n时间范围: %s\n", req.TimeRange))
	if req.Category != "" {
		promptBuilder.WriteString(fmt.Sprintf("告警类别: %s\n", req.Category))
	}
	promptBuilder.WriteString(fmt.Sprintf("最低威胁等级: %d\n", req.MinThreatLevel))

	promptBuilder.WriteString("\n请以JSON格式返回威胁摘要，包含以下字段：\n")
	promptBuilder.WriteString("{\n")
	promptBuilder.WriteString("  \"summary\": \"总体威胁情况摘要\",\n")
	promptBuilder.WriteString("  \"key_findings\": [\"关键发现列表\"],\n")
	promptBuilder.WriteString("  \"trends\": {\"威胁趋势分析\": \"描述\"},\n")
	promptBuilder.WriteString("  \"recommendations\": [\"安全建议列表\"],\n")
	promptBuilder.WriteString("  \"threat_landscape\": \"威胁态势描述\"\n")
	promptBuilder.WriteString("}")

	return promptBuilder.String()
}

// callAIAPI 调用AI API
func (s *AIService) callAIAPI(ctx context.Context, prompt string) (string, error) {
	switch s.config.Provider {
	case "openai":
		return s.callOpenAI(ctx, prompt)
	case "azure":
		return s.callAzureOpenAI(ctx, prompt)
	case "local":
		return s.callLocalAPI(ctx, prompt)
	default:
		return "", fmt.Errorf("不支持的AI提供商: %s", s.config.Provider)
	}
}

// callOpenAI 调用OpenAI API
func (s *AIService) callOpenAI(ctx context.Context, prompt string) (string, error) {
	if s.config.APIKey == "" {
		return "", fmt.Errorf("OpenAI API密钥未配置")
	}

	endpoint := "https://api.openai.com/v1/chat/completions"
	if s.config.Endpoint != "" {
		endpoint = s.config.Endpoint
	}

	payload := map[string]interface{}{
		"model": s.config.Model,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": prompt,
			},
		},
		"max_tokens":  s.config.MaxTokens,
		"temperature": s.config.Temperature,
	}

	resp, err := s.client.R().
		SetContext(ctx).
		SetHeader("Authorization", "Bearer "+s.config.APIKey).
		SetHeader("Content-Type", "application/json").
		SetBody(payload).
		Post(endpoint)

	if err != nil {
		return "", fmt.Errorf("请求失败: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return "", fmt.Errorf("API请求失败: %d %s", resp.StatusCode(), string(resp.Body()))
	}

	var response struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if len(response.Choices) == 0 {
		return "", fmt.Errorf("AI响应为空")
	}

	return response.Choices[0].Message.Content, nil
}

// callAzureOpenAI 调用Azure OpenAI API
func (s *AIService) callAzureOpenAI(ctx context.Context, prompt string) (string, error) {
	// TODO: 实现Azure OpenAI调用
	return "", fmt.Errorf("Azure OpenAI暂未实现")
}

// callLocalAPI 调用本地AI API
func (s *AIService) callLocalAPI(ctx context.Context, prompt string) (string, error) {
	if s.config.Endpoint == "" {
		return "", fmt.Errorf("本地API端点未配置")
	}

	payload := map[string]interface{}{
		"prompt":      prompt,
		"max_tokens":  s.config.MaxTokens,
		"temperature": s.config.Temperature,
	}

	resp, err := s.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", "application/json").
		SetBody(payload).
		Post(s.config.Endpoint)

	if err != nil {
		return "", fmt.Errorf("请求失败: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return "", fmt.Errorf("API请求失败: %d %s", resp.StatusCode(), string(resp.Body()))
	}

	var response struct {
		Response string `json:"response"`
	}

	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	return response.Response, nil
}

// parseAlertAnalysisResponse 解析告警分析响应
func (s *AIService) parseAlertAnalysisResponse(response string) (*AlertAnalysisResponse, error) {
	// 尝试提取JSON部分
	jsonStr := s.extractJSON(response)
	if jsonStr == "" {
		return nil, fmt.Errorf("响应中未找到有效的JSON")
	}

	var analysis AlertAnalysisResponse
	if err := json.Unmarshal([]byte(jsonStr), &analysis); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %w", err)
	}

	// 验证必填字段
	if analysis.ThreatLevel < 1 || analysis.ThreatLevel > 5 {
		analysis.ThreatLevel = 3 // 默认中等威胁
	}
	if analysis.Confidence < 0 || analysis.Confidence > 1 {
		analysis.Confidence = 0.5 // 默认50%置信度
	}

	return &analysis, nil
}

// parseThreatSummaryResponse 解析威胁摘要响应
func (s *AIService) parseThreatSummaryResponse(response string) (*ThreatSummaryResponse, error) {
	jsonStr := s.extractJSON(response)
	if jsonStr == "" {
		return nil, fmt.Errorf("响应中未找到有效的JSON")
	}

	var summary ThreatSummaryResponse
	if err := json.Unmarshal([]byte(jsonStr), &summary); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %w", err)
	}

	return &summary, nil
}

// extractJSON 从响应中提取JSON
func (s *AIService) extractJSON(response string) string {
	// 查找JSON起始位置
	start := strings.Index(response, "{")
	if start == -1 {
		return ""
	}

	// 查找JSON结束位置
	braceCount := 0
	for i := start; i < len(response); i++ {
		switch response[i] {
		case '{':
			braceCount++
		case '}':
			braceCount--
			if braceCount == 0 {
				return response[start : i+1]
			}
		}
	}

	return ""
}

// generateFallbackAnalysis 生成备用分析结果
func (s *AIService) generateFallbackAnalysis(alert *models.Alert, rawResponse string) *AlertAnalysisResponse {
	// 基于规则的简单分析
	threatLevel := s.calculateBasicThreatLevel(alert)
	attackType := s.inferAttackType(alert)
	severity := s.mapSeverity(alert.Severity)

	return &AlertAnalysisResponse{
		ThreatLevel:    threatLevel,
		AttackType:     attackType,
		Severity:       severity,
		Confidence:     0.3, // 低置信度
		Summary:        fmt.Sprintf("检测到%s类型的网络活动", attackType),
		Recommendation: "建议进一步调查此告警",
		RawResponse:    rawResponse,
	}
}

// calculateBasicThreatLevel 计算基础威胁等级
func (s *AIService) calculateBasicThreatLevel(alert *models.Alert) int {
	level := 1

	// 基于严重程度
	switch alert.Severity {
	case 1:
		level = 5 // 高威胁
	case 2:
		level = 4 // 中高威胁
	case 3:
		level = 3 // 中等威胁
	default:
		level = 2 // 低威胁
	}

	// 基于类别调整
	if strings.Contains(strings.ToLower(alert.Category), "trojan") ||
		strings.Contains(strings.ToLower(alert.Category), "malware") {
		level = 5
	}

	if level > 5 {
		level = 5
	}

	return level
}

// inferAttackType 推断攻击类型
func (s *AIService) inferAttackType(alert *models.Alert) string {
	signature := strings.ToLower(alert.Signature)
	category := strings.ToLower(alert.Category)

	if strings.Contains(signature, "sql") || strings.Contains(category, "sql") {
		return "SQL注入"
	}
	if strings.Contains(signature, "xss") || strings.Contains(signature, "script") {
		return "跨站脚本攻击"
	}
	if strings.Contains(signature, "dos") || strings.Contains(category, "dos") {
		return "拒绝服务攻击"
	}
	if strings.Contains(signature, "scan") || strings.Contains(category, "recon") {
		return "网络扫描"
	}
	if strings.Contains(signature, "trojan") || strings.Contains(category, "trojan") {
		return "木马活动"
	}

	return "网络异常"
}

// mapSeverity 映射严重程度
func (s *AIService) mapSeverity(severity int) string {
	switch severity {
	case 1:
		return "critical"
	case 2:
		return "high"
	case 3:
		return "medium"
	default:
		return "low"
	}
}

// processBatch 处理批量告警
func (s *AIService) processBatch(ctx context.Context, alerts []models.Alert) ([]AlertAnalysisResponse, error) {
	results := make([]AlertAnalysisResponse, 0, len(alerts))

	for _, alert := range alerts {
		analysis, err := s.AnalyzeAlert(ctx, &alert)
		if err != nil {
			logger.Error("分析告警失败", 
				logger.String("alert_id", alert.ID),
				logger.Err(err))
			continue
		}
		results = append(results, *analysis)
	}

	return results, nil
}

// generateBatchSummary 生成批量分析摘要
func (s *AIService) generateBatchSummary(results []AlertAnalysisResponse) string {
	if len(results) == 0 {
		return "没有告警需要分析"
	}

	highThreat := 0
	mediumThreat := 0
	lowThreat := 0

	for _, result := range results {
		switch result.ThreatLevel {
		case 4, 5:
			highThreat++
		case 3:
			mediumThreat++
		default:
			lowThreat++
		}
	}

	return fmt.Sprintf("共分析了%d个告警，其中高威胁%d个，中等威胁%d个，低威胁%d个",
		len(results), highThreat, mediumThreat, lowThreat)
}

// calculateBatchStats 计算批量统计信息
func (s *AIService) calculateBatchStats(results []AlertAnalysisResponse, duration time.Duration) struct {
	TotalAlerts    int `json:"total_alerts"`
	HighThreat     int `json:"high_threat"`
	MediumThreat   int `json:"medium_threat"`
	LowThreat      int `json:"low_threat"`
	ProcessingTime int `json:"processing_time_ms"`
} {
	stats := struct {
		TotalAlerts    int `json:"total_alerts"`
		HighThreat     int `json:"high_threat"`
		MediumThreat   int `json:"medium_threat"`
		LowThreat      int `json:"low_threat"`
		ProcessingTime int `json:"processing_time_ms"`
	}{
		TotalAlerts:    len(results),
		ProcessingTime: int(duration.Milliseconds()),
	}

	for _, result := range results {
		switch result.ThreatLevel {
		case 4, 5:
			stats.HighThreat++
		case 3:
			stats.MediumThreat++
		default:
			stats.LowThreat++
		}
	}

	return stats
}