/*******************************************************************************
 * @file
 * @brief Tests installation flags and forwarding of package or recipe requests.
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
	"os"
	"path/filepath"
	"testing"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// Ensures the install command properly processes arguments into the correct args mapping, including any
// default supplied values are properly set when relevant.
func TestInstall(t *testing.T) {

	// --- Test Setup
	const fileName = "my-file-name"
	const engineName = "my-engine-name"
	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	// Any successful reach of the actual 'Install' function can be detected in our test by checking for
	// the output ending in OK
	coreAPIMock.EXPECT().Install(gomock.Any()).Times(2).Return("OK", nil)
	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
	coreAPI = coreAPIMock
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilAPICopy := utilAPI
	defer func(copyAPI util.UtilAPI) {
		utilAPI = copyAPI
	}(utilAPICopy)

	utilAPI = mockUtilAPI
	mockUtilAPI.EXPECT().LoadSettings("test\test.ini").AnyTimes().Return(map[string]string{}, nil)
	mockUtilAPI.EXPECT().GetSettings().Return(map[string]string{}).AnyTimes()

	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()

	// --- The actual tests
	testCases := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name: "Install with refs and a settings file",
			args: []string{
				"install",
				"my-id/1.2.3",
				"-f", fileName,
				"-e", engineName,
				"--no-lock",
				"--settings", "test\test.ini",
			},
			expected: "OK\n",
		},
		{
			name: "Test with no filename supplied and no refs, and ensure we get the notice of using the local pkg.slt",
			args: []string{
				"install",
				"-f", "",
				"-e", engineName,
				"--no-lock",
			},
			expected: "No package references nor file supplied. Using local directory pkg.slt\nOK\n",
		},
	}

	for _, c := range testCases {
		t.Run(c.name, func(t *testing.T) {
			clearAllCommandLine()
			rootCmd.SetArgs(c.args)
			stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
				rootCmd.Execute()
			})
			assert.Equal(t, "", stderr)
			assert.Equal(t, c.expected, stdout)
		})
	}
}

// TestInstallCheckUpdatesDefaultTrue verifies that installCheckUpdates is true by default
// when no --check-updates or --no-check-updates flags are passed.
func TestInstallCheckUpdatesDefaultTrue(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)

	// Capture the arguments passed to Install and verify checkUpdates is true by default
	coreAPIMock.EXPECT().Install(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
		checkUpdates, ok := args[metadata.ArgCheckUpdates].(bool)
		assert.True(t, ok, "ArgCheckUpdates should be a bool")
		assert.True(t, checkUpdates, "ArgCheckUpdates should be true by default")

		return "OK", nil
	})
	coreAPI = coreAPIMock

	// Run install with no check-updates flags - just a package name
	rootCmd.SetArgs([]string{"install", "test-pkg"})
	slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
}

// TestInstallCheckUpdatesFalseWhenExplicitlySet verifies that when user sets --check-updates=0,
// the ArgCheckUpdates should be false.
func TestInstallCheckUpdatesFalseWhenExplicitlySet(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)

	// Verify that the settings file does not take effect b/c the user explicitly set --check-updates=0
	settingsFile := filepath.Join(slttestlib.TempDir(t), "test.ini")
	settings := `
[settings]
checkUpdates=true
`
	os.WriteFile(settingsFile, []byte(settings), 0644)

	// Capture the arguments passed to Install and verify checkUpdates is false when explicitly set
	coreAPIMock.EXPECT().Install(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
		checkUpdates, ok := args[metadata.ArgCheckUpdates].(bool)
		assert.True(t, ok, "ArgCheckUpdates should be a bool")
		assert.False(t, checkUpdates, "ArgCheckUpdates should be false when --check-updates=0 is set")

		return "OK", nil
	})
	coreAPI = coreAPIMock

	// Run install with --check-updates=0
	rootCmd.SetArgs([]string{"install", "test-pkg", "--check-updates=0", "--settings", settingsFile})
	slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
}

// TestInstallCheckUpdatesFalseWhenIniSettings verifies that when user does not set --check-updates
// on the command line but it is in the settings ini file that we use that value
func TestInstallCheckUpdatesFalseWhenIniSettingsFalse(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)

	// Create temp file for settings ini file
	settingsFile := filepath.Join(slttestlib.TempDir(t), "test.ini")
	settings := `
[settings]
checkUpdates=false
`
	os.WriteFile(settingsFile, []byte(settings), 0644)

	// Capture the arguments passed to Install and verify checkUpdates is false when explicitly set
	coreAPIMock.EXPECT().Install(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
		checkUpdates, ok := args[metadata.ArgCheckUpdates].(bool)
		assert.True(t, ok, "ArgCheckUpdates should be a bool")
		assert.False(t, checkUpdates, "ArgCheckUpdates should be false when the ini file is set to false")

		return "OK", nil
	})
	coreAPI = coreAPIMock

	// Run install with no --check-updates flag
	rootCmd.SetArgs([]string{"install", "test-pkg", "--settings", settingsFile})
	slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
}

// TestInstallCheckUpdatesFalseWhenIniSettings verifies that when user does not set --check-updates
// on the command line but it is in the settings ini file that we use that value
func TestInstallCheckUpdatesFalseWhenIniSettingsTrue(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)

	// Create temp file for settings ini file
	settingsFile := filepath.Join(slttestlib.TempDir(t), "test.ini")
	settings := `
[settings]
checkUpdates=true
`
	os.WriteFile(settingsFile, []byte(settings), 0644)

	// Capture the arguments passed to Install and verify checkUpdates is false when explicitly set
	coreAPIMock.EXPECT().Install(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
		checkUpdates, ok := args[metadata.ArgCheckUpdates].(bool)
		assert.True(t, ok, "ArgCheckUpdates should be a bool")
		assert.True(t, checkUpdates, "ArgCheckUpdates should be false when the ini file is set to true")

		return "OK", nil
	})
	coreAPI = coreAPIMock

	// Run install with no --check-updates flag
	rootCmd.SetArgs([]string{"install", "test-pkg", "--settings", settingsFile})
	slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
}

// TestInstallCheckUpdatesFalseWhenIniSettings verifies that when user does not set --check-updates
// on the command line but it is in the settings ini file that we use that value
func TestInstallCheckUpdatesFalseDefaultIni(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	utilAPICopy := utilAPI
	defer func(copyAPI util.UtilAPI) {
		utilAPI = copyAPI
	}(utilAPICopy)
	utilAPI = mockUtilAPI

	// Create temp file for settings ini file
	mockUtilAPI.EXPECT().GetSettings().Return(map[string]string{"checkUpdates": "false"}).AnyTimes()
	mockUtilAPI.EXPECT().ValidateRefs(gomock.Any()).Return(nil).AnyTimes()
	utilAPI = mockUtilAPI

	// Capture the arguments passed to Install and verify checkUpdates is false when explicitly set
	coreAPIMock.EXPECT().Install(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
		checkUpdates, ok := args[metadata.ArgCheckUpdates].(bool)
		assert.True(t, ok, "ArgCheckUpdates should be a bool")
		assert.False(t, checkUpdates, "ArgCheckUpdates should be false when the ini file overrides this")

		return "OK", nil
	})
	coreAPI = coreAPIMock

	// Run install with no --check-updates flag
	rootCmd.SetArgs([]string{"install", "test-pkg"})
	slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
}

// TestInstallCheckUpdatesFalseWhenIniSettings verifies that when user does not set --check-updates
// on the command line but it is in the settings ini file that we use that value
func TestInstallCheckUpdatesExplicitSettingsWins(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	utilAPICopy := utilAPI
	defer func(copyAPI util.UtilAPI) {
		utilAPI = copyAPI
	}(utilAPICopy)
	utilAPI = mockUtilAPI

	// Create temp file for settings ini file
	mockUtilAPI.EXPECT().GetSettings().Return(map[string]string{"checkUpdates": "false"}).AnyTimes()
	mockUtilAPI.EXPECT().ValidateRefs(gomock.Any()).Return(nil).AnyTimes()

	explicitSettingsFile := "slt/settings.ini"
	mockUtilAPI.EXPECT().LoadSettings(explicitSettingsFile).Return(map[string]string{"checkUpdates": "true"}, nil).AnyTimes()

	// Capture the arguments passed to Install and verify checkUpdates is false when explicitly set
	coreAPIMock.EXPECT().Install(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
		checkUpdates, ok := args[metadata.ArgCheckUpdates].(bool)
		assert.True(t, ok, "ArgCheckUpdates should be a bool")
		assert.True(t, checkUpdates, "ArgCheckUpdates should be true when the ini file overrides this")

		return "OK", nil
	})
	coreAPI = coreAPIMock

	// Run install with --settings flag
	rootCmd.SetArgs([]string{"install", "test-pkg", "--settings", explicitSettingsFile})
	slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
}

func TestValidateSltRefs(t *testing.T) {
	prevUtilAPI := utilAPI
	utilAPI = util.NewUtilAPI()
	defer func() { utilAPI = prevUtilAPI }()

	t.Run("nil and empty slice are valid", func(t *testing.T) {
		assert.NoError(t, validateSltRefs(nil))
		assert.NoError(t, validateSltRefs([]string{}))
	})

	validCases := []string{
		"pkgA",
		"  pkgA  ",
		"pkgA/~",
		"pkgA/1.2.3",
		"pkgA/1.2.3|prerelease",
		"gecko-sdk/~@wisun/stable|prerelease",
		"pkgA/~1|prerelease",
		"pkgA/1.2.3@my-user/my-channel|prerelease",
		"tool-commander|force|tool-requires",
		"gecko-sdk/4.5.0-ifc1@matter|tool-requires|force|prerelease",
		"com.vendor.feature",
		"slc_cli/1.2.3",
		"pkgA@user",
		"pkgA/1.2.3-beta.2",
		"pkgA/>=1.2.3",
		"pkgA/1.2.3|force",
	}
	for _, ref := range validCases {
		t.Run("valid: "+ref, func(t *testing.T) {
			assert.NoError(t, validateSltRefs([]string{ref}), "ref %q should be valid", ref)
		})
	}

	invalidCases := []struct {
		ref         string
		errContains string
	}{
		{"", "empty"},
		{"   ", "empty"},
		{"pkg /1.2.3", "whitespace"},
		{"pkg\t1.2.3", "whitespace"},
		{"pkgA/", "missing version after '/'"},
		{"/1.2.3", "missing id before '/'"},
		{"pkgA@", "missing user/channel after '@'"},
		{"@user", "missing id before '@'"},
		{"pkgA@user/chan/extra", "user/channel must be in form"},
		{"pkgA@user!", "invalid character"},
		{"pkgA@user/ch!", "invalid character"},
		{"bad!", "invalid character"},
		{"pkgA|", "empty qualifier"},
		{"pkgA||force", "empty qualifier"},
		{"pkgA|unknown", "unknown qualifier"},
		{"pkgA|force|force", "duplicate qualifier"},
		{"pkgA/1.*.3", "invalid version"},
		{"pkgA/1.2.^3", "invalid version"},
		{"|force", "missing id"},
	}
	for _, tc := range invalidCases {
		t.Run("invalid: "+tc.ref, func(t *testing.T) {
			err := validateSltRefs([]string{tc.ref})
			if assert.Error(t, err, "ref %q should be invalid", tc.ref) {
				assert.Contains(t, err.Error(), tc.errContains)
			}
		})
	}

	t.Run("first invalid ref aborts validation", func(t *testing.T) {
		err := validateSltRefs([]string{"pkgA", "bad!", "pkgB"})
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "bad!")
		}
	})
}

func TestResolveCheckUpdates(t *testing.T) {
	tests := []struct {
		name        string
		flagChanged bool
		flagValue   bool
		settings    map[string]string
		want        bool
	}{
		{
			name:        "explicit flag true wins over settings false",
			flagChanged: true,
			flagValue:   true,
			settings:    map[string]string{metadata.ArgCheckUpdates: "false"},
			want:        true,
		},
		{
			name:        "explicit flag false wins over settings true",
			flagChanged: true,
			flagValue:   false,
			settings:    map[string]string{metadata.ArgCheckUpdates: "true"},
			want:        false,
		},
		{
			name:        "settings false overrides default true when flag unchanged",
			flagChanged: false,
			flagValue:   true,
			settings:    map[string]string{metadata.ArgCheckUpdates: "false"},
			want:        false,
		},
		{
			name:        "settings true overrides when flag unchanged",
			flagChanged: false,
			flagValue:   true,
			settings:    map[string]string{metadata.ArgCheckUpdates: "true"},
			want:        true,
		},
		{
			name:        "keeps default when settings omit checkUpdates",
			flagChanged: false,
			flagValue:   true,
			settings:    map[string]string{},
			want:        true,
		},
		{
			name:        "nil settings keeps default",
			flagChanged: false,
			flagValue:   true,
			settings:    nil,
			want:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, resolveCheckUpdates(tt.flagChanged, tt.flagValue, tt.settings))
		})
	}
}
