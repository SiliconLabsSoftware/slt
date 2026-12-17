/*******************************************************************************
 * @file
 * @brief Queued writing of log messages to disk.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
 *******************************************************************************
 *
 * SPDX-License-Identifier: LicenseRef-MSLA
 *
 * The licensor of this software is Silicon Laboratories Inc. Your use of this
 * software is governed by the terms of the Silicon Labs Master Software License
 * Agreement (MSLA) available at
 * www.silabs.com/about-us/legal/master-software-license-agreement
 * By installing, copying or otherwise using this software, you agree to the
 * terms of the MSLA.
 *
 ******************************************************************************/

//Package logger implementation
package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"gopkg.in/natefinch/lumberjack.v2"
)

// logEntry represents a log message with its level
type logEntry struct {
	msg   string
	level zapcore.Level
}

// AsyncLogger struct
type AsyncLogger struct {
	logChan        chan logEntry
	logger         *zap.Logger
	lumberjack     *lumberjack.Logger // Store reference for proper file handle cleanup
	logFilePath    string             // Store the log file path
	quit           chan struct{}
	loggingEnabled bool
	enabledMu      sync.RWMutex
	closeOnce      sync.Once
}

// the special flag to use for test environment
var useForTest = false

// isTestEnvironment checks if we're running in a test environment
// Returns true if:
//   - UNIT_TESTING_ACTIVE env var is set to "1"
//   - Binary name contains "test" (common for Go test binaries)
//   - Any command line argument starts with "-test." (Go test flags)
func isTestEnvironment() bool {
	if useForTest {
		return false
	}
	// Check environment variable (already used in codebase)
	if os.Getenv("UNIT_TESTING_ACTIVE") == "1" {
		return true
	}

	// Check binary name for "test" (Go test binaries often have "test" in the name)
	exe, err := os.Executable()
	if err == nil {
		exeName := strings.ToLower(filepath.Base(exe))
		if strings.Contains(exeName, "test") {
			return true
		}
	}

	// Check for Go test flags in command line arguments
	for _, arg := range os.Args {
		if strings.HasPrefix(arg, "-test.") {
			return true
		}
	}

	return false
}

// NewAsyncLogger func - Create a new async logger
func NewAsyncLogger(fileName string) *AsyncLogger {
	var writer zapcore.WriteSyncer
	var ljLogger *lumberjack.Logger

	var logFilePath string
	// Skip file logging in test environment
	if isTestEnvironment() {
		// Use a no-op writer for tests (discards all output)
		writer = zapcore.AddSync(io.Discard)
		ljLogger = nil   // No lumberjack logger in test environment
		logFilePath = "" // No log file in test environment
	} else {
		// Get user home directory
		homeDir, err := os.UserHomeDir()
		if err != nil {
			// Fallback to current directory if home cannot be determined
			homeDir = "."
		}

		// Create full path: ~/.silabs/logs/slt/filename
		logsDir := filepath.Join(homeDir, ".silabs", "logs", "slt")
		fullPath := filepath.Join(logsDir, fileName)

		// Create directory structure if it doesn't exist
		if err := os.MkdirAll(logsDir, 0755); err != nil {
			// If directory creation fails, use current directory
			fullPath = fileName
		}

		logFilePath = fullPath

		// ---- FILE ROTATION (lumberjack) ----
		ljLogger = &lumberjack.Logger{
			Filename:   fullPath,
			MaxSize:    5, // MB
			MaxBackups: 10,
			MaxAge:     30,
			Compress:   false,
		}
		writer = zapcore.AddSync(ljLogger)
	}

	// ---- CUSTOM TIME FORMAT (local with millis) ----
	localTimeEncoder := func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.Local().Format("2006-01-02 15:04:05.000"))
	}

	// ---- ENCODER CONFIG (TEXT WITH LEVEL) ----
	encCfg := zapcore.EncoderConfig{
		TimeKey:          "ts",
		MessageKey:       "msg",
		LevelKey:         "level",
		CallerKey:        "",
		StacktraceKey:    "",
		EncodeTime:       localTimeEncoder,
		EncodeLevel:      zapcore.CapitalLevelEncoder,
		ConsoleSeparator: "  ", // Use two spaces instead of tabs
	}

	encoder := zapcore.NewConsoleEncoder(encCfg)

	core := zapcore.NewCore(encoder, writer, zapcore.InfoLevel)
	zapLogger := zap.New(core)

	async := &AsyncLogger{
		logChan:        make(chan logEntry, 10000), // queue size
		logger:         zapLogger,
		lumberjack:     ljLogger,
		logFilePath:    logFilePath,
		quit:           make(chan struct{}),
		loggingEnabled: true,
	}

	// Start background worker
	go async.worker()

	return async
}

// Background worker goroutine
func (l *AsyncLogger) worker() {
	for {
		select {
		case entry := <-l.logChan:
			l.enabledMu.RLock()
			enabled := l.loggingEnabled
			l.enabledMu.RUnlock()
			if enabled {
				// Remove trailing newlines to avoid double newlines (zap adds its own)
				msg := strings.TrimRight(entry.msg, "\n")
				if entry.level == zapcore.ErrorLevel {
					l.logger.Error(msg)
				} else {
					l.logger.Info(msg)
				}
			}
		case <-l.quit:
			return
		}
	}
}

// maxWriteSize is the largest message queued as a single log entry.
// Messages exceeding this are split at newline boundaries into multiple
// entries so that no single lumberjack Write exceeds the file-size limit.
var maxWriteSize = 4 * 1024 * 1024 // 4 MB, well under lumberjack's 5 MB MaxSize

// Info func: Non-blocking async log call
func (l *AsyncLogger) Info(msg string) {
	l.enqueueChunked(msg, zapcore.InfoLevel)
}

// Error func: Non-blocking async error log call
// If queue is full, logs directly to stderr to ensure error is not lost
func (l *AsyncLogger) Error(msg string) {
	l.enqueueChunked(msg, zapcore.ErrorLevel)
}

// enqueueChunked splits msg into chunks that fit under the lumberjack
// max-file-size threshold and queues each one separately. The full
// content is preserved in the log file without any truncation.
func (l *AsyncLogger) enqueueChunked(msg string, level zapcore.Level) {
	if len(msg) <= maxWriteSize {
		l.enqueue(logEntry{msg: msg, level: level})
		return
	}
	for len(msg) > 0 {
		end := maxWriteSize
		if end > len(msg) {
			end = len(msg)
		}
		if end < len(msg) {
			if idx := strings.LastIndex(msg[:end], "\n"); idx > 0 {
				end = idx + 1
			}
		}
		l.enqueue(logEntry{msg: msg[:end], level: level})
		msg = msg[end:]
	}
}

func (l *AsyncLogger) enqueue(entry logEntry) {
	select {
	case l.logChan <- entry:
	default:
		fmt.Fprintf(os.Stderr, "ERROR (queue full): %s\n", entry.msg)
	}
}

// SetLoggingEnabled func: Enable or disable logging
func (l *AsyncLogger) SetLoggingEnabled(enabled bool) {
	l.enabledMu.Lock()
	defer l.enabledMu.Unlock()
	l.loggingEnabled = enabled
}

// IsLoggingEnabled func: Check if logging is enabled
func (l *AsyncLogger) IsLoggingEnabled() bool {
	l.enabledMu.RLock()
	defer l.enabledMu.RUnlock()
	return l.loggingEnabled
}

// LogFilePath func: Returns the current log file path, or empty string if no log file is present
func (l *AsyncLogger) LogFilePath() string {
	return l.logFilePath
}

// Close func: Flush & shutdown (idempotent - safe to call multiple times)
func (l *AsyncLogger) Close() {
	l.closeOnce.Do(func() {
		// Signal worker to stop
		close(l.quit)

		// Drain remaining messages from channel
		// Use a flag variable instead of goto for idiomatic Go code
		draining := true
		for draining {
			select {
			case entry := <-l.logChan:
				l.enabledMu.RLock()
				enabled := l.loggingEnabled
				l.enabledMu.RUnlock()
				if enabled {
					// Remove trailing newlines to avoid double newlines (zap adds its own)
					msg := strings.TrimRight(entry.msg, "\n")
					if entry.level == zapcore.ErrorLevel {
						l.logger.Error(msg)
					} else {
						l.logger.Info(msg)
					}
				}
			default:
				// Channel is empty, exit the loop
				draining = false
			}
		}
		// Give worker time to finish processing
		time.Sleep(50 * time.Millisecond)

		// Sync logger (ignore error as it's best-effort during shutdown)
		_ = l.logger.Sync()

		// Close lumberjack logger to release file handle (important on Windows)
		// This ensures the file can be deleted immediately after Close()
		if l.lumberjack != nil {
			_ = l.lumberjack.Close()
		}
	})
}
