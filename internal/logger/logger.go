package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

type Logger struct {
	level  Level
	logger *log.Logger
	// mu     sync.Mutex
}

func NewLogger(level Level) *Logger {
	return &Logger{
		level: level,
		logger: log.New(
			os.Stdout,
			"",
			0,
		),
	}
}

func levelToString(level Level) string {
	switch level {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

func (logger *Logger) log(level Level, msg string, args ...any) {
	if level < logger.level {
		return
	}

	timestamp := time.Now().Format("2025-01-01 13:04:05.000")
	levelString := levelToString(level)

	formatted := fmt.Sprintf(msg, args...)
	logger.logger.Printf("[%s] [%s] %s", timestamp, levelString, formatted)
}

func (l *Logger) Debug(msg string, args ...any) {
	l.log(DEBUG, msg, args...)
}

func (l *Logger) Info(msg string, args ...any) {
	l.log(INFO, msg, args...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.log(WARN, msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.log(ERROR, msg, args...)
}
