/*******************************************************************************
 * @file
 * @brief Tests parsing of Conan package IDs, channels, and command arguments.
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
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slt/wing/w_go"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

func Setup_Tests(t *testing.T) {
	// Suite-level fixture must outlive this setup test (Teardown_Tests removes it).
	// Do not use TempDir here — that registers cleanup when the setup test ends.
	tempDir := slttestlib.SharedDir("conan_setup")
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(tempDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// create zip with conan config resources
	createZipErr := w_go.Zip(tempDir, filepath.Join(tempDir, CONAN_CFG_ZIP_FILENAME))
	if createZipErr != nil {
		t.Errorf("Failed to create test ZIP with config resources. Error: %v\n", createZipErr)
	}

	// store path to directory with conan config resources in
	// enviornment variables that methods can access for tests
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, tempDir)

	// track path to dir with resources so we
	// can delete resources after tests complete
	SLT_CONAN_TEST_RESOURCES_PATH = tempDir
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, tempDir)

	// set global var to indicate unit tests are running
	// this will disable and avoid executing logic that
	// we don't want to execute during tests
	CONAN_TESTS_RUNNING = true

	TestInitialize_ConanHome_DetectProfile_Map = map[string]string{
		"os":   runtime.GOOS,
		"arch": runtime.GOARCH,
	}
	TestInitialize_ConanHome_DetectProfile_Err = ""

	Init_TestSecurity_ConanRemotes()
	//fmt.Printf("SETENV SltConanHomeEnvVarName=%s\n", tempDir)
}

func Init_TestSecurity_ConanRemotes() {
	remotesJsonArray := ExtractRemotesJsonArrayStr(GetRemotesJsonContents())
	TestSecurity_ConanRemotes, _ = ParseRemotesJson(remotesJsonArray)
}

func Teardown_Tests(t *testing.T) {

	//testTempDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	//fmt.Printf("GETENV SltConanHomeEnvVarName=%s\n", testTempDir)
	os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
	os.Unsetenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// delete dir with conan config resources  after tests complete
	if len(SLT_CONAN_TEST_RESOURCES_PATH) > 0 {
		rmErr := os.RemoveAll(SLT_CONAN_TEST_RESOURCES_PATH)
		if rmErr != nil {
			fmt.Printf("Error deleting test resources: %v\n", rmErr)
			t.Errorf("Teardown: Failed to remove test resources.\nDirectory: %s\nError: %v\n", SLT_CONAN_TEST_RESOURCES_PATH, rmErr)
		}
		SLT_CONAN_TEST_RESOURCES_PATH = ""
	}
	TestSecurity_ConanRemotes = nil
	TestInitialize_ConanHome_DetectProfile_Map = nil

	CONAN_TESTS_RUNNING = false
}

/*
Set any settings used by this test suite
*/
func TestCommon_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
*
Test Case: verify getPkgNameAndVersion() method formats each supported package reference shape.
*/
func TestCommon_ConanPkgRef_GetPkgNameAndVersion(t *testing.T) {
	tests := []struct {
		name     string
		pkg      ConanPkgRef
		expected string
	}{
		{name: "complete reference", pkg: ConanPkgRef{Name: "pkg", Version: "1.0.0", User: "silabs", Channel: "stable"}, expected: "pkg/1.0.0@silabs/stable"},
		{name: "reference without channel", pkg: ConanPkgRef{Name: "pkg", Version: "1.0.0", User: "silabs"}, expected: "pkg/1.0.0@silabs"},
		{name: "reference without user", pkg: ConanPkgRef{Name: "pkg", Version: "1.0.0"}, expected: "pkg/1.0.0@silabs"},
		{name: "name only", pkg: ConanPkgRef{Name: "pkg"}, expected: "pkg/[>0]@silabs"},
		{name: "empty reference", pkg: ConanPkgRef{}, expected: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if actual := test.pkg.getPkgNameAndVersion(); actual != test.expected {
				t.Errorf("Expected package reference %q, got %q", test.expected, actual)
			}
		})
	}
}

/*
*
Test Case: verify getPkgNameAndVersion() method preserves a channel when no user is supplied.
*/
func TestCommon_ConanPkgRef_GetPkgNameAndVersion_ChannelWithoutUser(t *testing.T) {
	// Create a reference with a channel but without an explicit user.
	pkgRef := ConanPkgRef{Name: "sdk", Version: "1.2.3", Channel: "2026-12"}
	// Format the reference for a Conan list query.
	actualRef := pkgRef.getPkgNameAndVersion()
	// Verify the formatter inserts the default user before the channel.
	assert.Equal(t, "sdk/1.2.3@"+PKG_DEFAULT_USER+"/2026-12", actualRef)
}

/*
*
Test Case: verify ApplyReleaseStream() method populates only empty reference channels.
*/
func TestCommon_ApplyReleaseStream_Sucess_PopulateEmptyChannel(t *testing.T) {
	// Create references with an empty and an explicit channel.
	pkgRefs := []ConanPkgRef{
		{Name: "sdk", Version: "1.2.3", User: "silabs"},
		{Name: "sdk", Version: "2.0.0", User: "silabs", Channel: "2027-06"},
	}
	// Apply the requested release stream to the reference collection.
	ApplyReleaseStream(pkgRefs, "2026-12")
	// Verify the empty channel receives the release stream.
	assert.Equal(t, "2026-12", pkgRefs[0].Channel)
	// Verify an explicit channel takes precedence over the release stream.
	assert.Equal(t, "2027-06", pkgRefs[1].Channel)
}

/*
Test Case: UpdatePkgData replaces all mutable Conan package reference fields.

@param t test context.
*/
func TestCommon_ConanPkgRef_UpdatePkgData(t *testing.T) {
	// 1. Create an existing package with values to replace.
	existingPkg := ConanPkgRef{
		Name:           "old-pkg",
		Version:        "1.0.0",
		User:           "old-user",
		Channel:        "old-channel",
		Flags:          []string{FLAG_PRERELEASE},
		IsPrerelease:   true,
		IsForce:        true,
		IsAll:          true,
		RecipeRevision: "old-recipe-revision",
		ConanPkgId:     "old-package-id",
		InstallPath:    "old-install-path",
	}

	// 2. Create replacement values for every mutable field.
	newPkg := ConanPkgRef{
		Name:           "new-pkg",
		Version:        "2.0.0",
		User:           "new-user",
		Channel:        "new-channel",
		Flags:          []string{FLAG_FORCE, FLAG_TOOL_REQUIRES},
		IsPrerelease:   false,
		IsForce:        false,
		IsAll:          false,
		RecipeRevision: "new-recipe-revision",
		ConanPkgId:     "new-package-id",
		InstallPath:    "new-install-path",
	}

	// 3. Update the existing package.
	existingPkg.UpdatePkgData(newPkg)

	// 4. Verify every mutable field was replaced.
	assert.Equal(t, newPkg.Name, existingPkg.Name)
	assert.Equal(t, newPkg.Version, existingPkg.Version)
	assert.Equal(t, newPkg.User, existingPkg.User)
	assert.Equal(t, newPkg.Channel, existingPkg.Channel)
	assert.Equal(t, newPkg.Flags, existingPkg.Flags)
	assert.Equal(t, newPkg.IsPrerelease, existingPkg.IsPrerelease)
	assert.Equal(t, newPkg.IsForce, existingPkg.IsForce)
	assert.Equal(t, newPkg.IsAll, existingPkg.IsAll)
	assert.Equal(t, newPkg.RecipeRevision, existingPkg.RecipeRevision)
	assert.Equal(t, newPkg.ConanPkgId, existingPkg.ConanPkgId)
	assert.Equal(t, newPkg.InstallPath, existingPkg.InstallPath)
}

/*
Unit Test: isCheckUpdatesNotNeeded returns true when a recipe revision is present.
*/
func TestCommon_ConanPkgRef_IsCheckUpdatesNotNeeded_RecipeRevisionPresent(t *testing.T) {
	// 1. Create references with recipe revisions and optional fields.
	testCases := []struct {
		name string
		pkg  ConanPkgRef
	}{
		{
			name: "complete reference",
			pkg: ConanPkgRef{
				Name: "sdk", Version: "1.2.3", User: "silabs", Channel: "2026-12",
				RecipeRevision: "recipe-revision",
			},
		},
		{
			name: "reference without channel",
			pkg: ConanPkgRef{
				Name: "sdk", Version: "1.2.3", User: "silabs",
				RecipeRevision: "recipe-revision",
			},
		},
		{
			name: "reference with Conan package ID",
			pkg: ConanPkgRef{
				Name: "sdk", Version: "1.2.3", User: "silabs",
				RecipeRevision: "recipe-revision", ConanPkgId: "conan-package-id",
			},
		},
		{
			name: "recipe revision only",
			pkg:  ConanPkgRef{RecipeRevision: "recipe-revision"},
		},
	}

	// 2. Invoke the update-check predicate for every reference.
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := testCase.pkg.isCheckUpdatesNotNeeded()

			// 3. Verify recipe revision suppresses update checks.
			assert.True(t, actual)
		})
	}
}

/*
Unit Test: isCheckUpdatesNotNeeded returns false when a recipe revision is absent.

@param t test context.
*/
func TestCommon_ConanPkgRef_IsCheckUpdatesNotNeeded_RecipeRevisionMissing(t *testing.T) {
	// 1. Create references without recipe revisions.
	testCases := []struct {
		name string
		pkg  ConanPkgRef
	}{
		{
			name: "complete reference",
			pkg:  ConanPkgRef{Name: "sdk", Version: "1.2.3", User: "silabs", Channel: "stable"},
		},
		{
			name: "minimal reference",
			pkg:  ConanPkgRef{Name: "sdk"},
		},
		{
			name: "empty reference",
			pkg:  ConanPkgRef{},
		},
	}

	// 2. Invoke the update-check predicate for every reference.
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := testCase.pkg.isCheckUpdatesNotNeeded()

			// 3. Verify references without revisions require update checks.
			assert.False(t, actual)
		})
	}
}

func TestCommon_UpdatePkgData_ModifyValues(t *testing.T) {
	// existing package ID values
	existingPkg := ConanPkgRef{Name: "simplicity-commander", Version: "", User: "", Channel: "", IsPrerelease: true, IsForce: false, IsAll: false}
	// new packaage ID values
	newPkgValues := ConanPkgRef{Name: "simplicity-commander", Version: "1.17.3", User: "silabs", Channel: "stable", IsPrerelease: true, IsForce: false, IsAll: false}

	// update values
	existingPkg.UpdatePkgData(newPkgValues)

	// Verify Name
	if !strings.EqualFold(existingPkg.Name, newPkgValues.Name) {
		t.Errorf("Expected pkg names to match.\nExisting: %s\nNew: %s\n", existingPkg.Name, newPkgValues.Name)
	}
	// Verify Version
	if !strings.EqualFold(existingPkg.Version, newPkgValues.Version) {
		t.Errorf("Expected pkg version to match.\nExisting: %s\nNew: %s\n", existingPkg.Version, newPkgValues.Version)
	}
	// Verify User
	if !strings.EqualFold(existingPkg.User, newPkgValues.User) {
		t.Errorf("Expected pkg user to match.\nExisting: %s\nNew: %s\n", existingPkg.User, newPkgValues.User)
	}
	// Verify Channel
	if !strings.EqualFold(existingPkg.Channel, newPkgValues.Channel) {
		t.Errorf("Expected pkg channel to match.\nExisting: %s\nNew: %s\n", existingPkg.Channel, newPkgValues.Channel)
	}
}

func TestCommon_GetIdsString_MultiplePkgs(t *testing.T) {
	// 1. create array with packages that do and do not contain user & channel names
	var pkgs []ConanPkgRef
	pkg1 := ConanPkgRef{Name: "simplicity-commander", Version: "1.17.3", User: "", Channel: "", IsPrerelease: false, IsForce: false, IsAll: false}
	pkg2 := ConanPkgRef{Name: "gecko-sdk", Version: "4.4.0", User: "", Channel: "", IsPrerelease: false, IsForce: false, IsAll: false}
	pkg3 := ConanPkgRef{Name: "slc_cli", Version: "5.8.0.0", User: "studio", Channel: "release", IsPrerelease: true, IsForce: false, IsAll: false}

	pkgs = append(pkgs, pkg1)
	pkgs = append(pkgs, pkg2)
	pkgs = append(pkgs, pkg3)

	// 2. execute method to test behavior
	actualValue := GetIdsString(pkgs)

	// 3. verify test results
	expectedValue := "simplicity-commander/1.17.3@silabs;gecko-sdk/4.4.0@silabs;slc_cli/5.8.0.0@studio/release"

	if !strings.EqualFold(expectedValue, actualValue) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedValue, actualValue)
	}
}

func TestCommon_ParseIds_MultiplePkgs(t *testing.T) {
	// 1. set inputs - exclude user & channel from simplicity-comannder & gecko-sdk package IDs,
	// which retain the list parser's wildcard user behavior
	ids := "simplicity-commander/1.17.3;gecko-sdk/4.4.0;slc_cli/5.8.0.0@studio/release"

	// 2. execute method to test behavior
	isSearchAllRemotes := false
	actualPkgs := ParseIds(ids, isSearchAllRemotes)

	// 1. create array with packages that do and do not contain user & channel names
	var expectedPkgs []ConanPkgRef
	pkg1 := ConanPkgRef{Name: "simplicity-commander", Version: "1.17.3", User: "*", Channel: "", IsPrerelease: false, IsForce: false, IsAll: false}
	pkg2 := ConanPkgRef{Name: "gecko-sdk", Version: "4.4.0", User: "*", Channel: "", IsPrerelease: false, IsForce: false, IsAll: false}
	pkg3 := ConanPkgRef{Name: "slc_cli", Version: "5.8.0.0", User: "studio", Channel: "release", IsPrerelease: false, IsForce: false, IsAll: false}

	expectedPkgs = append(expectedPkgs, pkg1)
	expectedPkgs = append(expectedPkgs, pkg2)
	expectedPkgs = append(expectedPkgs, pkg3)

	for index, actualPkg := range actualPkgs {
		actualId := actualPkg.getPkgNameAndVersion()
		expectedId := expectedPkgs[index].getPkgNameAndVersion()
		if !strings.EqualFold(expectedId, actualId) {
			t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedId, actualId)
		}
	}

}

/*
Unit test updatePackageIdToLatestVersion(): test case where array with zero packages
is provided
*/
func TestCommon_updatePackageIdToLatestVersion_ZeroPkgs(t *testing.T) {
	// 1. create array with zero packages
	var expectedPkgs []ConanPkgRef
	searchAllRemotes := "*"
	latestPkgIds := UpdatePackageIdsWithLatestVersion(expectedPkgs, searchAllRemotes, []string{})

	if len(expectedPkgs) > 0 {
		t.Errorf("Expected array of packages to be empty, but it was not. Size: %v", len(expectedPkgs))
	}
	if latestPkgIds != nil {
		t.Errorf("Expected no latest package IDs, but got: %v", latestPkgIds)
	}
}

/*
Unit test updatePackageIdToLatestVersion(): test case where array with multiple packages
and all packages have all values
*/
func TestCommon_updatePackageIdToLatestVersion_AllPkgsWithNoMissingValues(t *testing.T) {
	// create array with multiple packages and each package ID
	// has values for all fields: name/version@user/channel
	var actualPkgs []ConanPkgRef
	pkg1 := ConanPkgRef{Name: "simplicity-commander", Version: "1.17.3", User: PKG_DEFAULT_USER, Channel: PKG_DEFAULT_CHANNEL, IsPrerelease: false, IsForce: false, IsAll: false}
	pkg2 := ConanPkgRef{Name: "gecko-sdk", Version: "4.4.0", User: PKG_DEFAULT_USER, Channel: PKG_DEFAULT_CHANNEL, IsPrerelease: false, IsForce: false, IsAll: false}
	pkg3 := ConanPkgRef{Name: "slc_cli", Version: "5.8.0.0", User: "studio", Channel: "release", IsPrerelease: false, IsForce: false, IsAll: false}

	actualPkgs = append(actualPkgs, pkg1)
	actualPkgs = append(actualPkgs, pkg2)
	actualPkgs = append(actualPkgs, pkg3)

	searchAllRemotes := "*"

	latestPkgIds := UpdatePackageIdsWithLatestVersion(actualPkgs, searchAllRemotes, []string{})

	// verify correct count of packages
	if len(actualPkgs) != 3 {
		t.Errorf("Expected array of 3 packages, but it was different size. Size: %v", len(actualPkgs))
	}
	if latestPkgIds != nil {
		t.Errorf("Expected no latest package IDs, but got: %v", latestPkgIds)
	}

	// verify all package IDs are unchanged
	expectedPkgId := fmt.Sprintf("%s/%s@%s/%s", "simplicity-commander", "1.17.3", PKG_DEFAULT_USER, PKG_DEFAULT_CHANNEL)
	if !strings.EqualFold(expectedPkgId, actualPkgs[0].getPkgNameAndVersion()) {
		t.Errorf("Expected package IDs to match.\nExpected: %s\nActual: %s\n", expectedPkgId, actualPkgs[0].getPkgNameAndVersion())
	}
	expectedPkgId = fmt.Sprintf("%s/%s@%s/%s", "gecko-sdk", "4.4.0", PKG_DEFAULT_USER, PKG_DEFAULT_CHANNEL)
	if !strings.EqualFold(expectedPkgId, actualPkgs[1].getPkgNameAndVersion()) {
		t.Errorf("Expected package IDs to match.\nExpected: %s\nActual: %s\n", expectedPkgId, actualPkgs[1].getPkgNameAndVersion())
	}
	expectedPkgId = fmt.Sprintf("%s/%s@%s/%s", "slc_cli", "5.8.0.0", "studio", "release")
	if !strings.EqualFold(expectedPkgId, actualPkgs[2].getPkgNameAndVersion()) {
		t.Errorf("Expected package IDs to match.\nExpected: %s\nActual: %s\n", expectedPkgId, actualPkgs[2].getPkgNameAndVersion())
	}
}

/*
Unit test updatePackageIdToLatestVersion(): test case where array with one packages
with missing values
*/
func TestCommon_updatePackageIdToLatestVersion_OnePkgsWithMissingValues(t *testing.T) {
	// create an isolated Conan home for temporary remotes merging
	createTempConanHomeWithRemotes(t)

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe list --format json --remote * *}
	// progress is written to stderr and output is written to stdout
	stderrSimulatedOutput := `Connecting to remote 'stable' anonymously
Found 1 pkg/version recipes matching simplicity-commander/* in stable
Connecting to remote 'testing' anonymously
Found 0 pkg/version recipes matching simplicity-commander/* in testing
Connecting to remote 'development' anonymously
Found 3 pkg/version recipes matching simplicity-commander/* in development`
	stdoutSimulatedOutput := `{
		"stable": {
			"simplicity-commander/1.15.1@silabs/slt-demo": {}
		},
		"testing": {},
		"development": {
			"simplicity-commander/1.16.2@silabs/slt-demo": {},
			"simplicity-commander/1.16.3@silabs/slt-demo": {},
			"simplicity-commander/1.17.3@silabs/slt-demo": {}
		}
	}`
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"list", "--id", "simplicity-commander", "--remote", "*", "--latest-pkgs"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestList_ProgressStdout_Logger,
		&TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters,
		&ListProgressStderrWriters)

	// create array with multiple packages and each package ID
	// has values for all fields: name/version@user/channel
	var existingPkgs []ConanPkgRef
	pkg1 := ConanPkgRef{Name: "simplicity-commander", Version: "*", User: "*", Channel: "*", IsPrerelease: true, IsForce: false, IsAll: false}
	originalPkg1 := pkg1

	existingPkgs = append(existingPkgs, pkg1)

	searchAllRemotes := "*"
	latestPkgIds := UpdatePackageIdsWithLatestVersion(existingPkgs, searchAllRemotes, []string{})

	// verify the latest package ID is returned
	expectedPkgId := fmt.Sprintf("%s/%s@%s/%s", "simplicity-commander", "1.17.3", PKG_DEFAULT_USER, "slt-demo")
	if len(latestPkgIds) != 1 {
		t.Fatalf("Expected one latest package ID, but got: %v", latestPkgIds)
	}
	if !strings.EqualFold(expectedPkgId, latestPkgIds[0].getPkgNameAndVersion()) {
		t.Errorf("Expected package IDs to match.\nExpected: %s\nActual: %s\n", expectedPkgId, latestPkgIds[0].getPkgNameAndVersion())
	}

	// verify lookup does not mutate the provided package
	assert.Equal(t, originalPkg1, existingPkgs[0])

	// Clean up - reset global vars
	Reset_List_Test_GlobalVars()
}

// TestCommon_UpdatePackageIdsWithLatestVersion_TemporaryRemoteURLs verifies lookup with replacement remotes.
func TestCommon_UpdatePackageIdsWithLatestVersion_TemporaryRemoteURLs(t *testing.T) {
	// Arrange a Conan home whose original remotes must be restored after lookup.
	conanHome := createTempConanHomeWithRemotes(t)
	tempRemoteURLs := []string{
		"https://silabs.com/conan/stable",
		"https://silabs.com/conan/testing",
		"https://silabs.com/conan/development",
	}
	defer Reset_List_Test_GlobalVars()

	// Configure the simulated Conan list output returned by all temporary remotes.
	stderrSimulatedOutput := `Connecting to remote 'stable' anonymously
Found 1 pkg/version recipes matching simplicity-commander/* in stable
Connecting to remote 'testing' anonymously
Found 0 pkg/version recipes matching simplicity-commander/* in testing
Connecting to remote 'development' anonymously
Found 3 pkg/version recipes matching simplicity-commander/* in development`
	stdoutSimulatedOutput := `{
		"stable": {
			"simplicity-commander/1.15.1@silabs/slt-demo": {}
		},
		"testing": {},
		"development": {
			"simplicity-commander/1.16.2@silabs/slt-demo": {},
			"simplicity-commander/1.16.3@silabs/slt-demo": {},
			"simplicity-commander/1.17.3@silabs/slt-demo": {}
		}
	}`
	args := []string{"list", "--id", "simplicity-commander", "--remote", "*", "--latest-pkgs"}
	Setup_Executor_For_Tests(&args, stdoutSimulatedOutput, stderrSimulatedOutput, "", "0ms",
		&TestList_ProgressStdout_Logger, &TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters, &ListProgressStderrWriters)

	// Resolve the wildcard reference while using the supplied temporary remotes.
	originalPkg := ConanPkgRef{
		Name: "simplicity-commander", Version: "*", User: "*", Channel: "*", IsPrerelease: true,
	}
	pkgIds := []ConanPkgRef{originalPkg}
	latestPkgIds := UpdatePackageIdsWithLatestVersion(pkgIds, "*", tempRemoteURLs)

	// Verify the latest package is returned without mutating the lookup input.
	if len(latestPkgIds) != 1 {
		t.Fatalf("Expected one latest package ID, but got: %v", latestPkgIds)
	}
	expectedPkgID := "simplicity-commander/1.17.3@silabs/slt-demo"
	assert.Equal(t, expectedPkgID, latestPkgIds[0].getPkgNameAndVersion())
	assert.Equal(t, originalPkg, pkgIds[0])

	// Verify the original remotes file was restored and its backup was consumed.
	restoredRemotes, err := os.ReadFile(filepath.Join(conanHome, USER_REMOTES_JSON_FILENAME))
	if err != nil {
		t.Fatalf("failed to read restored remotes: %v", err)
	}
	assert.Contains(t, string(restoredRemotes), `"name": "stable"`)
	_, backupErr := os.Stat(filepath.Join(conanHome, "remotes_backup.json"))
	assert.True(t, os.IsNotExist(backupErr), "expected temporary remotes backup to be removed")
}

/*
Unit Test: multiple tests for IsDirectory()
*/
func TestCommon_IsDirectory(t *testing.T) {
	// IsDirectory(directory)
	tempDir := slttestlib.TempDir(t)
	isDir, isDirErr := IsDirectory(tempDir)

	if isDirErr != nil {
		t.Errorf("Unexpected error while checking IsDirectory('%s')\n", tempDir)
	}
	if !isDir {
		t.Errorf("Expected IsDirectory('%s') == true, but was false.\n", tempDir)
	}

	// IsDirectory(file)
	testFile := filepath.Join(tempDir, "testDir.txt")
	writeFileTestConanExeErr := os.WriteFile(testFile, []byte(""), 0775)
	if writeFileTestConanExeErr != nil {
		t.Errorf("Failed to create test file: %s", testFile)
	}
	isDir, isDirErr = IsDirectory(testFile)

	if isDirErr != nil {
		t.Errorf("Unexpected error while checking IsDirectory('%s')\n", tempDir)
	}
	if isDir {
		t.Errorf("Expected IsDirectory('%s') == false, but was true.\n", testFile)
	}

	// IsDirectory(file) -> error
	testFile = filepath.Join(tempDir, "nonExistentFile.txt")

	// trigger error by using non-existent file with os.Stat()
	_, isDirErr = IsDirectory(testFile)
	if errors.Is(isDirErr, nil) {
		t.Errorf("Unexpected error while checking IsDirectory('%s')\n", tempDir)
	}
}

/*
Unit Test: test failure when arg URL is empty string for DownloadFileFromServer()
*/
func TestCommon_DownloadFileFromServer_Fail_EmptyUrl(t *testing.T) {
	url := ""
	destDir := ""
	destFilename := ""
	_, downloadErr := DownloadFileFromServer(url, destDir, destFilename)

	expectedErrMsg := "error: URL is empty string"
	if errors.Is(downloadErr, nil) || (downloadErr != nil && !strings.EqualFold(expectedErrMsg, downloadErr.Error())) {
		t.Errorf("Expected error to match. Expected:%s\nActual: %s\n", expectedErrMsg, downloadErr.Error())
	}
}

/*
Unit Test: test failure when arg destDir is non-existent directory for DownloadFileFromServer()
*/
func TestCommon_DownloadFileFromServer_Fail_NonExistDestDir(t *testing.T) {
	url := "http://domain/file"
	destDir := "/path/to/directory"
	destFilename := ""
	_, downloadErr := DownloadFileFromServer(url, destDir, destFilename)

	// expect error returned
	if errors.Is(downloadErr, nil) {
		t.Error("Expected error but was nil")
	}

	// confirm expected error
	expectedErrMsgPrefix := ERR_MSG_DOWNLOAD_DEST_NOT_DIR
	if !strings.HasPrefix(downloadErr.Error(), expectedErrMsgPrefix) {
		t.Errorf("Expected error to match. \nExpected:%s\nActual: %s\n", expectedErrMsgPrefix, downloadErr.Error())
	}
}

/*
Unit Test: test failure when arg URL refers to non-exsitent artifact for DownloadFileFromServer()
*/
func TestCommon_DownloadFileFromServer_Fail_DownloadFailed(t *testing.T) {
	// Create a mock HTTP server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Mock response"))
	}))
	defer mockServer.Close()

	destDir := slttestlib.TempDir(t)
	destFilename := ""

	TestCommon_Download_Err5 = "download failure"

	_, downloadErr := DownloadFileFromServer(mockServer.URL, destDir, destFilename)

	// expect error returned
	if errors.Is(downloadErr, nil) {
		t.Error("Expected error but was nil")
	}

	// confirm expected error
	expectedErrMsgPrefix := ERR_MSG_DOWNLOAD_FAILED

	if !strings.HasPrefix(downloadErr.Error(), expectedErrMsgPrefix) {
		t.Errorf("Expected error to match. \nExpected Prefix:%s\nActual: %s\n", expectedErrMsgPrefix, downloadErr.Error())
	}

	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test failure when creating download file for DownloadFileFromServer()
*/
func TestCommon_DownloadFileFromServer_Fail_ErrorCreateDownloadFile(t *testing.T) {
	// Create a mock HTTP server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Mock response"))
	}))
	defer mockServer.Close()

	destDir := slttestlib.TempDir(t)
	destFilename := ""

	TestCommon_Download_Err1 = "Error creating donwload file"

	_, downloadErr := DownloadFileFromServer(mockServer.URL, destDir, destFilename)

	// expect error returned
	if errors.Is(downloadErr, nil) {
		t.Error("Expected error but was nil")
	}

	// confirm expected error
	expectedErrMsgPrefix := ERR_MSG_DOWNLOAD_CREATE_FAILED

	if !strings.HasPrefix(downloadErr.Error(), expectedErrMsgPrefix) {
		t.Errorf("Expected error to match. \nExpected Prefix:%s\nActual: %s\n", expectedErrMsgPrefix, downloadErr.Error())
	}
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test failure when creating download file for DownloadFileFromServer()
*/
func TestCommon_DownloadFileFromServer_Fail_HttpResponse(t *testing.T) {
	// Create a mock HTTP server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusBadRequest) // HTTP 400
		w.Write([]byte("Mock response"))
	}))
	defer mockServer.Close()

	destDir := slttestlib.TempDir(t)
	destFilename := ""

	_, downloadErr := DownloadFileFromServer(mockServer.URL, destDir, destFilename)

	// expect error returned
	if errors.Is(downloadErr, nil) {
		t.Error("Expected error but was nil")
	}

	// confirm expected error
	expectedErrMsgPrefix := fmt.Sprintf(ERR_MSG_DOWNLOAD_FAIL_RESPONSE, mockServer.URL, "")

	if !strings.HasPrefix(downloadErr.Error(), expectedErrMsgPrefix) {
		t.Errorf("Expected error to match. \nExpected Prefix:%s\nActual Error: %s\n",
			expectedErrMsgPrefix, downloadErr.Error())
	}
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test failure when writing data to download file for DownloadFileFromServer()
*/
func TestCommon_DownloadFileFromServer_Fail_ErrorWriteDownloadFile(t *testing.T) {
	// Create a mock HTTP server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Mock response"))
	}))
	defer mockServer.Close()

	destDir := slttestlib.TempDir(t)
	destFilename := ""

	TestCommon_Download_Err2 = "Error writing donwload file"

	_, downloadErr := DownloadFileFromServer(mockServer.URL, destDir, destFilename)

	// expect error returned
	if errors.Is(downloadErr, nil) {
		t.Error("Expected error but was nil")
	}

	// confirm expected error
	expectedErrMsgPrefix := ERR_MSG_DOWNLOAD_WRITE_FAILED
	if !strings.HasPrefix(downloadErr.Error(), expectedErrMsgPrefix) {
		t.Errorf("Expected error to match. \nExpected Prefix: %s\nActual: %s\n", expectedErrMsgPrefix, downloadErr.Error())
	}

	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test failure when download file size is zero bytes for DownloadFileFromServer()
*/
func TestCommon_DownloadFileFromServer_Fail_ErrorEmptyDownloadFile(t *testing.T) {
	// Create a mock HTTP server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Mock response"))
	}))
	defer mockServer.Close()

	destDir := slttestlib.TempDir(t)
	destFilename := ""

	TestCommon_Download_Err3 = "Error set donwload file to zero bytes size"

	_, downloadErr := DownloadFileFromServer(mockServer.URL, destDir, destFilename)

	// expect error returned
	if errors.Is(downloadErr, nil) {
		t.Error("Expected error but was nil")
	}

	// confirm expected error
	expectedErrMsgPrefix := ERR_MSG_DOWNLOAD_ZERO_WRITE_FAILED
	if !strings.HasPrefix(downloadErr.Error(), expectedErrMsgPrefix) {
		t.Errorf("Expected error to match.\nExpected Prefix: %s\nActual: %s\n", expectedErrMsgPrefix, downloadErr.Error())
	}

	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test successful download file for DownloadFileFromServer()
*/
func TestCommon_DownloadFileFromServer_Success_DownloadFileCfgArchive(t *testing.T) {
	// Create a mock HTTP server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ZIP File Data Here"))
	}))
	//mockServer.URL = INITIALIZE_ZIP_URL
	defer mockServer.Close()
	//url := INITIALIZE_ZIP_URL
	destDir := slttestlib.TempDir(t)
	destFilename := "slt_conan_config_v0.2.0.zip"

	actualPath, downloadErr := DownloadFileFromServer(mockServer.URL, destDir, destFilename)

	// expected no error
	if downloadErr != nil {
		t.Errorf("Expected nil error. Error: %s\n", downloadErr.Error())
	}

	// confirm path to saved file
	expectedPath := filepath.Join(destDir, destFilename)
	if !strings.EqualFold(expectedPath, actualPath) {
		t.Errorf("Expected error to match.\nExpected: %s\nActual: %s\n", expectedPath, actualPath)
	}
}

/*
Unit Test: test failure when provided in malformed JSON to DecodeRemotesJson()
*/
func TestCommon_DecodeRemotesJson_Fail_MalformedJson(t *testing.T) {
	// malformed json - missing closing array ']'
	malformedJson := `{
		"remotes": [
		 {
		  "name": "gsdk-conan-prod",
		  "url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-prod",
		  "verify_ssl": true
		 }
	   }`

	remotes := DecodeRemotesJson([]byte(malformedJson))

	if len(remotes.Remotes) != 0 {
		t.Errorf("Expected zero remotes for malformed JSON.\nJSON: '%s'\nRemotes: %v\n", malformedJson, remotes)
	}
}

/*
Unit Test: test success when providing valid JSON to DecodeRemotesJson()
*/
func TestCommon_DecodeRemotesJson_Success_ValidJson(t *testing.T) {
	// malformed json - missing closing array ']'
	validJson := `{
		"remotes": [
		 {
		  "name": "gsdk-conan-production",
		  "url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
		  "verify_ssl": true,
		  "enabled": true
		 },
		 {
		  "name": "gsdk-conan-staging",
		  "url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-staging",
		  "verify_ssl": true,
		  "disabled": true
		 }
		]
	   }`

	remotes := DecodeRemotesJson([]byte(validJson))

	if len(remotes.Remotes) != 2 {
		t.Errorf("Expected one remote for malformed JSON.\nJSON: '%s'\nRemotes: %v\n", validJson, remotes)
	}

	expectedName1 := "gsdk-conan-production"
	expectedUrl1 := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	expectedVerifySsl1 := true

	if !strings.EqualFold(expectedName1, remotes.Remotes[0].Name) {
		t.Errorf("Expected remote name to match.\nExpected: '%s'\nActual: %v\n", expectedName1, remotes.Remotes[0].Name)
	}

	if !strings.EqualFold(expectedUrl1, remotes.Remotes[0].Url) {
		t.Errorf("Expected remote URL to match.\nExpected: '%s'\nActual: %v\n", expectedUrl1, remotes.Remotes[0].Url)
	}

	if expectedVerifySsl1 != remotes.Remotes[0].Verify_ssl {
		t.Errorf("Expected remote Verify_SSL status to match.\nExpected: %t\nActual: %t\n", expectedVerifySsl1, remotes.Remotes[0].Verify_ssl)
	}
	if remotes.Remotes[0].Enabled == nil || !*remotes.Remotes[0].Enabled {
		t.Errorf("Expected remote Enabled to be true but was nil or false. Value: %v\n", remotes.Remotes[0].Enabled)
	}

	expectedName2 := "gsdk-conan-staging"
	expectedUrl2 := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-staging"
	expectedVerifySsl2 := true

	if !strings.EqualFold(expectedName2, remotes.Remotes[1].Name) {
		t.Errorf("Expected remote name to match.\nExpected: '%s'\nActual: %v\n", expectedName2, remotes.Remotes[1].Name)
	}

	if !strings.EqualFold(expectedUrl2, remotes.Remotes[1].Url) {
		t.Errorf("Expected remote URL to match.\nExpected: '%s'\nActual: %v\n", expectedUrl2, remotes.Remotes[1].Url)
	}

	if expectedVerifySsl2 != remotes.Remotes[1].Verify_ssl {
		t.Errorf("Expected remote Verify_SSL status to match.\nExpected: %t\nActual: %t\n", expectedVerifySsl2, remotes.Remotes[1].Verify_ssl)
	}
	if remotes.Remotes[1].Disabled == nil || !*remotes.Remotes[1].Disabled {
		t.Errorf("Expected remote Disabled to be true but was nil or false. Value: %v\n", remotes.Remotes[1].Disabled)
	}
}

/*
Unit Test: test success when providing valid JSON to DecodeRemotesJson()
*/
func TestCommon_FindRemoteUrlByName_Success_ValidJson(t *testing.T) {
	// 1. setup JSON with remotes
	name1 := "production"
	url1 := "https://conan.silabs.net"
	name2 := "staging"
	url2 := "https://silabs.net/staging"
	name3 := "development"
	url3 := "https://silabs.net/development"
	validJson := fmt.Sprintf(`{
		"remotes": [
		 {
		  "name": "%s",
		  "url": "%s",
		  "verify_ssl": true
		 },
		 {
		  "name": "%s",
		  "url": "%s",
		  "verify_ssl": true
		 },
		 
		 {
		  "name": "%s",
		  "url": "%s",
		  "verify_ssl": true
		 }
		]
	   }`, name1, url1, name2, url2, name3, url3)

	// 2. convert remotes to objects
	decodedRemotes := DecodeRemotesJson([]byte(validJson))

	// 3. loop over remote names/urls to confirm correct results
	remoteNames := []string{name1, name2, name3, "unknown"}
	remoteUrls := []string{url1, url2, url3, ""}

	for index, name := range remoteNames {
		// test method behavior
		actualUrl := findRemoteUrlByName(name, decodedRemotes)

		// confirm expected result
		if !strings.EqualFold(remoteUrls[index], actualUrl) {
			t.Errorf("Expected URL to match for remote. Name: %s\nExpected URL: %s\nActual URL: %s\n",
				name, remoteUrls[index], actualUrl)
		}
	}
}

/*
Unit Test: test success when providing valid JSON to ExtractRemotesJsonArrayStr()
*/
func TestCommon_ExtractRemotesJsonArrayStr_Success_ValidJson(t *testing.T) {
	remotesJsonArr := `[
		 {
		  "name": "gsdk-conan-production",
		  "url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
		  "verify_ssl": true
		 }
		]`
	validJson := fmt.Sprintf(`{
		"remotes": %s
	   }`, remotesJsonArr)

	actualOutput := ExtractRemotesJsonArrayStr(validJson)

	if !strings.EqualFold(remotesJsonArr, actualOutput) {
		t.Errorf("Expected output to match.\nExpected:\n'%s'\nActual:\n'%s'", remotesJsonArr, actualOutput)
	}
}

/*
Unit Test: test error when providing invalid JSON to ExtractRemotesJsonArrayStr()
*/
func TestCommon_ExtractRemotesJsonArrayStr_Error_InvalidJson(t *testing.T) {
	// malformed JSON - missing ']'
	remotesJsonArr := `[
		 {
		  "name": "gsdk-conan-production",
		  "url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
		  "verify_ssl": true
		 }
		`
	validJson := fmt.Sprintf(`{
		"remotes": %s
	   }`, remotesJsonArr)

	actualOutput := ExtractRemotesJsonArrayStr(validJson)
	expectedOutput := "[]"
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected:\n'%s'\nActual:\n'%s'", expectedOutput, actualOutput)
	}
}

/*
Unit Test: test success when providing empty JSON to ExtractRemotesJsonArrayStr()
*/
func TestCommon_ExtractRemotesJsonArrayStr_Sucess_EmptyJson(t *testing.T) {

	emptyJson := ""

	actualOutput := ExtractRemotesJsonArrayStr(emptyJson)
	expectedOutput := "[]"

	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected:\n'%s'\nActual:\n'%s'", expectedOutput, actualOutput)
	}
}

/*
Unit test - PreProcessPkgIds(): test success for one packages IDs with only name
*/
func TestCommon_PreProcessPkgIds_Success_OnePkg_OnlyName(t *testing.T) {
	// 2. single package name
	name := "simplicity-commander"
	version := "*"
	input2 := "simplicity-commander"

	resultValues := PreProcessPkgIds(input2)
	result := &resultValues

	if len(*result) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input2)
	}

	if !strings.EqualFold((*result)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, (*result)[0])
	}

	if !strings.EqualFold((*result)[0].Version, version) {
		t.Errorf("Error. Expected pkg version to be set. Expected: [%s]\nActual: %v\n", version, (*result)[0])
	}

	if (*result)[0].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[0])
	}

	if (*result)[0].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[0])
	}
}

/*
Unit test - PreProcessPkgIds(): test success for one packages IDs that has version wildcarded
*/
func TestCommon_PreProcessPkgIds_Success_OnePkg_VersionWildcard(t *testing.T) {
	// 3. single package with name and version with wildcard
	name := "simplicity-commander"
	version := "1.16.*"
	input := "simplicity-commander/1.16.*"
	resultValues := PreProcessPkgIds(input)
	result := &resultValues

	if len(*result) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold((*result)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, (*result)[0])
	}

	if !strings.EqualFold((*result)[0].Version, version) {
		t.Errorf("Error. Expected pkg version to be set. Expected: [%s]\nActual: %v\n", version, (*result)[0])
	}

	if (*result)[0].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[0])
	}

	if (*result)[0].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[0])
	}
}

/*
Unit test - PreProcessPkgIds(): test success for one packages IDs that has version
*/
func TestCommon_PreProcessPkgIds_Success_OnePkg_Version(t *testing.T) {
	// 4. single package with name and version
	name := "simplicity-commander"
	version = "1.16.3"
	input := "simplicity-commander/1.16.3"
	resultValues := PreProcessPkgIds(input)
	result := &resultValues

	if len(*result) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold((*result)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, (*result)[0])
	}

	if !strings.EqualFold((*result)[0].Version, version) {
		t.Errorf("Error. Expected pkg version to be set. Expected: [%s]\nActual: %v\n", version, (*result)[0])
	}

	if (*result)[0].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[0])
	}

	if (*result)[0].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[0])
	}
}

/*
Unit test - PreProcessPkgIds(): test success for one packages IDs that has verion and prerelease flags
*/
func TestCommon_PreProcessPkgIds_Success_OnePkg_VersionAndPrereleaseFlag(t *testing.T) {
	// 5. single package with name, version and prerelease
	name := "simplicity-commander"
	version := "1.16.3"
	input := "simplicity-commander/1.16.3/prerelease"
	resultValues := PreProcessPkgIds(input)
	result := &resultValues

	if len(*result) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold((*result)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, (*result)[0])
	}

	if !strings.EqualFold((*result)[0].Version, version) {
		t.Errorf("Error. Expected pkg version to be set. Expected: [%s]\nActual: %v\n", version, (*result)[0])
	}

	if (*result)[0].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[0])
	}

	if (*result)[0].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[0])
	}
}

/*
Unit test - PreProcessPkgIds(): test success for one packages IDs that has prerelease flags
*/
func TestCommon_PreProcessPkgIds_Success_OnePkgs_PrereleaseFlags(t *testing.T) {
	// 6. single package with name and prerelease
	name := "simplicity-commander"
	version := "*"
	input := "simplicity-commander/prerelease"
	resultValues := PreProcessPkgIds(input)
	result := &resultValues

	if len(*result) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold((*result)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, (*result)[0])
	}

	if !strings.EqualFold((*result)[0].Version, version) {
		t.Errorf("Error. Expected pkg version to be set. Expected: [%s]\nActual: %v\n", version, (*result)[0])
	}

	if (*result)[0].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[0])
	}
	if (*result)[0].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[0])
	}
}

/*
Unit test - PreProcessPkgIds(): test success for one packages IDs that has prerelease and force flags
*/
func TestCommon_PreProcessPkgIds_Success_TOnePkgs_PrereleaseForceFlags(t *testing.T) {
	// 7. single package with name, version, prerelease and force
	name := "simplicity-commander"
	version := "1.16.3"

	input := "simplicity-commander/1.16.3/prerelease/force"
	resultValues := PreProcessPkgIds(input)
	result := &resultValues

	if len(*result) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold((*result)[0].Name, name) {
		t.Errorf("Error. Expected pkg [name] to be set. Expected: [%s]\nActual: %v\n", name, (*result)[0])
	}

	if !strings.EqualFold((*result)[0].Version, version) {
		t.Errorf("Error. Expected pkg [version] to be set. Expected: [%s]\nActual: %v\n", version, (*result)[0])
	}
	//simplicity-commander/1.16.3/prerelease/force
	if (*result)[0].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[0])
	}
	if (*result)[0].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[0])
	}
}

/*
Unit test - PreProcessPkgIds(): test success for two packages IDs, where one has prerelease and force flags
*/
func TestCommon_PreProcessPkgIds_Success_TwoPkgs_PrereleaseForceFlags(t *testing.T) {
	// 8. two packages
	input := "simplicity-commander/1.16.3/prerelease/force;gcc-arm-none-eabi/10.3-2021.10"
	resultValues := PreProcessPkgIds(input)
	result := &resultValues

	if len(*result) != 2 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	name := "simplicity-commander"
	version := "1.16.3"
	if !strings.EqualFold((*result)[0].Name, name) {
		t.Errorf("Error. Expected pkg [name] to be set. Expected: [%s]\nActual: %v\n", name, (*result)[0])
	}

	if !strings.EqualFold((*result)[0].Version, version) {
		t.Errorf("Error. Expected pkg [version] to be set. Expected: [%s]\nActual: %v\n", version, (*result)[0])
	}

	name = "gcc-arm-none-eabi"
	version = "10.3-2021.10"
	if !strings.EqualFold((*result)[1].Name, name) {
		t.Errorf("Error. Expected pkg [name] to be set. Expected: [%s]\nActual: %v\n", name, (*result)[1])
	}

	if !strings.EqualFold((*result)[1].Version, version) {
		t.Errorf("Error. Expected pkg [version] to be set. Expected: [%s]\nActual: %v\n", version, (*result)[1])
	}
	//simplicity-commander/1.16.3/prerelease/force
	if (*result)[0].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[0])
	}
	if (*result)[0].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[0])
	}
	//gcc-arm-none-eabi/10.3-2021.10
	if (*result)[1].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[1])
	}
	if (*result)[1].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[1])
	}
}

/*
Unit test - PreProcessPkgIds(): test success for 3 packages IDs, where 2 have prerelease and/or force flags
*/
func TestCommon_PreProcessPkgIds_Success_MultiplePkgs_PrereleaseForceFlags(t *testing.T) {
	// 9. three packages
	input := "simplicity-commander/1.16.3/prerelease/force;gcc-arm-none-eabi/10.3-2021.10;gecko-sdk/4.4.0/force"
	resultValues := PreProcessPkgIds(input)
	result := &resultValues

	if len(*result) != 3 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	//simplicity-commander/1.16.3/prerelease/force
	if (*result)[0].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[0])
	}
	if (*result)[0].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[0])
	}
	//gcc-arm-none-eabi/10.3-2021.10
	if (*result)[1].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[1])
	}
	if (*result)[1].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[1])
	}
	//gecko-sdk/4.4.0/force
	if (*result)[2].IsPrerelease {
		t.Errorf("Error. Expected pkg [IsPrerelease] to be set to false.\nActual: %v\n", (*result)[1])
	}
	if (*result)[2].IsForce {
		t.Errorf("Error. Expected pkg [IsForce] to be set to false.\nActual: %v\n", (*result)[1])
	}

	name := "gecko-sdk"
	version := "4.4.0"
	if !strings.EqualFold((*result)[2].Name, name) {
		t.Errorf("Error. Expected pkg [name] to be set. Expected: [%s]\nActual: %v\n", name, (*result)[2])
	}

	if !strings.EqualFold((*result)[2].Version, version) {
		t.Errorf("Error. Expected pkg [version] to be set. Expected: [%s]\nActual: %v\n", version, (*result)[2])
	}
}

/*
Unit Test: test error when output has error message for getErrorFromOutput()
*/
func TestCommon_getErrorFromOutput_Error_OutputWithErrMsg(t *testing.T) {
	// set output msg without dependencies data
	outputWithErrorMsg := `======== Computing dependency graph ========
	Graph root
		cli
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c - Cache
	
	======== Computing necessary packages ========
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c:d5e276b6d77d167ce200cac6b8175f682ea97a14 - Invalid
	ERROR: There are invalid packages:
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Invalid: 'settings.os' value not defined`

	// execute method to test behavior
	actualErr := GetErrorFromOutput(outputWithErrorMsg)

	// verify correct output
	expectedErrorMsg := `ERROR: There are invalid packages:
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Invalid: 'settings.os' value not defined`
	if !strings.EqualFold(expectedErrorMsg, actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", expectedErrorMsg, actualErr.Error())
	}
}

/*
Unit Test: test success when output has NO error message for getErrorFromOutput()
*/
func TestCommon_getErrorFromOutput_Success_OutputWithoutErrMsg(t *testing.T) {
	// set output msg without dependencies data
	outputWithoutErrorMsg := `======== Computing dependency graph ========
	Graph root
		cli
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c - Cache
	
	======== Computing necessary packages ========
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c:d5e276b6d77d167ce200cac6b8175f682ea97a14 - Invalid`

	// execute method to test behavior
	actualErr := GetErrorFromOutput(outputWithoutErrorMsg)

	// verify correct output
	if actualErr != nil {
		t.Errorf("Expected error to be nil.\nError: %v\n", actualErr)
	}
}

/*
Unit Test: test success when output has NO error message for getErrorFromOutput()
*/
func TestCommon_getErrorFromOutput_Success_OutputWithErrorKeywordMsg(t *testing.T) {
	// set output msg without dependencies data
	outputWithErrorKeywordInMsg := GetDependenciesOutput_PkgIDWithErrorKeyword()

	// execute method to test behavior
	actualErr := GetErrorFromOutput(outputWithErrorKeywordInMsg)

	// verify correct output
	if actualErr != nil {
		t.Errorf("Expected error to be nil.\nError: %v\n", actualErr)
	}
}

/*
Unit test - handleInstallError(): test error handling when
{conan.exe install} command output has error
*/
func TestCommon_HandleCmdError_ErrorInCmdOutput(t *testing.T) {
	TestCommon_ReportExecuteCmdError_Err = "capture cmd err during test"
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"

	// create error message
	errorMsg := `ERROR: Missing prebuilt package for 'simplicity-commander/1.17.3@silabs/slt-demo'. You can try:
    - List all available packages using 'conan list simplicity-commander/1.17.3@silabs/slt-demo:* -r=remote'
    - Explain missing binaries: replace 'conan install ...' with 'conan graph explain ...'
    - Try to build locally from sources using the '--build=simplicity-commander/1.17.3@silabs/slt-demo' argument`

	// execute method to test behavior
	showEmptyResult := true
	HandleCmdError(errorMsg, nil, showEmptyResult)

	// verify output
	actualErrMsg := TestCommon_ReportExecuteCmdError_Err
	if !strings.EqualFold(errorMsg, actualErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %s\n", errorMsg, actualErrMsg)
	}

	actualOutput := TestCommon_ReportExecuteCmdError_StdOutput
	expectedOutput := "[]"
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected stdout output to match.\nExpected: %s\nActual: %s\n", expectedOutput, actualOutput)
	}

	// clear env var
	Reset_TestCommon_GlobalVars()
}

/*
Unit test - handleInstallError(): test error handling when
{conan.exe install} command error is provided
*/
func TestCommon_HandleCmdError_CmdErr(t *testing.T) {
	TestCommon_ReportExecuteCmdError_Err = "capture cmd err during test"
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"

	// create error message
	errorMsg := `ERROR: Missing prebuilt package for 'simplicity-commander/1.17.3@silabs/slt-demo'. You can try:
    - List all available packages using 'conan list simplicity-commander/1.17.3@silabs/slt-demo:* -r=remote'
    - Explain missing binaries: replace 'conan install ...' with 'conan graph explain ...'
    - Try to build locally from sources using the '--build=simplicity-commander/1.17.3@silabs/slt-demo' argument`

	// execute method to test behavior: cmdOutput is empty string
	showEmptyResult := true
	HandleCmdError("", errors.New(errorMsg), showEmptyResult)

	// verify output
	actualErrMsg := TestCommon_ReportExecuteCmdError_Err
	if !strings.EqualFold(errorMsg, actualErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %s\n", errorMsg, actualErrMsg)
	}

	actualOutput := TestCommon_ReportExecuteCmdError_StdOutput
	expectedOutput := "[]"
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected stdout output to match.\nExpected: %s\nActual: %s\n", expectedOutput, actualOutput)
	}

	// reset global var for next test
	TestCommon_ReportExecuteCmdError_Err = "capture cmd err during test"
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"

	// execute method to test behavior: cmdOutput has error message without keyword error
	HandleCmdError("Invalid input from user", errors.New(errorMsg), showEmptyResult)

	// verify output
	actualErrMsg = TestCommon_ReportExecuteCmdError_Err
	if !strings.EqualFold(errorMsg, actualErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %s\n", errorMsg, actualErrMsg)
	}

	actualOutput = TestCommon_ReportExecuteCmdError_StdOutput
	expectedOutput = "[]"
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected stdout output to match.\nExpected: %s\nActual: %s\n", expectedOutput, actualOutput)
	}

	// clear env var
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test success when existing and non-existing
directories for IsDirectoryExists()
*/
func TestCommon_IsDirectoryExists_Success(t *testing.T) {

	// test existing directory
	testDir := slttestlib.TempDir(t)

	result := IsDirectoryExists(testDir)
	if !result {
		t.Error("Expected true for existing directory, but was false")
	}

	// test non-existent directory
	nonExistDir := filepath.Join(testDir, ".sltconan2")
	result = IsDirectoryExists(nonExistDir)
	if result {
		t.Error("Expected false for non-existing directory, but was true")
	}
}

/*
Unit Test: test success when existing and non-existing
directories for IsDirectoryExists()
*/
func TestCommon_SetConanHomeEnvVar_Success(t *testing.T) {
	// set directory in conan home directory env var
	expectedDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, expectedDir)

	// execute method to test behavior
	SetConanHomeEnvVar()

	// get conan home directory
	actualDir := os.Getenv(ENV_VAR_CONAN_HOME)

	// verify correct results
	if !strings.EqualFold(expectedDir, actualDir) {
		t.Errorf("Expected dir from CONAN_HOME env var to match temp dir.\nExpected: %s\nActual: %s\n", expectedDir, actualDir)
	}

	// clear env var
	os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
	os.Unsetenv(ENV_VAR_CONAN_HOME)
}

/*
Unit Test - IsFileExists(): test success for existing and non-existing
directories and files
*/
func TestCommon_IsFileExists_Success(t *testing.T) {
	// check existing directory
	tempDir := slttestlib.TempDir(t)
	result := IsFileExists(tempDir)
	if result {
		t.Error("Expected false for existing directory")
	}

	// check non-existing directory
	nonExistingDir := filepath.Join(tempDir, "profiles")
	result = IsFileExists(nonExistingDir)
	if result {
		t.Error("Expected false for non-existing directory or file")
	}
	// check existing file
	existingFile := CreateConanConfigFile(tempDir, "global.conf", GetGlobalConfContents(), t)
	result = IsFileExists(existingFile)
	if !result {
		t.Error("Expected false for existing file")
	}

}

/*
Unit test - ConanPkgRef: confirm correct values when only pkgName specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_OnlyPkgName(t *testing.T) {
	// reference - only package name
	ids := "gecko-sdk"

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[>0]@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = false
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when pkgName
and latest version (~) wildcard specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_PkgNameTildeVersion(t *testing.T) {
	// reference - only package name
	ids := "gecko-sdk/~"

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[>0]@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = false
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when pkgName
and latest version (~) wildcard specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_PkgNameTildeNumVersion(t *testing.T) {
	// reference - only package name
	ids := "gecko-sdk/~2.5"

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[~2.5]@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = false
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when pkgName
and latest version (~) wildcard specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3

func TestCommon_ConanPkgRef_PkgNameCaretNumVersion(t *testing.T) {
	// reference - only package name
	ids := "gecko-sdk/^2.5"

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[^2.5]@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = false
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}*/

/* DISABLED UNTIL INTERVAL LOGIC IN VersionConversion() IS ENABLED
UPDATE isIntervalNotation() TO ENABLE
Unit test - ConanPkgRef: confirm correct values when pkgName
and latest version (~) wildcard specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3

func TestCommon_ConanPkgRef_PkgNameRangeVersion(t *testing.T) {
	// reference - only package name
	ids := "gecko-sdk/[2.5,2.9)"

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[>=2.5 <2.9]@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = false
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}*/

/*
Unit test - ConanPkgRef: confirm correct values when pkgName
and latest version (~) wildcard, user & channel, and one flag
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_PkgNameTildeVersionAndPrerelease(t *testing.T) {
	// reference - only package name
	ids := fmt.Sprintf("gecko-sdk/~@wisun/stable|%s", FLAG_PRERELEASE)

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[>0,include_prerelease]@wisun/stable"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = true
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when  pkgName
and latest version wildcard specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_PkgNameTidleVersionAndSomeFlags(t *testing.T) {
	// reference - only package name
	ids := fmt.Sprintf("gecko-sdk/~4.3|%s|%s", FLAG_PRERELEASE, FLAG_TOOL_REQUIRES)

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[~4.3,include_prerelease]@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = true
	expectedFlagValues[FLAG_TOOL_REQUIRES] = true
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when  pkgName
and latest version wildcard specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3

func TestCommon_ConanPkgRef_PkgName_CaretNumVersionAndSomeFlags(t *testing.T) {
	// reference - only package name
	ids := fmt.Sprintf("sisdk/^2024.06|%s|%s", FLAG_PRERELEASE, FLAG_TOOL_REQUIRES)

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "sisdk/[^2024.06,include_prerelease]@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = true
	expectedFlagValues[FLAG_TOOL_REQUIRES] = true
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}*/

// Verify that VersionConversion converts a plain major.minor.patch version
// with prerelease flag into a range with lower bound and incremented patch
// upper bound.
func TestCommon_VersionConversion_Prerelease_PlainSemVer_ConvertsToRange(t *testing.T) {
	pkg := ConanPkgRef{Version: "3.0.1", Flags: []string{"prerelease"}}
	result := VersionConversion(pkg)
	assert.Equal(t, "[>=3.0.1 <3.0.2,include_prerelease]", result)
}

// Verify that VersionConversion converts a compatibility version into the correct
// conan version format
func TestCommon_VersionConversion_ConvertCompatibility(t *testing.T) {
	pkg := ConanPkgRef{Version: "[>=0]", Flags: []string{"prerelease"}}
	result := VersionConversion(pkg)
	assert.Equal(t, "[>=0,include_prerelease]", result)

	pkg = ConanPkgRef{Version: "[>=0]"}
	result = VersionConversion(pkg)
	assert.Equal(t, "[>=0]", result)

	pkg = ConanPkgRef{Version: "[>=2.1 <3.0]"}
	result = VersionConversion(pkg)
	assert.Equal(t, "[>=2.1 <3.0]", result)
}

// Verify that VersionConversion converts a plain version with patch value
// of zero and prerelease flag into a range with patch incremented to 1.
func TestCommon_VersionConversion_Prerelease_PlainSemVer_PatchZero_ConvertsToRange(t *testing.T) {
	pkg := ConanPkgRef{Version: "4.1.0", Flags: []string{"prerelease"}}
	result := VersionConversion(pkg)
	assert.Equal(t, "[>=4.1.0 <4.1.1,include_prerelease]", result)
}

// Verify that VersionConversion keeps a version with a prerelease qualifier
// unchanged when the prerelease flag is set, appending only the
// include_prerelease suffix.
func TestCommon_VersionConversion_Prerelease_QualifiedVersion_RemainsUnchanged(t *testing.T) {
	pkg := ConanPkgRef{Version: "4.5.0-ifc1", Flags: []string{"prerelease"}}
	result := VersionConversion(pkg)
	assert.Equal(t, "[4.5.0-ifc1,include_prerelease]", result)
}

// Verify that VersionConversion keeps a version with an alpha prerelease
// qualifier unchanged when the prerelease flag is set.
func TestCommon_VersionConversion_Prerelease_AlphaQualifiedVersion_RemainsUnchanged(t *testing.T) {
	pkg := ConanPkgRef{Version: "1.1.0-alpha.5", Flags: []string{"prerelease"}}
	result := VersionConversion(pkg)
	assert.Equal(t, "[1.1.0-alpha.5,include_prerelease]", result)
}

/*
Unit Test: Verify that VersionConversion returns a plain major.minor.patch version
as-is when no prerelease flag is set.
*/
func TestCommon_VersionConversion_NoPrerelease_PlainSemVer_ReturnsAsIs(t *testing.T) {
	pkg := ConanPkgRef{Version: "3.0.1", Flags: []string{}}
	result := VersionConversion(pkg)
	assert.Equal(t, "3.0.1", result)
}

/*
Unit Test: Verify that VersionConversion encloses supported version ranges in brackets
when the package does not request prerelease versions.
*/
func TestCommon_VersionConversion_NoPrerelease_RangesAreBracketed(t *testing.T) {
	tests := []struct {
		name     string
		version  string
		expected string
	}{
		{"compound_gte_lt", ">=1.0 <2.0", "[>=1.0 <2.0]"},
		{"compound_gt_lte", ">1.0 <=2.0", "[>1.0 <=2.0]"},
		{"open_ended_lower", ">=1.5", "[>=1.5]"},
		{"open_ended_upper", "<3.0", "[<3.0]"},
		{"tilde", "~2.5.2", "[~2.5.2]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange a package reference with a range and no prerelease flag.
			pkg := ConanPkgRef{Version: tt.version}

			// Act by converting the package version to Conan format.
			result := VersionConversion(pkg)

			// Assert that the version range is surrounded by brackets.
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Verify that getPkgId produces the correct package ID when a plain
// major.minor.patch version is used with the prerelease flag, confirming the
// range conversion flows through the full package ID generation.
func TestCommon_ConanPkgRef_PlainSemVerWithPrerelease_PkgId(t *testing.T) {
	var pkg ConanPkgRef
	pkg.load("vsrpc_lib/3.0.1|prerelease")

	expectedPkgId := "vsrpc_lib/[>=3.0.1 <3.0.2,include_prerelease]@silabs"
	expectedFlagValues := map[string]bool{
		FLAG_FORCE:         false,
		FLAG_PRERELEASE:    true,
		FLAG_TOOL_REQUIRES: false,
	}
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, "", t)
}

// Verify that major.minor.patch versions are converted to a range with incremented patch.
func TestCommon_convertPlainVersionToPreReleaseRange_MajorMinorPatch_ConvertsToRange(t *testing.T) {
	rangeStr, ok := convertPlainVersionToPreReleaseRange("3.0.1")
	assert.True(t, ok)
	assert.Equal(t, ">=3.0.1 <3.0.2", rangeStr)
}

// Verify that major.minor versions are converted to a range with incremented minor.
func TestCommon_convertPlainVersionToPreReleaseRange_MajorMinor_ConvertsToRange(t *testing.T) {
	rangeStr, ok := convertPlainVersionToPreReleaseRange("4.1")
	assert.True(t, ok)
	assert.Equal(t, ">=4.1 <4.2", rangeStr)
}

// Verify that major.0 versions produce upper bound major.1.
func TestCommon_convertPlainVersionToPreReleaseRange_MajorMinor_ZeroMinor_IncrementsTo1(t *testing.T) {
	rangeStr, ok := convertPlainVersionToPreReleaseRange("5.0")
	assert.True(t, ok)
	assert.Equal(t, ">=5.0 <5.1", rangeStr)
}

// Verify that major-only versions are converted to a range with incremented major.
func TestCommon_convertPlainVersionToPreReleaseRange_MajorOnly_ConvertsToRange(t *testing.T) {
	rangeStr, ok := convertPlainVersionToPreReleaseRange("5")
	assert.True(t, ok)
	assert.Equal(t, ">=5 <6", rangeStr)
}

// Verify that versions with prerelease qualifiers do not match and return false.
func TestCommon_convertPlainVersionToPreReleaseRange_QualifiedVersion_ReturnsFalse(t *testing.T) {
	rangeStr, ok := convertPlainVersionToPreReleaseRange("3.0.1-alpha")
	assert.False(t, ok)
	assert.Empty(t, rangeStr)
}

// Verify that empty or invalid version strings return false.
func TestCommon_convertPlainVersionToPreReleaseRange_EmptyOrInvalid_ReturnsFalse(t *testing.T) {
	for _, input := range []string{"", "abc", "1.2.3.4"} {
		rangeStr, ok := convertPlainVersionToPreReleaseRange(input)
		assert.False(t, ok, "expected false for input %q", input)
		assert.Empty(t, rangeStr, "expected empty string for input %q", input)
	}
}

/* DISABLED UNTIL LOGIC IN VersionConversion() IS ENABLED
UPDATE isIntervalNotation() TO ENABLE

Unit test - ConanPkgRef: confirm correct values when  pkgName
and latest version wildcard specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3

func TestCommon_ConanPkgRef_PkgName_RangeVersionAndSomeFlags(t *testing.T) {
	// reference - only package name
	ids := fmt.Sprintf("sisdk/( 2024.06  , 2025.06 ]|%s|%s", FLAG_PRERELEASE, FLAG_TOOL_REQUIRES)

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "sisdk/[>2024.06 <=2025.06,include_prerelease]@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = true
	expectedFlagValues[FLAG_TOOL_REQUIRES] = true
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}*/

/*
Unit test - ConanPkgRef: confirm correct values when only pkgName
and exact version specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_PkgNameExactVersion(t *testing.T) {
	// reference - only package name
	ids := "gecko-sdk/4.4.0"

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/4.4.0@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = false
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when only pkgName
and aproximate (^) version specified, and some flags
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3

func TestCommon_ConanPkgRef_PkgNameCaretVersionAndFlags(t *testing.T) {
	// reference - only package name
	ids := fmt.Sprintf("gecko-sdk/^4.4|%s|%s", FLAG_PRERELEASE, FLAG_FORCE)

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[^4.4,include_prerelease]@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = true
	expectedFlagValues[FLAG_PRERELEASE] = true
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)
}*/

/*
Unit test - ConanPkgRef: confirm correct values when only pkgName
and exact version with qualifier specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_PkgNameVersionWithQualifier(t *testing.T) {
	// reference - only package name
	ids := "gecko-sdk/2024.6.0-0.dev@silabs"

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/2024.6.0-0.dev@silabs"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = false
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when only pkgName
and exact version with qualifier specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_PkgNameVersionWithQualifierAndChannel(t *testing.T) {
	// reference - only package name
	ids := "gecko-sdk/4.5.0-ifc1@matter/develop"

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/4.5.0-ifc1@matter/develop"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = false
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

func TestCommon_ConanPkgRef_PkgNameUserAndChannel_MissingVersionAndUser(t *testing.T) {
	// reference - only package name
	ids := "suds-cli@silabs/stable|prerelease"

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "suds-cli/[>0,include_prerelease]@silabs/stable"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = false
	expectedFlagValues[FLAG_PRERELEASE] = true
	expectedFlagValues[FLAG_TOOL_REQUIRES] = false
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when pkgName,
exact version with qualifier, user and channel, and some flags specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_PkgVersionQualifierAndSomeFlags(t *testing.T) {
	// reference - only package name
	ids := fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter/develop|%s|%s", FLAG_TOOL_REQUIRES, FLAG_FORCE)

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/4.5.0-ifc1@matter/develop"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = true
	expectedFlagValues[FLAG_PRERELEASE] = false
	expectedFlagValues[FLAG_TOOL_REQUIRES] = true
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when pkgName,
exact version with qualifier, user and channel, and some flags specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ConanPkgRef_PkgAndAllFlags(t *testing.T) {
	// reference - only package name
	ids := fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s|%s", FLAG_TOOL_REQUIRES, FLAG_FORCE, FLAG_PRERELEASE)

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[4.5.0-ifc1,include_prerelease]@matter"
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = true
	expectedFlagValues[FLAG_PRERELEASE] = true
	expectedFlagValues[FLAG_TOOL_REQUIRES] = true
	expectedRevision := ""

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when pkgName,
exact version with qualifier, user and channel, some flags specified
and revision are specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3#Revision
*/
func TestCommon_ConanPkgRef_PkgAndAllFlagsAndRevision(t *testing.T) {
	expectedRevision := "d39e57903bc4398f4a8fc0ba86aab24c"
	// reference - only package name
	ids := fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s|%s#%s",
		FLAG_TOOL_REQUIRES, FLAG_FORCE, FLAG_PRERELEASE, expectedRevision)

	// execute method to test behavior
	var pkg ConanPkgRef
	pkg.load(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[4.5.0-ifc1,include_prerelease]@matter" + "#" + expectedRevision
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = true
	expectedFlagValues[FLAG_PRERELEASE] = true
	expectedFlagValues[FLAG_TOOL_REQUIRES] = true

	// verify values
	verifyConanPkgRef(&pkg, expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm build and Python requirement flags are
parsed without affecting the package identity or recipe revision.
*/
func TestCommon_ConanPkgRef_BuildAndPythonRequirementFlags(t *testing.T) {
	testCases := []struct {
		name          string
		ref           string
		expectedPkgID string
		expectedFlags map[string]bool
		revision      string
	}{
		{
			name:          "build requirement",
			ref:           "bluetooth_bgbuild/11.2.0-alpha.39@silabs|build_requires#2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
			expectedPkgID: "bluetooth_bgbuild/11.2.0-alpha.39@silabs#2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
			expectedFlags: map[string]bool{
				FLAG_BUILD_REQUIRES:  true,
				FLAG_PYTHON_REQUIRES: false,
				FLAG_TOOL_REQUIRES:   false,
			},
			revision: "2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
		},
		{
			name:          "Python requirement",
			ref:           "silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
			expectedPkgID: "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
			expectedFlags: map[string]bool{
				FLAG_BUILD_REQUIRES:  false,
				FLAG_PYTHON_REQUIRES: true,
				FLAG_TOOL_REQUIRES:   false,
			},
			revision: "1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// parse the flagged package reference
			var pkg ConanPkgRef
			pkg.load(testCase.ref)

			// verify the parsed identity, revision, and flags
			verifyConanPkgRef(&pkg, testCase.expectedPkgID, testCase.expectedFlags, testCase.revision, t)
		})
	}
}

/*
Unit test - ConanPkgRef: confirm correct values when pkgName,
exact version with qualifier, user and channel, and some flags specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ParseConanRefs_OneRef(t *testing.T) {
	expectedRevision := "abcdefgh123456"
	// reference - only package name
	ids := fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s|%s#%s", FLAG_TOOL_REQUIRES, FLAG_FORCE, FLAG_PRERELEASE, expectedRevision)

	// execute method to test behavior
	//var refsArr *[]ConanPkgRef
	refsArr := ParseConanRefs(ids)

	// set expected values for verification
	expectedPkgId := "gecko-sdk/[4.5.0-ifc1,include_prerelease]@matter" + "#" + expectedRevision
	expectedFlagValues := make(map[string]bool)
	expectedFlagValues[FLAG_FORCE] = true
	expectedFlagValues[FLAG_PRERELEASE] = true
	expectedFlagValues[FLAG_TOOL_REQUIRES] = true

	// verify values
	verifyConanPkgRef(&refsArr[0], expectedPkgId, expectedFlagValues, expectedRevision, t)

}

/*
Unit test - ConanPkgRef: confirm correct values when pkgName,
exact version with qualifier, user and channel, and some flags specified
Format: <pkgNameA/pkgVersionA@user/channel>|Flag1|Flag2|Flag3
*/
func TestCommon_ParseConanRefs_ThreeRefs(t *testing.T) {
	expectedRevision1 := "1234567890abcdefghijk"
	expectedRevision2 := "abcdefghijk0123456789"
	expectedRevision3 := "kdagupiduepdufsodo"
	expectedCPkgId3 := "dsiyewowedskfh"
	// add references
	var ids strings.Builder
	ids.WriteString(fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s|%s#%s", FLAG_TOOL_REQUIRES, FLAG_FORCE, FLAG_PRERELEASE, expectedRevision1))
	ids.WriteString(";")
	ids.WriteString(fmt.Sprintf("gecko-sdk/~4.3|%s|%s#%s", FLAG_PRERELEASE, FLAG_TOOL_REQUIRES, expectedRevision2))
	ids.WriteString(";")
	ids.WriteString(fmt.Sprintf("gcc-arm-none-eabi/12.2.rel1@silabs|%s#%s:%s", FLAG_TOOL_REQUIRES, expectedRevision3, expectedCPkgId3))

	// execute method to test behavior
	//var refsArr *[]ConanPkgRef
	refsArr := ParseConanRefs(ids.String())

	// set expected values for verification
	expectedPkgId1 := "gecko-sdk/[4.5.0-ifc1,include_prerelease]@matter" + "#" + expectedRevision1
	expectedFlagValues1 := make(map[string]bool)
	expectedFlagValues1[FLAG_FORCE] = true
	expectedFlagValues1[FLAG_PRERELEASE] = true
	expectedFlagValues1[FLAG_TOOL_REQUIRES] = true

	// verify values for ConanRef #1
	verifyConanPkgRef(&refsArr[0], expectedPkgId1, expectedFlagValues1, expectedRevision1, t)

	// set expected values for verification
	expectedPkgId2 := "gecko-sdk/[~4.3,include_prerelease]@silabs" + "#" + expectedRevision2
	expectedFlagValues2 := make(map[string]bool)
	expectedFlagValues2[FLAG_FORCE] = false
	expectedFlagValues2[FLAG_PRERELEASE] = true
	expectedFlagValues2[FLAG_TOOL_REQUIRES] = true

	// verify values for ConanRef #2
	verifyConanPkgRef(&refsArr[1], expectedPkgId2, expectedFlagValues2, expectedRevision2, t)

	// set expected values for verification
	expectedPkgId3 := "gcc-arm-none-eabi/12.2.rel1@silabs" + "#" + expectedRevision3
	expectedFlagValues3 := make(map[string]bool)
	expectedFlagValues3[FLAG_FORCE] = false
	expectedFlagValues3[FLAG_PRERELEASE] = false
	expectedFlagValues3[FLAG_TOOL_REQUIRES] = true

	// verify values for ConanRef #3
	verifyConanPkgRef(&refsArr[2], expectedPkgId3, expectedFlagValues3, expectedRevision3, t)

	// verify ConanRef #3 with conan package ID
	expectedPkgId3_cPkgId := expectedPkgId3 + ":" + expectedCPkgId3
	refsArr2 := ParseConanRefs(expectedPkgId3_cPkgId)
	if !refsArr2[0].hasConanPkgId() {
		t.Errorf("Expected pkg ref to have conan pkg ID. Actual: %t\n", refsArr2[0].hasConanPkgId())
	}
	if refsArr2[0].ConanPkgId != expectedCPkgId3 {
		t.Errorf("Expected conan pkg ID to match.\nExpected: %v\nActual: %v\n", expectedCPkgId3, refsArr2[0].ConanPkgId)
	}
	if refsArr2[0].getPkgIdStr(false, true, true) != expectedPkgId3_cPkgId {
		t.Errorf("Expected conan pkg ID to match.\nExpected: %v\nActual: %v\n", expectedCPkgId3, refsArr2[0].ConanPkgId)
	}

}

/*
Unit test - ParseConanRefs: confirm surrounding double quotes are stripped
from a single reference before parsing
*/
func TestCommon_ParseConanRefs_OneRef_WithDoubleQuotes(t *testing.T) {
	expectedRevision := "abcdefgh123456"
	raw := fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s|%s#%s", FLAG_TOOL_REQUIRES, FLAG_FORCE, FLAG_PRERELEASE, expectedRevision)
	ids := "\"" + raw + "\""

	refsArr := ParseConanRefs(ids)

	assert.NotNil(t, refsArr)
	assert.Equal(t, 1, len(refsArr))

	expectedPkgId := "gecko-sdk/[4.5.0-ifc1,include_prerelease]@matter" + "#" + expectedRevision
	expectedFlagValues := map[string]bool{
		FLAG_FORCE:         true,
		FLAG_PRERELEASE:    true,
		FLAG_TOOL_REQUIRES: true,
	}
	verifyConanPkgRef(&refsArr[0], expectedPkgId, expectedFlagValues, expectedRevision, t)
}

/*
Unit test - ParseConanRefs: confirm surrounding double quotes are stripped
from multiple semicolon-separated references before parsing
*/
func TestCommon_ParseConanRefs_FourRefs_WithDoubleQuotesAndExtraDelimiters(t *testing.T) {
	expectedRevision1 := "1234567890abcdefghijk"
	expectedRevision2 := "abcdefghijk0123456789"
	expectedRevision3 := "kdagupiduepdufsodo"

	var inner strings.Builder
	inner.WriteString(fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s|%s#%s", FLAG_TOOL_REQUIRES, FLAG_FORCE, FLAG_PRERELEASE, expectedRevision1))
	inner.WriteString(";")
	inner.WriteString(" ;") // extra delimiter
	inner.WriteString(fmt.Sprintf("gecko-sdk/~4.3|%s|%s#%s", FLAG_PRERELEASE, FLAG_TOOL_REQUIRES, expectedRevision2))
	inner.WriteString(";")
	inner.WriteString(fmt.Sprintf("gcc-arm-none-eabi/12.2.rel1@silabs|%s#%s ", FLAG_TOOL_REQUIRES, expectedRevision3)) // extra space
	inner.WriteString(";")
	inner.WriteString(fmt.Sprintf("simplicity-sdk/>=2025.12.2 <2026.6.3@silabs|%s#%s", FLAG_PRERELEASE, expectedRevision3))
	inner.WriteString(";")  // extra delimiter
	inner.WriteString(" ;") // extra delimiter

	ids := "\"" + inner.String() + "\""

	refsArr := ParseConanRefs(ids)

	assert.NotNil(t, refsArr)
	assert.Equal(t, 4, len(refsArr))

	expectedPkgId1 := "gecko-sdk/[4.5.0-ifc1,include_prerelease]@matter" + "#" + expectedRevision1
	expectedFlagValues1 := map[string]bool{
		FLAG_FORCE:         true,
		FLAG_PRERELEASE:    true,
		FLAG_TOOL_REQUIRES: true,
	}
	verifyConanPkgRef(&refsArr[0], expectedPkgId1, expectedFlagValues1, expectedRevision1, t)

	expectedPkgId2 := "gecko-sdk/[~4.3,include_prerelease]@silabs" + "#" + expectedRevision2
	expectedFlagValues2 := map[string]bool{
		FLAG_FORCE:         false,
		FLAG_PRERELEASE:    true,
		FLAG_TOOL_REQUIRES: true,
	}
	verifyConanPkgRef(&refsArr[1], expectedPkgId2, expectedFlagValues2, expectedRevision2, t)

	expectedPkgId3 := "gcc-arm-none-eabi/12.2.rel1@silabs" + "#" + expectedRevision3
	expectedFlagValues3 := map[string]bool{
		FLAG_FORCE:         false,
		FLAG_PRERELEASE:    false,
		FLAG_TOOL_REQUIRES: true,
	}
	verifyConanPkgRef(&refsArr[2], expectedPkgId3, expectedFlagValues3, expectedRevision3, t)

	expectedPkgId4 := "simplicity-sdk/[>=2025.12.2 <2026.6.3,include_prerelease]@silabs" + "#" + expectedRevision3
	expectedFlagValues4 := map[string]bool{
		FLAG_PRERELEASE: true,
	}
	verifyConanPkgRef(&refsArr[3], expectedPkgId4, expectedFlagValues4, expectedRevision3, t)
}

/*
Unit test - ParseConanRefs: confirm surrounding double quotes are stripped
from multiple semicolon-separated references before parsing

func TestCommon_ParseConanRefs_FourRefs_ExtraDelimiters(t *testing.T) {
	expectedRevision1 := "1234567890abcdefghijk"
	expectedRevision2 := "abcdefghijk0123456789"
	expectedRevision3 := "kdagupiduepdufsodo"

	var inner strings.Builder
	inner.WriteString(fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s|%s#%s", FLAG_TOOL_REQUIRES, FLAG_FORCE, FLAG_PRERELEASE, expectedRevision1))
	inner.WriteString(";")
	inner.WriteString(";") // extra delimiter
	inner.WriteString(fmt.Sprintf("gecko-sdk/~4.3|%s|%s#%s", FLAG_PRERELEASE, FLAG_TOOL_REQUIRES, expectedRevision2))
	inner.WriteString(";")
	inner.WriteString(fmt.Sprintf("gcc-arm-none-eabi/12.2.rel1@silabs|%s#%s", FLAG_TOOL_REQUIRES, expectedRevision3))
	inner.WriteString(";")
	inner.WriteString(fmt.Sprintf("simplicity-sdk/>=2025.12.2 <2026.6.3@silabs|%s#%s", FLAG_PRERELEASE, expectedRevision3))
	inner.WriteString(";") // extra delimiter
	inner.WriteString(";") // extra delimiter

	ids := "\"" + inner.String() + "\""

	refsArr := ParseConanRefs(ids)

	assert.NotNil(t, refsArr)
	assert.Equal(t, 4, len(*refsArr))

	expectedPkgId1 := "gecko-sdk/[4.5.0-ifc1,include_prerelease]@matter" + "#" + expectedRevision1
	expectedFlagValues1 := map[string]bool{
		FLAG_FORCE:         true,
		FLAG_PRERELEASE:    true,
		FLAG_TOOL_REQUIRES: true,
	}
	verifyConanPkgRef(&(*refsArr)[0], expectedPkgId1, expectedFlagValues1, expectedRevision1, t)

	expectedPkgId2 := "gecko-sdk/[~4.3,include_prerelease]@silabs" + "#" + expectedRevision2
	expectedFlagValues2 := map[string]bool{
		FLAG_FORCE:         false,
		FLAG_PRERELEASE:    true,
		FLAG_TOOL_REQUIRES: true,
	}
	verifyConanPkgRef(&(*refsArr)[1], expectedPkgId2, expectedFlagValues2, expectedRevision2, t)

	expectedPkgId3 := "gcc-arm-none-eabi/12.2.rel1@silabs" + "#" + expectedRevision3
	expectedFlagValues3 := map[string]bool{
		FLAG_FORCE:         false,
		FLAG_PRERELEASE:    false,
		FLAG_TOOL_REQUIRES: true,
	}
	verifyConanPkgRef(&(*refsArr)[2], expectedPkgId3, expectedFlagValues3, expectedRevision3, t)

	expectedPkgId4 := "simplicity-sdk/[>=2025.12.2 <2026.6.3,include_prerelease]@silabs" + "#" + expectedRevision3
	expectedFlagValues4 := map[string]bool{
		FLAG_PRERELEASE: true,
	}
	verifyConanPkgRef(&(*refsArr)[3], expectedPkgId4, expectedFlagValues4, expectedRevision3, t)
}*/

/*
Unit test - ParseConanRefs: confirm that a value without surrounding double
quotes is parsed identically to one with surrounding double quotes
*/
func TestCommon_ParseConanRefs_QuotedMatchesUnquoted(t *testing.T) {
	raw := "gecko-sdk/4.5.0-ifc1@matter|" + FLAG_TOOL_REQUIRES + "#rev123"
	quoted := "\"" + raw + "\""

	refsUnquoted := ParseConanRefs(raw)
	refsQuoted := ParseConanRefs(quoted)

	assert.NotNil(t, refsUnquoted)
	assert.NotNil(t, refsQuoted)
	assert.Equal(t, len(refsUnquoted), len(refsQuoted))
	assert.Equal(t, refsUnquoted[0].getPkgId(), refsQuoted[0].getPkgId())
	assert.Equal(t, refsUnquoted[0].RecipeRevision, refsQuoted[0].RecipeRevision)
}

func TestCommon_GetPkgIdStr_NoVersionConv_NoRev(t *testing.T) {
	id := "simplicity-sdk/2024.12.0@silabs/stable#865c8d53b5989759cd01aa4db4190f23"
	var pkg ConanPkgRef
	pkg.load(id)

	isIncludeVersionConv := false
	isIncludeRev := false
	isIncludeConanPkgId := false
	actualId := pkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId := "simplicity-sdk/2024.12.0@silabs/stable"
	if actualId != expectedId {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

}

func TestCommon_GetPkgIdStr_WithVersionConv_NoRev(t *testing.T) {
	// numerical version
	id := "simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23"
	var pkg ConanPkgRef
	pkg.load(id)

	isIncludeVersionConv := true
	isIncludeRev := false
	isIncludeConanPkgId := false
	actualId := pkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId := "simplicity-sdk/2024.12.0@silabs"
	if actualId != expectedId {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// version symbol for latest version
	id = "simplicity-sdk/~@silabs#865c8d53b5989759cd01aa4db4190f23"
	pkg.load(id)

	actualId = pkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId = "simplicity-sdk/[>0]@silabs"
	if actualId != expectedId {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// version symbol for latest version
	id = "simplicity-sdk/*@silabs#865c8d53b5989759cd01aa4db4190f23"
	pkg.load(id)

	actualId = pkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId = "simplicity-sdk/[>0]@silabs"
	if actualId != expectedId {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// no version value interpreted as latest version and default user is set
	id = "simplicity-sdk#865c8d53b5989759cd01aa4db4190f23"
	pkg.load(id)

	actualId = pkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId = "simplicity-sdk/[>0]@silabs"
	if actualId != expectedId {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

}

func TestCommon_GetPkgIdStr_WithVersionConv_WithRev(t *testing.T) {
	// numerical version
	id := "simplicity-sdk/2024.12.0@silabs/stable#865c8d53b5989759cd01aa4db4190f23"
	var pkg1 ConanPkgRef
	pkg1.load(id)

	isIncludeVersionConv := true
	isIncludeRev := true
	isIncludeConanPkgId := false
	actualId := pkg1.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId := id
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// version symbol for latest version
	id = "simplicity-sdk/~@silabs#865c8d53b5989759cd01aa4db4190f23"
	var pkg2 ConanPkgRef
	pkg2.load(id)

	actualId = pkg2.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId = "simplicity-sdk/[>0]@silabs#865c8d53b5989759cd01aa4db4190f23"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// version symbol for latest version
	id = "simplicity-sdk/*@silabs#865c8d53b5989759cd01aa4db4190f23"
	var pkg3 ConanPkgRef
	pkg3.load(id)

	actualId = pkg3.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId = "simplicity-sdk/[>0]@silabs#865c8d53b5989759cd01aa4db4190f23"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// no version value interpreted as latest version and default user is set
	id = "simplicity-sdk#865c8d53b5989759cd01aa4db4190f23"
	var pkg4 ConanPkgRef
	pkg4.load(id)

	actualId = pkg4.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId = "simplicity-sdk/[>0]@silabs#865c8d53b5989759cd01aa4db4190f23"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// exclude rev. no version value interpreted as latest version and default user is set
	id = "simplicity-sdk"
	var pkg5 ConanPkgRef
	pkg5.load(id)

	actualId = pkg5.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId = "simplicity-sdk/[>0]@silabs"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// no version value interpreted as latest version and default user is set
	id = "simplicity-sdk|prerelease#865c8d53b5989759cd01aa4db4190f23"
	var pkg6 ConanPkgRef
	pkg6.load(id)

	actualId = pkg6.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

	expectedId = "simplicity-sdk/[>0,include_prerelease]@silabs#865c8d53b5989759cd01aa4db4190f23"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

}

func TestCommon_ConcatConanRefs_NoVersionConv_NoRev(t *testing.T) {

	ids := []ConanPkgRef{}
	id1 := "simplicity-sdk/2024.12.0@silabs/stable#865c8d53b5989759cd01aa4db4190f23"
	var pkg1 ConanPkgRef
	pkg1.load(id1)
	ids = append(ids, pkg1)

	isIncludeVersionConv := false
	isIncludeRev := false
	isIncludeConanPkgId := false
	delimiter := ";"
	actualId := ConcatConanRefs(ids, isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId, delimiter)

	expectedId := "simplicity-sdk/2024.12.0@silabs/stable"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	id2 := "wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6"
	var pkg2 ConanPkgRef
	pkg2.load(id2)
	ids = append(ids, pkg2)

	actualId = ConcatConanRefs(ids, isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId, delimiter)

	expectedId = "simplicity-sdk/2024.12.0@silabs/stable;wiseconnect/3.4.0@silabs"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

}

func TestCommon_ConcatConanRefs_NilAndEmpty(t *testing.T) {
	if actual := ConcatConanRefs(nil, false, false, false, ";"); actual != "" {
		t.Errorf("Expected nil refs to produce an empty string. Actual: %q", actual)
	}

	if actual := ConcatConanRefs([]ConanPkgRef{}, false, false, false, ";"); actual != "" {
		t.Errorf("Expected empty refs to produce an empty string. Actual: %q", actual)
	}
}

func TestCommon_ConcatConanRefs_WithVersionConv_NoRev(t *testing.T) {

	ids := []ConanPkgRef{}
	id1 := "simplicity-sdk/2024.12.0#865c8d53b5989759cd01aa4db4190f23"
	var pkg1 ConanPkgRef
	pkg1.load(id1)
	ids = append(ids, pkg1)

	isIncludeVersionConv := true
	isIncludeRev := false
	isIncludeConanPkgId := false
	delimiter := ";"
	actualId := ConcatConanRefs(ids, isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId, delimiter)

	expectedId := "simplicity-sdk/2024.12.0@silabs"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	id2 := "wiseconnect/~@silabs|prerelease#72e1426720bf34964e0cd5894cdfc1b6"
	var pkg2 ConanPkgRef
	pkg2.load(id2)
	ids = append(ids, pkg2)

	delimiter = "+"
	actualId = ConcatConanRefs(ids, isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId, delimiter)

	expectedId = "simplicity-sdk/2024.12.0@silabs+wiseconnect/[>0,include_prerelease]@silabs"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

}

func TestCommon_ConcatConanRefs_WithVersionConv_WithRev(t *testing.T) {
	// One Pkg
	ids := []ConanPkgRef{}
	id1 := "simplicity-sdk/2024.12.0#865c8d53b5989759cd01aa4db4190f23"
	var pkg1 ConanPkgRef
	pkg1.load(id1)
	ids = append(ids, pkg1)

	isIncludeVersionConv := true
	isIncludeRev := true
	isIncludeConanPkgId := false
	delimiter := ";"
	actualId := ConcatConanRefs(ids, isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId, delimiter)

	expectedId := "simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// Two Pkg
	id2 := "wiseconnect/~@silabs|prerelease#72e1426720bf34964e0cd5894cdfc1b6"
	var pkg2 ConanPkgRef
	pkg2.load(id2)
	ids = append(ids, pkg2)

	delimiter = "+"
	actualId = ConcatConanRefs(ids, isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId, delimiter)

	expectedId = "simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23+" +
		"wiseconnect/[>0,include_prerelease]@silabs#72e1426720bf34964e0cd5894cdfc1b6"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

	// Three Pkgs
	id3 := "matter_extension/2.5.0@silabs|force#bb62a3af7d50e129e8c13f44ae6fc4af"
	var pkg3 ConanPkgRef
	pkg3.load(id3)
	ids = append(ids, pkg3)

	delimiter = ";"
	actualId = ConcatConanRefs(ids, isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId, delimiter)

	expectedId = "simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23;" +
		"wiseconnect/[>0,include_prerelease]@silabs#72e1426720bf34964e0cd5894cdfc1b6;" +
		"matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af"
	if !strings.EqualFold(expectedId, actualId) {
		t.Errorf("Expected pkg ID strings to match.\nExpected: %s\nActual: %s\n", expectedId, actualId)
	}

}

/*
Unit test - SelectArgIdRefValue(): test error when all inputs are empty
*/
func TestCommon_SelectArgIdRefValue_Error_MissingValues(t *testing.T) {
	// input values
	ids := ""
	refs := ""

	// execute method to test behavior
	_, actualErr := SelectArgIdRefValue(ids, refs)

	// verify output
	if errors.Is(actualErr, nil) {
		t.Errorf("Expected error, but error was nil.\nIDs: %s\nRefs: %s\n", ids, refs)
	}
	expectedErrMsg := fmt.Sprintf(ERR_MSG_TMPLT_ID_REF_REQUIRED, "missing value for required argument")
	if !strings.EqualFold(expectedErrMsg, actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %v\n", expectedErrMsg, actualErr)
	}

}

/*
Unit test - SelectArgIdRefValue(): test error when all required,
mutually exclusive args have values
*/
func TestCommon_SelectArgIdRefValue_Error_AllValuesProvided(t *testing.T) {
	// input values
	ids := "gecko-sdk/4.4.1"
	refs := "matter_extension/2.3.0"

	// execute method to test behavior
	_, actualErr := SelectArgIdRefValue(ids, refs)

	// verify output
	if errors.Is(actualErr, nil) {
		t.Errorf("Expected error, but error was nil.\nIDs: %s\nRefs: %s\n", ids, refs)
	}
	expectedErrMsg := fmt.Sprintf(ERR_MSG_TMPLT_ID_REF_REQUIRED, "mutually exclusive arguments have values")
	if !strings.EqualFold(expectedErrMsg, actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %v\n", expectedErrMsg, actualErr)
	}
}

/*
Unit test - SelectArgIdRefValue(): test success when only ID input for
mutually exclusive args have values
*/
func TestCommon_SelectArgIdRefValue_Success_IdValuesProvided(t *testing.T) {
	// input values
	ids := "gecko-sdk/4.4.1"
	refs := "" //"matter_extension/2.3.0"

	// execute method to test behavior
	actualVals, actualErr := SelectArgIdRefValue(ids, refs)

	// verify output
	if actualErr != nil {
		t.Errorf("Expected no error, but error was NOT nil.\nError: %v\n", actualErr)
	}

	if !strings.EqualFold(ids, actualVals) {
		t.Errorf("Expected selected arg values to match.\nExpected: %s\nActual: %v\n", ids, actualVals)
	}
}

/*
Unit test - SelectArgIdRefValue(): test success when only Ref input for
mutually exclusive args have values
*/
func TestCommon_SelectArgIdRefValue_Success_RefValuesProvided(t *testing.T) {
	// input values
	ids := "" //"gecko-sdk/4.4.1"
	refs := "matter_extension/2.3.0"

	// execute method to test behavior
	actualVals, actualErr := SelectArgIdRefValue(ids, refs)

	// verify output
	if actualErr != nil {
		t.Errorf("Expected no error, but error was NOT nil.\nError: %v\n", actualErr)
	}

	if !strings.EqualFold(refs, actualVals) {
		t.Errorf("Expected selected arg values to match.\nExpected: %s\nActual: %v\n", refs, actualVals)
	}
}

// ===================== getPythonRecipeTemplate() =====================

/*
Unit Test: validate getPythonRecipeTemplate()
*/
func TestCommon_GetPythonRecipeTemplate(t *testing.T) {

	// 1. get recipe template as string
	recipeClassName := "InstallRecipe"
	recipeTemplate := GetPythonRecipeTemplate(recipeClassName)

	// 2. find keywords in recipe template to confirm correctness
	if !strings.Contains(recipeTemplate, recipeClassName) {
		t.Errorf("Expected recipe template to contain recipeName: '%s' / Template: %s\n", recipeClassName, recipeTemplate)
	}

	keyword := "{{.}}"
	if !strings.Contains(recipeTemplate, keyword) {
		t.Errorf("Expected recipe template to contain: '%s' / Template: %s\n", keyword, recipeTemplate)
	}

	// Generated by CoPilot
	t.Run("basic replacement", func(t *testing.T) {
		name := "MyRecipe"
		result := GetPythonRecipeTemplate(name)
		if !strings.Contains(result, "class MyRecipe(ConanFile)") {
			t.Errorf("Expected recipe class name to be replaced, got: %s", result)
		}
		if !strings.Contains(result, "from conan import ConanFile") {
			t.Errorf("Expected import line in template, got: %s", result)
		}
		if !strings.Contains(result, "settings = \"os\", \"arch\"") {
			t.Errorf("Expected settings line in template, got: %s", result)
		}
	})
}

/*
Unit Test: validate error output from CreateConanRecipeFile() when zero Pkg IDs/refs
are provided
*/
func TestCommon_CreateConanRecipeFile_Error_ZeroPkgIds(t *testing.T) {

	// Inputs
	var pkgs []ConanPkgRef
	recipeClassName := "InstallRecipe"

	// Execute method to test behavior
	recipeFile, recipeFileErr := CreateConanRecipeFile(pkgs, recipeClassName)

	// Validate output
	if errors.Is(recipeFileErr, nil) {
		t.Error("Expected error to NOT be nil")
	}

	if !strings.EqualFold(recipeFileErr.Error(), ERR_MSG_MISSING_ID_REF) {
		t.Errorf("Expected error message to match.\nExpected:  %s\nActual: %s\n",
			ERR_MSG_MISSING_ID_REF, recipeFileErr.Error())
	}

	if !strings.EqualFold(recipeFile, "") {
		t.Errorf("Expected recipe file path to be empty string. Path: %s\n", recipeFile)
	}
}

/*
Unit Test: validate success output from CreateConanRecipeFile()
*/
func TestCommon_CreateConanRecipeFile_Success(t *testing.T) {

	// 1. create package IDs for recipe
	// add references
	var ids strings.Builder
	ids.WriteString(fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s", FLAG_PRERELEASE, FLAG_FORCE))
	ids.WriteString(";")
	ids.WriteString(fmt.Sprintf("simplicity-commander/~1.17|%s|%s", FLAG_PRERELEASE, FLAG_TOOL_REQUIRES))
	ids.WriteString(";")
	ids.WriteString("bluetooth_bgbuild/11.2.0-alpha.39@silabs|build_requires#2aad3bba090decc53c3528b51d5ca4fb7c5248ea")
	ids.WriteString(";")
	ids.WriteString("silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7")

	// execute method to test behavior
	refsArr := ParseConanRefs(ids.String())

	// 2. create file with recipe contents
	recipeClassName := "InstallRecipe"
	recipeFile, recipeFileErr := CreateConanRecipeFile(refsArr, recipeClassName)
	if recipeFileErr != nil {
		t.Errorf("Failed creating recipe file. Error: %s\n", recipeFileErr.Error())
	}

	// 3. read contents of recipe file
	recipeData, recipeReadErr := os.ReadFile(recipeFile)
	if recipeReadErr != nil {
		t.Errorf("Failed to read contents from recipe file: %s / Error: %s\n", recipeFile, recipeReadErr.Error())
	}

	// 4. convert receipe contents from byte[] to string
	recipeContents := string(recipeData)

	// REQUIRES
	// 5. test recipe for package ID: 7-zip/22.01@silabs/stable
	keyword := "self.requires(\"" + refsArr[0].getPkgId() + "\",force=True)"
	if !strings.Contains(recipeContents, keyword) {
		t.Errorf("Expected recipe file to contain: '%s' / Actual: %s\n", keyword, recipeContents)
	}

	requirementsFuncName := "def requirements(self):"
	if !strings.Contains(recipeContents, requirementsFuncName) {
		t.Errorf("Expected recipe file to contain: '%s' / Actual: %s\n",
			requirementsFuncName, recipeContents)
	}

	// TOOL-REQUIRES
	// 6. test recipe for package ID: gcc-arm-none-eabi/12.2.rel1@silabs/stable
	keyword = "self.tool_requires(\"" + refsArr[1].getPkgId() + "\", visible=True)"
	if !strings.Contains(recipeContents, keyword) {
		t.Errorf("Expected recipe file to contain: '%s'\nActualRecipe: %s\n", keyword, recipeContents)
	}

	buildRequirementsFuncName := "def build_requirements(self):"
	if !strings.Contains(recipeContents, buildRequirementsFuncName) {
		t.Errorf("Expected recipe file to contain: '%s' / Actual: %s\n",
			buildRequirementsFuncName, recipeContents)
	}

	// BUILD-REQUIRES
	// 7. verify build requirements retain the reference without the internal flag
	buildRequiresRef := refsArr[2].getPkgIdStr(false, true, false)
	keyword = "self.requires(\"" + buildRequiresRef + "\")"
	if !strings.Contains(recipeContents, keyword) {
		t.Errorf("Expected recipe file to contain: '%s'\nActualRecipe: %s\n", keyword, recipeContents)
	}
	if strings.Contains(recipeContents, "|"+FLAG_BUILD_REQUIRES) {
		t.Errorf("Expected recipe file to omit build requirement flag. Actual: %s\n", recipeContents)
	}

	// PYTHON-REQUIRES
	// 8. verify Python requirements do not produce recipe statements
	pythonRequiresRef := refsArr[3].getPkgIdStr(false, true, false)
	keyword = "self.requires(\"" + pythonRequiresRef + "\")"
	if strings.Contains(recipeContents, keyword) || strings.Contains(recipeContents, "|"+FLAG_PYTHON_REQUIRES) {
		t.Errorf("Expected recipe file to omit Python requirement. Actual: %s\n", recipeContents)
	}

	// 9. clean up - delete recipe file
	rmRecipeFileErr := os.Remove(recipeFile)
	if rmRecipeFileErr != nil {
		t.Errorf("Failed deleting recipe file. Error: %s\n", rmRecipeFileErr.Error())
	}

	// reset and clean up env vars
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate errors from CreateConanRecipeFile()
*/
func TestCommon_CreateConanRecipeFile_Errors(t *testing.T) {

	// 1. create package IDs for recipe
	var ids strings.Builder
	ids.WriteString(fmt.Sprintf("gecko-sdk/~4.4|%s|%s", FLAG_PRERELEASE, FLAG_FORCE))

	// execute method to test behavior
	//var refsArr *[]ConanPkgRef
	refsArr := ParseConanRefs(ids.String())

	// 2. create list with error msgs
	errorsList := []string{
		"Error creating requirements for recipe",
		"Error parsing recipe template",
		"Error creating recipe file",
		"Error closing recipe file",
	}

	// 3. loop over each error msg.
	for index, expectedErrMsg := range errorsList {
		// 4. set error msg to corresponding global test var
		switch index {
		case 0:
			TestCommon_CreateRecipe_Error1 = expectedErrMsg
		case 1:
			TestCommon_CreateRecipe_Error2 = expectedErrMsg
		case 2:
			TestCommon_CreateRecipe_Error3 = expectedErrMsg
		case 3:
			TestCommon_CreateRecipe_Error4 = expectedErrMsg
		}

		// 5. execute method for behavior
		recipeClassName := "InstallRecipe"
		recipeFile, recipeFileErr := CreateConanRecipeFile(refsArr, recipeClassName)

		// 6. confirm error is set
		if recipeFileErr == nil {
			t.Errorf("Expected error but it was NIL. Index: %d\n Error: %s\n", index, expectedErrMsg)
		}

		// 7. confirm error msg matches
		if !strings.Contains(recipeFileErr.Error(), expectedErrMsg) {
			t.Errorf("Expected different error message. Expected: %s\nActual: %s\n", expectedErrMsg, recipeFileErr.Error())
		}

		os.Remove(recipeFile)

		// 8. clear out env var for next test
		Reset_TestCommon_GlobalVars()
	}

}

/*
Unit Test: validate errors from CreateConanRecipeFile()
*/
func TestCommon_CreateConanRecipeFile_ConanHomeDir_Errors(t *testing.T) {
	// 1. create package IDs for recipe
	// add references
	var ids strings.Builder
	ids.WriteString(fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s", FLAG_PRERELEASE, FLAG_FORCE))
	ids.WriteString(";")
	ids.WriteString(fmt.Sprintf("simplicity-commander/~1.17|%s|%s", FLAG_PRERELEASE, FLAG_TOOL_REQUIRES))

	// execute method to test behavior
	refsArr := ParseConanRefs(ids.String())

	// temporarily replace GetConanHomeDir() function pointer with func that returns invalid path

	originalFunc := createConanRecipeFileHomeDirFunc
	defer func() { createConanRecipeFileHomeDirFunc = originalFunc }()
	createConanRecipeFileHomeDirFunc = func() string { return "" }

	// 2. create file with recipe contents
	recipeClassName := "InstallRecipe"
	_, recipeFileErr := CreateConanRecipeFile(refsArr, recipeClassName)
	if recipeFileErr == nil {
		t.Error("Expected error, but it was nil")
	}

	expectedErrMsg := fmt.Sprintf(ERR_MSG_CREATE_TEMP_RECIPE_FAIL, ERR_MSG_CONAN_HOME_NO_PATH)
	if !strings.EqualFold(expectedErrMsg, recipeFileErr.Error()) {
		t.Errorf("Expected errors to match. Expected: %s\nActual: %v\n", expectedErrMsg, recipeFileErr.Error())
	}
}

/*
Unit Test: validate errors from CreateConanRecipeFile()
*/
func TestCommon_CreateConanRecipeFile_MakeTempDir_Errors(t *testing.T) {
	// 1. create package IDs for recipe
	// add references
	var ids strings.Builder
	ids.WriteString(fmt.Sprintf("gecko-sdk/4.5.0-ifc1@matter|%s|%s", FLAG_PRERELEASE, FLAG_FORCE))
	ids.WriteString(";")
	ids.WriteString(fmt.Sprintf("simplicity-commander/~1.17|%s|%s", FLAG_PRERELEASE, FLAG_TOOL_REQUIRES))

	// execute method to test behavior
	refsArr := ParseConanRefs(ids.String())

	// temporarily replace GetConanHomeDir() function pointer with func that returns temp path
	tempDir := slttestlib.TempDir(t)
	originalFunc := createConanRecipeFileHomeDirFunc
	defer func() { createConanRecipeFileHomeDirFunc = originalFunc }()
	createConanRecipeFileHomeDirFunc = func() string { return tempDir }

	// temporarily replace os.Mkdir() function pointer with func that returns error
	originalFunc2 := createConanRecipeFileMkDirFunc
	defer func() { createConanRecipeFileMkDirFunc = originalFunc2 }()
	errMsg := "failed to create temp dir in CONAN_HOME dir"
	createConanRecipeFileMkDirFunc = func(_ string, _ os.FileMode) error { return errors.New(errMsg) }

	// 2. create file with recipe contents
	recipeClassName := "InstallRecipe"
	_, recipeFileErr := CreateConanRecipeFile(refsArr, recipeClassName)

	// 3. verify errors
	if recipeFileErr == nil {
		t.Error("Expected error, but it was nil")
	}

	expectedErrMsg := fmt.Sprintf(ERR_MSG_CREATE_TEMP_RECIPE_FAIL, errMsg)
	if !strings.EqualFold(expectedErrMsg, recipeFileErr.Error()) {
		t.Errorf("Expected errors to match. Expected: %s\nActual: %v\n", expectedErrMsg, recipeFileErr.Error())
	}
}

// =================  LOCKFILE TESTS =================

/*
Unit Test: validate CreateConanLockfile() does not create a lockfile when
lockfile content is empty
*/
func TestCommon_CreateConanLockfile_EmptyContent(t *testing.T) {
	// 1. provide empty lockfile content and recipe path
	conanLockfileContent := ""
	recipePath := ""

	// 2. create the lockfile
	conanLockfilePath, conanLockfileErr := CreateConanLockfile(conanLockfileContent, recipePath)

	// 3. confirm no lockfile path or error is returned
	if conanLockfileErr != nil {
		t.Errorf("Expected nil error. Actual: %v\n", conanLockfileErr)
	}
	if conanLockfilePath != "" {
		t.Errorf("Expected empty lockfile path. Actual: %s\n", conanLockfilePath)
	}
}

/*
Unit Test: validate CreateConanLockfile() returns an error when the recipe
path is empty
*/
func TestCommon_CreateConanLockfile_EmptyRecipePath(t *testing.T) {
	// 1. provide lockfile content without a recipe path
	conanLockfileContent := "{}"
	recipePath := ""

	// 2. create the lockfile
	conanLockfilePath, conanLockfileErr := CreateConanLockfile(conanLockfileContent, recipePath)

	// 3. confirm the missing recipe path error and empty result
	if conanLockfileErr == nil {
		t.Error("Expected error, but it was nil")
	} else if conanLockfileErr.Error() != ERR_MSG_MISSING_RECIPE_PATH {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %s\n",
			ERR_MSG_MISSING_RECIPE_PATH, conanLockfileErr.Error())
	}
	if conanLockfilePath != "" {
		t.Errorf("Expected empty lockfile path. Actual: %s\n", conanLockfilePath)
	}
}

/*
Unit Test: validate CreateConanLockfile() creates conan.lock beside the
recipe file with the provided content
*/
func TestCommon_CreateConanLockfile_Success(t *testing.T) {
	// 1. create a temporary recipe path and lockfile content
	tempDir := slttestlib.TempDir(t)
	recipePath := filepath.Join(tempDir, "conanfile.py")
	conanLockfileContent := "{\"version\":\"0.5\"}"

	// 2. create the lockfile
	conanLockfilePath, conanLockfileErr := CreateConanLockfile(conanLockfileContent, recipePath)

	// 3. confirm the lockfile was created at the expected path
	expectedLockfilePath := filepath.Join(tempDir, "conan.lock")
	if conanLockfileErr != nil {
		t.Errorf("Expected nil error. Actual: %v\n", conanLockfileErr)
	}
	if conanLockfilePath != expectedLockfilePath {
		t.Errorf("Expected lockfile path to match.\nExpected: %s\nActual: %s\n",
			expectedLockfilePath, conanLockfilePath)
	}

	// 4. read and confirm the lockfile content
	lockfileData, lockfileReadErr := os.ReadFile(conanLockfilePath)
	if lockfileReadErr != nil {
		t.Errorf("Failed to read lockfile. Error: %v\n", lockfileReadErr)
	} else if string(lockfileData) != conanLockfileContent {
		t.Errorf("Expected lockfile content to match.\nExpected: %s\nActual: %s\n",
			conanLockfileContent, string(lockfileData))
	}
}

/*
Unit Test: validate CreateConanLockfile() returns the write error when
creating conan.lock fails
*/
func TestCommon_CreateConanLockfile_WriteError(t *testing.T) {
	// 1. replace the lockfile write function with an error return
	expectedErr := errors.New("failed to write conan lockfile")
	originalFunc := CreateConanLockfileOsWriteFunc
	defer func() { CreateConanLockfileOsWriteFunc = originalFunc }()
	CreateConanLockfileOsWriteFunc = func(_ string, _ []byte, _ os.FileMode) error {
		return expectedErr
	}

	// 2. create the lockfile
	recipePath := filepath.Join(slttestlib.TempDir(t), "conanfile.py")
	conanLockfilePath, conanLockfileErr := CreateConanLockfile("{}", recipePath)

	// 3. confirm the injected write error and empty result
	if !errors.Is(conanLockfileErr, expectedErr) {
		t.Errorf("Expected write error. Actual: %v\n", conanLockfileErr)
	}
	if conanLockfilePath != "" {
		t.Errorf("Expected empty lockfile path. Actual: %s\n", conanLockfilePath)
	}
}

/*
Unit Test: validate CreateConanLockfileContent() returns an error when no
lockfile dependencies are provided
*/
func TestCommon_CreateConanLockfileContent_EmptyDependencies(t *testing.T) {
	// 1. provide an empty dependency list
	lockfileRequiresDeps := []ConanPkgRef{}
	lockfileBuildRequires := []ConanPkgRef{}
	lockfilePythonRequires := []ConanPkgRef{}

	// 2. create the lockfile content
	conanLockfileContent, conanLockfileErr := CreateConanLockfileContent(lockfileRequiresDeps, lockfileBuildRequires, lockfilePythonRequires, CONAN_LOCKFILE_TEMPLATE)

	// 3. confirm the missing dependency error and empty content
	if conanLockfileErr == nil {
		t.Error("Expected error, but it was nil")
	} else if conanLockfileErr.Error() != ERR_MSG_MISSING_ID_REF {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %s\n",
			ERR_MSG_MISSING_ID_REF, conanLockfileErr.Error())
	}
	if conanLockfileContent != "" {
		t.Errorf("Expected empty lockfile content. Actual: %s\n", conanLockfileContent)
	}
}

/*
Unit Test: validate CreateConanLockfileContent() returns an error when the
lockfile template cannot be parsed
*/
func TestCommon_CreateConanLockfileContent_InvalidTemplate(t *testing.T) {
	// 1. create the lockfile dependencies with pinned package revisions
	lockfileRequiresDeps := ParseConanRefs("cmake/3.30.2@silabs#8798657aa78b2da38a3ae465f2d10090;" +
		"gcc-arm-none-eabi/12.2.rel1@silabs#a2910f647691a3764cd3e48412673f25;" +
		"ninja/1.12.1@silabs#9ce59e07a142d4da1c532b49742fe16d;" +
		"pintool_com.silabs.sdk.stack.sisdk_2025.6.3/2025.6.3@silabs#55f2000b00a6c12370857b4051d2c6d9;" +
		"simplicity-sdk/2025.6.3@silabs#d46ff30f22baba239cd97ecebd35d83f")
	lockfileBuildRequires := []ConanPkgRef{}
	lockfilePythonRequires := ParseConanRefs("silabs_package_assistant/1.4.0@silabs#1234567890")
	invalidTemplate := "{{if .}}"

	// 2. create the lockfile content using the invalid template
	conanLockfileContent, conanLockfileErr := CreateConanLockfileContent(lockfileRequiresDeps, lockfileBuildRequires, lockfilePythonRequires, invalidTemplate)

	// 3. confirm the template parsing error and empty content
	if conanLockfileErr == nil {
		t.Error("Expected error, but it was nil")
	}
	if conanLockfileContent != "" {
		t.Errorf("Expected empty lockfile content. Actual: %s\n", conanLockfileContent)
	}
}

/*
Unit Test: validate CreateConanLockfileContent() creates content for pinned
lockfile dependencies
*/
func TestCommon_CreateConanLockfileContent_Success(t *testing.T) {
	// 1. create the lockfile dependencies with pinned package revisions
	lockfileRefs := []string{
		"cmake/3.30.2@silabs#8798657aa78b2da38a3ae465f2d10090",
		"gcc-arm-none-eabi/12.2.rel1@silabs#a2910f647691a3764cd3e48412673f25",
		"ninja/1.12.1@silabs#9ce59e07a142d4da1c532b49742fe16d",
		"pintool_com.silabs.sdk.stack.sisdk_2025.6.3/2025.6.3@silabs#55f2000b00a6c12370857b4051d2c6d9",
		"simplicity-sdk/2025.6.3@silabs#d46ff30f22baba239cd97ecebd35d83f",
	}
	lockfileBuildRequiresRefs := []string{
		"bluetooth_bgbuild/11.2.0-alpha.39@silabs|build_requires#2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
	}
	lockfilePythonRefs := []string{
		"silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
		"silabs_package_assistant/1.3.2@silabs|python_requires#62f6b6074a84dce77c1fdcba0dcf44d9",
	}
	lockfileRequiresDeps := ParseConanRefs(strings.Join(lockfileRefs, ";"))
	lockfileBuildRequires := ParseConanRefs(strings.Join(lockfileBuildRequiresRefs, ";"))
	lockfilePythonRequires := ParseConanRefs(strings.Join(lockfilePythonRefs, ";"))

	// 2. create the lockfile content using the standard template
	conanLockfileContent, conanLockfileErr := CreateConanLockfileContent(lockfileRequiresDeps, lockfileBuildRequires, lockfilePythonRequires, CONAN_LOCKFILE_TEMPLATE)

	// 3. confirm the lockfile content was created successfully
	if conanLockfileErr != nil {
		t.Errorf("Expected nil error. Actual: %v\n", conanLockfileErr)
	}

	// 4. parse the generated lockfile JSON
	var lockfileContent struct {
		Requires       []string `json:"requires"`
		BuildRequires  []string `json:"build_requires"`
		PythonRequires []string `json:"python_requires"`
	}
	if err := json.Unmarshal([]byte(conanLockfileContent), &lockfileContent); err != nil {
		t.Errorf("Expected valid lockfile JSON. Error: %v\nContent: %s\n", err, conanLockfileContent)
	}

	// 5. verify each lockfile section contains unflagged references in input order
	assert.Equal(t, lockfileRefs, lockfileContent.Requires)
	assert.Equal(t, []string{
		"bluetooth_bgbuild/11.2.0-alpha.39@silabs#2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
	}, lockfileContent.BuildRequires)
	assert.Equal(t, []string{
		"silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
		"silabs_package_assistant/1.3.2@silabs#62f6b6074a84dce77c1fdcba0dcf44d9",
	}, lockfileContent.PythonRequires)

	// 6. verify internal dependency flags are excluded from lockfile content
	if strings.Contains(conanLockfileContent, "|"+FLAG_BUILD_REQUIRES) ||
		strings.Contains(conanLockfileContent, "|"+FLAG_PYTHON_REQUIRES) {
		t.Errorf("Expected lockfile content to omit dependency flags. Actual: %s\n", conanLockfileContent)
	}
}

// ===================== getOsNewline() =====================

/*
Unit Test: validate getOsNewline()
*/
func TestCommon_getOsNewline(t *testing.T) {
	// 1. get newline char for OS
	newline := GetOsNewline()

	// 2. confirm newline based on current OS
	if IsWindowsOS() {
		if !strings.EqualFold(newline, "\r\n") {
			t.Errorf("Expected different newline for Windows.\nExpected: \\r\\n\nActual: %s\n", newline)
		}
	} else if IsMacOS() {
		if !strings.EqualFold(newline, "\r") {
			t.Errorf("Expected different newline for MacOS.\nExpected: \\r\nActual: %s\n", newline)
		}
	} else if IsLinuxOS() {
		if !strings.EqualFold(newline, "\n") {
			t.Errorf("Expected different newline for Linux.\nExpected: \\n\nActual: %s\n", newline)
		}
	} else {
		t.Errorf("Unexpected OS for newline. OS: %s\n", runtime.GOOS)
	}
}

/*
Unit Test: validate Is__OS methods
*/
func TestCommon_Is_OS(t *testing.T) {
	// 1. get current OS
	os := runtime.GOOS

	// 2. confirm correct values for each OS
	isValid := false
	if os == OS_NAME_WIN {
		isValid = IsWindowsOS() && !IsMacOS() && !IsLinuxOS()
	} else if os == OS_NAME_MAC {
		isValid = !IsWindowsOS() && IsMacOS() && !IsLinuxOS()
	} else if os == OS_NAME_LINUX {
		isValid = !IsWindowsOS() && !IsMacOS() && IsLinuxOS()
	} else {
		t.Errorf("Unexpected OS encountered. OS: %s\n", runtime.GOOS)
	}

	if !isValid {
		t.Errorf("For %s OS, unexpected bool value returned.\nWindows: %t\nMacOS: %t\nLinux: %t\n",
			os, IsWindowsOS(), IsMacOS(), IsLinuxOS())
	}
}

func TestCommon_DeleteRecipe_EmptyPath(t *testing.T) {
	recipePath := ""
	err := DeleteConanFile(recipePath)

	if err != nil {
		t.Errorf("Expected nil error, but was %v\n", err)
	}
}

func TestCommon_DeleteRecipe_RealPath(t *testing.T) {

	// create temp dir. testing framework will delete dir after tests run
	tempDir := slttestlib.TempDir(t)

	// set up Recipe file
	recipePath := filepath.Join(tempDir, "sltConanRecipe.py")
	recipeFileContents := `from conan import ConanFile

	class InstallRecipe(ConanFile):
	
		def requirements(self):
			self.requires("suds-cli/1.7.0@silabs/stable")`

	// create recipe file with recipe contents
	writeRecipeFileErr := os.WriteFile(recipePath, []byte(recipeFileContents), 0775)

	// check for errors creating file
	if writeRecipeFileErr != nil {
		t.Errorf("Failed to create test file: %s", recipePath)
	}

	// Execute method to test behavior
	err := DeleteConanFile(recipePath)

	// confirm no error
	if err != nil {
		t.Errorf("Expected nil error, but was %v\n", err)
	}

	// confirm file was deleted and does not exist
	if fileInfo, err := os.Stat(recipePath); err == nil {
		t.Errorf("Expected recipe file was deleted but error was nil.\nFileInfo: %v\n", fileInfo)
	}

	// clear out env var for next test
	Reset_TestCommon_GlobalVars()
}

func TestCommon_GetConanLogFilePath(t *testing.T) {

	assert.Equal(t, "", GetConanLogFilePath())
}

/*
Unit test - IsUseUNC(): confirm correct values returned by method
based on state of environment variable SLT_UNC
*/
func TestCommon_IsUseUNC(t *testing.T) {
	// environment variable is not set
	isEnabled1 := IsUseUNC()
	if isEnabled1 {
		t.Errorf("Expected return value of false, but it was true")
	}

	// environment variable is set with false=0 value
	os.Setenv(ENV_VAR_SLT_UNC, "0")
	isEnabled2 := IsUseUNC()
	if isEnabled2 {
		t.Errorf("Expected return value of false, but it was true")
	}

	// environment variable is set with true=1 value
	os.Setenv(ENV_VAR_SLT_UNC, "1")
	isEnabled3 := IsUseUNC()
	if !isEnabled3 {
		t.Errorf("Expected return value of true, but it was false")
	}

	os.Unsetenv(ENV_VAR_SLT_UNC)
}

func TestCommon_FindProfileFile_InvalidInput(t *testing.T) {
	// OS & Arch empty
	targetOs := ""
	targetArch := ""

	actualOutput := findProfileFile(targetOs, targetArch)

	if actualOutput != "" {
		t.Errorf("Expected output to be empty string, but output was: %s", actualOutput)
	}

	// Arch is empty
	targetOs = OS_NAME_LINUX
	actualOutput = findProfileFile(targetOs, targetArch)

	if actualOutput != "" {
		t.Errorf("Expected output to be empty string, but output was: %s", actualOutput)
	}

	// Unknown OS
	targetOs = "Ubuntu"
	targetArch = OS_ARCH_AMD64
	actualOutput = findProfileFile(targetOs, targetArch)

	if actualOutput != "" {
		t.Errorf("Expected output to be empty string, but output was: %s", actualOutput)
	}

	// Unknown Arch
	targetOs = OS_NAME_MAC
	targetArch = "risc-v"
	actualOutput = findProfileFile(targetOs, targetArch)

	if actualOutput != "" {
		t.Errorf("Expected output to be empty string, but output was: %s", actualOutput)
	}
}

func TestCommon_FindProfileFile_ValidInput(t *testing.T) {

	targetOsArr := []string{OS_NAME_LINUX, OS_NAME_MAC, OS_NAME_WIN}
	targetArchArr := []string{OS_ARCH_AMD64, OS_ARCH_ARM64}

	// test every combination of OS & arch
	for _, targetOs := range targetOsArr {
		for _, targetArch := range targetArchArr {
			// change OS name to confirm input normalized for comparisons
			targetOsUc := strings.ToUpper(targetOs)

			// execute method
			actualOutput := findProfileFile(targetOsUc, targetArch)

			// confirm output is correct
			expectedOutput := targetOs + "_" + targetArch
			if actualOutput != expectedOutput {
				t.Errorf("Expected output to match.\nExpected: '%s'\nActual: '%s'\n",
					expectedOutput, actualOutput)
			}
		}
	}
}

// generated by copilot
func TestCommon_ConanPkgRef_isEqual(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		var a *ConanPkgRef
		b := &ConanPkgRef{}
		if a.isEqual(b) {
			t.Error("Expected false when receiver is nil")
		}
	})
	t.Run("nil argument", func(t *testing.T) {
		a := &ConanPkgRef{}
		var b *ConanPkgRef
		if a.isEqual(b) {
			t.Error("Expected false when argument is nil")
		}
	})
	t.Run("identical fields", func(t *testing.T) {
		a := &ConanPkgRef{Name: "foo", Version: "1.0", User: "u", Channel: "c", Flags: []string{"f1", "f2"}, IsAll: true, RecipeRevision: "r1"}
		b := &ConanPkgRef{Name: "foo", Version: "1.0", User: "u", Channel: "c", Flags: []string{"f1", "f2"}, IsAll: true, RecipeRevision: "r1"}
		if !a.isEqual(b) {
			t.Error("Expected true for identical ConanPkgRef")
		}
	})
	t.Run("different Name", func(t *testing.T) {
		a := &ConanPkgRef{Name: "foo"}
		b := &ConanPkgRef{Name: "bar"}
		if a.isEqual(b) {
			t.Error("Expected false for different Name")
		}
	})
	t.Run("different Version", func(t *testing.T) {
		a := &ConanPkgRef{Version: "1"}
		b := &ConanPkgRef{Version: "2"}
		if a.isEqual(b) {
			t.Error("Expected false for different Version")
		}
	})
	t.Run("different User", func(t *testing.T) {
		a := &ConanPkgRef{User: "a"}
		b := &ConanPkgRef{User: "b"}
		if a.isEqual(b) {
			t.Error("Expected false for different User")
		}
	})
	t.Run("different Channel", func(t *testing.T) {
		a := &ConanPkgRef{Channel: "a"}
		b := &ConanPkgRef{Channel: "b"}
		if a.isEqual(b) {
			t.Error("Expected false for different Channel")
		}
	})
	t.Run("different IsAll", func(t *testing.T) {
		a := &ConanPkgRef{IsAll: true}
		b := &ConanPkgRef{IsAll: false}
		if a.isEqual(b) {
			t.Error("Expected false for different IsAll")
		}
	})
	t.Run("different Revision", func(t *testing.T) {
		a := &ConanPkgRef{RecipeRevision: "a"}
		b := &ConanPkgRef{RecipeRevision: "b"}
		if a.isEqual(b) {
			t.Error("Expected false for different Revision")
		}
	})
	t.Run("different Flags length", func(t *testing.T) {
		a := &ConanPkgRef{Flags: []string{"a"}}
		b := &ConanPkgRef{Flags: []string{"a", "b"}}
		if a.isEqual(b) {
			t.Error("Expected false for different Flags length")
		}
	})
	t.Run("different Flags content", func(t *testing.T) {
		a := &ConanPkgRef{Flags: []string{"a", "b"}}
		b := &ConanPkgRef{Flags: []string{"a", "c"}}
		if a.isEqual(b) {
			t.Error("Expected false for different Flags content")
		}
	})
	t.Run("empty Flags", func(t *testing.T) {
		a := &ConanPkgRef{Flags: []string{}}
		b := &ConanPkgRef{Flags: []string{}}
		if !a.isEqual(b) {
			t.Error("Expected true for empty Flags")
		}
	})
}

/*func TestCommon_GetPythonRecipeTemplate(t *testing.T) {
	t.Run("basic replacement", func(t *testing.T) {
		name := "MyRecipe"
		result := GetPythonRecipeTemplate(name)
		if !strings.Contains(result, "class MyRecipe(ConanFile)") {
			t.Errorf("Expected recipe class name to be replaced, got: %s", result)
		}
		if !strings.Contains(result, "from conan import ConanFile") {
			t.Errorf("Expected import line in template, got: %s", result)
		}
		if !strings.Contains(result, "settings = \"os\", \"arch\"") {
			t.Errorf("Expected settings line in template, got: %s", result)
		}
	})
}*/

/*
Unit test - extractBuildRequiresDepsFromOutput returns nil for invalid
or incomplete Conan dependency graph output.
*/
func TestCommon_extractBuildRequiresDepsFromOutput_Nil_InvalidOrIncompleteOutput(t *testing.T) {
	testCases := []struct {
		name   string
		output string
	}{
		{
			name:   "empty output",
			output: "",
		},
		{
			name: "missing dependency graph",
			output: `Build requirements
bluetooth_bgbuild/11.2.0@silabs#buildrevision - Cache
======== Computing necessary packages ========`,
		},
		{
			name: "missing necessary packages terminator",
			output: `======== Computing dependency graph ========
Build requirements
bluetooth_bgbuild/11.2.0@silabs#buildrevision - Cache`,
		},
		{
			name: "missing Build requirements subsection",
			output: `======== Computing dependency graph ========
Requirements
bluetooth_common/11.2.0@silabs#requirementrevision - Cache
======== Computing necessary packages ========`,
		},
		{
			name: "Build requirements without valid package references",
			output: `======== Computing dependency graph ========
Build requirements
invalid package reference
======== Computing necessary packages ========`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// execute the parser with invalid or incomplete output
			actualBuildRequires := extractBuildRequiresDepsFromOutput(testCase.output)

			// verify the parser returns no package references
			assert.Nil(t, actualBuildRequires)
		})
	}
}

/*
Unit test - extractBuildRequiresDepsFromOutput extracts Build requirements
and stops when a following subsection begins.
*/
func TestCommon_extractBuildRequiresDepsFromOutput_Success_BuildRequirementsOnly(t *testing.T) {
	// provide dependency graph output with following subsections
	cmdOutput := `======== Computing dependency graph ========
Graph root
Requirements
bluetooth_common/11.2.0@silabs#requirementrevision - Cache
Build requirements
bluetooth_bgbuild/11.2.0-alpha.38@silabs#buildrevisionone - Cache
gcc-arm-none-eabi/14.2.rel1@silabs#buildrevisiontwo - Downloaded (sltTempRemote_0)
Python requires
silabs_package_assistant/1.8.0@silabs#pythonrevision - Cache
Overrides
gcc-arm-none-eabi/[14.2.rel1,include_prerelease]@silabs: ['gcc-arm-none-eabi/14.2.rel1@silabs#overriderevision']
Fake requires
unknown/1.2.3@silabs#abcdefghi123456 - Cache
======== Computing necessary packages ========`

	// execute the parser with Conan dependency graph output
	actualBuildRequires := extractBuildRequiresDepsFromOutput(cmdOutput)

	// verify only Build requirements package references are returned
	assert.Len(t, actualBuildRequires, 2)
	verifyConanPkgRef(&actualBuildRequires[0], "bluetooth_bgbuild/11.2.0-alpha.38@silabs#buildrevisionone", map[string]bool{}, "buildrevisionone", t)
	verifyConanPkgRef(&actualBuildRequires[1], "gcc-arm-none-eabi/14.2.rel1@silabs#buildrevisiontwo", map[string]bool{}, "buildrevisiontwo", t)
}

/*
Unit test - extractBuildRequiresDepsFromOutput stops collecting package
references when an arbitrary subsection begins.
*/
func TestCommon_extractBuildRequiresDepsFromOutput_Success_FakeRequiresStopsCollection(t *testing.T) {
	// provide a Build requirements subsection followed by an arbitrary subsection
	cmdOutput := `======== Computing dependency graph ========
Build requirements
bluetooth_bgbuild/11.2.0@silabs#buildrevision - Cache
Fake requires
unknown/1.2.3@silabs#abcdefghi123456 - Cache
======== Computing necessary packages ========`

	// execute the parser with Conan dependency graph output
	actualBuildRequires := extractBuildRequiresDepsFromOutput(cmdOutput)

	// verify the arbitrary subsection package reference is excluded
	assert.Len(t, actualBuildRequires, 1)
	verifyConanPkgRef(&actualBuildRequires[0], "bluetooth_bgbuild/11.2.0@silabs#buildrevision", map[string]bool{}, "buildrevision", t)
}

/*
Unit test - extractBuildRequiresDepsFromOutput stops collecting package
references when a row is missing a revision or parses to incomplete data.
*/
func TestCommon_extractBuildRequiresDepsFromOutput_Success_InvalidPackageRowsStopCollection(t *testing.T) {
	testCases := []struct {
		name        string
		invalidRow  string
		description string
	}{
		{
			name:        "status row without recipe revision",
			invalidRow:  "gcc-arm-none-eabi/14.2.rel1@silabs - Cache",
			description: "a package-shaped row without the recipe revision delimiter",
		},
		{
			name:        "incomplete package reference",
			invalidRow:  "gcc-arm-none-eabi@silabs#incompleterevision - Cache",
			description: "a package-shaped row that parses without a version",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// provide a valid Build requirements row followed by an invalid package row
			cmdOutput := "======== Computing dependency graph ========\n" +
				"Build requirements\n" +
				"bluetooth_bgbuild/11.2.0@silabs#buildrevision - Cache\n" +
				testCase.invalidRow + "\n" +
				"======== Computing necessary packages ========"

			// execute the parser with the invalid termination row
			actualBuildRequires := extractBuildRequiresDepsFromOutput(cmdOutput)

			// verify the parser retains only the preceding valid package reference
			assert.Len(t, actualBuildRequires, 1, testCase.description)
			verifyConanPkgRef(&actualBuildRequires[0], "bluetooth_bgbuild/11.2.0@silabs#buildrevision", map[string]bool{}, "buildrevision", t)
		})
	}
}

/*
Unit test - extractBuildRequiresDepsFromOutput ignores Build requirements
outside the dependency graph section.
*/
func TestCommon_extractBuildRequiresDepsFromOutput_Success_IgnoresLaterSection(t *testing.T) {
	// provide Build requirements in both Conan output sections
	cmdOutput := `======== Computing dependency graph ========
Build requirements
bluetooth_bgbuild/11.2.0@silabs#graphrevision - Cache
======== Computing necessary packages ========
Build requirements
gcc-arm-none-eabi/14.2.rel1@silabs#laterrevision - Cache`

	// execute the parser with Conan dependency graph output
	actualBuildRequires := extractBuildRequiresDepsFromOutput(cmdOutput)

	// verify only the dependency graph package reference is returned
	assert.Len(t, actualBuildRequires, 1)
	verifyConanPkgRef(&actualBuildRequires[0], "bluetooth_bgbuild/11.2.0@silabs#graphrevision", map[string]bool{}, "graphrevision", t)
}

func TestCommon_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// ============ HELPER METHODS ===============

/*
Verify package values are correct
*/
func verifyConanPkgRef(acutalPkg *ConanPkgRef, expectedPkgId string, expectedFlagValues map[string]bool,
	expectedRevision string, t *testing.T) {
	//verify package ID
	if !strings.EqualFold(expectedPkgId, acutalPkg.getPkgId()) {
		t.Errorf("Expected package IDs to match.\nExpected: %s\nActual: %s\n", expectedPkgId, acutalPkg.getPkgId())
	}

	// verify flags
	for flagName, expectedFlagValue := range expectedFlagValues {

		if acutalPkg.hasFlag(flagName) != expectedFlagValue {
			t.Errorf("Expected %v for %s flag.\nConanPkgRef: %v\n", false, flagName, acutalPkg)
		}
	}

	//verify revision
	if !strings.EqualFold(expectedRevision, acutalPkg.RecipeRevision) {
		t.Errorf("Expected revisions to match.\nExpected: %s\nActual: %s\n", expectedRevision, acutalPkg.RecipeRevision)
	}
}

func Reset_TestCommon_GlobalVars() {
	/*TestCommon_ConanHome_Cfg_URL_Err = ""
	TestCommon_ConanHome_Cfg_Download_Zip = ""
	TestCommon_ConanHome_Cfg_Download_Zip_Err = ""

	TestCommon_ConanHome_Dir = ""
	TestCommon_ConanHome_Dir_Err = ""

	TestCommon_ConanHome_Init_Error_Msg = ""
	TestCommon_ConanHome_Init_Status_Msg = ""

	TestCommon_ConanEngine_Exe_Path = ""
	TestCommon_ConanEngine_Exe_Path_Err = ""*/

	TestCommon_CreateRecipe_ErrorOutput = ""
	TestCommon_CreateRecipe_Contents = ""
	TestCommon_CreateRecipe_Error1 = ""
	TestCommon_CreateRecipe_Error2 = ""
	TestCommon_CreateRecipe_Error3 = ""
	TestCommon_CreateRecipe_Error4 = ""

	TestCommon_Download_Err1 = ""
	TestCommon_Download_Err2 = ""
	TestCommon_Download_Err3 = ""
	TestCommon_Download_Err4 = -1
	TestCommon_Download_Err5 = ""

	TestCommon_HandleCmdErr = ""
	TestCommon_ReportExecuteCmdError_Err = ""
	TestCommon_ReportExecuteCmdError_StdOutput = ""

}

//============ Helper Methods ============

type TestExecConanCmd struct {
	Executor        ExecConanCmd
	StdoutSource    string
	StderrSource    string
	ErrorMessage    string
	StdxxxSleepRate string
}

func (e *TestExecConanCmd) SetArgs(args *[]string) {
	e.Executor.cmdArgs = args
}

func (e *TestExecConanCmd) SetStdoutListener(stdoutListener ConanCmdOutputListener) {
	if stdoutListener != nil {
		e.Executor.stdoutListener = stdoutListener
	}
}

func (e *TestExecConanCmd) SetStderrListener(stderrListener ConanCmdOutputListener) {
	if stderrListener != nil {
		e.Executor.stderrListener = stderrListener
	}
}

func (e *TestExecConanCmd) SetStderrSource(stderrData string) {
	e.StderrSource = stderrData
}

func (e *TestExecConanCmd) SetStdoutSource(stdoutData string) {
	e.StdoutSource = stdoutData
}

func (e *TestExecConanCmd) SetStdxxxSleepRate(rate string) {
	e.StdxxxSleepRate = rate
}

func (e *TestExecConanCmd) SetErrorMessage(errMessage string) {
	e.ErrorMessage = errMessage
}

func (e *TestExecConanCmd) Run() (string, error) {
	sleepTime, _ := time.ParseDuration(e.StdxxxSleepRate)
	done := false
	if len(e.StderrSource) > 0 {
		scanner := bufio.NewScanner(strings.NewReader(e.StderrSource))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			time.Sleep(sleepTime)
			if !done && e.Executor.stderrListener != nil {
				done = e.Executor.stderrListener(line)
			}
		}
	}
	if len(e.StdoutSource) > 0 {
		done = false
		scanner := bufio.NewScanner(strings.NewReader(e.StdoutSource))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			time.Sleep(sleepTime)
			if !done && e.Executor.stdoutListener != nil {
				done = e.Executor.stdoutListener(line)
			}
		}
	}
	var cmdOutput strings.Builder
	cmdOutput.WriteString(e.StderrSource)
	cmdOutput.WriteString(e.StdoutSource)

	var cmdErr error
	if len(e.ErrorMessage) > 0 {
		cmdErr = errors.New(e.ErrorMessage)
	}

	return cmdOutput.String(), cmdErr
}

/*
Helper method to setup env for tests that use ExecuteConanCmdWithProgress()
*/

func Setup_Executor_For_Tests(args *[]string,
	stdoutSimulatedOutput string, stderrSimulatedOutput string,
	conanSimulatedErrorMsg string,
	timeBetweenSimulatedStdxxxOutput string,
	ProgressStdout_Logger *strings.Builder,
	ProgressStderr_Logger *strings.Builder,
	ProgressStdoutWriters *[]io.Writer,
	ProgressStderrWriters *[]io.Writer) {

	// Progress: trackers to capture cmd progress. Note: when isShowProgress==false,
	// add listeners to confirm no progress is reported
	if ProgressStdout_Logger != nil {
		ProgressStdout_Logger.Reset()
	}
	if ProgressStderr_Logger != nil {
		ProgressStderr_Logger.Reset()
	}

	if ProgressStdoutWriters != nil && ProgressStdout_Logger != nil {
		*ProgressStdoutWriters = []io.Writer{}
		*ProgressStdoutWriters = append(*ProgressStdoutWriters, ProgressStdout_Logger)
	}
	if ProgressStderrWriters != nil && ProgressStderr_Logger != nil {
		*ProgressStderrWriters = []io.Writer{}
		*ProgressStderrWriters = append(*ProgressStderrWriters, ProgressStderr_Logger)
	}

	// Executor: Create text executor for simulating execution of {conan.exe install} command
	testExecutor := TestExecConanCmd{Executor: ExecConanCmd{}}

	// Args: set up input arguments for cmd
	testExecutor.SetArgs(args)

	// Progress: add listeners that capture cmd progress
	//testExecutor.SetStderrListener(InstallProgressStdoutListener)
	//testExecutor.SetStdoutListener(InstallProgressStdoutListener)

	// Output: configure output processed by executor during
	// simulation of {conan.exe install} execution. NOTE: status/progress
	// output from {conan.exe} is sent to STDERR by go and actual results/output
	// from {conan.exe} is sent to STDOUT by go
	testExecutor.SetStdoutSource(stdoutSimulatedOutput)
	testExecutor.SetStderrSource(stderrSimulatedOutput)

	// Error: configure simulate error while executing {conan.exe}
	testExecutor.SetErrorMessage(conanSimulatedErrorMsg)

	// Output: when simulating output from {conan.exe}, provide time delay
	// between each line of output to simulate real-world processing of
	// stdout/stderr output
	testExecutor.SetStdxxxSleepRate(timeBetweenSimulatedStdxxxOutput)

	// Executor: add executor to array of test executors for createConanExec()
	// and ExecuteConanCmdWithProgress() in root.go to use
	TestConanCmdExecutors = append(TestConanCmdExecutors, &testExecutor)
}

func createConanHomeDirWithLogs(conanHomeDirPath string, fileContent string, t *testing.T) []string {
	paths := []string{}
	// filenames within same directory as log file
	files := []string{
		".conan.db",
		".internal",
		"cacert.pem",
		"cacert.pem.timestamp",
		"global.conf",
		"global.conf.timestamp",
		"remotes.json",
		"remotes.json.timestamp",
		"settings.yml",
		"settings.yml.timestamp",
		"slt-remotes.json",
		"slt-remotes.json.timestamp",
		"sltconan.log",
		"sltconan.log.20251121193433",
		"sltconan.log.20251121193857",
		"sltconan.log.20251121194347",
		"sltconan.log.20251121194928",
		"sltconan.log.20251121195340",
	}
	for _, fileName := range files {
		testFilePath := filepath.Join(conanHomeDirPath, fileName)
		paths = append(paths, testFilePath)
		// create directory {tempDir}/conan/
		//os.MkdirAll(filepath.Dir(conanExeName), os.ModePerm)

		// create empty file with write perm
		writeFileTestConanExeErr := os.WriteFile(testFilePath, []byte(fileContent), os.ModePerm)
		if writeFileTestConanExeErr != nil {
			t.Errorf("Failed to create test file: %s", testFilePath)
		}
	}
	dirs := []string{
		"download_cache",
		"extensions",
		"migrations",
		"p",
		"profiles",
	}
	for _, dirName := range dirs {
		testDirName := filepath.Join(conanHomeDirPath, dirName)
		paths = append(paths, testDirName)
		os.Mkdir(testDirName, os.ModePerm)
	}
	return paths
}

func GetDependenciesOutput_PkgIDWithErrorKeyword() string {
	return `could not compute dependencies: conan engine dependencies
details: errors: Not found in local cache, looking in remotes...
pintool/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
pintool/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 2b697d496a7f7ee2cfb962e26f874560
silabs_package_assistant/1.2.4@silabs: Not found in local cache, looking in remotes...
silabs_package_assistant/1.2.4@silabs: Checking remote: platform-mcu-conan-ci
silabs_package_assistant/1.2.4@silabs: Checking remote: gsdk-conan-production
silabs_package_assistant/1.2.4@silabs: Downloaded recipe revision 5c707284c178b63e65998f778260864c
boards_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
boards_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
boards_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 41f42d64f9982ef97fec34051a8a0eef
devices/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
devices/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
devices/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 85b3570cdcbdcc8f03102d71b78c1746
platform_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
platform_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
platform_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision a2c1915278b7a25b7f0fbd1eee9a5f52
cmsis/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
cmsis/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
cmsis/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 18be1f1f92ccd1737ed846bf3e230fb7
boards/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
boards/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
boards/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 6558fa5310802323d7eb6ff6c7648c30
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision bc0cd6b036df87a87158c856a34b65bc
devices_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
devices_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
devices_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision feb59bc1166d7ccd1b2580f142300ad4
platform_core/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
platform_core/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
platform_core/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 99cb6bdb5532dc3bd0d058de96bdf6ef
glib/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
glib/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
glib/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 856193c3827430e3f1eb2596e7f443fb
segger/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
segger/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
segger/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 83eeef47b38f2b22fa7d387d59bdf9a2
security_mbedtls/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
security_mbedtls/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
security_mbedtls/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 60acb2d93ed98e60aa1e436367d03d69
micriumos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
micriumos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
micriumos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 975efdcc77b2f68287a2c4c971c7c092
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision dfacfc159ec17c64800f74b350a0d675
security_tfm/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
security_tfm/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
security_tfm/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 1ac23b3fb9ba90af650775e35adbb3f7
security_sxsymcrypt/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
security_sxsymcrypt/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
security_sxsymcrypt/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 7e3ea34ca1acf6cde24d571d3b39ca16
security_se_manager/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
security_se_manager/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
security_se_manager/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision e19e748b48f03419f427e3984ea2ef3c
freertos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
freertos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
freertos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 39d8af0572b9a491b5a1daad58ca3f98
security_mbedtls_source/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
security_mbedtls_source/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
security_mbedtls_source/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision d47ad750964d8b288eec37e61e213094
security_libcryptosoc/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
security_libcryptosoc/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
security_libcryptosoc/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 99cf660378e1227a270642de395e5d86
base_sdk/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
base_sdk/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
base_sdk/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision e74173ce3d09b49978cd38434eace000
platform_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
platform_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
platform_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 148048b92b9c2808e71309a1f600ad62
cmsis_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
cmsis_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
cmsis_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision e35bc27513f709f0b6108bb823f0ae5f
platform_core_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
platform_core_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
platform_core_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision ae65f664cd10afb0588fe70cbff3c723
printf/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
printf/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
printf/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 63a77b6ad2ca2b469e915f65ecb05bb7
unity_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
unity_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
unity_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 0d63d4db2cd8588a8628ef7bba729dc8
unity_test_framework/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
unity_test_framework/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
unity_test_framework/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 8c4edaf7b00e6f5eeb955f6a2ffac92b
cmsis_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
cmsis_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
cmsis_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 0f782a482e3d03f3bc7b2a1a5153e52c
rv2_framework_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
rv2_framework_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
rv2_framework_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 66462bdfc6cca4f88522c9b7133350cf
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 6766237321b52d50d379a3ede8ed4665
segger_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
segger_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
segger_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 8f96071a033f04bfd0568653447f2fb2
platform_riscv_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
platform_riscv_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
platform_riscv_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision acabdae875db7aed14ab781856d161e4
micriumos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
micriumos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platform-mcu-conan-ci
micriumos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 4dae053783b06c40b6a4fb55a3c996c8
Graph root
sltConanRecipe1563179089.py: /tmp/sltConanRecipe1563179089.py
Requirements
base_sdk/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#e74173ce3d09b49978cd38434eace000 - Downloaded (platform-mcu-conan-ci)
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#bc0cd6b036df87a87158c856a34b65bc - Downloaded (platform-mcu-conan-ci)
boards/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#6558fa5310802323d7eb6ff6c7648c30 - Downloaded (platform-mcu-conan-ci)
boards_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#41f42d64f9982ef97fec34051a8a0eef - Downloaded (platform-mcu-conan-ci)
cmsis/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#18be1f1f92ccd1737ed846bf3e230fb7 - Downloaded (platform-mcu-conan-ci)
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#dfacfc159ec17c64800f74b350a0d675 - Downloaded (platform-mcu-conan-ci)
cmsis_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#e35bc27513f709f0b6108bb823f0ae5f - Downloaded (platform-mcu-conan-ci)
cmsis_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#0f782a482e3d03f3bc7b2a1a5153e52c - Downloaded (platform-mcu-conan-ci)
devices/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#85b3570cdcbdcc8f03102d71b78c1746 - Downloaded (platform-mcu-conan-ci)
devices_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#feb59bc1166d7ccd1b2580f142300ad4 - Downloaded (platform-mcu-conan-ci)
freertos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#39d8af0572b9a491b5a1daad58ca3f98 - Downloaded (platform-mcu-conan-ci)
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#6766237321b52d50d379a3ede8ed4665 - Downloaded (platform-mcu-conan-ci)
gcc-arm-none-eabi/12.2.rel1@silabs#ae1178bdc0132d9a4ecbdda761d086ea - Cache
glib/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#856193c3827430e3f1eb2596e7f443fb - Downloaded (platform-mcu-conan-ci)
micriumos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#975efdcc77b2f68287a2c4c971c7c092 - Downloaded (platform-mcu-conan-ci)
micriumos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#4dae053783b06c40b6a4fb55a3c996c8 - Downloaded (platform-mcu-conan-ci)
pintool/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#2b697d496a7f7ee2cfb962e26f874560 - Downloaded (platform-mcu-conan-ci)
platform_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#a2c1915278b7a25b7f0fbd1eee9a5f52 - Downloaded (platform-mcu-conan-ci)
platform_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#148048b92b9c2808e71309a1f600ad62 - Downloaded (platform-mcu-conan-ci)
platform_core/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#99cb6bdb5532dc3bd0d058de96bdf6ef - Downloaded (platform-mcu-conan-ci)
platform_core_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#ae65f664cd10afb0588fe70cbff3c723 - Downloaded (platform-mcu-conan-ci)
platform_riscv_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#acabdae875db7aed14ab781856d161e4 - Downloaded (platform-mcu-conan-ci)
printf/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#63a77b6ad2ca2b469e915f65ecb05bb7 - Downloaded (platform-mcu-conan-ci)
rv2_framework_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#66462bdfc6cca4f88522c9b7133350cf - Downloaded (platform-mcu-conan-ci)
security_libcryptosoc/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#99cf660378e1227a270642de395e5d86 - Downloaded (platform-mcu-conan-ci)
security_mbedtls/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#60acb2d93ed98e60aa1e436367d03d69 - Downloaded (platform-mcu-conan-ci)
security_mbedtls_source/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#d47ad750964d8b288eec37e61e213094 - Downloaded (platform-mcu-conan-ci)
security_se_manager/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#e19e748b48f03419f427e3984ea2ef3c - Downloaded (platform-mcu-conan-ci)
security_sxsymcrypt/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#7e3ea34ca1acf6cde24d571d3b39ca16 - Downloaded (platform-mcu-conan-ci)
security_tfm/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#1ac23b3fb9ba90af650775e35adbb3f7 - Downloaded (platform-mcu-conan-ci)
segger/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#83eeef47b38f2b22fa7d387d59bdf9a2 - Downloaded (platform-mcu-conan-ci)
segger_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#8f96071a033f04bfd0568653447f2fb2 - Downloaded (platform-mcu-conan-ci)
unity_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#0d63d4db2cd8588a8628ef7bba729dc8 - Downloaded (platform-mcu-conan-ci)
unity_test_framework/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#8c4edaf7b00e6f5eeb955f6a2ffac92b - Downloaded (platform-mcu-conan-ci)
Python requires
silabs_package_assistant/1.2.4@silabs#5c707284c178b63e65998f778260864c - Downloaded (gsdk-conan-production)
Resolved version ranges
boards_internal/[>0,include_prerelease]@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: boards_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors
cmsis_common_internal/[>0,include_prerelease]@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: cmsis_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors
freertos_internal/[>0,include_prerelease]@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors
micriumos_internal/[>0,include_prerelease]@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: micriumos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors
pintool/[>0,include_prerelease]@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: pintool/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors
platform_common_internal/[>0,include_prerelease]@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: platform_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors
platform_core_internal/[>0,include_prerelease]@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: platform_core_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors
platform_riscv_internal/[>0,include_prerelease]@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: platform_riscv_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors
segger_internal/[>0,include_prerelease]@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: segger_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors
silabs_package_assistant/[>=1]@silabs: silabs_package_assistant/1.2.4@silabs
======== Computing necessary packages ========
Requirements
base_sdk/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#e74173ce3d09b49978cd38434eace000:da39a3ee5e6b4b0d3255bfef95601890afd80709#1ea00cbd235e325b5598081894c47dd6 - Download (platform-mcu-conan-ci)
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#bc0cd6b036df87a87158c856a34b65bc:da39a3ee5e6b4b0d3255bfef95601890afd80709#948fcd774f9bf1d3f5575fab15f8565c - Download (platform-mcu-conan-ci)
boards/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#6558fa5310802323d7eb6ff6c7648c30:da39a3ee5e6b4b0d3255bfef95601890afd80709#cbcd3b236743ec19bc7808c6560c77db - Download (platform-mcu-conan-ci)
boards_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#41f42d64f9982ef97fec34051a8a0eef:da39a3ee5e6b4b0d3255bfef95601890afd80709#35bb69b68d3fc14c9222aa741d01efe0 - Download (platform-mcu-conan-ci)
cmsis/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#18be1f1f92ccd1737ed846bf3e230fb7:da39a3ee5e6b4b0d3255bfef95601890afd80709#3a2058102d2da1dc40a351f20658115d - Download (platform-mcu-conan-ci)
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#dfacfc159ec17c64800f74b350a0d675:da39a3ee5e6b4b0d3255bfef95601890afd80709#6744e19e508195b817a6e01a8e6b831c - Download (platform-mcu-conan-ci)
cmsis_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#e35bc27513f709f0b6108bb823f0ae5f:da39a3ee5e6b4b0d3255bfef95601890afd80709#213e753f6e1eeec3bc5f059cf21a1ee8 - Download (platform-mcu-conan-ci)
cmsis_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#0f782a482e3d03f3bc7b2a1a5153e52c:da39a3ee5e6b4b0d3255bfef95601890afd80709#be44552c19390faccd5bd058afda2a44 - Download (platform-mcu-conan-ci)
devices/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#85b3570cdcbdcc8f03102d71b78c1746:da39a3ee5e6b4b0d3255bfef95601890afd80709#15bb97f886b07984170fa752bcc72743 - Download (platform-mcu-conan-ci)
devices_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#feb59bc1166d7ccd1b2580f142300ad4:da39a3ee5e6b4b0d3255bfef95601890afd80709#fcf9ffb816ba229ecf8a18fee7326b3a - Download (platform-mcu-conan-ci)
freertos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#39d8af0572b9a491b5a1daad58ca3f98:da39a3ee5e6b4b0d3255bfef95601890afd80709#766b1322eb46e0e5dbe51ab8535b25e7 - Download (platform-mcu-conan-ci)
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#6766237321b52d50d379a3ede8ed4665:da39a3ee5e6b4b0d3255bfef95601890afd80709#ae2560f42bacc6e0bba8100ee38a5664 - Download (platform-mcu-conan-ci)
gcc-arm-none-eabi/12.2.rel1@silabs#ae1178bdc0132d9a4ecbdda761d086ea:63fead0844576fc02943e16909f08fcdddd6f44b#13cc3c04379e6f9c12f81e45fc2d6ae1 - Cache
glib/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#856193c3827430e3f1eb2596e7f443fb:da39a3ee5e6b4b0d3255bfef95601890afd80709#e5d915b699e7a7f0d82f07c793bfaa9b - Download (platform-mcu-conan-ci)
micriumos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#975efdcc77b2f68287a2c4c971c7c092:da39a3ee5e6b4b0d3255bfef95601890afd80709#899575fc5f76935b3347ddbe5de75ba1 - Download (platform-mcu-conan-ci)
micriumos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#4dae053783b06c40b6a4fb55a3c996c8:da39a3ee5e6b4b0d3255bfef95601890afd80709#21deecf36a7d0766ef6e0b159e6e727f - Download (platform-mcu-conan-ci)
pintool/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#2b697d496a7f7ee2cfb962e26f874560:da39a3ee5e6b4b0d3255bfef95601890afd80709#2e26ccf1d41eb1bfb6826fffc43c6ec4 - Download (platform-mcu-conan-ci)
platform_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#a2c1915278b7a25b7f0fbd1eee9a5f52:da39a3ee5e6b4b0d3255bfef95601890afd80709#a9fde5d56ebc7ba31138508bfe9f3b67 - Download (platform-mcu-conan-ci)
platform_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#148048b92b9c2808e71309a1f600ad62:da39a3ee5e6b4b0d3255bfef95601890afd80709#22361513005e1370273fe44d51d27481 - Download (platform-mcu-conan-ci)
platform_core/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#99cb6bdb5532dc3bd0d058de96bdf6ef:da39a3ee5e6b4b0d3255bfef95601890afd80709#e95f8a08ff9cd9fcc2da99413d34972a - Download (platform-mcu-conan-ci)
platform_core_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#ae65f664cd10afb0588fe70cbff3c723:da39a3ee5e6b4b0d3255bfef95601890afd80709#fab72f1880df4baaf9fa01438fd214f1 - Download (platform-mcu-conan-ci)
platform_riscv_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#acabdae875db7aed14ab781856d161e4:da39a3ee5e6b4b0d3255bfef95601890afd80709#dce93fa6f11b89e4ba5ae912bca377e3 - Download (platform-mcu-conan-ci)
printf/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#63a77b6ad2ca2b469e915f65ecb05bb7:da39a3ee5e6b4b0d3255bfef95601890afd80709#76e5ca00d776b690373d43a5d1e22ed6 - Download (platform-mcu-conan-ci)
rv2_framework_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#66462bdfc6cca4f88522c9b7133350cf:da39a3ee5e6b4b0d3255bfef95601890afd80709#59864ed308df167cdab07610820c7a7b - Download (platform-mcu-conan-ci)
security_libcryptosoc/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#99cf660378e1227a270642de395e5d86:da39a3ee5e6b4b0d3255bfef95601890afd80709#138df255d41ad538c729180f5d0d7eba - Download (platform-mcu-conan-ci)
security_mbedtls/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#60acb2d93ed98e60aa1e436367d03d69:da39a3ee5e6b4b0d3255bfef95601890afd80709#fc396fab52c2bb7cefa4c58350a5446b - Download (platform-mcu-conan-ci)
security_mbedtls_source/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#d47ad750964d8b288eec37e61e213094:da39a3ee5e6b4b0d3255bfef95601890afd80709#5e8e4a106da366c56bbfe4ba9fdf7365 - Download (platform-mcu-conan-ci)
security_se_manager/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#e19e748b48f03419f427e3984ea2ef3c:da39a3ee5e6b4b0d3255bfef95601890afd80709#dceefff7c362a24a6df20a75968c4ab8 - Download (platform-mcu-conan-ci)
security_sxsymcrypt/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#7e3ea34ca1acf6cde24d571d3b39ca16:da39a3ee5e6b4b0d3255bfef95601890afd80709#71f295a1b7454cd156518663198d33f8 - Download (platform-mcu-conan-ci)
security_tfm/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#1ac23b3fb9ba90af650775e35adbb3f7:da39a3ee5e6b4b0d3255bfef95601890afd80709#4409328cdd95032b3fe650c85d667afe - Download (platform-mcu-conan-ci)
segger/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#83eeef47b38f2b22fa7d387d59bdf9a2:da39a3ee5e6b4b0d3255bfef95601890afd80709#c42021758a1a00695eff843c0e346284 - Download (platform-mcu-conan-ci)
segger_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#8f96071a033f04bfd0568653447f2fb2:da39a3ee5e6b4b0d3255bfef95601890afd80709#7159f6e4ccb1fd7e75b5727994aec234 - Download (platform-mcu-conan-ci)
unity_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#0d63d4db2cd8588a8628ef7bba729dc8:da39a3ee5e6b4b0d3255bfef95601890afd80709#346e8ada9d39711e9d6b821fa574e209 - Download (platform-mcu-conan-ci)
unity_test_framework/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#8c4edaf7b00e6f5eeb955f6a2ffac92b:da39a3ee5e6b4b0d3255bfef95601890afd80709#5e85d683207e2be2464121045cb643be - Download (platform-mcu-conan-ci)
--------
{
"cmsis/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#18be1f1f92ccd1737ed846bf3e230fb7:da39a3ee5e6b4b0d3255bfef95601890afd80709#3a2058102d2da1dc40a351f20658115d": {
"name": "cmsis",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "18be1f1f92ccd1737ed846bf3e230fb7",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "3a2058102d2da1dc40a351f20658115d"
},
"gcc-arm-none-eabi/12.2.rel1@silabs#ae1178bdc0132d9a4ecbdda761d086ea:63fead0844576fc02943e16909f08fcdddd6f44b#13cc3c04379e6f9c12f81e45fc2d6ae1": {
"name": "gcc-arm-none-eabi",
"version": "12.2.rel1",
"user": "silabs",
"channel": null,
"recipe_revision": "ae1178bdc0132d9a4ecbdda761d086ea",
"package_id": "63fead0844576fc02943e16909f08fcdddd6f44b",
"package_revision": "13cc3c04379e6f9c12f81e45fc2d6ae1"
},
"pintool/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#2b697d496a7f7ee2cfb962e26f874560:da39a3ee5e6b4b0d3255bfef95601890afd80709#2e26ccf1d41eb1bfb6826fffc43c6ec4": {
"name": "pintool",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "2b697d496a7f7ee2cfb962e26f874560",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "2e26ccf1d41eb1bfb6826fffc43c6ec4"
},
"platform_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#a2c1915278b7a25b7f0fbd1eee9a5f52:da39a3ee5e6b4b0d3255bfef95601890afd80709#a9fde5d56ebc7ba31138508bfe9f3b67": {
"name": "platform_common",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "a2c1915278b7a25b7f0fbd1eee9a5f52",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "a9fde5d56ebc7ba31138508bfe9f3b67"
},
"security_libcryptosoc/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#99cf660378e1227a270642de395e5d86:da39a3ee5e6b4b0d3255bfef95601890afd80709#138df255d41ad538c729180f5d0d7eba": {
"name": "security_libcryptosoc",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "99cf660378e1227a270642de395e5d86",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "138df255d41ad538c729180f5d0d7eba"
},
"security_mbedtls_source/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#d47ad750964d8b288eec37e61e213094:da39a3ee5e6b4b0d3255bfef95601890afd80709#5e8e4a106da366c56bbfe4ba9fdf7365": {
"name": "security_mbedtls_source",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "d47ad750964d8b288eec37e61e213094",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "5e8e4a106da366c56bbfe4ba9fdf7365"
},
"security_tfm/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#1ac23b3fb9ba90af650775e35adbb3f7:da39a3ee5e6b4b0d3255bfef95601890afd80709#4409328cdd95032b3fe650c85d667afe": {
"name": "security_tfm",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "1ac23b3fb9ba90af650775e35adbb3f7",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "4409328cdd95032b3fe650c85d667afe"
},
"segger/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#83eeef47b38f2b22fa7d387d59bdf9a2:da39a3ee5e6b4b0d3255bfef95601890afd80709#c42021758a1a00695eff843c0e346284": {
"name": "segger",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "83eeef47b38f2b22fa7d387d59bdf9a2",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "c42021758a1a00695eff843c0e346284"
},
"unity_test_framework/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#8c4edaf7b00e6f5eeb955f6a2ffac92b:da39a3ee5e6b4b0d3255bfef95601890afd80709#5e85d683207e2be2464121045cb643be": {
"name": "unity_test_framework",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "8c4edaf7b00e6f5eeb955f6a2ffac92b",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "5e85d683207e2be2464121045cb643be"
},
"base_sdk/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#e74173ce3d09b49978cd38434eace000:da39a3ee5e6b4b0d3255bfef95601890afd80709#1ea00cbd235e325b5598081894c47dd6": {
"name": "base_sdk",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "e74173ce3d09b49978cd38434eace000",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "1ea00cbd235e325b5598081894c47dd6"
},
"board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#bc0cd6b036df87a87158c856a34b65bc:da39a3ee5e6b4b0d3255bfef95601890afd80709#948fcd774f9bf1d3f5575fab15f8565c": {
"name": "board_drivers",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "bc0cd6b036df87a87158c856a34b65bc",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "948fcd774f9bf1d3f5575fab15f8565c"
},
"cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#dfacfc159ec17c64800f74b350a0d675:da39a3ee5e6b4b0d3255bfef95601890afd80709#6744e19e508195b817a6e01a8e6b831c": {
"name": "cmsis_common",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "dfacfc159ec17c64800f74b350a0d675",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "6744e19e508195b817a6e01a8e6b831c"
},
"devices/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#85b3570cdcbdcc8f03102d71b78c1746:da39a3ee5e6b4b0d3255bfef95601890afd80709#15bb97f886b07984170fa752bcc72743": {
"name": "devices",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "85b3570cdcbdcc8f03102d71b78c1746",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "15bb97f886b07984170fa752bcc72743"
},
"boards/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#6558fa5310802323d7eb6ff6c7648c30:da39a3ee5e6b4b0d3255bfef95601890afd80709#cbcd3b236743ec19bc7808c6560c77db": {
"name": "boards",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "6558fa5310802323d7eb6ff6c7648c30",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "cbcd3b236743ec19bc7808c6560c77db"
},
"freertos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#39d8af0572b9a491b5a1daad58ca3f98:da39a3ee5e6b4b0d3255bfef95601890afd80709#766b1322eb46e0e5dbe51ab8535b25e7": {
"name": "freertos",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "39d8af0572b9a491b5a1daad58ca3f98",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "766b1322eb46e0e5dbe51ab8535b25e7"
},
"glib/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#856193c3827430e3f1eb2596e7f443fb:da39a3ee5e6b4b0d3255bfef95601890afd80709#e5d915b699e7a7f0d82f07c793bfaa9b": {
"name": "glib",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "856193c3827430e3f1eb2596e7f443fb",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "e5d915b699e7a7f0d82f07c793bfaa9b"
},
"micriumos/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#975efdcc77b2f68287a2c4c971c7c092:da39a3ee5e6b4b0d3255bfef95601890afd80709#899575fc5f76935b3347ddbe5de75ba1": {
"name": "micriumos",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "975efdcc77b2f68287a2c4c971c7c092",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "899575fc5f76935b3347ddbe5de75ba1"
},
"security_se_manager/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#e19e748b48f03419f427e3984ea2ef3c:da39a3ee5e6b4b0d3255bfef95601890afd80709#dceefff7c362a24a6df20a75968c4ab8": {
"name": "security_se_manager",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "e19e748b48f03419f427e3984ea2ef3c",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "dceefff7c362a24a6df20a75968c4ab8"
},
"security_sxsymcrypt/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#7e3ea34ca1acf6cde24d571d3b39ca16:da39a3ee5e6b4b0d3255bfef95601890afd80709#71f295a1b7454cd156518663198d33f8": {
"name": "security_sxsymcrypt",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "7e3ea34ca1acf6cde24d571d3b39ca16",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "71f295a1b7454cd156518663198d33f8"
},
"security_mbedtls/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#60acb2d93ed98e60aa1e436367d03d69:da39a3ee5e6b4b0d3255bfef95601890afd80709#fc396fab52c2bb7cefa4c58350a5446b": {
"name": "security_mbedtls",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "60acb2d93ed98e60aa1e436367d03d69",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "fc396fab52c2bb7cefa4c58350a5446b"
},
"platform_core/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#99cb6bdb5532dc3bd0d058de96bdf6ef:da39a3ee5e6b4b0d3255bfef95601890afd80709#e95f8a08ff9cd9fcc2da99413d34972a": {
"name": "platform_core",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "99cb6bdb5532dc3bd0d058de96bdf6ef",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "e95f8a08ff9cd9fcc2da99413d34972a"
},
"cmsis_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#e35bc27513f709f0b6108bb823f0ae5f:da39a3ee5e6b4b0d3255bfef95601890afd80709#213e753f6e1eeec3bc5f059cf21a1ee8": {
"name": "cmsis_common_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "e35bc27513f709f0b6108bb823f0ae5f",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "213e753f6e1eeec3bc5f059cf21a1ee8"
},
"devices_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#feb59bc1166d7ccd1b2580f142300ad4:da39a3ee5e6b4b0d3255bfef95601890afd80709#fcf9ffb816ba229ecf8a18fee7326b3a": {
"name": "devices_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "feb59bc1166d7ccd1b2580f142300ad4",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "fcf9ffb816ba229ecf8a18fee7326b3a"
},
"platform_common_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#148048b92b9c2808e71309a1f600ad62:da39a3ee5e6b4b0d3255bfef95601890afd80709#22361513005e1370273fe44d51d27481": {
"name": "platform_common_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "148048b92b9c2808e71309a1f600ad62",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "22361513005e1370273fe44d51d27481"
},
"printf/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#63a77b6ad2ca2b469e915f65ecb05bb7:da39a3ee5e6b4b0d3255bfef95601890afd80709#76e5ca00d776b690373d43a5d1e22ed6": {
"name": "printf",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "63a77b6ad2ca2b469e915f65ecb05bb7",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "76e5ca00d776b690373d43a5d1e22ed6"
},
"rv2_framework_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#66462bdfc6cca4f88522c9b7133350cf:da39a3ee5e6b4b0d3255bfef95601890afd80709#59864ed308df167cdab07610820c7a7b": {
"name": "rv2_framework_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "66462bdfc6cca4f88522c9b7133350cf",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "59864ed308df167cdab07610820c7a7b"
},
"segger_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#8f96071a033f04bfd0568653447f2fb2:da39a3ee5e6b4b0d3255bfef95601890afd80709#7159f6e4ccb1fd7e75b5727994aec234": {
"name": "segger_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "8f96071a033f04bfd0568653447f2fb2",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "7159f6e4ccb1fd7e75b5727994aec234"
},
"unity_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#0d63d4db2cd8588a8628ef7bba729dc8:da39a3ee5e6b4b0d3255bfef95601890afd80709#346e8ada9d39711e9d6b821fa574e209": {
"name": "unity_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "0d63d4db2cd8588a8628ef7bba729dc8",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "346e8ada9d39711e9d6b821fa574e209"
},
"boards_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#41f42d64f9982ef97fec34051a8a0eef:da39a3ee5e6b4b0d3255bfef95601890afd80709#35bb69b68d3fc14c9222aa741d01efe0": {
"name": "boards_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "41f42d64f9982ef97fec34051a8a0eef",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "35bb69b68d3fc14c9222aa741d01efe0"
},
"cmsis_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#0f782a482e3d03f3bc7b2a1a5153e52c:da39a3ee5e6b4b0d3255bfef95601890afd80709#be44552c19390faccd5bd058afda2a44": {
"name": "cmsis_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "0f782a482e3d03f3bc7b2a1a5153e52c",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "be44552c19390faccd5bd058afda2a44"
},
"micriumos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#4dae053783b06c40b6a4fb55a3c996c8:da39a3ee5e6b4b0d3255bfef95601890afd80709#21deecf36a7d0766ef6e0b159e6e727f": {
"name": "micriumos_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "4dae053783b06c40b6a4fb55a3c996c8",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "21deecf36a7d0766ef6e0b159e6e727f"
},
"freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#6766237321b52d50d379a3ede8ed4665:da39a3ee5e6b4b0d3255bfef95601890afd80709#ae2560f42bacc6e0bba8100ee38a5664": {
"name": "freertos_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "6766237321b52d50d379a3ede8ed4665",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "ae2560f42bacc6e0bba8100ee38a5664"
},
"platform_core_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#ae65f664cd10afb0588fe70cbff3c723:da39a3ee5e6b4b0d3255bfef95601890afd80709#fab72f1880df4baaf9fa01438fd214f1": {
"name": "platform_core_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "ae65f664cd10afb0588fe70cbff3c723",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "fab72f1880df4baaf9fa01438fd214f1"
},
"platform_riscv_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#acabdae875db7aed14ab781856d161e4:da39a3ee5e6b4b0d3255bfef95601890afd80709#dce93fa6f11b89e4ba5ae912bca377e3": {
"name": "platform_riscv_internal",
"version": "0.0.5",
"user": "silabs",
"channel": "platform_mtl-11261-fix-common_memcpy-memset-build-errors",
"recipe_revision": "acabdae875db7aed14ab781856d161e4",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "dce93fa6f11b89e4ba5ae912bca377e3"
}
}
`

}

/*
Unit Test: validate ValidateVersionRange() accepts supported version range formats
and rejects invalid inputs with condition-specific errors and format examples.
*/
func TestCommon_ValidateConanVersion(t *testing.T) {
	validCases := []struct {
		name  string
		input string
	}{
		{"compound_gte_lt", ">=1.0 <2.0"},
		{"compound_gt_lte", ">1.0 <=2.0"},
		{"compound_ascending_calendar_versions", ">=2025.12.3 <2026.6.3"},
		{"compound_with_prerelease_and_build", ">1.2.3-beta <=2.0.0+build.45.a"},
		{"open_lower_gte", ">=1.5"},
		{"open_lower_gt", ">1.5"},
		{"open_upper_lt", "<3.0"},
		{"open_upper_lte", "<=3.0"},
		{"tilde_major", "~1"},
		{"tilde_minor", "~2.5"},
		{"tilde_patch", "~2.5.2"},
		{"exact_simple", "2.8.0"},
		{"exact_alpha_token", "1.2.3.a.8"},
		{"exact_prerelease", "1.2.3-beta"},
		{"exact_prerelease_and_build", "1.2.3-pre.1.2.1+build.45.a"},
		{"trimmed_input", "  >=1.5  "},
		{"bracket_compound", "[>=1.0 <2.0]"},
		{"bracket_open_lower", "[>=1.5]"},
		{"bracket_open_upper", "[<3.0]"},
		{"bracket_tilde", "[~2.5.2]"},
		{"bracket_exact", "[2.8.0]"},
		{"bracket_trimmed", "  [>=1.5]  "},
		{"latest_with_include_prerelease", "[>0,include_prerelease]"},
		{"tilde_with_include_prerelease", "[~4.3,include_prerelease]"},
		{"prerelease_range_with_include_prerelease", "[>=3.0.1 <3.0.2,include_prerelease]"},
		{"qualified_exact_with_include_prerelease", "[4.5.0-ifc1,include_prerelease]"},
	}

	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateConanVersion(tc.input); err != nil {
				t.Fatalf("Expected valid range, got error: %v", err)
			}
		})
	}

	invalidCases := []struct {
		name              string
		input             string
		conditionContains string
	}{
		{"empty", "", VALIDATE_VERSION_EMPTY_ERROR_MSG},
		{"whitespace_only", "   ", VALIDATE_VERSION_EMPTY_ERROR_MSG},
		{"bracket_empty", "[]", VALIDATE_VERSION_EMPTY_ERROR_MSG},
		{"bracket_only_whitespace", "[   ]", VALIDATE_VERSION_EMPTY_ERROR_MSG},
		{"space_after_operator", ">= 1.0 <2.0", VALIDATE_VERSION_INVALID_2_CMPND_BOUND_ERR_MSG},
		{"space_in_single_bound", ">= 1.5", VALIDATE_VERSION_EMPTY_ERROR_MSG},
		{"caret_in_single_bound", "^1.5", VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG},
		{"standalone_equals", "=1.0", VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG},
		{"missing_version_after_operator", ">=", VALIDATE_VERSION_EMPTY_ERROR_MSG},
		{"missing_version_after_tilde", "~", VALIDATE_VERSION_INVALID_TILDE_OP_ERR_MSG},
		{"two_lower_bounds", ">=1.0 >=2.0", VALIDATE_VERSION_UPPER_BOUND_OP_ERR_MSG},
		{"two_upper_bounds", "<1.0 <2.0", VALIDATE_VERSION_LOWER_BOUND_OP_ERR_MSG},
		{"too_many_bounds", ">=1.0 <2.0 <3.0", VALIDATE_VERSION_INVALID_2_CMPND_BOUND_ERR_MSG},
		{"invalid_exact_operator_token", "2.>8.0", VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG},
		{"uppercase_version", "1.2.3-Beta", VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG},
		{"empty_dot_token", "1..2", VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG},
		{"empty_prerelease_token", "1.2.3-", VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG},
		{"unmatched_open_bracket", "[>=1.0", VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG},
		{"compound_descending_bounds", ">2026.6.3 <=2025.12.3", VALIDATE_VERSION_LOWER_NOT_LESS_THAN_UPPER_ERROR_MSG},
		{"compound_equal_bounds", ">=2.0 <2.0", VALIDATE_VERSION_LOWER_NOT_LESS_THAN_UPPER_ERROR_MSG},
		{"bracket_compound_descending_bounds", "[>2026.6.3 <=2025.12.3]", VALIDATE_VERSION_LOWER_NOT_LESS_THAN_UPPER_ERROR_MSG},
		{"unknown_version_setting", "[>0,unknown_setting]", VALIDATE_VERSION_UNKNOWN_SETTING_ERR_MSG},
		{"empty_version_setting", "[>0,]", VALIDATE_VERSION_EMPTY_SETTING_ERR_MSG},
		{"empty_range_with_setting", "[,include_prerelease]", VALIDATE_VERSION_EMPTY_RANGE_WITH_SETTINGS_ERR_MSG},
		{"duplicate_version_setting", "[>0,include_prerelease,include_prerelease]", VALIDATE_VERSION_DUPLICATE_SETTING_ERR_MSG},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateConanVersion(tc.input)
			if err == nil {
				t.Fatal("Expected validation error, but got nil")
			}
			errMsg := err.Error()
			if !strings.Contains(errMsg, tc.conditionContains) {
				t.Errorf("Expected error to contain %q, got: %s", tc.conditionContains, errMsg)
			}
		})
	}
}

/*
Unit Test: verify that HasConanVersionRange identifies supported Conan range expressions
while leaving exact versions and non-version values unclassified as ranges.
*/
func TestCommon_HasConanVersionRange_DetectsRangesOnly(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"compound_gte_lt", ">=1.0 <2.0", true},
		{"compound_gt_lte", ">1.0 <=2.0", true},
		{"bracketed_compound", "[>=1.0 <2.0]", true},
		{"open_ended_lower_gte", ">=1.5", true},
		{"open_ended_lower_gt", ">1.5", true},
		{"open_ended_upper_lt", "<3.0", true},
		{"open_ended_upper_lte", "<=3.0", true},
		{"tilde_major", "~1", true},
		{"tilde_patch", "~2.5.2", true},
		{"bracketed_tilde", "[~2.5.2]", true},
		{"range_with_include_prerelease", "[>0,include_prerelease]", true},
		{"compound_with_include_prerelease", "[>=3.0.1 <3.0.2,include_prerelease]", true},
		{"exact_version", "2.8.0", false},
		{"exact_prerelease_version", "1.2.3-beta", false},
		{"empty", "", false},
		{"whitespace_only", "   ", false},
		{"non_version_text", "abc", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange the candidate version text for range classification.
			versionRange := tt.input

			// Act by checking whether the candidate is a Conan version range.
			result := HasConanVersionRange(versionRange)

			// Assert that the range classification matches the expected result.
			assert.Equal(t, tt.expected, result)
		})
	}
}

/*
Unit Test: splitConanVersionSettings() and validateConanVersionSettings() parse optional
Conan version settings and reject invalid or duplicate settings.
*/
func TestCommon_ValidateConanVersionSettings_TestSettings(t *testing.T) {
	rangeText, settings, err := splitConanVersionSettings(">=1.5")
	if err != nil {
		t.Fatalf("Expected no error for range without settings, got: %v", err)
	}
	if rangeText != ">=1.5" || len(settings) != 0 {
		t.Fatalf("Expected range '>=1.5' with no settings, got range=%q settings=%v", rangeText, settings)
	}

	rangeText, settings, err = splitConanVersionSettings(">0,include_prerelease")
	if err != nil {
		t.Fatalf("Expected no error for valid settings split, got: %v", err)
	}
	if rangeText != ">0" || len(settings) != 1 || settings[0] != CONAN_VERSION_SETTING_INCLUDE_PRERELEASE {
		t.Fatalf("Expected parsed include_prerelease setting, got range=%q settings=%v", rangeText, settings)
	}
	if err := validateConanVersionSettings(settings); err != nil {
		t.Fatalf("Expected include_prerelease setting to be valid, got: %v", err)
	}

	_, _, err = splitConanVersionSettings(",include_prerelease")
	if err == nil || !strings.Contains(err.Error(), VALIDATE_VERSION_EMPTY_RANGE_WITH_SETTINGS_ERR_MSG) {
		t.Fatalf("Expected empty range error, got: %v", err)
	}

	_, _, err = splitConanVersionSettings(">0,")
	if err == nil || !strings.Contains(err.Error(), VALIDATE_VERSION_EMPTY_SETTING_ERR_MSG) {
		t.Fatalf("Expected empty setting error, got: %v", err)
	}

	err = validateConanVersionSettings([]string{"unknown_setting"})
	if err == nil || !strings.Contains(err.Error(), VALIDATE_VERSION_UNKNOWN_SETTING_ERR_MSG) {
		t.Fatalf("Expected unknown setting error, got: %v", err)
	}

	err = validateConanVersionSettings([]string{CONAN_VERSION_SETTING_INCLUDE_PRERELEASE, CONAN_VERSION_SETTING_INCLUDE_PRERELEASE})
	if err == nil || !strings.Contains(err.Error(), VALIDATE_VERSION_DUPLICATE_SETTING_ERR_MSG) {
		t.Fatalf("Expected duplicate setting error, got: %v", err)
	}
}

/*
Unit Test: ValidateConanVersion() accepts VersionConversion() outputs that include
the include_prerelease setting.
*/
func TestCommon_ValidateConanVersion_VersionConversionOutputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"latest_with_prerelease", "[>0,include_prerelease]"},
		{"tilde_with_prerelease", "[~4.3,include_prerelease]"},
		{"plain_semver_prerelease_range", "[>=3.0.1 <3.0.2,include_prerelease]"},
		{"qualified_exact_with_prerelease", "[4.5.0-ifc1,include_prerelease]"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateConanVersion(tc.input); err != nil {
				t.Fatalf("Expected valid VersionConversion output, got error: %v", err)
			}
		})
	}

	pkg := ConanPkgRef{Version: "3.0.1", Flags: []string{FLAG_PRERELEASE}}
	convertedVersion := VersionConversion(pkg)
	if err := ValidateConanVersion(convertedVersion); err != nil {
		t.Fatalf("Expected converted prerelease version to validate, got error: %v", err)
	}
}

/*
Unit Test: ValidateConanPkgVersions() returns nil for nil and empty package slices.
*/
func TestCommon_ValidateConanPkgVersions_NilAndEmpty(t *testing.T) {
	if err := ValidateConanPkgVersions(nil); err != nil {
		t.Fatalf("Expected nil error for nil input, got: %v", err)
	}

	empty := []ConanPkgRef{}
	if err := ValidateConanPkgVersions(empty); err != nil {
		t.Fatalf("Expected nil error for empty input, got: %v", err)
	}
}

/*
Unit Test: ValidateConanPkgVersions() accepts supported exact and range version formats.
*/
func TestCommon_ValidateConanPkgVersions_ValidVersions(t *testing.T) {
	pkgRefs := []ConanPkgRef{
		{Name: "gecko-sdk", Version: "4.4.0", User: "silabs", Channel: "stable"},
		{Name: "suds-cli", Version: ">=1.5", User: "silabs", Channel: "stable"},
		{Name: "simplicity-commander", Version: "~2.5.2", User: "silabs", Channel: "stable"},
		{Name: "vsrpc_lib", Version: "3.0.1", User: "silabs", Channel: "stable", Flags: []string{FLAG_PRERELEASE}},
	}

	if err := ValidateConanPkgVersions(pkgRefs); err != nil {
		t.Fatalf("Expected valid package versions, got error: %v", err)
	}
}

/*
Unit Test: ValidateConanPkgVersions() aggregates invalid package version errors with
package IDs, validation reasons, and acceptable format examples.
*/
func TestCommon_ValidateConanPkgVersions_InvalidVersions(t *testing.T) {
	pkgRefs := []ConanPkgRef{
		{Name: "gecko-sdk", Version: "1.2.3-Beta", User: "silabs", Channel: "stable"},
		{Name: "suds-cli", Version: "=1.0", User: "silabs", Channel: "stable"},
	}

	err := ValidateConanPkgVersions(pkgRefs)
	if err == nil {
		t.Fatal("Expected validation error, but got nil")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, VALIDATE_PKG_VERSIONS_ERROR_MSG_PREFIX) {
		t.Errorf("Expected error to contain prefix %q, got: %s", VALIDATE_PKG_VERSIONS_ERROR_MSG_PREFIX, errMsg)
	}
	if !strings.Contains(errMsg, "gecko-sdk/1.2.3-Beta@silabs/stable") {
		t.Errorf("Expected error to contain invalid gecko-sdk package ID, got: %s", errMsg)
	}
	if !strings.Contains(errMsg, "suds-cli/=1.0@silabs/stable") {
		t.Errorf("Expected error to contain invalid suds-cli package ID, got: %s", errMsg)
	}
	if !strings.Contains(errMsg, VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG) {
		t.Errorf("Expected error to contain unsupported version message, got: %s", errMsg)
	}
	if !strings.Contains(errMsg, VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG) {
		t.Errorf("Expected error to contain unsupported format message, got: %s", errMsg)
	}
	if !strings.Contains(errMsg, VALIDATE_VERSION_FORMAT_EXAMPLES) {
		t.Errorf("Expected error to include format examples, got: %s", errMsg)
	}
}

/*
Unit Test: ValidateConanPkgVersionsAddErrorMsg() appends package ID and validation error
to the collector when both inputs are valid.
*/
func TestCommon_ValidateConanPkgVersionsAddErrorMsg(t *testing.T) {
	var collector strings.Builder
	pkgRef := ConanPkgRef{Name: "gecko-sdk", Version: "1.2.3-Beta", User: "silabs", Channel: "stable"}
	validationErr := fmt.Errorf("unsupported version format provided: %q", "1.2.3-Beta")

	ValidateConanPkgVersionsAddErrorMsg(&collector, pkgRef, validationErr)

	expected := " * gecko-sdk/1.2.3-Beta@silabs/stable - Error: unsupported version format provided: \"1.2.3-Beta\"\n"
	if collector.String() != expected {
		t.Errorf("Expected collector output to match.\nExpected: %q\nActual: %q", expected, collector.String())
	}

	ValidateConanPkgVersionsAddErrorMsg(nil, pkgRef, validationErr)
	ValidateConanPkgVersionsAddErrorMsg(&collector, pkgRef, nil)
	if collector.String() != expected {
		t.Errorf("Expected collector to remain unchanged when inputs are nil, got: %q", collector.String())
	}
}

/*
Unit Test: ValidateConanPkgVersionsGetErrorMsg() returns nil for empty collectors and
builds the aggregated package-version validation error message.
*/
func TestCommon_ValidateConanPkgVersionsGetErrorMsg(t *testing.T) {
	if err := ValidateConanPkgVersionsGetErrorMsg(nil); err != nil {
		t.Fatalf("Expected nil error for nil collector, got: %v", err)
	}

	var emptyCollector strings.Builder
	if err := ValidateConanPkgVersionsGetErrorMsg(&emptyCollector); err != nil {
		t.Fatalf("Expected nil error for empty collector, got: %v", err)
	}

	var collector strings.Builder
	collector.WriteString(" * gecko-sdk/1.2.3-Beta@silabs/stable - Error: unsupported version format provided: \"1.2.3-Beta\"\n")
	err := ValidateConanPkgVersionsGetErrorMsg(&collector)
	if err == nil {
		t.Fatal("Expected aggregated validation error, but got nil")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, VALIDATE_PKG_VERSIONS_ERROR_MSG_PREFIX) {
		t.Errorf("Expected error to contain prefix %q, got: %s", VALIDATE_PKG_VERSIONS_ERROR_MSG_PREFIX, errMsg)
	}
	if !strings.Contains(errMsg, "gecko-sdk/1.2.3-Beta@silabs/stable") {
		t.Errorf("Expected error to contain package ID, got: %s", errMsg)
	}
	if !strings.Contains(errMsg, VALIDATE_VERSION_FORMAT_EXAMPLES) {
		t.Errorf("Expected error to include format examples, got: %s", errMsg)
	}
}

/*
Unit Test: stripVersionRangeBrackets() removes optional surrounding brackets and leaves
unmatched brackets unchanged.
*/
func TestCommon_stripVersionRangeBrackets(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{"compound_with_brackets", "[>=1.0 <2.0]", ">=1.0 <2.0"},
		{"trimmed_brackets", "  [>=1.5]  ", ">=1.5"},
		{"empty_brackets", "[]", ""},
		{"unmatched_open_bracket", "[>=1.0", "[>=1.0"},
		{"no_brackets", ">=1.5", ">=1.5"},
	}
	count := 0
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "compound_with_brackets" {
				count++
			}
			actual := stripVersionRangeBrackets(tc.input)
			if actual != tc.expected {
				t.Errorf("Expected %q, got %q", tc.expected, actual)
			}
		})
	}
}

/*
Unit Test: validateConanPackageVersion() accepts valid Conan version tokens and rejects
empty or invalid tokens.
*/
func TestCommon_validateConanPackageVersion(t *testing.T) {
	validCases := []string{"2.8.0", "1.2.3-beta", "1.2.3-pre.1.2.1+build.45.a"}
	for _, versionText := range validCases {
		t.Run("valid_"+versionText, func(t *testing.T) {
			if err := validateConanPackageVersion(versionText); err != nil {
				t.Fatalf("Expected valid version %q, got error: %v", versionText, err)
			}
		})
	}

	invalidCases := []struct {
		name        string
		versionText string
	}{
		{"empty", ""},
		{"uppercase_prerelease", "1.2.3-Beta"},
		{"empty_dot_token", "1..2"},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateConanPackageVersion(tc.versionText)
			if err == nil {
				t.Fatal("Expected validation error, but got nil")
			}
			if !strings.Contains(err.Error(), VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG) &&
				!strings.Contains(err.Error(), VALIDATE_VERSION_EMPTY_ERROR_MSG) {
				t.Errorf("Expected known validation error, got: %v", err)
			}
		})
	}
}

/*
Unit Test: comparison-operator helpers classify lower, upper, and compound version ranges.
*/
func TestCommon_ComparisonOperatorHelpers(t *testing.T) {
	if !startsWithLowerComparisonOperator(">=1.5") {
		t.Error("Expected >=1.5 to start with lower comparison operator")
	}
	if !startsWithLowerComparisonOperator(">1.5") {
		t.Error("Expected >1.5 to start with lower comparison operator")
	}
	if startsWithLowerComparisonOperator("<3.0") {
		t.Error("Expected <3.0 to not start with lower comparison operator")
	}

	if !startsWithUpperComparisonOperator("<=3.0") {
		t.Error("Expected <=3.0 to start with upper comparison operator")
	}
	if !startsWithUpperComparisonOperator("<3.0") {
		t.Error("Expected <3.0 to start with upper comparison operator")
	}
	if startsWithUpperComparisonOperator(">=1.5") {
		t.Error("Expected >=1.5 to not start with upper comparison operator")
	}

	if !looksLikeCompoundVersionRange(">=1.0 <2.0") {
		t.Error("Expected compound range to be recognized")
	}
	if looksLikeCompoundVersionRange(">=1.5") {
		t.Error("Expected open-ended lower bound to not look like compound range")
	}
	if looksLikeCompoundVersionRange("2.8.0") {
		t.Error("Expected exact version to not look like compound range")
	}
}

/*
Unit Test: version-range validators return matched=true only for their expected shapes
and report validation errors for matched-invalid inputs.
*/
func TestCommon_VersionRangeValidators(t *testing.T) {
	cases := []struct {
		name        string
		validator   func(string) (bool, error)
		input       string
		wantMatched bool
		wantErr     bool
		errContains string
	}{
		{"compound_valid", validateCompoundVersionRange, ">=1.0 <2.0", true, false, ""},
		{"compound_invalid_bounds", validateCompoundVersionRange, ">=1.0 <2.0 <3.0", true, true, VALIDATE_VERSION_INVALID_2_CMPND_BOUND_ERR_MSG},
		{"compound_unmatched", validateCompoundVersionRange, ">=1.5", false, false, ""},
		{"open_lower_valid", validateOpenEndedLowerVersionRange, ">=1.5", true, false, ""},
		{"open_lower_invalid", validateOpenEndedLowerVersionRange, ">=", true, true, VALIDATE_VERSION_EMPTY_ERROR_MSG},
		{"open_lower_unmatched", validateOpenEndedLowerVersionRange, "<3.0", false, false, ""},
		{"open_upper_valid", validateOpenEndedUpperVersionRange, "<3.0", true, false, ""},
		{"open_upper_invalid", validateOpenEndedUpperVersionRange, "<=", true, true, VALIDATE_VERSION_EMPTY_ERROR_MSG},
		{"open_upper_unmatched", validateOpenEndedUpperVersionRange, ">=1.5", false, false, ""},
		{"tilde_valid", validateTildeVersionRange, "~2.5.2", true, false, ""},
		{"tilde_invalid", validateTildeVersionRange, "~", true, true, VALIDATE_VERSION_INVALID_TILDE_OP_ERR_MSG},
		{"tilde_unmatched", validateTildeVersionRange, "2.8.0", false, false, ""},
		{"exact_valid", validateExactVersionRange, "2.8.0", true, false, ""},
		{"exact_invalid", validateExactVersionRange, "1.2.3-Beta", true, true, VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG},
		{"exact_unmatched", validateExactVersionRange, ">=1.5", false, false, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			matched, err := tc.validator(tc.input)
			if matched != tc.wantMatched {
				t.Fatalf("Expected matched=%v, got matched=%v", tc.wantMatched, matched)
			}
			if tc.wantErr {
				if err == nil {
					t.Fatal("Expected validation error, but got nil")
				}
				if len(tc.errContains) > 0 && !strings.Contains(err.Error(), tc.errContains) {
					t.Errorf("Expected error to contain %q, got: %v", tc.errContains, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Expected no error, got: %v", err)
			}
		})
	}
}

/*
Unit Test: validateComparisonBound() and parseComparisonBound() validate comparison
operators and version tokens for lower and upper bounds.
*/
func TestCommon_validateComparisonBoundAndParseComparisonBound(t *testing.T) {
	operator, versionText, err := parseComparisonBound(">=1.5")
	if err != nil {
		t.Fatalf("Expected parse success, got error: %v", err)
	}
	if operator != ">=" || versionText != "1.5" {
		t.Fatalf("Expected operator >= and version 1.5, got operator=%q version=%q", operator, versionText)
	}

	if err := validateComparisonBound(">=1.5", true); err != nil {
		t.Fatalf("Expected valid lower bound, got error: %v", err)
	}
	if err := validateComparisonBound("<=2.0", false); err != nil {
		t.Fatalf("Expected valid upper bound, got error: %v", err)
	}

	_, _, err = parseComparisonBound("=1.0")
	if err == nil || !strings.Contains(err.Error(), VALIDATE_VERSION_STANDALONE_EQ_OP_ERR_MSG) {
		t.Fatalf("Expected standalone '=' error, got: %v", err)
	}

	_, _, err = parseComparisonBound("1.0")
	if err == nil || !strings.Contains(err.Error(), VALIDATE_VERSION_MISSING_CMP_OP_ERR_MSG) {
		t.Fatalf("Expected missing comparison operator error, got: %v", err)
	}

	err = validateComparisonBound("<=2.0", true)
	if err == nil || !strings.Contains(err.Error(), VALIDATE_VERSION_LOWER_BOUND_OP_ERR_MSG) {
		t.Fatalf("Expected lower bound operator error, got: %v", err)
	}

	err = validateComparisonBound(">=1.5", false)
	if err == nil || !strings.Contains(err.Error(), VALIDATE_VERSION_UPPER_BOUND_OP_ERR_MSG) {
		t.Fatalf("Expected upper bound operator error, got: %v", err)
	}
}
