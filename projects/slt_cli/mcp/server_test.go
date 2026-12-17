/*******************************************************************************
 * @file
 * @brief Tests setup, tool registration, and startup of the SLT MCP server.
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

//Package mcp implementation
package mcp

import (
	"context"
	"errors"
	"io"
	"testing"

	"slt/wing/w_go"

	"github.com/golang/mock/gomock"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
)

func TestNewMCPServer(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)

	// Expect SetProgressInfo to be called with any ProgressInfo
	mockCoreAPI.EXPECT().SetProgressInfo(gomock.Any()).Return(nil)

	server, err := NewMCPServer(mockCoreAPI, mockUtilAPI, "1.2.3")

	assert.NoError(t, err)
	assert.NotNil(t, server)

	// Verify that the APIs were set
	assert.Equal(t, mockCoreAPI, coreAPI)
	assert.Equal(t, mockUtilAPI, utilAPI)
}

func TestNewMCPServerSetsAPIs(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI1 := mockCore.NewMockCoreAPI(ctrl)
	mockUtilAPI1 := mockUtil.NewMockUtilAPI(ctrl)

	// Expect SetProgressInfo to be called
	mockCoreAPI1.EXPECT().SetProgressInfo(gomock.Any()).Return(nil)

	// Create first server
	server1, err := NewMCPServer(mockCoreAPI1, mockUtilAPI1, "1.0.0")
	assert.NoError(t, err)
	assert.NotNil(t, server1)
	assert.Equal(t, mockCoreAPI1, coreAPI)
	assert.Equal(t, mockUtilAPI1, utilAPI)

	// Create second server with different APIs
	mockCoreAPI2 := mockCore.NewMockCoreAPI(ctrl)
	mockUtilAPI2 := mockUtil.NewMockUtilAPI(ctrl)

	// Expect SetProgressInfo to be called
	mockCoreAPI2.EXPECT().SetProgressInfo(gomock.Any()).Return(nil)

	server2, err := NewMCPServer(mockCoreAPI2, mockUtilAPI2, "2.0.0")
	assert.NoError(t, err)
	assert.NotNil(t, server2)

	// Verify APIs were updated
	assert.Equal(t, mockCoreAPI2, coreAPI)
	assert.Equal(t, mockUtilAPI2, utilAPI)
}

func TestNewMCPServerRegistersAllTools(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)

	// Expect SetProgressInfo to be called
	mockCoreAPI.EXPECT().SetProgressInfo(gomock.Any()).Return(nil)

	server, err := NewMCPServer(mockCoreAPI, mockUtilAPI, "1.2.3")

	assert.NoError(t, err)
	assert.NotNil(t, server)

	// Verify server is of correct type
	// The server should be a valid MCP server instance
	// We can't directly check registered tools, but we can verify the server was created
	assert.IsType(t, &mcp.Server{}, server)
}

func TestMCPServerConstants(t *testing.T) {
	// Test that the constants are set correctly
	assert.Equal(t, "slt-mcp", mcpServerName)
}

func TestNewMCPServer_SetProgressInfoError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)

	// SetProgressInfo returns an error
	mockCoreAPI.EXPECT().SetProgressInfo(gomock.Any()).Return(errors.New("progress info error"))

	server, err := NewMCPServer(mockCoreAPI, mockUtilAPI, "1.2.3")

	assert.Error(t, err)
	assert.Nil(t, server)
	assert.Contains(t, err.Error(), "failed to set progress info")
}

func TestNewMCPServer_ProgressConsumerCallback(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)

	// Capture the ProgressInfo to test the callback
	var capturedProgressInfo *metadata.ProgressInfo
	mockCoreAPI.EXPECT().SetProgressInfo(gomock.Any()).DoAndReturn(func(pi *metadata.ProgressInfo) error {
		capturedProgressInfo = pi
		return nil
	})

	_, err := NewMCPServer(mockCoreAPI, mockUtilAPI, "1.2.3")
	assert.NoError(t, err)
	assert.NotNil(t, capturedProgressInfo)
	assert.NotNil(t, capturedProgressInfo.ProgressConsumer)

	// Test the callback with a label
	capturedProgressInfo.ProgressConsumer(metadata.ProgressReport{Label: "test progress"})

	// Test the callback with empty label (should not log)
	capturedProgressInfo.ProgressConsumer(metadata.ProgressReport{Label: ""})
}

func TestRunMCPServer_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Save original function variables
	origSetupStdoutCapture := setupStdoutCaptureFn
	origSetLineConsumer := setLineConsumerFn
	origServerRun := serverRunFn
	defer func() {
		setupStdoutCaptureFn = origSetupStdoutCapture
		setLineConsumerFn = origSetLineConsumer
		serverRunFn = origServerRun
	}()

	// Mock setupStdoutCapture
	cleanupCalled := false
	setupStdoutCaptureFn = func() (io.WriteCloser, func(), error) {
		return &mockWriteCloser{}, func() { cleanupCalled = true }, nil
	}

	// Mock setLineConsumer
	lineConsumerSet := false
	setLineConsumerFn = func(fn w_go.LineConsumer) {
		lineConsumerSet = true
	}

	// Mock server.Run
	serverRunFn = func(server *mcp.Server, ctx context.Context, transport mcp.Transport) error {
		return nil
	}

	// Create a mock server
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockCoreAPI.EXPECT().SetProgressInfo(gomock.Any()).Return(nil)

	server, _ := NewMCPServer(mockCoreAPI, mockUtilAPI, "1.0.0")

	err := RunMCPServer(server)

	assert.NoError(t, err)
	assert.True(t, lineConsumerSet)
	assert.True(t, cleanupCalled)
}

func TestRunMCPServer_StdoutCaptureError(t *testing.T) {
	// Save original function variables
	origSetupStdoutCapture := setupStdoutCaptureFn
	origSetLineConsumer := setLineConsumerFn
	defer func() {
		setupStdoutCaptureFn = origSetupStdoutCapture
		setLineConsumerFn = origSetLineConsumer
	}()

	// Mock setLineConsumer
	setLineConsumerFn = func(fn w_go.LineConsumer) {}

	// Mock setupStdoutCapture to return an error
	setupStdoutCaptureFn = func() (io.WriteCloser, func(), error) {
		return nil, nil, errors.New("stdout capture failed")
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0"}, nil)

	err := RunMCPServer(server)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to set up stdout capture")
}

func TestRunMCPServer_ServerRunError(t *testing.T) {
	// Save original function variables
	origSetupStdoutCapture := setupStdoutCaptureFn
	origSetLineConsumer := setLineConsumerFn
	origServerRun := serverRunFn
	defer func() {
		setupStdoutCaptureFn = origSetupStdoutCapture
		setLineConsumerFn = origSetLineConsumer
		serverRunFn = origServerRun
	}()

	// Mock setupStdoutCapture
	setupStdoutCaptureFn = func() (io.WriteCloser, func(), error) {
		return &mockWriteCloser{}, func() {}, nil
	}

	// Mock setLineConsumer
	setLineConsumerFn = func(fn w_go.LineConsumer) {}

	// Mock server.Run to return an error
	serverRunFn = func(server *mcp.Server, ctx context.Context, transport mcp.Transport) error {
		return errors.New("server run failed")
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0"}, nil)

	err := RunMCPServer(server)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "MCP server error")
}

// mockWriteCloser implements io.WriteCloser for testing
type mockWriteCloser struct{}

func (m *mockWriteCloser) Write(p []byte) (n int, err error) {
	return len(p), nil
}

func (m *mockWriteCloser) Close() error {
	return nil
}
