package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

// String 返回日志级别的字符串表示
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Logger 日志记录器
type Logger struct {
	level    LogLevel
	filePath string
	maxSize  int64
	maxFiles int
	console  bool
	writer   io.Writer
	mu       sync.Mutex
}

// Config 日志配置
type Config struct {
	Level    LogLevel
	FilePath string
	MaxSize  int64 // MB
	MaxFiles int
	Console  bool
}

// NewLogger 创建新的日志记录器
func NewLogger(config *Config) (*Logger, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// 确保日志目录存在
	logDir := filepath.Dir(config.FilePath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("创建日志目录失败: %w", err)
	}

	// 打开日志文件
	file, err := os.OpenFile(config.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件失败: %w", err)
	}

	// 创建多写入器
	var writers []io.Writer
	writers = append(writers, file)

	if config.Console {
		writers = append(writers, os.Stdout)
	}

	multiWriter := io.MultiWriter(writers...)

	return &Logger{
		level:    config.Level,
		filePath: config.FilePath,
		maxSize:  config.MaxSize * 1024 * 1024, // 转换为字节
		maxFiles: config.MaxFiles,
		console:  config.Console,
		writer:   multiWriter,
	}, nil
}

// Close 关闭日志记录器
func (l *Logger) Close() error {
	if closer, ok := l.writer.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

// log 内部日志记录方法
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// 检查是否需要轮转
	if l.shouldRotate() {
		l.rotate()
	}

	// 获取调用者信息
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "unknown"
		line = 0
	}
	fileName := filepath.Base(file)

	// 格式化时间戳
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	// 格式化消息
	message := fmt.Sprintf(format, args...)

	// 构建日志行
	logLine := fmt.Sprintf("[%s] [%s] [%s:%d] %s\n",
		timestamp, level.String(), fileName, line, message)

	// 写入日志
	if _, err := l.writer.Write([]byte(logLine)); err != nil {
		fmt.Fprintf(os.Stderr, "写入日志失败: %v\n", err)
	}
}

// shouldRotate 检查是否需要轮转
func (l *Logger) shouldRotate() bool {
	if l.maxSize <= 0 {
		return false
	}

	fileInfo, err := os.Stat(l.filePath)
	if err != nil {
		return false
	}

	return fileInfo.Size() >= l.maxSize
}

// rotate 轮转日志文件
func (l *Logger) rotate() {
	if l.maxFiles <= 0 {
		return
	}

	// 关闭当前文件
	if closer, ok := l.writer.(io.Closer); ok {
		closer.Close()
	}

	// 重命名现有日志文件
	for i := l.maxFiles - 1; i > 0; i-- {
		oldName := fmt.Sprintf("%s.%d", l.filePath, i)
		newName := fmt.Sprintf("%s.%d", l.filePath, i+1)

		if _, err := os.Stat(oldName); err == nil {
			os.Rename(oldName, newName)
		}
	}

	// 重命名当前日志文件
	backupName := fmt.Sprintf("%s.1", l.filePath)
	os.Rename(l.filePath, backupName)

	// 重新打开日志文件
	file, err := os.OpenFile(l.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "重新打开日志文件失败: %v\n", err)
		return
	}

	// 重新创建多写入器
	var writers []io.Writer
	writers = append(writers, file)

	if l.console {
		writers = append(writers, os.Stdout)
	}

	l.writer = io.MultiWriter(writers...)
}

// Debug 记录调试级别日志
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info 记录信息级别日志
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn 记录警告级别日志
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error 记录错误级别日志
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// Fatal 记录致命错误级别日志
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.log(FATAL, format, args...)
	os.Exit(1)
}

// WithFields 创建带字段的日志记录器（简化版）
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	// 这里可以实现结构化日志，暂时返回原记录器
	return l
}

// SetLevel 设置日志级别
func (l *Logger) SetLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// GetLevel 获取当前日志级别
func (l *Logger) GetLevel() LogLevel {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.level
}
