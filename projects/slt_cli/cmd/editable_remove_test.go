/*******************************************************************************
 * @file
 * @brief Tests CLI removal of editable registrations without deleting package contents.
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
	"sort"
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	slttestlib "slt/slt_test_lib"
)

func sampleArchiveIAR(path string) metadata.LocalPackage {
	return metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "iar-ewp-arm",
			Version:       "9.32",
			InstallerType: metadata.ArchiveEngine,
		},
		Path:     path,
		Editable: true,
	}
}

func sampleArchiveSC(path string) metadata.LocalPackage {
	return metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "simplicity-commander",
			Version:       "1.23.0",
			InstallerType: metadata.ArchiveEngine,
		},
		Path:     path,
		Editable: true,
	}
}

func sampleConanMesh(path string) metadata.LocalPackage {
	return metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "bluetooth_mesh",
			Version:       "11.0.0-alpha.2",
			InstallerType: metadata.ConanEngine,
			Reference:     "bluetooth_mesh/11.0.0-alpha.2@silabs",
		},
		Path:     path,
		Editable: true,
	}
}

func sampleConanBLE(path string) metadata.LocalPackage {
	return metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "bluetooth_le_host",
			Version:       "4.0.0",
			InstallerType: metadata.ConanEngine,
			Reference:     "bluetooth_le_host/4.0.0@silabs",
		},
		Path:     path,
		Editable: true,
	}
}

// Test Case: verifies missing positional refs print error and help without calling Unregister.
func TestCli_EditableRemove_ErrNoId(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	coreAPIMock.EXPECT().EditableRemove(gomock.Any()).Times(0)

	rootCmd.SetArgs([]string{"editable", "remove"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		_ = rootCmd.Execute()
	})

	assert.Contains(t, stdout, "No 'id' package reference supplied")
	assert.Contains(t, stdout, "editable remove")
	assert.Empty(t, stderr)
}

// Test Case: verifies Unregister error in text mode prints to stderr and exits.
func TestCli_EditableRemove_CoreError_TextMode(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	errMsg := "No registered packages found"
	coreAPIMock.EXPECT().EditableRemove(gomock.Any()).Times(1).Return("", errors.New(errMsg))

	restore, exitCalled := stubExitFn(t)
	defer restore()

	rootCmd.SetArgs([]string{"editable", "remove", "iar-ewp-arm/9.32", "-e", "archive"})
	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.Execute()
	})

	assert.True(t, *exitCalled)
	//assert.Contains(t, stderr, "No registered packages found")
	assert.Contains(t, stderr, errMsg)
}

// Test Case: verifies Unregister error in JSON mode prints JSON error on stderr.
func TestCli_EditableRemove_CoreError_JsonMode(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(gomock.Any()).Times(1).Return("", errors.New("read locals failed"))

	restore, exitCalled := stubExitFn(t)
	defer restore()

	rootCmd.SetArgs([]string{"editable", "remove", "iar-ewp-arm/9.32", "--json"})
	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.Execute()
	})

	assert.True(t, *exitCalled)
	assert.Contains(t, stderr, `"error"`)
	assert.Contains(t, stderr, "read locals failed")
}

// Test Case: verifies archive unregister JSON success for iar-ewp-arm matches core-style output.
func TestCli_EditableRemove_Archive_Success_IarEwpArm(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	p := "/path/iar"
	outObjs := []metadata.LocalPackage{sampleArchiveIAR(p)}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(gomock.Any()).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "remove", "iar-ewp-arm/9.32", "-e", "archive", "--json"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "iar-ewp-arm", got[0].Id)
	assert.Equal(t, p, got[0].Path)
}

// Test Case: verifies archive unregister JSON success for simplicity-commander.
func TestCli_EditableRemove_Archive_Success_SimplicityCommander(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	p := "/path/sc"
	outObjs := []metadata.LocalPackage{sampleArchiveSC(p)}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(gomock.Any()).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "remove", "simplicity-commander/1.23.0", "-e", "archive", "--json"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "simplicity-commander", got[0].Id)
}

// Test Case: verifies conan unregister JSON success for bluetooth_mesh.
func TestCli_EditableRemove_Conan_Success_BluetoothMesh(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	p := slttestlib.TempDir(t)
	outObjs := []metadata.LocalPackage{sampleConanMesh(p)}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(gomock.Any()).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "remove", "bluetooth_mesh/11.0.0-alpha.2", "-e", "conan", "--json"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "bluetooth_mesh", got[0].Id)
}

// Test Case: verifies conan unregister JSON success for bluetooth_le_host.
func TestCli_EditableRemove_Conan_Success_BluetoothLeHost(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	p := slttestlib.TempDir(t)
	outObjs := []metadata.LocalPackage{sampleConanBLE(p)}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(gomock.Any()).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "remove", "bluetooth_le_host/4.0.0", "-e", "conan", "--json"})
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

// Test Case: verifies CLI forwards ref, json, useUnc, and engine into Args exactly as unregister.go builds them.
func TestCli_EditableRemove_SeesAllArgs(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	useUnc := runtime.GOOS == "windows"
	expected := commands.Args{
		metadata.ArgRef:        []string{"iar-ewp-arm/9.32"},
		metadata.ArgJsonOutput: true,
		metadata.UseUnc:        useUnc,
		metadata.ArgEngine:     "archive",
	}

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(expected).Times(1).Return(`[]`, nil)

	args := []string{"editable", "remove", "iar-ewp-arm/9.32", "-e", "archive", "--json"}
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

// Test Case: verifies two archive refs are passed as a single ArgRef slice of length two.
func TestCli_EditableRemove_Archive_TwoRefs(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	a, b := "/a", "/b"
	outObjs := []metadata.LocalPackage{sampleArchiveIAR(a), sampleArchiveSC(b)}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	expected := commands.Args{
		metadata.ArgRef:        []string{"iar-ewp-arm/9.32", "simplicity-commander/1.23.0"},
		metadata.ArgJsonOutput: true,
		metadata.UseUnc:        false,
		metadata.ArgEngine:     "archive",
	}

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(expected).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "remove", "iar-ewp-arm/9.32", "simplicity-commander/1.23.0", "-e", "archive", "--json"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 2)
	ids := []string{got[0].Id, got[1].Id}
	sort.Strings(ids)
	assert.Equal(t, []string{"iar-ewp-arm", "simplicity-commander"}, ids)
}

// Test Case: verifies two conan refs in one invocation forward both IDs in ArgRef.
func TestCli_EditableRemove_Conan_TwoRefs(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	m, h := "/m", "/h"
	outObjs := []metadata.LocalPackage{sampleConanMesh(m), sampleConanBLE(h)}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	expected := commands.Args{
		metadata.ArgRef:        []string{"bluetooth_mesh/11.0.0-alpha.2", "bluetooth_le_host/4.0.0"},
		metadata.ArgJsonOutput: true,
		metadata.UseUnc:        false,
		metadata.ArgEngine:     "conan",
	}

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(expected).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "remove", "bluetooth_mesh/11.0.0-alpha.2", "bluetooth_le_host/4.0.0", "-e", "conan", "--json"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 2)
	ids := []string{got[0].Id, got[1].Id}
	sort.Strings(ids)
	assert.Equal(t, []string{"bluetooth_le_host", "bluetooth_mesh"}, ids)
}

// Test Case: verifies mixed archive and conan refs preserve CLI order in ArgRef and JSON matches core mixed success.
func TestCli_EditableRemove_MixedArchiveAndConanRefs_Success(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	a, c := "/a", "/c"
	outObjs := []metadata.LocalPackage{sampleArchiveIAR(a), sampleConanMesh(c)}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	expected := commands.Args{
		metadata.ArgRef:        []string{"iar-ewp-arm/9.32", "bluetooth_mesh/11.0.0-alpha.2"},
		metadata.ArgJsonOutput: true,
		metadata.UseUnc:        false,
		metadata.ArgEngine:     "",
	}

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(expected).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "remove", "iar-ewp-arm/9.32", "bluetooth_mesh/11.0.0-alpha.2", "--json"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 2)
	ids := []string{got[0].Id, got[1].Id}
	sort.Strings(ids)
	assert.Equal(t, []string{"bluetooth_mesh", "iar-ewp-arm"}, ids)
}

// Test Case: verifies wildcard ref is passed as ArgRef containing "*".
func TestCli_EditableRemove_WildcardRef(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	p := slttestlib.TempDir(t)
	outObjs := []metadata.LocalPackage{sampleConanMesh(p)}
	outJSON, err := json.MarshalIndent(outObjs, "", " ")
	require.NoError(t, err)

	expected := commands.Args{
		metadata.ArgRef:        []string{"*"},
		metadata.ArgJsonOutput: true,
		metadata.UseUnc:        false,
		metadata.ArgEngine:     "",
	}

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(expected).Times(1).Return(string(outJSON), nil)

	rootCmd.SetArgs([]string{"editable", "remove", "*", "--json"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Empty(t, stderr)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSuffix(stdout, "\n")), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "bluetooth_mesh", got[0].Id)
}

// Test Case: verifies wildcard with conan engine filter forwards ArgEngine and ref "*".
func TestCli_EditableRemove_Wildcard_WithEngineConan(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	expected := commands.Args{
		metadata.ArgRef:        []string{"*"},
		metadata.ArgJsonOutput: true,
		metadata.UseUnc:        false,
		metadata.ArgEngine:     metadata.ConanEngine,
	}

	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreAPIMock.EXPECT().EditableRemove(expected).Times(1).Return(`[]`, nil)

	rootCmd.SetArgs([]string{"editable", "remove", "*", "-e", "conan", "--json"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Equal(t, "[]\n", stdout)
	assert.Empty(t, stderr)
}

// Test Case: verifies optional use-unc persistent flag sets UseUnc true in args map on Windows.
func TestCli_EditableRemove_UseUncForwardedWhenSet(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("use-unc flag is Windows-oriented; skipping on non-Windows")
	}
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	expected := commands.Args{
		metadata.ArgRef:        []string{"iar-ewp-arm/9.32"},
		metadata.ArgJsonOutput: false,
		metadata.UseUnc:        true,
		metadata.ArgEngine:     "",
	}

	coreAPIMock.EXPECT().EditableRemove(expected).Times(1).Return("OK", nil)

	rootCmd.SetArgs([]string{"editable", "remove", "iar-ewp-arm/9.32", "--use-unc"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Equal(t, "OK\n", stdout)
	assert.Empty(t, stderr)
}

// Test Case: verifies aggregated conan unregister failure message surfaces through CLI error path.
func TestCli_EditableRemove_AggregatedConanError(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	msg := "Unregister command failed with errors: pkg1: fail"
	coreAPIMock.EXPECT().EditableRemove(gomock.Any()).Times(1).Return("", errors.New(msg))

	restore, exitCalled := stubExitFn(t)
	defer restore()

	rootCmd.SetArgs([]string{"editable", "remove", "bluetooth_mesh/11.0.0-alpha.2", "-e", "conan"})
	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.Execute()
	})

	assert.True(t, *exitCalled)
	//assert.Contains(t, stderr, "Unregister command failed with errors")
	assert.Contains(t, stderr, msg)
}

// Test Case: verifies text-mode success prints core message to stdout without exit.
func TestCli_EditableRemove_TextMode_Success(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	origNoColor := color.NoColor
	color.NoColor = true
	defer func() { color.NoColor = origNoColor }()

	textOut := "Unregistered iar-ewp-arm/9.32"
	coreAPIMock.EXPECT().EditableRemove(gomock.Any()).Times(1).Return(textOut, nil)

	rootCmd.SetArgs([]string{"editable", "remove", "iar-ewp-arm/9.32", "-e", "archive"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		require.NoError(t, err)
	})
	assert.Equal(t, textOut+"\n", stdout)
	assert.Empty(t, stderr)
}
