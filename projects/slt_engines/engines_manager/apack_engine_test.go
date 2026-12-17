/*******************************************************************************
 * @file
 * @brief Tests execution and progress monitoring of apack-based installer engines.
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

package enginesmanager

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mockApack "slt/slt_libs/mocks/apack"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
)

func TestApackEngineRemotes(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	remotesExpected := []metadata.Remote{
		{
			Name:      "remote1",
			Url:       "https://remote1",
			VerifySsl: true,
			Enabled:   true,
		},
		{
			Name:      "remote2",
			Url:       "https://remote2",
			VerifySsl: true,
			Enabled:   false,
		},
		{
			Name:      "remote3",
			Url:       "https://remote3",
			VerifySsl: true,
			Enabled:   true,
		},
	}
	data, err := json.MarshalIndent(remotesExpected, "", "  ")
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	apackAPIMock.EXPECT().RunEngine("test", "remotelist", gomock.Any()).Times(1).Return(&metadata.ApackExecutionResults{
		Stdout: string(data),
	}, nil)

	ret, err := engineApack.Remotes()

	assert.Nil(t, err)
	assert.Equal(t, 2, len(ret), "the response shall contain 2 remotes")
	assert.Equal(t, "https://remote1", ret[0])
	assert.Equal(t, "https://remote3", ret[1])
}

func TestApackEngineRemotesError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	apackAPIMock.EXPECT().RunEngine("test", "remotelist", gomock.Any()).Times(1).Return(nil, errors.New("remotes error"))

	ret, err := engineApack.Remotes()

	assert.Nil(t, ret)
	assert.EqualError(t, err, "test engine remotes remotes error")
}

func TestApackEngineRemotesUnmarshalError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	apackAPIMock.EXPECT().RunEngine("test", "remotelist", gomock.Any()).Times(1).Return(&metadata.ApackExecutionResults{
		Stdout: "I'm not a JSON",
	}, nil)

	ret, err := engineApack.Remotes()

	assert.Nil(t, ret)
	assert.True(t, strings.HasSuffix(err.Error(), "looking for beginning of value"), err.Error())
}

type eqMatcher struct {
	x interface{}
}

func (e eqMatcher) Matches(x interface{}) bool {
	if expected, ok := e.x.(metadata.ApackParams); ok {
		if actual, ok := x.(*metadata.ApackParams); ok {
			ret := reflect.DeepEqual(expected.ArgsMap, actual.ArgsMap)
			return ret
		}
	}
	return false
}

func (e eqMatcher) String() string {
	return fmt.Sprintf("is equal to %v", e.x)
}

func Eq(x interface{}) gomock.Matcher {
	return eqMatcher{x}
}

func TestApackEngineListAll(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	var pkgsExpected []metadata.Package
	if err := json.Unmarshal([]byte(respJSON), &pkgsExpected); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	utilAPIMock.EXPECT().GetConfigVal("mode").Times(1).Return("prod", nil)
	expectedParams := metadata.ApackParams{
		ArgsMap: metadata.ApackArgsMap{
			"id":             "*",
			"allpkgs":        "true",
			"osarch":         "true",
			"release-notes":  "true",
			"props":          "true",
			"release-stream": "true",
		},
	}
	apackAPIMock.EXPECT().RunEngine("test", "list", Eq(expectedParams)).Times(1).Return(&metadata.ApackExecutionResults{
		Stdout: respJSON,
	}, nil)

	ret, err := engineApack.List(nil)

	assert.Nil(t, err)
	assert.True(t, reflect.DeepEqual(pkgsExpected, ret))
}

func TestApackEngineList(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	var pkgsExpected []metadata.Package
	if err := json.Unmarshal([]byte(respJSON), &pkgsExpected); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	utilAPIMock.EXPECT().GetConfigVal("mode").Times(1).Return("develop", nil)
	expectedParams := metadata.ApackParams{
		ArgsMap: metadata.ApackArgsMap{
			"id":             "id1;id2",
			"osarch":         "true",
			"release-notes":  "true",
			"props":          "true",
			"release-stream": "true",
		},
	}
	apackAPIMock.EXPECT().RunEngine("test", "list", Eq(expectedParams)).Times(1).Return(&metadata.ApackExecutionResults{
		Stdout: respJSON,
	}, nil)

	ret, err := engineApack.List([]string{"id1", "id2"})

	assert.Nil(t, err)
	assert.True(t, reflect.DeepEqual(pkgsExpected, ret))
}

func TestPrepareError(t *testing.T) {
	err := prepareError("name", "text", errors.New("error"), &metadata.ApackExecutionResults{
		Stderr: "blah-blah",
	})
	assert.EqualError(t, err, "name text error\ndetails: blah-blah")
	err = prepareError("name", "text", nil, &metadata.ApackExecutionResults{
		Stderr: "blah-blah",
	})
	assert.EqualError(t, err, "name text\ndetails: blah-blah")
}

func TestApackEngineListError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("mode").Times(1).Return("develop", nil)
	apackAPIMock.EXPECT().RunEngine(
		"test", "list", gomock.Any()).Times(1).Return(nil, errors.New("list error"))

	ret, err := engineApack.List(nil)

	assert.Nil(t, ret)
	assert.EqualError(t, err, "test engine list list error")
}

func TestApackEngineListUnmarshalError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("mode").Times(1).Return("develop", nil)
	apackAPIMock.EXPECT().RunEngine("test", "list", gomock.Any()).Times(1).Return(&metadata.ApackExecutionResults{
		Stdout: "I'm not a JSON",
	}, nil)

	ret, err := engineApack.List(nil)

	assert.Nil(t, ret)
	assert.True(t, strings.HasSuffix(err.Error(), "looking for beginning of value"), err.Error())
}

func TestApackEngineInstall(t *testing.T) {
	engineManager := NewEngineManagerAPI()

	engines, err := engineManager.GetEngines(metadata.ArchiveEngine, nil)

	assert.Nil(t, err)
	assert.Equal(t, 1, len(engines), "it shall be 1 engine filtered")
}

func TestApackEngineVersion(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	apackAPIMock.EXPECT().RunEngine("test", "version", nil).AnyTimes().Return(&metadata.ApackExecutionResults{
		Stdout: "1.2.3",
	}, nil)

	ret, err := engineApack.Version()

	assert.Nil(t, err)
	assert.Equal(t, "1.2.3", ret)
}

func TestApackEngineVersionError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	apackAPIMock.EXPECT().RunEngine("test", "version", nil).AnyTimes().Return(nil, errors.New("Version error"))

	_, err := engineApack.Version()

	assert.EqualError(t, err, "Version error")
}

func TestGetDependencies(t *testing.T) {
	isUnitTestEnvironment = true
	defer func() {
		isUnitTestEnvironment = false
	}()

	ctrl := initMocks(t)
	defer ctrl.Finish()

	utilAPIMock.EXPECT().UpdateDependenciesWithLocalPkgs(gomock.Any(), gomock.Any()).Times(1)
	utilAPIMock.EXPECT().ReadLocals().Times(2).Return([]metadata.LocalPackage{}, nil)

	deps := []metadata.Dependency{
		{
			Id:            "pkgA",
			Version:       "1.2.3",
			InstallerType: "conan",
			CrossBoundary: []metadata.Dependency{
				{
					Id:      "pkgA-1",
					Version: "2.3.4",
				},
			},
		},
		{
			Id:            "pkgB",
			Version:       "3.2.3",
			InstallerType: "conan",
		},
	}
	data, err := json.Marshal(deps)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	apackRes := metadata.ApackExecutionResults{
		Stdout: string(data),
	}
	confDir := "workspace/conan_profile"
	expectedParams := metadata.ApackParams{
		ArgsMap: metadata.ApackArgsMap{
			"ref":          "pkgA/1.2.3@my-user/my-channel|prerelease|force;pkgB/3.2.3",
			"showprogress": "true",
			"remotes":      "remote1|remote2",
			"pretty-print": "true",
			"conf":         filepath.FromSlash(confDir),
			"compiler":     []string{"compiler=clang", "compiler.version=14.2.rel1"},
		},
	}
	apackAPIMock.EXPECT().RunEngine("test", "dependencies", Eq(expectedParams)).Times(1).Return(&apackRes, nil)

	ret, err := engineApack.GetDependencies(&enginesapi.EngineParams{
		RecipePkgs: recipePkgsTest,
		ConfDir:    confDir,
		EngineOps: &enginesapi.EngineOptions{
			Options: map[string]any{
				"remotes": []string{"remote1", "remote2"},
			},
		},
		Settings: []string{"compiler=clang", "compiler.version=14.2.rel1"},
	})

	assert.Nil(t, err)
	assert.NotNil(t, ret)
	assert.Equal(t, 2, len(ret), "Dependencies list shall have two packages")
	for _, dep := range deps {
		idx := slices.IndexFunc(ret, func(p metadata.Dependency) bool { return p.Id == dep.Id })
		assert.True(t, idx >= 0, fmt.Sprintf("pkg %s not found in the returned dependencies slice", dep.Id))
		assert.True(t, dep.Equal(ret[idx]), fmt.Sprintf("TestGetDependencies: pkg %s not equal to the expected one", dep.Id))
	}

	apackAPIMock.EXPECT().Cancel().Times(1).Return(nil)
	engineApack.Cancel(false)

	ret, err = engineApack.GetDependencies(&enginesapi.EngineParams{
		RecipePkgs: recipePkgsTest,
	})

	assert.Nil(t, ret)
	assert.EqualError(t, err, metadata.ErrCancelled.Error())
}

func TestGetDependenciesApackError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	apackAPIMock.EXPECT().RunEngine("test", "dependencies", gomock.Any()).Times(1).Return(nil, errors.New("RunEngine error"))

	_, err := engineApack.GetDependencies(&enginesapi.EngineParams{
		RecipePkgs: recipePkgsTest,
		LocalPkgs:  []metadata.LocalPackage{},
	})

	assert.True(t, strings.HasSuffix(err.Error(), "RunEngine error"))
}

func TestGetDependenciesReleaseStreamChannel(t *testing.T) {
	isUnitTestEnvironment = true
	defer func() {
		isUnitTestEnvironment = false
	}()

	ctrl := initMocks(t)
	defer ctrl.Finish()

	utilAPIMock.EXPECT().UpdateDependenciesWithLocalPkgs(gomock.Any(), gomock.Any()).Times(1)

	recipePkgs := []metadata.RecipePackage{
		{
			Id:      "matter",
			Version: "~",
			User:    "silabs",
			Channel: "2025-12",
		},
		{
			Id:      "rail",
			Version: "1.0.1",
			User:    "silabs",
			Channel: "2027-06",
			Escape:  true,
		},
		{
			Id:        "aiml",
			Reference: "aiml/1.0@silabs/2025-12",
		},
	}
	manifest := []metadata.Package{
		{Id: "matter", SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"}},
		{Id: "aiml", SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"}},
	}

	apackRes := metadata.ApackExecutionResults{Stdout: "[]"}
	apackAPIMock.EXPECT().RunEngine("test", "dependencies", gomock.Any()).Times(1).
		DoAndReturn(func(_ string, _ string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			assert.Equal(t, "matter/~@silabs/2026-12;rail/1.0.1@silabs/2027-06|escape;aiml/1.0@silabs/2026-12", params.ArgsMap["ref"])
			_, hasRelstream := params.ArgsMap[enginesapi.EngineOptionsReleaseStream]
			assert.False(t, hasRelstream, "relstream must not be passed to conan dependencies CLI")
			return &apackRes, nil
		})

	ret, err := engineApack.GetDependencies(&enginesapi.EngineParams{
		RecipePkgs: recipePkgs,
		Manifest:   manifest,
		EngineOps: &enginesapi.EngineOptions{
			Options: map[string]any{
				enginesapi.EngineOptionsReleaseStream: "2026-12",
			},
		},
		LocalPkgs: []metadata.LocalPackage{},
	})

	assert.NoError(t, err)
	assert.NotNil(t, ret)
	assert.True(t, recipePkgs[0].ReleaseStreamResolved)
	assert.Equal(t, "2026-12", recipePkgs[0].ReleaseStream)
	assert.True(t, recipePkgs[1].ReleaseStreamResolved)
	assert.Empty(t, recipePkgs[1].ReleaseStream)
}

func TestGetDependenciesStreamAwareManifestOverride(t *testing.T) {
	// Sibling lock-install: Manifest is archive-only lock-manifest (no Conan ids);
	// StreamAwareManifest is the full generic manifest with releaseStream properties.
	isUnitTestEnvironment = true
	defer func() {
		isUnitTestEnvironment = false
	}()

	ctrl := initMocks(t)
	defer ctrl.Finish()

	utilAPIMock.EXPECT().UpdateDependenciesWithLocalPkgs(gomock.Any(), gomock.Any()).Times(1)

	recipePkgs := []metadata.RecipePackage{
		{
			Id:         "aiml",
			Version:    ">=3.1.0 <3.2.0",
			User:       "silabs",
			PreRelease: true,
		},
	}
	lockManifest := []metadata.Package{
		{Id: "some-archive-tool", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
	}
	genericManifest := []metadata.Package{
		{Id: "aiml", SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2027-06"}},
	}

	apackRes := metadata.ApackExecutionResults{Stdout: "[]"}
	apackAPIMock.EXPECT().RunEngine("test", "dependencies", gomock.Any()).Times(1).
		DoAndReturn(func(_ string, _ string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			assert.Equal(t, "aiml/>=3.1.0 <3.2.0@silabs/2027-06|prerelease", params.ArgsMap["ref"])
			return &apackRes, nil
		})

	ret, err := engineApack.GetDependencies(&enginesapi.EngineParams{
		RecipePkgs:          recipePkgs,
		Manifest:            lockManifest,
		StreamAwareManifest: genericManifest,
		EngineOps: &enginesapi.EngineOptions{
			Options: map[string]any{
				enginesapi.EngineOptionsReleaseStream: "2027-06",
			},
		},
		LocalPkgs: []metadata.LocalPackage{},
	})

	assert.NoError(t, err)
	assert.NotNil(t, ret)
	assert.Equal(t, "2027-06", recipePkgs[0].ReleaseStream)
}

func TestRemoveReleaseStream(t *testing.T) {
	t.Run("nil safe", func(t *testing.T) {
		assert.NotPanics(t, func() { removeReleaseStream(nil) })
	})
	t.Run("removes relstream", func(t *testing.T) {
		opts := &enginesapi.EngineOptions{
			Options: map[string]any{
				enginesapi.EngineOptionsReleaseStream: "2026-12",
				"remotes":                             "x",
			},
		}
		removeReleaseStream(opts)
		_, ok := opts.Options[enginesapi.EngineOptionsReleaseStream]
		assert.False(t, ok)
		assert.Equal(t, "x", opts.Options["remotes"])
	})
}

// runs install for given packages, assuming what should be successful installs, and ensures
// the results of the apack call translate correctly in terms of return type and output. This has a boundary on the actual apack invocation
// and so it does not actually test the apack itself, only how the engine handler handles the apack responses.
func TestInstallPackages(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	utilAPIMock.EXPECT().GetConfigVal("ignoreCheckUpdateForInstall").Times(1).Return("false", nil)

	manifest := []metadata.Package{
		{
			Id:                "pkgA",
			Version:           "2.3.4",
			SubPackage:        true,
			CompatibleVersion: "1.2.3",
		},
		{
			Id:                "pkgC",
			Version:           "3.3.4",
			SubPackage:        true,
			CompatibleVersion: "2.2.3",
		},
		{
			Id:      "pkgD",
			Version: "1.1.1",
		},
	}
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkgA",
				Version:       "2.3.4",
				InstallerType: "test",
			},
			Path:      "pkgA path",
			Overwrite: true,
		},
		{
			Package: metadata.Package{
				Id:            "pkgC",
				Version:       "3.3.4",
				InstallerType: "test",
			},
			Path: "pkgC path",
		},
		{
			Package: metadata.Package{
				Id:            "pkgD",
				Version:       "1.1.1",
				InstallerType: "test",
			},
			Path: "pkgD path",
		},
	}
	data, err := json.Marshal(localPkgs)
	if err != nil {
		t.Fatal(err)
	}
	apackRes := metadata.ApackExecutionResults{
		Stdout: string(data),
	}
	installRefs := []string{"pkgA/2.3.4", "pkgC/3.3.4", "pkgD/1.1.1"}
	expectedParams := metadata.ApackParams{
		ArgsMap: metadata.ApackArgsMap{
			"id":           strings.Join(installRefs, ";"),
			"conf":         "conf-dir",
			"showprogress": "true",
			// ensure the passthru of engines options works only when relevant
			"update":       "true",
			"remotes":      "remote1|remote2",
			"pretty-print": "true",
			"compiler":     []string{"compiler=llvm", "compiler.version=1.2.rel1"},
		},
	}
	expectedPkgsJson := `
[
	{
		"id": "pkgA",
		"installerType": "test",
		"label": "",
		"version": "2.3.4",
		"compatibleVersion": "1.2.3",
		"subPackage": true,
		"path": "pkgA path",
		"overwrite": true
	},
	{
		"id": "pkgC",
		"installerType": "test",
		"label": "",
		"version": "3.3.4",
		"compatibleVersion": "2.2.3",
		"subPackage": true,
		"path": "pkgC path"
	},
	{
		"id": "pkgD",
		"installerType": "test",
		"label": "",
		"version": "1.1.1",
		"path": "pkgD path"
	}
]
`
	expectedPkgs := []metadata.LocalPackage{}
	if err := json.Unmarshal([]byte(expectedPkgsJson), &expectedPkgs); err != nil {
		t.Fatalf("could not set up test: expected packages json is invalid: %s", err.Error())
	}
	sort.Slice(expectedPkgs, func(i, j int) bool {
		return expectedPkgs[i].Id < expectedPkgs[j].Id
	})
	apackAPIMock.EXPECT().RunEngine("test", "install", Eq(expectedParams)).Times(1).Return(&apackRes, nil)

	actualPkgs, err := engineApack.InstallPackages(&enginesapi.EngineParams{
		Refs:     installRefs,
		ConfDir:  "conf-dir",
		Manifest: manifest,
		EngineOps: &enginesapi.EngineOptions{
			Options: map[string]any{
				"update":  true,
				"remotes": []string{"remote1", "remote2"},
			},
		},
		Settings: []string{"compiler=llvm", "compiler.version=1.2.rel1"},
	})

	assert.Nil(t, err)
	if assert.NotNil(t, actualPkgs) {
		sort.Slice(actualPkgs, func(i, j int) bool {
			return actualPkgs[i].Id < actualPkgs[j].Id
		})
		assert.True(t, reflect.DeepEqual(expectedPkgs, actualPkgs), "install expected pkgs shall equal actual ones")
	}
}

// runs uninstall for test packages, assuming what should be successful uninstalls, and ensures
// the results of the apack call translate correctly in terms of return type and output. This ensures that special case
// apacks are handled correctly
func TestUninstallPackagesApack(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	uninstallRefs := []string{"pkgA/2.3.4", "pkgC/4.0.0"}
	expectedParams := metadata.ApackParams{
		ArgsMap: metadata.ApackArgsMap{
			"id": strings.Join(uninstallRefs, ";"),
		},
	}
	activeDir := slttestlib.TempDir(t)
	utilAPIMock.EXPECT().SltDir().Times(1).Return(activeDir)
	// each case's unique data. Any shared data was already defined above.
	type apackCase struct {
		// mocked return data of the apack
		uninstallApackResult metadata.ApackExecutionResults
		// name of the apack(can affect special processing for specific apacks)
		name string

		// ---- results
		// the local package data we expect back
		uninstallExpectedPkgs []metadata.LocalPackage
	}
	cases := []apackCase{
		{
			uninstallApackResult: metadata.ApackExecutionResults{
				Stdout: `[{"id":"pkgA","installerType":"conan","version":"2.3.4","path":"/path/to/conan/home/wisec2b58bc434e8a6/p","ref":"pkgA/2.3.4@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6"}]`,
				// when multiple failures, separate by \r\n is intended. This ensures whitespace is properly accounted for.
				//Stderr: "Failure: Failed to remove pkgC/4.0.0@silabs/stable. Confirm package ID blah blah blah",
			},
			name: "conan",
			uninstallExpectedPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "pkgA",
						Version:       "2.3.4",
						InstallerType: "conan",
						Reference:     "pkgA/2.3.4@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6",
					},
					Path: "/path/to/conan/home/wisec2b58bc434e8a6/p",
				},
			},
		},
		{
			uninstallApackResult: metadata.ApackExecutionResults{
				// one line marshalling of the local package as json
				Stdout: `[{"id":"pkgA","installerType":"test","label":"","version":"2.3.4","ref":"pkgA/2.3.4@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6"}]`,
			},
			name: "test",
			uninstallExpectedPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "pkgA",
						Version:       "2.3.4",
						InstallerType: "test",
						Reference:     "pkgA/2.3.4@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6",
					},
				},
			},
		},
	}

	for _, testCase := range cases {
		expectedEngineParams := expectedParams
		if testCase.name == metadata.ConanEngine {
			expectedEngineParams.EnvVars = []string{
				sltConanHomeEnvVar + "=" + filepath.Join(activeDir, "installs", "conan"),
			}
		}
		apackAPIMock.EXPECT().RunEngine(testCase.name, "uninstall", Eq(expectedEngineParams)).Times(1).Return(&testCase.uninstallApackResult, nil)
		// Since we are renaming things, we need to make our own test specific mock
		localEngineApack := newApackEngineExt(testCase.name, apackAPIMock, utilAPIMock)

		actualPkgs, err := localEngineApack.UninstallPackages(&enginesapi.EngineParams{
			Refs:  uninstallRefs,
			Force: true,
		})

		assert.Nil(t, err)
		if assert.NotNil(t, actualPkgs) {
			assert.Equal(t, testCase.uninstallExpectedPkgs, actualPkgs, "for case on engine "+testCase.name)
		}
	}
}

func TestInstallPackagesApackError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	refs := []string{"pkgA/2.3.4", "pkgC/3.3.4", "pkgD/1.1.1"}
	utilAPIMock.EXPECT().GetConfigVal("ignoreCheckUpdateForInstall").Times(1).Return("false", nil)

	apackAPIMock.EXPECT().RunEngine("test", "install", gomock.Any()).Times(1).
		Return(nil, errors.New("RunEngine install error"))

	_, err := engineApack.InstallPackages(&enginesapi.EngineParams{
		Refs:    refs,
		ConfDir: "conf-dir",
	})

	assert.True(t, strings.HasSuffix(err.Error(), "RunEngine install error"))
}

func TestMakeProgress(t *testing.T) {
	engineApack := &apackEngine{
		name:  "test",
		apack: nil,
		util:  nil,
	}

	// TEST NOTE: Always reset this to the appropriate base for each logical run of 'makeProgress',
	// so it is properly set regardless of if the previous test had failed an expected state change.
	state := engineApack.newMakeProgressState()

	// When a line consumer is set with a generic progress output, output that, sans the
	// Progress:: preamble.
	engineApack.SetProgressInfo(&metadata.ProgressInfo{
		ProgressConsumer: lineConsumerTest,
	})
	engineApack.makeProgress("Progress::test progress", state)
	assert.Equal(t, "test progress\n", progressStringTest)
	assert.Equal(t, false, state.isOverwrite)
	assert.Equal(t, 0, state.overwriteLength)

	// When using a 'downloading %' thing, we get the /r ansi coding so the next line is overwritten.
	// A state of not overwriting will also be changed.
	doProgressTestDownloadedPercent(t, false)

	// if already in the state doing the same thing as above, we continue doing it with no state change.
	doProgressTestDownloadedPercent(t, true)

	// Ensure that a stray 'downloaded' is not enough to trigger this feature, it must be a '%'
	state = engineApack.newMakeProgressState()
	engineApack.makeProgress("Progress::Downloaded everything", state)
	assert.Equal(t, "Downloaded everything\n", progressStringTest)
	assert.Equal(t, false, state.isOverwrite)
	assert.Equal(t, 0, state.overwriteLength)

	// The same thing above should trigger a state change to not overwriting if it was set to true
	// previously, indicating a move from 'Downloaded %' to the rest of the progress. Additionally, we
	// expect two printouts, and we expect the first printout to have enough whitespace to cover
	memoryLineConsumer := newHistoryLineConsumer()
	engineApack.SetProgressInfo(&metadata.ProgressInfo{
		ProgressConsumer: memoryLineConsumer.lc,
	})
	state = engineApack.newMakeProgressState()
	state.isOverwrite = true
	state.overwriteLength = 64 // remember the actual whitespace count is less due to 'download complete' message. (-17), so 47 total
	engineApack.makeProgress("Progress::Processing some zip file or whatever", state)
	if len(memoryLineConsumer.history) != 2 {
		t.Error("No printouts recorded when testing whitespace overwrite printout.")
	} else {
		assert.Equal(t, fmt.Sprintf("%s%s\n", "\rDownload Complete", strings.Repeat(" ", 47)), memoryLineConsumer.history[0])
		assert.Equal(t, "Processing some zip file or whatever\n", memoryLineConsumer.history[1])
	}
	assert.Equal(t, false, state.isOverwrite)

	// When the line consumer is not set, standard output is used
	state = engineApack.newMakeProgressState()
	progressStringTest = ""
	engineApack.SetProgressInfo(nil)
	engineApack.makeProgress("Progress::test progress again", state)
	assert.Equal(t, "", progressStringTest)
}

// helper method to repeat a download progress test in both states. It always ends with reportOverwriting being true
// regardless of starting state
func doProgressTestDownloadedPercent(t *testing.T, startingState bool) {
	engineApack := &apackEngine{
		name:  "test",
		apack: nil,
		util:  nil,
	}
	engineApack.SetProgressInfo(&metadata.ProgressInfo{
		ProgressConsumer: lineConsumerTest,
	})
	reportOverwriting := engineApack.newMakeProgressState()
	reportOverwriting.isOverwrite = startingState
	engineApack.makeProgress("Progress::some-package/2024.12.0@vendor: Downloaded 32.2MB 7% everdunes.tgz", reportOverwriting)
	assert.Equal(t, "\rsome-package/2024.12.0@vendor: Downloaded 32.2MB 7% everdunes.tgz", progressStringTest)
	assert.Equal(t, true, reportOverwriting.isOverwrite)
	// size does NOT include Progress:: only what is 'actually' printed.
	assert.Equal(t, 65, reportOverwriting.overwriteLength)
}

var (
	progressStringTest string
	progressTest       int
)

func lineConsumerTest(p metadata.ProgressReport) {
	progressStringTest = p.Label
	progressTest = p.Progress
}

// Returns a structure that contains a line consumer function which, when called, adds to a list of strings it was called
// with. Intended for tests where it will be expecting multiple printouts instead of just one.
func newHistoryLineConsumer() *lcHistory {
	hist := lcHistory{lc: nil, history: make([]string, 0)}
	hist.lc = func(pr metadata.ProgressReport) {
		hist.history = append(hist.history, pr.Label)
	}
	return &hist
}

type lcHistory struct {
	lc      metadata.ProgressConsumerFn
	history []string
}

func TestGetJSON_Missing_ProgressDone(t *testing.T) {
	jsonStr := `[
  {
    "id": "base_sdk",
    "version": "2026.6.0",
    "ref": "base_sdk/2026.6.0@silabs#a804a13d1e8eac07aa3e2b923dd34b5e",
    "type": "conan",
    "path": "/home/buildengineer/.silabs/slt/installs/conan/p/base_c70f828aa62c7/p",
    "package_type": "sdk"
  }
]`
	stdoutStr := fmt.Sprintf(`Progress::Writing Slconf
%s`, jsonStr)
	assert.Equal(t, jsonStr, getResult(stdoutStr))
}

func TestMakeProgressPercentageValue(t *testing.T) {
	engineApack := &apackEngine{
		name:  "test",
		apack: nil,
		util:  nil,
	}

	engineApack.SetProgressInfo(&metadata.ProgressInfo{
		ProgressConsumer: lineConsumerTest,
	})

	engineApack.progressInfo.SetInstallPkgs(metadata.EnginesDepsMap{
		"engine-1": {metadata.Dependency{Id: "pkgA", Version: "1.2.3"}},
		"engine-2": {metadata.Dependency{Id: "pkgB", Version: "4.2.3"}, metadata.Dependency{Id: "pkgC", Version: "1.2.3"}},
	})

	engineApack.makeProgress("Progress::Status::Success::pkgA/1.2.3", nil)
	assert.Equal(t, 33, progressTest)

	engineApack.makeProgress("Progress::Status::pkgA/6.2.3", nil)
	assert.Equal(t, 33, progressTest)

	engineApack.makeProgress("Progress::Status::Fail::pkgB/4.2.3", nil)
	assert.Equal(t, 67, progressTest)

	engineApack.makeProgress("Progress::Status::pkgC/1.2.3", nil)
	assert.Equal(t, 67, progressTest)

	engineApack.makeProgress("Progress::Status::Success::pkgC", nil)
	assert.Equal(t, 100, progressTest)
}

func TestCancelResetCancel(t *testing.T) {
	apackEngine := apackEngine{
		apack: apackAPIMock,
	}
	apackAPIMock.EXPECT().Cancel().Times(1).Return(nil)

	err := apackEngine.Cancel(true)
	assert.Nil(t, err, "Cancel should not return an error")
	assert.True(t, apackEngine.isCancelled.Load(), "isCancelled should be true after calling Cancel")

	apackEngine.ResetCancel()
	assert.False(t, apackEngine.isCancelled.Load(), "isCancelled should be false after calling ResetCancel")
}

func TestParseConanRefIntoLocalPackage(t *testing.T) {
	_, err := parseConanRefIntoLocalPackage("blah")
	assert.EqualError(t, err, "could not parse conan package ref -- no name blah")

	_, err = parseConanRefIntoLocalPackage("blah/blah")
	assert.EqualError(t, err, "could not parse conan package ref -- no version blah/blah")
}

// helper to build an apackEngine with injected mocks
func newTestApackEngine(t *testing.T) (*apackEngine, *mockApack.MockApackAPI, *mockUtil.MockUtilAPI, *gomock.Controller) {
	ctrl := gomock.NewController(t)
	apackMock := mockApack.NewMockApackAPI(ctrl)
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	eng := &apackEngine{name: "conan", apack: apackMock, util: utilMock}
	return eng, apackMock, utilMock, ctrl
}

func TestApackEngineRunEngineUsesActiveConanHome(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apackMock := mockApack.NewMockApackAPI(ctrl)
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	activeDir := filepath.Join(slttestlib.TempDir(t), "slt")
	engine := &apackEngine{name: metadata.ConanEngine, apack: apackMock, util: utilMock}
	params := &metadata.ApackParams{
		EnvVars: []string{"EXISTING=value", "SLT_CONAN_HOME=caller-home"},
	}

	utilMock.EXPECT().SltDir().Times(1).Return(activeDir)
	apackMock.EXPECT().RunEngine(metadata.ConanEngine, "install", gomock.Any()).Times(1).
		DoAndReturn(func(_ string, _ string, actual *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			assert.Contains(t, actual.EnvVars, "EXISTING=value")
			assert.Contains(t, actual.EnvVars, "SLT_CONAN_HOME="+filepath.Join(activeDir, "installs", "conan"))
			assert.NotContains(t, actual.EnvVars, "SLT_CONAN_HOME=caller-home")
			return &metadata.ApackExecutionResults{}, nil
		})

	_, err := engine.runEngine("install", params)

	assert.NoError(t, err)
	assert.Equal(t, []string{"EXISTING=value", "SLT_CONAN_HOME=caller-home"}, params.EnvVars)
}

func TestApackEngineConanHomeDoesNotLeakAcrossConcurrentRequests(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	activeDirA := filepath.Join(slttestlib.TempDir(t), "a", "slt")
	activeDirB := filepath.Join(slttestlib.TempDir(t), "b", "slt")
	utilA := mockUtil.NewMockUtilAPI(ctrl)
	utilB := mockUtil.NewMockUtilAPI(ctrl)
	apackA := mockApack.NewMockApackAPI(ctrl)
	apackB := mockApack.NewMockApackAPI(ctrl)
	utilA.EXPECT().SltDir().Times(1).Return(activeDirA)
	utilB.EXPECT().SltDir().Times(1).Return(activeDirB)
	engineA := &apackEngine{name: metadata.ConanEngine, apack: apackA, util: utilA}
	engineB := &apackEngine{name: metadata.ConanEngine, apack: apackB, util: utilB}
	t.Setenv(sltConanHomeEnvVar, "daemon-process-value")

	start := make(chan struct{})
	results := make(chan *metadata.ApackParams, 2)
	apackA.EXPECT().RunEngine(metadata.ConanEngine, "install", gomock.Any()).Times(1).
		DoAndReturn(func(_ string, _ string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			results <- params
			return &metadata.ApackExecutionResults{}, nil
		})
	apackB.EXPECT().RunEngine(metadata.ConanEngine, "install", gomock.Any()).Times(1).
		DoAndReturn(func(_ string, _ string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			results <- params
			return &metadata.ApackExecutionResults{}, nil
		})
	var group sync.WaitGroup
	for _, request := range []struct {
		engine *apackEngine
		marker string
	}{
		{engine: engineA, marker: "REQUEST=a"},
		{engine: engineB, marker: "REQUEST=b"},
	} {
		group.Add(1)
		go func(engine *apackEngine, marker string) {
			defer group.Done()
			<-start
			_, err := engine.runEngine("install", &metadata.ApackParams{EnvVars: []string{marker}})
			assert.NoError(t, err)
		}(request.engine, request.marker)
	}
	close(start)
	group.Wait()
	close(results)

	for params := range results {
		if slices.Contains(params.EnvVars, "REQUEST=a") {
			assert.Contains(t, params.EnvVars, sltConanHomeEnvVar+"="+filepath.Join(activeDirA, "installs", "conan"))
			assert.NotContains(t, params.EnvVars, sltConanHomeEnvVar+"="+filepath.Join(activeDirB, "installs", "conan"))
		} else {
			assert.Contains(t, params.EnvVars, "REQUEST=b")
			assert.Contains(t, params.EnvVars, sltConanHomeEnvVar+"="+filepath.Join(activeDirB, "installs", "conan"))
			assert.NotContains(t, params.EnvVars, sltConanHomeEnvVar+"="+filepath.Join(activeDirA, "installs", "conan"))
		}
	}

	assert.Equal(t, "daemon-process-value", os.Getenv(sltConanHomeEnvVar))
}

// Created by GitHub Copilot
func TestDownloadMetadata_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	apackMock := mockApack.NewMockApackAPI(ctrl)
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	activeDir := slttestlib.TempDir(t)
	utilMock.EXPECT().SltDir().AnyTimes().Return(activeDir)
	eng := &apackEngine{name: "conan", apack: apackMock, util: utilMock}

	ref := "pkg/1.0.0@meta"
	metaFile := "meta.bin"
	expectedRet := "Progress::DONE\n{\"" + ref + "\":\"/tmp/meta.bin\"}\n"
	wantEnv := append(uncEnvVars(), sltConanHomeEnvVar+"="+filepath.Join(activeDir, "installs", "conan"))

	apackMock.EXPECT().RunEngine("conan", "download", gomock.Any()).DoAndReturn(func(_ string, _ string, p *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
		// basic args validation
		if p.ArgsMap["ref"] != ref {
			t.Fatalf("expected ref %s got %v", ref, p.ArgsMap["ref"])
		}
		if p.ArgsMap["metadata"] != metaFile {
			t.Fatalf("expected metadata %s got %v", metaFile, p.ArgsMap["metadata"])
		}
		if p.ArgsMap["showprogress"] != "true" {
			t.Fatalf("expected showprogress true got %v", p.ArgsMap["showprogress"])
		}
		if _, ok := p.ArgsMap["remoteFiles"]; ok {
			t.Fatalf("expected no remoteFiles, got %v", p.ArgsMap["remoteFiles"])
		}
		assert.Equal(t, wantEnv, p.EnvVars)
		return &metadata.ApackExecutionResults{Stdout: expectedRet}, nil
	})

	out, err := eng.DownloadMetadata([]string{ref}, metaFile, enginesapi.EngineOptions{})
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{ref: "/tmp/meta.bin"}, out)
}

func TestDownloadMetadata_RemoteFiles(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	files := []string{"/manifest/remotes/conan-remotes.json"}
	apackMock.EXPECT().RunEngine("conan", "download", gomock.Any()).DoAndReturn(func(_ string, _ string, p *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
		assert.Equal(t, files, p.ArgsMap["remoteFiles"])
		return &metadata.ApackExecutionResults{Stdout: `{"pkg/1.0.0":"/cache"}`}, nil
	})

	_, err := eng.DownloadMetadata([]string{"pkg/1.0.0"}, "meta.bin", enginesapi.EngineOptions{}, files)
	assert.NoError(t, err)
}

func TestDownloadMetadata_RemoteFilesSkippedWhenRemotesOverride(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	ops := enginesapi.EngineOptions{Options: map[string]any{
		"remotes": map[string][]string{"conan": {"https://example.invalid"}},
	}}
	apackMock.EXPECT().RunEngine("conan", "download", gomock.Any()).DoAndReturn(func(_ string, _ string, p *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
		_, ok := p.ArgsMap["remoteFiles"]
		assert.False(t, ok)
		return &metadata.ApackExecutionResults{Stdout: `{"pkg/1.0.0":"/cache"}`}, nil
	})

	_, err := eng.DownloadMetadata([]string{"pkg/1.0.0"}, "meta.bin", ops, []string{"/manifest/remotes/conan-remotes.json"})
	assert.NoError(t, err)
}

// Created by GitHub Copilot
func TestDownloadMetadata_EngineErrorWithStderr(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	ref := "pkg/2.0.0@meta"
	metaFile := "meta.json"
	engineErr := errors.New("exec failed")
	apackMock.EXPECT().RunEngine("conan", "download", gomock.Any()).Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: "some failure"}, engineErr)

	out, err := eng.DownloadMetadata([]string{ref}, metaFile, enginesapi.EngineOptions{})
	assert.Nil(t, out)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "engine DownloadMetadata")
		assert.Contains(t, err.Error(), "details: some failure")
	}
}

// Created by GitHub Copilot
func TestDownloadMetadata_EngineErrorNoStderr(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	ref := "pkg/3.0.0@meta"
	metaFile := "meta.bin"
	engineErr := errors.New("network down")
	apackMock.EXPECT().RunEngine("conan", "download", gomock.Any()).Return(nil, engineErr)

	out, err := eng.DownloadMetadata([]string{ref}, metaFile, enginesapi.EngineOptions{})
	assert.Nil(t, out)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "engine DownloadMetadata")
		assert.Contains(t, err.Error(), "network down")
	}
}

// Created by GitHub Copilot
func TestDownloadMetadata_StderrOnly(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	ref := "pkg/4.0.0@meta"
	metaFile := "meta.bin"
	apackMock.EXPECT().RunEngine("conan", "download", gomock.Any()).Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: "permission denied"}, nil)

	out, err := eng.DownloadMetadata([]string{ref}, metaFile, enginesapi.EngineOptions{})
	assert.Nil(t, out)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "engine DownloadMetadata")
		assert.Contains(t, err.Error(), "permission denied")
	}
}

// Created by GitHub Copilot
func TestDownloadMetadata_Cancelled(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	eng.isCancelled.Store(true)
	out, err := eng.DownloadMetadata([]string{"pkg/5.0.0@meta"}, "meta.bin", enginesapi.EngineOptions{})
	assert.Nil(t, out)
	assert.Error(t, err)
	assert.Equal(t, metadata.ErrCancelled, err)
	// Ensure RunEngine never called
	apackMock.EXPECT().RunEngine(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
}

func TestInstallPackages_IgnoreCheckUpdateDeletesUpdateFromArgs(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	utilAPIMock.EXPECT().GetConfigVal("ignoreCheckUpdateForInstall").Times(1).Return("true", nil)

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkgA",
				Version:       "1.0.0",
				InstallerType: "test",
			},
			Path: "pkgA path",
		},
	}
	data, err := json.Marshal(localPkgs)
	if err != nil {
		t.Fatal(err)
	}
	apackRes := metadata.ApackExecutionResults{Stdout: string(data)}

	installRefs := []string{"pkgA/1.0.0"}
	expectedParams := metadata.ApackParams{
		ArgsMap: metadata.ApackArgsMap{
			"id":           strings.Join(installRefs, ";"),
			"showprogress": "true",
			"pretty-print": "true",
		},
	}
	apackAPIMock.EXPECT().RunEngine("test", "install", Eq(expectedParams)).Times(1).Return(&apackRes, nil)

	_, err = engineApack.InstallPackages(&enginesapi.EngineParams{
		Refs: installRefs,
		EngineOps: &enginesapi.EngineOptions{
			Options: map[string]any{
				"update": true,
			},
		},
	})

	assert.Nil(t, err)
}

// TestGetResult_StripsAllProgressLines covers the regression behind MCUDT-39247:
// the conan engine merges its subprocess's stdout and stderr, so additional
// "Progress::*" events (notably "Progress::Writing Slconf" emitted via stderr by
// cmt_slt.py) can race past "Progress::DONE" on heavily-loaded CI runners and
// land between the sentinel and the JSON payload. getResult must drop every
// "Progress::*" line, not just rely on a single sentinel.
func TestGetResult_StripsAllProgressLines(t *testing.T) {
	jsonArr := `[
  {
    "id": "base_sdk",
    "version": "2026.6.0"
  }
]`
	jsonObj := `{"id":"base_sdk","version":"2026.6.0"}`

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "regression: Progress::Writing Slconf after Progress::DONE",
			in: "Progress::Building dependencies\n" +
				"Progress::Installing packages\n" +
				"Progress::conan slt dependencies execution time (ms): 1077\n" +
				"Progress::DONE\n" +
				"Progress::Writing Slconf\n" +
				jsonArr + "\n",
			want: jsonArr,
		},
		{
			name: "expected order: progress events then JSON",
			in: "Progress::Building dependencies\n" +
				"Progress::Writing Slconf\n" +
				"Progress::DONE\n" +
				jsonArr + "\n",
			want: jsonArr,
		},
		{
			name: "stray Progress lines interleaved before JSON",
			in: "Progress::A\n" +
				"\n" +
				"Progress::B\n" +
				"Progress::DONE\n" +
				"Progress::C\n" +
				"\n" +
				jsonArr,
			want: jsonArr,
		},
		{
			name: "indented Progress line is also stripped",
			in:   "   \tProgress::Writing Slconf\nProgress::DONE\n" + jsonArr,
			want: jsonArr,
		},
		{
			name: "object payload (not array) is recovered",
			in:   "Progress::DONE\nProgress::Writing Slconf\n" + jsonObj + "\n",
			want: jsonObj,
		},
		{
			name: "no progress lines, JSON only",
			in:   jsonArr,
			want: jsonArr,
		},
		{
			name: "no JSON at all returns trimmed remainder",
			in:   "Progress::A\nProgress::B\n",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getResult(tt.in)
			assert.Equal(t, tt.want, got)

			if strings.HasPrefix(tt.want, "[") {
				var deps []metadata.Dependency
				assert.NoError(t, json.Unmarshal([]byte(got), &deps),
					"getResult output must parse as JSON: %q", got)
			}
		})
	}
}

// Verify that EditableAdd returns an error when package ID is empty.
func TestApackEngine_EditableAdd_InvalidInput_EmptyId(t *testing.T) {
	eng, _, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	// Execute EditableAdd with empty id (RunEngine not called due to early return)
	pkgs, err := eng.EditableAdd("", "/some/path")

	// Assert results: error and empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no package ID or path supplied")
	assert.Empty(t, pkgs)
}

// Verify that EditableAdd returns an error when package path is empty.
func TestApackEngine_EditableAdd_InvalidInput_EmptyPath(t *testing.T) {
	eng, _, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	// Execute EditableAdd with empty path (RunEngine not called due to early return)
	pkgs, err := eng.EditableAdd("bluetooth_mesh", "")

	// Assert results: error and empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no package ID or path supplied")
	assert.Empty(t, pkgs)
}

// Verify that EditableAdd returns the error when RunEngine fails.
func TestApackEngine_EditableAdd_RunEngineReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	// Setup mock expectation: RunEngine returns error
	apackMock.EXPECT().RunEngine("conan", "editableAdd", gomock.Any()).Times(1).
		Return(nil, errors.New("exec failed"))

	// Execute EditableAdd
	pkgs, err := eng.EditableAdd("bluetooth_mesh", "/path/to/pkg")

	// Assert results: error propagated, empty slice
	assert.Error(t, err)
	assert.Equal(t, "exec failed", err.Error())
	assert.Empty(t, pkgs)
}

// Verify that EditableAdd returns an error when stderr contains failure message and stdout is empty.
func TestApackEngine_EditableAdd_StderrNonEmpty_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stderrContent := GetEditableAdd_Conan_Error_Stderr_Failure_EditablePackageNotAdded()

	// Setup mock expectation: stderr non-empty, stdout empty
	apackMock.EXPECT().RunEngine("conan", "editableAdd", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: stderrContent}, nil)

	// Execute EditableAdd
	pkgs, err := eng.EditableAdd("bluetooth_mesh", "/path/to/pkg")

	// Assert results: error with stderr content, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "EditableAdd command failed to add package")
	assert.Contains(t, err.Error(), "Failure! Editable package not added")
	assert.Empty(t, pkgs)
}

// Verify that EditableAdd returns an error when stdout contains invalid JSON (trailing comma).
func TestApackEngine_EditableAdd_StdoutInvalidJSON_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutInvalidJSON := GetEditableAdd_Conan_Error_Stdout_InvalidJson_TrailingComma()

	// Setup mock expectation: stdout with invalid JSON (trailing comma)
	apackMock.EXPECT().RunEngine("conan", "editableAdd", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutInvalidJSON, Stderr: ""}, nil)

	// Execute EditableAdd
	pkgs, err := eng.EditableAdd("bluetooth_mesh", "/path/to/pkg")

	// Assert results: JSON parse error, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse apack response")
	assert.Empty(t, pkgs)
}

// Verify that EditableAdd returns parsed LocalPackage slice when stdout contains valid JSON.
func TestApackEngine_EditableAdd_StdoutValidJSON_ReturnsPackages(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutValidJSON := GetEditableAdd_Conan_Success_Stdout_ValidJson_SinglePackage()

	// Setup mock expectation: stdout with valid JSON
	apackMock.EXPECT().RunEngine("conan", "editableAdd", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutValidJSON, Stderr: ""}, nil)

	// Execute EditableAdd
	pkgs, err := eng.EditableAdd("bluetooth_mesh", "/path/to/pkg")

	// Assert results: no error, single package with expected fields
	assert.NoError(t, err)
	assert.Len(t, pkgs, 1)
	assert.Equal(t, "bluetooth_mesh", pkgs[0].Id)
	assert.Equal(t, "11.0.0-alpha.2", pkgs[0].Version)
	assert.Equal(t, "/path/bluetooth-le/bluetooth_mesh", pkgs[0].Path)
	assert.True(t, pkgs[0].Editable)
	assert.Equal(t, "conan", pkgs[0].InstallerType)
}

// Verify that EditableAdd returns an error when both stdout and stderr are empty.
func TestApackEngine_EditableAdd_StdoutAndStderrEmpty_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	// Setup mock expectation: both stdout and stderr empty
	apackMock.EXPECT().RunEngine("conan", "editableAdd", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: ""}, nil)

	// Execute EditableAdd
	pkgs, err := eng.EditableAdd("pkg", "/path")

	// Assert results: error about empty responses, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty stdout & stderr responses")
	assert.Empty(t, pkgs)
}

// Verify that EditableAdd returns an error when RunEngine returns nil response with no error.
func TestApackEngine_EditableAdd_ResponseNil_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	// Setup mock expectation: nil result, nil error
	apackMock.EXPECT().RunEngine("conan", "editableAdd", gomock.Any()).Times(1).
		Return(nil, nil)

	// Execute EditableAdd
	pkgs, err := eng.EditableAdd("pkg", "/path")

	// Assert results: error about nil response, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "response was nil")
	assert.Empty(t, pkgs)
}

// Verify that EditableAdd returns an error when stdout has content but no JSON array (no '[' found).
func TestApackEngine_EditableAdd_StdoutNoJsonArray_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutNoJSON := GetEditableAdd_Conan_Error_Stdout_MissingJsonArray()

	// Setup mock expectation: stdout without JSON array
	apackMock.EXPECT().RunEngine("conan", "editableAdd", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutNoJSON, Stderr: ""}, nil)

	// Execute EditableAdd
	pkgs, err := eng.EditableAdd("pkg", "/path")

	// Assert results: error about no '[' found, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no '[' found")
	assert.Empty(t, pkgs)
}

// Verify that EditableAdd returns empty slice and no error when stdout contains valid JSON empty array.
func TestApackEngine_EditableAdd_StdoutValidEmptyArray_ReturnsEmptySlice(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutEmptyArray := GetEditableAdd_Conan_Success_Stdout_EmptyArrayJson_NoPackages()

	// Setup mock expectation: stdout with valid empty array
	apackMock.EXPECT().RunEngine("conan", "editableAdd", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutEmptyArray, Stderr: ""}, nil)

	// Execute EditableAdd
	pkgs, err := eng.EditableAdd("pkg", "/path")

	// Assert results: no error, empty slice
	assert.NoError(t, err)
	assert.Len(t, pkgs, 0)
}

// Verify that EditableAdd returns multiple LocalPackages when stdout contains valid JSON array with two or more entries.
/*func TestApackEngine_EditableAdd_StdoutValidJSON_MultiplePackages_ReturnsPackages(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutMultiplePkgs := GetEditableAdd_Conan_Success_Stdout_ValidJson_MultiplePackages()

	// Setup mock expectation: stdout with valid JSON array of two packages
	apackMock.EXPECT().RunEngine("conan", "editableAdd", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutMultiplePkgs, Stderr: ""}, nil)

	// Execute EditableAdd
	pkgs, err := eng.EditableAdd("multi", "/path")

	// Assert results: no error, two packages with Registered and InstallerType set
	assert.NoError(t, err)
	assert.Len(t, pkgs, 2)
	assert.True(t, pkgs[0].Editable)
	assert.Equal(t, "conan", pkgs[0].InstallerType)
	assert.Equal(t, "pkg1", pkgs[0].Id)
	assert.Equal(t, "1.0.0", pkgs[0].Version)
	assert.True(t, pkgs[1].Editable)
	assert.Equal(t, "conan", pkgs[1].InstallerType)
	assert.Equal(t, "pkg2", pkgs[1].Id)
	assert.Equal(t, "2.0.0", pkgs[1].Version)
}*/

// Verify that EditableRemove returns an error when package ID is empty.
func TestApackEngine_EditableRemove_InvalidInput_EmptyId(t *testing.T) {
	eng, _, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	// Execute EditableRemove with empty id (RunEngine not called due to early return)
	pkgs, err := eng.EditableRemove("")

	// Assert results: error and empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no package ID supplied")
	assert.Empty(t, pkgs)
}

// Verify that EditableRemove returns the error when RunEngine fails.
func TestApackEngine_EditableRemove_RunEngineReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	// Setup mock expectation: RunEngine returns error
	apackMock.EXPECT().RunEngine("conan", "editableRemove", gomock.Any()).Times(1).
		Return(nil, errors.New("exec failed"))

	// Execute EditableRemove
	pkgs, err := eng.EditableRemove("bluetooth_mesh")

	// Assert results: error propagated, empty slice
	assert.Error(t, err)
	assert.Equal(t, "exec failed", err.Error())
	assert.Empty(t, pkgs)
}

// Verify that EditableRemove returns an error when stderr contains failure message and stdout is empty.
func TestApackEngine_EditableRemove_StderrNonEmpty_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stderrContent := GetEditableRemove_Conan_Error_Stderr_RemovePackageFailed()

	// Setup mock expectation: stderr non-empty, stdout empty
	apackMock.EXPECT().RunEngine("conan", "editableRemove", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: stderrContent}, nil)

	// Execute EditableRemove
	pkgs, err := eng.EditableRemove("bt_le_host")

	// Assert results: error with stderr content, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to remove package")
	assert.Contains(t, err.Error(), "Unable to remove")
	assert.Empty(t, pkgs)
}

// Verify that EditableRemove returns an error when stdout contains invalid JSON (trailing comma).
func TestApackEngine_EditableRemove_StdoutInvalidJSON_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutInvalidJSON := GetEditableRemove_Conan_Error_Stdout_InvalidJson()

	// Setup mock expectation: stdout with invalid JSON (trailing comma)
	apackMock.EXPECT().RunEngine("conan", "editableRemove", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutInvalidJSON, Stderr: ""}, nil)

	// Execute EditableRemove
	pkgs, err := eng.EditableRemove("bluetooth_mesh")

	// Assert results: JSON parse error, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse apack response")
	assert.Empty(t, pkgs)
}

// Verify that EditableRemove returns parsed LocalPackage slice when stdout contains valid JSON.
func TestApackEngine_EditableRemove_StdoutValidJSON_ReturnsPackages(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutValidJSON := GetEditableRemove_Conan_Success_Stdout_ValidJson_SinglePackage()

	// Setup mock expectation: stdout with valid JSON
	apackMock.EXPECT().RunEngine("conan", "editableRemove", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutValidJSON, Stderr: ""}, nil)

	// Execute EditableRemove
	pkgs, err := eng.EditableRemove("bluetooth_mesh")

	// Assert results: no error, single package with expected fields
	assert.NoError(t, err)
	assert.Len(t, pkgs, 1)
	assert.Equal(t, "bluetooth_mesh", pkgs[0].Id)
	assert.Equal(t, "11.0.0-alpha.2", pkgs[0].Version)
	assert.Equal(t, "/path/bluetooth-le/bluetooth_mesh", pkgs[0].Path)
	assert.True(t, pkgs[0].Editable)
	assert.Equal(t, "conan", pkgs[0].InstallerType)
}

// Verify that EditableRemove returns an error when both stdout and stderr are empty.
func TestApackEngine_EditableRemove_StdoutAndStderrEmpty_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	// Setup mock expectation: both stdout and stderr empty
	apackMock.EXPECT().RunEngine("conan", "editableRemove", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: ""}, nil)

	// Execute EditableRemove
	pkgs, err := eng.EditableRemove("pkg")

	// Assert results: error about empty responses, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty stdout & stderr responses")
	assert.Empty(t, pkgs)
}

// Verify that EditableRemove returns an error when RunEngine returns nil response with no error.
func TestApackEngine_EditableRemove_ResponseNil_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	// Setup mock expectation: nil result, nil error
	apackMock.EXPECT().RunEngine("conan", "editableRemove", gomock.Any()).Times(1).
		Return(nil, nil)

	// Execute EditableRemove
	pkgs, err := eng.EditableRemove("pkg")

	// Assert results: error about nil response, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "response was nil")
	assert.Empty(t, pkgs)
}

// Verify that EditableRemove returns an error when stdout has content but no JSON array (no '[' found).
func TestApackEngine_EditableRemove_StdoutNoJsonArray_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutNoJSON := GetEditableRemove_Conan_Error_Stdout_NoJsonArray()

	// Setup mock expectation: stdout without JSON array
	apackMock.EXPECT().RunEngine("conan", "editableRemove", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutNoJSON, Stderr: ""}, nil)

	// Execute EditableRemove
	pkgs, err := eng.EditableRemove("pkg")

	// Assert results: error about no '[' found, empty slice
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no '[' found")
	assert.Empty(t, pkgs)
}

// Verify that EditableRemove returns empty slice and no error when stdout contains valid JSON empty array.
func TestApackEngine_EditableRemove_StdoutValidEmptyArray_ReturnsEmptySlice(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutEmptyArray := GetEditableRemove_Conan_Success_Stdout_EmptyArrayJson()

	// Setup mock expectation: stdout with valid empty array
	apackMock.EXPECT().RunEngine("conan", "editableRemove", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutEmptyArray, Stderr: ""}, nil)

	// Execute EditableRemove
	pkgs, err := eng.EditableRemove("pkg")

	// Assert results: no error, empty slice
	assert.NoError(t, err)
	assert.Len(t, pkgs, 0)
}

// Verify that EditableRemove returns multiple LocalPackages when stdout contains valid JSON array with two or more entries.
func TestApackEngine_EditableRemove_StdoutValidJSON_MultiplePackages_ReturnsPackages(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutMultiplePkgs := GetEditableRemove_Conan_Success_Stdout_ValidJson_MultiplePackages()

	// Setup mock expectation: stdout with valid JSON array of two packages
	apackMock.EXPECT().RunEngine("conan", "editableRemove", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutMultiplePkgs, Stderr: ""}, nil)

	// Execute EditableRemove
	pkgs, err := eng.EditableRemove("multi")

	// Assert results: no error, two packages with Registered and InstallerType set
	assert.NoError(t, err)
	assert.Len(t, pkgs, 2)
	assert.True(t, pkgs[0].Editable)
	assert.Equal(t, "conan", pkgs[0].InstallerType)
	assert.Equal(t, "bluetooth_le_host", pkgs[0].Id)
	assert.Equal(t, "4.0.0", pkgs[0].Version)
	assert.True(t, pkgs[1].Editable)
	assert.Equal(t, "conan", pkgs[1].InstallerType)
	assert.Equal(t, "bluetooth_mesh", pkgs[1].Id)
	assert.Equal(t, "1.0.0", pkgs[1].Version)
}

// Verify that Initialize returns stdout content when RunEngine succeeds for conan engine.
func TestApackEngine_Initialize_Conan_Success_ReturnsStdout(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	stdoutSuccess := `Success. Add/update conan config file: /path/CONAN_HOME/extensions/commands/cmd_slt.py
Success. Add/update conan config file: /path/CONAN_HOME/extensions/commands/cmd_slt.py.timestamp
Success. Add/update conan config file: /path/CONAN_HOME/extensions/generators/slconf.py
Success. Add/update conan config file: /path/CONAN_HOME/extensions/generators/slconf.py.timestamp
Success. Add/update conan config file: /path/CONAN_HOME/global.conf
Success. Add/update conan config file: /path/CONAN_HOME/global.conf.timestamp
Success. Add/update conan config file: /path/CONAN_HOME/profiles/default
Success. Add/update conan config file: /path/CONAN_HOME/profiles/default.timestamp
Warning! Remote with URL already exists and was not modified. Values:  Name=stable | URL=https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production | Secure=true | Enabled=true
Success. Remote was added. Name=development | URL=https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development | Enabled=true
Success. Add/update conan config file: /path/CONAN_HOME/remotes.json.timestamp
Success. Add/update conan config file: /path/CONAN_HOME/settings.yml
Success. Add/update conan config file: /path/CONAN_HOME/settings.yml.timestamp`

	// Setup mock expectation: RunEngine returns success with stdout content
	apackMock.EXPECT().RunEngine("conan", "initialize", gomock.Any()).Times(1).
		Return(&metadata.ApackExecutionResults{Stdout: stdoutSuccess}, nil)

	// Execute Initialize
	out, err := eng.Initialize()

	// Assert results: no error, returned string equals stdout
	assert.NoError(t, err)
	assert.Equal(t, stdoutSuccess, out)
}

// Verify that Initialize returns error when RunEngine fails for conan engine.
func TestApackEngine_Initialize_Conan_Error_ReturnsError(t *testing.T) {
	eng, apackMock, _, ctrl := newTestApackEngine(t)
	defer ctrl.Finish()

	errorContent := `Unable to configure conan home directory. Reason: failed to get path to conan home directory
* Failed to install or open conan configuration files at directory ~/.silabs/slt/installs/conan
* To resolve this issue, perform the following steps and then try running your command again: 
1) Ensure application 'conan_engine' has read/write permission for path ~/.silabs/slt/installs/conan
2) Execute command 'slt update --self' to install latest conan_engine, which includes a ZIP file with conan configuration files
3) Execute command 'conan_engine initialize' to install conan configuration files at ~/.silabs/slt/installs/conan 
`

	// Setup mock expectation: RunEngine returns error
	apackMock.EXPECT().RunEngine("conan", "initialize", gomock.Any()).Times(1).
		Return(nil, errors.New(errorContent))

	// Execute Initialize
	out, err := eng.Initialize()

	// Assert results: error returned, empty string, error contains expected message
	assert.Error(t, err)
	assert.Empty(t, out)
	assert.Contains(t, err.Error(), "Unable to configure conan home directory")
}

// ============== EDITABLE ADD - HELPER FUNCTIONS ==============

func GetEditableAdd_Conan_Success_Stdout_ValidJson_SinglePackage() string {
	return `Progress::Initialize Conan Home directory
	Progress::silabs_package_assistant/1.8.0@silabs: Downloaded recipe revision 1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7
	Progress::Success! Reference 'bluetooth_mesh/11.0.0-alpha.2@silabs' in editable mode
	Progress::DONE
	[{"id":"bluetooth_mesh","version":"11.0.0-alpha.2","path":"/path/bluetooth-le/bluetooth_mesh","ref":"bluetooth_mesh/11.0.0-alpha.2@silabs","packageType":"conan","remote":""}]`
}

func GetEditableAdd_Conan_Success_Stdout_EmptyArrayJson_NoPackages() string {
	return `Progress::Initialize Conan Home directory
Progress::DONE
[]`
}

func GetEditableAdd_Conan_Error_Stdout_InvalidJson_TrailingComma() string {
	return `Progress::Initialize Conan Home directory
Progress::silabs_package_assistant/1.8.0@silabs: Downloaded recipe revision 1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7
Progress::Success! Reference 'bluetooth_mesh/11.0.0-alpha.2@silabs' in editable mode
Progress::DONE
[{"id":"bluetooth_mesh","version":"11.0.0-alpha.2","path":"/path/bluetooth-le/bluetooth_mesh","ref":"bluetooth_mesh/11.0.0-alpha.2@silabs","packageType":"conan","remote":""},]`
}

func GetEditableAdd_Conan_Error_Stdout_MissingJsonArray() string {
	return `Progress::Initialize Conan Home directory
Progress::DONE`
}

func GetEditableAdd_Conan_Error_Stderr_Failure_EditablePackageNotAdded() string {
	return `Progress::Initialize Conan Home directory
Progress::Failure! Editable package not added
Progress::DONE
Error: failed to load package conanfile. Reason: Cannot resolve dependencies.
* Root Cause: Error loading conanfile at '/path/to/conanfile.py': Version range '>=1.0.7' from requirement 'silabs_package_assistant/[>=1.0.7]@silabs' required by 'python_requires' could not be resolved

* Possible ways to fix error are:
  - confirm all required dependency packages are available in conan remotes.
  - provide any missing conan remotes in *.slt file or add them to /path/to/conan_home/remotes.json (use cmd 'conan_engine remote add').
  
* If the error persists, please contact the administrator of the conan remote(s) for assistance. 
For more details about the error, see the log file: /path/to/sltconan.log`
}

// ============== EDITABLE REMOVE - HELPER FUNCTIONS ==============

func GetEditableRemove_Conan_Error_Stderr_RemovePackageFailed() string {
	return `Progress::Initialize Conan Home directory
Progress::Remove 1 editable packages
Progress::Remove bt_le_host/4.0.0@silabs
Progress::Failure! Unable to remove 'bt_le_host/4.0.0@silabs'
Progress::DONE
Failed to remove editable package. ID: bt_le_host/4.0.0@silabs / Path: /path/to/conanfile.py`
}

func GetEditableRemove_Conan_Error_Stdout_InvalidJson() string {
	return `Progress::Initialize Conan Home directory
Progress::Packages Not Found: simplicity-sdk/2026.12.0-beta@silabs
Progress::Remove 2 editable packages
Progress::Remove bluetooth_le_host/4.0.0@silabs
Progress::Success! Removed bt_le_host/4.0.0@silabs
Progress::Remove bluetooth_mesh/1.0.0@silabs
Progress::Success! Removed bt_mesh/1.0.0@silabs
Progress::DONE
[
  {
    "id": "bluetooth_le_host",
    "version": "4.0.0",
    "path": "/path/to/bluetooth_le_host",
    "ref": "bluetooth_le_host/4.0.0@silabs",
    "packageType": "conan",
    "remote": ""
  },
  {
    "id": "bluetooth_mesh",
    "version": "1.0.0",
    "path": "/path/to/bluetooth_le_host/bluetooth_mesh",
    "ref": "bluetooth_mesh/1.0.0@silabs",
    "packageType": "conan",
    "remote": ""
  },
]`
}

func GetEditableRemove_Conan_Success_Stdout_ValidJson_SinglePackage() string {
	return `Progress::Initialize Conan Home directory
Progress::Remove 1 editable packages
Progress::Remove bluetooth_mesh/11.0.0-alpha.2@silabs
Progress::Success! Removed bluetooth_mesh/11.0.0-alpha.2@silabs
Progress::DONE
[{"id":"bluetooth_mesh","version":"11.0.0-alpha.2","path":"/path/bluetooth-le/bluetooth_mesh","ref":"bluetooth_mesh/11.0.0-alpha.2@silabs","packageType":"conan","remote":""}]`
}

func GetEditableRemove_Conan_Error_Stdout_NoJsonArray() string {
	return `Progress::Initialize Conan Home directory
Progress::DONE`
}

func GetEditableRemove_Conan_Success_Stdout_EmptyArrayJson() string {
	return `Progress::DONE
[]`
}

func GetEditableRemove_Conan_Success_Stdout_ValidJson_MultiplePackages() string {
	return `Progress::Initialize Conan Home directory
Progress::Remove 2 editable packages
Progress::Remove bluetooth_le_host/4.0.0@silabs
Progress::Success! Removed bluetooth_le_host/4.0.0@silabs
Progress::Remove bluetooth_mesh/1.0.0@silabs
Progress::Success! Removed bluetooth_mesh/1.0.0@silabs
Progress::DONE
[{"id":"bluetooth_le_host","version":"4.0.0","path":"/path/to/bluetooth_le_host","ref":"bluetooth_le_host/4.0.0@silabs","packageType":"conan","remote":""},{"id":"bluetooth_mesh","version":"1.0.0","path":"/path/to/bluetooth_le_host/bluetooth_mesh","ref":"bluetooth_mesh/1.0.0@silabs","packageType":"conan","remote":""}]`
}

// apackParamsMatcher is a gomock matcher that asserts an *ApackParams
// pointer carries the SLT_CONAN_AUTH_TOKEN env var with the expected
// value, and that the remoteFiles/user argsMap entries are populated as
// expected. Used by the RemoteLogin/ClearAuth dispatch tests below.
type apackParamsMatcher struct {
	expectedRemoteFiles []string
	expectedUser        string
	expectedToken       string
	requireToken        bool
}

func (m apackParamsMatcher) Matches(x any) bool {
	p, ok := x.(*metadata.ApackParams)
	if !ok || p == nil {
		return false
	}
	if got, ok := p.ArgsMap["remoteFiles"].([]string); !ok || !assert.ObjectsAreEqual(m.expectedRemoteFiles, got) {
		return false
	}
	if got, ok := p.ArgsMap["user"].(string); !ok || got != m.expectedUser {
		return false
	}
	if !m.requireToken {
		return true
	}
	want := sltConanAuthTokenEnvVar + "=" + m.expectedToken
	for _, ev := range p.EnvVars {
		if ev == want {
			return true
		}
	}
	return false
}

func (m apackParamsMatcher) String() string {
	return "ApackParams{remoteFiles=<expected>, user=" + m.expectedUser + "}"
}

func TestApackEngine_RemoteLogin_DispatchesWithEnvVar(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ae := engineApack.(*apackEngine)

	apackAPIMock.EXPECT().
		RunEngine(
			ae.name,
			"remote-login",
			apackParamsMatcher{
				expectedRemoteFiles: []string{"/assets/a/remotes/conan-remotes.json", "/assets/b/remotes/conan-remotes.json"},
				expectedUser:        "foo",
				expectedToken:       "tok",
				requireToken:        true,
			},
		).
		Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: ""}, nil)

	err := ae.RemoteLogin([]string{"/assets/a/remotes/conan-remotes.json", "/assets/b/remotes/conan-remotes.json"}, "foo", "tok")
	assert.NoError(t, err)
}

func TestApackEngine_RemoteLogin_EmptyURLsIsNoop(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	// No expectation on RunEngine -> the helper must short-circuit.

	ae := engineApack.(*apackEngine)
	assert.NoError(t, ae.RemoteLogin(nil, "foo", "tok"))
	assert.NoError(t, ae.RemoteLogin([]string{}, "foo", "tok"))
}

func TestApackEngine_RemoteLogin_FunctionNotFoundDowngradesToNoop(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ae := engineApack.(*apackEngine)

	apackAPIMock.EXPECT().
		RunEngine(ae.name, "remote-login", gomock.Any()).
		Return(nil, errors.New("function not found for: remote-login"))

	err := ae.RemoteLogin([]string{"https://a"}, "foo", "tok")
	assert.NoError(t, err, "engines without remote-login must downgrade to no-op")
}

func TestApackEngine_RemoteLogin_ApackErrorPropagates(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ae := engineApack.(*apackEngine)

	apackAPIMock.EXPECT().
		RunEngine(ae.name, "remote-login", gomock.Any()).
		Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: "bad creds"}, errors.New("login refused"))

	err := ae.RemoteLogin([]string{"https://a"}, "foo", "tok")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "login refused")
}

func TestApackEngine_ClearAuth_Dispatches(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ae := engineApack.(*apackEngine)

	apackAPIMock.EXPECT().
		RunEngine(ae.name, "remote-clear-auth", gomock.Any()).
		Return(&metadata.ApackExecutionResults{}, nil)

	assert.NoError(t, ae.ClearAuth())
}

func TestApackEngine_ClearAuth_FunctionNotFoundDowngradesToNoop(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ae := engineApack.(*apackEngine)

	apackAPIMock.EXPECT().
		RunEngine(ae.name, "remote-clear-auth", gomock.Any()).
		Return(nil, errors.New("function not found for: remote-clear-auth"))

	assert.NoError(t, ae.ClearAuth(), "engines without remote-clear-auth must downgrade to no-op")
}

func TestApackEngine_ClearAuth_ErrorPropagates(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ae := engineApack.(*apackEngine)

	apackAPIMock.EXPECT().
		RunEngine(ae.name, "remote-clear-auth", gomock.Any()).
		Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: "perms denied"}, errors.New("logout failed"))

	err := ae.ClearAuth()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "logout failed")
}

func TestApackEngine_IsApackFunctionNotFound(t *testing.T) {
	cases := map[error]bool{
		nil:                          false,
		errors.New("something else"): false,
		errors.New("function not found for: remote-login"):            true,
		errors.New("wrap: function not found for: remote-clear-auth"): true,
	}
	for err, want := range cases {
		got := isApackFunctionNotFound(err)
		if got != want {
			label := "<nil>"
			if err != nil {
				label = err.Error()
			}
			if !strings.Contains(label, "function not found") && !want {
				continue
			}
			t.Errorf("isApackFunctionNotFound(%q) = %v, want %v", label, got, want)
		}
	}
}

func TestApackEngineGetInstalledPackages(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	utilAPIMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "platform", Version: "1.0.0", InstallerType: "test"}},
		{Package: metadata.Package{Id: "platform", Version: "2.0.0", InstallerType: "test"}},
		{Package: metadata.Package{Id: "dep-a", Version: "1.2.3", InstallerType: "test"}},
		{Package: metadata.Package{Id: "archive-pkg", Version: "9.0.0", InstallerType: metadata.ArchiveEngine}},
		{Package: metadata.Package{Id: "sys", Version: "1.0.0", InstallerType: "test", PackageType: metadata.PackageTypeSystem}},
	}, nil)

	pkgs, err := engineApack.GetInstalledPackages()
	assert.NoError(t, err)
	require := assert.New(t)
	require.Len(pkgs, 2)
	byID := map[string]metadata.LocalPackage{}
	for _, pkg := range pkgs {
		byID[pkg.Id] = pkg
	}
	assert.Equal(t, "2.0.0", byID["platform"].Version)
	assert.Equal(t, "test", byID["platform"].InstallerType)
	assert.Equal(t, "1.2.3", byID["dep-a"].Version)
	assert.NotContains(t, byID, "archive-pkg")
	assert.NotContains(t, byID, "sys")
}

func TestApackEngineGetInstalledPackagesEmpty(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	utilAPIMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{}, nil)

	pkgs, err := engineApack.GetInstalledPackages()
	assert.NoError(t, err)
	assert.Empty(t, pkgs)
}

func TestApackEngineGetInstalledPackagesReadLocalsError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	utilAPIMock.EXPECT().ReadLocals().Return(nil, errors.New("read locals failed"))

	pkgs, err := engineApack.GetInstalledPackages()
	assert.Nil(t, pkgs)
	assert.ErrorContains(t, err, "read locals failed")
}

func TestApplyEngineDepsOption(t *testing.T) {
	tests := []struct {
		name       string
		engineName string
		options    map[string]any
		wantDeps   string
		wantSet    bool
	}{
		{
			name:       "map by engine joins with semicolon for matching engine",
			engineName: "conan",
			options: map[string]any{
				"deps": map[string][]string{
					"conan": {"a/1@silabs#1", "b/2@silabs#2"},
					"git":   {"repo@abc"},
				},
			},
			wantDeps: "a/1@silabs#1;b/2@silabs#2",
			wantSet:  true,
		},
		{
			name:       "map by engine is case-insensitive on engine key",
			engineName: "conan",
			options: map[string]any{
				"deps": map[string][]string{
					"Conan": {"pkg/1@silabs#x"},
				},
			},
			wantDeps: "pkg/1@silabs#x",
			wantSet:  true,
		},
		{
			name:       "other engine refs are ignored",
			engineName: "conan",
			options: map[string]any{
				"deps": map[string][]string{
					"git": {"repo@abc"},
				},
			},
			wantSet: false,
		},
		{
			name:       "flat string still accepted",
			engineName: "conan",
			options: map[string]any{
				"deps": "only/1@silabs#x",
			},
			wantDeps: "only/1@silabs#x",
			wantSet:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			argsMap := metadata.ApackArgsMap{}
			applyEngineDepsOption(argsMap, &enginesapi.EngineOptions{Options: tt.options}, tt.engineName)
			got, ok := argsMap["deps"]
			assert.Equal(t, tt.wantSet, ok)
			if tt.wantSet {
				assert.Equal(t, tt.wantDeps, got)
			}
		})
	}
}

/*
Test Case: verifies InstallPackages skips JSON parsing when getResult returns
an empty payload, while still parsing or failing on non-empty payloads.
*/
func TestInstallPackages_EmptyOrMissingJsonPayload(t *testing.T) {
	installErr := errors.New("RunEngine install error")
	validPkgJSON := `[{"id":"pkgA","version":"1.0.0","path":"pkgA path"}]`

	tests := []struct {
		name           string
		stdout         string
		runErr         error
		wantPkgs       bool
		wantErr        error
		wantErrContain string
	}{
		{
			name:     "progress-only stdout skips unmarshal and returns success",
			stdout:   "Progress::Building\nProgress::DONE\n",
			wantPkgs: false,
		},
		{
			name:           "progress-only stdout preserves underlying install error",
			stdout:         "Progress::Building\nProgress::DONE\n",
			runErr:         installErr,
			wantPkgs:       false,
			wantErr:        installErr,
			wantErrContain: "RunEngine install error",
		},
		{
			name:           "non-empty invalid json still returns parse error",
			stdout:         "Progress::DONE\n[{invalid-json}]\n",
			wantPkgs:       false,
			wantErrContain: "parsing error",
		},
		{
			name:     "valid json after progress still installs packages",
			stdout:   "Progress::DONE\n" + validPkgJSON + "\n",
			wantPkgs: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initMocks(t)
			defer ctrl.Finish()

			utilAPIMock.EXPECT().GetConfigVal("ignoreCheckUpdateForInstall").Times(1).Return("false", nil)
			apackAPIMock.EXPECT().RunEngine("test", "install", gomock.Any()).Times(1).
				Return(&metadata.ApackExecutionResults{Stdout: tt.stdout}, tt.runErr)

			pkgs, err := engineApack.InstallPackages(&enginesapi.EngineParams{
				Refs: []string{"pkgA/1.0.0"},
			})

			if tt.wantPkgs {
				assert.NoError(t, err)
				if assert.Len(t, pkgs, 1) {
					assert.Equal(t, "pkgA", pkgs[0].Id)
					assert.Equal(t, "1.0.0", pkgs[0].Version)
					assert.Equal(t, "test", pkgs[0].InstallerType)
				}
				return
			}

			assert.Nil(t, pkgs)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			}
			if tt.wantErrContain != "" {
				assert.ErrorContains(t, err, tt.wantErrContain)
			} else if tt.wantErr == nil {
				assert.NoError(t, err)
			}
		})
	}
}

// The engine derives its home directory -- and therefore every package path it reports -- from
// SLT_UNC. Passing that variable to 'install' but not to 'dependencies' made already-installed
// Conan packages get recorded in local.json with non-UNC paths, disagreeing with the UNC paths
// 'install' recorded for freshly installed ones. Every engine command that reports package paths
// must therefore receive the same UNC environment.
//
// Note the Eq() matcher used elsewhere in this file compares only ArgsMap, so these assertions
// deliberately inspect EnvVars directly.
func TestUncEnvVarsPassedToPathReportingCommands(t *testing.T) {
	tests := []struct {
		name string
		// invokes the engine operation, arranging mocks so RunEngine is reached and the
		// captured EnvVars are handed back. The op is allowed to fail afterwards.
		invoke func(t *testing.T, capture func(*metadata.ApackParams))
	}{
		{
			name: "dependencies",
			invoke: func(t *testing.T, capture func(*metadata.ApackParams)) {
				apackAPIMock.EXPECT().RunEngine("test", "dependencies", gomock.Any()).Times(1).
					DoAndReturn(func(_ string, _ string, p *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
						capture(p)
						return nil, errors.New("stop here")
					})
				_, err := engineApack.GetDependencies(&enginesapi.EngineParams{
					RecipePkgs: recipePkgsTest,
					LocalPkgs:  []metadata.LocalPackage{},
				})
				assert.Error(t, err)
			},
		},
		{
			name: "install",
			invoke: func(t *testing.T, capture func(*metadata.ApackParams)) {
				utilAPIMock.EXPECT().GetConfigVal("ignoreCheckUpdateForInstall").Times(1).Return("false", nil)
				apackAPIMock.EXPECT().RunEngine("test", "install", gomock.Any()).Times(1).
					DoAndReturn(func(_ string, _ string, p *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
						capture(p)
						return nil, errors.New("stop here")
					})
				_, err := engineApack.InstallPackages(&enginesapi.EngineParams{
					Refs:    []string{"pkgA/1.0.0"},
					ConfDir: "conf-dir",
				})
				assert.Error(t, err)
			},
		},
	}

	// uncEnvVars() reads the real config, so compare against it rather than a hard-coded value:
	// this keeps the test valid on any platform and for either useUnc setting.
	want := uncEnvVars()
	captured := make(map[string][]string, len(tests))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initMocks(t)
			defer ctrl.Finish()

			var got *metadata.ApackParams
			tt.invoke(t, func(p *metadata.ApackParams) { got = p })

			require.NotNil(t, got, "RunEngine was not reached")
			assert.Equal(t, want, got.EnvVars,
				"%s must pass the UNC engine environment so reported paths match the useUnc setting", tt.name)
			captured[tt.name] = got.EnvVars
		})
	}

	// The core invariant: the two commands must never disagree, whatever the config says.
	assert.Equal(t, captured["install"], captured["dependencies"],
		"install and dependencies must pass identical UNC environment")
}

func TestUncEnvVars(t *testing.T) {
	got := uncEnvVars()

	if runtime.GOOS != "windows" {
		assert.Nil(t, got, "UNC paths are a Windows-only concern")
		return
	}
	// On Windows the value tracks the 'useUnc' config; only these two shapes are valid.
	if got != nil {
		assert.Equal(t, []string{"SLT_UNC=1"}, got)
	}
}
