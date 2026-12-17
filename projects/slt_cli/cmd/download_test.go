/*******************************************************************************
 * @file
 * @brief Tests command-line selection of package metadata to download.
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

/* Unit tests for the download command */
package cmd

import (
	"os"
	"path/filepath"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// downloadTestSettings is what the mocked utilAPI.GetSettings returns.
var downloadTestSettings = map[string]string{"downloadTest": "true"}

// setupDownloadUtilMock replaces utilAPI with a mock for the ref validation
// and settings lookup the download command performs, restoring it afterwards.
func setupDownloadUtilMock(t *testing.T, ctrl *gomock.Controller) *mockUtil.MockUtilAPI {
	t.Helper()
	prevUtilAPI := utilAPI
	t.Cleanup(func() { utilAPI = prevUtilAPI })

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().ValidateRefs(gomock.Any()).Return(nil).AnyTimes()
	mockUtilAPI.EXPECT().GetSettings().Return(downloadTestSettings).AnyTimes()
	utilAPI = mockUtilAPI
	return mockUtilAPI
}

// assertDownloadArgs checks the args the CLI builds for Core. Engine and
// release-stream default to empty unless --engine / --release-stream are set.
// Check-updates is not part of download.
func assertDownloadArgs(t *testing.T, args commands.Args, refs []string, pathInPkg string) {
	t.Helper()
	assert.Equal(t, refs, args[metadata.ArgRefs])
	assert.Equal(t, pathInPkg, args[metadata.ArgFileName])
	assert.Equal(t, true, args[metadata.ArgJsonOutput])
	assert.Equal(t, false, args[metadata.UseUnc])
	assert.Equal(t, "", args[metadata.ArgEngine])
	assert.Equal(t, "", args[metadata.ArgReleaseStream])
	assert.Equal(t, downloadTestSettings, args[metadata.ArgSettings])
	assert.Equal(t, false, args[metadata.ArgCheckUpdates])
	assert.Equal(t, "", args[metadata.ArgRecipeFile])
}

// Created by GitHub Copilot
// TestDownloadCmdHappyPath ensures CLI args are mapped to the expected args map
// and DownloadMetadata is invoked exactly once with those values, printing the returned path.
func TestDownloadCmdHappyPath(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	setupDownloadUtilMock(t, ctrl)

	const ref = "meta_pkg/1.0.0"
	const pathInPkg = "demos/brd2601b/ml_blink.s37"
	const expectedReturn = "C:/temp/meta.bin"

	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(1).
		DoAndReturn(func(args commands.Args) (string, error) {
			assertDownloadArgs(t, args, []string{ref}, pathInPkg)
			return expectedReturn, nil
		})

	rootCmd.SetArgs([]string{"download", "-p", pathInPkg, ref, "--json"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})

	assert.Empty(t, stderr)
	assert.Equal(t, expectedReturn+"\n", stdout)
}

// Created by GitHub Copilot
// TestDownloadCmdMissingPath verifies that omitting the <path> argument results in a helpful message
// and prevents any call to DownloadMetadata.
func TestDownloadCmdMissingPath(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	setupDownloadUtilMock(t, ctrl)
	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(0)

	rootCmd.SetArgs([]string{"download", "pkg/1.2.3"})

	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		_ = rootCmd.Execute()
	})

	assert.Contains(t, stderr, "required flag(s)")
}

// With no refs and no --file download falls back to {cwd}/pkg.slt, exactly as
// install does, and tells the user so.
func TestDownloadCmdDefaultsToLocalPkgSlt(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	setupDownloadUtilMock(t, ctrl)

	cwd, err := os.Getwd()
	require.NoError(t, err)
	const pathInPkg = "metadata.json"

	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(1).
		DoAndReturn(func(args commands.Args) (string, error) {
			assert.Empty(t, args[metadata.ArgRefs])
			assert.Equal(t, filepath.Join(cwd, "pkg.slt"), args[metadata.ArgRecipeFile])
			assert.Equal(t, pathInPkg, args[metadata.ArgFileName])
			return "", nil
		})

	rootCmd.SetArgs([]string{"download", "--path", pathInPkg})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		assert.NoError(t, rootCmd.Execute())
	})

	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "No package references nor file supplied. Using local directory pkg.slt")
}

// --json must stay a single JSON document. The pkg.slt fallback still applies,
// but its human-readable notice is not written to stdout.
func TestDownloadCmdDefaultsToLocalPkgSltJsonOmitsNotice(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	setupDownloadUtilMock(t, ctrl)

	cwd, err := os.Getwd()
	require.NoError(t, err)
	const pathInPkg = "metadata.json"
	const jsonResult = `{"pkg/1.0.0":"/cache/metadata.json"}`

	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(1).
		DoAndReturn(func(args commands.Args) (string, error) {
			assert.Empty(t, args[metadata.ArgRefs])
			assert.Equal(t, filepath.Join(cwd, "pkg.slt"), args[metadata.ArgRecipeFile])
			assert.Equal(t, true, args[metadata.ArgJsonOutput])
			return jsonResult, nil
		})

	rootCmd.SetArgs([]string{"download", "--path", pathInPkg, "--json"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		assert.NoError(t, rootCmd.Execute())
	})

	assert.Empty(t, stderr)
	assert.Equal(t, jsonResult+"\n", stdout)
}

// --file is forwarded to Core as the recipe path, separately from --path, and
// no refs are sent.
func TestDownloadCmdRecipeFile(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	setupDownloadUtilMock(t, ctrl)

	recipe := filepath.Join("some", "dir", "pkg.slt")
	const pathInPkg = "demos/brd2601b/ml_blink.s37"

	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(1).
		DoAndReturn(func(args commands.Args) (string, error) {
			assert.Empty(t, args[metadata.ArgRefs])
			assert.Equal(t, recipe, args[metadata.ArgRecipeFile])
			assert.Equal(t, pathInPkg, args[metadata.ArgFileName])
			assert.Equal(t, "", args[metadata.ArgReleaseStream])
			assert.Equal(t, "", args[metadata.ArgEngine])
			return "", nil
		})

	rootCmd.SetArgs([]string{"download", "-p", pathInPkg, "--file", recipe})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		assert.NoError(t, rootCmd.Execute())
	})

	assert.Empty(t, stderr)
	assert.NotContains(t, stdout, "Using local directory pkg.slt")
}

// An explicit --file together with package refs is ambiguous and rejected
// before Core is called.
func TestDownloadCmdRecipeFileWithRefs(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	setupDownloadUtilMock(t, ctrl)
	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(0)

	previousExitFn := exitFn
	exitFn = func(int) { panic("exitFn called") }
	t.Cleanup(func() { exitFn = previousExitFn })
	rootCmd.SetArgs([]string{"download", "--path", "metadata.json", "--file", "pkg.slt", "pkg/1.0.0"})

	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		defer func() {
			if recovered := recover(); recovered != "exitFn called" {
				panic(recovered)
			}
		}()
		_ = rootCmd.Execute()
	})

	assert.Contains(t, stderr, "cannot be combined with --file")
}

func TestDownloadCmdExplicitSettingsFile(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	mockUtilAPI := setupDownloadUtilMock(t, ctrl)
	const settingsFile = "download-settings.ini"
	explicitSettings := map[string]string{"downloadTest": "explicit"}
	mockUtilAPI.EXPECT().LoadSettings(settingsFile).Times(1).Return(explicitSettings, nil)

	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(1).
		DoAndReturn(func(args commands.Args) (string, error) {
			assert.Equal(t, explicitSettings, args[metadata.ArgSettings])
			return "", nil
		})

	rootCmd.SetArgs([]string{"download", "--path", "metadata.json", "pkg/1.0.0", "--settings", settingsFile})
	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})

	assert.Empty(t, stderr)
}

// --engine is forwarded to Core as the installer override.
func TestDownloadCmdEngineOverride(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	setupDownloadUtilMock(t, ctrl)

	const ref = "pkg/1.2.3"
	const pathInPkg = "demos/brd2601b/ml_blink.s37"

	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(1).
		DoAndReturn(func(args commands.Args) (string, error) {
			assert.Equal(t, []string{ref}, args[metadata.ArgRefs])
			assert.Equal(t, pathInPkg, args[metadata.ArgFileName])
			assert.Equal(t, metadata.ConanEngine, args[metadata.ArgEngine])
			assert.Equal(t, false, args[metadata.ArgJsonOutput])
			assert.Equal(t, downloadTestSettings, args[metadata.ArgSettings])
			return "", nil
		})

	rootCmd.SetArgs([]string{"download", "-p", pathInPkg, ref, "--engine", metadata.ConanEngine})

	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})

	assert.Empty(t, stderr)
}

// --release-stream is forwarded to Core as ArgReleaseStream; Core applies it
// to the refs the same way install applies a recipe release-stream.
func TestDownloadCmdReleaseStream(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	setupDownloadUtilMock(t, ctrl)

	const ref = "aiml/3.0.1"
	const pathInPkg = "demos/brd2601b/ml_blink.s37"
	const stream = "2026-12"

	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(1).
		DoAndReturn(func(args commands.Args) (string, error) {
			assert.Equal(t, []string{ref}, args[metadata.ArgRefs])
			assert.Equal(t, pathInPkg, args[metadata.ArgFileName])
			assert.Equal(t, stream, args[metadata.ArgReleaseStream])
			assert.Equal(t, "", args[metadata.ArgEngine])
			assert.Equal(t, downloadTestSettings, args[metadata.ArgSettings])
			return "", nil
		})

	rootCmd.SetArgs([]string{"download", "-p", pathInPkg, ref, "--release-stream", stream})

	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})

	assert.Empty(t, stderr)
}

func TestDownloadCmdMultiplePackages(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	setupDownloadUtilMock(t, ctrl)

	refs := []string{"pkgA/1.0.0", "pkgB/2.0.0"}
	const pathInPkg = "demos/brd2601b/ml_blink.s37"
	const expectedReturn = "{\"pkgA/1.0.0\":\"/tmp/a\"}"

	coreAPIMock.EXPECT().DownloadMetadata(gomock.Any()).Times(1).
		DoAndReturn(func(args commands.Args) (string, error) {
			assertDownloadArgs(t, args, refs, pathInPkg)
			return expectedReturn, nil
		})

	rootCmd.SetArgs([]string{"download", refs[0], refs[1], "--path", pathInPkg, "--json"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})

	assert.Empty(t, stderr)
	assert.Equal(t, expectedReturn+"\n", stdout)
}
