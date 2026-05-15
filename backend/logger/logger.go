package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"
)

// Level represents the severity of a log entry
type Level string

const (
	DEBUG Level = "DEBUG"
	INFO  Level = "INFO"
	WARN  Level = "WARN"
	ERROR Level = "ERROR"
	FATAL Level = "FATAL"
)

// Entry is a single JSON log record
type Entry struct {
	Timestamp string                 `json:"timestamp"`
	Level     Level                  `json:"level"`
	Message   string                 `json:"message"`
	Service   string                 `json:"service,omitempty"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
	Caller    string                 `json:"caller,omitempty"`
	Error     string                 `json:"error,omitempty"`
}

// Logger writes structured JSON logs to an output writer.
type Logger struct {
	out     io.Writer
	service string
}

// Default is the application-wide logger instance.
var Default *Logger

func init() {
	Default = New("asset-hub", os.Stdout)
}

// New creates a new Logger with the given service name.
func New(service string, out io.Writer) *Logger {
	return &Logger{out: out, service: service}
}

func (l *Logger) write(level Level, msg string, fields map[string]interface{}, err error) {
	entry := Entry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     level,
		Message:   msg,
		Service:   l.service,
		Fields:    fields,
	}

	// Capture caller info (skip 3 frames: write -> log func -> caller)
	if _, file, line, ok := runtime.Caller(2); ok {
		entry.Caller = fmt.Sprintf("%s:%d", file, line)
	}

	if err != nil {
		entry.Error = err.Error()
	}

	b, _ := json.Marshal(entry)
	fmt.Fprintln(l.out, string(b))

	if level == FATAL {
		os.Exit(1)
	}
}

// Info logs an informational message.
func (l *Logger) Info(msg string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.write(INFO, msg, f, nil)
}

// Warn logs a warning message.
func (l *Logger) Warn(msg string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.write(WARN, msg, f, nil)
}

// Error logs an error message with an optional error.
func (l *Logger) Error(msg string, err error, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.write(ERROR, msg, f, err)
}

// Fatal logs a fatal message and exits.
func (l *Logger) Fatal(msg string, err error, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.write(FATAL, msg, f, err)
}

// Debug logs a debug message.
func (l *Logger) Debug(msg string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.write(DEBUG, msg, f, nil)
}

// --- Package-level convenience functions using Default logger ---

func Info(msg string, fields ...map[string]interface{})              { Default.Info(msg, fields...) }
func Warn(msg string, fields ...map[string]interface{})              { Default.Warn(msg, fields...) }
func Error(msg string, err error, fields ...map[string]interface{})  { Default.Error(msg, err, fields...) }
func Fatal(msg string, err error, fields ...map[string]interface{})  { Default.Fatal(msg, err, fields...) }
func Debug(msg string, fields ...map[string]interface{})             { Default.Debug(msg, fields...) }
