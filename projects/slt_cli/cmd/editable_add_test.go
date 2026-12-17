/*******************************************************************************
 * @file
 * @brief Tests CLI registration of a local directory as an editable package.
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
	"encoding/json"
	"errors"
	"runtime"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stubExitFn(t *testing.T) (restore func(), exitCalled *bool) {
	t.Helper()
	called := false
	orig := exitFn
	exitFn = func(code int) {
		assert.Equal(t, 1, code)
		called = true
	}
	return func() {
		exitFn = orig
	}, &called
}

// Test Case: verifies missing positional id with path flag prints error and help without calling Register.
func TestCli_EditableAdd_ErrNoIdWithPathOnly(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	rootCmd.SetArgs([]string{"editable", "add", "-p", "C:\\temp\\pkg"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		_ = rootCmd.Execute()
	})

	assert.Contains(t, stdout, "No 'id' package reference supplied")
	assert.Contains(t, stdout, "editable add")
	assert.Empty(t, stderr)
}

// Test Case: verifies required path flag failure does not invoke Register.
func TestCli_EditableAdd_ErrMissingPathFlag(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	rootCmd.SetArgs([]string{"editable", "add", "iar-ewp-arm/9.32"})

	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "required flag")
}

// Test Case: verifies two positional refs forwarded to core and core error triggers exit and stderr.
func TestCli_EditableAdd_ErrMultipleRefsForwarded(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	pkgPath := slttestlib.TempDir(t)
	errMsg := "multiple 'id' package references supplied. Only one is allowed"
	coreErr := errors.New(errMsg)
	coreAPIMock.EXPECT().EditableAdd(gomock.Any()).Times(1).Return("", coreErr)

	restore, exitCalled := stubExitFn(t)
	defer restore()

	rootCmd.SetArgs([]string{"editable", "add", "iar-ewp-arm/9.32", "pkg/2.0.0", "-p", pkgPath})

	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.Execute()
	})

	assert.True(t, *exitCalled)
	//assert.Contains(t, stderr, "multiple")
	assert.Contains(t, stderr, errMsg)
}

// Test Case: verifies Register error in text mode prints to stderr and exits.
func TestCli_EditableAdd_RegisterError_TextMode(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	pkgPath := slttestlib.TempDir(t)
	errMsg := "path does not exist"
	coreErr := errors.New(errMsg)
	coreAPIMock.EXPECT().EditableAdd(gomock.Any()).Times(1).Return("", coreErr)

	restore, exitCalled := stubExitFn(t)
	defer restore()

	rootCmd.SetArgs([]string{"editable", "add", "iar-ewp-arm/9.32", "-p", pkgPath})

	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.Execute()
	})

	assert.True(t, *exitCalled)
	//assert.Contains(t, stderr, "path does not exist")
	assert.Contains(t, stderr, errMsg)
}

// Test Case: verifies Register error in JSON mode prints JSON error on stderr.
func TestCli_EditableAdd_RegisterError_JsonMode(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	pkgPath := slttestlib.TempDir(t)
	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableAdd(gomock.Any()).Times(1).Return("", errors.New("engine failed"))

	restore, exitCalled := stubExitFn(t)
	defer restore()

	rootCmd.SetArgs([]string{"editable", "add", "bluetooth_mesh/11.0.0-alpha.2", "-p", pkgPath, "--json"})

	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.Execute()
	})

	assert.True(t, *exitCalled)
	assert.Contains(t, stderr, `"error"`)
	assert.Contains(t, stderr, "engine failed")
}

// Test Case: verifies archive registration JSON success for iar-ewp-arm matches core-style output.
func TestCli_EditableAdd_Archive_Success_IarEwpArm(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	pkgPath := slttestlib.TempDir(t)
	outObjs := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "iar-ewp-arm",
			Version:       "9.32",
			InstallerType: metadata.ArchiveEngine,
			PackageType:   metadata.PackageTypeToolchain,
		},
		Path:     pkgPath,
		Editable: true,
	}}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableAdd(gomock.Any()).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "add", "iar-ewp-arm/9.32", "-p", pkgPath, "-e", "archive", "--json", "--type", "toolchain"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "iar-ewp-arm", got[0].Id)
	assert.Equal(t, metadata.PackageTypeToolchain, got[0].PackageType)
}

// Test Case: verifies archive registration JSON success for simplicity-commander.
func TestCli_EditableAdd_Archive_Success_SimplicityCommander(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	pkgPath := slttestlib.TempDir(t)
	outObjs := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "simplicity-commander",
			Version:       "1.23.0",
			InstallerType: metadata.ArchiveEngine,
			PackageType:   metadata.PackageTypeTools,
		},
		Path:     pkgPath,
		Editable: true,
	}}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableAdd(gomock.Any()).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "add", "simplicity-commander/1.23.0", "-p", pkgPath, "--json"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "simplicity-commander", got[0].Id)
	assert.Equal(t, metadata.PackageTypeTools, got[0].PackageType)
}

// Test Case: verifies conan registration JSON success for bluetooth_mesh.
func TestCli_EditableAdd_Conan_Success_BluetoothMesh(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	pkgPath := slttestlib.TempDir(t)
	outObjs := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "bluetooth_mesh",
			Version:       "11.0.0-alpha.2",
			InstallerType: metadata.ConanEngine,
			Reference:     "bluetooth_mesh/11.0.0-alpha.2@silabs",
		},
		Path:     pkgPath,
		Editable: true,
	}}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableAdd(gomock.Any()).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "add", "bluetooth_mesh/11.0.0-alpha.2", "-p", pkgPath, "-e", "conan", "--json"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "bluetooth_mesh", got[0].Id)
	assert.Equal(t, pkgPath, got[0].Path)
}

// Test Case: verifies conan registration JSON success for bluetooth_le_host.
func TestCli_EditableAdd_Conan_Success_BluetoothLeHost(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	pkgPath := slttestlib.TempDir(t)
	outObjs := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "bluetooth_le_host",
			Version:       "4.0.0",
			InstallerType: metadata.ConanEngine,
		},
		Path:     pkgPath,
		Editable: true,
	}}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableAdd(gomock.Any()).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "add", "bluetooth_le_host/4.0.0", "-p", pkgPath, "--json"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "bluetooth_le_host", got[0].Id)
}

// Test Case: verifies CLI maps ref, path, json, useUnc, and engine into Args exactly as register.go builds them.
func TestCli_EditableAdd_SeesAllArgs(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	pkgPath := slttestlib.TempDir(t)
	useUnc := runtime.GOOS == "windows"
	expected := commands.Args{
		metadata.ArgRef:        []string{"iar-ewp-arm/9.32"},
		metadata.ArgFileName:   pkgPath,
		metadata.ArgJsonOutput: true,
		metadata.UseUnc:        useUnc,
		metadata.ArgEngine:     "archive",
		"type":                 "toolchain",
	}

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableAdd(expected).Times(1).Return(`[]`, nil)

	args := []string{"editable", "add", "iar-ewp-arm/9.32", "-p", pkgPath, "-e", "archive", "--json", "--type", "toolchain"}
	if useUnc {
		args = append(args, "--use-unc")
	}
	rootCmd.SetArgs(args)

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Equal(t, "[]\n", stdout)
	assert.Empty(t, stderr)
}

// Test Case: verifies optional use-unc persistent flag sets UseUnc true in args map on Windows.
func TestCli_EditableAdd_UseUncForwardedWhenSet(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("use-unc flag is Windows-oriented; skipping on non-Windows")
	}
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	pkgPath := slttestlib.TempDir(t)
	expected := commands.Args{
		metadata.ArgRef:        []string{"iar-ewp-arm/9.32"},
		metadata.ArgFileName:   pkgPath,
		metadata.ArgJsonOutput: false,
		metadata.UseUnc:        true,
		metadata.ArgEngine:     "",
		"type":                 "toolchain",
	}

	coreAPIMock.EXPECT().EditableAdd(expected).Times(1).Return("OK", nil)

	rootCmd.SetArgs([]string{"editable", "add", "iar-ewp-arm/9.32", "-p", pkgPath, "--use-unc"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Equal(t, "OK\n", stdout)
	assert.Empty(t, stderr)
}
