/*******************************************************************************
 * @file
 * @brief Tests installation of single-version and multiversion package contents.
 *******************************************************************************
 * # License
 * <b>Copyright 2024 Silicon Laboratories Inc. www.silabs.com</b>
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

package w_pkg

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slt/wing/w_api"
	"slt/wing/w_go"
	"testing"

	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/assert"
)

var (
	testDirname   string
	testDataDir   string
	siteArrayTest [](*w_api.WingSite)
)

const localPkgs = `
{
  "distro": [ ],
  "featureLevel": 0,
  "metaFile": "",
  "packages": [ ]
}
`

func TestMain(m *testing.M) {
	slttestlib.BeginPackageTests()
	testDirname = filepath.Join(slttestlib.PackageTestDir(), "wing-test")
	os.RemoveAll(testDirname)

	err := os.MkdirAll(testDirname, os.ModePerm)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	testFilename := filepath.Join(testDirname, "local.json")
	if err := os.WriteFile(testFilename, []byte(localPkgs), os.ModePerm); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	testDataDir = filepath.Join(wd, "testdata", "install_testpackage")
	if _, err := os.Stat(testDataDir); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	siteArrayFilename := filepath.Join(wd, "testdata", "install_testpackage", "site_array.json")
	buf, err := os.ReadFile(siteArrayFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if err = json.Unmarshal(buf, &siteArrayTest); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	exitVal := m.Run()

	os.RemoveAll(testDirname)
	os.Exit(exitVal)
}

func setup() {
	SetDownloadCacheDirectory(testDirname)
	readRemoteInfoFn = readRemoteInfoTest
	downloadFileFromUrlFn = downloadFileFromUrlTest
	w_go.SetCancelToken(false)
}

func readRemoteInfoTest() ([](*w_api.WingSite), *url.URL, error) {
	return siteArrayTest, nil, nil
}

func CopyFileUtil(dst, src string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	os.Remove(dst)
	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}
	return nil
}

func downloadFileFromUrlTest(urlAsString string, destinationPath string, sec *w_go.DownloadOptions, hash string) error {
	if sec == nil {
		return errors.New("sec options shall not be null")
	}
	fileNameSrc := filepath.Join(testDataDir, filepath.Base(destinationPath))
	return CopyFileUtil(destinationPath, fileNameSrc)
}

func downloadFileFromUrlCancelTest(urlAsString string, destinationPath string, sec *w_go.DownloadOptions, hash string) error {
	w_go.SetCancelToken(true)
	return nil
}

// single version package - only one version can be installed; the next installation overwrites previous one
func TestInstallPackageSingle(t *testing.T) {
	setup()
	//.zip files contains folder in root; all the content is inside of this folder
	const id = "test-single"
	expectedPath := filepath.Join(testDirname, id)
	expectedDownload := filepath.Join(testDirname, "test_single.zip")

	pkg, err := InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)

	idx := indexFunc(localInfo.Packages, id, "0.0.2")
	assert.True(t, idx == -1)
	idx = indexFunc(localInfo.Packages, id, "0.0.1")
	assert.True(t, idx != -1)
	assert.Equal(t, expectedPath, localInfo.Packages[idx].InstallPath)
	assert.Equal(t, filepath.Join(testDirname, "test_single.zip"), localInfo.Packages[idx].DownloadFile)

	downloadFileFromUrlFn = downloadFileFromUrlCancelTest
	pkg, err = InstallPackage(id, "0.0.2", true, nil, nil, nil, nil, nil)
	assert.Nil(t, pkg)
	assert.Nil(t, err)
}

// single version package - only one version can be installed; the next installation overwrites previous one
func TestInstallPackageSingleBomb(t *testing.T) {
	setup()
	//.zip file contains many files in the root folder
	const id = "test-single-bomb"
	expectedPath := filepath.Join(testDirname, id)
	expectedDownload := filepath.Join(testDirname, "test_single_bomb.zip")

	pkg, err := InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.2", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.NotNil(t, pkg)
	assert.Nil(t, err)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)

	idx := indexFunc(localInfo.Packages, id, "0.0.1")
	assert.True(t, idx == -1)
	idx = indexFunc(localInfo.Packages, id, "0.0.2")
	assert.True(t, idx != -1)
	assert.Equal(t, expectedPath, localInfo.Packages[idx].InstallPath)
	assert.Equal(t, filepath.Join(testDirname, "test_single_bomb.zip"), localInfo.Packages[idx].DownloadFile)

	downloadFileFromUrlFn = downloadFileFromUrlCancelTest
	pkg, err = InstallPackage(id, "0.0.1", true, nil, nil, nil, nil, nil)
	assert.Nil(t, pkg)
	assert.Nil(t, err)
}

// mulitple versions of packahe can be installed
func TestInstallPackageMulti(t *testing.T) {
	setup()
	//.zip files contains folder in root; all the content is inside of this folder
	const id = "test-multi"
	expectedPathv2 := filepath.Join(testDirname, "test-multi-v0.0.2", id)
	expectedPathv1 := filepath.Join(testDirname, "test-multi-v0.0.1", id)
	expectedDownloadV1 := filepath.Join(testDirname, "test-multi-v0.0.1.zip")
	expectedDownloadV2 := filepath.Join(testDirname, "test-multi-v0.0.2.zip")

	pkg, err := InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv2, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownloadV2, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv1, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownloadV1, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.2", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv2, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownloadV2, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv1, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownloadV1, pkg.DownloadFile)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)
	countV1 := 0
	countV2 := 0
	counttOther := 0

	for _, pkg := range localInfo.Packages {
		if pkg.Id == id {
			if pkg.Version == "0.0.1" {
				countV1++
			} else if pkg.Version == "0.0.2" {
				countV2++
			} else {
				counttOther++
			}
		}
	}
	assert.Equal(t, 1, countV1, "it musth be one test-multi/0.0.1 pkg")
	assert.Equal(t, 1, countV2, "it musth be one test-multi/0.0.2 pkg")
	assert.Equal(t, 0, counttOther, "it musth be no other versions for test-multi pkg")
}

func TestInstallPackageMultiBomb(t *testing.T) {
	setup()
	//.zip file contains many files in the root folder
	const id = "test-multi-bomb"
	expectedPathv2 := filepath.Join(testDirname, "test-multi-bomb-v0.0.2")
	expectedPathv1 := filepath.Join(testDirname, "test-multi-bomb-v0.0.1")
	expectedDownloadV1 := filepath.Join(testDirname, "test-multi-bomb-v0.0.1.zip")
	expectedDownloadV2 := filepath.Join(testDirname, "test-multi-bomb-v0.0.2.zip")

	pkg, err := InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv1, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownloadV1, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv2, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownloadV2, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.2", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv2, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownloadV2, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv1, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownloadV1, pkg.DownloadFile)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)
	countV1 := 0
	countV2 := 0
	counttOther := 0

	for _, pkg := range localInfo.Packages {
		if pkg.Id == id {
			if pkg.Version == "0.0.1" {
				countV1++
			} else if pkg.Version == "0.0.2" {
				countV2++
			} else {
				counttOther++
			}
		}
	}
	assert.Equal(t, 1, countV1, "it musth be one test-multi/0.0.1 pkg")
	assert.Equal(t, 1, countV2, "it musth be one test-multi/0.0.2 pkg")
	assert.Equal(t, 0, counttOther, "it musth be no other versions for test-multi pkg")
}

func indexFunc(pkgs []*w_api.WingLocalPackage, id string, version string) int {
	for idx, p := range pkgs {
		if p.Id == id && p.Version == version {
			return idx
		}
	}
	return -1
}

func TestUrl(t *testing.T) {
	assert.Equal(t, "*", getExtension("*"))
	_, err := doUnpack("", "", false)
	assert.Nil(t, err)
	ret, err := downloadArchive(&w_api.WingPackage{Url: "*"}, nil, "")
	assert.Equal(t, "", ret)
	assert.Nil(t, err)
}

func TestGetExtension_usesURLPathNotQueryString(t *testing.T) {
	presigned := "https://secure-private.example.com/v6/archive/pkg/hw-darwin-arm64.zip?AWSAccessKeyId=AKIATEST&Expires=1774303465&Signature=test%3D"
	assert.Equal(t, "zip", getExtension(presigned), "query string after .zip must not break zip detection")

	assert.Equal(t, "tar.gz", getExtension("https://cdn.example.com/dist/foo.tar.gz?sig=abc"))
	assert.Equal(t, "zip", getExtension("https://example.com/path/m.zip#fragment"))
	assert.Equal(t, "zip", getExtension("/relative/path/to/file.zip?query=1"))
	assert.Equal(t, "", getExtension("https://example.com/no-extension?x=1"))
}

func TestInstallAdapterFirmware(t *testing.T) {
	setup()

	const id = "adapter-firmware"
	pkg, err := InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.Equal(t, "adapter-firmware", pkg.Id)
	assert.Equal(t, "0.15.11", pkg.Version)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)

	idx := indexFunc(localInfo.Packages, id, "0.15.11")
	assert.True(t, idx != -1)
}

func TestInstallContentPath(t *testing.T) {
	installPath := filepath.Join("cache", "pkg-root")

	t.Run("empty Content and empty ContentArray returns InstallPath", func(t *testing.T) {
		p := &w_api.WingLocalPackage{
			InstallPath: installPath,
			Content:     "",
		}
		assert.Equal(t, installPath, installContentPath(p))
		assert.Equal(t, installPath, installContentPath(&w_api.WingLocalPackage{
			InstallPath:  installPath,
			Content:      "",
			ContentArray: []string{},
		}))
	})

	t.Run("non-empty ContentArray returns first element only", func(t *testing.T) {
		first := filepath.Join("first", "entry")
		second := filepath.Join("second", "ignored")
		p := &w_api.WingLocalPackage{
			InstallPath:  installPath,
			Content:      "ignored-when-array-set",
			ContentArray: []string{first, second},
		}
		assert.Equal(t, first, installContentPath(p))
	})

	t.Run("ContentArray with one element returns that element", func(t *testing.T) {
		only := filepath.Join("only", "path")
		p := &w_api.WingLocalPackage{
			InstallPath:  installPath,
			ContentArray: []string{only},
		}
		assert.Equal(t, only, installContentPath(p))
	})

	t.Run("non-empty Content and empty ContentArray joins InstallPath and Content", func(t *testing.T) {
		p := &w_api.WingLocalPackage{
			InstallPath: installPath,
			Content:     "subdir",
		}
		want := filepath.Join(installPath, "subdir")
		assert.Equal(t, want, installContentPath(p))
	})

	t.Run("ContentArray takes precedence over Content when both set", func(t *testing.T) {
		fromArray := filepath.Join("from", "array")
		p := &w_api.WingLocalPackage{
			InstallPath:  installPath,
			Content:      "from-content",
			ContentArray: []string{fromArray},
		}
		assert.Equal(t, fromArray, installContentPath(p))
	})
}

func TestInstallPackageSaveContentRequiresZipArchive(t *testing.T) {
	setup()
	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)

	installPkg := &w_api.WingPackage{
		Id:          "save-content-non-zip",
		Version:     "1.0.0",
		Url:         "https://example.com/pkg.tar.gz",
		SaveContent: true,
	}

	pkg, err := InstallPackage(installPkg.Id, installPkg.Version, false, nil, nil, nil, localInfo, installPkg)
	assert.Nil(t, pkg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "saving content is only supported for zip archives")
}

func TestInstallPkgSingleVersionSaveContentListsZipFiles(t *testing.T) {
	setup()
	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)

	installPkg := &w_api.WingPackage{
		Id:          "test-single",
		Version:     "1.0.0",
		Url:         "https://example.com/test_single.zip",
		ForceClean:  true,
		SaveContent: true,
	}
	semVer, err := ParseVersion(installPkg.Version)
	assert.Nil(t, err)

	// forceClean skips the "already installed" branch so ContentArray is always filled after unpack.
	pkg, err := installPkgSingleVersion(localInfo, installPkg, true, semVer, "zip", w_go.DefaultSecurityOptions())
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.NotEmpty(t, pkg.ContentArray)

	archiveSrc := filepath.Join(testDataDir, "test_single.zip")
	wantFiles, err := w_go.ListZipFiles(archiveSrc, testDirname)
	assert.Nil(t, err)
	assert.Equal(t, wantFiles, pkg.ContentArray)
}

func TestReinstallPkgHasCorrectPackageInfo(t *testing.T) {
	setup()
	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)

	// Initial install seeds localInfo with stale metadata so the second call
	// exercises the reinstall branch (targetPkg != nil) of installPkgSingleVersion.
	initialPkg := &w_api.WingPackage{
		Id:                 "test-single",
		Name:               "stale-name",
		Os:                 "stale-os",
		Arch:               "stale-arch",
		Version:            "1.0.0",
		Build:              "stale-build",
		Url:                "https://example.com/test_single.zip",
		ReadmeUrl:          "https://example.com/stale-readme",
		Tags:               []string{"stale"},
		ForceClean:         true,
		SaveContent:        true,
		Content:            "stale-content",
		CompatibleVersion:  "0.9.0",
		IndependentPackage: false,
	}
	initialSemVer, err := ParseVersion(initialPkg.Version)
	assert.Nil(t, err)
	_, err = installPkgSingleVersion(localInfo, initialPkg, true, initialSemVer, "zip", w_go.DefaultSecurityOptions())
	assert.Nil(t, err)

	// Reinstall with a fully-populated WingPackage carrying different metadata.
	reinstallPkg := &w_api.WingPackage{
		Id:                 "test-single",
		Name:               "fresh-name",
		Os:                 "fresh-os",
		Arch:               "fresh-arch",
		Version:            "2.0.0",
		Build:              "fresh-build",
		Url:                "https://example.com/test_single.zip",
		ReadmeUrl:          "https://example.com/fresh-readme",
		Tags:               []string{"fresh", "v2"},
		ForceClean:         true,
		SaveContent:        true,
		Content:            "fresh-content",
		CompatibleVersion:  "2.0.0",
		IndependentPackage: true,
	}
	reinstallSemVer, err := ParseVersion(reinstallPkg.Version)
	assert.Nil(t, err)

	// forceClean skips the "already installed" branch so ContentArray is always filled after unpack.
	pkg, err := installPkgSingleVersion(localInfo, reinstallPkg, true, reinstallSemVer, "zip", w_go.DefaultSecurityOptions())
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.NotEmpty(t, pkg.ContentArray)

	archiveSrc := filepath.Join(testDataDir, "test_single.zip")
	wantFiles, err := w_go.ListZipFiles(archiveSrc, testDirname)
	assert.Nil(t, err)
	assert.Equal(t, wantFiles, pkg.ContentArray)

	// The reinstalled package must carry the exact metadata of the to-install package.
	assert.Equal(t, reinstallPkg.Id, pkg.Id)
	assert.Equal(t, reinstallPkg.Name, pkg.Name)
	assert.Equal(t, reinstallPkg.Os, pkg.Os)
	assert.Equal(t, reinstallPkg.Arch, pkg.Arch)
	assert.Equal(t, reinstallPkg.Version, pkg.Version)
	assert.Equal(t, reinstallPkg.Build, pkg.Build)
	assert.Equal(t, reinstallPkg.Content, pkg.Content)
	assert.Equal(t, reinstallPkg.ReadmeUrl, pkg.ReadmeUrl)
	assert.Equal(t, reinstallPkg.Tags, pkg.Tags)
	assert.Equal(t, reinstallPkg.ForceClean, pkg.ForceClean)
	assert.Equal(t, reinstallPkg.CompatibleVersion, pkg.CompatibleVersion)
	assert.Equal(t, reinstallPkg.IndependentPackage, pkg.IndependentPackage)

	// The same metadata must also be persisted into localInfo.
	idx := indexFunc(localInfo.Packages, reinstallPkg.Id, reinstallPkg.Version)
	assert.True(t, idx != -1, "reinstalled package must be present in localInfo")
	stored := localInfo.Packages[idx]
	assert.Equal(t, reinstallPkg.Name, stored.Name)
	assert.Equal(t, reinstallPkg.Os, stored.Os)
	assert.Equal(t, reinstallPkg.Arch, stored.Arch)
	assert.Equal(t, reinstallPkg.Build, stored.Build)
	assert.Equal(t, reinstallPkg.Content, stored.Content)
	assert.Equal(t, reinstallPkg.ReadmeUrl, stored.ReadmeUrl)
	assert.Equal(t, reinstallPkg.Tags, stored.Tags)
	assert.Equal(t, reinstallPkg.ForceClean, stored.ForceClean)
	assert.Equal(t, reinstallPkg.CompatibleVersion, stored.CompatibleVersion)
	assert.Equal(t, reinstallPkg.IndependentPackage, stored.IndependentPackage)
}
