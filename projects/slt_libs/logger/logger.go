/*******************************************************************************
 * @file
 * @brief Setup and formatting of messages through the global SLT logger.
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
	"sync"
)

var (
	globalLogger *AsyncLogger
	loggerMutex  sync.RWMutex
	loggerOnce   sync.Once
)

// SetGlobalLogger sets the application logger (call this at startup)
func SetGlobalLogger(logger *AsyncLogger) {
	loggerMutex.Lock()
	defer loggerMutex.Unlock()
	globalLogger = logger
}

// GetLogger returns the global logger, initializing a default if needed
func GetLogger() *AsyncLogger {
	loggerMutex.RLock()
	logger := globalLogger
	loggerMutex.RUnlock()

	if logger == nil {
		// Lazy initialization with default logger
		loggerOnce.Do(func() {
			loggerMutex.Lock()
			defer loggerMutex.Unlock()
			if globalLogger == nil {
				globalLogger = NewAsyncLogger("slt_default.log")
			}
		})
		return globalLogger
	}
	return logger
}

// Log provides backward compatibility with old util.Log calls.
// Accepts a plain message or a format string with args (like fmt.Sprintf).
func Log(msg string, args ...any) {
	GetLogger().Info(formatMsg(msg, args))
}

// LogError provides backward compatibility with error logging.
// Accepts a plain message or a format string with args (like fmt.Sprintf).
func LogError(msg string, args ...any) {
	GetLogger().Error(formatMsg(msg, args))
}

// formatMsg applies fmt.Sprintf formatting only when args are provided.
// This helper takes a plain slice (not variadic) to avoid go vet
// identifying Log/LogError as printf wrapper functions.
func formatMsg(msg string, args []any) string {
	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

// SetLoggingEnabled enables or disables logging globally
func SetLoggingEnabled(enabled bool) {
	GetLogger().SetLoggingEnabled(enabled)
}

// IsLoggingEnabled returns whether logging is currently enabled
func IsLoggingEnabled() bool {
	return GetLogger().IsLoggingEnabled()
}

// FlushLog ensures all logs are written (for shutdown)
func FlushLog() {
	loggerMutex.RLock()
	logger := globalLogger
	loggerMutex.RUnlock()

	if logger != nil {
		logger.Close()
	}
}
