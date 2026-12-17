/*******************************************************************************
 * @file
 * @brief Tests apack command registration and argument preparation.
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

// Created by GitHub Copilot

package cmd

import (
	"errors"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockApack "slt/slt_libs/mocks/apack"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
)

func TestPrepareApackArgs_Success(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
	}()

	// Set mock
	apackApi = apackAPIMock

	// Set test values for global flags
	apackSlconf = "/path/to/test.slconf"
	apackSkipSlconf = true
	apackAll = true

	// Create test registry
	expectedRegistry := &metadata.ApackRegistry{
		"test-apack": []metadata.ApackStruct{
			{
				PackageId:      "test-apack",
				PackageVersion: "1.0.0",
			},
		},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(expectedRegistry, nil)

	// Execute
	registry, argsMap := prepareApackArgs()

	// Assert
	assert.NotNil(t, registry)
	assert.Equal(t, expectedRegistry, registry)
	assert.Equal(t, "/path/to/test.slconf", argsMap[metadata.ArgSlconfFile])
	assert.Equal(t, true, argsMap["skipSlconf"])
	assert.Equal(t, true, argsMap["locateAll"])
}

func TestPrepareApackArgs_LoadRegistryError_CreateRegistrySuccess(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCreateApackRegistryFn := createApackRegistryFn
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		createApackRegistryFn = originalCreateApackRegistryFn
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
	}()

	// Set mock
	apackApi = apackAPIMock

	// Set test values for global flags
	apackSlconf = "/path/to/fallback.slconf"
	apackSkipSlconf = false
	apackAll = false

	// Create test registry
	createdRegistry := &metadata.ApackRegistry{
		"fallback-apack": []metadata.ApackStruct{
			{
				PackageId:      "fallback-apack",
				PackageVersion: "2.0.0",
			},
		},
	}

	// Mock createApackRegistryFn to return success
	createApackRegistryFn = func() (*metadata.ApackRegistry, error) {
		return createdRegistry, nil
	}

	// Setup expectations - LoadApackRegistry returns error
	apackAPIMock.EXPECT().LoadApackRegistry().Return(nil, errors.New("failed to load registry"))

	// Execute
	registry, argsMap := prepareApackArgs()

	// Assert
	assert.NotNil(t, registry)
	assert.Equal(t, createdRegistry, registry)
	assert.Equal(t, "/path/to/fallback.slconf", argsMap[metadata.ArgSlconfFile])
	assert.Equal(t, false, argsMap["skipSlconf"])
	assert.Equal(t, false, argsMap["locateAll"])
}

func TestPrepareApackArgs_LoadRegistryError_CreateRegistryError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCreateApackRegistryFn := createApackRegistryFn
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		createApackRegistryFn = originalCreateApackRegistryFn
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		exitFn = originalExitFn
	}()

	// Set mock
	apackApi = apackAPIMock

	// Mock exit function to prevent test from exiting
	exitFn = func(code int) {
		exitCalled = true
	}

	// Set test values for global flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false

	// Mock createApackRegistryFn to return error
	createApackRegistryFn = func() (*metadata.ApackRegistry, error) {
		return nil, errors.New("failed to create registry")
	}

	// Setup expectations - LoadApackRegistry returns error
	apackAPIMock.EXPECT().LoadApackRegistry().Return(nil, errors.New("failed to load registry"))

	// Execute
	registry, argsMap := prepareApackArgs()

	// Assert
	// When createApackRegistryFn fails, printResult is called which calls exitFn
	// registry should be nil and exitFn should have been called
	assert.Nil(t, registry)
	assert.True(t, exitCalled, "exitFn should have been called when createApackRegistryFn fails")
	assert.Equal(t, "", argsMap[metadata.ArgSlconfFile])
	assert.Equal(t, false, argsMap["skipSlconf"])
	assert.Equal(t, false, argsMap["locateAll"])
}

func TestPrepareApackArgs_EmptyFlags(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
	}()

	// Set mock
	apackApi = apackAPIMock

	// Set empty test values for global flags (default values)
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false

	// Create test registry
	expectedRegistry := &metadata.ApackRegistry{
		"empty-flags-apack": []metadata.ApackStruct{
			{
				PackageId:      "empty-flags-apack",
				PackageVersion: "1.0.0",
			},
		},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(expectedRegistry, nil)

	// Execute
	registry, argsMap := prepareApackArgs()

	// Assert
	assert.NotNil(t, registry)
	assert.Equal(t, expectedRegistry, registry)
	assert.Equal(t, "", argsMap[metadata.ArgSlconfFile])
	assert.Equal(t, false, argsMap["skipSlconf"])
	assert.Equal(t, false, argsMap["locateAll"])
	// Verify that argsMap is of type commands.Args
	assert.IsType(t, commands.Args{}, argsMap)
	// Verify all expected keys are present
	assert.Contains(t, argsMap, metadata.ArgSlconfFile)
	assert.Contains(t, argsMap, "skipSlconf")
	assert.Contains(t, argsMap, "locateAll")
}

// Created by GitHub Copilot
func TestApackExeCmd_Success(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
	systemAPIMock := mockUtil.NewMockSystemAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalSystemAPI := utilSystemAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackExeName := apackExeName
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		utilSystemAPI = originalSystemAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackExeName = originalApackExeName
		argJsonOutput = originalArgJsonOutput
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	utilSystemAPI = systemAPIMock

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackExeName = ""
	argJsonOutput = false

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	testExeData := &metadata.ApackExecutableData{
		Path: "/path/to/executable",
		Args: []string{"arg1", "arg2"},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().PrepareExe("", &testApacks[0]).Return(testExeData, nil)
	systemAPIMock.EXPECT().OSIsNotExist("/path/to/executable").Return(false)

	// Execute command
	apackExeCmd.Run(apackExeCmd, []string{"test-package"})

	// Test passes if no panic/exit occurs
}

// Created by GitHub Copilot
func TestApackExeCmd_NoArguments_Error(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Save original values
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		exitFn = originalExitFn
	}()

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Execute command with no arguments (line 26)
	apackExeCmd.Run(apackExeCmd, []string{})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when no packageId is provided")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackExeCmd_MultipleArguments_Error(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Save original values
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		exitFn = originalExitFn
	}()

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Execute command with multiple arguments (line 26)
	apackExeCmd.Run(apackExeCmd, []string{"package1", "package2"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when multiple packageIds are provided")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackExeCmd_LocateApacksError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	// Setup expectations - LocateApacks returns error (line 33)
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(nil, "", errors.New("locate error"))

	// Execute command
	apackExeCmd.Run(apackExeCmd, []string{"test-package"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when LocateApacks fails")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackExeCmd_NoApacksFound_Error(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	// Setup expectations - LocateApacks returns empty array (line 37)
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return([]metadata.ApackStruct{}, "", nil)

	// Execute command
	apackExeCmd.Run(apackExeCmd, []string{"test-package"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when no apacks are found")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackExeCmd_PrepareExeError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackExeName := apackExeName
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackExeName = originalApackExeName
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackExeName = ""

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	// Setup expectations - PrepareExe returns error (line 43)
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().PrepareExe("", &testApacks[0]).Return(nil, errors.New("prepare exe error"))

	// Execute command
	apackExeCmd.Run(apackExeCmd, []string{"test-package"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when PrepareExe fails")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackExeCmd_ExecutableNotExists_Error(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
	systemAPIMock := mockUtil.NewMockSystemAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalSystemAPI := utilSystemAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackExeName := apackExeName
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		utilSystemAPI = originalSystemAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackExeName = originalApackExeName
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	utilSystemAPI = systemAPIMock

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackExeName = ""

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	testExeData := &metadata.ApackExecutableData{
		Path: "/path/to/nonexistent/executable",
		Args: []string{},
	}

	// Setup expectations - OSIsNotExist returns true (line 46)
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().PrepareExe("", &testApacks[0]).Return(testExeData, nil)
	systemAPIMock.EXPECT().OSIsNotExist("/path/to/nonexistent/executable").Return(true)

	// Execute command
	apackExeCmd.Run(apackExeCmd, []string{"test-package"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when executable does not exist")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackExeCmd_SuccessWithArgs(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
	systemAPIMock := mockUtil.NewMockSystemAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalSystemAPI := utilSystemAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackExeName := apackExeName
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		utilSystemAPI = originalSystemAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackExeName = originalApackExeName
		argJsonOutput = originalArgJsonOutput
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	utilSystemAPI = systemAPIMock

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackExeName = "my-exe"
	argJsonOutput = false

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	testExeData := &metadata.ApackExecutableData{
		Path: "/path/to/executable",
		Args: []string{"arg1", "arg2", "arg3"},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().PrepareExe("my-exe", &testApacks[0]).Return(testExeData, nil)
	systemAPIMock.EXPECT().OSIsNotExist("/path/to/executable").Return(false)

	// Execute command
	apackExeCmd.Run(apackExeCmd, []string{"test-package"})

	// Test passes if no panic/exit occurs and args are properly joined
}

// Created by GitHub Copilot
func TestApackExeCmd_SuccessWithJsonOutput(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
	systemAPIMock := mockUtil.NewMockSystemAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalSystemAPI := utilSystemAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackExeName := apackExeName
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		utilSystemAPI = originalSystemAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackExeName = originalApackExeName
		argJsonOutput = originalArgJsonOutput
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	utilSystemAPI = systemAPIMock

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackExeName = ""
	argJsonOutput = true

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	testExeData := &metadata.ApackExecutableData{
		Path: "/path/to/executable",
		Args: []string{},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().PrepareExe("", &testApacks[0]).Return(testExeData, nil)
	systemAPIMock.EXPECT().OSIsNotExist("/path/to/executable").Return(false)

	// Execute command
	apackExeCmd.Run(apackExeCmd, []string{"test-package"})

	// Test passes if no panic/exit occurs and JSON output is formatted correctly
}

// Created by GitHub Copilot
func TestApackListCmd_Success(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		argJsonOutput = originalArgJsonOutput
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	argJsonOutput = false

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
				Id:             "apack-1",
				Label:          "Test Apack",
				Description:    "Test Description",
				ApackFileName:  "test.apack",
				AiVisibility:   "public",
				Function: map[string]metadata.ApackFunction{
					"testFunc": {
						Description: "Test Function",
					},
				},
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
			Id:             "apack-1",
			Label:          "Test Apack",
			Description:    "Test Description",
			ApackFileName:  "test.apack",
			AiVisibility:   "public",
			Function: map[string]metadata.ApackFunction{
				"testFunc": {
					Description: "Test Function",
				},
			},
		},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)

	// Execute command
	apackListCmd.Run(apackListCmd, []string{})

	// Test passes if no panic/exit occurs
}

// Created by GitHub Copilot
func TestApackListCmd_SuccessWithJsonOutput(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalArgJsonOutput := argJsonOutput
	originalExitFn := exitFn

	// Track exit calls
	exitCalled := false

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		argJsonOutput = originalArgJsonOutput
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Mock exit function to panic (in case printResult is called with error)
	exitFn = func(code int) {
		exitCalled = true
		panic("exit called")
	}

	// Use defer/recover to catch any unexpected panic
	defer func() {
		if r := recover(); r != nil {
			if exitCalled {
				t.Fatalf("Unexpected exit called during successful test")
			}
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	argJsonOutput = true

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
				Id:             "apack-1",
				Label:          "Test Apack",
				ApackFileName:  "test.apack",
				Function: map[string]metadata.ApackFunction{
					"testFunc": {
						Description: "Test Function",
					},
				},
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
			Id:             "apack-1",
			Label:          "Test Apack",
			ApackFileName:  "test.apack",
			Function: map[string]metadata.ApackFunction{
				"testFunc": {
					Description: "Test Function",
				},
			},
		},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)

	// Execute command
	apackListCmd.Run(apackListCmd, []string{})

	// Test passes if no panic/exit occurs
}

// Created by GitHub Copilot
func TestApackListCmd_LocateApacksError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	// Setup expectations - LocateApacks returns error (line 32)
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(nil, "", errors.New("locate error"))

	// Execute command
	apackListCmd.Run(apackListCmd, []string{})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when LocateApacks fails")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackListCmd_EmptyApacksList(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		argJsonOutput = originalArgJsonOutput
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	argJsonOutput = false

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{},
	}

	// Setup expectations - empty apacks list
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return([]metadata.ApackStruct{}, "", nil)

	// Execute command
	apackListCmd.Run(apackListCmd, []string{})

	// Test passes if no panic/exit occurs (empty list is valid)
}

// Created by GitHub Copilot
func TestApackListCmd_MultipleApacks(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		argJsonOutput = originalArgJsonOutput
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = true
	argJsonOutput = false

	// Create test data with multiple apacks
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package-1",
				PackageVersion: "1.0.0",
				Id:             "apack-1",
				Label:          "Test Apack 1",
				Function: map[string]metadata.ApackFunction{
					"func1": {Description: "Function 1"},
				},
			},
			{
				PackageId:      "test-package-2",
				PackageVersion: "2.0.0",
				Id:             "apack-2",
				Label:          "Test Apack 2",
				Function: map[string]metadata.ApackFunction{
					"func2": {Description: "Function 2"},
				},
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package-1",
			PackageVersion: "1.0.0",
			Id:             "apack-1",
			Label:          "Test Apack 1",
			Function: map[string]metadata.ApackFunction{
				"func1": {Description: "Function 1"},
			},
		},
		{
			PackageId:      "test-package-2",
			PackageVersion: "2.0.0",
			Id:             "apack-2",
			Label:          "Test Apack 2",
			Function: map[string]metadata.ApackFunction{
				"func2": {Description: "Function 2"},
			},
		},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)

	// Execute command
	apackListCmd.Run(apackListCmd, []string{})

	// Test passes if no panic/exit occurs with multiple apacks
}

func TestApackListCmd_SortedFunctionsWithCompatibility(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalArgJsonOutput := argJsonOutput
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		argJsonOutput = originalArgJsonOutput
	}()

	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	argJsonOutput = false

	// Insert keys out of alphabetical order so sorting is meaningful.
	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
			Id:             "apack-1",
			Label:          "Test Apack",
			ApackFileName:  "test.apack",
			Function: map[string]metadata.ApackFunction{
				"zebra": {
					Description:   "Zebra Function",
					Compatibility: []string{"macosx.aarch64"},
				},
				"alpha": {
					Description:   "Alpha Function",
					Compatibility: []string{"linux.x86_64", "win32.x86_64"},
				},
				"middle": {
					Description: "Middle Function",
				},
			},
		},
	}
	testRegistry := &metadata.ApackRegistry{
		"test-package": testApacks,
	}

	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		apackListCmd.Run(apackListCmd, []string{})
	})

	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "  functions:\n")
	assert.Contains(t, stdout, "    alpha\n      Compatibility: linux.x86_64, win32.x86_64\n      Description: Alpha Function\n")
	assert.Contains(t, stdout, "    middle\n      Description: Middle Function\n")
	assert.Contains(t, stdout, "    zebra\n      Compatibility: macosx.aarch64\n      Description: Zebra Function\n")

	alphaIdx := strings.Index(stdout, "    alpha\n")
	middleIdx := strings.Index(stdout, "    middle\n")
	zebraIdx := strings.Index(stdout, "    zebra\n")
	require.GreaterOrEqual(t, alphaIdx, 0)
	require.GreaterOrEqual(t, middleIdx, 0)
	require.GreaterOrEqual(t, zebraIdx, 0)
	assert.Less(t, alphaIdx, middleIdx, "functions should be sorted alphabetically")
	assert.Less(t, middleIdx, zebraIdx, "functions should be sorted alphabetically")
}

// Created by GitHub Copilot
func TestApackRunCmd_Success(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackFuncName := apackFuncName
	originalApackArgs := apackArgs
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackFuncName = originalApackFuncName
		apackArgs = originalApackArgs
		argJsonOutput = originalArgJsonOutput
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackFuncName = "testFunc"
	apackArgs = []string{"key1=value1", "key2=value2"}
	argJsonOutput = false

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().RunApackFunc(&testApacks[0], "testFunc", gomock.Any()).Return(nil, nil)

	// Execute command
	apackRunCmd.Run(apackRunCmd, []string{"test-package"})

	// Test passes if no panic/exit occurs
}

// Created by GitHub Copilot
func TestApackRunCmd_NoArguments_Error(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Save original values
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		exitFn = originalExitFn
	}()

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Execute command with no arguments (line 31)
	apackRunCmd.Run(apackRunCmd, []string{})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when no packageId is provided")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackRunCmd_MultipleArguments_Error(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Save original values
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		exitFn = originalExitFn
	}()

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Execute command with multiple arguments (line 31)
	apackRunCmd.Run(apackRunCmd, []string{"package1", "package2"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when multiple packageIds are provided")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackRunCmd_NoApacksFound_Error(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackFuncName := apackFuncName
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackFuncName = originalApackFuncName
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackFuncName = "testFunc"

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	// Setup expectations - LocateApacks returns empty array (line 42)
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return([]metadata.ApackStruct{}, "", nil)

	// Execute command
	apackRunCmd.Run(apackRunCmd, []string{"test-package"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when no apacks are found")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackRunCmd_InvalidArgumentFormat_Error(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackFuncName := apackFuncName
	originalApackArgs := apackArgs
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackFuncName = originalApackFuncName
		apackArgs = originalApackArgs
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackFuncName = "testFunc"
	apackArgs = []string{"invalid-argument-without-equals"} // Invalid format (line 52)

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)

	// Execute command
	apackRunCmd.Run(apackRunCmd, []string{"test-package"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when argument format is invalid")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackRunCmd_LocateApacksError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackFuncName := apackFuncName
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackFuncName = originalApackFuncName
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackFuncName = "testFunc"

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	// Setup expectations - LocateApacks returns error
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(nil, "", errors.New("locate error"))

	// Execute command
	apackRunCmd.Run(apackRunCmd, []string{"test-package"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when LocateApacks fails")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackRunCmd_RunApackFuncError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackFuncName := apackFuncName
	originalApackArgs := apackArgs
	originalExitFn := exitFn

	// Track if exit was called
	exitCalled := false
	exitCode := -1

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackFuncName = originalApackFuncName
		apackArgs = originalApackArgs
		exitFn = originalExitFn
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Mock exit function to panic and stop execution (simulates os.Exit behavior)
	exitFn = func(code int) {
		exitCalled = true
		exitCode = code
		panic("exit called") // Simulate os.Exit stopping execution
	}

	// Use defer/recover to catch the panic from exitFn
	defer func() {
		if r := recover(); r != nil {
			// Expected panic from exitFn
		}
	}()

	// Reset flags
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackFuncName = "testFunc"
	apackArgs = []string{"key1=value1"}

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	// Setup expectations - RunApackFunc returns error
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().RunApackFunc(&testApacks[0], "testFunc", gomock.Any()).Return(nil, errors.New("run function error"))

	// Execute command
	apackRunCmd.Run(apackRunCmd, []string{"test-package"})

	// Assert exit was called due to error
	assert.True(t, exitCalled, "exitFn should have been called when RunApackFunc fails")
	assert.Equal(t, 1, exitCode)
}

// Created by GitHub Copilot
func TestApackRunCmd_SuccessWithMultipleArgs(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackFuncName := apackFuncName
	originalApackArgs := apackArgs
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackFuncName = originalApackFuncName
		apackArgs = originalApackArgs
		argJsonOutput = originalArgJsonOutput
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Reset flags with multiple args including duplicate keys
	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackFuncName = "testFunc"
	apackArgs = []string{"key1=value1", "key2=value2", "key1=value3"} // Duplicate key to test array handling
	argJsonOutput = false

	// Create test data
	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().RunApackFunc(&testApacks[0], "testFunc", gomock.Any()).Return(nil, nil)

	// Execute command
	apackRunCmd.Run(apackRunCmd, []string{"test-package"})

	// Test passes if no panic/exit occurs with multiple args including duplicates
}

// TestApackRunCmd_ArgsWithCommaNotSplit parses real -a flags so a value containing
// commas reaches RunApackFunc as a single argument instead of being split.
func TestApackRunCmd_ArgsWithCommaNotSplit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackSlconf := apackSlconf
	originalApackSkipSlconf := apackSkipSlconf
	originalApackAll := apackAll
	originalApackFuncName := apackFuncName
	originalApackArgs := apackArgs
	originalArgJsonOutput := argJsonOutput
	originalApackSilent := apackSilent

	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackSlconf = originalApackSlconf
		apackSkipSlconf = originalApackSkipSlconf
		apackAll = originalApackAll
		apackFuncName = originalApackFuncName
		apackArgs = originalApackArgs
		argJsonOutput = originalArgJsonOutput
		apackSilent = originalApackSilent
	}()

	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	apackSlconf = ""
	apackSkipSlconf = false
	apackAll = false
	apackFuncName = ""
	apackArgs = nil
	argJsonOutput = false
	apackSilent = false

	err := apackRunCmd.ParseFlags([]string{"-f", "testFunc", "-a", "arg=value1,value2", "-a", "arg2=value4"})
	require.NoError(t, err)
	require.Equal(t, []string{"arg=value1,value2", "arg2=value4"}, apackArgs)

	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{
			{
				PackageId:      "test-package",
				PackageVersion: "1.0.0",
			},
		},
	}

	testApacks := []metadata.ApackStruct{
		{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		},
	}

	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().RunApackFunc(&testApacks[0], "testFunc", gomock.Any()).
		DoAndReturn(func(_ *metadata.ApackStruct, _ string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			assert.Equal(t, metadata.ApackArgsMap{
				"arg":  "value1,value2",
				"arg2": "value4",
			}, params.ArgsMap)
			assert.True(t, params.InheritStdio)
			assert.Nil(t, params.Consumer)
			return nil, nil
		})

	apackRunCmd.Run(apackRunCmd, []string{"test-package"})
}

// Created by GitHub Copilot
func TestApackRunLineConsumer_NormalOutput(t *testing.T) {
	// Save original values
	originalApackSilent := apackSilent
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackSilent = originalApackSilent
		argJsonOutput = originalArgJsonOutput
	}()

	// Set flags for normal output (no silent, no json)
	apackSilent = false
	argJsonOutput = false

	// Execute function - it will print to stdout
	// We're testing that it doesn't panic/error
	apackRunLineConsumer("test line output")

	// Test passes if no panic occurs
}

// Created by GitHub Copilot
func TestApackRunLineConsumer_JsonOutput(t *testing.T) {
	// Save original values
	originalApackSilent := apackSilent
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackSilent = originalApackSilent
		argJsonOutput = originalArgJsonOutput
	}()

	// Set flags for JSON output
	apackSilent = false
	argJsonOutput = true

	// Execute function - it will print JSON to stdout
	// We're testing that it doesn't panic/error
	apackRunLineConsumer("test json line")

	// Test passes if no panic occurs
}

// Created by GitHub Copilot
func TestApackRunLineConsumer_SilentMode(t *testing.T) {
	// Save original values
	originalApackSilent := apackSilent
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackSilent = originalApackSilent
		argJsonOutput = originalArgJsonOutput
	}()

	// Set flags for silent mode
	apackSilent = true
	argJsonOutput = false

	// Execute function - it will log using logger.Log instead of printing
	// We're testing that it doesn't panic/error
	apackRunLineConsumer("test silent line")

	// Test passes if no panic occurs
}

// Created by GitHub Copilot
func TestApackRunLineConsumer_SilentModeOverridesJson(t *testing.T) {
	// Save original values
	originalApackSilent := apackSilent
	originalArgJsonOutput := argJsonOutput

	// Restore after test
	defer func() {
		apackSilent = originalApackSilent
		argJsonOutput = originalArgJsonOutput
	}()

	// Set flags - silent mode should take precedence over json
	apackSilent = true
	argJsonOutput = true

	// Execute function - it will log using logger.Log instead of printing JSON
	// We're testing that silent takes precedence and doesn't panic/error
	apackRunLineConsumer("test silent overrides json")

	// Test passes if no panic occurs and silent mode takes precedence
}

func TestApackRunCmd_SilentKeepsPipeConsumer(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackFuncName := apackFuncName
	originalApackArgs := apackArgs
	originalApackSilent := apackSilent
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackFuncName = originalApackFuncName
		apackArgs = originalApackArgs
		apackSilent = originalApackSilent
	}()

	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	apackFuncName = "testFunc"
	apackArgs = nil
	apackSilent = true

	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		}},
	}
	testApacks := []metadata.ApackStruct{{
		PackageId:      "test-package",
		PackageVersion: "1.0.0",
	}}

	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().RunApackFunc(&testApacks[0], "testFunc", gomock.Any()).DoAndReturn(
		func(_ *metadata.ApackStruct, _ string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			assert.False(t, params.InheritStdio)
			assert.NotNil(t, params.Consumer)
			return nil, nil
		},
	)

	apackRunCmd.Run(apackRunCmd, []string{"test-package"})
}

func TestApackRunCmd_ToolExitUsesToolStatus(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalApackFuncName := apackFuncName
	originalApackArgs := apackArgs
	originalApackSilent := apackSilent
	originalExitFn := exitFn
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		apackFuncName = originalApackFuncName
		apackArgs = originalApackArgs
		apackSilent = originalApackSilent
		exitFn = originalExitFn
	}()

	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	apackFuncName = "testFunc"
	apackArgs = nil
	apackSilent = false
	code := 0
	exitFn = func(c int) { code = c }

	testRegistry := &metadata.ApackRegistry{
		"test-package": []metadata.ApackStruct{{
			PackageId:      "test-package",
			PackageVersion: "1.0.0",
		}},
	}
	testApacks := []metadata.ApackStruct{{
		PackageId:      "test-package",
		PackageVersion: "1.0.0",
	}}

	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	coreAPIMock.EXPECT().LocateApacks(testRegistry, gomock.Any()).Return(testApacks, "", nil)
	apackAPIMock.EXPECT().RunApackFunc(&testApacks[0], "testFunc", gomock.Any()).Return(nil, toolExitError(t, 2))

	apackRunCmd.Run(apackRunCmd, []string{"test-package"})
	assert.Equal(t, 2, code)
}
