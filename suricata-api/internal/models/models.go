package models

import (
	"time"

	"suricata-api/internal/platform"
)

// NodeInfo 节点信息
type NodeInfo struct {
	Name           string                  `json:"name"`
	IP             string                  `json:"ip"`
	Port           int                     `json:"port"`
	Status         int                     `json:"status"`
	Version        string                  `json:"version"`
	LastSeen       time.Time               `json:"last_seen"`
	ConfigPath     string                  `json:"config_path"`
	CreateTime     time.Time               `json:"create_time"`
	UpdateTime     time.Time               `json:"update_time"`
	SuricataStatus int                     `json:"suricata_status"`
	SystemInfo     *platform.SystemInfo    `json:"system_info,omitempty"`
}

// Alert 告警事件
type Alert struct {
	Timestamp    time.Time              `json:"timestamp"`
	SrcIP        string                 `json:"src_ip"`
	SrcPort      int                    `json:"src_port"`
	DestIP       string                 `json:"dest_ip"`
	DestPort     int                    `json:"dest_port"`
	Proto        string                 `json:"proto"`
	AppProto     string                 `json:"app_proto"`
	Sid          int                    `json:"sid"`
	Signature    string                 `json:"signature"`
	Category     string                 `json:"category"`
	Severity     int                    `json:"severity"`
	Action       string                 `json:"action"`
	FlowID       int64                  `json:"flow_id"`
	Payload      string                 `json:"payload"`
	PacketInfo   map[string]interface{} `json:"packet_info"`
	HTTPInfo     map[string]interface{} `json:"http_info,omitempty"`
	TLSInfo      map[string]interface{} `json:"tls_info,omitempty"`
	DNSInfo      map[string]interface{} `json:"dns_info,omitempty"`
	SMTPInfo     map[string]interface{} `json:"smtp_info,omitempty"`
	SMBInfo      map[string]interface{} `json:"smb_info,omitempty"`
	SSHInfo      map[string]interface{} `json:"ssh_info,omitempty"`
}

// Stats 统计信息
type Stats struct {
	Timestamp      time.Time `json:"timestamp"`
	CPUUsage       float64   `json:"cpu_usage"`
	MemoryUsage    float64   `json:"memory_usage"`
	DiskUsage      float64   `json:"disk_usage"`
	NetworkInRate  float64   `json:"network_in_rate"`
	NetworkOutRate float64   `json:"network_out_rate"`
	DropRate       float64   `json:"drop_rate"`
	AlertCount     int       `json:"alert_count"`
	PacketCount    int64     `json:"packet_count"`
	ByteCount      int64     `json:"byte_count"`
	SessionCount   int       `json:"session_count"`
	UptimeSeconds  int64     `json:"uptime_seconds"`
}

// Rule 规则信息
type Rule struct {
	Sid       int    `json:"sid"`
	Message   string `json:"msg"`
	Classtype string `json:"classtype"`
	Enabled   bool   `json:"enabled"`
	Revision  int    `json:"revision"`
	Category  string `json:"category"`
	File      string `json:"file"`
	Line      int    `json:"line"`
	Content   string `json:"content,omitempty"`
}

// Response 响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}