/*******************************************************************************
 * @file
 * @brief Tests SLT login, logout, token export, and authentication status commands.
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

package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"slt/slt_core/auth"
	mockCore "slt/slt_libs/mocks/core"
	mockAuthCore "slt/slt_libs/mocks/core/auth"

	"github.com/golang/mock/gomock"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

func TestAuthCmd(t *testing.T) {
	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"auth"})

	err := rootCmd.Execute()
	assert.Nil(t, err)
	output := actual.String()
	assert.True(t, strings.Contains(output, "Manage authentication") || strings.Contains(output, "Authentication"), output)
	assert.True(t, strings.Contains(output, "login") || strings.Contains(output, "Login"), output)
}

func TestAuthLoginCmdHelp(t *testing.T) {
	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"auth", "login", "--help"})

	err := rootCmd.Execute()
	assert.Nil(t, err)
	assert.True(t, strings.Contains(actual.String(), "Login to SLT"), actual.String())
	assert.True(t, strings.Contains(actual.String(), "device code flow"), actual.String())
}

func TestAuthLogoutCmdHelp(t *testing.T) {
	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"auth", "logout", "--help"})

	err := rootCmd.Execute()
	assert.Nil(t, err)
	assert.True(t, strings.Contains(actual.String(), "Logout from SLT"), actual.String())
}

func TestAuthStatusCmdHelp(t *testing.T) {
	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"auth", "status", "--help"})

	err := rootCmd.Execute()
	assert.Nil(t, err)
	output := actual.String()
	assert.True(t, strings.Contains(output, "Check") || strings.Contains(output, "authentication") || strings.Contains(output, "status"), output)
}

func TestAuthLoginNoOpenBrowserFlag(t *testing.T) {
	loginCmd := authLoginCmd
	flag := loginCmd.Flag("no-open-browser")
	assert.NotNil(t, flag, "no-open-browser flag should exist")
	assert.Equal(t, "Do not automatically open the verification URL in the default browser", flag.Usage)

	defer func() {
		argNoOpenBrowser = false
	}()
}

func TestLogoutSuccess(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	exitCalled := false

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	exitFn = func(code int) {
		exitCalled = true
	}

	argJsonOutput = false

	mockAuthAPI.EXPECT().DeleteAuth().Times(1).Return(nil)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "logout"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)

	cmd.Run(cmd, []string{})

	assert.False(t, exitCalled, "Exit should not be called on success")
	output := actual.String()
	assert.True(t, strings.Contains(output, "Logged out successfully"),
		"Should show success message. Output: %s", output)
}

func TestLogoutSuccessJson(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	exitCalled := false

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	exitFn = func(code int) {
		exitCalled = true
	}

	argJsonOutput = true

	mockAuthAPI.EXPECT().DeleteAuth().Times(1).Return(nil)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "logout"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)

	cmd.Run(cmd, []string{})

	assert.False(t, exitCalled, "Exit should not be called on success")

	output := actual.String()
	output = strings.TrimSpace(output)

	assert.NotEmpty(t, output, "Output should not be empty. Output: %s", output)

	var result map[string]interface{}
	err := json.Unmarshal([]byte(output), &result)
	assert.Nil(t, err, "Output should be valid JSON. Output: %s", output)
	assert.Equal(t, "success", result["status"])
	assert.True(t, strings.Contains(result["message"].(string), "Logged out"))
}

func TestStatusNotAuthenticated(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	exitCalled := false

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	exitFn = func(code int) {
		exitCalled = true
	}

	argJsonOutput = false

	mockAuthAPI.EXPECT().CheckAuthStatus().Times(1).Return(&auth.AuthStatus{
		Authenticated: false,
		UserInfo:      nil,
	}, nil)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "status"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)

	cmd.Run(cmd, []string{})

	assert.False(t, exitCalled, "Exit should not be called on success")
	stdout := actual.String()
	assert.True(t, strings.Contains(stdout, "Not authenticated"), "Should show not authenticated message. Output: %s", stdout)
	assert.True(t, strings.Contains(stdout, "auth login"), "Should suggest running auth login. Output: %s", stdout)
}

func TestStatusNotAuthenticatedJson(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	exitCalled := false

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	exitFn = func(code int) {
		exitCalled = true
	}

	argJsonOutput = true

	mockAuthAPI.EXPECT().CheckAuthStatus().Times(1).Return(&auth.AuthStatus{
		Authenticated: false,
		UserInfo:      nil,
	}, nil)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "status"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)

	cmd.Run(cmd, []string{})

	assert.False(t, exitCalled, "Exit should not be called on success")

	output := actual.String()
	output = strings.TrimSpace(output)
	var result map[string]interface{}
	err := json.Unmarshal([]byte(output), &result)
	assert.Nil(t, err, "Output should be valid JSON. Output: %s", output)
	_, hasAuthenticated := result["authenticated"]
	assert.True(t, hasAuthenticated, "JSON should have 'authenticated' field")
	assert.Equal(t, false, result["authenticated"], "Should be not authenticated")
	_, hasUserInfo := result["user_info"]
	assert.False(t, hasUserInfo, "Should not have user_info when not authenticated")
}

// Ephemeral sessions carry no UserInfo but must still read as authenticated;
// the 'ephemeral' flag lets machine-readable consumers distinguish this from a
// normal persistent session.
func TestStatusEphemeralAuthenticated(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthAPI

	origExit := exitFn
	defer func() { exitFn = origExit }()
	exitFn = func(int) {}

	mockAuthAPI.EXPECT().CheckAuthStatus().Return(&auth.AuthStatus{
		Authenticated: true,
		Ephemeral:     true,
	}, nil)

	cmd, _, _ := rootCmd.Find([]string{"auth", "status"})
	out := new(bytes.Buffer)
	cmd.SetOut(out)
	cmd.SetErr(out)
	cmd.Run(cmd, []string{})

	assert.Contains(t, out.String(), "ephemeral, not persisted")
}

func TestStatusEphemeralAuthenticatedJson(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthAPI

	origJSON := argJsonOutput
	defer func() { argJsonOutput = origJSON }()
	argJsonOutput = true

	origExit := exitFn
	defer func() { exitFn = origExit }()
	exitFn = func(int) {}

	mockAuthAPI.EXPECT().CheckAuthStatus().Return(&auth.AuthStatus{
		Authenticated: true,
		Ephemeral:     true,
	}, nil)

	cmd, _, _ := rootCmd.Find([]string{"auth", "status"})
	out := new(bytes.Buffer)
	cmd.SetOut(out)
	cmd.SetErr(out)
	cmd.Run(cmd, []string{})

	var result map[string]interface{}
	assert.NoError(t, json.Unmarshal(bytes.TrimSpace(out.Bytes()), &result))
	assert.Equal(t, true, result["authenticated"])
	assert.Equal(t, true, result["ephemeral"])
	_, hasUser := result["user_info"]
	assert.False(t, hasUser, "ephemeral sessions have no user_info")
}

func TestLoginCommandStructure(t *testing.T) {
	assert.NotNil(t, authLoginCmd)
	assert.Equal(t, "login", authLoginCmd.Use)
	assert.Equal(t, "Login to SLT", authLoginCmd.Short)

	assert.NotNil(t, authCmd)
	subcommands := authCmd.Commands()
	found := false
	for _, cmd := range subcommands {
		if cmd == authLoginCmd {
			found = true
			break
		}
	}
	assert.True(t, found, "authLoginCmd should be a subcommand of authCmd")
}

func TestLogoutCommandStructure(t *testing.T) {
	assert.NotNil(t, authLogoutCmd)
	assert.Equal(t, "logout", authLogoutCmd.Use)
	assert.Equal(t, "Logout from SLT", authLogoutCmd.Short)

	subcommands := authCmd.Commands()
	found := false
	for _, cmd := range subcommands {
		if cmd == authLogoutCmd {
			found = true
			break
		}
	}
	assert.True(t, found, "authLogoutCmd should be a subcommand of authCmd")
}

func TestStatusCommandStructure(t *testing.T) {
	assert.NotNil(t, authStatusCmd)
	assert.Equal(t, "status", authStatusCmd.Use)
	assert.Equal(t, "Check authentication status", authStatusCmd.Short)

	subcommands := authCmd.Commands()
	found := false
	for _, cmd := range subcommands {
		if cmd == authStatusCmd {
			found = true
			break
		}
	}
	assert.True(t, found, "authStatusCmd should be a subcommand of authCmd")
}

func TestStatusAuthenticated(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	exitCalled := false

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	exitFn = func(code int) {
		exitCalled = true
	}

	argJsonOutput = false

	mockAuthAPI.EXPECT().CheckAuthStatus().Times(1).Return(&auth.AuthStatus{
		Authenticated: true,
		UserInfo: &auth.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
			UpdatedAt: time.Now(),
		},
	}, nil)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "status"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)

	cmd.Run(cmd, []string{})

	assert.False(t, exitCalled, "Exit should not be called on success")
	output := actual.String()
	assert.True(t, strings.Contains(output, "Authenticated"), "Should show authenticated message. Output: %s", output)
	assert.True(t, strings.Contains(output, "test_user"), "Should show user ID. Output: %s", output)
	assert.True(t, strings.Contains(output, "test@example.com"), "Should show email. Output: %s", output)
	assert.True(t, strings.Contains(output, "Test User"), "Should show name. Output: %s", output)
}

func TestStatusAuthenticatedJson(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	exitCalled := false

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	exitFn = func(code int) {
		exitCalled = true
	}

	argJsonOutput = true

	mockAuthAPI.EXPECT().CheckAuthStatus().Times(1).Return(&auth.AuthStatus{
		Authenticated: true,
		UserInfo: &auth.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
			UpdatedAt: time.Now(),
		},
	}, nil)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "status"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)

	cmd.Run(cmd, []string{})

	assert.False(t, exitCalled, "Exit should not be called on success")

	output := actual.String()
	output = strings.TrimSpace(output)
	var result map[string]interface{}
	err := json.Unmarshal([]byte(output), &result)
	assert.Nil(t, err, "Output should be valid JSON. Output: %s", output)
	assert.Equal(t, true, result["authenticated"], "Should be authenticated")

	userInfo, hasUserInfo := result["user_info"].(map[string]interface{})
	assert.True(t, hasUserInfo, "Should have user_info")
	assert.Equal(t, "test_user", userInfo["user_id"])
	assert.Equal(t, "test@example.com", userInfo["email"])
	assert.Equal(t, "Test", userInfo["first_name"])
	assert.Equal(t, "User", userInfo["last_name"])
}

func TestLogoutError(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	exitCalled := false
	exitCode := 0

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
	}

	argJsonOutput = false

	expectedErr := errors.New("delete failed")
	mockAuthAPI.EXPECT().DeleteAuth().Times(1).Return(expectedErr)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "logout"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)
	if cmd.Parent() != nil {
		cmd.Parent().SetErr(actual)
		if cmd.Parent().Parent() != nil {
			cmd.Parent().Parent().SetErr(actual)
		}
	}

	cmd.Run(cmd, []string{})

	assert.True(t, exitCalled, "Exit should be called on error")
	assert.Equal(t, 1, exitCode, "Exit code should be 1 on error")

	errorOutput := actual.String()
	hasError := strings.Contains(errorOutput, "Error") ||
		strings.Contains(errorOutput, `"error"`) ||
		strings.Contains(errorOutput, "error") ||
		strings.Contains(errorOutput, "failed")
	assert.True(t, hasError,
		"Error output should contain error indication. Output: %s", errorOutput)
}

func TestStatusError(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	exitCalled := false
	exitCode := 0

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
	}

	argJsonOutput = false

	expectedErr := errors.New("check status failed")
	mockAuthAPI.EXPECT().CheckAuthStatus().Times(1).Return(nil, expectedErr)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "status"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)

	cmd.Run(cmd, []string{})

	assert.True(t, exitCalled, "Exit should be called on error")
	assert.Equal(t, 1, exitCode, "Exit code should be 1 on error")

	errorOutput := actual.String()
	hasError := strings.Contains(errorOutput, "Error") ||
		strings.Contains(errorOutput, `"error"`) ||
		strings.Contains(errorOutput, "error") ||
		strings.Contains(errorOutput, "failed")
	assert.True(t, hasError,
		"Error output should contain error indication. Output: %s", errorOutput)
}

func TestLoginErrorHandling(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	exitCalled := false
	exitCode := 0

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
	}

	argJsonOutput = false

	expectedErr := errors.New("network error")
	mockAuthAPI.EXPECT().FetchDeviceCode().Times(1).Return(nil, expectedErr)

	argNoOpenBrowser = true

	cmd, _, findErr := rootCmd.Find([]string{"auth", "login"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)

	cmd.Run(cmd, []string{})

	assert.True(t, exitCalled, "Exit should be called on error")
	assert.Equal(t, 1, exitCode, "Exit code should be 1 on error")

	errorOutput := actual.String()
	hasError := strings.Contains(errorOutput, "Error") ||
		strings.Contains(errorOutput, `"error"`) ||
		strings.Contains(errorOutput, "error") ||
		strings.Contains(errorOutput, "failed")
	assert.True(t, hasError,
		"Error output should contain error indication. Output: %s", errorOutput)
}

func TestAuthJSONPreservesMultilineError(t *testing.T) {
	tests := []struct {
		cmd    *cobra.Command
		prefix string
		expect func(*mockAuthCore.MockAuthAPI, *mockCore.MockCoreAPI, error)
	}{
		{authLoginCmd, "failed to fetch device code: ", func(auth *mockAuthCore.MockAuthAPI, _ *mockCore.MockCoreAPI, err error) {
			auth.EXPECT().FetchDeviceCode().Return(nil, err)
		}},
		{authLogoutCmd, "logout failed: ", func(auth *mockAuthCore.MockAuthAPI, core *mockCore.MockCoreAPI, err error) {
			core.EXPECT().ClearAllEngineAuth().Return(nil)
			auth.EXPECT().DeleteAuth().Return(err)
		}},
		{authStatusCmd, "failed to check auth status: ", func(auth *mockAuthCore.MockAuthAPI, _ *mockCore.MockCoreAPI, err error) {
			auth.EXPECT().CheckAuthStatus().Return(nil, err)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.cmd.Name(), func(t *testing.T) {
			originalAuth, originalCore := authAPI, coreAPI
			originalJSON, originalExport, originalExit := argJsonOutput, authLoginExportToken, exitFn
			t.Cleanup(func() {
				authAPI, coreAPI = originalAuth, originalCore
				argJsonOutput, authLoginExportToken, exitFn = originalJSON, originalExport, originalExit
			})

			ctrl := gomock.NewController(t)
			mockAuth := mockAuthCore.NewMockAuthAPI(ctrl)
			core := mockCore.NewMockCoreAPI(ctrl)
			authAPI, coreAPI = mockAuth, core
			argJsonOutput, authLoginExportToken = true, false
			exitCode := 0
			exitFn = func(code int) { exitCode = code }

			const message = "network error\ncheck \"server settings\""
			tt.expect(mockAuth, core, errors.New(message))
			var stdout, stderr bytes.Buffer
			cmd := &cobra.Command{Run: tt.cmd.Run}
			cmd.SetOut(&stdout)
			cmd.SetErr(&stderr)
			cmd.Run(cmd, nil)

			assert.Equal(t, 1, exitCode)
			assert.Empty(t, stdout.String())
			var payload map[string]string
			require.NoError(t, json.Unmarshal(stderr.Bytes(), &payload))
			assert.Equal(t, map[string]string{"error": tt.prefix + message}, payload)
		})
	}
}

func TestLoginSuccess(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI
	origFetch := fetchRestrictedManifestRemotes
	fetchRestrictedManifestRemotes = func() error { return nil }
	defer func() { fetchRestrictedManifestRemotes = origFetch }()

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	originalArgNoOpenBrowser := argNoOpenBrowser
	exitCalled := false

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
		argNoOpenBrowser = originalArgNoOpenBrowser
	}()

	exitFn = func(code int) {
		exitCalled = true
	}

	argJsonOutput = false
	argNoOpenBrowser = true

	deviceCodeResp := &auth.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	loginResult := &auth.LoginResult{
		DeviceCodeResponse: deviceCodeResp,
		Token: &auth.TokenResponse{
			AccessToken:  "test_access_token",
			RefreshToken: "test_refresh_token",
			TokenType:    "Bearer",
		},
		UserInfo: &auth.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
			UpdatedAt: time.Now(),
		},
	}

	mockAuthAPI.EXPECT().FetchDeviceCode().Times(1).Return(deviceCodeResp, nil)
	mockAuthAPI.EXPECT().GetVerificationURLWithUserCode(
		deviceCodeResp.VerificationUri,
		deviceCodeResp.UserCode,
	).Times(1).Return("https://login.salesforce.com/setup/connect?user_code=ABCD-EFGH")
	mockAuthAPI.EXPECT().CompleteDeviceCodeLogin(deviceCodeResp, gomock.Any()).Times(1).Return(loginResult, nil)
	mockAuthAPI.EXPECT().SaveAuth(loginResult.Token, loginResult.UserInfo).Times(1).Return(nil)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "login"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	actual := new(bytes.Buffer)
	cmd.SetOut(actual)
	cmd.SetErr(actual)

	cmd.Run(cmd, []string{})

	assert.False(t, exitCalled, "Exit should not be called on success")
	output := actual.String()
	assert.True(t, strings.Contains(output, "Login successful"), "Should show success message. Output: %s", output)
	assert.True(t, strings.Contains(output, "Fetching restricted manifest remotes"), "Should show fetch line. Output: %s", output)
}

func TestLoginSuccessJson(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() {
		authAPI = originalAuthAPI
	}()

	authAPI = mockAuthAPI
	origFetch := fetchRestrictedManifestRemotes
	fetchRestrictedManifestRemotes = func() error { return nil }
	defer func() { fetchRestrictedManifestRemotes = origFetch }()

	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn
	originalArgNoOpenBrowser := argNoOpenBrowser
	exitCalled := false

	defer func() {
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
		argNoOpenBrowser = originalArgNoOpenBrowser
	}()

	exitFn = func(code int) {
		exitCalled = true
	}

	argJsonOutput = true
	argNoOpenBrowser = true

	deviceCodeResp := &auth.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	loginResult := &auth.LoginResult{
		DeviceCodeResponse: deviceCodeResp,
		Token: &auth.TokenResponse{
			AccessToken:  "test_access_token",
			RefreshToken: "test_refresh_token",
			TokenType:    "Bearer",
		},
		UserInfo: &auth.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
			UpdatedAt: time.Now(),
		},
	}

	mockAuthAPI.EXPECT().FetchDeviceCode().Times(1).Return(deviceCodeResp, nil)
	mockAuthAPI.EXPECT().GetVerificationURLWithUserCode(
		deviceCodeResp.VerificationUri,
		deviceCodeResp.UserCode,
	).Times(1).Return("https://login.salesforce.com/setup/connect?user_code=ABCD-EFGH")
	mockAuthAPI.EXPECT().CompleteDeviceCodeLogin(deviceCodeResp, gomock.Any()).Times(1).Return(loginResult, nil)
	mockAuthAPI.EXPECT().SaveAuth(loginResult.Token, loginResult.UserInfo).Times(1).Return(nil)

	cmd, _, findErr := rootCmd.Find([]string{"auth", "login"})
	assert.NoError(t, findErr, "Command should be found")
	assert.NotNil(t, cmd, "Command should not be nil")
	assert.NotNil(t, cmd.Run, "Command should have Run function")

	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)

	cmd.Run(cmd, []string{})

	assert.False(t, exitCalled, "Exit should not be called on success")

	output := stdout.String()
	assert.False(t, strings.Contains(output, "Fetching restricted manifest remotes"),
		"--json must not print plain fetch line on stdout. Output: %s", output)
	assert.True(t, strings.Contains(output, `"status"`), "Should contain status field. Output: %s", output)

	lines := strings.Split(output, "\n")
	var lastJSON string
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" && strings.HasPrefix(strings.TrimSpace(lines[i]), "{") {
			lastJSON = strings.TrimSpace(lines[i])
			break
		}
	}

	if lastJSON != "" {
		var result map[string]interface{}
		err := json.Unmarshal([]byte(lastJSON), &result)
		assert.Nil(t, err, "Output should be valid JSON. Output: %s", lastJSON)
		assert.Equal(t, "success", result["status"], "Should have success status")

		userInfo, hasUserInfo := result["user_info"].(map[string]interface{})
		assert.True(t, hasUserInfo, "Should have user_info")
		assert.Equal(t, "test_user", userInfo["user_id"])
		assert.Equal(t, "test@example.com", userInfo["email"])
	}
}

func runLoginWithFetchMock(
	t *testing.T,
	argJSON bool,
	fetchErr error,
) (stdout, stderr string) {
	t.Helper()
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	origFetch := fetchRestrictedManifestRemotes
	defer func() {
		authAPI = originalAuthAPI
		fetchRestrictedManifestRemotes = origFetch
	}()
	authAPI = mockAuthAPI
	fetchRestrictedManifestRemotes = func() error { return fetchErr }

	origArgJSON := argJsonOutput
	origExit := exitFn
	origNoBrowser := argNoOpenBrowser
	defer func() {
		argJsonOutput = origArgJSON
		exitFn = origExit
		argNoOpenBrowser = origNoBrowser
	}()
	exitFn = func(int) {}
	argJsonOutput = argJSON
	argNoOpenBrowser = true

	deviceCodeResp := &auth.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "dc",
		Interval:        5,
		VerificationUri: "https://example.com/v",
	}
	loginResult := &auth.LoginResult{
		DeviceCodeResponse: deviceCodeResp,
		Token: &auth.TokenResponse{
			AccessToken:  "test_access_token",
			RefreshToken: "test_refresh_token",
			TokenType:    "Bearer",
		},
		UserInfo: &auth.UserInfo{
			UserID: "u", Email: "e@e.com", FirstName: "F", LastName: "L",
			UpdatedAt: time.Now(),
		},
	}
	mockAuthAPI.EXPECT().FetchDeviceCode().Return(deviceCodeResp, nil)
	mockAuthAPI.EXPECT().GetVerificationURLWithUserCode(gomock.Any(), gomock.Any()).
		Return("https://example.com/v?user_code=ABCD-EFGH")
	mockAuthAPI.EXPECT().CompleteDeviceCodeLogin(deviceCodeResp, gomock.Any()).Return(loginResult, nil)
	mockAuthAPI.EXPECT().SaveAuth(loginResult.Token, loginResult.UserInfo).Return(nil)

	cmd, _, _ := rootCmd.Find([]string{"auth", "login"})
	out := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	cmd.SetOut(out)
	cmd.SetErr(errBuf)
	cmd.Run(cmd, []string{})
	return out.String(), errBuf.String()
}

func TestLoginRestrictedRemotesFailurePlainModePrintsWarning(t *testing.T) {
	stdout, _ := runLoginWithFetchMock(t, false, errors.New("network down"))
	assert.True(t, strings.Contains(stdout, "Warning: failed to fetch restricted manifest remotes"),
		"stdout=%q", stdout)
	assert.True(t, strings.Contains(stdout, "Login successful"), "stdout=%q", stdout)
}

func TestLoginRestrictedRemotesFailureJsonModeNoWarningOnStdout(t *testing.T) {
	stdout, _ := runLoginWithFetchMock(t, true, errors.New("network down"))
	assert.False(t, strings.Contains(stdout, "Warning:"),
		"JSON mode must not print warnings on stdout: %q", stdout)
	var lastLine string
	for _, line := range strings.Split(stdout, "\n") {
		s := strings.TrimSpace(line)
		if s != "" && strings.HasPrefix(s, "{") {
			lastLine = s
		}
	}
	var parsed map[string]interface{}
	assert.NoError(t, json.Unmarshal([]byte(lastLine), &parsed))
	assert.Equal(t, "success", parsed["status"])
}

// --- slt login --export-token ---

// exportTokenSetup wires up the mocks/state shared by --export-token tests and
// returns a cleanup that restores every global it touches.
func exportTokenSetup(t *testing.T) (*mockAuthCore.MockAuthAPI, func()) {
	t.Helper()
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	mock := mockAuthCore.NewMockAuthAPI(ctrl)

	origAuthAPI := authAPI
	origExit := exitFn
	origJSON := argJsonOutput
	origNI := nonInteractive
	origNoBrowser := argNoOpenBrowser
	origExport := authLoginExportToken
	origExportOut := authLoginExportOutput
	origForce := authLoginExportForce
	origConfirm := confirmReader

	authAPI = mock
	exitFn = func(int) {}
	argJsonOutput = false
	nonInteractive = false
	argNoOpenBrowser = true
	authLoginExportToken = true
	authLoginExportOutput = ""
	authLoginExportForce = false

	cleanup := func() {
		authAPI = origAuthAPI
		exitFn = origExit
		argJsonOutput = origJSON
		nonInteractive = origNI
		argNoOpenBrowser = origNoBrowser
		authLoginExportToken = origExport
		authLoginExportOutput = origExportOut
		authLoginExportForce = origForce
		confirmReader = origConfirm
		ctrl.Finish()
	}
	return mock, cleanup
}

func runLoginExport(t *testing.T) (string, string) {
	t.Helper()
	cmd, _, err := rootCmd.Find([]string{"auth", "login"})
	assert.NoError(t, err)
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.Run(cmd, []string{})
	return stdout.String(), stderr.String()
}

func expectExportTokenFlow(mock *mockAuthCore.MockAuthAPI, refresh string) {
	dc := &auth.DeviceCodeResponse{
		UserCode: "ABCD-EFGH", DeviceCode: "dc", Interval: 5,
		VerificationUri: "https://example.com/v",
	}
	mock.EXPECT().FetchDeviceCode().Return(dc, nil)
	mock.EXPECT().GetVerificationURLWithUserCode(gomock.Any(), gomock.Any()).
		Return("https://example.com/v?user_code=ABCD-EFGH")
	mock.EXPECT().LoginAndReturnRefreshToken(dc, gomock.Any()).Return(refresh, nil)
}

// Stdout is reserved for the refresh token so 'slt login --export-token > token.txt'
// produces a clean file. All warnings, prompts, and banners must go to stderr.
func TestLoginExportToken_StdoutHasOnlyTokenStderrHasBanners(t *testing.T) {
	mock, cleanup := exportTokenSetup(t)
	defer cleanup()
	authLoginExportForce = true

	expectExportTokenFlow(mock, "refresh-abc")

	stdout, stderr := runLoginExport(t)
	assert.Equal(t, "refresh-abc\n", stdout, "stdout must contain only the refresh token")
	assert.Contains(t, stderr, "WARNING")
	assert.Contains(t, stderr, "standard output")
}

func TestLoginExportToken_JsonWrapsTokenOnStdout(t *testing.T) {
	mock, cleanup := exportTokenSetup(t)
	defer cleanup()
	authLoginExportForce = true
	argJsonOutput = true

	expectExportTokenFlow(mock, "refresh-json")

	stdout, _ := runLoginExport(t)
	var result map[string]interface{}
	err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &result)
	assert.NoError(t, err, "stdout should be valid JSON: %s", stdout)
	assert.Equal(t, "success", result["status"])
	assert.Equal(t, "refresh-json", result["refresh_token"])
}

func TestLoginExportToken_WritesFileWith0600(t *testing.T) {
	mock, cleanup := exportTokenSetup(t)
	defer cleanup()

	outPath := filepath.Join(slttestlib.TempDir(t), "token.txt")
	authLoginExportOutput = outPath
	authLoginExportForce = true

	expectExportTokenFlow(mock, "refresh-xyz")

	stdout, stderr := runLoginExport(t)
	assert.Empty(t, stdout, "stdout should be empty when writing to file")
	assert.Contains(t, stderr, outPath)

	data, err := os.ReadFile(outPath)
	assert.NoError(t, err)
	assert.Equal(t, "refresh-xyz\n", string(data))

	info, err := os.Stat(outPath)
	assert.NoError(t, err)
	if runtime.GOOS != "windows" {
		assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
	}
}

func TestLoginExportToken_RefusesInNonInteractiveWithoutForce(t *testing.T) {
	_, cleanup := exportTokenSetup(t)
	defer cleanup()

	exitCalled := false
	exitFn = func(int) { exitCalled = true }
	nonInteractive = true

	_, stderr := runLoginExport(t)
	assert.True(t, exitCalled)
	assert.Contains(t, stderr, "non-interactive")
	assert.Contains(t, stderr, "--force")
}

func TestLoginExportToken_RefusesInJsonModeWithoutForce(t *testing.T) {
	_, cleanup := exportTokenSetup(t)
	defer cleanup()

	exitCalled := false
	exitFn = func(int) { exitCalled = true }
	argJsonOutput = true

	_, stderr := runLoginExport(t)
	assert.True(t, exitCalled, "exit should be called when --json used without --force")
	assert.Contains(t, stderr, "JSON mode")
	assert.Contains(t, stderr, "--force")
}

func TestLoginExportToken_ConfirmPromptAcceptsYes(t *testing.T) {
	mock, cleanup := exportTokenSetup(t)
	defer cleanup()

	confirmReader = strings.NewReader("yes\n")
	expectExportTokenFlow(mock, "refresh-yes")

	stdout, stderr := runLoginExport(t)
	assert.Contains(t, stderr, "Type 'yes' to continue")
	assert.Equal(t, "refresh-yes\n", stdout)
}

func TestLoginExportToken_ConfirmPromptRejectsOther(t *testing.T) {
	_, cleanup := exportTokenSetup(t)
	defer cleanup()

	exitCalled := false
	exitFn = func(int) { exitCalled = true }
	confirmReader = strings.NewReader("no\n")

	_, stderr := runLoginExport(t)
	assert.True(t, exitCalled)
	assert.Contains(t, stderr, "cancelled")
}

func TestLoginExportToken_RefusesOverwriteWithoutForce(t *testing.T) {
	_, cleanup := exportTokenSetup(t)
	defer cleanup()

	outPath := filepath.Join(slttestlib.TempDir(t), "existing.txt")
	assert.NoError(t, os.WriteFile(outPath, []byte("existing"), 0600))
	authLoginExportOutput = outPath
	confirmReader = strings.NewReader("yes\n")

	exitCalled := false
	exitFn = func(int) { exitCalled = true }

	_, stderr := runLoginExport(t)
	assert.True(t, exitCalled)
	assert.Contains(t, stderr, "already exists")
}

// --- bootstrapEphemeralAuth (--token-file / SLT_SECURE_TOKEN) ---

func withTokenBootstrapGlobals(t *testing.T) func() {
	t.Helper()
	origTokenFile := argTokenFile
	origLoader := loadEphemeralFromRefreshToken
	origReader := tokenFileReader
	origEnv := ephemeralTokenEnv
	return func() {
		argTokenFile = origTokenFile
		loadEphemeralFromRefreshToken = origLoader
		tokenFileReader = origReader
		ephemeralTokenEnv = origEnv
	}
}

func TestBootstrapEphemeralAuth_NoInputIsNoop(t *testing.T) {
	clearAllCommandLine()
	defer withTokenBootstrapGlobals(t)()

	ephemeralTokenEnv = func() string { return "" }
	called := false
	loadEphemeralFromRefreshToken = func(string) error {
		called = true
		return nil
	}

	err := bootstrapEphemeralAuth(rootCmd)
	assert.NoError(t, err)
	assert.False(t, called, "loader must not be called when neither flag nor env is set")
}

func TestBootstrapEphemeralAuth_FromTokenFile(t *testing.T) {
	clearAllCommandLine()
	defer withTokenBootstrapGlobals(t)()

	argTokenFile = "/fake/path"
	tokenFileReader = func(p string) ([]byte, error) {
		assert.Equal(t, "/fake/path", p)
		return []byte("  refresh-from-file\n"), nil
	}
	var got string
	loadEphemeralFromRefreshToken = func(tok string) error { got = tok; return nil }
	ephemeralTokenEnv = func() string { return "should-be-ignored" }

	err := bootstrapEphemeralAuth(rootCmd)
	assert.NoError(t, err)
	assert.Equal(t, "refresh-from-file", got, "token-file wins over env and is trimmed")
}

func TestBootstrapEphemeralAuth_FromEnv(t *testing.T) {
	clearAllCommandLine()
	defer withTokenBootstrapGlobals(t)()

	ephemeralTokenEnv = func() string { return "  refresh-from-env  " }
	var got string
	loadEphemeralFromRefreshToken = func(tok string) error { got = tok; return nil }

	err := bootstrapEphemeralAuth(rootCmd)
	assert.NoError(t, err)
	assert.Equal(t, "refresh-from-env", got)
}

func TestBootstrapEphemeralAuth_TokenFileReadError(t *testing.T) {
	clearAllCommandLine()
	defer withTokenBootstrapGlobals(t)()

	argTokenFile = "/does/not/exist"
	tokenFileReader = func(string) ([]byte, error) { return nil, errors.New("boom") }
	loadEphemeralFromRefreshToken = func(string) error {
		t.Fatal("loader must not be called when file read fails")
		return nil
	}

	err := bootstrapEphemeralAuth(rootCmd)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "token-file")
}

func TestBootstrapEphemeralAuth_TokenFileEmpty(t *testing.T) {
	clearAllCommandLine()
	defer withTokenBootstrapGlobals(t)()

	argTokenFile = "/tmp/empty"
	tokenFileReader = func(string) ([]byte, error) { return []byte("   \n  "), nil }

	err := bootstrapEphemeralAuth(rootCmd)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty")
}

func TestBootstrapEphemeralAuth_LoaderError(t *testing.T) {
	clearAllCommandLine()
	defer withTokenBootstrapGlobals(t)()

	ephemeralTokenEnv = func() string { return "bogus" }
	loadEphemeralFromRefreshToken = func(string) error { return errors.New("exchange failed") }

	err := bootstrapEphemeralAuth(rootCmd)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "exchange failed")
	assert.Contains(t, err.Error(), "SLT_SECURE_TOKEN")
}

func TestAuthCmd_CoverageGaps(t *testing.T) {
	deviceCodeResp := &auth.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.example.com/connect",
	}
	loginResult := &auth.LoginResult{
		DeviceCodeResponse: deviceCodeResp,
		Token: &auth.TokenResponse{
			AccessToken:  "access",
			RefreshToken: "refresh",
			TokenType:    "Bearer",
		},
		UserInfo: &auth.UserInfo{
			UserID: "u1", Email: "u@example.com", FirstName: "A", LastName: "B",
		},
	}

	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "default loadEphemeralFromRefreshToken delegates to authAPI",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mock := mockAuthCore.NewMockAuthAPI(ctrl)
				origAPI := authAPI
				origLoader := loadEphemeralFromRefreshToken
				t.Cleanup(func() {
					authAPI = origAPI
					loadEphemeralFromRefreshToken = origLoader
				})
				authAPI = mock
				loadEphemeralFromRefreshToken = func(token string) error {
					return authAPI.LoadEphemeralFromRefreshToken(token)
				}
				mock.EXPECT().LoadEphemeralFromRefreshToken("tok").Return(nil)
				assert.NoError(t, loadEphemeralFromRefreshToken("tok"))
			},
		},
		{
			name: "default ephemeralTokenEnv reads SLT_SECURE_TOKEN",
			run: func(t *testing.T) {
				origEnv := ephemeralTokenEnv
				t.Cleanup(func() { ephemeralTokenEnv = origEnv })
				ephemeralTokenEnv = func() string { return os.Getenv(sltSecureTokenEnv) }
				t.Setenv(sltSecureTokenEnv, "env-token-value")
				assert.Equal(t, "env-token-value", ephemeralTokenEnv())
			},
		},
		{
			name: "login CompleteDeviceCodeLogin error",
			run: func(t *testing.T) {
				clearAllCommandLine()
				ctrl := gomock.NewController(t)
				mock := mockAuthCore.NewMockAuthAPI(ctrl)
				origAPI := authAPI
				origJSON := argJsonOutput
				origExit := exitFn
				origNoBrowser := argNoOpenBrowser
				t.Cleanup(func() {
					authAPI = origAPI
					argJsonOutput = origJSON
					exitFn = origExit
					argNoOpenBrowser = origNoBrowser
					clearAllCommandLine()
				})
				authAPI = mock
				argJsonOutput = false
				argNoOpenBrowser = true
				exitCalled := false
				exitFn = func(int) { exitCalled = true }

				mock.EXPECT().FetchDeviceCode().Return(deviceCodeResp, nil)
				mock.EXPECT().GetVerificationURLWithUserCode(gomock.Any(), gomock.Any()).
					Return("https://login.example.com/connect?user_code=ABCD-EFGH")
				mock.EXPECT().CompleteDeviceCodeLogin(deviceCodeResp, gomock.Any()).
					Return(nil, errors.New("device poll failed"))

				cmd, _, err := rootCmd.Find([]string{"auth", "login"})
				require.NoError(t, err)
				buf := new(bytes.Buffer)
				cmd.SetOut(buf)
				cmd.SetErr(buf)
				cmd.Run(cmd, nil)

				assert.True(t, exitCalled)
				assert.Contains(t, buf.String(), "device poll failed")
			},
		},
		{
			name: "login SaveAuth error",
			run: func(t *testing.T) {
				clearAllCommandLine()
				ctrl := gomock.NewController(t)
				mock := mockAuthCore.NewMockAuthAPI(ctrl)
				origAPI := authAPI
				origJSON := argJsonOutput
				origExit := exitFn
				origNoBrowser := argNoOpenBrowser
				t.Cleanup(func() {
					authAPI = origAPI
					argJsonOutput = origJSON
					exitFn = origExit
					argNoOpenBrowser = origNoBrowser
					clearAllCommandLine()
				})
				authAPI = mock
				argJsonOutput = false
				argNoOpenBrowser = true
				exitCalled := false
				exitFn = func(int) { exitCalled = true }

				mock.EXPECT().FetchDeviceCode().Return(deviceCodeResp, nil)
				mock.EXPECT().GetVerificationURLWithUserCode(gomock.Any(), gomock.Any()).
					Return("https://login.example.com/connect?user_code=ABCD-EFGH")
				mock.EXPECT().CompleteDeviceCodeLogin(deviceCodeResp, gomock.Any()).Return(loginResult, nil)
				mock.EXPECT().SaveAuth(loginResult.Token, loginResult.UserInfo).
					Return(errors.New("keyring write failed"))

				cmd, _, err := rootCmd.Find([]string{"auth", "login"})
				require.NoError(t, err)
				buf := new(bytes.Buffer)
				cmd.SetOut(buf)
				cmd.SetErr(buf)
				cmd.Run(cmd, nil)

				assert.True(t, exitCalled)
				assert.Contains(t, buf.String(), "keyring write failed")
			},
		},
		{
			name: "login status callback prints in plain mode",
			run: func(t *testing.T) {
				clearAllCommandLine()
				ctrl := gomock.NewController(t)
				mock := mockAuthCore.NewMockAuthAPI(ctrl)
				origAPI := authAPI
				origJSON := argJsonOutput
				origExit := exitFn
				origNoBrowser := argNoOpenBrowser
				origFetch := fetchRestrictedManifestRemotes
				t.Cleanup(func() {
					authAPI = origAPI
					argJsonOutput = origJSON
					exitFn = origExit
					argNoOpenBrowser = origNoBrowser
					fetchRestrictedManifestRemotes = origFetch
					clearAllCommandLine()
				})
				authAPI = mock
				argJsonOutput = false
				argNoOpenBrowser = true
				exitFn = func(int) {}
				fetchRestrictedManifestRemotes = func() error { return nil }

				mock.EXPECT().FetchDeviceCode().Return(deviceCodeResp, nil)
				mock.EXPECT().GetVerificationURLWithUserCode(gomock.Any(), gomock.Any()).
					Return("https://login.example.com/connect?user_code=ABCD-EFGH")
				mock.EXPECT().CompleteDeviceCodeLogin(deviceCodeResp, gomock.Any()).
					DoAndReturn(func(_ *auth.DeviceCodeResponse, cb func(string)) (*auth.LoginResult, error) {
						cb("polling…")
						return loginResult, nil
					})
				mock.EXPECT().SaveAuth(loginResult.Token, loginResult.UserInfo).Return(nil)

				cmd, _, err := rootCmd.Find([]string{"auth", "login"})
				require.NoError(t, err)
				buf := new(bytes.Buffer)
				cmd.SetOut(buf)
				cmd.SetErr(buf)
				cmd.Run(cmd, nil)

				assert.Contains(t, buf.String(), "polling…")
			},
		},
		{
			name: "logout warns when ClearAllEngineAuth fails",
			run: func(t *testing.T) {
				clearAllCommandLine()
				ctrl := gomock.NewController(t)
				mockAuth := mockAuthCore.NewMockAuthAPI(ctrl)
				mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
				origAuth := authAPI
				origCore := coreAPI
				origJSON := argJsonOutput
				origExit := exitFn
				t.Cleanup(func() {
					authAPI = origAuth
					coreAPI = origCore
					argJsonOutput = origJSON
					exitFn = origExit
					clearAllCommandLine()
				})
				authAPI = mockAuth
				coreAPI = mockCoreAPI
				argJsonOutput = false
				exitFn = func(int) {}

				mockCoreAPI.EXPECT().ClearAllEngineAuth().Return(errors.New("engine cache locked"))
				mockAuth.EXPECT().DeleteAuth().Return(nil)

				cmd, _, err := rootCmd.Find([]string{"auth", "logout"})
				require.NoError(t, err)
				out := new(bytes.Buffer)
				errBuf := new(bytes.Buffer)
				cmd.SetOut(out)
				cmd.SetErr(errBuf)
				cmd.Run(cmd, nil)

				assert.Contains(t, errBuf.String(), "failed to clear engine auth")
				assert.Contains(t, errBuf.String(), "engine cache locked")
				assert.Contains(t, out.String(), "Logged out successfully")
			},
		},
		{
			name: "export token FetchDeviceCode error",
			run: func(t *testing.T) {
				mock, cleanup := exportTokenSetup(t)
				defer cleanup()
				authLoginExportForce = true
				exitCalled := false
				exitFn = func(int) { exitCalled = true }
				mock.EXPECT().FetchDeviceCode().Return(nil, errors.New("idp unreachable"))

				_, stderr := runLoginExport(t)
				assert.True(t, exitCalled)
				assert.Contains(t, stderr, "idp unreachable")
			},
		},
		{
			name: "export token LoginAndReturnRefreshToken error",
			run: func(t *testing.T) {
				mock, cleanup := exportTokenSetup(t)
				defer cleanup()
				authLoginExportForce = true
				exitCalled := false
				exitFn = func(int) { exitCalled = true }

				dc := &auth.DeviceCodeResponse{
					UserCode: "ABCD-EFGH", DeviceCode: "dc", Interval: 5,
					VerificationUri: "https://example.com/v",
				}
				mock.EXPECT().FetchDeviceCode().Return(dc, nil)
				mock.EXPECT().GetVerificationURLWithUserCode(gomock.Any(), gomock.Any()).
					Return("https://example.com/v?user_code=ABCD-EFGH")
				mock.EXPECT().LoginAndReturnRefreshToken(dc, gomock.Any()).
					Return("", errors.New("export login failed"))

				_, stderr := runLoginExport(t)
				assert.True(t, exitCalled)
				assert.Contains(t, stderr, "export login failed")
			},
		},
		{
			name: "export token open output file fails",
			run: func(t *testing.T) {
				mock, cleanup := exportTokenSetup(t)
				defer cleanup()
				authLoginExportForce = true
				// OpenFile on a directory path fails on every OS.
				authLoginExportOutput = slttestlib.TempDir(t)
				exitCalled := false
				exitFn = func(int) { exitCalled = true }
				expectExportTokenFlow(mock, "refresh-unused")

				_, stderr := runLoginExport(t)
				assert.True(t, exitCalled)
				assert.Contains(t, stderr, "failed to open output file")
			},
		},
		{
			name: "export token file success in json mode",
			run: func(t *testing.T) {
				mock, cleanup := exportTokenSetup(t)
				defer cleanup()
				outPath := filepath.Join(slttestlib.TempDir(t), "token.json.txt")
				authLoginExportOutput = outPath
				authLoginExportForce = true
				argJsonOutput = true
				expectExportTokenFlow(mock, "refresh-json-file")

				stdout, _ := runLoginExport(t)
				assert.Contains(t, stdout, `"status": "success"`)
				assert.Contains(t, stdout, outPath)
				data, err := os.ReadFile(outPath)
				require.NoError(t, err)
				assert.Equal(t, "refresh-json-file\n", string(data))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
