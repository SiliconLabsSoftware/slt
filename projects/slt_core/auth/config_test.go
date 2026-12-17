/*******************************************************************************
 * @file
 * @brief Tests OAuth client and endpoint configuration defaults.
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
	"testing"

	"github.com/golang/mock/gomock"
	mockUtil "slt/slt_libs/mocks/util"
)

// TestDefaultOAuthConfig tests getting the default OAuth configuration
func TestDefaultOAuthConfig(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mock utilAPI
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return("https://login.salesforce.com/services/", nil)
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil)
	utilAPI = mockUtilAPI

	// Test
	config, err := DefaultOAuthConfig()
	if err != nil {
		t.Fatalf("DefaultOAuthConfig() error = %v", err)
	}

	if config == nil {
		t.Fatal("DefaultOAuthConfig() returned nil")
	}

	// Verify config values (from mock)
	expectedBaseURL := "https://login.salesforce.com/services/"
	if config.BaseURL != expectedBaseURL {
		t.Errorf("BaseURL = %v, want %v", config.BaseURL, expectedBaseURL)
	}

	expectedClientID := "test_client_id"
	if config.ClientID != expectedClientID {
		t.Errorf("ClientID = %v, want %v", config.ClientID, expectedClientID)
	}
}

// TestDefaultOAuthConfigWithMissingBaseURL tests error handling when base URL is missing
func TestDefaultOAuthConfigWithMissingBaseURL(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mock utilAPI that returns error for base URL
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return("", fmt.Errorf("sfOauthBaseUrl not found"))
	utilAPI = mockUtilAPI

	// Test
	_, err := DefaultOAuthConfig()
	if err == nil {
		t.Error("DefaultOAuthConfig() should return error when base URL is missing")
	}
}

// TestDefaultOAuthConfigWithMissingClientID tests error handling when client ID is missing
func TestDefaultOAuthConfigWithMissingClientID(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mock utilAPI that returns error for client ID
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return("https://login.salesforce.com/services/", nil)
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("", fmt.Errorf("sfClientId not found"))
	utilAPI = mockUtilAPI

	// Test
	_, err := DefaultOAuthConfig()
	if err == nil {
		t.Error("DefaultOAuthConfig() should return error when client ID is missing")
	}
}
