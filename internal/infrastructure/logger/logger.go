/**
 * Copyright (c) 2026 Bivex
 *
 * Author: Bivex
 * Available for contact via email: support@b-b.top
 * For up-to-date contact information:
 * https://github.com/bivex
 *
 * Created: 2026-01-04T05:26:29
 * Last Updated: 2026-01-04T05:26:50
 *
 * Licensed under the MIT License.
 * Commercial licensing available upon request.
 */

package logger

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Level represents log level
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Field represents a structured log field
type Field struct {
	Key   string
	Value interface{}
}

// NewField creates a new log field
func NewField(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// Logger defines the logging interface
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	With(fields ...Field) Logger
	WithField(key string, value interface{}) Logger
	WithFields(fields ...Field) Logger
	SetLevel(level Level)
	SetOutput(w io.Writer)
	SetTimestampFormat(format string)
}

// StructuredLogger is a structured logger implementation
type StructuredLogger struct {
	mu              sync.Mutex
	level           Level
	output          io.Writer
	timestampFormat string
	fields          []Field
	callerSkip      int
}

// NewStructuredLogger creates a new structured logger
func NewStructuredLogger() *StructuredLogger {
	return &StructuredLogger{
		level:           LevelInfo,
		output:          os.Stdout,
		timestampFormat: "2006-01-02T15:04:05.000Z07:00",
		fields:          make([]Field, 0),
		callerSkip:      2,
	}
}

// SetLevel sets the minimum log level
func (l *StructuredLogger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// SetOutput sets the output writer
func (l *StructuredLogger) SetOutput(w io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.output = w
}

// SetTimestampFormat sets the timestamp format
func (l *StructuredLogger) SetTimestampFormat(format string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.timestampFormat = format
}

// With adds fields to the logger (returns new instance)
func (l *StructuredLogger) With(fields ...Field) Logger {
	l.mu.Lock()
	defer l.mu.Unlock()

	newFields := make([]Field, len(l.fields)+len(fields))
	copy(newFields, l.fields)
	copy(newFields[len(l.fields):], fields)

	return &StructuredLogger{
		level:           l.level,
		output:          l.output,
		timestampFormat: l.timestampFormat,
		fields:          newFields,
		callerSkip:      l.callerSkip,
	}
}

// WithField adds a single field
func (l *StructuredLogger) WithField(key string, value interface{}) Logger {
	return l.With(NewField(key, value))
}

// WithFields adds multiple fields
func (l *StructuredLogger) WithFields(fields ...Field) Logger {
	return l.With(fields...)
}

// shouldLog checks if message should be logged based on level
func (l *StructuredLogger) shouldLog(level Level) bool {
	return level >= l.level
}

// log writes a log message
func (l *StructuredLogger) log(level Level, msg string, fields ...Field) {
	if !l.shouldLog(level) {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// Combine base fields with message fields
	allFields := make([]Field, len(l.fields)+len(fields))
	copy(allFields, l.fields)
	copy(allFields[len(l.fields):], fields)

	// Build log entry
	entry := map[string]interface{}{
		"timestamp": time.Now().Format(l.timestampFormat),
		"level":     level.String(),
		"message":   msg,
	}

	// Add fields
	for _, field := range allFields {
		entry[field.Key] = field.Value
	}

	// Write to output
	fmt.Fprintf(l.output, "%s\n", l.formatEntry(entry))
}

// formatEntry formats a log entry for output
func (l *StructuredLogger) formatEntry(entry map[string]interface{}) string {
	// Simple JSON-like format (for production, use encoding/json)
	result := "{"
	first := true

	// Define key order for readability
	keyOrder := []string{"timestamp", "level", "message"}

	// Output ordered keys first
	for _, key := range keyOrder {
		if value, ok := entry[key]; ok {
			if !first {
				result += ", "
			}
			result += fmt.Sprintf("\"%s\": %v", key, formatValue(value))
			first = false
		}
	}

	// Output remaining fields
	for key, value := range entry {
		skip := false
		for _, ordered := range keyOrder {
			if key == ordered {
				skip = true
				break
			}
		}
		if !skip {
			if !first {
				result += ", "
			}
			result += fmt.Sprintf("\"%s\": %v", key, formatValue(value))
			first = false
		}
	}

	result += "}"
	return result
}

// formatValue formats a value for logging
func formatValue(value interface{}) interface{} {
	// Handle special cases
	switch v := value.(type) {
	case error:
		return v.Error()
	case string:
		// Quote strings
		return fmt.Sprintf("\"%s\"", v)
	case time.Time:
		return v.Format(time.RFC3339)
	}
	return value
}

// Debug logs a debug message
func (l *StructuredLogger) Debug(msg string, fields ...Field) {
	l.log(LevelDebug, msg, fields...)
}

// Info logs an info message
func (l *StructuredLogger) Info(msg string, fields ...Field) {
	l.log(LevelInfo, msg, fields...)
}

// Warn logs a warning message
func (l *StructuredLogger) Warn(msg string, fields ...Field) {
	l.log(LevelWarn, msg, fields...)
}

// Error logs an error message
func (l *StructuredLogger) Error(msg string, fields ...Field) {
	l.log(LevelError, msg, fields...)
}

// Global logger instance
var globalLogger Logger = NewStructuredLogger()

// SetGlobalLogger sets the global logger
func SetGlobalLogger(logger Logger) {
	globalLogger = logger
}

// GetGlobalLogger returns the global logger
func GetGlobalLogger() Logger {
	return globalLogger
}

// Convenience functions using global logger

// Debug logs a debug message using global logger
func Debug(msg string, fields ...Field) {
	globalLogger.Debug(msg, fields...)
}

// Info logs an info message using global logger
func Info(msg string, fields ...Field) {
	globalLogger.Info(msg, fields...)
}

// Warn logs a warning message using global logger
func Warn(msg string, fields ...Field) {
	globalLogger.Warn(msg, fields...)
}

// Error logs an error message using global logger
func Error(msg string, fields ...Field) {
	globalLogger.Error(msg, fields...)
}

// With creates a new logger with fields
func With(fields ...Field) Logger {
	return globalLogger.With(fields...)
}

// WithField creates a new logger with a field
func WithField(key string, value interface{}) Logger {
	return globalLogger.WithField(key, value)
}
