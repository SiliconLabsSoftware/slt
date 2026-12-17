/*******************************************************************************
 * @file
 * @brief Tests execution of archive package postinstall hooks.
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
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/assets"
	mockApack "slt/slt_libs/mocks/apack"
	mockAssets "slt/slt_libs/mocks/assets"
	mockUtil "slt/slt_libs/mocks/util"
)

func initMocksForPostInstall(t *testing.T) *gomock.Controller {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	api = NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	return ctrl
}

func TestExecutePostInstallHooks(t *testing.T) {
	t.Run("archive package with postinstall", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path",
			},
		}

		apackStruct := &metadata.ApackStruct{
			Id: "test-pkg",
			Function: map[string]metadata.ApackFunction{
				"postinstall": {Cmd: "echo 'postinstall'"},
			},
			ApackFileName: "/test/path/apack.json",
		}

		// Mock FindApackWithFunction and RunApackFunc
		localApackMock.EXPECT().FindApackWithFunction(installedPkgs[0], "postinstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "postinstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)

		localCore.executeHooks(installedPkgs, "postinstall")
	})

	t.Run("non-archive package skipped", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.P2Engine,
				},
				Path: "/test/path",
			},
		}

		// Non-archive packages are filtered internally - FindApackWithFunction is NOT called
		// No mock expectations needed

		results := localCore.executeHooks(installedPkgs, "postinstall")
		assert.Empty(t, results) // No results for non-archive packages
	})

	t.Run("package without apack.json - not found", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path",
			},
		}

		// No apack.json found
		localApackMock.EXPECT().FindApackWithFunction(installedPkgs[0], "postinstall").Return(nil, false)

		localCore.executeHooks(installedPkgs, "postinstall")
	})

	t.Run("postinstall execution error", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path",
			},
		}

		apackStruct := &metadata.ApackStruct{
			Id: "test-pkg",
			Function: map[string]metadata.ApackFunction{
				"postinstall": {Cmd: "echo 'postinstall'"},
			},
			ApackFileName: "/test/path/apack.json",
		}

		// Mock FindApackWithFunction succeeds, RunApackFunc fails
		localApackMock.EXPECT().FindApackWithFunction(installedPkgs[0], "postinstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "postinstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: "error"}, errors.New("execution failed"))

		// Should not fail, just log the error
		localCore.executeHooks(installedPkgs, "postinstall")
	})

	t.Run("multiple packages", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path1",
			},
			{
				Package: metadata.Package{
					Id:            "pkg2",
					Version:       "2.0.0",
					InstallerType: metadata.P2Engine, // Non-archive, skipped internally
				},
				Path: "/test/path2",
			},
			{
				Package: metadata.Package{
					Id:            "pkg3",
					Version:       "3.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path3",
			},
		}

		apackStruct1 := &metadata.ApackStruct{
			Id:            "pkg1",
			ApackFileName: "/test/path1/apack.json",
			Function:      map[string]metadata.ApackFunction{"postinstall": {Cmd: "echo 'postinstall'"}},
		}
		apackStruct3 := &metadata.ApackStruct{
			Id:            "pkg3",
			ApackFileName: "/test/path3/apack.json",
			Function:      map[string]metadata.ApackFunction{"postinstall": {Cmd: "echo 'postinstall'"}},
		}

		// pkg1 has postinstall
		localApackMock.EXPECT().FindApackWithFunction(installedPkgs[0], "postinstall").Return(apackStruct1, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct1, "postinstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)

		// pkg2 is non-archive - skipped internally, FindApackWithFunction NOT called

		// pkg3 has postinstall
		localApackMock.EXPECT().FindApackWithFunction(installedPkgs[2], "postinstall").Return(apackStruct3, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct3, "postinstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)

		results := localCore.executeHooks(installedPkgs, "postinstall")
		assert.Len(t, results, 2) // Only archive packages with postinstall
		assert.True(t, results[0].Success)
		assert.True(t, results[1].Success)
	})
}

func TestRunPostInstall(t *testing.T) {
	t.Run("success with version specified", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
		localPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path",
			},
		}

		apackStruct := &metadata.ApackStruct{
			Id: "test-pkg",
			Function: map[string]metadata.ApackFunction{
				"postinstall": {Cmd: "echo 'postinstall'"},
			},
			ApackFileName: "/test/path/apack.json",
		}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)
		localApackMock.EXPECT().FindApackWithFunction(localPkgs[0], "postinstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "postinstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)

		args := Args{"ref": "test-pkg/1.0.0"}
		_, err := localCore.RunPostInstall(args)
		assert.NoError(t, err)
	})

	t.Run("success with latest version", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
		localPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path1",
			},
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "2.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path2",
			},
		}

		apackStruct := &metadata.ApackStruct{
			Id: "test-pkg",
			Function: map[string]metadata.ApackFunction{
				"postinstall": {Cmd: "echo 'postinstall'"},
			},
			ApackFileName: "/test/path2/apack.json",
		}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)
		localApackMock.EXPECT().FindApackWithFunction(localPkgs[1], "postinstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "postinstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)

		args := Args{"ref": "test-pkg"}
		_, err := localCore.RunPostInstall(args)
		assert.NoError(t, err)
	})

	t.Run("missing ref argument", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)

		args := Args{}
		result, err := localCore.RunPostInstall(args)
		assert.Error(t, err)
		assert.Empty(t, result)
		assert.Contains(t, err.Error(), "package reference (ref) is required")
	})

	t.Run("invalid ref format", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)

		args := Args{"ref": "invalid/ref/format"}
		result, err := localCore.RunPostInstall(args)
		assert.Error(t, err)
		assert.Empty(t, result)
		assert.Contains(t, err.Error(), "invalid package reference")
	})

	t.Run("package not found", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)

		localPkgs := []metadata.LocalPackage{}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)

		args := Args{"ref": "missing-pkg"}
		result, err := localCore.RunPostInstall(args)
		assert.Error(t, err)
		assert.Empty(t, result)
		assert.Contains(t, err.Error(), "not found in installed packages")
	})

	t.Run("package not archive type", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)

		localPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.P2Engine,
				},
				Path: "/test/path",
			},
		}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)

		args := Args{"ref": "test-pkg/1.0.0"}
		_, err := localCore.RunPostInstall(args)
		assert.Error(t, err)
		// The error will be about package not found because we filter for archive packages first
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("no postinstall function found", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
		localPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg2",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path2",
			},
		}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)
		localApackMock.EXPECT().FindApackWithFunction(localPkgs[0], "postinstall").Return(nil, false)

		args := Args{"ref": "test-pkg2/1.0.0"}
		_, err := localCore.RunPostInstall(args)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "does not have a postinstall function")
	})

	t.Run("postinstall execution error", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
		localPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path",
			},
		}

		apackStruct := &metadata.ApackStruct{
			Id: "test-pkg",
			Function: map[string]metadata.ApackFunction{
				"postinstall": {Cmd: "echo 'postinstall'"},
			},
			ApackFileName: "/test/path/apack.json",
		}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)
		localApackMock.EXPECT().FindApackWithFunction(localPkgs[0], "postinstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "postinstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: "error"}, errors.New("execution failed"))

		args := Args{"ref": "test-pkg/1.0.0"}
		_, err := localCore.RunPostInstall(args)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "postinstall hook failed")
	})

	t.Run("ReadLocals error", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)

		localUtilAPI.EXPECT().ReadLocals().Return(nil, errors.New("read error"))

		args := Args{"ref": "test-pkg"}
		result, err := localCore.RunPostInstall(args)
		assert.Error(t, err)
		assert.Empty(t, result)
		assert.Contains(t, err.Error(), "failed to read installed packages")
	})
}
