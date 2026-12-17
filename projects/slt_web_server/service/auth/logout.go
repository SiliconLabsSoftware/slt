/*******************************************************************************
 * @file
 * @brief Ending the web user's authenticated session.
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

package auth

import (
	"fmt"
	"time"

	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/service/websocket"
)

// Logout logs out the user by deleting their token and user info
func (s *service) Logout() error {
	// Delete both token and user info atomically
	if err := authAPI.DeleteAuth(); err != nil {
		return fmt.Errorf("failed to delete auth data: %w", err)
	}

	// Remotes (update sites) change when logged out; notify clients to reload
	msg := presenter.WebSocketMessage{
		Type:      presenter.MessageTypeRemotesUpdated,
		Timestamp: time.Now().UnixMilli(),
	}
	websocket.SendMessageToClient("", msg)
	return nil
}
