/*******************************************************************************
 * @file
 * @brief Device-code login and notification of refreshed remotes through the web service.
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
	"log"
	"slt/slt_core/auth"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/service/websocket"
	"time"
)

// fetchUserContentAccess is set to core auth for production; tests can override for coverage.
var fetchUserContentAccess = auth.FetchAndSaveUserContentAccess

// handleDeviceCodeAuth handles the device code authentication flow for websocket clients
func handleDeviceCodeAuth(deviceCodeResp *auth.DeviceCodeResponse) {
	// Use core's LoginWithDeviceCode to handle the entire flow
	result, err := authAPI.LoginWithDeviceCode(deviceCodeResp, nil)
	if err != nil {
		log.Printf("Error during login flow: %v", err)

		// Notify websocket clients of auth error
		errorMessage := presenter.WebSocketMessage{
			Type:      presenter.MessageTypeAuthError,
			Data:      map[string]string{"error": err.Error()},
			Timestamp: time.Now().UnixMilli(),
		}
		websocket.SendMessageToClient("", errorMessage)
		return
	}

	wsMessage := presenter.WebSocketMessage{
		Type: presenter.MessageTypeAuthSuccess,
		Data: presenter.UserInfo{
			UserID:    result.UserInfo.UserID,
			Email:     result.UserInfo.Email,
			FirstName: result.UserInfo.FirstName,
			LastName:  result.UserInfo.LastName,
		},
		Timestamp: time.Now().UnixMilli(),
	}

	websocket.SendMessageToClient("", wsMessage)
	log.Printf("Auth data saved and websocket message sent to all clients")

	if err := fetchUserContentAccess(); err != nil {
		log.Printf("Warning: failed to fetch user content access: %v", err)
		return
	}

	contentMsg := presenter.WebSocketMessage{
		Type:      presenter.MessageTypeRemotesUpdated,
		Timestamp: time.Now().UnixMilli(),
	}
	websocket.SendMessageToClient("", contentMsg)
}

func (s *service) FetchDeviceCode() (*presenter.DeviceCodeResponse, error) {
	coreDeviceCodeResp, err := authAPI.FetchDeviceCode()
	if err != nil {
		log.Println("Failed to fetch device code:", err)
		return nil, err
	}

	deviceCodeResp := presenter.DeviceCodeResponse{
		UserCode: coreDeviceCodeResp.UserCode,
		VerificationUri: authAPI.GetVerificationURLWithUserCode(
			coreDeviceCodeResp.VerificationUri,
			coreDeviceCodeResp.UserCode,
		),
	}

	// Start authentication flow in background
	go handleDeviceCodeAuth(coreDeviceCodeResp)

	return &deviceCodeResp, nil
}
