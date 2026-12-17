/*******************************************************************************
 * @file
 * @brief Tests dispatch of MCP tool requests to SLT core operations.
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
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
)

func TestSetCoreAPI(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	SetCoreAPI(mockCoreAPI)

	// Verify it was set by checking if we can use it
	assert.NotNil(t, coreAPI)
}

func TestSetUtilAPI(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	SetUtilAPI(mockUtilAPI)

	// Verify it was set by checking if we can use it
	assert.NotNil(t, utilAPI)
}

func TestHandleSLT_UnknownCommand(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	SetCoreAPI(mockCoreAPI)

	req := &mcp.CallToolRequest{}
	input := SLTInput{
		Command: "unknown",
	}

	_, _, err := handleSLT(context.Background(), req, input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown command: unknown")
}

func TestHandleSLT_Dispatch(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	SetCoreAPI(mockCoreAPI)

	// Test that dispatch routes to correct handlers
	testCases := []struct {
		name    string
		command string
		input   SLTInput
		setup   func()
	}{
		{
			name:    "list command",
			command: "list",
			input:   SLTInput{Command: "list"},
			setup: func() {
				mockCoreAPI.EXPECT().List(gomock.Any()).Return("result", nil)
			},
		},
		{
			name:    "locate command",
			command: "locate",
			input:   SLTInput{Command: "locate"},
			setup: func() {
				mockCoreAPI.EXPECT().Locate(gomock.Any()).Return("result", nil)
			},
		},
		{
			name:    "running command",
			command: "running",
			input:   SLTInput{Command: "running"},
			setup: func() {
				mockCoreAPI.EXPECT().Running(gomock.Any()).Return([]metadata.RunningPackage{}, nil)
			},
		},
		{
			name:    "install command",
			command: "install",
			input:   SLTInput{Command: "install", Refs: []string{"pkg/1.0.0"}},
			setup: func() {
				mockCoreAPI.EXPECT().Install(gomock.Any()).Return("result", nil)
			},
		},
		{
			name:    "uninstall command",
			command: "uninstall",
			input:   SLTInput{Command: "uninstall", Refs: []string{"pkg/1.0.0"}},
			setup: func() {
				mockCoreAPI.EXPECT().Uninstall(gomock.Any()).Return("result", nil)
			},
		},
		{
			name:    "launch list min command",
			command: "launch",
			input:   SLTInput{Command: "launch", LaunchList: true, ListMin: true},
			setup: func() {
				mockCoreAPI.EXPECT().Launch(gomock.Any()).Return("a,b", nil)
			},
		},
		{
			name:    "launch list command",
			command: "launch",
			input:   SLTInput{Command: "launch", LaunchList: true},
			setup: func() {
				mockCoreAPI.EXPECT().Launch(gomock.Any()).Return("[]", nil)
			},
		},
		{
			name:    "launch command",
			command: "launch",
			input:   SLTInput{Command: "launch", LaunchID: "my-app"},
			setup: func() {
				mockCoreAPI.EXPECT().Launch(gomock.Any()).Return("result", nil)
			},
		},
		{
			name:    "update command",
			command: "update",
			input:   SLTInput{Command: "update", IDs: []string{"pkg"}},
			setup: func() {
				mockCoreAPI.EXPECT().Update(gomock.Any()).Return([]metadata.UpdatePkg{}, nil)
			},
		},
		{
			name:    "download command",
			command: "download",
			input:   SLTInput{Command: "download", Package: "pkg/1.0.0", FileName: "file.json"},
			setup: func() {
				mockCoreAPI.EXPECT().DownloadMetadata(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
					assertDownloadArgs(t, args, []string{"pkg/1.0.0"}, "file.json")
					return "result", nil
				})
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.setup()
			req := &mcp.CallToolRequest{}
			_, _, err := handleSLT(context.Background(), req, tc.input)
			assert.NoError(t, err)
		})
	}
}

func TestHandleList(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	SetCoreAPI(mockCoreAPI)
	SetUtilAPI(mockUtilAPI)

	testCases := []struct {
		name     string
		input    SLTInput
		mockFunc func()
		expected string
		wantErr  bool
	}{
		{
			name: "Basic list with IDs",
			input: SLTInput{
				Command: "list",
				IDs:     []string{"pkg1", "pkg2"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().List(gomock.Any()).Return("result", nil)
			},
			expected: "result",
			wantErr:  false,
		},
		{
			name: "List with package IDs flag",
			input: SLTInput{
				Command:    "list",
				PackageIDs: true,
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().List(gomock.Any()).Return("result", nil)
			},
			expected: "result",
			wantErr:  false,
		},
		{
			name: "List with all options",
			input: SLTInput{
				Command:       "list",
				IDs:           []string{"pkg1"},
				FileName:      "test.slt",
				Deps:          true,
				ListVersions:  true,
				FilterVersion: "1.0.0",
				Engine:        "conan",
				Settings:      "settings.ini",
			},
			mockFunc: func() {
				mockUtilAPI.EXPECT().LoadSettings("settings.ini").Return(map[string]string{"key": "value"}, nil)
				mockCoreAPI.EXPECT().List(gomock.Any()).Return("result", nil)
			},
			expected: "result",
			wantErr:  false,
		},
		{
			name: "List with settings load error",
			input: SLTInput{
				Command:  "list",
				Settings: "settings.ini",
			},
			mockFunc: func() {
				mockUtilAPI.EXPECT().LoadSettings("settings.ini").Return(nil, errors.New("load error"))
			},
			wantErr: true,
		},
		{
			name: "List with core API error",
			input: SLTInput{
				Command: "list",
				IDs:     []string{"pkg1"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().List(gomock.Any()).Return("", errors.New("core error"))
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockFunc()
			_, output, err := handleList(context.Background(), tc.input)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, output.Result)
			}
		})
	}
}

func TestHandleInstall(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	SetCoreAPI(mockCoreAPI)
	SetUtilAPI(mockUtilAPI)

	testCases := []struct {
		name     string
		input    SLTInput
		mockFunc func()
		expected string
		wantErr  bool
	}{
		{
			name: "Basic install with refs",
			input: SLTInput{
				Command: "install",
				Refs:    []string{"pkg1/1.0.0"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Install(gomock.Any()).Return("installed", nil)
			},
			expected: "installed",
			wantErr:  false,
		},
		{
			name: "Install with all options",
			input: SLTInput{
				Command:      "install",
				Refs:         []string{"pkg1/1.0.0"},
				FileName:     "recipe.slt",
				Engine:       "conan",
				NoLock:       true,
				Force:        true,
				CheckUpdates: true,
				Settings:     "settings.ini",
			},
			mockFunc: func() {
				mockUtilAPI.EXPECT().LoadSettings("settings.ini").Return(map[string]string{"key": "value"}, nil)
				mockCoreAPI.EXPECT().Install(gomock.Any()).Return("installed", nil)
			},
			expected: "installed",
			wantErr:  false,
		},
		{
			name: "Install with settings load error",
			input: SLTInput{
				Command:  "install",
				Settings: "settings.ini",
			},
			mockFunc: func() {
				mockUtilAPI.EXPECT().LoadSettings("settings.ini").Return(nil, errors.New("load error"))
			},
			wantErr: true,
		},
		{
			name: "Install with core API error",
			input: SLTInput{
				Command: "install",
				Refs:    []string{"pkg1/1.0.0"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Install(gomock.Any()).Return("", errors.New("install error"))
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockFunc()
			_, output, err := handleInstall(context.Background(), tc.input)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, output.Result)
			}
		})
	}
}

func TestHandleUninstall(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	SetCoreAPI(mockCoreAPI)

	testCases := []struct {
		name     string
		input    SLTInput
		mockFunc func()
		expected string
		wantErr  bool
	}{
		{
			name: "Basic uninstall",
			input: SLTInput{
				Command: "uninstall",
				Refs:    []string{"pkg1/1.0.0"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Uninstall(gomock.Any()).Return("uninstalled", nil)
			},
			expected: "uninstalled",
			wantErr:  false,
		},
		{
			name: "Uninstall with force",
			input: SLTInput{
				Command: "uninstall",
				Refs:    []string{"pkg1/1.0.0"},
				Force:   true,
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Uninstall(gomock.Any()).Return("uninstalled", nil)
			},
			expected: "uninstalled",
			wantErr:  false,
		},
		{
			name: "Uninstall with skip running check",
			input: SLTInput{
				Command:          "uninstall",
				Refs:             []string{"pkg1/1.0.0"},
				SkipRunningCheck: true,
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Uninstall(gomock.Any()).Return("uninstalled", nil)
			},
			expected: "uninstalled",
			wantErr:  false,
		},
		{
			name: "Uninstall with error",
			input: SLTInput{
				Command: "uninstall",
				Refs:    []string{"pkg1/1.0.0"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Uninstall(gomock.Any()).Return("", errors.New("uninstall error"))
			},
			wantErr: true,
		},
		{
			name: "Uninstall without refs returns error",
			input: SLTInput{
				Command: "uninstall",
			},
			mockFunc: func() {},
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockFunc()
			_, output, err := handleUninstall(context.Background(), tc.input)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, output.Result)
			}
		})
	}
}

func TestHandleLaunch(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	SetCoreAPI(mockCoreAPI)

	testCases := []struct {
		name     string
		input    SLTInput
		mockFunc func()
		expected string
		wantErr  bool
	}{
		{
			name: "Basic launch",
			input: SLTInput{
				Command:  "launch",
				LaunchID: "app1",
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Launch(gomock.Any()).Return("launched", nil)
			},
			expected: "launched",
			wantErr:  false,
		},
		{
			name: "Launch with package ID and args",
			input: SLTInput{
				Command:   "launch",
				LaunchID:  "app1",
				PackageID: "pkg1/1.0.0",
				Args:      []string{"arg1", "arg2"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Launch(gomock.Any()).Return("launched", nil)
			},
			expected: "launched",
			wantErr:  false,
		},
		{
			name: "Launch with error",
			input: SLTInput{
				Command:  "launch",
				LaunchID: "app1",
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Launch(gomock.Any()).Return("", errors.New("launch error"))
			},
			wantErr: true,
		},
		{
			name: "Launch list min",
			input: SLTInput{
				Command:    "launch",
				LaunchList: true,
				ListMin:    true,
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Launch(gomock.Any()).Return(`a,b`, nil)
			},
			expected: `a,b`,
			wantErr:  false,
		},
		{
			name: "Launch list",
			input: SLTInput{
				Command:    "launch",
				LaunchList: true,
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Launch(gomock.Any()).Return(`[{"launchId":"a"}]`, nil)
			},
			expected: `[{"launchId":"a"}]`,
			wantErr:  false,
		},
		{
			name: "Launch without launchId returns error",
			input: SLTInput{
				Command: "launch",
			},
			mockFunc: func() {},
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockFunc()
			_, output, err := handleLaunch(context.Background(), tc.input)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, output.Result)
			}
		})
	}
}

func TestHandleLocate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	SetCoreAPI(mockCoreAPI)

	testCases := []struct {
		name     string
		input    SLTInput
		mockFunc func()
		expected string
		wantErr  bool
	}{
		{
			name: "Basic locate",
			input: SLTInput{
				Command: "locate",
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Locate(gomock.Any()).Return("located", nil)
			},
			expected: "located",
			wantErr:  false,
		},
		{
			name: "Locate with IDs",
			input: SLTInput{
				Command: "locate",
				IDs:     []string{"pkg1", "pkg2"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Locate(gomock.Any()).Return("located", nil)
			},
			expected: "located",
			wantErr:  false,
		},
		{
			name: "Locate with all options",
			input: SLTInput{
				Command:      "locate",
				IDs:          []string{"pkg1"},
				All:          true,
				SlconfFile:   "test.slconf",
				IgnoreSlconf: false,
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Locate(gomock.Any()).Return("located", nil)
			},
			expected: "located",
			wantErr:  false,
		},
		{
			name: "Locate with ignore slconf",
			input: SLTInput{
				Command:      "locate",
				IgnoreSlconf: true,
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Locate(gomock.Any()).Return("located", nil)
			},
			expected: "located",
			wantErr:  false,
		},
		{
			name: "Locate with error",
			input: SLTInput{
				Command: "locate",
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Locate(gomock.Any()).Return("", errors.New("locate error"))
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockFunc()
			_, output, err := handleLocate(context.Background(), tc.input)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, output.Result)
			}
		})
	}
}

func TestHandleUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	SetCoreAPI(mockCoreAPI)

	testCases := []struct {
		name     string
		input    SLTInput
		mockFunc func()
		expected string
		wantErr  bool
	}{
		{
			name: "Update with IDs",
			input: SLTInput{
				Command: "update",
				IDs:     []string{"pkg1"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Update(gomock.Any()).Return([]metadata.UpdatePkg{}, nil)
			},
			expected: "[]",
			wantErr:  false,
		},
		{
			name: "Update with all options",
			input: SLTInput{
				Command:          "update",
				IDs:              []string{"pkg1"},
				List:             true,
				All:              true,
				Path:             "/path/to/pkg",
				NoCleanup:        true,
				SkipRunningCheck: true,
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Update(gomock.Any()).Return([]metadata.UpdatePkg{}, nil)
			},
			expected: "[]",
			wantErr:  false,
		},
		{
			name: "Update with packages returned",
			input: SLTInput{
				Command: "update",
				IDs:     []string{"pkg1"},
			},
			mockFunc: func() {
				originalPkg := &metadata.LocalPackage{
					Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				}
				updatedPkg := &metadata.LocalPackage{
					Package: metadata.Package{Id: "pkg1", Version: "2.0.0"},
				}
				pkgs := []metadata.UpdatePkg{
					{OriginalPkg: originalPkg, UpdatedPkg: updatedPkg},
				}
				mockCoreAPI.EXPECT().Update(gomock.Any()).Return(pkgs, nil)
			},
			expected: "pkg1",
			wantErr:  false,
		},
		{
			name: "Update with error",
			input: SLTInput{
				Command: "update",
				IDs:     []string{"pkg1"},
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Update(gomock.Any()).Return(nil, errors.New("update error"))
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockFunc()
			_, output, err := handleUpdate(context.Background(), tc.input)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// For JSON output, we check it contains expected content
				assert.Contains(t, output.Result, tc.expected)
			}
		})
	}
}

// assertDownloadArgs checks the args handleDownload builds for Core. The
// installer type now comes from the manifest, so engine and check-updates are
// no longer part of the download contract even when the input carries them.
func assertDownloadArgs(t *testing.T, args commands.Args, refs []string, fileName string) {
	t.Helper()
	assert.Equal(t, refs, args[metadata.ArgRefs])
	assert.Equal(t, fileName, args[metadata.ArgFileName])
	assert.NotContains(t, args, metadata.ArgEngine)
	assert.NotContains(t, args, metadata.ArgCheckUpdates)
}

func TestHandleDownload(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	SetCoreAPI(mockCoreAPI)

	testCases := []struct {
		name     string
		input    SLTInput
		mockFunc func()
		expected string
		wantErr  bool
	}{
		{
			name: "Basic download",
			input: SLTInput{
				Command:  "download",
				Package:  "pkg1/1.0.0",
				FileName: "path/to/file",
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().DownloadMetadata(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
					assertDownloadArgs(t, args, []string{"pkg1/1.0.0"}, "path/to/file")
					return "downloaded", nil
				})
			},
			expected: "downloaded",
			wantErr:  false,
		},
		{
			name: "Download with engine and check updates",
			input: SLTInput{
				Command:      "download",
				Package:      "pkg1/1.0.0",
				FileName:     "path/to/file",
				Engine:       "conan",
				CheckUpdates: true,
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().DownloadMetadata(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
					assertDownloadArgs(t, args, []string{"pkg1/1.0.0"}, "path/to/file")
					return "downloaded", nil
				})
			},
			expected: "downloaded",
			wantErr:  false,
		},
		{
			name: "Download with error",
			input: SLTInput{
				Command:  "download",
				Package:  "pkg1/1.0.0",
				FileName: "path/to/file",
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().DownloadMetadata(gomock.Any()).Return("", errors.New("download error"))
			},
			wantErr: true,
		},
		{
			name: "Download with refs",
			input: SLTInput{
				Command:  "download",
				Refs:     []string{"pkgA/1.0.0", "pkgB/2.0.0"},
				FileName: "path/to/file",
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().DownloadMetadata(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
					assertDownloadArgs(t, args, []string{"pkgA/1.0.0", "pkgB/2.0.0"}, "path/to/file")
					return "downloaded", nil
				})
			},
			expected: "downloaded",
			wantErr:  false,
		},
		{
			name: "Download without package returns error",
			input: SLTInput{
				Command:  "download",
				FileName: "path/to/file",
			},
			mockFunc: func() {},
			wantErr:  true,
		},
		{
			name: "Download without fileName returns error",
			input: SLTInput{
				Command: "download",
				Package: "pkg1/1.0.0",
			},
			mockFunc: func() {},
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockFunc()
			_, output, err := handleDownload(context.Background(), tc.input)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, output.Result)
			}
		})
	}
}

func TestHandleRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	SetCoreAPI(mockCoreAPI)

	testCases := []struct {
		name     string
		input    SLTInput
		mockFunc func()
		expected string
		wantErr  bool
	}{
		{
			name: "Running with empty refs",
			input: SLTInput{
				Command: "running",
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Running(gomock.Any()).Return([]metadata.RunningPackage{}, nil)
			},
			expected: "[]",
			wantErr:  false,
		},
		{
			name: "Running with refs",
			input: SLTInput{
				Command: "running",
				Refs:    []string{"pkg1/1.0.0"},
			},
			mockFunc: func() {
				pkgs := []metadata.RunningPackage{
					{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkg1", Version: "1.0.0"}}},
				}
				mockCoreAPI.EXPECT().Running(gomock.Any()).Return(pkgs, nil)
			},
			expected: "pkg1",
			wantErr:  false,
		},
		{
			name: "Running with error",
			input: SLTInput{
				Command: "running",
			},
			mockFunc: func() {
				mockCoreAPI.EXPECT().Running(gomock.Any()).Return(nil, errors.New("running error"))
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockFunc()
			_, output, err := handleRunning(context.Background(), tc.input)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// For JSON output, we check it contains expected content
				assert.Contains(t, output.Result, tc.expected)
			}
		})
	}
}
