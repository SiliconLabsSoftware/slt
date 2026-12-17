/*******************************************************************************
 * @file
 * @brief Tests loading, merging, and path resolution of project .slconf files.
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

//Package commands unit tests
package commands

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	gotoml "github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/assets"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func TestReadSlConf(t *testing.T) {
	ctrl := gomock.NewController(t)

	// These mocks are consistent against all test cases and can be safely defined here
	mockUtil := mock_util.NewMockUtilAPI(ctrl)

	t.Run("FileDoesNotExist", func(t *testing.T) {
		subCtrl := gomock.NewController(t)
		mockSystem := mock_util.NewMockSystemAPI(subCtrl)
		context := &Core{
			system: mockSystem,
			util:   mockUtil,
		}

		// Setup mocks
		slConfFile := filepath.Join("test_dir", "test_engine.slconf")
		mockSystem.EXPECT().OSIsNotExist(slConfFile).AnyTimes().Return(true)

		r1, r2, err := context.readSlConfForEngine("test_engine", "test_dir", false)
		assert.Nil(t, err)
		assert.Nil(t, r1)
		assert.Nil(t, r2)
	})

	t.Run("FileExistsButReadError", func(t *testing.T) {
		subCtrl := gomock.NewController(t)
		mockSystem := mock_util.NewMockSystemAPI(subCtrl)
		context := &Core{
			system: mockSystem,
			util:   mockUtil,
		}

		// Setup mocks
		slConfFile := filepath.Join("test_dir", "test_engine.slconf")
		mockSystem.EXPECT().OSIsNotExist(slConfFile).AnyTimes().Return(false)
		mockSystem.EXPECT().OSReadFile(slConfFile).Return(nil, errors.New("read error"))

		r1, r2, err := context.readSlConfForEngine("test_engine", "test_dir", false)
		require.Error(t, err)
		assert.Nil(t, r1)
		assert.Nil(t, r2)
		assert.Contains(t, err.Error(), "failed to read .slconf file")
	})

	t.Run("FileExistsButInvalidTOML", func(t *testing.T) {
		subCtrl := gomock.NewController(t)
		mockSystem := mock_util.NewMockSystemAPI(subCtrl)
		context := &Core{
			system: mockSystem,
			util:   mockUtil,
		}

		// Setup mocks
		slConfFile := filepath.Join("test_dir", "test_engine.slconf")
		mockSystem.EXPECT().OSIsNotExist(slConfFile).AnyTimes().Return(false)
		mockSystem.EXPECT().OSReadFile(slConfFile).Return([]byte("invalid toml content"), nil)

		r1, r2, err := context.readSlConfForEngine("test_engine", "test_dir", false)
		require.Error(t, err)
		assert.Nil(t, r1)
		assert.Nil(t, r2)
		assert.Contains(t, err.Error(), "failed to load .slconf file")
	})

	t.Run("ValidFileNoUnc", func(t *testing.T) {
		subCtrl := gomock.NewController(t)
		mockSystem := mock_util.NewMockSystemAPI(subCtrl)
		context := &Core{
			system: mockSystem,
			util:   mockUtil,
		}

		// Valid TOML content
		tomlContent := `
key1 = "value1" # comment1
key2 = "value2" # comment2
arr = [
"a",  # arrcomment
"b"
] 
`

		// Setup mocks
		slConfFile := filepath.Join("test_dir", "test_engine.slconf")
		mockSystem.EXPECT().OSIsNotExist(slConfFile).AnyTimes().Return(false)
		mockSystem.EXPECT().OSReadFile(slConfFile).Return([]byte(tomlContent), nil)

		// Call the new readSlConf
		data, comments, err := context.readSlConfForEngine("test_engine", "test_dir", false)
		assert.NoError(t, err)
		require.NotNil(t, data)
		require.NotNil(t, comments)

		// Check data content
		assert.Equal(t, "value1", data["key1"])
		assert.Equal(t, "value2", data["key2"])
		arrVal, ok := data["arr"].([]any)
		assert.True(t, ok)
		assert.Contains(t, arrVal, "a")
		assert.Contains(t, arrVal, "b")

		// Check comments
		assert.Equal(t, "comment1", comments["value1"])
		assert.Equal(t, "comment2", comments["value2"])
		assert.Equal(t, "arrcomment", comments["a"])
	})

	t.Run("ValidFileWithUnc", func(t *testing.T) {
		subCtrl := gomock.NewController(t)
		mockSystem := mock_util.NewMockSystemAPI(subCtrl)
		context := &Core{
			system: mockSystem,
			util:   mockUtil,
		}

		// Valid TOML content
		tomlContent := `
key1 = "//unc/value1" # comment1
key2 = "//unc/value2" # comment2
arr = [
   "//unc/a", # arrcomment
	 "//unc/b" 
	] 
`

		// Setup mocks
		slConfFile := filepath.Join("test_dir", "test_engine.slconf")
		mockSystem.EXPECT().OSIsNotExist(slConfFile).AnyTimes().Return(false)
		mockSystem.EXPECT().OSReadFile(slConfFile).Return([]byte(tomlContent), nil)

		// Call the new readSlConf
		data, comments, err := context.readSlConfForEngine("test_engine", "test_dir", true)
		assert.NoError(t, err)
		require.NotNil(t, data)
		require.NotNil(t, comments)

		// Check data content
		assert.Equal(t, "//unc/value1", data["key1"])
		assert.Equal(t, "//unc/value2", data["key2"])
		arrVal, ok := data["arr"].([]any)
		assert.True(t, ok)
		assert.Contains(t, arrVal, "//unc/a")
		assert.Contains(t, arrVal, "//unc/b")

		// Check comments
		assert.Equal(t, "comment1", comments["//unc/value1"])
		assert.Equal(t, "comment2", comments["//unc/value2"])
		assert.Equal(t, "arrcomment", comments["//unc/a"])
	})
}

// TestPrepareSlConf tests the prepareSlConf method
func TestPrepareSlConf(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSystem := mock_util.NewMockSystemAPI(ctrl)
	mockUtil := mock_util.NewMockUtilAPI(ctrl)

	t.Run("NonExistentDestDir", func(t *testing.T) {
		context := &Core{
			system: mockSystem,
			util:   mockUtil,
		}

		// Setup mocks
		mockUtil.EXPECT().GetConfigVal("useUnc").AnyTimes().Return("false", nil)
		mockSystem.EXPECT().OSIsNotExist("dest_dir").AnyTimes().Return(true)

		installErrors := &strings.Builder{}
		err := context.prepareSlConf("slconf_dir", "dest_dir", "recipe.slt", []metadata.LocalPackage{}, installErrors)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "non-existent target directory")
	})
}

func TestRemoveUncPrefix(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"C:/foo/bar", "C:/foo/bar"},
		{"\\\\?\\C:/foo/bar", "C:/foo/bar"},
		{"     \\\\?\\C:/foo/bar  ", "C:/foo/bar"},
	}
	for _, c := range cases {
		got := removeUncPrefix(c.in)
		if got != c.want {
			t.Errorf("removeUncPrefix(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalizePaths(t *testing.T) {
	in := slConfData{
		"a": "\\\\?\\C:/foo",
		"b": []any{"\\\\?\\C:/bar", "baz"},
		"c": map[string]any{"d": "\\\\?\\C:/qux"},
	}
	want := slConfData{
		"a": "C:/foo",
		"b": []any{"C:/bar", "baz"},
		"c": map[string]any{"d": "C:/qux"},
	}
	got := normalizePaths(in)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("normalizePaths() = %v, want %v", got, want)
	}
}

func TestMergeMaps(t *testing.T) {
	dst := map[string]any{
		"a": 1,
		"b": map[string]any{"x": 1},
		"c": []any{1, 2},
		"nestedmap": map[string]any{
			"ponies":   []any{"fluttershy", "twilight_sparkle"},
			"dstslice": []any{"rust"},
		},
		"doubleNestedDst": map[string]any{
			"fluffy": map[string]any{
				"bunnies": []any{"coco", "anyanka"},
			},
		},
		"newstuff":      []string{"orange", "tulip"},
		"unique_to_dst": map[string]any{"evergloom": 10},
	}
	src := map[string]any{
		"a": 2,
		"b": map[string]any{"y": 2},
		"c": []any{2, 3},
		"d": 4,
		"nestedmap": map[string]any{
			"ponies":   []any{"rainbow_dash"},
			"srcslice": []any{"gone", "to"},
		},
		"doubleNestedSrc": map[string]any{
			"rough": map[string]any{
				"hedgehogs": []any{"sonic", "shadow"},
			},
		},
		"not-appearing-in-dst": []string{"rarity"},
		"unique_to_src":        map[string]any{"oblivion": 410},
	}
	want := map[string]any{
		"a": 2,
		"b": map[string]any{"x": 1, "y": 2},
		"c": []any{1, 2, 2, 3},
		"d": 4,
		"nestedmap": map[string]any{
			"ponies":   []any{"fluttershy", "twilight_sparkle", "rainbow_dash"},
			"srcslice": []any{"gone", "to"},
			"dstslice": []any{"rust"},
		},
		"doubleNestedDst": map[string]any{
			"fluffy": map[string]any{
				"bunnies": []any{"coco", "anyanka"},
			},
		},
		"doubleNestedSrc": map[string]any{
			"rough": map[string]any{
				"hedgehogs": []any{"sonic", "shadow"},
			},
		},
		"newstuff":             []string{"orange", "tulip"},
		"not-appearing-in-dst": []string{"rarity"},
		"unique_to_dst":        map[string]any{"evergloom": 10},
		"unique_to_src":        map[string]any{"oblivion": 410},
	}
	got := mergeMaps(dst, src)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mergeMaps() = %v, want %v", got, want)
	}
}

// Pass nil to merge method. We expect a nil to act as a no op, and a merge of two nil to return itself just an
// empty map.
func TestMergeMapsNil(t *testing.T) {
	thePinkPonyMap := map[string]any{
		"pink_pony": 78,
		"nested":    map[string]any{"dance": []string{"waltz", "salsa", "jazz", "symphonic metal"}},
	}

	testCases := []struct {
		name string
		// inputs
		dst map[string]any
		src map[string]any
		// expected value
		want map[string]any
	}{
		{"When all nil, the result is empty", nil, nil, map[string]any{}},
		{"Passing nil to the first argument just returns the second", nil, thePinkPonyMap, thePinkPonyMap},
		{"Passing nil to the second argument just returns the first", thePinkPonyMap, nil, thePinkPonyMap},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := mergeMaps(tc.dst, tc.src)
			assert.Equal(t, tc.want, got)
		})
	}
}

// a valid slconf heirarchy should resolve all necessary inclusions and produce a proper combined mapping
func TestResolveInclusions(t *testing.T) {
	workarea := filepath.Join(os.TempDir(), t.Name())
	defer os.RemoveAll(workarea)

	// Sunny day tests do not use system mocks
	systemApi := util.NewSystemAPI()

	// Paths to all relevant files
	tutankhamunSlconf, err := filepath.Abs(filepath.Join(workarea, "tutankhamun.slconf"))
	require.NoError(t, err)
	gizaSlconf := filepath.Join(workarea, "relative_folder/giza.slconf")

	// Create the root level config (ceasar)
	ceasarSlconf := filepath.Join(workarea, "ceasar.slconf")
	ceasarContent := `
include=["relative_folder/giza.slconf", "{path_to_tutakhamun}"]
[something]
numbers = ["1", "2"]`
	// placeholder was used so we can get ab absolute path in there -- both should be handled gracefully
	ceasarContent = strings.ReplaceAll(ceasarContent, "{path_to_tutakhamun}",
		escapeSingleBackslashes(tutankhamunSlconf))
	slttestlib.CreateTestFile(t, ceasarSlconf, ceasarContent)

	// create Tutankhamun config
	tutankhamunContent := `
[something]
numbers = ["5", "6"]
new_stuff = ["the_great"]`
	slttestlib.CreateTestFile(t, tutankhamunSlconf, tutankhamunContent)

	// create giza config
	gizaContent := `
[something]
numbers = ["3", "4"]

[new_map_dropped]
really_new_stuff = "yay"
somewhat_new_stuff = 10
partially_new_slices = ["bunch_of", "magnets"]`
	slttestlib.CreateTestFile(t, gizaSlconf, gizaContent)

	// ------ Actual tests
	ceasar, _, err := readSlConf(ceasarSlconf, false, systemApi)
	require.NoError(t, err)
	resolvedCeasar, err := ceasar.resolveInclusions(ceasarSlconf, systemApi)
	require.NoError(t, err)

	expected := slConfData{
		"something": map[string]any{
			"numbers":   []any{"1", "2", "3", "4", "5", "6"},
			"new_stuff": []any{"the_great"},
		},
		"new_map_dropped": map[string]any{
			"really_new_stuff":     "yay",
			"somewhat_new_stuff":   int64(10),
			"partially_new_slices": []any{"bunch_of", "magnets"},
		},
	}
	assert.Equal(t, expected, resolvedCeasar)
}

func TestSortSlConfDataByValue(t *testing.T) {
	m := slConfData{
		"arr": []any{"b", "a", "c"},
		"nested": map[string]any{
			"narr": []any{"z", "x", "y"},
		},
	}
	want := slConfData{
		"arr": []any{"a", "b", "c"},
		"nested": map[string]any{
			"narr": []any{"x", "y", "z"},
		},
	}
	sortSlConfDataByValue(m)
	if !reflect.DeepEqual(m, want) {
		t.Errorf("sortSlConfDataByValue() = %v, want %v", m, want)
	}
}

func TestGenerateSlConfForArchivePkgsAndFile(t *testing.T) {
	dir := slttestlib.TempDir(t)
	pkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeTools,
			},
			Path:         "C:/tools1",
			DownloadFile: "data",
		},
		{
			Package: metadata.Package{
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeSdk,
			},
			Path:         "C:/sdk1",
			DownloadFile: "data",
		},
		{
			Package: metadata.Package{
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeToolchain,
				Tags:          []string{"slconf:toolchain=gcc"},
			},
			DownloadFile: "data",
			Path:         "C:/gcc1",
		},
	}
	core := &Core{}
	err := core.generateSlConfForArchivePkgs(pkgs, dir)
	if err != nil {
		t.Fatalf("generateSlConfForArchivePkgs failed: %v", err)
	}
	filename := filepath.Join(dir, metadata.ArchiveEngine+".slconf")
	if _, err := os.Stat(filename); err != nil {
		t.Errorf("expected file %s to exist", filename)
	}
	data, err := os.ReadFile(filename)
	assert.NoError(t, err, fmt.Sprintf("error reading file %s: %v", filename, err))

	var slConf slConfData
	err = gotoml.Unmarshal(data, &slConf)
	assert.NoError(t, err, fmt.Sprintf("error parsing toml %s: %v", filename, err))

	validKeys := []string{"core", "slc", "toolchain"}
	for key := range slConf {
		assert.True(t, slices.Contains(validKeys, key), fmt.Sprintf("unexpected key %q found in slConf", key))
	}

	assert.Equal(t, 3, len(slConf))
}

// TestGenerateSlConfForArchivePkgs_RegisteredPackages verifies that
// generateSlConfForArchivePkgs honors the Registered=true branch of its
// inclusion filter (i.e. packages without a DownloadFile) and routes each
// supported PackageType into the correct TOML section of the generated
// archive.slconf file:
//   - tools/apack -> core.tool-path
//   - sdk         -> slc.sdk-package-path
//   - toolchain   -> toolchain.<key>  (key from the "slconf:toolchain=<key>" tag)
//
// One sub-test per unique PackageType is run, each exercising a single
// LocalPackage with Registered=true and no DownloadFile.
func TestGenerateSlConfForArchivePkgs_RegisteredPackages(t *testing.T) {
	type expectation struct {
		topKey string
		verify func(t *testing.T, section map[string]any, path string)
	}

	expectArrContains := func(arrayKey string) func(t *testing.T, section map[string]any, path string) {
		return func(t *testing.T, section map[string]any, path string) {
			arr, ok := section[arrayKey].([]any)
			require.True(t, ok, "expected %q array in section", arrayKey)
			assert.Contains(t, arr, path)
		}
	}

	cases := []struct {
		name     string
		pkg      metadata.LocalPackage
		expected expectation
	}{
		{
			name: "tools",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "commander",
					Version:       "1.23.1",
					InstallerType: metadata.ArchiveEngine,
					PackageType:   metadata.PackageTypeTools,
				},
				Path:     "C:/SiliconLabs/commander",
				Editable: true,
			},
			expected: expectation{
				topKey: "core",
				verify: expectArrContains("tool-path"),
			},
		},
		{
			name: "sdk",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "simplicity-sdk",
					Version:       "2026.6.3",
					InstallerType: metadata.ArchiveEngine,
					PackageType:   metadata.PackageTypeSdk,
				},
				Path:     "C:/SiliconLabs/sdks/simplicity-sdk",
				Editable: true,
			},
			expected: expectation{
				topKey: "slc",
				verify: expectArrContains("sdk-package-path"),
			},
		},
		{
			name: "toolchain",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "iar-ewp-arm",
					Version:       "9.70.1",
					InstallerType: metadata.ArchiveEngine,
					PackageType:   metadata.PackageTypeToolchain,
					Tags:          []string{"slconf:toolchain=iar"},
				},
				Path:     "C:/IAR/EWPARM/9.70.1",
				Editable: true,
			},
			expected: expectation{
				topKey: "toolchain",
				verify: func(t *testing.T, section map[string]any, path string) {
					assert.Equal(t, path, section["iar"])
				},
			},
		},
		{
			name: "apack",
			pkg: metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "slc-cli",
					Version:       "6.0.20",
					InstallerType: metadata.ArchiveEngine,
					PackageType:   metadata.PackageTypeApack,
				},
				Path:     "C:/SiliconLabs/apacks/slc-cli",
				Editable: true,
			},
			expected: expectation{
				topKey: "core",
				verify: expectArrContains("tool-path"),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := slttestlib.TempDir(t)
			core := &Core{}
			require.NoError(t, core.generateSlConfForArchivePkgs(
				[]metadata.LocalPackage{tc.pkg}, dir))

			filename := filepath.Join(dir, metadata.ArchiveEngine+".slconf")
			data, err := os.ReadFile(filename)
			require.NoError(t, err, "error reading file %s", filename)

			var slConf slConfData
			require.NoError(t, gotoml.Unmarshal(data, &slConf), "error parsing toml %s", filename)

			assert.Len(t, slConf, 1, "expected exactly one top-level section")
			section, ok := slConf[tc.expected.topKey].(map[string]any)
			require.True(t, ok, "expected %q section", tc.expected.topKey)
			tc.expected.verify(t, section, tc.pkg.Path)

			for _, otherKey := range []string{"core", "slc", "toolchain"} {
				if otherKey == tc.expected.topKey {
					continue
				}
				assert.NotContains(t, slConf, otherKey, "did not expect %q section", otherKey)
			}
		})
	}
}

func TestWriteCommentsToFile(t *testing.T) {
	// Setup: create a temp TOML file
	workDir, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	tomlContent := `arr = [
  "/path1/path2/data",
  "bar"
]
key = "c:\blah\blah\data"
other = "otherval"
`
	tomlFile := filepath.Join(workDir, "test.slconf")
	if err := os.WriteFile(tomlFile, []byte(tomlContent), 0644); err != nil {
		t.Fatalf("failed to write temp TOML: %v", err)
	}
	defer os.Remove(tomlFile)

	// Comments to insert
	comments := slConfComments{
		"/path1/path2/data":    "comment 1",
		"c:\\blah\\blah\\data": "comment 2",
	}

	core := &Core{system: util.NewSystemAPI()}
	outFile, err := core.writeCommentsToFile(tomlFile, comments)
	if err != nil {
		t.Fatalf("writeCommentsToFile failed: %v", err)
	}
	defer os.Remove(outFile)
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}
	out := string(data)
	if !strings.Contains(out, "/path1/path2/data\",    # comment 1") {
		t.Errorf("expected comment 1 in output: %q", out)
	}
	if !strings.Contains(out, "c:\\\\blah\\\\blah\\\\data\"    # comment 2") {
		t.Errorf("expected comment 2 in output: %q", out)
	}
}

// TestNormalizePaths_slConfData_Case tests the slConfData case in normalizePaths.
func TestNormalizePaths_slConfData_Case(t *testing.T) {
	// Prepare a slConfData with a nested string containing a UNC prefix
	input := slConfData{
		"foo": "\\\\?\\C:\\path\\to\\file",
		"bar": 123,
		"nested": slConfData{
			"baz": "\\\\?\\D:\\another\\path",
		},
	}
	// Call normalizePaths
	result := normalizePaths(input).(slConfData)
	// Check that UNC prefixes are removed from all string values
	if result["foo"] != "C:\\path\\to\\file" {
		t.Errorf("expected foo to be 'C:\\path\\to\\file', got '%v'", result["foo"])
	}
	if result["bar"] != 123 {
		t.Errorf("expected bar to be 123, got '%v'", result["bar"])
	}
	nested, ok := result["nested"].(slConfData)
	if !ok {
		t.Fatalf("expected nested to be slConfData, got %T", result["nested"])
	}
	if nested["baz"] != "D:\\another\\path" {
		t.Errorf("expected nested.baz to be 'D:\\another\\path', got '%v'", nested["baz"])
	}
}

func TestPrepareSlconfErrorOSCreate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	core := &Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	destDir := filepath.Join("destDir", "test")
	slConfDir := filepath.Join("slConfDir", "test")
	slConfDirExpected := filepath.Join(destDir, "autogen")
	slConfFileExpected := filepath.Join(slConfDirExpected, "recipe.slconf")
	gomock.InOrder(
		systemMock.EXPECT().OSIsNotExist(destDir).Times(1).Return(false),
		systemMock.EXPECT().OSIsNotExist(slConfDirExpected).Times(1).Return(false),
	)

	systemMock.EXPECT().OSCreate(slConfFileExpected).Times(1).Return(nil, errors.New("OSCreate error"))
	errExpected := fmt.Sprintf("failed to create SLConf file %s: %v", slConfFileExpected, "OSCreate error")
	errors := strings.Builder{}

	err := core.prepareSlConf(slConfDir, destDir, "recipe.slt", nil, &errors)

	assert.EqualError(t, err, errExpected)
}

func TestPrepareSlconfErrorWriteFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	errorsSb := strings.Builder{}
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	core := &Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	destDir := filepath.Join("destDir", "test")
	destDirAutogen := filepath.Join(destDir, "autogen")
	slConfDir := filepath.Join("slConfDir", "test")
	slConfFileAutogen := filepath.Join(destDirAutogen, "recipe.slconf")
	gomock.InOrder(
		systemMock.EXPECT().OSIsNotExist(destDir).Times(1).Return(false),
		systemMock.EXPECT().OSIsNotExist(destDirAutogen).Times(1).Return(false),
	)
	const testRecipeFile = "recipe-test.slconf"
	f, err := os.Create(testRecipeFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	f.Close()
	defer os.Remove(testRecipeFile)
	systemMock.EXPECT().OSCreate(slConfFileAutogen).Times(1).Return(f, nil)
	systemMock.EXPECT().FileWrite(f, gomock.Any()).Times(1).Return(0, errors.New("FileWrite error"))

	err = core.prepareSlConf(slConfDir, destDir, "recipe.slt", nil, &errorsSb)

	assert.True(t, strings.Contains(err.Error(), "FileWrite error"))
}

// TestCollectComments_DuplicateKey_ExistsTrue tests collectComments when a duplicate key exists (exists == true).
func TestCollectComments_DuplicateKey_ExistsTrue(t *testing.T) {
	// Prepare TOML data with duplicate value for different keys
	tomlData := []byte(`foo = "C:\\path\\to\\file"   # first-comment
bar = "C:\\path\\to\\file"   # second-comment
`)
	// Capture log output
	var logBuf bytes.Buffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(nil)

	comments := collectComments(tomlData, false)
	// The value should be present with the last comment
	wantVal := "C:\\path\\to\\file"
	wantComment := "second-comment"
	if comments[wantVal] != wantComment {
		t.Errorf("expected comment for value '%s' to be '%s', got '%s'", wantVal, wantComment, comments[wantVal])
	}
	// The log should contain a duplicate warning
	logStr := logBuf.String()
	if !strings.Contains(logStr, "Duplicate comment key detected") {
		t.Errorf("expected log to contain duplicate warning, got: %s", logStr)
	}
}

// TestCollectComments_DuplicateArrayValue_ExistsTrue tests collectComments for array value branch when exists == true.
func TestCollectComments_DuplicateArrayValue_ExistsTrue(t *testing.T) {
	// Prepare TOML data with duplicate array value
	tomlData := []byte(`"C:\\path\\to\\file"   # first-comment
"C:\\path\\to\\file"   # second-comment
`)
	// Capture log output
	var logBuf bytes.Buffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(nil)

	comments := collectComments(tomlData, false)
	wantVal := "C:\\path\\to\\file"
	wantComment := "second-comment"
	if comments[wantVal] != wantComment {
		t.Errorf("expected comment for value '%s' to be '%s', got '%s'", wantVal, wantComment, comments[wantVal])
	}
	logStr := logBuf.String()
	if !strings.Contains(logStr, "Duplicate comment key detected") {
		t.Errorf("expected log to contain duplicate warning, got: %s", logStr)
	}
}

func TestSaveSlConfOSMkdirAllError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	core := &Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	destDir := filepath.Join("test", "dir")
	destDirAutogen := filepath.Join(destDir, "autogen")
	systemMock.EXPECT().OSIsNotExist(destDirAutogen).Times(1).Return(true)
	systemMock.EXPECT().OSMkdirAll(destDirAutogen, os.ModePerm).Times(1).Return(errors.New("MkdirAll error"))

	err := core.saveSlConf(slConfData{}, slConfComments{}, destDir, "")

	assert.True(t, strings.Contains(err.Error(), "MkdirAll error"))
}

func TestUpdateUserConfOSOpenError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	core := &Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	destDir := filepath.Join("test", "dir")
	userConfFilename := filepath.Join(destDir, "user.slconf")
	systemMock.EXPECT().OSIsNotExist(userConfFilename).Times(1).Return(false)
	systemMock.EXPECT().OSOpen(userConfFilename).Times(1).Return(nil, errors.New("OSOpen error"))

	err := core.updateUserConf(destDir, "")

	assert.True(t, strings.Contains(err.Error(), "OSOpen error"))
}

// tomlIncludeRel matches updateUserConf: filepath.Rel style path with TOML
// backslash escaping (Windows writes autogen\\file.slconf into the conf).
func tomlIncludeRel(parts ...string) string {
	return strings.ReplaceAll(filepath.Join(parts...), `\`, `\\`)
}

func TestUpdateUserConfSingleLineInclude(t *testing.T) {
	core := &Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	existingRel := tomlIncludeRel("autogen", "existing.slconf")
	newRel := tomlIncludeRel("autogen", "new.slconf")

	t.Run("AppendsToExistingItems", func(t *testing.T) {
		destDir := slttestlib.TempDir(t)
		userConf := filepath.Join(destDir, "user.slconf")
		slttestlib.CreateTestFile(t, userConf, fmt.Sprintf("include = [\"%s\"]\n", existingRel))
		newSlconf := filepath.Join(destDir, "autogen", "new.slconf")
		require.NoError(t, os.MkdirAll(filepath.Dir(newSlconf), 0o755))
		slttestlib.CreateTestFile(t, newSlconf, "")

		require.NoError(t, core.updateUserConf(destDir, newSlconf))

		content, err := os.ReadFile(userConf)
		require.NoError(t, err)
		assert.Contains(t, string(content), fmt.Sprintf("include = [\"%s\", \"%s\"]", existingRel, newRel))
		assert.Equal(t, 1, strings.Count(string(content), "include ="))
	})

	t.Run("FillsEmptyArray", func(t *testing.T) {
		destDir := slttestlib.TempDir(t)
		userConf := filepath.Join(destDir, "user.slconf")
		slttestlib.CreateTestFile(t, userConf, "include = []\n")
		newSlconf := filepath.Join(destDir, "autogen", "new.slconf")
		require.NoError(t, os.MkdirAll(filepath.Dir(newSlconf), 0o755))
		slttestlib.CreateTestFile(t, newSlconf, "")

		require.NoError(t, core.updateUserConf(destDir, newSlconf))

		content, err := os.ReadFile(userConf)
		require.NoError(t, err)
		assert.Contains(t, string(content), fmt.Sprintf("include = [\"%s\"]", newRel))
	})

	t.Run("PreservesTrailingComment", func(t *testing.T) {
		destDir := slttestlib.TempDir(t)
		userConf := filepath.Join(destDir, "user.slconf")
		slttestlib.CreateTestFile(t, userConf, fmt.Sprintf("include = [\"%s\"] # keep me\n", existingRel))
		newSlconf := filepath.Join(destDir, "autogen", "new.slconf")
		require.NoError(t, os.MkdirAll(filepath.Dir(newSlconf), 0o755))
		slttestlib.CreateTestFile(t, newSlconf, "")

		require.NoError(t, core.updateUserConf(destDir, newSlconf))

		content, err := os.ReadFile(userConf)
		require.NoError(t, err)
		assert.Contains(t, string(content), fmt.Sprintf("include = [\"%s\", \"%s\"] # keep me", existingRel, newRel))
	})

	t.Run("SkipsDuplicate", func(t *testing.T) {
		destDir := slttestlib.TempDir(t)
		userConf := filepath.Join(destDir, "user.slconf")
		original := fmt.Sprintf("include = [\"%s\"]\n", existingRel)
		slttestlib.CreateTestFile(t, userConf, original)
		existing := filepath.Join(destDir, "autogen", "existing.slconf")
		require.NoError(t, os.MkdirAll(filepath.Dir(existing), 0o755))
		slttestlib.CreateTestFile(t, existing, "")

		require.NoError(t, core.updateUserConf(destDir, existing))

		content, err := os.ReadFile(userConf)
		require.NoError(t, err)
		assert.Equal(t, original, string(content))
	})
}

func TestInsertIntoSingleLineInclude(t *testing.T) {
	cases := []struct {
		name     string
		line     string
		item     string
		expected string
	}{
		{
			name:     "Empty",
			line:     "include = []",
			item:     "a.slconf",
			expected: `include = ["a.slconf"]`,
		},
		{
			name:     "Existing",
			line:     `include = ["a.slconf"]`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", "b.slconf"]`,
		},
		{
			name:     "TrailingComma",
			line:     `include = ["a.slconf",]`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", "b.slconf"]`,
		},
		{
			name:     "WithComment",
			line:     `include = ["a.slconf"] # note`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", "b.slconf"] # note`,
		},
		{
			name:     "MultipleLines",
			line:     `include = ["a.slconf", "b.slconf", # notepad\n"c.slconf", "d.slconf"] # note`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", "b.slconf", # notepad\n"c.slconf", "d.slconf"] # note`,
		},
		{
			name:     "MultipleLines",
			line:     `include = ["a.slconf", "d.slconf", # notepad\n"c.slconf", "b.slconf", "e.slconf"] # note`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", "d.slconf", # notepad\n"c.slconf", "b.slconf", "e.slconf"] # note`,
		},
		{
			name:     "MultipleLines",
			line:     `include = ["a.slconf", "j.slconf", # notepad\n"c.slconf", "d.slconf"] # note`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", "j.slconf", # notepad\n"c.slconf", "d.slconf", "b.slconf"] # note`,
		},
		{
			name:     "MultipleLines",
			line:     `include = ["a.slconf", "b.slconf", # notepad [but not this]\n"c.slconf", "d.slconf"] # note`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", "b.slconf", # notepad [but not this]\n"c.slconf", "d.slconf"] # note`,
		},
		{
			name:     "TrailingCommentWithBrackets",
			line:     `include = ["a.slconf"] # see [docs]`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", "b.slconf"] # see [docs]`,
		},
		{
			name:     "LinesWithBrackets",
			line:     `include = ["a.slconf", "c_[my_c].slconf"] # see [docs]`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", "c_[my_c].slconf", "b.slconf"] # see [docs]`,
		},
		{
			name:     "SingleQuotesLinesWithBrackets",
			line:     `include = ["a.slconf", 'c_[my_c].slconf'] # see [docs]`,
			item:     "b.slconf",
			expected: `include = ["a.slconf", 'c_[my_c].slconf', "b.slconf"] # see [docs]`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, insertIntoSingleLineInclude(tc.line, tc.item))
		})
	}
}

func TestWriteCommentsToFileOSOpenError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	core := &Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	fileName := "test-file"
	systemMock.EXPECT().OSOpen(fileName).Times(1).Return(nil, errors.New("Open error"))

	ret, err := core.writeCommentsToFile(fileName, slConfComments{})

	assert.True(t, strings.Contains(err.Error(), "Open error"))
	assert.Equal(t, "", ret)
}

func TestWriteCommentsToFileOSCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	core := &Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	fileName := "test-file"
	outputName := fileName + ".with_comments"
	f, err := os.Create(fileName)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	f.Close()
	defer os.Remove(fileName)
	systemMock.EXPECT().OSOpen(fileName).Times(1).Return(f, nil)
	systemMock.EXPECT().OSCreate(outputName).Times(1).Return(nil, errors.New("Create error"))

	ret, err := core.writeCommentsToFile(fileName, slConfComments{})

	assert.True(t, strings.Contains(err.Error(), "Create error"))
	assert.Equal(t, "", ret)
}

func TestEscapeSingleBackslashes(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "No backslashes",
			input:    "abc/def",
			expected: "abc/def",
		},
		{
			name:     "Double backslash",
			input:    "abc\\\\def",
			expected: "abc\\\\def",
		},
	}
	for _, tc := range cases {
		got := escapeSingleBackslashes(tc.input)
		if got != tc.expected {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.expected)
		}
	}
}

func TestCreateNewUserSlConfOSCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	core := &Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	userConfFilename := filepath.Join("test", "test.slconf")
	systemMock.EXPECT().OSCreate(userConfFilename).Times(1).Return(nil, errors.New("OSCreate error"))

	err := core.createNewUserSlConf(userConfFilename, "")

	assert.True(t, strings.Contains(err.Error(), "OSCreate error"))
}

func TestCreateNewUserSlConfFileWriteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	core := &Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	fileName := "test.slconf"
	f, err := os.Create(fileName)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	f.Close()
	defer os.Remove(fileName)
	systemMock.EXPECT().OSCreate(fileName).Times(1).Return(f, nil)
	systemMock.EXPECT().FileWrite(f, gomock.Any()).Times(1).Return(0, errors.New("Write error"))

	err = core.createNewUserSlConf(fileName, "")

	assert.True(t, strings.Contains(err.Error(), "Write error"))
}

func TestFindParamInTagSliceEmptyCase(t *testing.T) {
	assert.Equal(t, findParamInTagSlice([]string{}, "", ""), "")
}

// Ensures that any path, absolute or relative, anywhere in the slconf, is properly found and reported on
// when we ask for allNormalisedPaths
func TestNormaliseAllPathsInSlconf(t *testing.T) {
	workarea := filepath.Join(os.TempDir(), t.Name())
	defer os.RemoveAll(workarea)

	// abs path
	boomstickExtensionPath := slttestlib.MakeWindowsPathUnixSeparators(
		filepath.Join(workarea, "boomstick_extension.slcs"))

	// relative paths
	fluttershySdkPath := "equestria/yellowstone/fluttershy_sdk"
	twilightSparkleSdkPath := "equestria/yellowstone/twilight_sparkle_sdk"
	justAPathPath := "welcome/to/just/a/path"

	ponyData := slConfData{
		"ponies": []any{
			fluttershySdkPath,
			twilightSparkleSdkPath,
		},
		"numbers": []any{0, 1, 2},
		"ids":     []any{"apple"},
		"core": map[string]any{
			"sdk-package-path": []any{boomstickExtensionPath},
			"dice":             "none",
		},
		"justAPath": justAPathPath,
	}

	// Finally, test the normalised paths function and make sure it picked up every path but none of the other data
	ponyPathsSetRaw := ponyData.allProbablePaths()
	// for cross platform tests, convert the set of paths into a different set of paths with unix separators
	ponyPathsSet := make(map[string]any)
	for ponyPath := range ponyPathsSetRaw {
		newPonyPathKey := slttestlib.MakeWindowsPathUnixSeparators(ponyPath)
		ponyPathsSet[newPonyPathKey] = struct{}{}
	}

	assert.Contains(t, ponyPathsSet, fluttershySdkPath)
	assert.Contains(t, ponyPathsSet, twilightSparkleSdkPath)
	assert.Contains(t, ponyPathsSet, boomstickExtensionPath)
	assert.Contains(t, ponyPathsSet, justAPathPath)
	assert.Contains(t, ponyPathsSet, "apple")
	assert.Contains(t, ponyPathsSet, "none")
	// And that's ALL it contains
	assert.Equal(t, 6, len(ponyPathsSet), "Got %v", ponyPathsSet)
}

// Any issues reading the slconf data for inclusions resolution should be reported properly.
func TestResolveInclusionsErrorCases(t *testing.T) {
	// The system will always fail to read, but only one test really uses this
	localCtrl := gomock.NewController(t)
	localSystemMock := mock_util.NewMockSystemAPI(localCtrl)
	localSystemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

	testCases := []struct {
		name string
		// caller
		confData *slConfData
		// input
		confHome string
		// expected
		expectedError string
	}{
		{
			name:          "called on a nil object should error immediately",
			confData:      nil,
			confHome:      "",
			expectedError: "cannot resolve inclusions on nil configuration data -- likely earlier unhandled error",
		},
		{
			name: "slconf has 'include' map entry that isn't an array",
			confData: &slConfData{
				"include": "does the oil that is dripping, mean this is a cry?",
			},
			confHome:      "rabbit",
			expectedError: ".slconf at rabbit has include entry that isn't even an array (got does the oil that is dripping, mean this is a cry? of type string)",
		},
		{
			name: "slconf has 'include' map entry that is not an array of strings",
			confData: &slConfData{
				"include": []any{79, 847},
			},
			confHome:      "rabbit",
			expectedError: ".slconf at rabbit has include entry that isn't an actual string array (got [79 847]",
		},
		{
			name: "included file doesn't exist",
			confData: &slConfData{
				"include": []any{"bunnies.slconf"},
			},
			confHome:      "rabbit",
			expectedError: "error loading include file bunnies.slconf",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			emptyData, err := tc.confData.resolveInclusions(tc.confHome, localSystemMock)
			if assert.Error(t, err) {
				assert.Contains(t, err.Error(), tc.expectedError)
				assert.Nil(t, emptyData)
			}
		})
	}
}

func TestFindParamInTagSlice_HappyPath(t *testing.T) {
	tags := []string{"slconf:toolchain=llvm"}
	result := findParamInTagSlice(tags, metadata.SlConf, metadata.PackageTypeToolchain)
	if result != "llvm" {
		t.Errorf("expected 'llvm', got '%s'", result)
	}
}

func TestFindParamInTagSlice_MultipleParams(t *testing.T) {
	tags := []string{"slconf:toolchain=llvm;other=foo"}
	result := findParamInTagSlice(tags, metadata.SlConf, metadata.PackageTypeToolchain)
	if result != "llvm" {
		t.Errorf("expected 'llvm', got '%s'", result)
	}
}

func TestFindParamInTagSlice_ParamNotFound(t *testing.T) {
	tags := []string{"slconf:toolchain=llvm"}
	result := findParamInTagSlice(tags, metadata.SlConf, "notfound")
	if result != "" {
		t.Errorf("expected '', got '%s'", result)
	}
}

func TestFindParamInTagSlice_PrefixNotFound(t *testing.T) {
	tags := []string{"otherprefix:toolchain=llvm"}
	result := findParamInTagSlice(tags, metadata.SlConf, metadata.PackageTypeToolchain)
	if result != "" {
		t.Errorf("expected '', got '%s'", result)
	}
}

func TestFindParamInTagSlice_EmptyTags(t *testing.T) {
	tags := []string{}
	result := findParamInTagSlice(tags, metadata.SlConf, metadata.PackageTypeToolchain)
	if result != "" {
		t.Errorf("expected '', got '%s'", result)
	}
}

func TestFindParamInTagSlice_MalformedTag(t *testing.T) {
	tags := []string{"slconf:toolchain"}
	result := findParamInTagSlice(tags, metadata.SlConf, metadata.PackageTypeToolchain)
	if result != "" {
		t.Errorf("expected '', got '%s'", result)
	}
}

func TestGenerateSlConfForArchivePkgs_UsesInstalledPathsWithoutDownloadFile(t *testing.T) {
	dir := slttestlib.TempDir(t)
	pkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "commander",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeApack,
			},
			Path:         "C:/archive/commander",
			DownloadFile: "C:/downloads/commander.zip",
		},
		{
			Package: metadata.Package{
				Id:            "java21",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeTools,
			},
			Path:         "C:/archive/java21",
			DownloadFile: "C:/downloads/java21.zip",
		},
		{
			Package: metadata.Package{
				Id:            "sdk",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeSdk,
			},
			Path:         "C:/archive/sdk",
			DownloadFile: "C:/downloads/sdk.zip",
		},
		{
			Package: metadata.Package{
				Id:            "gcc",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeToolchain,
				Tags:          []string{"slconf:toolchain=gcc"},
			},
			Path:         "C:/archive/gcc",
			DownloadFile: "C:/downloads/gcc.zip",
		},
		{
			Package: metadata.Package{
				Id:            "virtual-group",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeTools,
			},
			Path: "",
		},
	}

	core := &Core{}
	err := core.generateSlConfForArchivePkgs(pkgs, dir)
	require.NoError(t, err)

	filename := filepath.Join(dir, metadata.ArchiveEngine+".slconf")
	data, err := os.ReadFile(filename)
	require.NoError(t, err)

	var slConf slConfData
	err = gotoml.Unmarshal(data, &slConf)
	require.NoError(t, err)

	coreSection, ok := slConf["core"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, []any{"C:/archive/commander", "C:/archive/java21"}, coreSection["tool-path"])

	slcSection, ok := slConf["slc"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, []any{"C:/archive/sdk"}, slcSection["sdk-package-path"])

	toolchainSection, ok := slConf["toolchain"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "C:/archive/gcc", toolchainSection["gcc"])
}
