/*******************************************************************************
 * @file
 * @brief WebSocket messages including active installation change notifications.
 *******************************************************************************
 * # License
 * <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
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

package presenter

type WebSocketMessage struct {
	Type      string `json:"type"`
	Data      any    `json:"data"`
	Timestamp int64  `json:"timestamp"`
	ID        string `json:"id,omitempty"` // For message correlation
}

const (
	MessageTypeInstallProgress = "install_progress"

	// Authentication events
	MessageTypeAuthSuccess               = "auth_success"
	MessageTypeAuthError                 = "auth_error"
	MessageTypeDeviceCode                = "device_code"
	MessageTypeRemotesUpdated            = "remotes_updated"
	MessageTypeActiveInstallationChanged = "active_installation_changed"
)

// ActiveInstallationChanged identifies a validated catalog snapshot. Instance
// disambiguates generations when a browser reconnects after a daemon restart.
type ActiveInstallationChanged struct {
	Active     string   `json:"active"`
	Paths      []string `json:"paths"`
	Generation uint64   `json:"generation"`
	Instance   string   `json:"instance"`
}
