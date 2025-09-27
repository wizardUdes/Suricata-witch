package logger

import (
	"io"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

var log *logrus.Logger

// Field 日志字段类型
type Field struct {
	Key   string
	Value interface{}
}

// Fields 日志字段集合类型
type Fields = logrus.Fields

// Init 初始化日志
func Init(level, format string) {
	log = logrus.New()

	// 设置日志级别
	switch level {
	case "debug":
		log.SetLevel(logrus.DebugLevel)
	case "info":
		log.SetLevel(logrus.InfoLevel)
	case "warn":
		log.SetLevel(logrus.WarnLevel)
	case "error":
		log.SetLevel(logrus.ErrorLevel)
	default:
		log.SetLevel(logrus.InfoLevel)
	}

	// 设置日志格式
	if format == "json" {
		log.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	} else {
		log.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
			FullTimestamp:   true,
		})
	}

	// 设置输出
	log.SetOutput(os.Stdout)
}

// Debug 调试日志
func Debug(msg string, fields ...Field) {
	if len(fields) > 0 {
		log.WithFields(fieldsToMap(fields...)).Debug(msg)
	} else {
		log.Debug(msg)
	}
}

// Info 信息日志
func Info(msg string, fields ...Field) {
	if len(fields) > 0 {
		log.WithFields(fieldsToMap(fields...)).Info(msg)
	} else {
		log.Info(msg)
	}
}

// Warn 警告日志
func Warn(msg string, fields ...Field) {
	if len(fields) > 0 {
		log.WithFields(fieldsToMap(fields...)).Warn(msg)
	} else {
		log.Warn(msg)
	}
}

// Error 错误日志
func Error(msg string, fields ...Field) {
	if len(fields) > 0 {
		log.WithFields(fieldsToMap(fields...)).Error(msg)
	} else {
		log.Error(msg)
	}
}

// Fatal 致命日志
func Fatal(msg string, fields ...Field) {
	if len(fields) > 0 {
		log.WithFields(fieldsToMap(fields...)).Fatal(msg)
	} else {
		log.Fatal(msg)
	}
}

// 字段构造函数
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

func Int64(key string, value int64) Field {
	return Field{Key: key, Value: value}
}

func Float64(key string, value float64) Field {
	return Field{Key: key, Value: value}
}

func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

func Err(err error) Field {
	return Field{Key: "error", Value: err}
}

func Strings(key string, values []string) Field {
	return Field{Key: key, Value: values}
}

func Duration(key string, value time.Duration) Field {
	return Field{Key: key, Value: value}
}

func Time(key string, value time.Time) Field {
	return Field{Key: key, Value: value}
}

func Any(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// fieldsToMap 将字段转换为map
func fieldsToMap(fields ...Field) Fields {
	result := make(Fields)
	for _, field := range fields {
		result[field.Key] = field.Value
	}
	return result
}

// SetOutput 设置日志输出
func SetOutput(output io.Writer) {
	if log != nil {
		log.SetOutput(output)
	}
}

// SetLevel 设置日志级别
func SetLevel(level string) {
	if log == nil {
		return
	}

	switch level {
	case "debug":
		log.SetLevel(logrus.DebugLevel)
	case "info":
		log.SetLevel(logrus.InfoLevel)
	case "warn":
		log.SetLevel(logrus.WarnLevel)
	case "error":
		log.SetLevel(logrus.ErrorLevel)
	default:
		log.SetLevel(logrus.InfoLevel)
	}
}

// GetLogger 获取原始logger实例
func GetLogger() *logrus.Logger {
	return log
}