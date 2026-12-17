/*******************************************************************************
 * @file
 * @brief Tests execution of archive package preuninstall hooks.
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
	mockApack "slt/slt_libs/mocks/apack"
	mockAssets "slt/slt_libs/mocks/assets"
	mockUtil "slt/slt_libs/mocks/util"
)

func TestExecutePreUninstallHooks(t *testing.T) {
	t.Run("archive package with preuninstall", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		pkgsToUninstall := []metadata.LocalPackage{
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
				"preuninstall": {Cmd: "echo 'preuninstall'"},
			},
			ApackFileName: "/test/path/apack.json",
		}

		localApackMock.EXPECT().FindApackWithFunction(pkgsToUninstall[0], "preuninstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "preuninstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)

		localCore.executeHooks(pkgsToUninstall, "preuninstall")
	})

	t.Run("non-archive package skipped", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		pkgsToUninstall := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.P2Engine,
				},
				Path: "/test/path",
			},
		}

		results := localCore.executeHooks(pkgsToUninstall, "preuninstall")
		assert.Empty(t, results)
	})

	t.Run("package without preuninstall function", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		pkgsToUninstall := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path",
			},
		}

		localApackMock.EXPECT().FindApackWithFunction(pkgsToUninstall[0], "preuninstall").Return(nil, false)

		localCore.executeHooks(pkgsToUninstall, "preuninstall")
	})

	t.Run("preuninstall execution error", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		pkgsToUninstall := []metadata.LocalPackage{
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
				"preuninstall": {Cmd: "echo 'preuninstall'"},
			},
			ApackFileName: "/test/path/apack.json",
		}

		localApackMock.EXPECT().FindApackWithFunction(pkgsToUninstall[0], "preuninstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "preuninstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: "error"}, errors.New("execution failed"))

		localCore.executeHooks(pkgsToUninstall, "preuninstall")
	})

	t.Run("multiple packages", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		pkgsToUninstall := []metadata.LocalPackage{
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
					InstallerType: metadata.P2Engine,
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
			Function:      map[string]metadata.ApackFunction{"preuninstall": {Cmd: "echo 'preuninstall'"}},
		}
		apackStruct3 := &metadata.ApackStruct{
			Id:            "pkg3",
			ApackFileName: "/test/path3/apack.json",
			Function:      map[string]metadata.ApackFunction{"preuninstall": {Cmd: "echo 'preuninstall'"}},
		}

		localApackMock.EXPECT().FindApackWithFunction(pkgsToUninstall[0], "preuninstall").Return(apackStruct1, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct1, "preuninstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)
		localApackMock.EXPECT().FindApackWithFunction(pkgsToUninstall[2], "preuninstall").Return(apackStruct3, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct3, "preuninstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)

		results := localCore.executeHooks(pkgsToUninstall, "preuninstall")
		assert.Len(t, results, 2)
		assert.True(t, results[0].Success)
		assert.True(t, results[1].Success)
	})
}

func TestRunPreUninstall(t *testing.T) {
	t.Run("success with version specified", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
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
				"preuninstall": {Cmd: "echo 'preuninstall'"},
			},
			ApackFileName: "/test/path/apack.json",
		}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)
		localApackMock.EXPECT().FindApackWithFunction(localPkgs[0], "preuninstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "preuninstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)

		args := Args{"ref": "test-pkg/1.0.0"}
		_, err := localCore.RunPreUninstall(args)
		assert.NoError(t, err)
	})

	t.Run("success with latest version", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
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
				"preuninstall": {Cmd: "echo 'preuninstall'"},
			},
			ApackFileName: "/test/path2/apack.json",
		}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)
		localApackMock.EXPECT().FindApackWithFunction(localPkgs[1], "preuninstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "preuninstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "success", Stderr: ""}, nil)

		args := Args{"ref": "test-pkg"}
		_, err := localCore.RunPreUninstall(args)
		assert.NoError(t, err)
	})

	t.Run("missing ref argument", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)

		args := Args{}
		result, err := localCore.RunPreUninstall(args)
		assert.Error(t, err)
		assert.Empty(t, result)
		assert.Contains(t, err.Error(), "package reference (ref) is required")
	})

	t.Run("invalid ref format", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)

		args := Args{"ref": "invalid/ref/format"}
		result, err := localCore.RunPreUninstall(args)
		assert.Error(t, err)
		assert.Empty(t, result)
		assert.Contains(t, err.Error(), "invalid package reference")
	})

	t.Run("package not found", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)

		localPkgs := []metadata.LocalPackage{}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)

		args := Args{"ref": "missing-pkg"}
		result, err := localCore.RunPreUninstall(args)
		assert.Error(t, err)
		assert.Empty(t, result)
		assert.Contains(t, err.Error(), "not found in installed packages")
	})

	t.Run("no preuninstall function found", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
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
		localApackMock.EXPECT().FindApackWithFunction(localPkgs[0], "preuninstall").Return(nil, false)

		args := Args{"ref": "test-pkg2/1.0.0"}
		_, err := localCore.RunPreUninstall(args)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "does not have a preuninstall function")
	})

	t.Run("preuninstall execution error", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)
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
				"preuninstall": {Cmd: "echo 'preuninstall'"},
			},
			ApackFileName: "/test/path/apack.json",
		}

		localUtilAPI.EXPECT().ReadLocals().Return(localPkgs, nil)
		localApackMock.EXPECT().FindApackWithFunction(localPkgs[0], "preuninstall").Return(apackStruct, true)
		localApackMock.EXPECT().RunApackFunc(apackStruct, "preuninstall", nil).Return(&metadata.ApackExecutionResults{Stdout: "", Stderr: "error"}, errors.New("execution failed"))

		args := Args{"ref": "test-pkg/1.0.0"}
		_, err := localCore.RunPreUninstall(args)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "preuninstall hook failed")
	})

	t.Run("ReadLocals error", func(t *testing.T) {
		localCtrl := gomock.NewController(t)
		defer localCtrl.Finish()

		localSystemMock := mockUtil.NewMockSystemAPI(localCtrl)
		localAssetsMock := mockAssets.NewMockAssetsAPI(localCtrl)
		localApackMock := mockApack.NewMockApackAPI(localCtrl)
		localUtilAPI := mockUtil.NewMockUtilAPI(localCtrl)
		localCore := NewCoreExt(localAssetsMock, localSystemMock, enginesmanager.NewEngineManagerAPI(), localUtilAPI, localApackMock)

		localUtilAPI.EXPECT().ReadLocals().Return(nil, errors.New("read error"))

		args := Args{"ref": "test-pkg"}
		result, err := localCore.RunPreUninstall(args)
		assert.Error(t, err)
		assert.Empty(t, result)
		assert.Contains(t, err.Error(), "failed to read installed packages")
	})
}
