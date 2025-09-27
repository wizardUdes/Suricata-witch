package platform

import (
	"context"
	"time"
)

// SystemService 系统服务接口（移除Windows相关方法）
type SystemService interface {
	GetCPUUsage() float64
	GetMemoryUsage() float64
	GetDiskUsage() float64
	GetNetworkStats() (rx, tx float64)
	CheckProcessRunning(name string) bool
	RestartService(name string) error
	GetUptime() int64
	GetSystemInfo() *SystemInfo
}

// SystemInfo 系统信息
type SystemInfo struct {
	OS           string `json:"os"`
	Kernel       string `json:"kernel"`
	Architecture string `json:"architecture"`
	CPUCores     int    `json:"cpu_cores"`
	MemoryTotal  uint64 `json:"memory_total"`
	Hostname     string `json:"hostname"`
}

// ServiceManager 服务管理接口
type ServiceManager interface {
	Start(ctx context.Context, serviceName string) error
	Stop(ctx context.Context, serviceName string) error
	Restart(ctx context.Context, serviceName string) error
	Status(ctx context.Context, serviceName string) (ServiceStatus, error)
	IsRunning(ctx context.Context, serviceName string) bool
}

// ServiceStatus 服务状态
type ServiceStatus struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"`    // running, stopped, failed
	PID       int       `json:"pid"`
	StartTime time.Time `json:"start_time"`
	Memory    uint64    `json:"memory"`
	CPU       float64   `json:"cpu"`
}