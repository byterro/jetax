package logj

import (
	"context"
	"log/slog"
	"os"
	"sync"
)

// MultiHandler is a slog.Handler that writes to multiple handlers.
type MultiHandler struct {
	handlers []slog.Handler
}

func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: handlers}
}

func (m *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (m *MultiHandler) Handle(ctx context.Context, record slog.Record) error {
	for _, h := range m.handlers {
		if h.Enabled(ctx, record.Level) {
			if err := h.Handle(ctx, record); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	hs := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		hs[i] = h.WithAttrs(attrs)
	}
	return &MultiHandler{handlers: hs}
}

func (m *MultiHandler) WithGroup(name string) slog.Handler {
	hs := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		hs[i] = h.WithGroup(name)
	}
	return &MultiHandler{handlers: hs}
}

var (
	logj     *slog.Logger
	initOnce sync.Once
	logFile  *os.File
)

// InitLogger 初始化全局 logger
func InitLogger(logFilePath string) {
	initOnce.Do(func() {
		var err error
		logFile, err = os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			panic("无法打开日志文件: " + err.Error())
		}

		// 标准输出只显示 INFO 及以上
		stdoutHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})

		// 文件输出显示所有级别
		fileHandler := slog.NewTextHandler(logFile, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})

		multiHandler := NewMultiHandler(stdoutHandler, fileHandler)
		logj = slog.New(multiHandler)
	})
}

func GetLogj() *slog.Logger {
	if logj == nil {
		panic("Logger not initialized, please call InitLogger first")
	}
	return logj
}

// CloseLogger 关闭日志文件
func CloseLogger() {
	if logFile != nil {
		logFile.Close()
	}
}

// Info 输出 info 日志
func Info(msg string, args ...any) {
	logj.Info(msg, args...)
}

// Warn 输出 warn 日志
func Warn(msg string, args ...any) {
	logj.Warn(msg, args...)
}

// Error 输出 error 日志
func Error(msg string, args ...any) {
	logj.Error(msg, args...)
}

// Debug 输出 debug 日志
func Debug(msg string, args ...any) {
	logj.Debug(msg, args...)
}

// Logger 返回底层 slog.Logger
func Logger() *slog.Logger {
	return logj
}
