/*******************************************************************************
 * @file
 * @brief Tests engine installation arguments, uninstall guards, and local version selection.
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
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	sltengine "slt/slt_engines/slt_engine"
	mockApack "slt/slt_libs/mocks/apack"
	mock_enginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
)

func TestInstallPackagesConanUsesRefArgument(t *testing.T) {
	ctrl := gomock.NewController(t)
	apackMock := mockApack.NewMockApackAPI(ctrl)
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	engine := &apackEngine{name: metadata.ConanEngine, apack: apackMock, util: utilMock}
	refs := []string{"pkg-a/1.2.3@silabs/stable", "pkg-b/2.0.0@silabs/stable"}

	utilMock.EXPECT().GetConfigVal("ignoreCheckUpdateForInstall").Return("false", nil)
	utilMock.EXPECT().SltDir().Return("test-install")
	apackMock.EXPECT().
		RunEngine(metadata.ConanEngine, "install", gomock.Any()).
		DoAndReturn(func(_ string, _ string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			assert.Equal(t, "pkg-a/1.2.3@silabs/stable;pkg-b/2.0.0@silabs/stable", params.ArgsMap["ref"])
			assert.NotContains(t, params.ArgsMap, "id")
			return &metadata.ApackExecutionResults{Stdout: "[]"}, nil
		})

	pkgs, err := engine.InstallPackages(&enginesapi.EngineParams{Refs: refs})

	require.NoError(t, err)
	assert.Empty(t, pkgs)
}

func TestUninstallPackagesGuardRails(t *testing.T) {
	tests := []struct {
		name        string
		params      enginesapi.EngineParams
		errContains string
	}{
		{
			name:        "include dependencies is unsupported even with force",
			params:      enginesapi.EngineParams{Refs: []string{"pkg/1.0.0"}, Force: true, IncludeDeps: true},
			errContains: "cannot uninstall dependency tree",
		},
		{
			name:        "force is required",
			params:      enginesapi.EngineParams{Refs: []string{"pkg/1.0.0"}},
			errContains: "Please use the --force",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			apackMock := mockApack.NewMockApackAPI(ctrl)
			engine := &apackEngine{name: "test", apack: apackMock}

			pkgs, err := engine.UninstallPackages(&tt.params)

			assert.Nil(t, pkgs)
			assert.ErrorContains(t, err, tt.errContains)
		})
	}
}

func TestLatestLocalPackagesPerIDUsesHighestSemver(t *testing.T) {
	pkgs := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "alpha", Version: "2.0.0", InstallerType: metadata.ConanEngine}},
		{Package: metadata.Package{Id: "alpha", Version: "10.0.0", InstallerType: metadata.ConanEngine}},
		{Package: metadata.Package{Id: "alpha", Version: "9.5.0", InstallerType: metadata.ConanEngine}},
		{Package: metadata.Package{Id: "beta", Version: "1.0.0-beta.1", InstallerType: metadata.ConanEngine}},
		{Package: metadata.Package{Id: "beta", Version: "1.0.0", InstallerType: metadata.ConanEngine}},
	}

	got, err := latestLocalPackagesPerID(pkgs, metadata.ConanEngine)

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "alpha", got[0].Id)
	assert.Equal(t, "10.0.0", got[0].Version)
	assert.Equal(t, "beta", got[1].Id)
	assert.Equal(t, "1.0.0", got[1].Version)
}

func TestLatestLocalPackagesPerIDRejectsInvalidSemver(t *testing.T) {
	pkgs := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine}},
		{Package: metadata.Package{Id: "pkg", Version: "not-a-version", InstallerType: metadata.ConanEngine}},
	}

	got, err := latestLocalPackagesPerID(pkgs, metadata.ConanEngine)

	assert.Nil(t, got)
	assert.ErrorContains(t, err, "conan: GetInstalledPackages: error getting version for pkg")
	assert.ErrorContains(t, err, "not-a-version")
}

func TestGetDependenciesOmitsEmptyReferences(t *testing.T) {
	ctrl := gomock.NewController(t)
	apackMock := mockApack.NewMockApackAPI(ctrl)
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	engine := &apackEngine{name: metadata.ConanEngine, apack: apackMock, util: utilMock}

	utilMock.EXPECT().SltDir().Return("test-install")
	apackMock.EXPECT().
		RunEngine(metadata.ConanEngine, "dependencies", gomock.Any()).
		DoAndReturn(func(_ string, _ string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
			assert.NotContains(t, params.ArgsMap, "ref")
			return &metadata.ApackExecutionResults{Stdout: "[]"}, nil
		})
	utilMock.EXPECT().UpdateDependenciesWithLocalPkgs([]metadata.Dependency{}, []metadata.LocalPackage{})

	deps, err := engine.GetDependencies(&enginesapi.EngineParams{
		RecipePkgs: []metadata.RecipePackage{{}},
		LocalPkgs:  []metadata.LocalPackage{},
	})

	require.NoError(t, err)
	assert.Empty(t, deps)
}

func TestRemotesTreatsStderrAsFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	apackMock := mockApack.NewMockApackAPI(ctrl)
	engine := &apackEngine{name: "test", apack: apackMock}

	apackMock.EXPECT().
		RunEngine("test", "remotelist", gomock.Any()).
		Return(&metadata.ApackExecutionResults{Stdout: "[]", Stderr: "warning on stderr"}, nil)

	remotes, err := engine.Remotes()

	assert.Nil(t, remotes)
	assert.Error(t, err)
}

func TestCancelConsoleModes(t *testing.T) {
	t.Run("non-console cancellation delegates to apack", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		apackMock := mockApack.NewMockApackAPI(ctrl)
		engine := &apackEngine{apack: apackMock}
		cancelErr := errors.New("cancel failed")
		apackMock.EXPECT().Cancel().Return(cancelErr)

		err := engine.Cancel(false)

		assert.ErrorIs(t, err, cancelErr)
		assert.True(t, engine.isCancelled.Load())
	})

	t.Run("console cancellation only records state", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		apackMock := mockApack.NewMockApackAPI(ctrl)
		engine := &apackEngine{apack: apackMock}

		err := engine.Cancel(true)

		require.NoError(t, err)
		assert.True(t, engine.isCancelled.Load())
		engine.ResetCancel()
		assert.False(t, engine.isCancelled.Load())
	})
}

func TestResolveEngineFilter(t *testing.T) {
	t.Run("explicit filter is returned without config lookup", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		utilMock := mockUtil.NewMockUtilAPI(ctrl)
		manager := EngineManager{util: utilMock}

		filter, err := manager.resolveEngineFilter("conan archive")

		require.NoError(t, err)
		assert.Equal(t, "conan archive", filter)
	})

	t.Run("all resolves configured engines", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		utilMock := mockUtil.NewMockUtilAPI(ctrl)
		manager := EngineManager{util: utilMock}
		utilMock.EXPECT().GetConfigVal("engines").Return("archive conan", nil)

		filter, err := manager.resolveEngineFilter("all")

		require.NoError(t, err)
		assert.Equal(t, "archive conan", filter)
	})
}

func TestGetEnginesNewInstallInitializesAndSavesLocals(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	wingMock := mockUtil.NewMockWingGoAPI(ctrl)
	engineMock := mock_enginesapi.NewMockEngineAPI(ctrl)
	manager := EngineManager{
		util: utilMock,
		wing: wingMock,
		installEngineFn: func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
			assert.Equal(t, metadata.ConanEngine, params.EngineName)
			return &metadata.LocalPackage{
				Package: metadata.Package{Id: metadata.ConanEngine, Version: "1.2.3"},
			}, nil
		},
	}

	previousEngines := engines
	previousInstallationDir := enginesInstallationDir
	previousFactory := engineManagerNewApackEngineFn
	enginesInstallationDir = "test-install"
	engines = []enginesapi.EngineInfo{{
		Name:    metadata.ArchiveEngine,
		BuiltIn: true,
	}}
	engineManagerNewApackEngineFn = func(string) enginesapi.EngineAPI { return engineMock }
	t.Cleanup(func() {
		engines = previousEngines
		enginesInstallationDir = previousInstallationDir
		engineManagerNewApackEngineFn = previousFactory
	})

	utilMock.EXPECT().SltDir().Return("test-install")
	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{}, nil)
	engineMock.EXPECT().Initialize().Return("initialized", nil)
	utilMock.EXPECT().
		SaveLocals([]metadata.LocalPackage{{
			Package: metadata.Package{Id: metadata.ConanEngine, Version: "1.2.3"},
		}}).
		Return(nil)

	got, err := manager.GetEngines(metadata.ConanEngine, nil)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, metadata.ConanEngine, got[0].Name)
	assert.Equal(t, "1.2.3", got[0].Version)
}

func TestSetProgressInfoPropagatesToInstalledEngines(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	archiveMock := mock_enginesapi.NewMockEngineAPI(ctrl)
	conanMock := mock_enginesapi.NewMockEngineAPI(ctrl)
	manager := EngineManager{util: utilMock}
	progress := &metadata.ProgressInfo{}

	previousEngines := engines
	previousInstallationDir := enginesInstallationDir
	enginesInstallationDir = "test-install"
	engines = []enginesapi.EngineInfo{
		{Name: metadata.ArchiveEngine, API: archiveMock, BuiltIn: true},
		{Name: metadata.ConanEngine, API: conanMock, Version: "1.2.3"},
	}
	t.Cleanup(func() {
		engines = previousEngines
		enginesInstallationDir = previousInstallationDir
	})

	utilMock.EXPECT().SltDir().Return("test-install")
	utilMock.EXPECT().GetConfigVal("engines").Return("archive conan", nil)
	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{}, nil)
	archiveMock.EXPECT().SetProgressInfo(progress)
	conanMock.EXPECT().SetProgressInfo(progress)

	err := manager.SetProgressInfo(progress)

	require.NoError(t, err)
	assert.Same(t, progress, manager.progressInfo)
}
