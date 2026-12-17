/*******************************************************************************
 * @file
 * @brief Tests reconciliation of file associations during package changes.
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

//Package commands implementation
package commands

import (
	"errors"
	"testing"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/installations"
	mock_fileassoc "slt/slt_libs/mocks/core/fileassoc"
	mock_shortcuts "slt/slt_libs/mocks/core/shortcuts"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fileAssocTestPkgs() []metadata.LocalPackage {
	return []metadata.LocalPackage{{
		Package: metadata.Package{Id: "radioconf", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		Path:    "/install/radioconf",
	}}
}

func TestFileAssocHelpersAreNoopsWithoutManager(t *testing.T) {
	core := &Core{progressInfo: &metadata.ProgressInfo{}}
	pkgs := fileAssocTestPkgs()

	assert.NoError(t, core.fileAssocUpdateInstalled(pkgs, nil))
	assert.NoError(t, core.fileAssocRemoveAndUpdate([]string{"radioconf/1.0.0"}, pkgs))
	assert.NoError(t, core.fileAssocReconcile(pkgs, pkgs))
}

func TestJoinFirstOrBoth(t *testing.T) {
	first := errors.New("first")
	second := errors.New("second")
	assert.NoError(t, joinFirstOrBoth(nil, nil))
	assert.Same(t, first, joinFirstOrBoth(first, nil))
	assert.Same(t, second, joinFirstOrBoth(nil, second))
	both := joinFirstOrBoth(first, second)
	assert.ErrorIs(t, both, first)
	assert.ErrorIs(t, both, second)
}

func TestDoPostInstallRegistersFileAssociations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	installed := fileAssocTestPkgs()
	locals := []metadata.LocalPackage{{Package: metadata.Package{Id: "other", Version: "1.0.0"}}}

	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().UpdateInstalledShortcuts(installed, locals).Return(nil)
	assocMock := mock_fileassoc.NewMockFileAssocManagerAPI(ctrl)
	assocMock.EXPECT().UpdateInstalled(installed, locals).Return(nil)

	core := Core{shortcutsManager: shortcutsMock, fileAssocManager: assocMock, progressInfo: &metadata.ProgressInfo{}}
	assert.NoError(t, core.doPostInstall(installed, locals))
}

func TestDoPostInstallReportsFileAssociationFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().UpdateInstalledShortcuts(gomock.Any(), gomock.Any()).Return(nil)
	assocMock := mock_fileassoc.NewMockFileAssocManagerAPI(ctrl)
	assocMock.EXPECT().UpdateInstalled(gomock.Any(), gomock.Any()).Return(errors.New("assoc failure"))

	core := Core{shortcutsManager: shortcutsMock, fileAssocManager: assocMock, progressInfo: &metadata.ProgressInfo{}}
	err := core.doPostInstall(fileAssocTestPkgs(), nil)
	assert.ErrorContains(t, err, "assoc failure")
}

func TestDoPostInstallReportsShortcutAndFileAssociationFailures(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().UpdateInstalledShortcuts(gomock.Any(), gomock.Any()).Return(errors.New("shortcut failure"))
	assocMock := mock_fileassoc.NewMockFileAssocManagerAPI(ctrl)
	assocMock.EXPECT().UpdateInstalled(gomock.Any(), gomock.Any()).Return(errors.New("assoc failure"))

	core := Core{shortcutsManager: shortcutsMock, fileAssocManager: assocMock, progressInfo: &metadata.ProgressInfo{}}
	err := core.doPostInstall(fileAssocTestPkgs(), nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "shortcut failure")
	assert.Contains(t, err.Error(), "assoc failure")
}

func TestDoUninstallRemovesFileAssociations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	locals := fileAssocTestPkgs()

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().AnyTimes().Return("/slt")
	engineAPI := mockEnginesapi.NewMockEngineAPI(ctrl)
	engineAPI.EXPECT().UninstallPackages(gomock.Any()).Return(nil, nil)
	engineManager := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManager.EXPECT().GetEngines("conan", nil).AnyTimes().Return([]enginesapi.EngineInfo{{API: engineAPI, Name: "conan"}}, nil)
	assocMock := mock_fileassoc.NewMockFileAssocManagerAPI(ctrl)
	assocMock.EXPECT().RemoveAndUpdate([]string{"radioconf/1.0.0"}, gomock.Any()).Return(errors.New("assoc failure"))

	core := &Core{
		util:             utilMock,
		engineManager:    engineManager,
		shortcutsManager: stubShortcutsManager{},
		fileAssocManager: assocMock,
		progressInfo:     &metadata.ProgressInfo{},
	}
	result, err := core.doUninstall(uninstallParams{
		localPkgs:    locals,
		pkgsByEngine: map[string][]string{"conan": {"radioconf/1.0.0"}},
	})
	require.NoError(t, err)
	assert.Contains(t, result, "assoc failure", "failures surface as uninstall issues")
}

func TestInstallationSetReconcilesFileAssociations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	previous := fileAssocTestPkgs()
	active := []metadata.LocalPackage{{Package: metadata.Package{Id: "active", Version: "1.0.0"}}}

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().Return(active, nil)
	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().ReconcileInstallationShortcuts(previous, active).Return(nil)
	assocMock := mock_fileassoc.NewMockFileAssocManagerAPI(ctrl)
	assocMock.EXPECT().Reconcile(previous, active).Return(errors.New("assoc failure"))

	core := &Core{util: utilMock, shortcutsManager: shortcutsMock, fileAssocManager: assocMock}
	state := &installationSetState{
		previousSltDir: "/old",
		previousPkgs:   previous,
		target:         installations.Target{Path: "/new"},
	}
	err := core.reconcileInstallationSetShortcuts(state)
	assert.ErrorContains(t, err, "reconcile installation file associations")
	assert.ErrorContains(t, err, "assoc failure")
}

func TestInstallationSetSamePathSkipsFileAssociations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assocMock := mock_fileassoc.NewMockFileAssocManagerAPI(ctrl) // no calls expected
	core := &Core{fileAssocManager: assocMock}
	state := &installationSetState{previousSltDir: "/same", target: installations.Target{Path: "/same"}}
	assert.NoError(t, core.reconcileInstallationSetShortcuts(state))
}

func TestInstallationDeleteReconcilesFileAssociations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	target := fileAssocTestPkgs()
	active := []metadata.LocalPackage{{Package: metadata.Package{Id: "active", Version: "1.0.0"}}}

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().Return(active, nil)
	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().ReconcileInstallationShortcuts(target, active).Return(errors.New("shortcut failure"))
	assocMock := mock_fileassoc.NewMockFileAssocManagerAPI(ctrl)
	assocMock.EXPECT().Reconcile(target, active).Return(errors.New("assoc failure"))

	core := &Core{util: utilMock, shortcutsManager: shortcutsMock, fileAssocManager: assocMock}
	err := core.reconcileInstallationDeleteShortcuts(&installationDeleteState{targetPkgs: target, activeChanged: true})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reconcile installation shortcuts")
	assert.Contains(t, err.Error(), "reconcile installation file associations")
}

func TestInstallationDeleteNonActiveSkipsFileAssociations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assocMock := mock_fileassoc.NewMockFileAssocManagerAPI(ctrl) // no calls expected
	core := &Core{fileAssocManager: assocMock}
	assert.NoError(t, core.reconcileInstallationDeleteShortcuts(&installationDeleteState{}))
}
