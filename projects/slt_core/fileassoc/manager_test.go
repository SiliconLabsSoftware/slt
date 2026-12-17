/*******************************************************************************
 * @file
 * @brief Tests reconciliation of desired file associations with recorded package state.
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

//Package fileassoc implementation
package fileassoc

import (
	"errors"
	"fmt"
	"testing"

	"slt/slt_core/metadata"
	mock_apack "slt/slt_libs/mocks/apack"
	mock_util "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeRegistrar records the calls the manager makes.
type fakeRegistrar struct {
	registered      []registration
	unregistered    []metadata.FileAssociationRecord
	failRegister    map[string]error
	failUnregister  map[string]error
	registerCounter int
}

func (f *fakeRegistrar) Register(req registration) (metadata.FileAssociationRecord, error) {
	if err := f.failRegister[req.Spec.Extension]; err != nil {
		return metadata.FileAssociationRecord{}, err
	}
	f.registered = append(f.registered, req)
	f.registerCounter++
	return metadata.FileAssociationRecord{
		Extension: req.Spec.Extension,
		ExePath:   req.ExePath,
		OwnerId:   fmt.Sprintf("owner-%s-%s", req.PackageId, req.Spec.Extension),
	}, nil
}

func (f *fakeRegistrar) Unregister(rec metadata.FileAssociationRecord) error {
	if err := f.failUnregister[rec.Extension]; err != nil {
		return err
	}
	f.unregistered = append(f.unregistered, rec)
	return nil
}

// fixture wires a manager to a mock apack API whose per-version content is
// described by declared (key: "id/version").
type fixture struct {
	mgr      *FileAssocManager
	reg      *fakeRegistrar
	util     *mock_util.MockUtilAPI
	declared map[string][]metadata.ApackAssociation
	scanErr  map[string]error
	noExe    map[string]bool
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	t.Setenv("SLT_CI", "")
	ctrl := gomock.NewController(t)
	f := &fixture{
		reg:      &fakeRegistrar{},
		util:     mock_util.NewMockUtilAPI(ctrl),
		declared: map[string][]metadata.ApackAssociation{},
		scanErr:  map[string]error{},
		noExe:    map[string]bool{},
	}
	apackMock := mock_apack.NewMockApackAPI(ctrl)
	apackMock.EXPECT().ScanPackageApacks(gomock.Any()).AnyTimes().DoAndReturn(
		func(pkg metadata.LocalPackage) ([]metadata.ApackStruct, error) {
			key := pkg.Id + "/" + pkg.Version
			if err := f.scanErr[key]; err != nil {
				return nil, err
			}
			assocs, ok := f.declared[key]
			if !ok {
				return nil, nil
			}
			return []metadata.ApackStruct{{
				Id:    pkg.Id,
				Label: "Label " + pkg.Id,
				Executable: map[string]metadata.ApackExecutable{
					"radioconf:win32.x86_64": {Exe: "radioconf.exe"},
					"viewer:win32.x86_64":    {Exe: "viewer.exe"},
				},
				Association:    assocs,
				PackageId:      pkg.Id,
				PackageVersion: pkg.Version,
			}}, nil
		})
	apackMock.EXPECT().PrepareExe(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(exeName string, apack *metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
			if f.noExe[apack.PackageId+"/"+apack.PackageVersion] {
				return nil, fmt.Errorf("executable for %s not found", exeName)
			}
			return &metadata.ApackExecutableData{Path: "/pkg/" + apack.PackageVersion + "/" + exeName}, nil
		})
	f.mgr = &FileAssocManager{apack: apackMock, util: f.util, reg: f.reg}
	return f
}

func archivePkg(id, version string) metadata.LocalPackage {
	return metadata.LocalPackage{
		Package: metadata.Package{Id: id, Version: version, InstallerType: metadata.ArchiveEngine},
		Path:    "/install/" + id + "/" + version,
	}
}

func radioAssoc(ext string) metadata.ApackAssociation {
	return metadata.ApackAssociation{Executable: "radioconf", Extension: ext}
}

func extensions(records []metadata.FileAssociationRecord) []string {
	var out []string
	for _, r := range records {
		out = append(out, r.Extension)
	}
	return out
}

func TestUpdateInstalledRegistersAndRecords(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf"), radioAssoc(".rconf")}
	installed := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, nil))

	require.Len(t, f.reg.registered, 2)
	assert.Equal(t, "/pkg/1.0.0/radioconf", f.reg.registered[0].ExePath)
	assert.Equal(t, "Label radioconf", f.reg.registered[0].Label)
	assert.Equal(t, []string{".radioconf", ".rconf"}, extensions(installed[0].FileAssociations))
	assert.Empty(t, f.reg.unregistered)
}

func TestUpdateInstalledSkipsPackagesWithoutDeclarations(t *testing.T) {
	f := newFixture(t)
	installed := []metadata.LocalPackage{archivePkg("plain", "1.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, nil))
	assert.Empty(t, f.reg.registered)
	assert.Empty(t, installed[0].FileAssociations)
}

func TestUpdateInstalledSkipsNonArchiveAndPathless(t *testing.T) {
	f := newFixture(t)
	f.declared["conan/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".a")}
	f.declared["nopath/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".b")}
	conan := archivePkg("conan", "1.0.0")
	conan.InstallerType = metadata.ConanEngine
	noPath := archivePkg("nopath", "1.0.0")
	noPath.Path = ""

	require.NoError(t, f.mgr.UpdateInstalled([]metadata.LocalPackage{conan, noPath}, nil))
	assert.Empty(t, f.reg.registered)
}

func TestUpdateInstalledSkippedInCI(t *testing.T) {
	f := newFixture(t)
	t.Setenv("SLT_CI", "true")
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	installed := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, nil))
	require.NoError(t, f.mgr.RemoveAndUpdate([]string{"radioconf/1.0.0"}, installed))
	require.NoError(t, f.mgr.Reconcile(installed, installed))
	assert.Empty(t, f.reg.registered)
	assert.Empty(t, f.reg.unregistered)
}

func TestUpdateInstalledSameVersionDoesNotReapply(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".other")}
	existing := archivePkg("radioconf", "1.0.0")
	existing.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "old-owner"}}
	locals := []metadata.LocalPackage{existing}
	installed := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, locals))

	assert.Empty(t, f.reg.registered)
	assert.Empty(t, f.reg.unregistered)
	assert.Equal(t, []string{".radioconf"}, extensions(locals[0].FileAssociations))
	assert.Equal(t, locals[0].FileAssociations, installed[0].FileAssociations)
}

func TestUpdateInstalledNewVersionTakesOverFromOld(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/2.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	old := archivePkg("radioconf", "1.0.0")
	old.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-v1"}}
	locals := []metadata.LocalPackage{old}
	installed := []metadata.LocalPackage{archivePkg("radioconf", "2.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, locals))

	assert.Equal(t, "owner-v1", f.reg.unregistered[0].OwnerId)
	assert.Empty(t, locals[0].FileAssociations)
	require.Len(t, installed[0].FileAssociations, 1)
	assert.Equal(t, "/pkg/2.0.0/radioconf", installed[0].FileAssociations[0].ExePath)
}

func TestUpdateInstalledNewVersionWithoutDeclarationReleasesOld(t *testing.T) {
	f := newFixture(t)
	old := archivePkg("radioconf", "1.0.0")
	old.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-v1"}}
	locals := []metadata.LocalPackage{old}
	installed := []metadata.LocalPackage{archivePkg("radioconf", "2.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, locals))
	assert.Len(t, f.reg.unregistered, 1)
	assert.Empty(t, f.reg.registered)
}

func TestUpdateInstalledOlderVersionDoesNotOwn(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	newer := archivePkg("radioconf", "2.0.0")
	newer.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-v2"}}
	locals := []metadata.LocalPackage{newer}
	installed := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, locals))

	assert.Empty(t, f.reg.registered)
	assert.Empty(t, f.reg.unregistered)
	assert.Len(t, locals[0].FileAssociations, 1)
	assert.Empty(t, installed[0].FileAssociations)
}

func TestUpdateInstalledIgnoresInvalidAndUnavailableDeclarations(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{
		{Executable: "radioconf", Extension: "no-dot"},
		{Executable: "missing", Extension: ".unknownexe"},
		{Executable: "viewer", Extension: ".view"},
		radioAssoc(".view"), // duplicate extension: first declaration wins
		{Executable: "radioconf", Extension: ".TXT"},
		radioAssoc(".txt"), // same extension, different case: also a duplicate
		radioAssoc(".ok"),
	}
	installed := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, nil))
	assert.Equal(t, []string{".view", ".txt", ".ok"}, extensions(installed[0].FileAssociations))
	assert.Equal(t, "/pkg/1.0.0/viewer", f.reg.registered[0].ExePath)
}

func TestUpdateInstalledExecutableNotAvailableOnPlatform(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	f.noExe["radioconf/1.0.0"] = true
	installed := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, nil))
	assert.Empty(t, f.reg.registered)
}

func TestUpdateInstalledScanErrorIsNotFatal(t *testing.T) {
	f := newFixture(t)
	f.scanErr["radioconf/1.0.0"] = errors.New("no apack")
	installed := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0")}

	require.NoError(t, f.mgr.UpdateInstalled(installed, nil))
	assert.Empty(t, f.reg.registered)
}

func TestUpdateInstalledRegisterFailureIsReportedPerExtension(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".bad"), radioAssoc(".good")}
	f.reg.failRegister = map[string]error{".bad": errors.New("registry denied")}
	installed := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0")}

	err := f.mgr.UpdateInstalled(installed, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "registry denied")
	assert.Contains(t, err.Error(), ".bad")
	assert.Equal(t, []string{".good"}, extensions(installed[0].FileAssociations))
}

func TestUpdateInstalledKeepsRecordWhenOldRemovalFails(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/2.0.0"] = []metadata.ApackAssociation{radioAssoc(".other")}
	old := archivePkg("radioconf", "1.0.0")
	old.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-v1"}}
	locals := []metadata.LocalPackage{old}
	f.reg.failUnregister = map[string]error{".radioconf": errors.New("locked")}
	installed := []metadata.LocalPackage{archivePkg("radioconf", "2.0.0")}

	err := f.mgr.UpdateInstalled(installed, locals)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "locked")
	assert.Len(t, locals[0].FileAssociations, 1, "failed removals stay recorded for a retry")
	assert.Equal(t, []string{".other"}, extensions(installed[0].FileAssociations))
}

func TestRemoveAndUpdateRetargetsToPreviousVersion(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	f.declared["radioconf/2.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	v1 := archivePkg("radioconf", "1.0.0")
	v2 := archivePkg("radioconf", "2.0.0")
	v2.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-v2"}}
	locals := []metadata.LocalPackage{v1, v2}
	f.util.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)

	require.NoError(t, f.mgr.RemoveAndUpdate([]string{"radioconf/2.0.0"}, locals))

	assert.Equal(t, "owner-v2", f.reg.unregistered[0].OwnerId)
	require.Len(t, f.reg.registered, 1)
	assert.Equal(t, "/pkg/1.0.0/radioconf", f.reg.registered[0].ExePath)
	assert.Equal(t, []string{".radioconf"}, extensions(locals[0].FileAssociations))
	assert.Empty(t, locals[1].FileAssociations)
}

func TestRemoveAndUpdateOnlyVersionJustUnregisters(t *testing.T) {
	f := newFixture(t)
	only := archivePkg("radioconf", "1.0.0")
	only.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-v1"}}
	locals := []metadata.LocalPackage{only}

	require.NoError(t, f.mgr.RemoveAndUpdate([]string{"radioconf/1.0.0"}, locals))
	assert.Len(t, f.reg.unregistered, 1)
	assert.Empty(t, f.reg.registered)
}

func TestRemoveAndUpdateOlderVersionLeavesLatestAlone(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	v1 := archivePkg("radioconf", "1.0.0")
	v2 := archivePkg("radioconf", "2.0.0")
	v2.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-v2"}}
	locals := []metadata.LocalPackage{v1, v2}

	require.NoError(t, f.mgr.RemoveAndUpdate([]string{"radioconf/1.0.0"}, locals))
	assert.Empty(t, f.reg.unregistered)
	assert.Empty(t, f.reg.registered)
	assert.Len(t, locals[1].FileAssociations, 1)
}

func TestRemoveAndUpdateDoesNotRetargetToVersionBeingRemoved(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	f.declared["radioconf/2.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	v1 := archivePkg("radioconf", "1.0.0")
	v2 := archivePkg("radioconf", "2.0.0")
	v2.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-v2"}}
	locals := []metadata.LocalPackage{v1, v2}

	require.NoError(t, f.mgr.RemoveAndUpdate([]string{"radioconf/2.0.0", "radioconf/1.0.0"}, locals))
	assert.Len(t, f.reg.unregistered, 1)
	assert.Empty(t, f.reg.registered)
}

func TestRemoveAndUpdateUnknownRefAndNonArchive(t *testing.T) {
	f := newFixture(t)
	conan := archivePkg("conan", "1.0.0")
	conan.InstallerType = metadata.ConanEngine
	conan.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".x", OwnerId: "o"}}
	locals := []metadata.LocalPackage{conan}

	require.NoError(t, f.mgr.RemoveAndUpdate([]string{"unknown/9.9.9", "conan/1.0.0"}, locals))
	assert.Empty(t, f.reg.unregistered)
}

func TestRemoveAndUpdateReportsSaveError(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	locals := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0"), archivePkg("radioconf", "2.0.0")}
	f.util.EXPECT().SaveLocals(gomock.Any()).Return(errors.New("disk full"))

	err := f.mgr.RemoveAndUpdate([]string{"radioconf/2.0.0"}, locals)
	assert.ErrorContains(t, err, "disk full")
}

func TestReconcileMovesAssociationsBetweenInstallations(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	previous := archivePkg("radioconf", "1.0.0")
	previous.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-prev"}}
	active := archivePkg("radioconf", "1.0.0")
	active.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "stale"}}
	previousPkgs := []metadata.LocalPackage{previous}
	activePkgs := []metadata.LocalPackage{active}
	f.util.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)

	require.NoError(t, f.mgr.Reconcile(previousPkgs, activePkgs))

	require.Len(t, f.reg.unregistered, 1)
	assert.Equal(t, "owner-prev", f.reg.unregistered[0].OwnerId)
	require.Len(t, f.reg.registered, 1)
	require.Len(t, activePkgs[0].FileAssociations, 1)
	assert.Equal(t, "owner-radioconf-.radioconf", activePkgs[0].FileAssociations[0].OwnerId)
}

func TestReconcileOnlyLatestVersionOwns(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	f.declared["radioconf/2.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	activePkgs := []metadata.LocalPackage{archivePkg("radioconf", "1.0.0"), archivePkg("radioconf", "2.0.0")}
	f.util.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)

	require.NoError(t, f.mgr.Reconcile(nil, activePkgs))
	require.Len(t, f.reg.registered, 1)
	assert.Equal(t, "/pkg/2.0.0/radioconf", f.reg.registered[0].ExePath)
	assert.Empty(t, activePkgs[0].FileAssociations)
}

func TestReconcileWithNothingToDoDoesNotSave(t *testing.T) {
	f := newFixture(t)
	require.NoError(t, f.mgr.Reconcile(
		[]metadata.LocalPackage{archivePkg("a", "1.0.0")},
		[]metadata.LocalPackage{archivePkg("b", "1.0.0")}))
	assert.Empty(t, f.reg.registered)
	assert.Empty(t, f.reg.unregistered)
}

func TestReconcileReportsErrors(t *testing.T) {
	f := newFixture(t)
	f.declared["radioconf/1.0.0"] = []metadata.ApackAssociation{radioAssoc(".radioconf")}
	previous := archivePkg("old", "1.0.0")
	previous.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".old", OwnerId: "o"}}
	f.reg.failUnregister = map[string]error{".old": errors.New("cannot remove")}
	f.reg.failRegister = map[string]error{".radioconf": errors.New("cannot register")}
	f.util.EXPECT().SaveLocals(gomock.Any()).Return(nil)

	err := f.mgr.Reconcile([]metadata.LocalPackage{previous}, []metadata.LocalPackage{archivePkg("radioconf", "1.0.0")})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot remove")
	assert.Contains(t, err.Error(), "cannot register")
}

func TestNewFileAssocManagerAPI(t *testing.T) {
	ctrl := gomock.NewController(t)
	mgr := NewFileAssocManagerAPI(mock_apack.NewMockApackAPI(ctrl), mock_util.NewMockUtilAPI(ctrl))
	assert.NotNil(t, mgr)
}

func TestNewRegistrarSelection(t *testing.T) {
	_, unsupported := newRegistrar("plan9").(unsupportedRegistrar)
	assert.True(t, unsupported)
	_, err := newRegistrar("plan9").Register(registration{})
	assert.Error(t, err)
	assert.NoError(t, newRegistrar("plan9").Unregister(metadata.FileAssociationRecord{}))
	assert.IsType(t, &linuxRegistrar{}, newRegistrar("linux"))
	assert.IsType(t, &darwinRegistrar{}, newRegistrar("darwin"))
	assert.NotNil(t, newRegistrar("windows"))
}

func TestDesiredAssociationFallsBackToPackageIdLabel(t *testing.T) {
	f := newFixture(t)
	pkg := archivePkg("radioconf", "1.0.0")
	apack := &metadata.ApackStruct{
		Executable: map[string]metadata.ApackExecutable{"radioconf": {Exe: "radioconf.exe"}},
	}

	reg, ok := f.mgr.desiredAssociation(&pkg, apack, radioAssoc(".radioconf"), map[string]string{})

	require.True(t, ok)
	assert.Equal(t, "radioconf", reg.Label)
}

func TestRemoveAndUpdateDoesNotApplyWhenPreviousVersionHasNoAssociations(t *testing.T) {
	f := newFixture(t)
	previous := archivePkg("radioconf", "1.0.0")
	latest := archivePkg("radioconf", "2.0.0")
	latest.FileAssociations = []metadata.FileAssociationRecord{{Extension: ".radioconf", OwnerId: "owner-v2"}}
	locals := []metadata.LocalPackage{previous, latest}

	require.NoError(t, f.mgr.RemoveAndUpdate([]string{"radioconf/2.0.0"}, locals))

	assert.Len(t, f.reg.unregistered, 1)
	assert.Empty(t, f.reg.registered)
}
