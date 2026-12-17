/*******************************************************************************
 * @file
 * @brief Tests synchronized reading and writing of local package metadata.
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

//Package util implementation
package util

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"slt/slt_core/metadata"
	mock_util "slt/slt_libs/mocks/util"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gopkg.in/ini.v1"
	slttestlib "slt/slt_test_lib"
)

func TestWriteReadLocals(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	api = NewUtilAPIExt(wingMock, NewSystemAPI())

	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)

	api.ResetConfig()

	pkgsOri := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkgA",
				Version:       "1.2.3",
				InstallerType: "archive",
				Description:   "descr-1",
				Hidden:        true,
			},
			Path: "path-1",
		},
		{
			Package: metadata.Package{
				Id:            "pkgB",
				Version:       "2.1.3",
				InstallerType: "conan",
				Description:   "descr-1",
				Hidden:        false,
			},
			Path: "path-2",
		},
	}
	err := api.SaveLocals(pkgsOri)
	assert.Nil(t, err)

	pkgs, err := api.ReadLocals()
	assert.Equal(t, 2, len(pkgs))
	assert.Equal(t, "pkgA", pkgs[0].Id)

	for _, pkgOri := range pkgsOri {
		idx := slices.IndexFunc(pkgs, func(p metadata.LocalPackage) bool { return p.Id == pkgOri.Id })
		assert.True(t, idx >= 0)
		assert.Equal(t, pkgOri.Version, pkgs[idx].Version)
		assert.Equal(t, pkgOri.Path, pkgs[idx].Path)
		assert.Equal(t, pkgOri.InstallerType, pkgs[idx].InstallerType)
		assert.Equal(t, pkgOri.Description, pkgs[idx].Description)
		assert.Equal(t, pkgOri.Hidden, pkgs[idx].Hidden)
	}

	setTestMode(false)
	defer func() {
		setTestMode(true)
	}()
	err = api.SaveLocals(pkgsOri)
	assert.Nil(t, err)

	pkgs, err = api.ReadLocals()
	assert.Equal(t, 0, len(pkgs))
}

func TestReadLocalsErrorOSIsNotExist(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)
	pkgs, err := api.ReadLocals()
	assert.Nil(t, err)
	assert.True(t, len(pkgs) == 0)
}

func TestReadLocalsErrorOSReadFile(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(nil, errors.New("OSReadFile error"))
	_, err := api.ReadLocals()
	assert.Contains(t, err.Error(), "OSReadFile error")
}

func TestReadLocalsMarshallError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("I'm wrong JSON string...."), nil)
	_, err := api.ReadLocals()
	assert.True(t, strings.Contains(err.Error(), "parsing error"), err.Error())
}

func TestGetDistro(t *testing.T) {
	// Use a local file fixture — do not require live artifactory/VPN.
	localDistroFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "local_distro.json")
	fileURL := &url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(localDistroFile),
	}
	var api UtilAPI = NewUtilAPI()
	err := api.UpdateSettings(map[string]string{
		"distroUri": fileURL.String(),
	})
	if err != nil {
		t.Fatal(err)
	}

	distro, err := api.GetDistro()

	assert.Nil(t, err)
	assert.NotNil(t, distro, "distro info shall be retrieved")
	if distro != nil {
		assert.True(t, len(distro.Sites) > 0, "Distro shall have sites")
	}

	err = api.UpdateSettings(map[string]string{
		"distroUri": "",
	})
	if err != nil {
		t.Fatal(err)
	}

	distro, err = api.GetDistro()

	assert.Nil(t, err)
	assert.Nil(t, distro)
}

func TestGetDistroFromFile(t *testing.T) {
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	cfgTest, err := ini.Load(iniFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	localDistroFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "local_distro.json")
	fileURL := &url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(localDistroFile),
	}
	sltConfigCopy := sltConfig
	defer func(copy *ini.File) {
		sltConfig = copy
	}(sltConfigCopy)
	sltConfig = cfgTest
	section := sltConfig.Section("settings")
	section.DeleteKey("distroUri")
	section.NewKey("distroUri", fileURL.String())

	var api UtilAPI = NewUtilAPI()
	distro, err := api.GetDistro()
	assert.Nil(t, err)
	assert.NotNil(t, distro, "distro info shall be retrieved")
	if distro != nil {
		assert.True(t, len(distro.Sites) > 0, "Distro shall have sites")
	}
}

func TestGetDistroFileNotExist(t *testing.T) {
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	cfgTest, err := ini.Load(iniFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	localDistroFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "does_not_exist_distro.json")
	fileURL := &url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(localDistroFile),
	}
	sltConfigCopy := sltConfig
	defer func(copy *ini.File) {
		sltConfig = copy
	}(sltConfigCopy)
	sltConfig = cfgTest
	section := sltConfig.Section("settings")
	section.DeleteKey("distroUri")
	section.NewKey("distroUri", fileURL.String())

	var api UtilAPI = NewUtilAPI()
	_, err = api.GetDistro()
	assert.True(t, strings.Contains(err.Error(), " does not exist"), err.Error())
}

func TestGetDistroFileReadFail(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	cfgTest, err := ini.Load(iniFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	localDistroFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "local_distro.json")
	fileURL := &url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(localDistroFile),
	}
	sltConfigCopy := sltConfig
	defer func(copy *ini.File) {
		sltConfig = copy
	}(sltConfigCopy)
	sltConfig = cfgTest
	section := sltConfig.Section("settings")
	section.DeleteKey("distroUri")
	section.NewKey("distroUri", fileURL.String())

	// simulate a read error
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(nil, errors.New("OSReadFile error"))

	_, err = api.GetDistro()
	assert.True(t, strings.Contains(err.Error(), " read error:"), err.Error())
}

func TestReadLocalsMutexError(t *testing.T) {
	fileMutexLockFuncBackup := fileMutexLockFunc
	defer func() { fileMutexLockFunc = fileMutexLockFuncBackup }()
	fileMutexLockFunc = FileMutexLockTest
	ctrl := initMocks(t)
	defer ctrl.Finish()
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)

	_, err := api.ReadLocals()

	assert.True(t, strings.Contains(err.Error(), "FileMutexLock error"), err.Error())
}

func TestSaveLocalsMutexError(t *testing.T) {
	fileMutexLockFuncBackup := fileMutexLockFunc
	defer func() { fileMutexLockFunc = fileMutexLockFuncBackup }()
	fileMutexLockFunc = FileMutexLockTest
	ctrl := initMocks(t)
	defer ctrl.Finish()

	err := api.SaveLocals([]metadata.LocalPackage{})

	assert.True(t, strings.Contains(err.Error(), "FileMutexLock error"), err.Error())
}

func TestSaveUnlcokedOSCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	util := &Util{
		wing:   wingMock,
		system: systemMock,
	}
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, errors.New("OSCreate error"))

	err := util.saveLocalsUnlocked(slttestlib.TempDir(t), []metadata.LocalPackage{})
	assert.True(t, strings.Contains(err.Error(), "OSCreate error"), err.Error())
}

func TestSaveUnlcokedFileWriteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	util := &Util{
		wing:   wingMock,
		system: systemMock,
	}
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, nil)
	systemMock.EXPECT().FileWrite(gomock.Any(), gomock.Any()).AnyTimes().Return(0, errors.New("FileWrite error"))

	err := util.saveLocalsUnlocked(slttestlib.TempDir(t), []metadata.LocalPackage{})

	assert.True(t, strings.Contains(err.Error(), "FileWrite error"), err.Error())
}

func TestFileMutexLockOSMkdirAllError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	util := &Util{
		wing:   wingMock,
		system: systemMock,
	}
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)
	systemMock.EXPECT().OSMkdirAll(gomock.Any(), gomock.Any()).AnyTimes().Return(errors.New("OSMkdirAll error"))

	_, err := util.FileMutexLock("")

	assert.True(t, strings.Contains(err.Error(), "OSMkdirAll error"), err.Error())
}

func FileMutexLockTest(_ *Util, _ string) (func(), error) {
	return nil, errors.New("FileMutexLock error")
}

func fileMutexLockNoOpForTest(_ *Util, _ string) (func(), error) {
	return func() {}, nil
}

// TestReadLocalsViaMocks verifies ReadLocals removes packages whose Path or Content target is missing,
// while also pruning stale subpackages from packages that remain. Mocks cover OSReadFile, OSIsNotExist,
// lock, and saveLocalsUnlocked (OSCreate, FileWrite, OSRename).
func TestReadLocalsViaMocks(t *testing.T) {
	savedCfg := sltConfig
	savedDir := globalSltDir
	t.Cleanup(func() {
		sltConfig = savedCfg
		globalSltDir = savedDir
	})

	fileMutexLockFuncBackup := fileMutexLockFunc
	t.Cleanup(func() { fileMutexLockFunc = fileMutexLockFuncBackup })
	fileMutexLockFunc = fileMutexLockNoOpForTest

	ctrl := initMocks(t)
	defer ctrl.Finish()

	sltHome := filepath.Join(slttestlib.TempDir(t), "silabs", "slt")
	assert.NoError(t, os.MkdirAll(sltHome, 0o755))
	u, ok := api.(*Util)
	assert.True(t, ok)
	u.loadHardcodedConfig()
	globalSltDir = sltHome

	localJSON := filepath.Join(sltHome, "local.json")
	pkgRoot := filepath.Join(sltHome, "pkgroot")
	presentRel := "present.bin"
	missingRel := "_gone.bin"
	presentJoined := filepath.Join(pkgRoot, presentRel)
	missingJoined := filepath.Join(pkgRoot, missingRel)
	validSubPath := filepath.Join(pkgRoot, "subpkg-valid")
	missingSubPath := filepath.Join(pkgRoot, "subpkg-missing")

	payload := []metadata.LocalPackage{
		{
			Package: metadata.Package{Id: "alpha", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
			Path:    pkgRoot,
			Subpackages: []metadata.LocalSubPackage{
				{Id: "sub-keep", Version: "1.0.0", Path: validSubPath},
				{Id: "sub-drop", Version: "1.0.0", Path: missingSubPath},
			},
		},
		{Package: metadata.Package{Id: "bravo", Version: "1.0.0", InstallerType: metadata.ArchiveEngine}, Path: pkgRoot, Content: presentRel},
		{Package: metadata.Package{Id: "charlie", Version: "1.0.0", InstallerType: metadata.ArchiveEngine}, Path: pkgRoot, Content: missingRel},
	}
	jsonBytes, err := json.Marshal(payload)
	assert.NoError(t, err)

	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().DoAndReturn(func(path string) bool {
		p := filepath.Clean(path)
		switch {
		case p == filepath.Clean(localJSON):
			return false
		case p == filepath.Clean(pkgRoot):
			return false
		case p == filepath.Clean(presentJoined):
			return false
		case p == filepath.Clean(missingJoined):
			return true
		case p == filepath.Clean(validSubPath):
			return false
		case p == filepath.Clean(missingSubPath):
			return true
		default:
			return true
		}
	})
	systemMock.EXPECT().OSReadFile(gomock.Eq(localJSON)).Times(1).Return(jsonBytes, nil)

	tmpCopy, err := os.CreateTemp(slttestlib.TempDir(t), "readlocals-via-mocks-")
	assert.NoError(t, err)
	t.Cleanup(func() { _ = os.Remove(tmpCopy.Name()) })
	assert.NoError(t, tmpCopy.Close())

	systemMock.EXPECT().OSCreate(gomock.Any()).Times(1).DoAndReturn(func(name string) (*os.File, error) {
		assert.Contains(t, filepath.ToSlash(name), "local.json.copy")
		return os.OpenFile(tmpCopy.Name(), os.O_RDWR, 0o600)
	})
	systemMock.EXPECT().FileWrite(gomock.Any(), gomock.Any()).Times(1).DoAndReturn(func(f *os.File, b []byte) (int, error) {
		return f.Write(b)
	})
	systemMock.EXPECT().OSRename(gomock.Any(), gomock.Any()).Times(1).Return(nil)

	setTestMode(false)
	defer setTestMode(true)

	pkgs, err := api.ReadLocals()
	assert.NoError(t, err)
	assert.Len(t, pkgs, 2)
	assert.Equal(t, "alpha", pkgs[0].Id)
	assert.Len(t, pkgs[0].Subpackages, 1)
	assert.Equal(t, "sub-keep", pkgs[0].Subpackages[0].Id)
	assert.Equal(t, "bravo", pkgs[1].Id)
}

func testUtilForLocalDeps() *Util {
	return &Util{}
}

func TestUpdateDependenciesWithLocalPkgs_Empty(t *testing.T) {
	u := testUtilForLocalDeps()
	deps := []metadata.Dependency{}
	locals := []metadata.LocalPackage{}
	u.UpdateDependenciesWithLocalPkgs(deps, locals)
	assert.Len(t, deps, 0)
}

func TestUpdateDependenciesWithLocalPkgs_EmptyLocals(t *testing.T) {
	u := testUtilForLocalDeps()
	deps := []metadata.Dependency{
		{Id: "a", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, nil)
	assert.Nil(t, deps[0].LocalPackage)
}

func TestUpdateDependenciesWithLocalPkgs_SkipsWhenNotArchiveAndPathEmpty(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "pkg", Version: "2.0.0", InstallerType: "conan", Reference: ""},
		Path:    "/local/pkg",
	}
	deps := []metadata.Dependency{
		{Id: "pkg", Version: "2.0.0", InstallerType: "conan", Path: ""},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.Nil(t, deps[0].LocalPackage)
	assert.Equal(t, "", deps[0].Path)
}

func TestUpdateDependenciesWithLocalPkgs_ArchiveMatchByIdVersion(t *testing.T) {
	u := testUtilForLocalDeps()
	// Local must have Reference empty to be indexed by id+version (see localPackagesToMaps).
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "arch", Version: "1.1.0", InstallerType: metadata.ArchiveEngine},
		Path:    "/store/arch",
	}
	deps := []metadata.Dependency{
		{Id: "arch", Version: "1.1.0", InstallerType: metadata.ArchiveEngine, Path: "", Reference: ""},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.NotNil(t, deps[0].LocalPackage)
	assert.Equal(t, "/store/arch", deps[0].Path)
	assert.Equal(t, "", deps[0].Reference)
	assert.Equal(t, "arch", deps[0].LocalPackage.Id)
}

func TestUpdateDependenciesWithLocalPkgs_NonArchiveWithPathMatchesByIdVersion(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "c", Version: "3.0.0", InstallerType: "conan"},
		Path:    "/local/conan",
	}
	deps := []metadata.Dependency{
		{Id: "c", Version: "3.0.0", InstallerType: "conan", Path: "/remote/placeholder"},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.NotNil(t, deps[0].LocalPackage)
	assert.Equal(t, "/remote/placeholder", deps[0].Path)
}

func TestUpdateDependenciesWithLocalPkgs_MatchByReference(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "x", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "myorg/x/1.0.0@user/channel"},
		Path:    "/by-ref",
	}
	deps := []metadata.Dependency{
		{Id: "x", Version: "9.9.9", InstallerType: metadata.ArchiveEngine, Reference: "myorg/x/1.0.0@user/channel"},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.NotNil(t, deps[0].LocalPackage)
	assert.Equal(t, "/by-ref", deps[0].Path)
}

func TestUpdateDependenciesWithLocalPkgs_LocalWithReferenceNotFoundByIdVersion(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "only-ref", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "conan/ref-only"},
		Path:    "/p",
	}
	deps := []metadata.Dependency{
		{Id: "only-ref", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: ""},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.Nil(t, deps[0].LocalPackage)
}

func TestUpdateDependenciesWithLocalPkgs_NoMatchWrongVersion(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "a", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		Path:    "/a",
	}
	deps := []metadata.Dependency{
		{Id: "a", Version: "2.0.0", InstallerType: metadata.ArchiveEngine},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.Nil(t, deps[0].LocalPackage)
}

func TestUpdateDependenciesWithLocalPkgs_FirstLocalWinsDuplicateKey(t *testing.T) {
	u := testUtilForLocalDeps()
	first := metadata.LocalPackage{
		Package: metadata.Package{Id: "dup", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		Path:    "/first",
	}
	second := metadata.LocalPackage{
		Package: metadata.Package{Id: "dup", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		Path:    "/second",
	}
	deps := []metadata.Dependency{
		{Id: "dup", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{second, first})
	assert.NotNil(t, deps[0].LocalPackage)
	assert.Equal(t, "/second", deps[0].Path)
}

func TestUpdateDependenciesWithLocalPkgs_FirstLocalWinsDuplicateReference(t *testing.T) {
	u := testUtilForLocalDeps()
	a := metadata.LocalPackage{
		Package: metadata.Package{Id: "i1", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "same-ref"},
		Path:    "/a",
	}
	b := metadata.LocalPackage{
		Package: metadata.Package{Id: "i2", Version: "2.0.0", InstallerType: metadata.ArchiveEngine, Reference: "same-ref"},
		Path:    "/b",
	}
	deps := []metadata.Dependency{
		{Reference: "same-ref", InstallerType: metadata.ArchiveEngine, Id: "i2", Version: "2.0.0"},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{b, a})
	assert.NotNil(t, deps[0].LocalPackage)
	assert.Equal(t, "/b", deps[0].Path)
}

func TestUpdateDependenciesWithLocalPkgs_CrossBoundary(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "child", Version: "0.1.0", InstallerType: metadata.ArchiveEngine},
		Path:    "/child-local",
	}
	deps := []metadata.Dependency{
		{
			Id: "root", Version: "1.0.0", InstallerType: metadata.ArchiveEngine,
			CrossBoundary: []metadata.Dependency{
				{Id: "child", Version: "0.1.0", InstallerType: metadata.ArchiveEngine},
			},
		},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.Nil(t, deps[0].LocalPackage)
	assert.NotNil(t, deps[0].CrossBoundary[0].LocalPackage)
	assert.Equal(t, "/child-local", deps[0].CrossBoundary[0].Path)
}

func TestUpdateDependenciesWithLocalPkgs_CrossBoundaryWhenParentSkipped(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "nested", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		Path:    "/nested",
	}
	deps := []metadata.Dependency{
		{
			Id: "parent", Version: "1.0.0", InstallerType: "conan", Path: "",
			CrossBoundary: []metadata.Dependency{
				{Id: "nested", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
			},
		},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.Nil(t, deps[0].LocalPackage)
	assert.NotNil(t, deps[0].CrossBoundary[0].LocalPackage)
}

func TestUpdateDependenciesWithLocalPkgs_ReferenceLookupNoMatch(t *testing.T) {
	u := testUtilForLocalDeps()
	deps := []metadata.Dependency{
		{Reference: "missing-ref", InstallerType: metadata.ArchiveEngine, Id: "i", Version: "1.0.0"},
	}
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "i", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "other-ref"},
		Path:    "/exists",
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.Nil(t, deps[0].LocalPackage)
}

func TestUpdateDependenciesWithLocalPkgs_DepReferenceUnchangedWhenAlreadySet(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "r",
			Version:       "1.0.0",
			InstallerType: metadata.ArchiveEngine,
			PackageType:   "tool",
			Reference:     "keep-me",
		},
		Path: "/lp",
	}
	deps := []metadata.Dependency{
		{Reference: "keep-me", InstallerType: metadata.ArchiveEngine, Id: "r", Version: "1.0.0"},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.Equal(t, "keep-me", deps[0].Reference)
	assert.Equal(t, "/lp", deps[0].Path)
	assert.Equal(t, "tool", deps[0].PackageType)
}

func TestUpdateDependenciesWithLocalPkgs_ArchivePreservesExistingPath(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "a",
			Version:       "1.0.0",
			InstallerType: metadata.ArchiveEngine,
			PackageType:   "apack",
		},
		Path: "/from-local-json",
	}
	deps := []metadata.Dependency{
		{Id: "a", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Path: "/already-set", PackageType: "tool"},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.NotNil(t, deps[0].LocalPackage)
	assert.Equal(t, "/already-set", deps[0].Path)
	assert.Equal(t, "tool", deps[0].PackageType)
}

func TestUpdateDependenciesWithLocalPkgs_MultipleTopLevelMixed(t *testing.T) {
	u := testUtilForLocalDeps()
	local := metadata.LocalPackage{
		Package: metadata.Package{Id: "hit", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		Path:    "/hit",
	}
	deps := []metadata.Dependency{
		{Id: "miss", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		{Id: "hit", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{local})
	assert.Nil(t, deps[0].LocalPackage)
	assert.NotNil(t, deps[1].LocalPackage)
	assert.Equal(t, "/hit", deps[1].Path)
}

func TestUpdateDependenciesWithLocalPkgs_TwoLevelCrossBoundary(t *testing.T) {
	u := testUtilForLocalDeps()
	leaf := metadata.LocalPackage{
		Package: metadata.Package{Id: "leaf", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		Path:    "/leaf-path",
	}
	deps := []metadata.Dependency{
		{
			Id: "L0", Version: "1.0.0", InstallerType: metadata.ArchiveEngine,
			CrossBoundary: []metadata.Dependency{
				{
					Id: "L1", Version: "1.0.0", InstallerType: metadata.ArchiveEngine,
					CrossBoundary: []metadata.Dependency{
						{Id: "leaf", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
					},
				},
			},
		},
	}
	u.UpdateDependenciesWithLocalPkgs(deps, []metadata.LocalPackage{leaf})
	assert.Nil(t, deps[0].LocalPackage)
	assert.Nil(t, deps[0].CrossBoundary[0].LocalPackage)
	assert.NotNil(t, deps[0].CrossBoundary[0].CrossBoundary[0].LocalPackage)
	assert.Equal(t, "/leaf-path", deps[0].CrossBoundary[0].CrossBoundary[0].Path)
}
