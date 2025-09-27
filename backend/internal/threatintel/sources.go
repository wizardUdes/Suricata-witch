package threatintel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"netwatch/internal/config"

	"github.com/go-resty/resty/v2"
)

// VirusTotalSource VirusTotal威胁情报源
type VirusTotalSource struct {
	config   config.ThreatIntelSource
	client   *resty.Client
	enabled  bool
	priority int
}

// NewVirusTotalSource 创建VirusTotal源
func NewVirusTotalSource(config config.ThreatIntelSource, client *resty.Client) *VirusTotalSource {
	return &VirusTotalSource{
		config:   config,
		client:   client,
		enabled:  config.Enabled,
		priority: config.Priority,
	}
}

func (v *VirusTotalSource) GetName() string     { return v.config.Name }
func (v *VirusTotalSource) GetType() string     { return v.config.Type }
func (v *VirusTotalSource) IsEnabled() bool     { return v.enabled }
func (v *VirusTotalSource) GetPriority() int    { return v.priority }
func (v *VirusTotalSource) SetEnabled(enabled bool) { v.enabled = enabled }

func (v *VirusTotalSource) CheckIP(ctx context.Context, ip string) (*ThreatIntelResult, error) {
	if v.config.APIKey == "" {
		return nil, fmt.Errorf("VirusTotal API key未配置")
	}

	endpoint := fmt.Sprintf("%s/ip-addresses/%s", v.config.URL, ip)
	
	resp, err := v.client.R().
		SetContext(ctx).
		SetHeader("x-apikey", v.config.APIKey).
		Get(endpoint)

	if err != nil {
		return nil, fmt.Errorf("VirusTotal API请求失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("VirusTotal API错误: %d", resp.StatusCode())
	}

	var vtResponse struct {
		Data struct {
			Attributes struct {
				LastAnalysisStats struct {
					Malicious int `json:"malicious"`
					Harmless  int `json:"harmless"`
				} `json:"last_analysis_stats"`
				Reputation int      `json:"reputation"`
				Country    string   `json:"country"`
				Tags       []string `json:"tags"`
			} `json:"attributes"`
		} `json:"data"`
	}

	if err := json.Unmarshal(resp.Body(), &vtResponse); err != nil {
		return nil, fmt.Errorf("解析VirusTotal响应失败: %w", err)
	}

	result := &ThreatIntelResult{
		Source:      v.GetName(),
		IOC:         ip,
		IOCType:     "ip",
		IsMalicious: vtResponse.Data.Attributes.LastAnalysisStats.Malicious > 0,
		Score:       vtResponse.Data.Attributes.Reputation,
		Tags:        vtResponse.Data.Attributes.Tags,
		Metadata: map[string]interface{}{
			"malicious_count": vtResponse.Data.Attributes.LastAnalysisStats.Malicious,
			"harmless_count":  vtResponse.Data.Attributes.LastAnalysisStats.Harmless,
			"country":         vtResponse.Data.Attributes.Country,
		},
	}

	// 计算置信度
	total := vtResponse.Data.Attributes.LastAnalysisStats.Malicious + vtResponse.Data.Attributes.LastAnalysisStats.Harmless
	if total > 0 {
		result.Confidence = float64(vtResponse.Data.Attributes.LastAnalysisStats.Malicious) / float64(total)
	}

	// 设置威胁类型
	if result.IsMalicious {
		result.ThreatType = "malicious_ip"
		result.Description = "VirusTotal检测为恶意IP"
	}

	return result, nil
}

func (v *VirusTotalSource) CheckDomain(ctx context.Context, domain string) (*ThreatIntelResult, error) {
	// 类似IP检查的实现
	return nil, fmt.Errorf("VirusTotal域名检查暂未实现")
}

func (v *VirusTotalSource) CheckHash(ctx context.Context, hash string) (*ThreatIntelResult, error) {
	// 类似IP检查的实现
	return nil, fmt.Errorf("VirusTotal哈希检查暂未实现")
}

func (v *VirusTotalSource) CheckURL(ctx context.Context, url string) (*ThreatIntelResult, error) {
	// 类似IP检查的实现
	return nil, fmt.Errorf("VirusTotal URL检查暂未实现")
}

// AbuseIPDBSource AbuseIPDB威胁情报源
type AbuseIPDBSource struct {
	config   config.ThreatIntelSource
	client   *resty.Client
	enabled  bool
	priority int
}

// NewAbuseIPDBSource 创建AbuseIPDB源
func NewAbuseIPDBSource(config config.ThreatIntelSource, client *resty.Client) *AbuseIPDBSource {
	return &AbuseIPDBSource{
		config:   config,
		client:   client,
		enabled:  config.Enabled,
		priority: config.Priority,
	}
}

func (a *AbuseIPDBSource) GetName() string     { return a.config.Name }
func (a *AbuseIPDBSource) GetType() string     { return a.config.Type }
func (a *AbuseIPDBSource) IsEnabled() bool     { return a.enabled }
func (a *AbuseIPDBSource) GetPriority() int    { return a.priority }
func (a *AbuseIPDBSource) SetEnabled(enabled bool) { a.enabled = enabled }

func (a *AbuseIPDBSource) CheckIP(ctx context.Context, ip string) (*ThreatIntelResult, error) {
	if a.config.APIKey == "" {
		return nil, fmt.Errorf("AbuseIPDB API key未配置")
	}

	endpoint := fmt.Sprintf("%s/check", a.config.URL)
	
	resp, err := a.client.R().
		SetContext(ctx).
		SetHeader("Key", a.config.APIKey).
		SetHeader("Accept", "application/json").
		SetQueryParam("ipAddress", ip).
		SetQueryParam("maxAgeInDays", "90").
		SetQueryParam("verbose", "true").
		Get(endpoint)

	if err != nil {
		return nil, fmt.Errorf("AbuseIPDB API请求失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("AbuseIPDB API错误: %d", resp.StatusCode())
	}

	var abuseResponse struct {
		Data struct {
			IPAddress            string    `json:"ipAddress"`
			IsPublic             bool      `json:"isPublic"`
			IPVersion            int       `json:"ipVersion"`
			IsWhitelisted        bool      `json:"isWhitelisted"`
			AbuseConfidenceScore int       `json:"abuseConfidenceScore"`
			CountryCode          string    `json:"countryCode"`
			UsageType            string    `json:"usageType"`
			ISP                  string    `json:"isp"`
			Domain               string    `json:"domain"`
			TotalReports         int       `json:"totalReports"`
			NumDistinctUsers     int       `json:"numDistinctUsers"`
			LastReportedAt       *string   `json:"lastReportedAt"`
		} `json:"data"`
	}

	if err := json.Unmarshal(resp.Body(), &abuseResponse); err != nil {
		return nil, fmt.Errorf("解析AbuseIPDB响应失败: %w", err)
	}

	result := &ThreatIntelResult{
		Source:      a.GetName(),
		IOC:         ip,
		IOCType:     "ip",
		IsMalicious: abuseResponse.Data.AbuseConfidenceScore > 25, // 25%以上认为恶意
		Score:       abuseResponse.Data.AbuseConfidenceScore,
		Confidence:  float64(abuseResponse.Data.AbuseConfidenceScore) / 100.0,
		Metadata: map[string]interface{}{
			"total_reports":      abuseResponse.Data.TotalReports,
			"distinct_users":     abuseResponse.Data.NumDistinctUsers,
			"country_code":       abuseResponse.Data.CountryCode,
			"usage_type":         abuseResponse.Data.UsageType,
			"isp":               abuseResponse.Data.ISP,
			"domain":            abuseResponse.Data.Domain,
			"is_whitelisted":    abuseResponse.Data.IsWhitelisted,
		},
	}

	if abuseResponse.Data.LastReportedAt != nil {
		if lastReported, err := time.Parse(time.RFC3339, *abuseResponse.Data.LastReportedAt); err == nil {
			result.LastSeen = &lastReported
		}
	}

	if result.IsMalicious {
		result.ThreatType = "abusive_ip"
		result.Description = fmt.Sprintf("AbuseIPDB置信度评分: %d%%", abuseResponse.Data.AbuseConfidenceScore)
	}

	return result, nil
}

func (a *AbuseIPDBSource) CheckDomain(ctx context.Context, domain string) (*ThreatIntelResult, error) {
	return nil, fmt.Errorf("AbuseIPDB不支持域名检查")
}

func (a *AbuseIPDBSource) CheckHash(ctx context.Context, hash string) (*ThreatIntelResult, error) {
	return nil, fmt.Errorf("AbuseIPDB不支持哈希检查")
}

func (a *AbuseIPDBSource) CheckURL(ctx context.Context, url string) (*ThreatIntelResult, error) {
	return nil, fmt.Errorf("AbuseIPDB不支持URL检查")
}

// OTXSource AlienVault OTX威胁情报源
type OTXSource struct {
	config   config.ThreatIntelSource
	client   *resty.Client
	enabled  bool
	priority int
}

// NewOTXSource 创建OTX源
func NewOTXSource(config config.ThreatIntelSource, client *resty.Client) *OTXSource {
	return &OTXSource{
		config:   config,
		client:   client,
		enabled:  config.Enabled,
		priority: config.Priority,
	}
}

func (o *OTXSource) GetName() string     { return o.config.Name }
func (o *OTXSource) GetType() string     { return o.config.Type }
func (o *OTXSource) IsEnabled() bool     { return o.enabled }
func (o *OTXSource) GetPriority() int    { return o.priority }
func (o *OTXSource) SetEnabled(enabled bool) { o.enabled = enabled }

func (o *OTXSource) CheckIP(ctx context.Context, ip string) (*ThreatIntelResult, error) {
	if o.config.APIKey == "" {
		return nil, fmt.Errorf("OTX API key未配置")
	}

	endpoint := fmt.Sprintf("%s/indicators/IPv4/%s/general", o.config.URL, ip)
	
	resp, err := o.client.R().
		SetContext(ctx).
		SetHeader("X-OTX-API-KEY", o.config.APIKey).
		Get(endpoint)

	if err != nil {
		return nil, fmt.Errorf("OTX API请求失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("OTX API错误: %d", resp.StatusCode())
	}

	var otxResponse struct {
		Reputation  int     `json:"reputation"`
		Indicator   string  `json:"indicator"`
		Type        string  `json:"type"`
		CountryName string  `json:"country_name"`
		CountryCode string  `json:"country_code"`
		City        *string `json:"city"`
		Region      *string `json:"region"`
		ASN         string  `json:"asn"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		PulseInfo   struct {
			Count  int `json:"count"`
			Pulses []struct {
				ID          string   `json:"id"`
				Name        string   `json:"name"`
				Description string   `json:"description"`
				Modified    string   `json:"modified"`
				Created     string   `json:"created"`
				Tags        []string `json:"tags"`
				References  []string `json:"references"`
				Public      int      `json:"public"`
			} `json:"pulses"`
		} `json:"pulse_info"`
	}

	if err := json.Unmarshal(resp.Body(), &otxResponse); err != nil {
		return nil, fmt.Errorf("解析OTX响应失败: %w", err)
	}

	// 聚合脉冲标签
	aggregatedTags := make([]string, 0)
	if otxResponse.PulseInfo.Count > 0 {
		tagSet := make(map[string]struct{})
		for _, p := range otxResponse.PulseInfo.Pulses {
			for _, t := range p.Tags {
				if _, ok := tagSet[t]; !ok {
					tagSet[t] = struct{}{}
					aggregatedTags = append(aggregatedTags, t)
				}
			}
		}
	}

	result := &ThreatIntelResult{
		Source:      o.GetName(),
		IOC:         ip,
		IOCType:     "ip",
		IsMalicious: otxResponse.Reputation > 50 || otxResponse.PulseInfo.Count > 0, // reputation 或 脉冲命中
		Score:       otxResponse.Reputation, // 直接使用reputation分数
		Tags:        aggregatedTags,
		Metadata: map[string]interface{}{
			"country_name":    otxResponse.CountryName,
			"country_code":    otxResponse.CountryCode,
			"city":           otxResponse.City,
			"region":         otxResponse.Region,
			"asn":            otxResponse.ASN,
			"latitude":       otxResponse.Latitude,
			"longitude":      otxResponse.Longitude,
			"pulse_count":    otxResponse.PulseInfo.Count,
			"pulses":         otxResponse.PulseInfo.Pulses,
			"indicator":      otxResponse.Indicator,
			"type":           otxResponse.Type,
		},
	}

	// 设置威胁类型、描述与置信度
	if result.IsMalicious {
		result.ThreatType = "malicious_ip"
		result.Description = fmt.Sprintf("OTX声誉评分: %d，脉冲命中: %d", otxResponse.Reputation, otxResponse.PulseInfo.Count)
		result.Confidence = 0.8
		if otxResponse.Reputation >= 80 || otxResponse.PulseInfo.Count >= 5 {
			result.Confidence = 0.95
		}
	} else {
		result.ThreatType = "clean_ip"
		result.Description = fmt.Sprintf("OTX声誉评分: %d，无脉冲命中", otxResponse.Reputation)
		result.Confidence = 0.5
	}

	return result, nil
}

func (o *OTXSource) CheckDomain(ctx context.Context, domain string) (*ThreatIntelResult, error) {
	// 类似IP检查的实现
	return nil, fmt.Errorf("OTX域名检查暂未实现")
}

func (o *OTXSource) CheckHash(ctx context.Context, hash string) (*ThreatIntelResult, error) {
	// 类似IP检查的实现
	return nil, fmt.Errorf("OTX哈希检查暂未实现")
}

func (o *OTXSource) CheckURL(ctx context.Context, url string) (*ThreatIntelResult, error) {
	// 类似IP检查的实现
	return nil, fmt.Errorf("OTX URL检查暂未实现")
}

// URLVoidSource URLVoid威胁情报源
type URLVoidSource struct {
	config   config.ThreatIntelSource
	client   *resty.Client
	enabled  bool
	priority int
}

// NewURLVoidSource 创建URLVoid源
func NewURLVoidSource(config config.ThreatIntelSource, client *resty.Client) *URLVoidSource {
	return &URLVoidSource{
		config:   config,
		client:   client,
		enabled:  config.Enabled,
		priority: config.Priority,
	}
}

func (u *URLVoidSource) GetName() string     { return u.config.Name }
func (u *URLVoidSource) GetType() string     { return u.config.Type }
func (u *URLVoidSource) IsEnabled() bool     { return u.enabled }
func (u *URLVoidSource) GetPriority() int    { return u.priority }
func (u *URLVoidSource) SetEnabled(enabled bool) { u.enabled = enabled }

func (u *URLVoidSource) CheckIP(ctx context.Context, ip string) (*ThreatIntelResult, error) {
	return nil, fmt.Errorf("URLVoid主要用于URL检查")
}

func (u *URLVoidSource) CheckDomain(ctx context.Context, domain string) (*ThreatIntelResult, error) {
	return nil, fmt.Errorf("URLVoid域名检查暂未实现")
}

func (u *URLVoidSource) CheckHash(ctx context.Context, hash string) (*ThreatIntelResult, error) {
	return nil, fmt.Errorf("URLVoid不支持哈希检查")
}

func (u *URLVoidSource) CheckURL(ctx context.Context, checkURL string) (*ThreatIntelResult, error) {
	if u.config.APIKey == "" {
		return nil, fmt.Errorf("URLVoid API key未配置")
	}

	// URL编码
	encodedURL := url.QueryEscape(checkURL)
	endpoint := fmt.Sprintf("%s/urlscan/scan/?key=%s&url=%s", u.config.URL, u.config.APIKey, encodedURL)
	
	resp, err := u.client.R().
		SetContext(ctx).
		Get(endpoint)

	if err != nil {
		return nil, fmt.Errorf("URLVoid API请求失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("URLVoid API错误: %d", resp.StatusCode())
	}

	// 简化的响应解析
	responseStr := string(resp.Body())
	
	result := &ThreatIntelResult{
		Source:    u.GetName(),
		IOC:       checkURL,
		IOCType:   "url",
		Metadata:  map[string]interface{}{"raw_response": responseStr},
	}

	// 简单的恶意检测逻辑
	if strings.Contains(responseStr, "malicious") || strings.Contains(responseStr, "phishing") {
		result.IsMalicious = true
		result.ThreatType = "malicious_url"
		result.Confidence = 0.8
		result.Score = 80
		result.Description = "URLVoid检测为恶意URL"
	}

	return result, nil
}

// LocalThreatIntelSource 本地威胁情报源
type LocalThreatIntelSource struct {
	config         config.ThreatIntelSource
	enabled        bool
	priority       int
	maliciousIPs   map[string]bool
	maliciousDomains map[string]bool
	maliciousHashes  map[string]bool
}

// NewLocalThreatIntelSource 创建本地威胁情报源
func NewLocalThreatIntelSource(config config.ThreatIntelSource) *LocalThreatIntelSource {
	source := &LocalThreatIntelSource{
		config:          config,
		enabled:         config.Enabled,
		priority:        config.Priority,
		maliciousIPs:    make(map[string]bool),
		maliciousDomains: make(map[string]bool),
		maliciousHashes:  make(map[string]bool),
	}

	// 初始化一些示例数据
	source.initializeTestData()

	return source
}

func (l *LocalThreatIntelSource) GetName() string     { return l.config.Name }
func (l *LocalThreatIntelSource) GetType() string     { return l.config.Type }
func (l *LocalThreatIntelSource) IsEnabled() bool     { return l.enabled }
func (l *LocalThreatIntelSource) GetPriority() int    { return l.priority }
func (l *LocalThreatIntelSource) SetEnabled(enabled bool) { l.enabled = enabled }

func (l *LocalThreatIntelSource) CheckIP(ctx context.Context, ip string) (*ThreatIntelResult, error) {
	result := &ThreatIntelResult{
		Source:  l.GetName(),
		IOC:     ip,
		IOCType: "ip",
	}

	if l.maliciousIPs[ip] {
		result.IsMalicious = true
		result.ThreatType = "known_malicious"
		result.Confidence = 1.0
		result.Score = 100
		result.Description = "本地威胁情报库中的已知恶意IP"
		result.Tags = []string{"malicious", "local"}
	}

	return result, nil
}

func (l *LocalThreatIntelSource) CheckDomain(ctx context.Context, domain string) (*ThreatIntelResult, error) {
	result := &ThreatIntelResult{
		Source:  l.GetName(),
		IOC:     domain,
		IOCType: "domain",
	}

	if l.maliciousDomains[domain] {
		result.IsMalicious = true
		result.ThreatType = "known_malicious"
		result.Confidence = 1.0
		result.Score = 100
		result.Description = "本地威胁情报库中的已知恶意域名"
		result.Tags = []string{"malicious", "local"}
	}

	return result, nil
}

func (l *LocalThreatIntelSource) CheckHash(ctx context.Context, hash string) (*ThreatIntelResult, error) {
	result := &ThreatIntelResult{
		Source:  l.GetName(),
		IOC:     hash,
		IOCType: "hash",
	}

	if l.maliciousHashes[hash] {
		result.IsMalicious = true
		result.ThreatType = "known_malware"
		result.Confidence = 1.0
		result.Score = 100
		result.Description = "本地威胁情报库中的已知恶意哈希"
		result.Tags = []string{"malware", "local"}
	}

	return result, nil
}

func (l *LocalThreatIntelSource) CheckURL(ctx context.Context, urlStr string) (*ThreatIntelResult, error) {
	// 简单的URL检查，检查域名部分
	if u, err := url.Parse(urlStr); err == nil {
		return l.CheckDomain(ctx, u.Host)
	}
	
	return &ThreatIntelResult{
		Source:  l.GetName(),
		IOC:     urlStr,
		IOCType: "url",
	}, nil
}

// initializeTestData 初始化测试数据
func (l *LocalThreatIntelSource) initializeTestData() {
	// 添加一些测试用的恶意IP
	testMaliciousIPs := []string{
		"192.0.2.1",
		"198.51.100.1",
		"203.0.113.1",
	}

	for _, ip := range testMaliciousIPs {
		l.maliciousIPs[ip] = true
	}

	// 添加一些测试用的恶意域名
	testMaliciousDomains := []string{
		"malicious-example.com",
		"phishing-site.net",
		"bad-domain.org",
	}

	for _, domain := range testMaliciousDomains {
		l.maliciousDomains[domain] = true
	}

	// 添加一些测试用的恶意哈希
	testMaliciousHashes := []string{
		"d41d8cd98f00b204e9800998ecf8427e",
		"5d41402abc4b2a76b9719d911017c592",
	}

	for _, hash := range testMaliciousHashes {
		l.maliciousHashes[hash] = true
	}
}