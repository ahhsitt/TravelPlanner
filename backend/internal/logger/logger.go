// Package logger 提供结构化日志功能
package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

// 默认配置常量
const (
	DefaultMaxSize    = 50 // MB
	DefaultMaxBackups = 2
)

// Config 日志配置
type Config struct {
	Level      string // DEBUG, INFO, WARN, ERROR
	File       string // 日志文件路径，空则仅输出到 stdout
	MaxSize    int    // 单文件最大大小(MB)
	MaxBackups int    // 保留备份文件数量
}

var defaultLogger *slog.Logger

// Init 初始化全局日志器
func Init(cfg Config) {
	level := parseLevel(cfg.Level)

	var writer io.Writer = os.Stdout

	// 如果配置了文件输出，使用 MultiWriter 同时写入 stdout 和文件
	if cfg.File != "" {
		maxSize := cfg.MaxSize
		if maxSize <= 0 {
			maxSize = DefaultMaxSize
		}
		maxBackups := cfg.MaxBackups
		if maxBackups <= 0 {
			maxBackups = DefaultMaxBackups
		}

		fileWriter := &lumberjack.Logger{
			Filename:   cfg.File,
			MaxSize:    maxSize,
			MaxBackups: maxBackups,
			LocalTime:  true,
		}
		writer = io.MultiWriter(os.Stdout, fileWriter)
	}

	handler := slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: level,
	})
	defaultLogger = slog.New(handler)
	slog.SetDefault(defaultLogger)
}

// parseLevel 解析日志级别字符串
func parseLevel(level string) slog.Level {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN", "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// Debug 输出 DEBUG 级别日志
func Debug(msg string, args ...any) {
	slog.Debug(msg, args...)
}

// Info 输出 INFO 级别日志
func Info(msg string, args ...any) {
	slog.Info(msg, args...)
}

// Warn 输出 WARN 级别日志
func Warn(msg string, args ...any) {
	slog.Warn(msg, args...)
}

// Error 输出 ERROR 级别日志
func Error(msg string, args ...any) {
	slog.Error(msg, args...)
}
