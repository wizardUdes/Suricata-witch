package services

import (
	"testing"
)

// TestCategoryExtraction 测试分类提取功能
func TestCategoryExtraction(t *testing.T) {
	service := &DailyRuleService{}

	testCases := []struct {
		ruleContent string
		expected    string
	}{
		{
			`alert tcp any any -> any any (msg:"ET MALWARE Malicious File Download"; sid:1001;)`,
			"MALWARE",
		},
		{
			`alert tcp any any -> any any (msg:"ET SCAN Port Scan Detected"; sid:1002;)`,
			"SCAN",
		},
		{
			`alert tcp any any -> any any (msg:"ET FILE_SHARING P2P Traffic"; sid:1003;)`,
			"FILE_SHARING",
		},
		{
			`alert tcp any any -> any any (msg:"ET EXPLOIT Exploit Attempt"; sid:1004;)`,
			"EXPLOIT",
		},
		{
			`alert tcp any any -> any any (msg:"ET BOTNET C2 Communication"; sid:1005;)`,
			"BOTNET",
		},
	}

	for i, tc := range testCases {
		result := service.extractCategoryName(tc.ruleContent)
		if result != tc.expected {
			t.Errorf("测试用例 %d 失败: 期望 %s，实际 %s", i+1, tc.expected, result)
		}
	}
}

// TestSidExtraction 测试SID提取功能
func TestSidExtraction(t *testing.T) {
	service := &DailyRuleService{}

	testCases := []struct {
		ruleContent string
		expected    int
	}{
		{
			`alert tcp any any -> any any (msg:"ET MALWARE Malicious File Download"; sid:1001;)`,
			1001,
		},
		{
			`alert tcp any any -> any any (msg:"ET SCAN Port Scan Detected"; sid:2000000;)`,
			2000000,
		},
		{
			`alert tcp any any -> any any (msg:"ET FILE_SHARING P2P Traffic"; sid:3000000;)`,
			3000000,
		},
	}

	for i, tc := range testCases {
		result := service.extractSid(tc.ruleContent)
		if result != tc.expected {
			t.Errorf("测试用例 %d 失败: 期望 %d，实际 %d", i+1, tc.expected, result)
		}
	}
}

// TestMsgExtraction 测试消息提取功能
func TestMsgExtraction(t *testing.T) {
	service := &DailyRuleService{}

	testCases := []struct {
		ruleContent string
		expected    string
	}{
		{
			`alert tcp any any -> any any (msg:"ET MALWARE Malicious File Download"; sid:1001;)`,
			"ET MALWARE Malicious File Download",
		},
		{
			`alert tcp any any -> any any (msg:"ET SCAN Port Scan Detected"; sid:1002;)`,
			"ET SCAN Port Scan Detected",
		},
		{
			`alert tcp any any -> any any (msg:"ET FILE_SHARING P2P Traffic"; sid:1003;)`,
			"ET FILE_SHARING P2P Traffic",
		},
	}

	for i, tc := range testCases {
		result := service.extractMsg(tc.ruleContent)
		if result != tc.expected {
			t.Errorf("测试用例 %d 失败: 期望 %s，实际 %s", i+1, tc.expected, result)
		}
	}
}

// TestClasstypeExtraction 测试classtype提取功能
func TestClasstypeExtraction(t *testing.T) {
	service := &DailyRuleService{}

	testCases := []struct {
		ruleContent string
		expected    string
	}{
		{
			`alert tcp any any -> any any (msg:"ET MALWARE Malicious File Download"; sid:1001; classtype:trojan-activity;)`,
			"trojan-activity",
		},
		{
			`alert tcp any any -> any any (msg:"ET SCAN Port Scan Detected"; sid:1002; classtype:attempted-recon;)`,
			"attempted-recon",
		},
		{
			`alert tcp any any -> any any (msg:"ET FILE_SHARING P2P Traffic"; sid:1003; classtype:policy-violation;)`,
			"policy-violation",
		},
	}

	for i, tc := range testCases {
		result := service.extractClasstype(tc.ruleContent)
		if result != tc.expected {
			t.Errorf("测试用例 %d 失败: 期望 %s，实际 %s", i+1, tc.expected, result)
		}
	}
}

// TestBatchProcessingLogic 测试批处理逻辑（不依赖数据库）
func TestBatchProcessingLogic(t *testing.T) {
	// 创建测试规则（包含重复的分类）
	testRules := []string{
		`alert tcp any any -> any any (msg:"ET MALWARE Malicious File Download"; sid:1001; classtype:trojan-activity;)`,
		`alert tcp any any -> any any (msg:"ET MALWARE Suspicious Connection"; sid:1002; classtype:trojan-activity;)`,
		`alert tcp any any -> any any (msg:"ET SCAN Port Scan Detected"; sid:1003; classtype:attempted-recon;)`,
		`alert tcp any any -> any any (msg:"ET SCAN Network Scan"; sid:1004; classtype:attempted-recon;)`,
		`alert tcp any any -> any any (msg:"ET FILE_SHARING P2P Traffic"; sid:1005; classtype:policy-violation;)`,
		`alert tcp any any -> any any (msg:"ET FILE_SHARING Torrent Activity"; sid:1006; classtype:policy-violation;)`,
		`alert tcp any any -> any any (msg:"ET EXPLOIT Exploit Attempt"; sid:1007; classtype:attempted-admin;)`,
		`alert tcp any any -> any any (msg:"ET EXPLOIT Vulnerability Scan"; sid:1008; classtype:attempted-admin;)`,
	}

	service := &DailyRuleService{}

	// 第一步：提取所有规则需要的分类名称并去重
	categoryNames := make(map[string]bool)
	for _, ruleContent := range testRules {
		if ruleContent == "" || ruleContent[0] == '#' {
			continue
		}
		categoryName := service.extractCategoryName(ruleContent)
		if categoryName != "" {
			categoryNames[categoryName] = true
		}
	}

	// 验证去重效果
	expectedCategories := 4 // MALWARE, SCAN, FILE_SHARING, EXPLOIT
	if len(categoryNames) != expectedCategories {
		t.Errorf("期望去重后有 %d 个分类，实际有 %d 个", expectedCategories, len(categoryNames))
	}

	// 验证分类名称
	expectedCategoryNames := map[string]bool{
		"MALWARE":      true,
		"SCAN":         true,
		"FILE_SHARING": true,
		"EXPLOIT":      true,
	}

	for categoryName := range categoryNames {
		if !expectedCategoryNames[categoryName] {
			t.Errorf("发现意外的分类名称: %s", categoryName)
		}
	}

	t.Logf("分类去重测试通过:")
	t.Logf("- 原始规则数量: %d", len(testRules))
	t.Logf("- 去重后分类数量: %d", len(categoryNames))
	for categoryName := range categoryNames {
		t.Logf("  - %s", categoryName)
	}
}

// BenchmarkCategoryExtraction 性能基准测试
func BenchmarkCategoryExtraction(b *testing.B) {
	service := &DailyRuleService{}
	ruleContent := `alert tcp any any -> any any (msg:"ET MALWARE Malicious File Download"; sid:1001; classtype:trojan-activity;)`

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		service.extractCategoryName(ruleContent)
	}
}

// BenchmarkSidExtraction 性能基准测试
func BenchmarkSidExtraction(b *testing.B) {
	service := &DailyRuleService{}
	ruleContent := `alert tcp any any -> any any (msg:"ET MALWARE Malicious File Download"; sid:1001; classtype:trojan-activity;)`

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		service.extractSid(ruleContent)
	}
}
