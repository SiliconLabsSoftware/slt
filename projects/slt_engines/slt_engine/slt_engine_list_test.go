/*******************************************************************************
 * @file
 * @brief Tests listing archive packages and expanding composite package metadata.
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

package sltengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slt/slt_core/metadata"
	"slt/wing/w_api"
	"sort"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"golang.org/x/exp/slices"
)

var skipIds = []string{"slt-cli", "conan", "hw-db-ga"}

func TestListHappyPass(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()
	ts := httptest.NewServer(http.HandlerFunc(httpTestList))
	defer ts.Close()
	sltEngine.remotesURL = nil
	var distro metadata.Distro
	distro.Sites = append(distro.Sites, metadata.DistroSite{
		Id:           "id",
		Description:  "description",
		URL:          ts.URL + "/site.json",
		FeatureLevel: 0,
	})
	utilAPIMock.EXPECT().GetDistro().Return(&distro, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").Times(1).Return("distroURI", nil)
	systemAPIMock.EXPECT().IOReadAll(gomock.Any()).Times(1).Return([]byte(siteJSON), nil)

	res, err := sltEngine.List(nil)

	assert.Nil(t, err)
	for _, pkg := range manifestTest {
		if pkg.InstallerType == "archive" && !slices.Contains(skipIds, pkg.Id) {
			verifyPackage(t, pkg, res)
		}
	}
	idx := slices.IndexFunc(res, func(p metadata.Package) bool { return p.Id == "commander" })
	if idx == -1 {
		assert.Fail(t, "Test manifest does not have 'commander' package")
	} else {
		if res[idx].SltPropertyMap == nil {
			assert.Fail(t, "Test manifest does not have 'commander' package with SltPropertyMap")
		} else {
			assert.Equal(t, "my-release-notes", res[idx].SltPropertyMap["releaseNotesUrl"])
		}
	}
	idx = slices.IndexFunc(res, func(p metadata.Package) bool { return p.Id == "hw-db-ga" && p.Version == "1.1.0" })
	if idx == -1 {
		assert.Fail(t, "Test manifest does not have 'hw-db-ga' package with version 1.1.0")
	} else {
		assert.Equal(t, true, res[idx].SaveContent, "hw-db-ga/1.1.0 should have SaveContent set to true")
		assert.Equal(t, false, res[idx].SubPackage, "hw-db-ga/1.1.0 should have SubPackage set to false")
		assert.Equal(t, 1, len(res[idx].Archives), "hw-db-ga/1.1.0 should have 1 archive")
		assert.Equal(t, true, res[idx].Archives[0].ForceClean, "hw-db-ga/1.1.0 archive should have ForceClean set to true")
	}
	idx = slices.IndexFunc(res, func(p metadata.Package) bool { return p.Id == "hw-db-ga" && p.Version == "1.1.1" })
	if idx == -1 {
		assert.Fail(t, "Test manifest does not have 'hw-db-ga' package with version 1.1.1")
	} else {
		assert.Equal(t, false, res[idx].SaveContent, "hw-db-ga/1.1.1 should have SaveContent set to false")
		assert.Equal(t, false, res[idx].SubPackage, "hw-db-ga/1.1.1 should have SubPackage set to false")
		assert.Equal(t, 1, len(res[idx].Archives), "hw-db-ga/1.1.1 should have 1 archive")
		assert.Equal(t, false, res[idx].Archives[0].ForceClean, "hw-db-ga/1.1.1 archive should have ForceClean set to false")
	}
}

func TestListUnmarshalError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()
	ts := httptest.NewServer(http.HandlerFunc(httpTestList))
	defer ts.Close()
	sltEngine.remotesURL = nil
	var distro metadata.Distro
	distro.Sites = append(distro.Sites, metadata.DistroSite{
		Id:           "id",
		Description:  "description",
		URL:          ts.URL + "/site.json",
		FeatureLevel: 0,
	})
	utilAPIMock.EXPECT().GetDistro().Return(&distro, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").Times(1).Return("distroURI", nil)
	systemAPIMock.EXPECT().IOReadAll(gomock.Any()).Times(1).Return([]byte("wrong json"), nil)

	res, err := sltEngine.List(nil)

	assert.Nil(t, res)
	assert.True(t, strings.Contains(err.Error(), fmt.Sprintf("list slt response; url: %s", distro.Sites[0].URL)), err.Error())
}

func TestListHttpError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()
	ts := httptest.NewServer(http.HandlerFunc(httpTestList))
	defer ts.Close()
	sltEngine.remotesURL = []string{"https://wrong.test/site.json"}

	res, err := sltEngine.List(nil)

	assert.Nil(t, res)
	errMsg := err.Error()
	assert.True(t,
		strings.Contains(errMsg, "no such host") ||
			strings.Contains(errMsg, "Forbidden") ||
			strings.Contains(errMsg, "dial tcp") ||
			strings.Contains(errMsg, "lookup"),
		err)
}

func TestListJSONError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()
	ts := httptest.NewServer(http.HandlerFunc(httpTestListWrong1))
	defer ts.Close()
	sltEngine.remotesURL = []string{ts.URL + "/site.json"}
	systemAPIMock.EXPECT().IOReadAll(gomock.Any()).Return(nil, errors.New("IOReadAll error"))

	res, err := sltEngine.List(nil)

	assert.Nil(t, res)
	assert.True(t, strings.HasSuffix(err.Error(), "IOReadAll error"), err.Error())
}

func httpTestList(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(w, siteJSON)
}

func httpTestListWrong1(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(w, "blah-blah")
}

func TestListRemotesError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	sltEngine.remotesURL = nil
	utilAPIMock.EXPECT().GetDistro().Return(nil, errors.New("GetDistro error"))

	res, err := sltEngine.List(nil)

	assert.Nil(t, res)
	assert.EqualError(t, err, "GetDistro error")
}

/**
 * TestProceedPackagesShortcutConfigsUsesFirstNonNil verifies deterministic shortcut configuration merging.
 *
 * @param t the Go test context.
 * @return none.
 */
func TestProceedPackagesShortcutConfigsUsesFirstNonNil(t *testing.T) {
	// Verify the defensive helper path preserves nil shortcut metadata.
	assert.Nil(t, shortcutConfigsFromWing(nil))

	// Define duplicate platform rows with conflicting metadata to verify first-non-nil selection.
	firstConfigs := &w_api.PackageShortcutConfigs{
		Configs: []w_api.PackageShortcutConfig{{
			OS: "windows", TargetPath: "first.exe", Locations: []string{"startMenu"},
		}},
	}
	secondConfigs := &w_api.PackageShortcutConfigs{
		Configs: []w_api.PackageShortcutConfig{{
			OS: "linux", TargetPath: "second", Locations: []string{"userLocalAppDir"},
		}},
	}
	site := &w_api.WingSite{Packages: []*w_api.WingPackage{
		{Id: "tool", Version: "1.0.0", Os: "windows", Arch: "amd64", Url: "tool-windows.zip", ShortcutConfigs: firstConfigs},
		{Id: "tool", Version: "1.0.0", Os: "linux", Arch: "amd64", Url: "tool-linux.zip", ShortcutConfigs: secondConfigs},
	}}

	// Merge the rows into a manifest package and verify the first configuration wins.
	var packages []metadata.Package
	proceedPackages(nil, site, "https://example.com/site.json", &packages)
	assert.Len(t, packages, 1)
	assert.Len(t, packages[0].Archives, 2)
	assert.Equal(t, "windows", packages[0].ShortcutConfigs.Configs[0].OS)
	assert.Equal(t, "first.exe", packages[0].ShortcutConfigs.Configs[0].TargetPath)

	// Mutate the source value to prove the manifest receives an independent copy.
	firstConfigs.Configs[0].Locations[0] = "desktop"
	assert.Equal(t, "startMenu", packages[0].ShortcutConfigs.Configs[0].Locations[0])
}

/**
 * TestListLegacySiteWithoutShortcutConfigs verifies legacy site metadata still creates manifest JSON.
 *
 * @param t the Go test context.
 * @return none.
 */
func TestListLegacySiteWithoutShortcutConfigs(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	legacySiteJSON := `{"id":"legacy","packages":[{"id":"legacy-tool","name":"Legacy Tool","version":"1.0.0","os":"windows","arch":"amd64","url":"legacy-tool.zip"}]}`
	ts := httptest.NewServer(http.HandlerFunc(httpTestList))
	defer ts.Close()
	sltEngine.remotesURL = []string{ts.URL + "/site.json"}
	systemAPIMock.EXPECT().IOReadAll(gomock.Any()).Times(1).Return([]byte(legacySiteJSON), nil)

	// Process the legacy site through List before serializing the generated manifest data.
	packages, err := sltEngine.List(nil)
	assert.NoError(t, err)
	assert.Len(t, packages, 1)
	assert.Nil(t, packages[0].ShortcutConfigs)

	// Confirm omitempty preserves the legacy manifest JSON contract.
	manifestJSON, err := json.Marshal(packages)
	assert.NoError(t, err)
	assert.NotContains(t, string(manifestJSON), `"shortcutConfigs"`)
}

/**
 * verifyPackage compares an expected manifest package with the package generated from a site fixture.
 *
 * @param t the Go test context.
 * @param pkgExpected the package declared in the expected manifest fixture.
 * @param pkgsActual the packages generated by the archive engine.
 * @return none.
 */
func verifyPackage(t *testing.T, pkgExpected metadata.Package, pkgsActual []metadata.Package) {
	idx := slices.IndexFunc(pkgsActual, func(p metadata.Package) bool {
		return p.Id == pkgExpected.Id
	})
	assert.True(t, idx != -1, "cannot find pkg %s in actual pkgs", pkgExpected.Id)
	if idx == -1 {
		os.Exit(-1)
	}

	isEqual := pkgExpected.Id == pkgsActual[idx].Id &&
		pkgExpected.InstallerType == pkgsActual[idx].InstallerType &&
		pkgExpected.Label == pkgsActual[idx].Label &&
		pkgExpected.Description == pkgsActual[idx].Description &&
		pkgExpected.Version == pkgsActual[idx].Version &&
		pkgExpected.TargetLayout == pkgsActual[idx].TargetLayout &&
		pkgExpected.GitRepo == pkgsActual[idx].GitRepo &&
		pkgExpected.Hidden == pkgsActual[idx].Hidden &&
		pkgExpected.CompatibleVersion == pkgsActual[idx].CompatibleVersion &&
		pkgExpected.SubPackage == pkgsActual[idx].SubPackage
	if !isEqual {
		assert.True(t, isEqual, fmt.Sprintf("%s does not match", pkgExpected.Id))
		os.Exit(-1)
	}
	if pkgsActual[idx].PackageType != "" {
		assert.Equal(t, pkgsActual[idx].PackageType, pkgExpected.PackageType, fmt.Sprintf("%s: package type do not match", pkgExpected.Id))
	}

	assert.True(t, slices.Equal(pkgExpected.Tags, pkgsActual[idx].Tags), fmt.Sprintf("%s Tags don not match", pkgExpected.Id))
	// Compare typed shortcut metadata retained from the site fixture.
	assert.True(t, reflect.DeepEqual(pkgExpected.ShortcutConfigs, pkgsActual[idx].ShortcutConfigs), fmt.Sprintf("%s shortcut configs do not match", pkgExpected.Id))
	assert.Equal(t, len(pkgExpected.Dependencies), len(pkgsActual[idx].Dependencies), fmt.Sprintf("%s dependencies length do not match", pkgExpected.Id))

	sort.Slice(pkgExpected.Dependencies, func(i, j int) bool {
		return pkgExpected.Dependencies[i].Id < pkgExpected.Dependencies[j].Id
	})
	sort.Slice(pkgsActual[idx].Dependencies, func(i, j int) bool {
		return pkgsActual[idx].Dependencies[i].Id < pkgsActual[idx].Dependencies[j].Id
	})
	assert.True(t, reflect.DeepEqual(pkgExpected.Dependencies, pkgsActual[idx].Dependencies), fmt.Sprintf("%s: dependencies do not match", pkgExpected.Id))

	assert.Equal(t, len(pkgExpected.Archives), len(pkgsActual[idx].Archives), fmt.Sprintf("%s: archives length do not match", pkgExpected.Id))
	sort.Slice(pkgExpected.Archives, func(i, j int) bool {
		switch strings.Compare(pkgExpected.Archives[i].OS, pkgExpected.Archives[j].OS) {
		case -1:
			return true
		case 1:
			return false
		}
		return pkgExpected.Archives[i].Arch < pkgExpected.Archives[j].Arch
	})
	sort.Slice(pkgsActual[idx].Archives, func(i, j int) bool {
		switch strings.Compare(pkgsActual[idx].Archives[i].OS, pkgsActual[idx].Archives[j].OS) {
		case -1:
			return true
		case 1:
			return false
		}
		return pkgsActual[idx].Archives[i].Arch < pkgsActual[idx].Archives[j].Arch
	})

	for j, expectedArchive := range pkgExpected.Archives {
		isArchEqual := expectedArchive.OS == pkgsActual[idx].Archives[j].OS &&
			expectedArchive.Arch == pkgsActual[idx].Archives[j].Arch &&
			expectedArchive.Content == pkgsActual[idx].Archives[j].Content &&
			expectedArchive.Build == pkgsActual[idx].Archives[j].Build &&
			expectedArchive.ReadmeUrl == pkgsActual[idx].Archives[j].ReadmeUrl &&
			expectedArchive.ForceClean == pkgsActual[idx].Archives[j].ForceClean &&
			expectedArchive.Dir == pkgsActual[idx].Archives[j].Dir
		if !isArchEqual {
			assert.True(t, isArchEqual, fmt.Sprintf("%s: archives %s-%s do not match", pkgExpected.Id, expectedArchive.OS, expectedArchive.Arch))
		}
		expUrl, err := url.Parse(expectedArchive.URL)
		if err != nil {
			fmt.Println(err)
			os.Exit(-1)
		}
		lastSegmentExp := filepath.Base(expUrl.Path)
		actualUrl, err := url.Parse(pkgsActual[idx].Archives[j].URL)
		if err != nil {
			fmt.Println(err)
			os.Exit(-1)
		}
		lastSegmentActual := filepath.Base(actualUrl.Path)
		assert.Equal(t, lastSegmentExp, lastSegmentActual, fmt.Sprintf("%s: url mismatch %s %s", pkgExpected.Id, lastSegmentExp, lastSegmentActual))
	}
}

func TestIsSubPackage(t *testing.T) {
	site := &w_api.WingSite{
		Groups: []*w_api.WingGroup{
			{
				Id: "group1",
				GroupPackages: []*w_api.WingGroupPackage{
					{Id: "pkg1", Version: "1.0.0", IndependentPackage: false},
					{Id: "pkg2", Version: "1.0.0", IndependentPackage: true},
				},
			},
			{
				Id: "group2",
				GroupPackages: []*w_api.WingGroupPackage{
					{Id: "pkg3", Version: "1.0.0", IndependentPackage: false},
				},
			},
		},
	}

	tests := []struct {
		name     string
		pkg      *w_api.WingPackage
		expected bool
	}{
		{"SubPackage", &w_api.WingPackage{Id: "pkg1", Version: "1.0.0"}, true},
		{"IndependentPackage", &w_api.WingPackage{Id: "pkg2", Version: "1.0.0"}, false},
		{"NonExistentPackage", &w_api.WingPackage{Id: "pkg4", Version: "1.0.0"}, false},
		{"NilPackage", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isSubPackage(site, tt.pkg)
			assert.Equal(t, tt.expected, result)
		})
	}
}
func TestPrepareCompositePackages_GroupWithDependencies(t *testing.T) {
	group := &w_api.WingGroup{
		Id:      "group1",
		Name:    "Test Group",
		Version: "1.0.0",
		GroupPackages: []*w_api.WingGroupPackage{
			{Id: "pkg1", Version: "1.0.0"},
			{Id: "pkg2", Version: "2.0.0"},
		},
	}
	site := &w_api.WingSite{
		Groups:      []*w_api.WingGroup{group},
		PackageType: "testType",
	}
	ids := []string{"group1"}
	pkgs, err := prepareCompositePackages(ids, site)
	assert.NoError(t, err)
	assert.Len(t, pkgs, 1)
	pkg := pkgs[0]
	assert.Equal(t, "group1", pkg.Id)
	assert.Equal(t, "Test Group", pkg.Label)
	assert.Equal(t, "1.0.0", pkg.Version)
	assert.Equal(t, "archive", pkg.InstallerType)
	assert.Equal(t, "testType", pkg.PackageType)
	assert.Equal(t, "*", pkg.Archives[0].OS)
	assert.Equal(t, "*", pkg.Archives[0].Arch)
	assert.Equal(t, "*", pkg.Archives[0].URL)
	assert.Len(t, pkg.Dependencies, 2)
	assert.Equal(t, "pkg1", pkg.Dependencies[0].Id)
	assert.Equal(t, "1.0.0", pkg.Dependencies[0].Version)
	assert.Equal(t, "pkg2", pkg.Dependencies[1].Id)
	assert.Equal(t, "2.0.0", pkg.Dependencies[1].Version)
}

func TestPrepareCompositePackages_GroupContainsItself_Error(t *testing.T) {
	group := &w_api.WingGroup{
		Id:      "group2",
		Name:    "Self Group",
		Version: "2.0.0",
		GroupPackages: []*w_api.WingGroupPackage{
			{Id: "group2", Version: "2.0.0"}, // Should trigger error
		},
	}
	site := &w_api.WingSite{
		Groups:      []*w_api.WingGroup{group},
		PackageType: "testType",
	}
	ids := []string{"group2"}
	pkgs, err := prepareCompositePackages(ids, site)
	assert.Error(t, err)
	assert.Nil(t, pkgs)
	assert.Contains(t, err.Error(), "group2 contains itself as package")
}

func TestPrepareCompositePackages_IdsFilter(t *testing.T) {
	group1 := &w_api.WingGroup{
		Id:            "group1",
		Name:          "Group 1",
		Version:       "1.0.0",
		GroupPackages: []*w_api.WingGroupPackage{{Id: "pkg1", Version: "1.0.0"}},
	}
	group2 := &w_api.WingGroup{
		Id:            "group2",
		Name:          "Group 2",
		Version:       "2.0.0",
		GroupPackages: []*w_api.WingGroupPackage{{Id: "pkg2", Version: "2.0.0"}},
	}
	site := &w_api.WingSite{
		Groups:      []*w_api.WingGroup{group1, group2},
		PackageType: "testType",
	}
	ids := []string{"group2"}
	pkgs, err := prepareCompositePackages(ids, site)
	assert.NoError(t, err)
	assert.Len(t, pkgs, 1)
	assert.Equal(t, "group2", pkgs[0].Id)
}

func TestPrepareCompositePackages_NoGroups(t *testing.T) {
	site := &w_api.WingSite{
		Groups:      []*w_api.WingGroup{},
		PackageType: "testType",
	}
	ids := []string{"group1"}
	pkgs, err := prepareCompositePackages(ids, site)
	assert.NoError(t, err)
	assert.Len(t, pkgs, 0)
}

func TestProceedPackages_RestrictedTypeFromSite(t *testing.T) {
	site := &w_api.WingSite{
		Id:             "hw-db-service",
		RestrictedType: "hidden-restricted",
		PackageType:    "apack",
		Packages: []*w_api.WingPackage{
			{Id: "hw-db-service", Name: "EA", Version: "1.0.20", Os: "linux", Arch: "amd64", Url: "https://example.com/p.zip"},
		},
	}
	var ret []metadata.Package
	proceedPackages(nil, site, "https://example.com/site.json", &ret)
	assert.Len(t, ret, 1)
	assert.Equal(t, metadata.RestrictedHidden, ret[0].RestrictedType)
}

func TestProceedPackages_RestrictedTypePerPackageOverridesSite(t *testing.T) {
	site := &w_api.WingSite{
		RestrictedType: "hidden-restricted",
		Packages: []*w_api.WingPackage{
			{Id: "a", Name: "A", Version: "1", Os: "linux", Arch: "amd64", Url: "https://example.com/a.zip", RestrictedType: "advertised-restricted"},
			{Id: "b", Name: "B", Version: "1", Os: "linux", Arch: "amd64", Url: "https://example.com/b.zip"},
		},
	}
	var ret []metadata.Package
	proceedPackages(nil, site, "https://example.com/site.json", &ret)
	assert.Len(t, ret, 2)
	idxA := slices.IndexFunc(ret, func(p metadata.Package) bool { return p.Id == "a" })
	idxB := slices.IndexFunc(ret, func(p metadata.Package) bool { return p.Id == "b" })
	assert.Equal(t, metadata.RestrictedAdvertised, ret[idxA].RestrictedType)
	assert.Equal(t, metadata.RestrictedHidden, ret[idxB].RestrictedType)
}

func TestPrepareCompositePackages_RestrictedTypeFromSite(t *testing.T) {
	group := &w_api.WingGroup{
		Id:      "group1",
		Name:    "Test Group",
		Version: "1.0.0",
		GroupPackages: []*w_api.WingGroupPackage{
			{Id: "pkg1", Version: "1.0.0"},
		},
	}
	site := &w_api.WingSite{
		Groups:         []*w_api.WingGroup{group},
		PackageType:    "testType",
		RestrictedType: "hidden-restricted",
	}
	ids := []string{"group1"}
	pkgs, err := prepareCompositePackages(ids, site)
	assert.NoError(t, err)
	assert.Len(t, pkgs, 1)
	assert.Equal(t, metadata.RestrictedHidden, pkgs[0].RestrictedType)
}
