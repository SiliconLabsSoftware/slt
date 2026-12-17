/*******************************************************************************
 * @file
 * @brief Tests archive installer engine setup and retrieval of remote distribution information.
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
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/wing/w_api"

	mock_assets "slt/slt_libs/mocks/assets"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

const testURL = "https://test.com/test.zip"

var mockController *gomock.Controller
var utilAPIMock *mock_util.MockUtilAPI
var sltEngine SltEngine
var siteJSON string

var wingSite *w_api.WingSite
var wingSites []*w_api.WingSite
var manifestTest []metadata.Package
var systemAPIMock *mock_util.MockSystemAPI
var wingAPIMock *mock_util.MockWingGoAPI
var assetsMock *mock_assets.MockAssetsAPI

var installPkg = metadata.Package{
	Id:      "pkg",
	Version: "1.2.3",
	Archives: []metadata.Archive{
		{
			OS:   "windows",
			Arch: "amd64",
			URL:  "https://test/test.zip",
		},
		{
			OS:   "darwin",
			Arch: "amd64",
			URL:  "https://test/test.zip",
		},
		{
			OS:   "linux",
			Arch: "amd64",
			URL:  "https://test/test.zip",
		},
		{
			OS:   "darwin",
			Arch: "arm64",
			URL:  "https://test/test.zip",
		},
	},
	Dependencies: []metadata.DependencyManifest{
		{
			Id:      "subPkg",
			Version: "2.2.3",
		},
	},
}
var singleInstallPkg = metadata.Package{
	Id:      "pkg-single",
	Version: "1.2.3",
	Archives: []metadata.Archive{
		{
			OS:   "windows",
			Arch: "amd64",
			URL:  "https://test/test.zip",
		},
		{
			OS:   "darwin",
			Arch: "amd64",
			URL:  "https://test/test.zip",
		},
		{
			OS:   "linux",
			Arch: "amd64",
			URL:  "https://test/test.zip",
		},
		{
			OS:   "darwin",
			Arch: "arm64",
			URL:  "https://test/test.zip",
		},
	},
}

var installPkgWing *w_api.WingPackage
var installSinglePkgWing *w_api.WingPackage

func TestMain(m *testing.M) {

	slttestlib.BeginPackageTests()
	isUnitTestEnvironment = true
	m.Run()
	isUnitTestEnvironment = false
}

func initMocks(t *testing.T) *gomock.Controller {
	mockController = gomock.NewController(t)
	utilAPIMock = mock_util.NewMockUtilAPI(mockController)
	systemAPIMock = mock_util.NewMockSystemAPI(mockController)
	wingAPIMock = mock_util.NewMockWingGoAPI(mockController)
	assetsMock = mock_assets.NewMockAssetsAPI(mockController)

	sltEngine = NewSltEngineExt(utilAPIMock, systemAPIMock, wingAPIMock)
	var err error
	if installPkgWing, err = toWingPkg(installPkg, nil, false); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	if installSinglePkgWing, err = toWingPkg(singleInstallPkg, nil, false); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	return mockController
}

func prepareObjects() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	jsonFilename := filepath.Join(wd, "../../slt_libs/mocks/data/site.json")
	buf, err := os.ReadFile(jsonFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	siteJSON = string(buf)
	if err = json.Unmarshal(buf, &wingSite); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	wingSites = make([]*w_api.WingSite, 1)
	wingSites[0] = wingSite

	jsonFilename = filepath.Join(wd, "../../slt_libs/mocks/data/manifest/manifest.json")
	buf, err = os.ReadFile(jsonFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	if err = json.Unmarshal(buf, &manifestTest); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	systemAPIMock.EXPECT().VerifyUrl(gomock.Any()).AnyTimes().Return(nil)
}

func TestRemotesHappyPass(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	var distro metadata.Distro
	distro.Sites = append(distro.Sites, metadata.DistroSite{
		Id:           "id",
		Description:  "description",
		URL:          "url",
		FeatureLevel: 0,
	})
	utilAPIMock.EXPECT().GetDistro().Return(&distro, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").Times(1).Return("distroURI", nil)

	res, err := sltEngine.Remotes()

	assert.Nil(t, err)
	assert.Equal(t, 1, len(res))
	assert.Equal(t, "url", res[0])
}

func TestRemotesNoDisro(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetDistro().Return(nil, nil)

	res, err := sltEngine.Remotes()

	assert.Nil(t, err)
	assert.Nil(t, res)
}

func TestRemotesHappyPass2(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	var distro metadata.Distro
	distro.Sites = append(distro.Sites, metadata.DistroSite{
		Id:           "id",
		Description:  "description",
		URL:          "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/distro.json",
		FeatureLevel: 0,
	})
	utilAPIMock.EXPECT().GetDistro().Return(&distro, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").Times(1).Return("distroURI", nil)

	res, err := sltEngine.Remotes()

	assert.Nil(t, err)
	assert.Equal(t, 1, len(res))
	assert.Equal(t, "https://artifactory.silabs.net/artifactory/studio-generic-development/slt/distro.json", res[0])
}

func TestRemotesError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetDistro().Return(nil, errors.New("GetDistro failure"))

	res, err := sltEngine.Remotes()

	assert.Nil(t, res)
	assert.EqualError(t, err, "GetDistro failure")
}

func TestRemotesConfigError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetDistro().Return(&metadata.Distro{}, nil)
	utilAPIMock.EXPECT().GetConfigVal(gomock.Any()).Times(1).Return("", errors.New("Get config failure"))

	res, err := sltEngine.Remotes()

	assert.Nil(t, res)
	assert.EqualError(t, err, "Get config failure")
}

func TestRemotesJSONError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	var distro metadata.Distro
	distro.Sites = append(distro.Sites, metadata.DistroSite{
		Id:           "id",
		Description:  "description",
		URL:          "",
		FeatureLevel: 0,
	})
	utilAPIMock.EXPECT().GetDistro().Return(&distro, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").Times(1).Return("distroURI", nil)

	res, err := sltEngine.Remotes()

	assert.Nil(t, res)
	assert.True(t, strings.HasSuffix(err.Error(), "does not contain URL"), err)
}

func TestProdAPI(t *testing.T) {
	sltEngineProd := NewSltEngine()
	assert.NotNil(t, sltEngineProd)
}

func TestSearchRemoteGroup(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	jsonStr := `
{
 "id": "sdm",
 "installerType": "archive",
 "label": "",
 "version": "0.99.20",
 "dependencies": [
  {
   "id": "sdm-cli",
   "version": "0.99.20"
  },
  {
   "id": "sdm-service",
   "version": "0.99.20"
  },
  {
   "id": "sdm-ui",
   "version": "0.99.20"
  },
  {
   "id": "sdm-meta",
   "version": "0.99.20"
  },
  {
   "id": "commander",
   "version": "1.16.5"
  }
 ]
}
	`
	pkgActual := metadata.Package{}
	json.Unmarshal([]byte(jsonStr), &pkgActual)
	pkgExpected := metadata.Package{}
	wingAPIMock.EXPECT().SearchClosestCompositePackage("test", "1.2.3", wingSites, false).Times(1).Return(wingSite.Groups[0], nil)

	found, group, _ := sltEngine.searchRemote(&pkgExpected, "test", "1.2.3", wingSites)

	assert.True(t, found, "TestSearchRemoteGroup: searchRemote shall return true")
	assert.True(t, reflect.DeepEqual(wingSite.Groups[0], group), "TestSearchRemoteGroup: groups do not match")
	assert.True(t, reflect.DeepEqual(pkgActual, pkgExpected), "TestSearchRemoteGroup packages doe not match")
}

func TestSearchRemotePkg(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	pkgActual := metadata.Package{
		Id:            "test",
		InstallerType: metadata.ArchiveEngine,
		Version:       "1.2.3",
	}
	wPkg := w_api.WingPackage{
		Id:                 "test",
		Version:            "1.2.3",
		Url:                "test-url",
		IndependentPackage: true,
	}
	pkgExpected := metadata.Package{}
	wingAPIMock.EXPECT().SearchClosestCompositePackage("test", "1.2.3", wingSites, false).Times(1).Return(nil, nil)
	wingAPIMock.EXPECT().SearchClosestPackage("test", "1.2.3", wingSites, false).Times(1).Return(&wPkg, nil)
	systemAPIMock.EXPECT().VerifyUrl("test-url").Times(1).Return(nil)

	found, _, pkg := sltEngine.searchRemote(&pkgExpected, "test", "1.2.3", wingSites)

	assert.True(t, found, "TestSearchRemotePkg: searchRemote shall return true")
	isEqual := wPkg.Id == pkg.Id && wPkg.Version == pkg.Version && wPkg.Url == pkg.Url
	assert.True(t, isEqual, "TestSearchRemotePkg: wing pkgs do not match")
	isEqual = pkgActual.Id == pkgExpected.Id && pkgActual.Version == pkgExpected.Version && pkgActual.InstallerType == pkgExpected.InstallerType
	assert.True(t, isEqual, "TestSearchRemotePkg packages do not match")
	assert.Equal(t, 1, len(sltEngine.independentPkgs))
	if len(sltEngine.independentPkgs) == 1 {
		assert.Equal(t, "test", sltEngine.independentPkgs[0].Id)
		assert.Equal(t, "1.2.3", sltEngine.independentPkgs[0].Version)
	}
}

func TestVersion(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	_, err := sltEngine.Version()

	assert.EqualError(t, err, "version cmd is not supported for embedded engine")
}

func TestSetLineConsumer(t *testing.T) {
	sltEngine := SltEngine{
		util:   nil,
		system: nil,
		wing:   nil,
	}

	sltEngine.SetProgressInfo(&metadata.ProgressInfo{
		ProgressConsumer: logProgressTest,
	})
	sltEngine.printProgress("test progress")
	assert.Equal(t, "test progress", progressStringTest)
}

var progressStringTest string

func logProgressTest(report metadata.ProgressReport) {
	progressStringTest = report.Label
}

func TestToWing(t *testing.T) {
	pkg := metadata.Package{
		Id:            "id",
		InstallerType: metadata.ArchiveEngine,
		Version:       "1.2.3",
		Archives: []metadata.Archive{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
				URL:  "url",
			},
		},
	}
	independentPkg := []metadata.Package{
		{
			Id:      "id",
			Version: "1.2.3",
		},
	}

	wPkg, err := toWingPkg(pkg, independentPkg, false)

	assert.Nil(t, err)
	assert.Equal(t, "id", wPkg.Id)
	assert.Equal(t, "1.2.3", wPkg.Version)
	assert.Equal(t, "url", wPkg.Url)
	assert.True(t, wPkg.IndependentPackage)

	wPkg, err = toWingPkg(metadata.Package{
		Id:            "id",
		InstallerType: metadata.ArchiveEngine,
		Version:       "1.2.3",
		Dependencies: []metadata.DependencyManifest{
			{
				Id:      "dep",
				Version: "1.2.3",
			},
		},
	}, nil, false)
	assert.Nil(t, err)
	assert.Equal(t, "*", wPkg.Os)
	assert.Equal(t, "*", wPkg.Arch)
	assert.Equal(t, "*", wPkg.Url)

	wPkg, err = toWingPkg(metadata.Package{
		Id:            "id",
		InstallerType: metadata.ArchiveEngine,
		Version:       "1.2.3",
		Dependencies: []metadata.DependencyManifest{
			{
				Id:      "dep",
				Version: "1.2.3",
			},
		},
		Archives: []metadata.Archive{
			{
				OS:   "*",
				Arch: "*",
				URL:  "*",
			},
		},
	}, nil, false)
	assert.Nil(t, err)
	assert.Equal(t, "*", wPkg.Os)
	assert.Equal(t, "*", wPkg.Arch)
	assert.Equal(t, "*", wPkg.Url)

	wPkg, err = toWingPkg(metadata.Package{
		Id:            "id",
		InstallerType: metadata.ArchiveEngine,
		Version:       "1.2.3",
		Dependencies: []metadata.DependencyManifest{
			{
				Id:      "dep",
				Version: "1.2.3",
			},
		},
		Archives: []metadata.Archive{
			{
				OS:   "os",
				Arch: "arch",
			},
		},
	}, nil, false)

	assert.NotNil(t, err)
	assert.Nil(t, wPkg)
}

func TestToWingPkgError(t *testing.T) {
	_, err := toWingPkg(metadata.Package{Id: "test"}, nil, false)

	assert.True(t, strings.HasSuffix(err.Error(), "test package"))
}

func TestPreparePkgUrl(t *testing.T) {
	mockController = gomock.NewController(t)
	systemAPIMock = mock_util.NewMockSystemAPI(mockController)

	slt := SltEngine{
		util:   util.NewUtilAPI(),
		system: systemAPIMock,
		wing:   util.NewWingGoAPI(),
	}

	assert.EqualError(t, slt.preparePkgUrl(nil, nil), "null pointer to metadata.Package")
	assert.EqualError(t, slt.verifyWingPkgUrl(nil), "null pointer to WingPackage")

	ret := slt.preparePkgUrl(&metadata.Package{
		Id: "id",
		Archives: []metadata.Archive{
			{
				OS:   "os",
				Arch: "arch",
				URL:  "none",
			},
			{
				OS:   "os-2",
				Arch: "arch-2",
				URL:  "none-2",
			},
		},
	}, nil)
	assert.True(t, strings.HasSuffix(ret.Error(), "does not contain the archive for target OS"))

	assert.Nil(t, slt.preparePkgUrl(&metadata.Package{
		Id: "id",
		Dependencies: []metadata.DependencyManifest{
			{
				Id: "dep", Version: "1.2.3",
			},
		},
	}, nil))

	ret = slt.preparePkgUrl(&metadata.Package{
		Id: "id",
		Dependencies: []metadata.DependencyManifest{
			{
				Id: "dep", Version: "1.2.3",
			},
		},
		Archives: []metadata.Archive{
			{
				OS:   "os",
				Arch: "arch",
				URL:  "none",
			},
		},
	}, nil)
	assert.True(t, strings.HasSuffix(ret.Error(), "does not contain the archive for target OS"))
}

func TestPreparePkgUrlBaseUrl(t *testing.T) {
	mockController = gomock.NewController(t)
	systemAPIMock = mock_util.NewMockSystemAPI(mockController)
	utilAPIMock = mock_util.NewMockUtilAPI(mockController)

	systemAPIMock.EXPECT().VerifyUrl("https://base/url/data.zip").Times(1).Return(nil)
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").Times(1).Return("https://base/url/manifest.zip", nil)

	slt := SltEngine{
		util:   utilAPIMock,
		system: systemAPIMock,
		wing:   util.NewWingGoAPI(),
	}
	pkg := metadata.Package{
		Id: "pkg-id",
		Archives: []metadata.Archive{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
				URL:  "data.zip",
			},
		},
	}
	err := slt.preparePkgUrl(&pkg, nil)

	assert.Nil(t, err)
	assert.Equal(t, "https://base/url/data.zip", pkg.Archives[0].URL)
}

func TestPreparePkgUrlUsesPackageSourceURL(t *testing.T) {
	mockController = gomock.NewController(t)
	systemAPIMock = mock_util.NewMockSystemAPI(mockController)
	utilAPIMock = mock_util.NewMockUtilAPI(mockController)

	systemAPIMock.EXPECT().VerifyUrl("https://source.example.com/update_site/data.zip").Times(1).Return(nil)

	slt := SltEngine{
		util:   utilAPIMock,
		system: systemAPIMock,
		wing:   util.NewWingGoAPI(),
	}
	pkg := metadata.Package{
		Id:        "pkg-id",
		SourceUrl: "https://source.example.com/update_site/manifest.zip",
		Archives: []metadata.Archive{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
				URL:  "data.zip",
			},
		},
	}
	err := slt.preparePkgUrl(&pkg, nil)

	assert.Nil(t, err)
	assert.Equal(t, "https://source.example.com/update_site/data.zip", pkg.Archives[0].URL)
}

func TestPreparePkgUrlForGroupPkg(t *testing.T) {
	slt := SltEngine{
		util:   util.NewUtilAPI(),
		system: util.NewSystemAPI(),
		wing:   util.NewWingGoAPI(),
	}
	pkg := metadata.Package{
		Id: "pkg-id",
		Archives: []metadata.Archive{
			{
				OS:   "*",
				Arch: "*",
				URL:  "*",
			},
		},
		Dependencies: []metadata.DependencyManifest{
			{
				Id:      "dep1",
				Version: "1.2.3",
			},
		},
	}
	err := slt.preparePkgUrl(&pkg, nil)

	assert.Nil(t, err)
	assert.Equal(t, "*", pkg.Archives[0].URL)
}

func TestPreparePkgUrlBaseUrlError(t *testing.T) {
	mockController = gomock.NewController(t)
	systemAPIMock = mock_util.NewMockSystemAPI(mockController)
	utilAPIMock = mock_util.NewMockUtilAPI(mockController)

	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").Times(1).Return("", errors.New("GetConfigVal error"))

	slt := SltEngine{
		util:   utilAPIMock,
		system: systemAPIMock,
		wing:   util.NewWingGoAPI(),
	}
	pkg := metadata.Package{
		Id: "pkg-id",
		Archives: []metadata.Archive{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
				URL:  "data.zip",
			},
		},
	}
	err := slt.preparePkgUrl(&pkg, nil)
	assert.True(t, strings.Contains(err.Error(), "GetConfigVal error"), err)
}

func TestPreparePkgUrlRestricted(t *testing.T) {
	slt := SltEngine{
		util:   util.NewUtilAPI(),
		system: util.NewSystemAPI(),
		wing:   util.NewWingGoAPI(),
	}

	t.Run("restricted without resolver returns auth error", func(t *testing.T) {
		pkg := metadata.Package{
			Id:             "restricted-pkg",
			RestrictedType: metadata.RestrictedHidden,
			Archives: []metadata.Archive{
				{OS: runtime.GOOS, Arch: runtime.GOARCH, URL: "archive-link-key"},
			},
		}
		err := slt.preparePkgUrl(&pkg, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "requires authentication")
	})

	t.Run("restricted with resolver replaces URL", func(t *testing.T) {
		resolver := func(archiveLink string) (string, error) {
			return "https://s3.amazonaws.com/short-lived/" + archiveLink, nil
		}
		pkg := metadata.Package{
			Id:             "restricted-pkg",
			RestrictedType: metadata.RestrictedHidden,
			Archives: []metadata.Archive{
				{OS: runtime.GOOS, Arch: runtime.GOARCH, URL: "archive-link-key"},
			},
		}
		err := slt.preparePkgUrl(&pkg, resolver)
		assert.Nil(t, err)
		assert.Equal(t, "https://s3.amazonaws.com/short-lived/archive-link-key", pkg.Archives[0].URL)
	})

	t.Run("restricted with resolver error propagates", func(t *testing.T) {
		resolver := func(archiveLink string) (string, error) {
			return "", fmt.Errorf("not authenticated")
		}
		pkg := metadata.Package{
			Id:             "restricted-pkg",
			RestrictedType: metadata.RestrictedHidden,
			Archives: []metadata.Archive{
				{OS: runtime.GOOS, Arch: runtime.GOARCH, URL: "archive-link-key"},
			},
		}
		err := slt.preparePkgUrl(&pkg, resolver)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not authenticated")
		assert.Contains(t, err.Error(), "restricted-pkg")
	})

	t.Run("restricted with no matching OS/arch returns error", func(t *testing.T) {
		resolver := func(archiveLink string) (string, error) {
			return "https://resolved/" + archiveLink, nil
		}
		pkg := metadata.Package{
			Id:             "restricted-pkg",
			RestrictedType: metadata.RestrictedHidden,
			Archives: []metadata.Archive{
				{OS: "unsupported-os", Arch: "unsupported-arch", URL: "archive-link"},
			},
		}
		err := slt.preparePkgUrl(&pkg, resolver)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "does not contain the archive for target OS")
	})

	t.Run("restricted with wildcard archive resolves URL", func(t *testing.T) {
		resolver := func(archiveLink string) (string, error) {
			return "https://s3.example.com/resolved/" + archiveLink, nil
		}
		pkg := metadata.Package{
			Id:             "restricted-wildcard",
			RestrictedType: metadata.RestrictedHidden,
			Archives: []metadata.Archive{
				{OS: "*", Arch: "*", URL: "wildcard-link"},
			},
		}
		err := slt.preparePkgUrl(&pkg, resolver)
		assert.Nil(t, err)
		assert.Equal(t, "https://s3.example.com/resolved/wildcard-link", pkg.Archives[0].URL)
	})

	t.Run("restricted with deps and no archives is no-op", func(t *testing.T) {
		pkg := metadata.Package{
			Id:             "restricted-group",
			RestrictedType: metadata.RestrictedHidden,
			Dependencies: []metadata.DependencyManifest{
				{Id: "dep1", Version: "1.0.0"},
			},
		}
		err := slt.preparePkgUrl(&pkg, nil)
		assert.Nil(t, err)
	})

	t.Run("restricted virtual archive group is no-op", func(t *testing.T) {
		pkg := metadata.Package{
			Id:             "restricted-group",
			RestrictedType: metadata.RestrictedHidden,
			Dependencies: []metadata.DependencyManifest{
				{Id: "dep1", Version: "1.0.0"},
			},
			Archives: []metadata.Archive{
				{OS: "*", Arch: "*", URL: "*"},
			},
		}
		err := slt.preparePkgUrl(&pkg, nil)
		assert.Nil(t, err)
		assert.Equal(t, "*", pkg.Archives[0].URL)
	})

	t.Run("restricted with multiple archives resolves correct one", func(t *testing.T) {
		resolver := func(archiveLink string) (string, error) {
			return "https://s3.example.com/" + archiveLink, nil
		}
		pkg := metadata.Package{
			Id:             "restricted-multi-arch",
			RestrictedType: metadata.RestrictedHidden,
			Archives: []metadata.Archive{
				{OS: "wrong-os", Arch: "wrong-arch", URL: "should-not-resolve"},
				{OS: runtime.GOOS, Arch: runtime.GOARCH, URL: "correct-link"},
			},
		}
		err := slt.preparePkgUrl(&pkg, resolver)
		assert.Nil(t, err)
		assert.Equal(t, "should-not-resolve", pkg.Archives[0].URL)
		assert.Equal(t, "https://s3.example.com/correct-link", pkg.Archives[1].URL)
	})

	t.Run("advertised-restricted does not trigger resolution", func(t *testing.T) {
		systemMock := mock_util.NewMockSystemAPI(gomock.NewController(t))
		systemMock.EXPECT().VerifyUrl(gomock.Any()).Return(nil)
		sltWithMock := SltEngine{
			util:   util.NewUtilAPI(),
			system: systemMock,
			wing:   util.NewWingGoAPI(),
		}
		pkg := metadata.Package{
			Id:             "advertised-pkg",
			RestrictedType: metadata.RestrictedAdvertised,
			Archives: []metadata.Archive{
				{OS: runtime.GOOS, Arch: runtime.GOARCH, URL: "https://public.example.com/adv-link"},
			},
		}
		err := sltWithMock.preparePkgUrl(&pkg, nil)
		assert.Nil(t, err)
		assert.Equal(t, "https://public.example.com/adv-link", pkg.Archives[0].URL)
	})

	t.Run("non-restricted package ignores resolver", func(t *testing.T) {
		resolverCalled := false
		resolver := func(archiveLink string) (string, error) {
			resolverCalled = true
			return "https://should-not-be-used/" + archiveLink, nil
		}
		systemMock := mock_util.NewMockSystemAPI(gomock.NewController(t))
		systemMock.EXPECT().VerifyUrl(gomock.Any()).Return(nil)
		sltWithMock := SltEngine{
			util:   util.NewUtilAPI(),
			system: systemMock,
			wing:   util.NewWingGoAPI(),
		}
		pkg := metadata.Package{
			Id: "public-pkg",
			Archives: []metadata.Archive{
				{OS: runtime.GOOS, Arch: runtime.GOARCH, URL: "https://public.example.com/pkg.zip"},
			},
		}
		err := sltWithMock.preparePkgUrl(&pkg, resolver)
		assert.Nil(t, err)
		assert.False(t, resolverCalled, "resolver should not be called for non-restricted packages")
		assert.Equal(t, "https://public.example.com/pkg.zip", pkg.Archives[0].URL)
	})
}

func TestPrintProgress(t *testing.T) {
	slt := SltEngine{
		util:          util.NewUtilAPI(),
		system:        systemAPIMock,
		wing:          util.NewWingGoAPI(),
		installingPkg: "PkgA",
	}

	progressStringTest = ""

	slt.SetProgressInfo(&metadata.ProgressInfo{
		ProgressConsumer: logProgressTest,
	})

	slt.printProgress("progress")

	assert.Equal(t, progressStringTest, "PkgA: progress")
}

func TestCancel(t *testing.T) {
	sltEngine := SltEngine{
		wing: util.NewWingGoAPI(),
	}
	assert.False(t, sltEngine.isCancelled.Load())

	err := sltEngine.Cancel(true)
	assert.Nil(t, err)
	assert.True(t, sltEngine.isCancelled.Load())

	sltEngine.ResetCancel()
	assert.Nil(t, err)
	assert.False(t, sltEngine.isCancelled.Load())
}

func TestMakeUrlfromBaseError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").AnyTimes().Return("$$$%%%~~~##@#@#@#@#@", nil)

	ret, err := makeUrlFromBase("my-url", utilAPIMock)

	assert.Equal(t, "", ret)
	assert.NotNil(t, err)
	assert.True(t, strings.Contains(err.Error(), "cannot make URL"), err)
}

func TestReadRemoteInfo(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	sltEngine := SltEngine{
		util: utilAPIMock,
	}
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)

	sltEngine.readRemoteInfo()

	assert.Nil(t, sltEngine.remoteInfo)
}

func TestReadRemoteInfoErrorWing(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	sltEngine := SltEngine{
		util:       utilAPIMock,
		wing:       wingAPIMock,
		remoteInfo: []*w_api.WingSite{},
	}
	urlTest := "blah"
	urlRemoteTest := url.URL{
		Scheme: "https",
		Host:   "update-site.com",
		Path:   "/data",
	}
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return(urlTest, nil)
	wingAPIMock.EXPECT().SetRootDistroUrl(urlTest).Times(1)
	wingAPIMock.EXPECT().ReadRemoteInfo().Times(1).Return(nil, &urlRemoteTest, errors.New("ReadRemoteInfo error"))

	sltEngine.readRemoteInfo()

	assert.Nil(t, sltEngine.remoteInfo)
}

func TestMakeUrlfromBaseErrorAsset(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").AnyTimes().Return("", errors.New("assetsManifest error"))

	str, err := makeUrlFromBase("my-url", utilAPIMock)

	assert.Equal(t, "", str)
	assert.EqualError(t, err, "cannot get assetsManifest config: assetsManifest error")
}

func TestMakeUrlfromBaseErrorURL(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").AnyTimes().Return("$#@!%&^%%", nil)

	str, err := makeUrlFromBase("my-url", utilAPIMock)

	assert.Equal(t, "", str)
	assert.True(t, strings.Contains(err.Error(), "cannot make URL"), err)
}

func TestRetrieveRemoteInfoErrorConfig(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	sltEngine := SltEngine{
		util: utilAPIMock,
	}
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", errors.New("distroUri error"))

	err := sltEngine.retrieveRemoteInfo()

	assert.EqualError(t, err, "distroUri error")
	assert.Nil(t, sltEngine.remoteInfo)
}

func TestRetrieveRemoteInfoEmtyDistro(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	sltEngine := SltEngine{
		util: utilAPIMock,
	}
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)

	err := sltEngine.retrieveRemoteInfo()

	assert.Nil(t, sltEngine.remoteInfo)
	assert.Nil(t, err)
}

func TestRetrieveRemoteInfo(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	sltEngine := SltEngine{
		util: utilAPIMock,
		wing: wingAPIMock,
	}
	remoteInfo := []*w_api.WingSite{}
	wingAPIMock.EXPECT().SetRootDistroUrl("blah").Times(1)
	wingAPIMock.EXPECT().ReadRemoteInfo().Times(1).Return(remoteInfo, nil, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)

	err := sltEngine.retrieveRemoteInfo()

	assert.Nil(t, err)
	assert.Equal(t, remoteInfo, sltEngine.remoteInfo)
}

func TestNotSupportedCommands(t *testing.T) {
	sltEngine := SltEngine{
		wing: util.NewWingGoAPI(),
	}

	downloadRes, err := sltEngine.DownloadMetadata(nil, "", enginesapi.EngineOptions{})
	assert.EqualError(t, err, "DownloadMetadata is not supported by SLT engine")
	assert.Nil(t, downloadRes)

	res, err := sltEngine.Initialize()
	assert.Nil(t, err)
	assert.Equal(t, "", res)
}

// TestSltEngine_RemoteLogin_NoOp verifies that the archive engine's
// RemoteLogin implementation returns nil regardless of inputs. The archive
// engine has no concept of remote auth, so SLT calls into RemoteLogin are
// expected to be silent no-ops rather than failing the install pipeline.
func TestSltEngine_RemoteLogin_NoOp(t *testing.T) {
	se := &SltEngine{}

	assert.NoError(t, se.RemoteLogin(nil, "", ""))
	assert.NoError(t, se.RemoteLogin([]string{"https://example.com"}, "foo", "secret"))
}

// TestSltEngine_ClearAuth_NoOp mirrors RemoteLogin: the archive engine has
// nothing to undo, so ClearAuth must always succeed so that
// `slt auth logout` and ephemeral cleanup can iterate over every engine
// without short-circuiting on the archive engine.
func TestSltEngine_ClearAuth_NoOp(t *testing.T) {
	se := &SltEngine{}

	assert.NoError(t, se.ClearAuth())
}
