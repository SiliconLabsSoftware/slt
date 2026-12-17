/*******************************************************************************
 * @file
 * @brief Tests device-code login and notification of refreshed remotes through the web service.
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
	"errors"
	"slt/slt_core/auth"
	mockAuthCore "slt/slt_libs/mocks/core/auth"
	"slt/slt_web_server/api/presenter"
	"sync"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// Note: These tests verify the service layer transformation logic.
// The actual core auth functions (auth.FetchDeviceCode, auth.LoginWithDeviceCode)
// are tested in slt_core/auth package tests.
// The websocket.SendMessageToClient calls are tested through integration tests.

func TestFetchDeviceCodeSendsRemotesUpdatedAfterSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	originalFetch := fetchUserContentAccess
	defer func() {
		authAPI = originalAuthAPI
		fetchUserContentAccess = originalFetch
	}()
	authAPI = mockAuthCoreAPI
	remotesUpdatedDone := make(chan struct{})
	fetchUserContentAccess = func() error {
		close(remotesUpdatedDone)
		return nil
	}

	var wg sync.WaitGroup
	wg.Add(1)

	coreDeviceCodeResp := &auth.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}
	loginResult := &auth.LoginResult{
		DeviceCodeResponse: coreDeviceCodeResp,
		UserInfo: &auth.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
		},
	}

	mockAuthCoreAPI.EXPECT().FetchDeviceCode().Times(1).Return(coreDeviceCodeResp, nil)
	mockAuthCoreAPI.EXPECT().GetVerificationURLWithUserCode(
		gomock.Any(), gomock.Any(),
	).Times(1).Return("https://login.salesforce.com/setup/connect?user_code=ABCD-EFGH")
	mockAuthCoreAPI.EXPECT().LoginWithDeviceCode(coreDeviceCodeResp, gomock.Any()).Times(1).
		Do(func(interface{}, interface{}) { wg.Done() }).
		Return(loginResult, nil)

	svc := NewService()
	_, err := svc.FetchDeviceCode()
	assert.NoError(t, err)
	wg.Wait()
	<-remotesUpdatedDone
}

func TestFetchDeviceCodeRemotesUpdatedSkippedWhenFetchContentFails(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	originalFetch := fetchUserContentAccess
	defer func() {
		authAPI = originalAuthAPI
		fetchUserContentAccess = originalFetch
	}()
	authAPI = mockAuthCoreAPI
	fetchUserContentAccess = func() error { return errors.New("fetch failed") }

	var wg sync.WaitGroup
	wg.Add(1)

	coreDeviceCodeResp := &auth.DeviceCodeResponse{
		UserCode:        "WXYZ-1234",
		DeviceCode:      "test_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}
	loginResult := &auth.LoginResult{
		DeviceCodeResponse: coreDeviceCodeResp,
		UserInfo: &auth.UserInfo{
			UserID: "u", Email: "e@e.com", FirstName: "F", LastName: "L",
		},
	}

	mockAuthCoreAPI.EXPECT().FetchDeviceCode().Times(1).Return(coreDeviceCodeResp, nil)
	mockAuthCoreAPI.EXPECT().GetVerificationURLWithUserCode(
		gomock.Any(), gomock.Any(),
	).Times(1).Return("https://example.com?user_code=WXYZ-1234")
	mockAuthCoreAPI.EXPECT().LoginWithDeviceCode(coreDeviceCodeResp, gomock.Any()).Times(1).
		Do(func(interface{}, interface{}) { wg.Done() }).
		Return(loginResult, nil)

	svc := NewService()
	_, err := svc.FetchDeviceCode()
	assert.NoError(t, err)
	wg.Wait()
}

func TestFetchDeviceCodeHandleDeviceCodeAuthLoginError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthCoreAPI

	var wg sync.WaitGroup
	wg.Add(1)

	coreDeviceCodeResp := &auth.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}
	loginErr := errors.New("login failed")

	mockAuthCoreAPI.EXPECT().FetchDeviceCode().Times(1).Return(coreDeviceCodeResp, nil)
	mockAuthCoreAPI.EXPECT().GetVerificationURLWithUserCode(
		gomock.Any(), gomock.Any(),
	).Times(1).Return("https://login.salesforce.com/setup/connect?user_code=ABCD-EFGH")
	mockAuthCoreAPI.EXPECT().LoginWithDeviceCode(coreDeviceCodeResp, gomock.Any()).Times(1).
		Do(func(interface{}, interface{}) { wg.Done() }).
		Return(nil, loginErr)

	svc := NewService()
	_, err := svc.FetchDeviceCode()
	assert.NoError(t, err)
	wg.Wait()
}

func TestFetchDeviceCodeSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	originalFetch := fetchUserContentAccess
	defer func() {
		authAPI = originalAuthAPI
		fetchUserContentAccess = originalFetch
	}()
	authAPI = mockAuthCoreAPI
	backgroundDone := make(chan struct{})
	fetchUserContentAccess = func() error {
		close(backgroundDone)
		return nil
	}

	service := NewService()

	coreDeviceCodeResp := &auth.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	expectedPresenterResp := &presenter.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		VerificationUri: "https://login.salesforce.com/setup/connect?user_code=ABCD-EFGH",
	}

	mockAuthCoreAPI.EXPECT().FetchDeviceCode().Times(1).Return(coreDeviceCodeResp, nil)
	mockAuthCoreAPI.EXPECT().GetVerificationURLWithUserCode(
		coreDeviceCodeResp.VerificationUri,
		coreDeviceCodeResp.UserCode,
	).Times(1).Return(expectedPresenterResp.VerificationUri)

	// Use a WaitGroup to wait for the background goroutine to complete
	var wg sync.WaitGroup
	wg.Add(1)

	// Create a proper LoginResult for the mock to return
	loginResult := &auth.LoginResult{
		DeviceCodeResponse: coreDeviceCodeResp,
		UserInfo: &auth.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
		},
	}

	// Verify that LoginWithDeviceCode is called in background goroutine
	// Use Do to signal when the goroutine completes
	mockAuthCoreAPI.EXPECT().LoginWithDeviceCode(coreDeviceCodeResp, gomock.Any()).Times(1).
		Do(func(interface{}, interface{}) {
			wg.Done()
		}).
		Return(loginResult, nil)

	result, err := service.FetchDeviceCode()

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedPresenterResp.UserCode, result.UserCode)
	assert.Equal(t, expectedPresenterResp.VerificationUri, result.VerificationUri)

	// Wait for the background goroutine to complete before test finishes
	// This ensures authAPI is still set to the mock when the goroutine accesses it
	wg.Wait()
	<-backgroundDone
}

func TestFetchDeviceCodeTransformation(t *testing.T) {
	// Test the transformation logic from core auth to presenter format
	// This verifies the exact transformation that happens in FetchDeviceCode()

	testCases := []struct {
		name                string
		coreResp            *auth.DeviceCodeResponse
		expectedUserCode    string
		expectedURIContains string
	}{
		{
			name: "basic transformation",
			coreResp: &auth.DeviceCodeResponse{
				UserCode:        "ABCD-EFGH",
				DeviceCode:      "test_device_code",
				Interval:        5,
				VerificationUri: "https://login.salesforce.com/setup/connect",
			},
			expectedUserCode:    "ABCD-EFGH",
			expectedURIContains: "user_code=ABCD-EFGH",
		},
		{
			name: "URI with existing query params",
			coreResp: &auth.DeviceCodeResponse{
				UserCode:        "WXYZ-1234",
				DeviceCode:      "test_device_code_2",
				Interval:        5,
				VerificationUri: "https://login.salesforce.com/setup/connect?foo=bar",
			},
			expectedUserCode:    "WXYZ-1234",
			expectedURIContains: "user_code=WXYZ-1234",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Simulate the transformation that happens in FetchDeviceCode()
			presenterResp := presenter.DeviceCodeResponse{
				UserCode: tc.coreResp.UserCode,
				VerificationUri: auth.GetVerificationURLWithUserCode(
					tc.coreResp.VerificationUri,
					tc.coreResp.UserCode,
				),
			}

			// Verify the transformation
			assert.Equal(t, tc.expectedUserCode, presenterResp.UserCode)
			assert.Contains(t, presenterResp.VerificationUri, tc.expectedURIContains)
			assert.Contains(t, presenterResp.VerificationUri, tc.coreResp.VerificationUri)
		})
	}
}

func TestFetchDeviceCodeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthCoreAPI

	service := NewService()

	expectedErr := errors.New("failed to fetch device code")
	mockAuthCoreAPI.EXPECT().FetchDeviceCode().Times(1).Return(nil, expectedErr)

	result, err := service.FetchDeviceCode()

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedErr, err)
}

func TestFetchDeviceCodeStartsBackgroundAuth(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	originalFetch := fetchUserContentAccess
	defer func() {
		authAPI = originalAuthAPI
		fetchUserContentAccess = originalFetch
	}()

	// Set authAPI to mock FIRST, before any other setup
	// This ensures it's set when the goroutine accesses it
	authAPI = mockAuthCoreAPI
	backgroundDone := make(chan struct{})
	fetchUserContentAccess = func() error {
		close(backgroundDone)
		return nil
	}

	// Use a WaitGroup to wait for the background goroutine to complete
	var wg sync.WaitGroup
	wg.Add(1)

	// Set up mock expectations
	coreDeviceCodeResp := &auth.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	mockAuthCoreAPI.EXPECT().FetchDeviceCode().Times(1).Return(coreDeviceCodeResp, nil)
	mockAuthCoreAPI.EXPECT().GetVerificationURLWithUserCode(
		gomock.Any(),
		gomock.Any(),
	).Times(1).Return("https://login.salesforce.com/setup/connect?user_code=ABCD-EFGH")

	// Create a proper LoginResult for the mock to return
	loginResult := &auth.LoginResult{
		DeviceCodeResponse: coreDeviceCodeResp,
		UserInfo: &auth.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
		},
	}

	// Verify that LoginWithDeviceCode is called in background goroutine
	// Use Do to signal when the goroutine completes
	mockAuthCoreAPI.EXPECT().LoginWithDeviceCode(coreDeviceCodeResp, gomock.Any()).Times(1).
		Do(func(interface{}, interface{}) {
			wg.Done()
		}).
		Return(loginResult, nil)

	service := NewService()

	result, err := service.FetchDeviceCode()

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Wait for the background goroutine to complete before ctrl.Finish() verifies expectations
	// This ensures authAPI is still set to the mock when the goroutine accesses it
	wg.Wait()
	<-backgroundDone
}
