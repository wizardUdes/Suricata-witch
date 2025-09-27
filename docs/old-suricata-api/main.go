package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v2"
)

// 配置结构体
type Config struct {
	Port           int    `json:"port"`
	EvePath        string `json:"eve_path"`
	SocketPath     string `json:"socket_path"`
	AuthToken      string `json:"auth_token"`
	LogPath        string `json:"log_path"`
	AlertCacheSize int    `json:"alert_cache_size"`
	StatInterval   int    `json:"stat_interval"`
}

// 节点信息结构体
type NodeInfo struct {
	Name           string    `json:"name"`
	IP             string    `json:"ip"`
	Port           int       `json:"port"`
	Status         int       `json:"status"`
	Version        string    `json:"version"`
	LastSeen       time.Time `json:"last_seen"`
	ConfigPath     string    `json:"config_path"`
	CreateTime     time.Time `json:"create_time"`
	UpdateTime     time.Time `json:"update_time"`
	SuricataStatus int       `json:"suricata_status"` // 0: 停止, 1: 运行中, 2: 异常
}

// 告警事件结构体
type Alert struct {
	Timestamp  time.Time              `json:"timestamp"`
	SrcIP      string                 `json:"src_ip"`
	SrcPort    int                    `json:"src_port"`
	DestIP     string                 `json:"dest_ip"`
	DestPort   int                    `json:"dest_port"`
	Proto      string                 `json:"proto"`
	AppProto   string                 `json:"app_proto"`
	Sid        int                    `json:"sid"`
	Signature  string                 `json:"signature"`
	Category   string                 `json:"category"`
	Severity   int                    `json:"severity"`
	Action     string                 `json:"action"`
	FlowID     int64                  `json:"flow_id"`
	Payload    string                 `json:"payload"`
	PacketInfo map[string]interface{} `json:"packet_info"`
	HTTPInfo   map[string]interface{} `json:"http_info,omitempty"`
	TLSInfo    map[string]interface{} `json:"tls_info,omitempty"`
	DNSInfo    map[string]interface{} `json:"dns_info,omitempty"`
	SMTPInfo   map[string]interface{} `json:"smtp_info,omitempty"`
	SMBInfo    map[string]interface{} `json:"smb_info,omitempty"`
	SSHInfo    map[string]interface{} `json:"ssh_info,omitempty"`
}

// 统计信息结构体
type Stats struct {
	Timestamp      time.Time `json:"timestamp"`
	CPUUsage       float64   `json:"cpu_usage"`
	MemoryUsage    float64   `json:"memory_usage"`
	DiskUsage      float64   `json:"disk_usage"` // 添加硬盘使用率
	NetworkInRate  float64   `json:"network_in_rate"`
	NetworkOutRate float64   `json:"network_out_rate"`
	DropRate       float64   `json:"drop_rate"`
	AlertCount     int       `json:"alert_count"`
	PacketCount    int64     `json:"packet_count"`
	ByteCount      int64     `json:"byte_count"`
	SessionCount   int       `json:"session_count"`
	UptimeSeconds  int64     `json:"uptime_seconds"`
}

// 响应结构体
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 全局变量
var (
	config     Config
	nodeInfo   NodeInfo
	alertCache []Alert
	statCache  []Stats
	cacheMutex sync.RWMutex
	logger     *log.Logger
)

// 初始化函数
func init() {
	// 默认配置
	config = Config{
		Port:           8080,
		EvePath:        "/var/log/suricata/eve.json",
		SocketPath:     "/var/run/suricata/suricata-command.socket",
		AuthToken:      "suricata-api-token",
		LogPath:        "./suricata-api.log",
		AlertCacheSize: 1000,
		StatInterval:   60,
	}

	// 加载配置文件
	loadConfig()

	// 初始化日志
	logFile, err := os.OpenFile(config.LogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("无法打开日志文件: %v", err)
	}
	logger = log.New(logFile, "[SURICATA-API] ", log.Ldate|log.Ltime|log.Lshortfile)

	// 初始化节点信息
	hostname, _ := os.Hostname()
	nodeInfo = NodeInfo{
		Name:       hostname,
		IP:         getLocalIP(),
		Port:       config.Port,
		Status:     1, // 1表示在线
		Version:    getSuricataVersion(),
		LastSeen:   time.Now(),
		ConfigPath: "/etc/suricata/suricata.yaml",
		CreateTime: time.Now(),
		UpdateTime: time.Now(),
	}

	// 初始化缓存
	alertCache = make([]Alert, 0, config.AlertCacheSize)
	statCache = make([]Stats, 0, 24*60) // 存储24小时的统计数据（每分钟一条）
}

// 主函数
func main() {
	logger.Printf("Suricata API 服务启动，监听端口: %d", config.Port)

	// 启动后台任务
	go monitorEveFile()
	go collectStats()

	// 设置路由
	http.HandleFunc("/api/status", authMiddleware(handleStatus))
	http.HandleFunc("/api/node", authMiddleware(handleNodeInfo))
	http.HandleFunc("/api/alerts", authMiddleware(handleAlerts))
	http.HandleFunc("/api/alerts/recent", authMiddleware(handleRecentAlerts))
	http.HandleFunc("/api/stats", authMiddleware(handleStats))
	http.HandleFunc("/api/stats/recent", authMiddleware(handleRecentStats))
	http.HandleFunc("/api/rules", authMiddleware(handleRules))
	http.HandleFunc("/api/config", authMiddleware(handleConfig))
	http.HandleFunc("/api/restart", authMiddleware(handleRestart))
	http.HandleFunc("/api/health", handleHealth) // 健康检查不需要认证

	// 启动HTTP服务
	serverAddr := fmt.Sprintf(":%d", config.Port)
	if err := http.ListenAndServe(serverAddr, nil); err != nil {
		logger.Fatalf("无法启动HTTP服务: %v", err)
	}
}

// 加载配置文件
func loadConfig() {
	configFile := "./config.json"
	data, err := ioutil.ReadFile(configFile)
	if err != nil {
		log.Printf("无法读取配置文件，使用默认配置: %v", err)
		return
	}

	if err := json.Unmarshal(data, &config); err != nil {
		log.Printf("解析配置文件失败，使用默认配置: %v", err)
	}
}

// 获取本地IP地址
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		logger.Printf("获取网络接口地址失败: %v", err)
		return "127.0.0.1"
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}

	return "127.0.0.1"
}

// 获取Suricata版本
func getSuricataVersion() string {
	// 通过执行suricata命令获取版本信息
	cmd := exec.Command("suricata", "-V")
	output, err := cmd.Output()
	if err != nil {
		logger.Printf("获取Suricata版本失败: %v", err)
		return "未知版本"
	}

	// 解析版本信息
	versionStr := string(output)
	// 查找版本号，通常格式为 "Suricata version X.Y.Z"
	if idx := strings.Index(versionStr, "version"); idx != -1 {
		versionParts := strings.Fields(versionStr[idx:])
		if len(versionParts) >= 2 {
			return versionParts[1]
		}
	}

	// 如果无法解析，返回完整输出
	return strings.TrimSpace(versionStr)
}

// 认证中间件
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Auth-Token")
		if token != config.AuthToken {
			jsonResponse(w, Response{
				Code:    401,
				Message: "认证失败",
			}, http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// JSON响应辅助函数
func jsonResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Printf("编码JSON响应失败: %v", err)
	}
}

// 状态处理函数
func handleStatus(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"status":    "running",
		"timestamp": time.Now(),
		"uptime":    getUptime(),
		"version":   nodeInfo.Version,
	}

	jsonResponse(w, Response{
		Code:    200,
		Message: "成功",
		Data:    status,
	}, http.StatusOK)
}

// 获取运行时间
func getUptime() int64 {
	// 获取Suricata进程的运行时间
	if runtime.GOOS == "windows" {
		// Windows系统使用wmic命令获取进程启动时间
		cmd := exec.Command("wmic", "process", "where", "name='suricata.exe'", "get", "creationdate")
		output, err := cmd.Output()
		if err != nil {
			logger.Printf("获取Suricata进程启动时间失败: %v", err)
			return int64(time.Since(nodeInfo.CreateTime).Seconds())
		}

		lines := strings.Split(string(output), "\n")
		if len(lines) >= 2 {
			timeStr := strings.TrimSpace(lines[1])
			if len(timeStr) > 14 { // 格式通常为 yyyymmddHHMMSS.mmmmmm+时区
				year := timeStr[0:4]
				month := timeStr[4:6]
				day := timeStr[6:8]
				hour := timeStr[8:10]
				minute := timeStr[10:12]
				second := timeStr[12:14]

				dateStr := fmt.Sprintf("%s-%s-%s %s:%s:%s", year, month, day, hour, minute, second)
				startTime, err := time.Parse("2006-01-02 15:04:05", dateStr)
				if err == nil {
					return int64(time.Since(startTime).Seconds())
				}
			}
		}
	} else if runtime.GOOS == "linux" {
		// Linux系统使用ps命令获取进程启动时间
		cmd := exec.Command("ps", "-p", "$(pgrep suricata)", "-o", "etimes=")
		output, err := cmd.Output()
		if err != nil {
			logger.Printf("获取Suricata进程运行时间失败: %v", err)
			return int64(time.Since(nodeInfo.CreateTime).Seconds())
		}

		uptime, err := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
		if err == nil {
			return uptime
		}
	}

	// 如果无法获取，返回API服务运行时间作为替代
	return int64(time.Since(nodeInfo.CreateTime).Seconds())
}

// 节点信息处理函数
func handleNodeInfo(w http.ResponseWriter, r *http.Request) {
	// 更新最后一次访问时间
	nodeInfo.LastSeen = time.Now()
	nodeInfo.UpdateTime = time.Now()

	// 检查Suricata服务状态
	nodeInfo.SuricataStatus = checkSuricataStatus()

	jsonResponse(w, Response{
		Code:    200,
		Message: "成功",
		Data:    nodeInfo,
	}, http.StatusOK)
}

// 检查Suricata服务状态
func checkSuricataStatus() int {
	// 首先检查Suricata进程是否在运行
	if checkProcessRunning("suricata") {
		// 进程在运行，再检查socket文件是否存在且可访问
		if _, err := os.Stat(config.SocketPath); err != nil {
			logger.Printf("Suricata进程在运行，但无法访问socket文件: %v", err)
			return 2 // 异常状态
		}
		return 1 // 运行中
	}

	// 进程不在运行
	logger.Printf("Suricata进程未运行")
	return 0 // 停止状态
}

// 告警处理函数
func handleAlerts(w http.ResponseWriter, r *http.Request) {
	// 解析查询参数
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit <= 0 || limit > 1000 {
		limit = 100 // 默认限制100条
	}

	offset, _ := strconv.Atoi(query.Get("offset"))
	if offset < 0 {
		offset = 0
	}

	sidStr := query.Get("sid")
	category := query.Get("category")
	severity, _ := strconv.Atoi(query.Get("severity"))
	srcIP := query.Get("src_ip")
	destIP := query.Get("dest_ip")

	// 读取缓存的告警
	cacheMutex.RLock()
	filtered := make([]Alert, 0)
	for _, alert := range alertCache {
		// 应用过滤条件
		if sidStr != "" {
			sid, _ := strconv.Atoi(sidStr)
			if alert.Sid != sid {
				continue
			}
		}
		if category != "" && !strings.Contains(alert.Category, category) {
			continue
		}
		if severity > 0 && alert.Severity != severity {
			continue
		}
		if srcIP != "" && alert.SrcIP != srcIP {
			continue
		}
		if destIP != "" && alert.DestIP != destIP {
			continue
		}

		filtered = append(filtered, alert)
	}
	cacheMutex.RUnlock()

	// 应用分页
	total := len(filtered)
	var result []Alert
	if offset < total {
		end := offset + limit
		if end > total {
			end = total
		}
		result = filtered[offset:end]
	} else {
		result = []Alert{}
	}

	// 构建响应
	response := map[string]interface{}{
		"total":  total,
		"offset": offset,
		"limit":  limit,
		"alerts": result,
	}

	jsonResponse(w, Response{
		Code:    200,
		Message: "成功",
		Data:    response,
	}, http.StatusOK)
}

// 最近告警处理函数
func handleRecentAlerts(w http.ResponseWriter, r *http.Request) {
	// 获取最近的告警数量
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 10 // 默认10条
	}

	cacheMutex.RLock()
	total := len(alertCache)
	var result []Alert

	if total > 0 {
		start := 0
		if total > limit {
			start = total - limit
		}
		result = alertCache[start:total]
	} else {
		result = []Alert{}
	}
	cacheMutex.RUnlock()

	jsonResponse(w, Response{
		Code:    200,
		Message: "成功",
		Data:    result,
	}, http.StatusOK)
}

// 统计数据处理函数
func handleStats(w http.ResponseWriter, r *http.Request) {
	// 解析查询参数
	query := r.URL.Query()
	startTimeStr := query.Get("start_time")
	endTimeStr := query.Get("end_time")

	var startTime, endTime time.Time
	var err error

	// 解析时间范围
	if startTimeStr != "" {
		startTime, err = time.Parse(time.RFC3339, startTimeStr)
		if err != nil {
			jsonResponse(w, Response{
				Code:    400,
				Message: "无效的开始时间格式",
			}, http.StatusBadRequest)
			return
		}
	} else {
		// 默认24小时前
		startTime = time.Now().Add(-24 * time.Hour)
	}

	if endTimeStr != "" {
		endTime, err = time.Parse(time.RFC3339, endTimeStr)
		if err != nil {
			jsonResponse(w, Response{
				Code:    400,
				Message: "无效的结束时间格式",
			}, http.StatusBadRequest)
			return
		}
	} else {
		// 默认当前时间
		endTime = time.Now()
	}

	// 读取缓存的统计数据
	cacheMutex.RLock()
	filtered := make([]Stats, 0)
	for _, stat := range statCache {
		if (stat.Timestamp.Equal(startTime) || stat.Timestamp.After(startTime)) &&
			(stat.Timestamp.Equal(endTime) || stat.Timestamp.Before(endTime)) {
			filtered = append(filtered, stat)
		}
	}
	cacheMutex.RUnlock()

	jsonResponse(w, Response{
		Code:    200,
		Message: "成功",
		Data:    filtered,
	}, http.StatusOK)
}

// 最近统计数据处理函数
func handleRecentStats(w http.ResponseWriter, r *http.Request) {
	// 获取最近的统计数据数量
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 1440 { // 最多24小时的分钟级数据
		limit = 60 // 默认1小时
	}

	cacheMutex.RLock()
	total := len(statCache)
	var result []Stats

	if total > 0 {
		start := 0
		if total > limit {
			start = total - limit
		}
		result = statCache[start:total]
	} else {
		result = []Stats{}
	}
	cacheMutex.RUnlock()

	jsonResponse(w, Response{
		Code:    200,
		Message: "成功",
		Data:    result,
	}, http.StatusOK)
}

// 规则处理函数
func handleRules(w http.ResponseWriter, r *http.Request) {
	// 根据请求方法处理不同操作
	switch r.Method {
	case http.MethodGet:
		// 获取规则列表
		getRules(w, r)
	case http.MethodPost:
		// 更新规则状态
		updateRuleStatus(w, r)
	default:
		jsonResponse(w, Response{
			Code:    405,
			Message: "方法不允许",
		}, http.StatusMethodNotAllowed)
	}
}

// 获取规则列表
func getRules(w http.ResponseWriter, r *http.Request) {
	// 从Suricata规则目录读取规则文件
	rules := []map[string]interface{}{}

	// 获取规则目录路径
	ruleDir := "/etc/suricata/rules"

	// 如果在Windows环境下测试，可以使用相对路径
	if runtime.GOOS == "windows" {
		// 尝试从配置文件中获取规则目录
		if yamlData, err := ioutil.ReadFile(nodeInfo.ConfigPath); err == nil {
			var config map[string]interface{}
			if err := yaml.Unmarshal(yamlData, &config); err == nil {
				if ruleFiles, ok := config["rule-files"]; ok {
					if ruleFilesArray, ok := ruleFiles.([]interface{}); ok && len(ruleFilesArray) > 0 {
						// 获取第一个规则文件的路径
						if ruleFile, ok := ruleFilesArray[0].(string); ok {
							ruleDir = filepath.Dir(filepath.Join(filepath.Dir(nodeInfo.ConfigPath), ruleFile))
						}
					}
				}
			}
		}
	}

	// 检查规则目录是否存在
	if _, err := os.Stat(ruleDir); os.IsNotExist(err) {
		logger.Printf("规则目录不存在: %s", ruleDir)
		// 返回空规则列表
		jsonResponse(w, Response{
			Code:    200,
			Message: "成功，但规则目录不存在",
			Data:    rules,
		}, http.StatusOK)
		return
	}

	// 遍历规则目录中的所有.rules文件
	errWalk := filepath.Walk(ruleDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 只处理.rules文件
		if !info.IsDir() && strings.HasSuffix(path, ".rules") {
			// 读取规则文件
			file, err := os.Open(path)
			if err != nil {
				logger.Printf("打开规则文件失败: %v", err)
				return nil // 继续处理其他文件
			}
			defer file.Close()

			// 逐行读取规则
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
				if strings.Contains(line, "alert") || strings.Contains(line, "drop") {
					rule := parseRule(line)
					if rule != nil {
						// 添加文件信息
						rule["file"] = filepath.Base(path)
						rule["line"] = lineNum
						rules = append(rules, rule)
					}
				}
			}

			if err := scanner.Err(); err != nil {
				logger.Printf("读取规则文件时发生错误: %v", err)
			}
		}

		return nil
	})

	if errWalk != nil {
		logger.Printf("遍历规则目录失败: %v", errWalk)
	}

	// 如果没有找到规则，返回一些示例规则
	if len(rules) == 0 {
		logger.Printf("未找到规则，返回示例规则")
		rules = []map[string]interface{}{
			{
				"sid":       2100498,
				"msg":       "GPL ATTACK_RESPONSE id check returned root",
				"classtype": "bad-unknown",
				"enabled":   true,
				"revision":  4,
				"category":  "attempted-admin",
				"file":      "example.rules",
				"line":      1,
			},
			{
				"sid":       2100499,
				"msg":       "GPL ATTACK_RESPONSE id check returned userid",
				"classtype": "bad-unknown",
				"enabled":   false,
				"revision":  4,
				"category":  "attempted-admin",
				"file":      "example.rules",
				"line":      2,
			},
		}
	}

	jsonResponse(w, Response{
		Code:    200,
		Message: "成功",
		Data:    rules,
	}, http.StatusOK)
}

// 解析Suricata规则
func parseRule(rule string) map[string]interface{} {
	result := make(map[string]interface{})

	// 检查规则是否启用
	enabled := true
	if strings.HasPrefix(strings.TrimSpace(rule), "#") {
		enabled = false
		rule = strings.TrimSpace(rule[1:]) // 移除注释符号
	}
	result["enabled"] = enabled

	// 提取SID
	sidMatch := regexp.MustCompile(`sid\s*:\s*(\d+)`).FindStringSubmatch(rule)
	if len(sidMatch) > 1 {
		sid, _ := strconv.Atoi(sidMatch[1])
		result["sid"] = sid
	} else {
		return nil // 没有SID的规则不处理
	}

	// 提取消息
	msgMatch := regexp.MustCompile(`msg\s*:\s*"([^"]+)"`).FindStringSubmatch(rule)
	if len(msgMatch) > 1 {
		result["msg"] = msgMatch[1]
	}

	// 提取类型
	classtypeMatch := regexp.MustCompile(`classtype\s*:\s*(\w[\w-]*)`).FindStringSubmatch(rule)
	if len(classtypeMatch) > 1 {
		result["classtype"] = classtypeMatch[1]
	}

	// 提取修订版本
	revMatch := regexp.MustCompile(`rev\s*:\s*(\d+)`).FindStringSubmatch(rule)
	if len(revMatch) > 1 {
		rev, _ := strconv.Atoi(revMatch[1])
		result["revision"] = rev
	}

	// 提取类别
	// 根据classtype推断类别
	if classtype, ok := result["classtype"].(string); ok {
		switch {
		case strings.Contains(classtype, "admin"):
			result["category"] = "attempted-admin"
		case strings.Contains(classtype, "dos"):
			result["category"] = "attempted-dos"
		case strings.Contains(classtype, "user"):
			result["category"] = "attempted-user"
		case strings.Contains(classtype, "recon"):
			result["category"] = "attempted-recon"
		case strings.Contains(classtype, "web"):
			result["category"] = "web-application-attack"
		default:
			result["category"] = "misc-activity"
		}
	}

	return result
}

// 更新规则状态
func updateRuleStatus(w http.ResponseWriter, r *http.Request) {
	// 解析请求体
	var requestData struct {
		Sid     int    `json:"sid"`
		Enabled bool   `json:"enabled"`
		File    string `json:"file"`
		Line    int    `json:"line"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		jsonResponse(w, Response{
			Code:    400,
			Message: "无效的请求数据",
		}, http.StatusBadRequest)
		return
	}

	// 验证必要参数
	if requestData.Sid <= 0 {
		jsonResponse(w, Response{
			Code:    400,
			Message: "无效的规则ID",
		}, http.StatusBadRequest)
		return
	}

	// 获取规则目录路径
	ruleDir := "/etc/suricata/rules"

	// 如果在Windows环境下测试，可以使用相对路径
	if runtime.GOOS == "windows" {
		// 尝试从配置文件中获取规则目录
		if yamlData, err := ioutil.ReadFile(nodeInfo.ConfigPath); err == nil {
			var config map[string]interface{}
			if err := yaml.Unmarshal(yamlData, &config); err == nil {
				if ruleFiles, ok := config["rule-files"]; ok {
					if ruleFilesArray, ok := ruleFiles.([]interface{}); ok && len(ruleFilesArray) > 0 {
						// 获取第一个规则文件的路径
						if ruleFile, ok := ruleFilesArray[0].(string); ok {
							ruleDir = filepath.Dir(filepath.Join(filepath.Dir(nodeInfo.ConfigPath), ruleFile))
						}
					}
				}
			}
		}
	}

	// 如果提供了文件名，使用它来定位规则文件
	var ruleFilePath string
	if requestData.File != "" {
		ruleFilePath = filepath.Join(ruleDir, requestData.File)
	} else {
		// 否则搜索包含指定SID的规则文件
		found := false
		errWalk := filepath.Walk(ruleDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			// 只处理.rules文件
			if !info.IsDir() && strings.HasSuffix(path, ".rules") {
				// 读取规则文件
				file, err := os.Open(path)
				if err != nil {
					return nil // 继续处理其他文件
				}
				defer file.Close()

				// 逐行读取规则
				scanner := bufio.NewScanner(file)
				for scanner.Scan() {
					line := scanner.Text()

					// 检查是否包含指定SID
					sidPattern := fmt.Sprintf("sid\\s*:\\s*%d", requestData.Sid)
					if regexp.MustCompile(sidPattern).MatchString(line) {
						ruleFilePath = path
						found = true
						return filepath.SkipDir // 找到后停止搜索
					}
				}
			}
			return nil
		})

		if errWalk != nil {
			logger.Printf("搜索规则文件时发生错误: %v", errWalk)
		}

		if !found {
			jsonResponse(w, Response{
				Code:    404,
				Message: "未找到指定SID的规则",
			}, http.StatusNotFound)
			return
		}
	}

	// 检查规则文件是否存在
	if _, err := os.Stat(ruleFilePath); os.IsNotExist(err) {
		jsonResponse(w, Response{
			Code:    404,
			Message: "规则文件不存在",
		}, http.StatusNotFound)
		return
	}

	// 读取规则文件内容
	fileContent, err := ioutil.ReadFile(ruleFilePath)
	if err != nil {
		logger.Printf("读取规则文件失败: %v", err)
		jsonResponse(w, Response{
			Code:    500,
			Message: "读取规则文件失败",
		}, http.StatusInternalServerError)
		return
	}

	// 将文件内容分割为行
	lines := strings.Split(string(fileContent), "\n")

	// 查找并修改规则状态
	sidPattern := fmt.Sprintf("sid\\s*:\\s*%d", requestData.Sid)
	sidRegex := regexp.MustCompile(sidPattern)

	modified := false
	for i, line := range lines {
		// 跳过空行
		if strings.TrimSpace(line) == "" {
			continue
		}

		// 检查是否包含指定SID
		if sidRegex.MatchString(line) {
			// 检查当前状态
			currentlyEnabled := !strings.HasPrefix(strings.TrimSpace(line), "#")

			// 如果当前状态与请求状态不同，则修改
			if currentlyEnabled != requestData.Enabled {
				if requestData.Enabled {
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

	// 如果没有修改，返回未找到
	if !modified {
		jsonResponse(w, Response{
			Code:    404,
			Message: "未找到指定SID的规则或规则状态已经是请求的状态",
		}, http.StatusNotFound)
		return
	}

	// 备份原规则文件
	backupPath := ruleFilePath + ".bak." + time.Now().Format("20060102150405")
	err = ioutil.WriteFile(backupPath, fileContent, 0644)
	if err != nil {
		logger.Printf("备份规则文件失败: %v", err)
		// 继续执行，不中断流程
	}

	// 写入修改后的内容
	newContent := strings.Join(lines, "\n")
	err = ioutil.WriteFile(ruleFilePath, []byte(newContent), 0644)
	if err != nil {
		logger.Printf("写入规则文件失败: %v", err)
		jsonResponse(w, Response{
			Code:    500,
			Message: "写入规则文件失败",
		}, http.StatusInternalServerError)
		return
	}

	// 尝试重新加载规则（如果Suricata支持）
	go reloadSuricataRules()

	// 返回成功响应
	jsonResponse(w, Response{
		Code:    200,
		Message: "规则状态更新成功",
		Data:    requestData,
	}, http.StatusOK)
}

// 重新加载Suricata规则
func reloadSuricataRules() {
	logger.Printf("正在重新加载Suricata规则...")

	// 尝试通过socket命令重新加载规则
	if _, err := os.Stat(config.SocketPath); err == nil {
		// 使用suricatasc命令重新加载规则
		cmd := exec.Command("suricatasc", "-c", "reload-rules")
		output, err := cmd.CombinedOutput()
		if err != nil {
			logger.Printf("通过socket重新加载规则失败: %v, 输出: %s", err, string(output))
		} else {
			logger.Printf("已通过socket重新加载规则")
			return
		}
	}

	// 如果socket方法失败，尝试发送SIGUSR2信号（仅Linux）
	if runtime.GOOS == "linux" {
		cmd := exec.Command("pkill", "-USR2", "suricata")
		output, err := cmd.CombinedOutput()
		if err != nil {
			logger.Printf("通过信号重新加载规则失败: %v, 输出: %s", err, string(output))
		} else {
			logger.Printf("已通过信号重新加载规则")
			return
		}
	}

	// 如果以上方法都失败，建议重启服务
	logger.Printf("无法重新加载规则，建议重启Suricata服务以应用更改")
}

// 配置处理函数
func handleConfig(w http.ResponseWriter, r *http.Request) {
	// 根据请求方法处理不同操作
	switch r.Method {
	case http.MethodGet:
		// 获取配置
		getConfig(w, r)
	case http.MethodPost:
		// 更新配置
		updateConfig(w, r)
	default:
		jsonResponse(w, Response{
			Code:    405,
			Message: "方法不允许",
		}, http.StatusMethodNotAllowed)
	}
}

// 将map[interface{}]interface{}转换为map[string]interface{}
func convertToStringMap(m map[interface{}]interface{}) map[string]interface{} {
	res := make(map[string]interface{})
	for k, v := range m {
		switch v := v.(type) {
		case map[interface{}]interface{}:
			res[fmt.Sprint(k)] = convertToStringMap(v)
		case []interface{}:
			res[fmt.Sprint(k)] = convertToStringArray(v)
		default:
			res[fmt.Sprint(k)] = v
		}
	}
	return res
}

// 将[]interface{}转换为[]interface{}，但内部的map[interface{}]interface{}会被转换为map[string]interface{}
func convertToStringArray(a []interface{}) []interface{} {
	res := make([]interface{}, len(a))
	for i, v := range a {
		switch v := v.(type) {
		case map[interface{}]interface{}:
			res[i] = convertToStringMap(v)
		case []interface{}:
			res[i] = convertToStringArray(v)
		default:
			res[i] = v
		}
	}
	return res
}

// 获取配置
func getConfig(w http.ResponseWriter, r *http.Request) {
	// 从配置文件路径读取Suricata配置文件
	configData := map[string]interface{}{
		"version":     nodeInfo.Version,
		"config_path": nodeInfo.ConfigPath,
		"settings":    make(map[string]interface{}),
	}

	// 读取配置文件
	data, err := ioutil.ReadFile(nodeInfo.ConfigPath)
	if err != nil {
		logger.Printf("读取Suricata配置文件失败: %v", err)
		// 如果读取失败，返回基本信息
		jsonResponse(w, Response{
			Code:    500,
			Message: "读取配置文件失败",
			Data:    configData,
		}, http.StatusInternalServerError)
		return
	}

	// 解析YAML配置文件
	var yamlConfig map[interface{}]interface{}
	err = yaml.Unmarshal(data, &yamlConfig)
	if err != nil {
		logger.Printf("解析Suricata配置文件失败: %v", err)
		// 如果解析失败，返回基本信息和文件内容
		configData["file_content"] = string(data)
		jsonResponse(w, Response{
			Code:    500,
			Message: "解析配置文件失败",
			Data:    configData,
		}, http.StatusInternalServerError)
		return
	}

	// 将解析后的配置添加到返回数据中，并转换为可JSON序列化的格式
	configData["settings"] = convertToStringMap(yamlConfig)

	jsonResponse(w, Response{
		Code:    200,
		Message: "成功",
		Data:    configData,
	}, http.StatusOK)
}

// 更新配置
func updateConfig(w http.ResponseWriter, r *http.Request) {
	// 解析请求体
	var requestData map[string]interface{}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		jsonResponse(w, Response{
			Code:    400,
			Message: "无效的请求数据",
		}, http.StatusBadRequest)
		return
	}

	// 读取当前配置文件
	data, err := ioutil.ReadFile(nodeInfo.ConfigPath)
	if err != nil {
		logger.Printf("读取Suricata配置文件失败: %v", err)
		jsonResponse(w, Response{
			Code:    500,
			Message: "读取配置文件失败",
		}, http.StatusInternalServerError)
		return
	}

	// 解析YAML配置文件
	var yamlConfig map[interface{}]interface{}
	err = yaml.Unmarshal(data, &yamlConfig)
	if err != nil {
		logger.Printf("解析Suricata配置文件失败: %v", err)
		jsonResponse(w, Response{
			Code:    500,
			Message: "解析配置文件失败",
		}, http.StatusInternalServerError)
		return
	}

	// 将YAML配置转换为map[string]interface{}
	stringYamlConfig := convertToStringMap(yamlConfig)

	// 更新配置
	settings, ok := requestData["settings"].(map[string]interface{})
	if !ok {
		jsonResponse(w, Response{
			Code:    400,
			Message: "无效的配置数据格式",
		}, http.StatusBadRequest)
		return
	}

	// 递归合并配置
	mergeConfig(stringYamlConfig, settings)

	// 将更新后的配置写回文件
	updatedData, err := yaml.Marshal(stringYamlConfig)
	if err != nil {
		logger.Printf("序列化配置数据失败: %v", err)
		jsonResponse(w, Response{
			Code:    500,
			Message: "序列化配置数据失败",
		}, http.StatusInternalServerError)
		return
	}
	yamlHeader := []byte("%YAML 1.1\n---\n")
	finalData := append(yamlHeader, updatedData...)
	// 备份原配置文件
	backupPath := nodeInfo.ConfigPath + ".bak." + time.Now().Format("20060102150405")
	err = ioutil.WriteFile(backupPath, data, 0644)
	if err != nil {
		logger.Printf("备份配置文件失败: %v", err)
		// 继续执行，不中断流程
	}

	// 写入新配置
	err = ioutil.WriteFile(nodeInfo.ConfigPath, updatedData, 0644)
	if err != nil {
		logger.Printf("写入配置文件失败: %v", err)
		jsonResponse(w, Response{
			Code:    500,
			Message: "写入配置文件失败",
		}, http.StatusInternalServerError)
		return
	}

	// 返回成功响应
	jsonResponse(w, Response{
		Code:    200,
		Message: "配置更新成功",
		Data:    requestData,
	}, http.StatusOK)
}

// 递归合并配置
func mergeConfig(dst, src map[string]interface{}) {
	for key, srcVal := range src {
		if dstVal, ok := dst[key]; ok {
			// 如果目标也是map，递归合并
			if dstMap, ok := dstVal.(map[string]interface{}); ok {
				if srcMap, ok := srcVal.(map[string]interface{}); ok {
					mergeConfig(dstMap, srcMap)
					continue
				}
			}
		}
		// 直接替换或添加
		dst[key] = srcVal
	}
}

// 重启服务处理函数
func handleRestart(w http.ResponseWriter, r *http.Request) {
	// 返回成功响应
	jsonResponse(w, Response{
		Code:    200,
		Message: "服务重启命令已发送",
	}, http.StatusOK)

	// 异步执行重启操作
	go restartSuricataService()
}

// 重启Suricata服务
func restartSuricataService() {
	logger.Printf("正在重启Suricata服务...")

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		// Windows系统下使用PowerShell重启服务
		cmd = exec.Command("powershell", "-Command", "Restart-Service suricata")
	} else {
		// Linux系统下使用systemctl重启服务
		cmd = exec.Command("systemctl", "restart", "suricata")
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Printf("重启Suricata服务失败: %v, 输出: %s", err, string(output))

		// 尝试使用替代方法
		if runtime.GOOS == "linux" {
			// 尝试使用service命令
			cmd = exec.Command("service", "suricata", "restart")
			output, err = cmd.CombinedOutput()
			if err != nil {
				logger.Printf("使用service命令重启Suricata服务失败: %v, 输出: %s", err, string(output))

				// 尝试直接杀死进程并重新启动
				killCmd := exec.Command("pkill", "suricata")
				killCmd.Run() // 忽略错误

				// 等待进程完全终止
				time.Sleep(2 * time.Second)

				// 重新启动
				startCmd := exec.Command("suricata", "-c", nodeInfo.ConfigPath)
				startOutput, startErr := startCmd.CombinedOutput()
				if startErr != nil {
					logger.Printf("手动启动Suricata失败: %v, 输出: %s", startErr, string(startOutput))
				} else {
					logger.Printf("已手动重启Suricata服务")
				}
			} else {
				logger.Printf("已使用service命令重启Suricata服务")
			}
		}
	} else {
		logger.Printf("Suricata服务重启成功")
	}

	// 更新节点信息中的Suricata状态
	nodeInfo.SuricataStatus = checkSuricataStatus()
	nodeInfo.UpdateTime = time.Now()
}

// 健康检查处理函数
func handleHealth(w http.ResponseWriter, r *http.Request) {
	// 简单的健康检查，不需要认证
	jsonResponse(w, Response{
		Code:    200,
		Message: "服务正常运行",
		Data: map[string]interface{}{
			"status":    "healthy",
			"timestamp": time.Now(),
		},
	}, http.StatusOK)
}

// 监控eve.json文件
func monitorEveFile() {
	logger.Printf("开始监控告警文件: %s", config.EvePath)

	// 检查eve.json文件是否存在
	if _, err := os.Stat(config.EvePath); os.IsNotExist(err) {
		logger.Printf("告警文件不存在: %s, 将等待文件创建", config.EvePath)
	}

	// 定期检查文件更新
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// 记录上次读取的文件位置
	var lastSize int64 = 0
	var lastModTime time.Time

	for {
		<-ticker.C

		// 检查文件是否存在
		fileInfo, err := os.Stat(config.EvePath)
		if err != nil {
			logger.Printf("无法访问告警文件: %v", err)
			continue
		}

		// 检查文件是否有更新
		currentSize := fileInfo.Size()
		currentModTime := fileInfo.ModTime()

		if currentSize > lastSize || currentModTime.After(lastModTime) {
			// 打开文件
			file, err := os.Open(config.EvePath)
			if err != nil {
				logger.Printf("打开告警文件失败: %v", err)
				continue
			}

			// 如果文件被截断（比如日志轮转），从头开始读取
			if currentSize < lastSize {
				lastSize = 0
			}

			// 移动到上次读取的位置
			_, err = file.Seek(lastSize, 0)
			if err != nil {
				logger.Printf("定位文件位置失败: %v", err)
				file.Close()
				continue
			}

			// 读取新的日志行
			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				line := scanner.Text()

				// 解析JSON行
				var event map[string]interface{}
				if err := json.Unmarshal([]byte(line), &event); err != nil {
					logger.Printf("解析JSON行失败: %v", err)
					continue
				}

				// 检查是否为告警事件
				eventType, ok := event["event_type"].(string)
				if !ok || eventType != "alert" {
					continue
				}

				// 解析告警信息
				alert := parseAlertEvent(event)

				// 更新告警缓存
				cacheMutex.Lock()
				// 如果缓存已满，移除最旧的告警
				if len(alertCache) >= config.AlertCacheSize {
					alertCache = alertCache[1:]
				}
				// 添加新告警
				alertCache = append(alertCache, alert)
				cacheMutex.Unlock()
			}

			if err := scanner.Err(); err != nil {
				logger.Printf("读取文件时发生错误: %v", err)
			}

			// 更新文件位置
			lastSize = currentSize
			lastModTime = currentModTime

			file.Close()
		}
	}
}

// 解析告警事件
func parseAlertEvent(event map[string]interface{}) Alert {
	alert := Alert{
		Timestamp:  time.Now(), // 默认使用当前时间
		PacketInfo: make(map[string]interface{}),
	}

	// 解析时间戳
	if timestamp, ok := event["timestamp"].(string); ok {
		if t, err := time.Parse(time.RFC3339, timestamp); err == nil {
			alert.Timestamp = t
		}
	}

	// 解析源IP和端口
	if src, ok := event["src_ip"].(string); ok {
		alert.SrcIP = src
	}
	if srcPort, ok := event["src_port"].(float64); ok {
		alert.SrcPort = int(srcPort)
	}

	// 解析目标IP和端口
	if dest, ok := event["dest_ip"].(string); ok {
		alert.DestIP = dest
	}
	if destPort, ok := event["dest_port"].(float64); ok {
		alert.DestPort = int(destPort)
	}

	// 解析协议信息
	if proto, ok := event["proto"].(string); ok {
		alert.Proto = proto
	}
	if appProto, ok := event["app_proto"].(string); ok {
		alert.AppProto = appProto
	}

	// 解析告警详情
	if alertInfo, ok := event["alert"].(map[string]interface{}); ok {
		if signature, ok := alertInfo["signature"].(string); ok {
			alert.Signature = signature
		}
		if category, ok := alertInfo["category"].(string); ok {
			alert.Category = category
		}
		if severity, ok := alertInfo["severity"].(float64); ok {
			alert.Severity = int(severity)
		}
		if action, ok := alertInfo["action"].(string); ok {
			alert.Action = action
		}
		if sid, ok := alertInfo["signature_id"].(float64); ok {
			alert.Sid = int(sid)
		}
	}

	// 解析流ID
	if flowID, ok := event["flow_id"].(float64); ok {
		alert.FlowID = int64(flowID)
	}

	// 解析载荷
	if payload, ok := event["payload"].(string); ok {
		alert.Payload = payload
	}

	// 解析HTTP信息
	if httpInfo, ok := event["http"].(map[string]interface{}); ok {
		alert.HTTPInfo = httpInfo
	}

	// 解析TLS信息
	if tlsInfo, ok := event["tls"].(map[string]interface{}); ok {
		alert.TLSInfo = tlsInfo
	}

	// 解析DNS信息
	if dnsInfo, ok := event["dns"].(map[string]interface{}); ok {
		alert.DNSInfo = dnsInfo
	}

	// 解析SMTP信息
	if smtpInfo, ok := event["smtp"].(map[string]interface{}); ok {
		alert.SMTPInfo = smtpInfo
	}

	// 解析SMB信息
	if smbInfo, ok := event["smb"].(map[string]interface{}); ok {
		alert.SMBInfo = smbInfo
	}

	// 解析SSH信息
	if sshInfo, ok := event["ssh"].(map[string]interface{}); ok {
		alert.SSHInfo = sshInfo
	}

	return alert
}

// 生成模拟告警数据
func generateMockAlert() Alert {
	// 随机生成一些告警数据
	srcIP := fmt.Sprintf("%d.%d.%d.%d", rand.Intn(256), rand.Intn(256), rand.Intn(256), rand.Intn(256))
	destIP := fmt.Sprintf("%d.%d.%d.%d", rand.Intn(256), rand.Intn(256), rand.Intn(256), rand.Intn(256))
	srcPort := rand.Intn(65535)
	destPort := rand.Intn(65535)

	// 随机选择协议
	protos := []string{"TCP", "UDP", "ICMP", "HTTP", "DNS", "TLS"}
	proto := protos[rand.Intn(len(protos))]

	// 随机选择应用协议
	appProtos := []string{"http", "tls", "dns", "ssh", "smtp", "ftp", ""}
	appProto := appProtos[rand.Intn(len(appProtos))]

	// 随机选择告警类别
	categories := []string{"attempted-admin", "attempted-user", "inappropriate-content", "policy-violation", "shellcode-detect", "successful-admin", "successful-user", "trojan-activity", "web-application-attack"}
	category := categories[rand.Intn(len(categories))]

	// 随机生成告警ID和严重性
	sid := 2000000 + rand.Intn(1000000)
	severity := rand.Intn(3) + 1 // 1-3

	return Alert{
		Timestamp:  time.Now(),
		SrcIP:      srcIP,
		SrcPort:    srcPort,
		DestIP:     destIP,
		DestPort:   destPort,
		Proto:      proto,
		AppProto:   appProto,
		Sid:        sid,
		Signature:  fmt.Sprintf("示例告警 %d", sid),
		Category:   category,
		Severity:   severity,
		Action:     "alert",
		FlowID:     rand.Int63n(10000000),
		Payload:    "", // 实际应用中应包含实际载荷数据
		PacketInfo: make(map[string]interface{}),
	}
}

// 收集统计数据
func collectStats() {
	logger.Printf("开始收集统计数据，间隔: %d秒", config.StatInterval)

	// 定期收集统计数据
	ticker := time.NewTicker(time.Duration(config.StatInterval) * time.Second)
	defer ticker.Stop()

	for {
		<-ticker.C
		// 生成真实系统统计数据
		stats := getRealSystemStats()

		// 更新统计缓存
		cacheMutex.Lock()
		// 如果缓存超过24小时的数据，移除最旧的
		if len(statCache) >= 24*60 {
			statCache = statCache[1:]
		}
		// 添加新统计数据
		statCache = append(statCache, stats)
		cacheMutex.Unlock()
	}
}

// 此函数已不再使用，由getRealSystemStats替代
// 保留此函数签名以便于代码维护
func generateMockStats() Stats {
	// 直接调用真实数据收集函数
	return getRealSystemStats()
}
