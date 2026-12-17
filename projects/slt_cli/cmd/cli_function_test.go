/*******************************************************************************
 * @file
 * @brief Tests preparation of apack CLI functions and resolution of ambiguous commands.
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

package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/golang/mock/gomock"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockApack "slt/slt_libs/mocks/apack"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
)

// Created by GitHub Copilot
func TestPrepareApackCommands_HappyPath(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
	utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalUtilAPI := utilAPI
	originalOsExecutableFunc := osExecutableFunc
	originalArgs := os.Args

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		utilAPI = originalUtilAPI
		osExecutableFunc = originalOsExecutableFunc
		os.Args = originalArgs

		// Clean up any added commands
		commands := rootCmd.Commands()
		for _, cmd := range commands {
			if cmd.Name() == "test-cli-cmd" {
				rootCmd.RemoveCommand(cmd)
			}
		}
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	utilAPI = utilAPIMock

	// Override os.Executable
	osExecutableFunc = func() (string, error) {
		return "/path/to/slt.exe", nil
	}

	// Set os.Args to simulate command line
	os.Args = []string{"slt", "test-cli-cmd"}

	// Create test data
	registry := metadata.ApackRegistry{
		"test-apack": []metadata.ApackStruct{
			{
				PackageId:      "test-apack",
				PackageVersion: "1.0.0",
				CliContribution: map[string]metadata.CliContribution{
					"test-cli-cmd": {
						Function:    "testFunction",
						Description: "Test CLI command",
					},
				},
			},
		},
	}

	apacks := registry["test-apack"]

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(&registry, nil)
	coreAPIMock.EXPECT().LocateApacks(&registry, commands.Args{
		metadata.ArgSlconfFile: "",
		"skipSlconf":           false,
		"locateAll":            false,
	}).Return(apacks, "", nil)

	// Execute
	err := prepareApackCommands()

	// Assert
	assert.NoError(t, err)

	// Verify command was added
	cmd, _, findErr := rootCmd.Find([]string{"test-cli-cmd"})
	assert.NoError(t, findErr)
	assert.NotNil(t, cmd)
	assert.Equal(t, "test-cli-cmd", cmd.Name())
	assert.Equal(t, "SLT Extension: Test CLI command", cmd.Short)
	assert.True(t, cmd.DisableFlagParsing)
}

// Created by GitHub Copilot
func TestPrepareApackCommands_WithSlconfFile(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalOsExecutableFunc := osExecutableFunc
	originalArgs := os.Args

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		osExecutableFunc = originalOsExecutableFunc
		os.Args = originalArgs

		// Clean up any added commands
		commands := rootCmd.Commands()
		for _, cmd := range commands {
			if cmd.Name() == "slconf-cmd" {
				rootCmd.RemoveCommand(cmd)
			}
		}
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Override os.Executable
	osExecutableFunc = func() (string, error) {
		return "/path/to/slt.exe", nil
	}

	// Set os.Args to simulate command line with --slconf
	os.Args = []string{"slt", "slconf-cmd", "--slconf", "test.slconf"}

	// Create test data
	registry := metadata.ApackRegistry{
		"slconf-apack": []metadata.ApackStruct{
			{
				PackageId:      "slconf-apack",
				PackageVersion: "2.0.0",
				CliContribution: map[string]metadata.CliContribution{
					"slconf-cmd": {
						Function:    "slconfFunction",
						Description: "Command from slconf file",
					},
				},
			},
		},
	}

	apacks := registry["slconf-apack"]

	// Setup expectations - LocateApacks returns slconfFile to trigger line 84
	apackAPIMock.EXPECT().LoadApackRegistry().Return(&registry, nil)
	coreAPIMock.EXPECT().LocateApacks(&registry,
		commands.Args{
			metadata.ArgSlconfFile: "test.slconf",
			"skipSlconf":           false,
			"locateAll":            false,
		}).Return(apacks, "test.slconf", nil)

	// Execute
	err := prepareApackCommands()

	// Assert
	assert.NoError(t, err)

	// Verify command was added via prepareCommandsSlConf
	cmd, _, findErr := rootCmd.Find([]string{"slconf-cmd"})
	assert.NoError(t, findErr)
	assert.NotNil(t, cmd)
	assert.Equal(t, "slconf-cmd", cmd.Name())
	assert.Equal(t, "SLT Extension: Command from slconf file", cmd.Short)
	assert.True(t, cmd.DisableFlagParsing)
}

// Created by GitHub Copilot
func TestPrepareApackCommands_AmbiguousCommand(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalOsExecutableFunc := osExecutableFunc
	originalArgs := os.Args
	originalAmbigiousHelp := ambigiousHelp.String()

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		osExecutableFunc = originalOsExecutableFunc
		os.Args = originalArgs
		ambigiousHelp.Reset()
		ambigiousHelp.WriteString(originalAmbigiousHelp)

		// Clean up any added commands
		commands := rootCmd.Commands()
		for _, cmd := range commands {
			if cmd.Name() == "ambiguous-cmd" {
				rootCmd.RemoveCommand(cmd)
			}
		}
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Override os.Executable
	osExecutableFunc = func() (string, error) {
		return "/path/to/slt.exe", nil
	}

	// Set os.Args to simulate command line
	os.Args = []string{"slt", "ambiguous-cmd"}

	// Create test data with multiple apacks providing the same command
	registry := metadata.ApackRegistry{
		"apack1": []metadata.ApackStruct{
			{
				PackageId:      "apack1",
				PackageVersion: "1.0.0",
				CliContribution: map[string]metadata.CliContribution{
					"ambiguous-cmd": {
						Function:    "function1",
						Description: "First implementation",
					},
				},
			},
		},
		"apack2": []metadata.ApackStruct{
			{
				PackageId:      "apack2",
				PackageVersion: "2.0.0",
				CliContribution: map[string]metadata.CliContribution{
					"ambiguous-cmd": {
						Function:    "function2",
						Description: "Second implementation",
					},
				},
			},
		},
	}

	// Combine apacks to simulate multiple providers
	apacks := append(registry["apack1"], registry["apack2"]...)

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(&registry, nil)
	coreAPIMock.EXPECT().LocateApacks(&registry, commands.Args{
		metadata.ArgSlconfFile: "",
		"skipSlconf":           false,
		"locateAll":            false,
	}).Return(apacks, "", nil)

	// Execute
	err := prepareApackCommands()

	// Assert
	assert.NoError(t, err)

	// Verify ambiguous command was added
	cmd, _, findErr := rootCmd.Find([]string{"ambiguous-cmd"})
	assert.NoError(t, findErr)
	assert.NotNil(t, cmd)
	assert.Equal(t, "ambiguous-cmd", cmd.Name())
	assert.Contains(t, cmd.Short, "[Ambiguous]")
	assert.Contains(t, cmd.Short, "apack1/1.0.0")
	assert.Contains(t, cmd.Short, "apack2/2.0.0")
	assert.True(t, cmd.DisableFlagParsing)

	// Verify ambigiousHelp was updated
	helpText := ambigiousHelp.String()
	assert.Contains(t, helpText, "apack1/1.0.0")
	assert.Contains(t, helpText, "apack2/2.0.0")
}

// Created by GitHub Copilot
func TestPrepareApackCommands_PrepareSltSpecificArgs(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalOsExecutableFunc := osExecutableFunc
	originalArgs := os.Args
	originalValueSltVerbose := valueSltVerbose

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		osExecutableFunc = originalOsExecutableFunc
		os.Args = originalArgs
		valueSltVerbose = originalValueSltVerbose

		// Clean up any added commands
		commands := rootCmd.Commands()
		for _, cmd := range commands {
			if cmd.Name() == "test-cmd" {
				rootCmd.RemoveCommand(cmd)
			}
		}
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock

	// Override os.Executable
	osExecutableFunc = func() (string, error) {
		return "/path/to/slt.exe", nil
	}

	// Set os.Args with --slconf to trigger prepareCommandsSlConf path
	os.Args = []string{"slt", "test-cmd", "--slconf", "custom.ini"}

	// Create test data with CLI contribution
	registry := metadata.ApackRegistry{
		"test-apack": []metadata.ApackStruct{
			{
				PackageId:      "test-apack",
				PackageVersion: "1.0.0",
				CliContribution: map[string]metadata.CliContribution{
					"test-cmd": {
						Function:    "testFunction",
						Description: "Test command for args filtering",
					},
				},
			},
		},
	}

	apacks := registry["test-apack"]

	// Setup expectations - return slconfFile to trigger prepareCommandsSlConf
	apackAPIMock.EXPECT().LoadApackRegistry().Return(&registry, nil)
	coreAPIMock.EXPECT().LocateApacks(&registry, commands.Args{
		metadata.ArgSlconfFile: "custom.ini",
		"skipSlconf":           false,
		"locateAll":            false,
	}).Return(apacks, "custom.ini", nil)

	// Setup apackApi.RunCliFunc to capture the ArgsString
	var capturedArgs []string
	var capturedParams *metadata.ApackParams
	apackAPIMock.EXPECT().RunCliFunc(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(cmdName string, apackStruct *metadata.ApackStruct, params *metadata.ApackParams) (interface{}, error) {
			// Capture the args that were passed after filtering
			capturedArgs = params.ArgsString
			capturedParams = params
			return nil, nil
		},
	)

	// Execute prepareApackCommands to add the command
	err := prepareApackCommands()
	assert.NoError(t, err)

	// Verify command was added
	cmd, _, findErr := rootCmd.Find([]string{"test-cmd"})
	assert.NoError(t, findErr)
	assert.NotNil(t, cmd)

	// Execute the command with SLT-specific args to trigger prepareSltSpecificArgs
	cmd.Run(cmd, []string{"--slt-verbose", "--slconf", "custom.ini", "--ignore-slconf", "arg1", "arg2"})

	// Verify prepareSltSpecificArgs filtered out SLT-specific arguments
	assert.NotNil(t, capturedArgs)
	assert.Equal(t, []string{"arg1", "arg2"}, capturedArgs)
	assert.NotContains(t, capturedArgs, "--slt-verbose")
	assert.NotContains(t, capturedArgs, "--slconf")
	assert.NotContains(t, capturedArgs, "custom.ini")
	assert.NotContains(t, capturedArgs, "--ignore-slconf")

	// Verify valueSltVerbose was set to true by prepareSltSpecificArgs
	assert.True(t, valueSltVerbose)
	assert.True(t, capturedParams.InheritStdio)
	assert.Nil(t, capturedParams.Consumer)
}

// Created by GitHub Copilot
func TestRootCmdHelpFunc_WithExtensibleCommands(t *testing.T) {
	// Save original values
	originalAddCliHelp := addCliHelp
	originalAmbigiousHelp := ambigiousHelp.String()
	originalOrigHelp := origHelp

	// Restore after test
	defer func() {
		addCliHelp = originalAddCliHelp
		ambigiousHelp.Reset()
		ambigiousHelp.WriteString(originalAmbigiousHelp)
		origHelp = originalOrigHelp
	}()

	// Setup test state
	addCliHelp = true
	ambigiousHelp.Reset()

	// Mock the original help function to write something identifiable
	origHelp = func(cmd *cobra.Command, args []string) {
		fmt.Println("Original help output")
	}

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Call the function
	rootCmdHelpFunc(rootCmd, []string{})

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify output contains expected sections
	assert.Contains(t, output, "Original help output")
	assert.Contains(t, output, "SLT extensions flags:")
	assert.Contains(t, output, "--slt-verbose")
	assert.Contains(t, output, "--slconf")
	assert.Contains(t, output, "--ignore-slconf")
}

// Created by GitHub Copilot
func TestRootCmdHelpFunc_WithAmbiguousCommands(t *testing.T) {
	// Save original values
	originalAddCliHelp := addCliHelp
	originalAmbigiousHelp := ambigiousHelp.String()
	originalOrigHelp := origHelp

	// Restore after test
	defer func() {
		addCliHelp = originalAddCliHelp
		ambigiousHelp.Reset()
		ambigiousHelp.WriteString(originalAmbigiousHelp)
		origHelp = originalOrigHelp
	}()

	// Setup test state - add ambiguous commands
	addCliHelp = false
	ambigiousHelp.Reset()
	ambigiousHelp.WriteString("  slt test-cmd was ambiguously defined by [pkg1/1.0.0 pkg2/2.0.0]\n")

	// Mock the original help function
	origHelp = func(cmd *cobra.Command, args []string) {
		fmt.Println("Original help output")
	}

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Call the function
	rootCmdHelpFunc(rootCmd, []string{})

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify output contains expected sections
	assert.Contains(t, output, "Original help output")
	assert.Contains(t, output, "Ambiguous Commands:")
	assert.Contains(t, output, "slt test-cmd was ambiguously defined by [pkg1/1.0.0 pkg2/2.0.0]")
	assert.Contains(t, output, ambigiousInfoSuffix)
}

// Created by GitHub Copilot
// This test verifies the fix for the mutation issue - suffix should not be duplicated
func TestRootCmdHelpFunc_NoSuffixDuplication(t *testing.T) {
	// Save original values
	originalAddCliHelp := addCliHelp
	originalAmbigiousHelp := ambigiousHelp.String()
	originalOrigHelp := origHelp

	// Restore after test
	defer func() {
		addCliHelp = originalAddCliHelp
		ambigiousHelp.Reset()
		ambigiousHelp.WriteString(originalAmbigiousHelp)
		origHelp = originalOrigHelp
	}()

	// Setup test state - ambiguous help already has suffix
	addCliHelp = false
	ambigiousHelp.Reset()
	ambigiousHelp.WriteString("  slt test-cmd was ambiguously defined by [pkg1/1.0.0]\n")
	ambigiousHelp.WriteString("  " + ambigiousInfoSuffix + "\n")

	// Mock the original help function
	origHelp = func(cmd *cobra.Command, args []string) {
		fmt.Println("Original help")
	}

	// Capture stdout and call help twice
	for i := 0; i < 2; i++ {
		oldStdout := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		rootCmdHelpFunc(rootCmd, []string{})

		w.Close()
		os.Stdout = oldStdout

		var buf bytes.Buffer
		io.Copy(&buf, r)
		output := buf.String()

		// Count occurrences of the suffix
		count := strings.Count(output, ambigiousInfoSuffix)
		assert.Equal(t, 1, count, "Suffix should appear exactly once, even on repeated calls (iteration %d)", i+1)
	}
}

// Created by GitHub Copilot
func TestRootCmdHelpFunc_OnlyForRootCommand(t *testing.T) {
	// Save original values
	originalAddCliHelp := addCliHelp
	originalOrigHelp := origHelp

	// Restore after test
	defer func() {
		addCliHelp = originalAddCliHelp
		origHelp = originalOrigHelp
	}()

	// Setup test state
	addCliHelp = true

	origHelpCalled := false
	origHelp = func(cmd *cobra.Command, args []string) {
		origHelpCalled = true
		fmt.Println("Original help")
	}

	// Create a subcommand (not root)
	subCmd := &cobra.Command{
		Use:   "subcommand",
		Short: "A subcommand",
	}

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Call help func with subcommand (not rootCmd)
	rootCmdHelpFunc(subCmd, []string{})

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify original help was called
	assert.True(t, origHelpCalled)

	// Verify SLT extensions section was NOT added (only for root command)
	assert.NotContains(t, output, "SLT extensions flags:")
	assert.NotContains(t, output, "--slt-verbose")
}

// Created by GitHub Copilot
func TestCreateApackRegistry(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
	utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalUtilAPI := utilAPI

	// Restore after test
	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		utilAPI = originalUtilAPI
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	utilAPI = utilAPIMock

	// Create test data
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "local-pkg1",
				Version: "1.0.0",
			},
			Path: "/path/to/local/pkg1",
		},
	}

	toolsPkgs := metadata.ToolsPackagesMap{
		"tools-pkg1": []metadata.ToolsPackage{
			{
				Id:      "tools-pkg1",
				Version: "2.0.0",
				Path:    "/path/to/tools/pkg1",
			},
		},
	}

	expectedRegistry := &metadata.ApackRegistry{
		"apack1": []metadata.ApackStruct{
			{
				PackageId:      "apack1",
				PackageVersion: "1.0.0",
			},
		},
	}

	// Setup expectations
	utilAPIMock.EXPECT().ReadLocals().Return(localPkgs, nil)
	coreAPIMock.EXPECT().SyncTools(localPkgs, nil).Return(toolsPkgs, nil)
	apackAPIMock.EXPECT().CreateApackRegistry(toolsPkgs).Return(expectedRegistry, nil)

	// Execute
	registry, err := createApackRegistry()

	// Verify
	assert.NoError(t, err)
	assert.NotNil(t, registry)
	assert.Equal(t, expectedRegistry, registry)
}

// Created by GitHub Copilot
// TestAddApackCommands_WithHelpFlag verifies line 30 - returns true when help flag is present
func TestAddApackCommands_WithHelpFlag(t *testing.T) {
	// Backup and defer restore
	origArgs := os.Args
	defer func() { os.Args = origArgs }()

	// Test with -h flag
	os.Args = []string{"slt", "-h"}
	result := addApackCommands()
	assert.True(t, result)

	// Test with --help flag
	os.Args = []string{"slt", "somecommand", "--help"}
	result = addApackCommands()
	assert.True(t, result)
}

// Created by GitHub Copilot
// TestAddApackCommands_WithExistingCommand verifies line 38 - returns false when command exists
func TestAddApackCommands_WithExistingCommand(t *testing.T) {
	// Backup and defer restore
	origArgs := os.Args
	defer func() { os.Args = origArgs }()

	// Setup - add a command to rootCmd
	testCmd := &cobra.Command{
		Use:   "testcmd",
		Short: "test command",
	}
	rootCmd.AddCommand(testCmd)
	defer rootCmd.RemoveCommand(testCmd)

	// Test with existing command
	os.Args = []string{"slt", "testcmd"}
	result := addApackCommands()
	assert.False(t, result)
}

// Created by GitHub Copilot
// TestAddApackCommands_WithNonExistingCommand verifies returns true when command doesn't exist
func TestAddApackCommands_WithNonExistingCommand(t *testing.T) {
	// Backup and defer restore
	origArgs := os.Args
	defer func() { os.Args = origArgs }()

	// Test with non-existing command
	os.Args = []string{"slt", "nonexistentcmd"}
	result := addApackCommands()
	assert.True(t, result)
}

// Created by GitHub Copilot
// TestCreateApackRegistry_ReadLocalsError verifies line 221 - returns error when ReadLocals fails
func TestCreateApackRegistry_ReadLocalsError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)
	origUtilAPI := utilAPI
	utilAPI = utilAPIMock
	defer func() { utilAPI = origUtilAPI }()

	// Setup expectations - ReadLocals returns error
	expectedErr := fmt.Errorf("failed to read locals")
	utilAPIMock.EXPECT().ReadLocals().Return(nil, expectedErr)

	// Execute
	registry, err := createApackRegistry()

	// Verify
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "error creating apack registry (readLocals)")
	assert.Contains(t, err.Error(), "failed to read locals")
}

// Created by GitHub Copilot
// TestCreateApackRegistry_SyncToolsError verifies line 225 - returns error when SyncTools fails
func TestCreateApackRegistry_SyncToolsError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	origUtilAPI := utilAPI
	origCoreAPI := coreAPI
	utilAPI = utilAPIMock
	coreAPI = coreAPIMock
	defer func() {
		utilAPI = origUtilAPI
		coreAPI = origCoreAPI
	}()

	// Create test data
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "test-pkg",
				Version: "1.0.0",
			},
			Path: "/path/to/pkg",
		},
	}

	// Setup expectations
	utilAPIMock.EXPECT().ReadLocals().Return(localPkgs, nil)
	expectedErr := fmt.Errorf("failed to sync tools")
	coreAPIMock.EXPECT().SyncTools(localPkgs, nil).Return(nil, expectedErr)

	// Execute
	registry, err := createApackRegistry()

	// Verify
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "error creating apack registry (SyncTools)")
	assert.Contains(t, err.Error(), "failed to sync tools")
}

// Created by GitHub Copilot
// TestPrepareApackCommands_OsExecutableError verifies line 53 - returns error when osExecutableFunc fails
func TestPrepareApackCommands_OsExecutableError(t *testing.T) {
	// Backup and defer restore
	origOsExecutableFunc := osExecutableFunc
	defer func() { osExecutableFunc = origOsExecutableFunc }()

	// Override osExecutableFunc to return error
	expectedErr := fmt.Errorf("failed to get executable path")
	osExecutableFunc = func() (string, error) {
		return "", expectedErr
	}

	// Execute
	err := prepareApackCommands()

	// Verify
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "can not get slt executable path")
	assert.Contains(t, err.Error(), "failed to get executable path")
}

// Created by GitHub Copilot
// TestPrepareApackCommands_CreateRegistryError verifies line 58 - returns error when createApackRegistry fails
func TestPrepareApackCommands_CreateRegistryError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)

	origApackAPI := apackApi
	origUtilAPI := utilAPI
	origOsExecutableFunc := osExecutableFunc
	defer func() {
		apackApi = origApackAPI
		utilAPI = origUtilAPI
		osExecutableFunc = origOsExecutableFunc
	}()

	apackApi = apackAPIMock
	utilAPI = utilAPIMock

	// Override osExecutableFunc
	osExecutableFunc = func() (string, error) {
		return "/path/to/slt", nil
	}

	// Setup expectations - LoadApackRegistry fails, then createApackRegistry fails via ReadLocals
	apackAPIMock.EXPECT().LoadApackRegistry().Return(nil, fmt.Errorf("registry not found"))
	expectedErr := fmt.Errorf("failed to read locals")
	utilAPIMock.EXPECT().ReadLocals().Return(nil, expectedErr)

	// Execute
	err := prepareApackCommands()

	// Verify
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "error creating apack registry (readLocals)")
}

// Created by GitHub Copilot
// TestPrepareApackCommands_LocateApacksError verifies line 78 - returns error when LocateApacks fails
func TestPrepareApackCommands_LocateApacksError(t *testing.T) {
	// Setup mocks
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	origApackAPI := apackApi
	origCoreAPI := coreAPI
	origOsExecutableFunc := osExecutableFunc
	origArgs := os.Args
	defer func() {
		apackApi = origApackAPI
		coreAPI = origCoreAPI
		osExecutableFunc = origOsExecutableFunc
		os.Args = origArgs
	}()

	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	os.Args = []string{"slt"}

	// Override osExecutableFunc
	osExecutableFunc = func() (string, error) {
		return "/path/to/slt", nil
	}

	// Create test registry
	testRegistry := &metadata.ApackRegistry{
		"test-apack": []metadata.ApackStruct{
			{
				PackageId:      "test-apack",
				PackageVersion: "1.0.0",
			},
		},
	}

	// Setup expectations
	apackAPIMock.EXPECT().LoadApackRegistry().Return(testRegistry, nil)
	expectedErr := fmt.Errorf("failed to locate apacks")
	coreAPIMock.EXPECT().LocateApacks(testRegistry,
		commands.Args{
			metadata.ArgSlconfFile: "",
			"skipSlconf":           false,
			"locateAll":            false,
		}).Return(nil, "", expectedErr)

	// Execute
	err := prepareApackCommands()

	// Verify
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "error locating apacks")
	assert.Contains(t, err.Error(), "failed to locate apacks")
}

// Created by GitHub Copilot
// TestPrepareCommandsSlConf_SkipsDuplicateCommands verifies line 170 - skips commands already processed
func TestPrepareCommandsSlConf_SkipsDuplicateCommands(t *testing.T) {
	// Backup and defer restore
	origRootCmd := rootCmd
	defer func() { rootCmd = origRootCmd }()

	// Reset rootCmd to clean state
	rootCmd = &cobra.Command{Use: "slt"}

	// Create test data with duplicate command names across apacks
	apacks := []metadata.ApackStruct{
		{
			PackageId:      "apack1",
			PackageVersion: "1.0.0",
			CliContribution: map[string]metadata.CliContribution{
				"duplicate-cmd": {
					Description: "First occurrence",
				},
			},
		},
		{
			PackageId:      "apack2",
			PackageVersion: "2.0.0",
			CliContribution: map[string]metadata.CliContribution{
				"duplicate-cmd": {
					Description: "Second occurrence - should be skipped",
				},
			},
		},
	}

	// Execute
	prepareCommandsSlConf(apacks, "/path/to/slt", "/path/to/slconf", cliGroups)

	// Verify - only one command should be added (first occurrence)
	commands := rootCmd.Commands()
	var duplicateCmdCount int
	for _, cmd := range commands {
		if cmd.Name() == "duplicate-cmd" {
			duplicateCmdCount++
			// Verify it's the first occurrence by checking description
			assert.Equal(t, "SLT Extension: First occurrence", cmd.Short)
		}
	}
	assert.Equal(t, 1, duplicateCmdCount, "Should only have one 'duplicate-cmd' command")
}

func toolExitError(t *testing.T, code int) error {
	t.Helper()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", fmt.Sprintf("exit %d", code))
	} else {
		cmd = exec.Command("sh", "-c", fmt.Sprintf("exit %d", code))
	}
	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != code {
		t.Fatalf("expected exit status %d, got %v", code, err)
	}
	return err
}

func TestExitIfToolError(t *testing.T) {
	originalExitFn := exitFn
	originalColor := color.Output
	defer func() {
		exitFn = originalExitFn
		color.Output = originalColor
	}()

	var buf bytes.Buffer
	color.Output = &buf
	called := false
	code := 0
	exitFn = func(c int) {
		called = true
		code = c
	}

	assert.False(t, exitIfToolError(fmt.Errorf("prepare failed")))
	assert.False(t, called)

	assert.True(t, exitIfToolError(toolExitError(t, 2)))
	assert.True(t, called)
	assert.Equal(t, 2, code)
	assert.Contains(t, buf.String(), "exit status 2")
}

func TestAddCliCommand_PlainErrorExitsMinusOne(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	originalApackApi := apackApi
	originalExitFn := exitFn
	originalColor := color.Output
	const cmdName = "inherit-plain-err"
	defer func() {
		apackApi = originalApackApi
		exitFn = originalExitFn
		color.Output = originalColor
		if cmd, _, err := rootCmd.Find([]string{cmdName}); err == nil && cmd != nil && cmd.Name() == cmdName {
			rootCmd.RemoveCommand(cmd)
		}
	}()

	apackApi = apackAPIMock
	color.Output = io.Discard
	code := 0
	exitFn = func(c int) { code = c }

	apackStruct := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			cmdName: {Function: "fn", Description: "d"},
		},
	}
	addCliCommand(cmdName, apackStruct, "/slt", "", nil)
	apackAPIMock.EXPECT().RunCliFunc(cmdName, gomock.Any(), gomock.Any()).Return(nil, fmt.Errorf("prepare failed"))

	cmd, _, err := rootCmd.Find([]string{cmdName})
	assert.NoError(t, err)
	cmd.Run(cmd, nil)
	assert.Equal(t, -1, code)
}

func TestAddCliCommand_ToolExitUsesToolStatus(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	originalApackApi := apackApi
	originalExitFn := exitFn
	originalColor := color.Output
	const cmdName = "inherit-tool-exit"
	defer func() {
		apackApi = originalApackApi
		exitFn = originalExitFn
		color.Output = originalColor
		if cmd, _, err := rootCmd.Find([]string{cmdName}); err == nil && cmd != nil && cmd.Name() == cmdName {
			rootCmd.RemoveCommand(cmd)
		}
	}()

	apackApi = apackAPIMock
	color.Output = io.Discard
	code := 0
	exitFn = func(c int) { code = c }

	apackStruct := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			cmdName: {Function: "fn", Description: "d"},
		},
	}
	addCliCommand(cmdName, apackStruct, "/slt", "", nil)
	apackAPIMock.EXPECT().RunCliFunc(cmdName, gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ string, _ *metadata.ApackStruct, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			assert.True(t, params.InheritStdio)
			assert.Nil(t, params.Consumer)
			return nil, toolExitError(t, 2)
		},
	)

	cmd, _, err := rootCmd.Find([]string{cmdName})
	assert.NoError(t, err)
	cmd.Run(cmd, nil)
	assert.Equal(t, 2, code)
}

// TestHelpOutputIncludesInjectedApackCommand verifies that `slt -h` always runs the
// extensible-CLI preparation step and lists commands contributed by installed apacks,
// by injecting a fake apack via mocked apackApi/coreAPI and checking the real `slt -h`
// code path (addApackCommands -> prepareApackCommands -> rootCmd help) for its output.
func TestHelpOutputIncludesInjectedApackCommand(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackAPIMock := mockApack.NewMockApackAPI(ctrl)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalApackApi := apackApi
	originalCoreAPI := coreAPI
	originalOsExecutableFunc := osExecutableFunc
	originalArgs := os.Args
	originalAddCliHelp := addCliHelp
	originalAmbigiousHelp := ambigiousHelp.String()

	const cmdName = "injected-apack-tool"
	const cmdDescription = "Injected apack tool description"

	defer func() {
		apackApi = originalApackApi
		coreAPI = originalCoreAPI
		osExecutableFunc = originalOsExecutableFunc
		os.Args = originalArgs
		addCliHelp = originalAddCliHelp
		ambigiousHelp.Reset()
		ambigiousHelp.WriteString(originalAmbigiousHelp)
		rootCmd.SetArgs(nil)

		// Cobra's "-h"/"--help" bool flag keeps whatever value it was last parsed
		// to; since we fed "-h" through the real Execute() path, its Value is now
		// stuck at "true" and would make every later test short-circuit straight
		// to help output regardless of the args they pass. Reset it explicitly.
		if helpFlag := rootCmd.Flags().Lookup("help"); helpFlag != nil {
			_ = helpFlag.Value.Set("false")
			helpFlag.Changed = false
		}

		if cmd, _, err := rootCmd.Find([]string{cmdName}); err == nil && cmd != nil && cmd.Name() == cmdName {
			rootCmd.RemoveCommand(cmd)
		}
	}()

	// Set mocks
	apackApi = apackAPIMock
	coreAPI = coreAPIMock
	osExecutableFunc = func() (string, error) {
		return "/path/to/slt", nil
	}

	// Simulate an apack registry containing one apack that extends the CLI
	// with a brand-new command.
	registry := metadata.ApackRegistry{
		"injected-apack": []metadata.ApackStruct{
			{
				PackageId:      "injected-apack",
				PackageVersion: "1.0.0",
				CliContribution: map[string]metadata.CliContribution{
					cmdName: {
						Function:    "run",
						Description: cmdDescription,
					},
				},
			},
		},
	}
	apacks := registry["injected-apack"]

	apackAPIMock.EXPECT().LoadApackRegistry().Return(&registry, nil)
	coreAPIMock.EXPECT().LocateApacks(&registry, commands.Args{
		metadata.ArgSlconfFile: "",
		"skipSlconf":           false,
		"locateAll":            false,
	}).Return(apacks, "", nil)

	// Simulate `slt -h`. Execute() derives its behavior from os.Args directly
	// (addApackCommands, prepareApackCommands, requiresActiveInstallation), and we
	// also reset rootCmd's own args to nil so cobra falls back to reading os.Args
	// instead of any args left over from a previous SetArgs call in another test.
	os.Args = []string{"slt", "-h"}
	rootCmd.SetArgs(nil)

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		Execute()
	})

	assert.Empty(t, stderr)
	// The injected apack's command must show up in the help output, proving that
	// `slt -h` always goes through the apack discovery/registration path.
	assert.Contains(t, stdout, cmdName)
	assert.Contains(t, stdout, "SLT Extension: "+cmdDescription)
}
