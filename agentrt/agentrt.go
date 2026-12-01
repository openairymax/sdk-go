// SPDX-FileCopyrightText: 2025-2026 SPHARX Ltd.
// SPDX-License-Identifier: AGPL-3.0-or-later OR Apache-2.0

package agentrt

import (
	"log"
	"os"
	"strings"
	"sync/atomic"
)

const (
	Version = "0.1.1"
	Author  = "SPHARX Ltd."
	License = "AGPL-3.0-or-later OR Apache-2.0"
)

// LogLevel 日志级别，数值越大越严重。
type LogLevel int32

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelOff
)

var defaultLogger = log.New(os.Stderr, "[AgentOS] ", log.LstdFlags|log.Lshortfile)

// currentLevel 全局最低输出级别（默认 info）。客户端构造时按 Config 的
// Debug / LogLevel 折算后写入，管理器与传输层统一经 Logf 输出，从而让这两个
// 配置项真正生效，而非仅被保存。
var currentLevel atomic.Int32

func init() {
	currentLevel.Store(int32(LevelInfo))
}

func GetLogger() *log.Logger {
	return defaultLogger
}

func SetLogger(l *log.Logger) {
	if l != nil {
		defaultLogger = l
	}
}

// ParseLogLevel 把配置中的字符串映射为级别；未知值回落到 info。
func ParseLogLevel(s string) LogLevel {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	case "off", "none", "silent":
		return LevelOff
	default:
		return LevelInfo
	}
}

// SetLogLevel 设置全局最低输出级别。
func SetLogLevel(level LogLevel) {
	currentLevel.Store(int32(level))
}

// LogEnabled 报告某级别是否达到输出阈值。
func LogEnabled(level LogLevel) bool {
	return int32(level) >= currentLevel.Load()
}

// Logf 按级别过滤后写入默认 logger；各模块统一走这里，保证 Debug/LogLevel
// 配置对全部日志生效。
func Logf(level LogLevel, format string, args ...interface{}) {
	if LogEnabled(level) {
		defaultLogger.Printf(format, args...)
	}
}
