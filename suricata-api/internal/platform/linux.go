package platform

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"suricata-api/internal/logger"
)

// LinuxSystemService Linux系统服务实现
type LinuxSystemService struct {
	appLogger *logger.Logger
}

// NewLinuxSystemService 创建Linux系统服务
func NewLinuxSystemService() *LinuxSystemService {
	return &LinuxSystemService{
		appLogger: logger.GetGlobalLogger(),
	}
}

// GetCPUUsage 获取CPU使用率
func (s *LinuxSystemService) GetCPUUsage() float64 {
	file, err := os.Open("/proc/stat")
	if err != nil {
		s.appLogger.Error("打开 /proc/stat 失败: %v", err)
		return 0.0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := scanner.Text()

	fields := strings.Fields(line)
	if len(fields) < 5 {
		s.appLogger.Warn("CPU统计信息格式无效")
		return 0.0
	}

	user, _ := strconv.ParseFloat(fields[1], 64)
	nice, _ := strconv.ParseFloat(fields[2], 64)
	system, _ := strconv.ParseFloat(fields[3], 64)
	idle, _ := strconv.ParseFloat(fields[4], 64)

	total := user + nice + system + idle
	if total == 0 {
		return 0.0
	}

	return 100.0 * (user + nice + system) / total
}

// GetMemoryUsage 获取内存使用率
func (s *LinuxSystemService) GetMemoryUsage() float64 {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		s.appLogger.Error("打开 /proc/meminfo 失败: %v", err)
		return 0.0
	}
	defer file.Close()

	var total, free, buffers, cached float64
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			total, _ = strconv.ParseFloat(fields[1], 64)
		} else if strings.HasPrefix(line, "MemFree:") {
			fields := strings.Fields(line)
			free, _ = strconv.ParseFloat(fields[1], 64)
		} else if strings.HasPrefix(line, "Buffers:") {
			fields := strings.Fields(line)
			buffers, _ = strconv.ParseFloat(fields[1], 64)
		} else if strings.HasPrefix(line, "Cached:") {
			fields := strings.Fields(line)
			cached, _ = strconv.ParseFloat(fields[1], 64)
		}
	}

	if total > 0 {
		return 100.0 * (1.0 - (free+buffers+cached)/total)
	}

	s.appLogger.Warn("内存统计信息无效")
	return 0.0
}

// GetDiskUsage 获取磁盘使用率
func (s *LinuxSystemService) GetDiskUsage() float64 {
	cmd := exec.Command("df", "-h", "/")
	output, err := cmd.Output()
	if err != nil {
		s.appLogger.Error("执行 df 命令失败: %v", err)
		return 0.0
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) >= 2 {
		fields := strings.Fields(lines[1])
		if len(fields) >= 5 {
			usageStr := strings.TrimSuffix(fields[4], "%")
			if usage, err := strconv.ParseFloat(usageStr, 64); err == nil {
				return usage
			}
		}
	}

	s.appLogger.Warn("磁盘使用率信息解析失败")
	return 0.0
}

// GetNetworkStats 获取网络统计（简化版，详细版在monitor包中）
func (s *LinuxSystemService) GetNetworkStats() (rx, tx float64) {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return 0.0, 0.0
	}
	defer file.Close()

	var totalRx, totalTx float64
	scanner := bufio.NewScanner(file)
	// 跳过前两行
	scanner.Scan()
	scanner.Scan()

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) >= 10 && !strings.Contains(fields[0], "lo:") {
			rxBytes, _ := strconv.ParseFloat(fields[1], 64)
			txBytes, _ := strconv.ParseFloat(fields[9], 64)
			totalRx += rxBytes
			totalTx += txBytes
		}
	}

	// 转换为Mbps（简化计算）
	rxRate := (totalRx * 8) / (1024 * 1024 * 60) // 假设1分钟间隔
	txRate := (totalTx * 8) / (1024 * 1024 * 60)

	return rxRate, txRate
}

// CheckProcessRunning 检查进程是否运行
func (s *LinuxSystemService) CheckProcessRunning(name string) bool {
	cmd := exec.Command("pgrep", name)
	output, err := cmd.Output()
	return err == nil && len(strings.TrimSpace(string(output))) > 0
}

// RestartService 重启服务
func (s *LinuxSystemService) RestartService(name string) error {
	s.appLogger.Info("开始重启服务: %s", name)

	// 尝试systemctl
	if _, err := exec.LookPath("systemctl"); err == nil {
		s.appLogger.Debug("使用 systemctl 重启服务: %s", name)
		cmd := exec.Command("systemctl", "restart", name)
		err := cmd.Run()
		if err != nil {
			s.appLogger.Error("使用 systemctl 重启服务 %s 失败: %v", name, err)
			return err
		}
		s.appLogger.Info("使用 systemctl 重启服务 %s 成功", name)
		return nil
	}

	// 尝试service命令
	if _, err := exec.LookPath("service"); err == nil {
		s.appLogger.Debug("使用 service 命令重启服务: %s", name)
		cmd := exec.Command("service", name, "restart")
		err := cmd.Run()
		if err != nil {
			s.appLogger.Error("使用 service 命令重启服务 %s 失败: %v", name, err)
			return err
		}
		s.appLogger.Info("使用 service 命令重启服务 %s 成功", name)
		return nil
	}

	s.appLogger.Error("未找到可用的服务管理器 (systemctl 或 service)")
	return fmt.Errorf("no service manager found")
}

// GetUptime 获取系统运行时间
func (s *LinuxSystemService) GetUptime() int64 {
	file, err := os.Open("/proc/uptime")
	if err != nil {
		return 0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	fields := strings.Fields(scanner.Text())
	if len(fields) > 0 {
		if uptime, err := strconv.ParseFloat(fields[0], 64); err == nil {
			return int64(uptime)
		}
	}
	return 0
}

// GetSystemInfo 获取系统信息
func (s *LinuxSystemService) GetSystemInfo() *SystemInfo {
	info := &SystemInfo{
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		CPUCores:     runtime.NumCPU(),
	}

	// 获取内核版本
	if data, err := os.ReadFile("/proc/version"); err == nil {
		info.Kernel = strings.Fields(string(data))[2]
	}

	// 获取主机名
	if hostname, err := os.Hostname(); err == nil {
		info.Hostname = hostname
	}

	// 获取总内存
	if file, err := os.Open("/proc/meminfo"); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "MemTotal:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					if total, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
						info.MemoryTotal = total * 1024 // KB to bytes
					}
				}
				break
			}
		}
	}

	return info
}

// LinuxServiceManager Linux服务管理器
type LinuxServiceManager struct {
	appLogger *logger.Logger
}

// NewLinuxServiceManager 创建Linux服务管理器
func NewLinuxServiceManager() *LinuxServiceManager {
	return &LinuxServiceManager{
		appLogger: logger.GetGlobalLogger(),
	}
}

// Start 启动服务
func (m *LinuxServiceManager) Start(ctx context.Context, serviceName string) error {
	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.CommandContext(ctx, "systemctl", "start", serviceName)
		return cmd.Run()
	}

	if _, err := exec.LookPath("service"); err == nil {
		cmd := exec.CommandContext(ctx, "service", serviceName, "start")
		return cmd.Run()
	}

	return fmt.Errorf("no service manager found")
}

// Stop 停止服务
func (m *LinuxServiceManager) Stop(ctx context.Context, serviceName string) error {
	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.CommandContext(ctx, "systemctl", "stop", serviceName)
		return cmd.Run()
	}

	if _, err := exec.LookPath("service"); err == nil {
		cmd := exec.CommandContext(ctx, "service", serviceName, "stop")
		return cmd.Run()
	}

	return fmt.Errorf("no service manager found")
}

// Restart 重启服务
func (m *LinuxServiceManager) Restart(ctx context.Context, serviceName string) error {
	m.appLogger.Info("开始重启服务: %s (带上下文)", serviceName)

	if _, err := exec.LookPath("systemctl"); err == nil {
		m.appLogger.Debug("使用 systemctl 重启服务: %s", serviceName)
		cmd := exec.CommandContext(ctx, "systemctl", "restart", serviceName)
		err := cmd.Run()
		if err != nil {
			m.appLogger.Error("使用 systemctl 重启服务 %s 失败: %v", serviceName, err)
			return err
		}
		m.appLogger.Info("使用 systemctl 重启服务 %s 成功", serviceName)
		return nil
	}

	if _, err := exec.LookPath("service"); err == nil {
		m.appLogger.Debug("使用 service 命令重启服务: %s", serviceName)
		cmd := exec.CommandContext(ctx, "service", serviceName, "restart")
		err := cmd.Run()
		if err != nil {
			m.appLogger.Error("使用 service 命令重启服务 %s 失败: %v", serviceName, err)
			return err
		}
		m.appLogger.Info("使用 service 命令重启服务 %s 成功", serviceName)
		return nil
	}

	m.appLogger.Error("未找到可用的服务管理器 (systemctl 或 service)")
	return fmt.Errorf("no service manager found")
}

// Status 获取服务状态
func (m *LinuxServiceManager) Status(ctx context.Context, serviceName string) (ServiceStatus, error) {
	status := ServiceStatus{Name: serviceName}

	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.CommandContext(ctx, "systemctl", "status", serviceName)
		output, err := cmd.Output()
		if err != nil {
			status.Status = "stopped"
		} else {
			outputStr := string(output)
			if strings.Contains(outputStr, "active (running)") {
				status.Status = "running"
			} else if strings.Contains(outputStr, "failed") {
				status.Status = "failed"
			} else {
				status.Status = "stopped"
			}

			// 尝试解析PID
			lines := strings.Split(outputStr, "\n")
			for _, line := range lines {
				if strings.Contains(line, "Main PID:") {
					fields := strings.Fields(line)
					for i, field := range fields {
						if field == "PID:" && i+1 < len(fields) {
							if pid, err := strconv.Atoi(fields[i+1]); err == nil {
								status.PID = pid
							}
							break
						}
					}
				}
			}
		}
	}

	return status, nil
}

// IsRunning 检查服务是否运行
func (m *LinuxServiceManager) IsRunning(ctx context.Context, serviceName string) bool {
	status, err := m.Status(ctx, serviceName)
	return err == nil && status.Status == "running"
}
