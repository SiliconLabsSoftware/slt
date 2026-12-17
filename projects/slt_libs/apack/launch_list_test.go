/*******************************************************************************
 * @file
 * @brief Tests discovery and deduplication of launch items from installed apacks.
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

package apack

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func testApackJSONBytes(t *testing.T) []byte {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(file)
	path := filepath.Join(dir, "..", "mocks", "apack", "engines", "test_apack.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read test apack: %v", err)
	}
	return data
}

func TestListLaunchItemsFromInstalledPackage(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)

	tmp := slttestlib.TempDir(t)
	err := os.WriteFile(filepath.Join(tmp, "apack.json"), testApackJSONBytes(t), 0o644)
	assert.NoError(t, err)

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "engine-pkg", Version: "3.0.0"}, Path: tmp},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 2)
	assert.Equal(t, "test_apack", items[0].LaunchId)
	assert.Equal(t, "engine-pkg", items[0].PackageId)
	assert.Equal(t, tmp, items[0].PackagePath)
	assert.Equal(t, "label", items[0].Label)
}

// TestListLaunchItemsDedupesWhenSubpackageMirrorsParentPath ensures that when
// ReadLocals returns a subpackage whose Path (and package id/version) match the
// parent LocalPackage, the same install surface is not listed twice.
func TestListLaunchItemsDedupesWhenSubpackageMirrorsParentPath(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)

	root := slttestlib.TempDir(t)
	writeMinimalLaunchApack(t, filepath.Join(root, "apack.json"), "only-launch", "a")

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{Id: "same-pkg", Version: "1.0.0"},
			Path:    root,
			Subpackages: []metadata.LocalSubPackage{
				{Id: "same-pkg", Version: "1.0.0", Path: root},
			},
		},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 1, "subpackage must not duplicate parent path scan")
	assert.Equal(t, "only-launch", items[0].LaunchId)
}

// Two top-level locals can point at the same install dir with different package ids
// (e.g. sdm-cli vs sdm-mcp); launch list should expose one row per launch surface.
func TestListLaunchItemsDedupesSameInstallPathDifferentPackageIds(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)

	root := slttestlib.TempDir(t)
	writeMinimalLaunchApack(t, filepath.Join(root, "apack.json"), "device_manager", "launchItem")

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "sdm-mcp", Version: "0.102.3"}, Path: root},
		{Package: metadata.Package{Id: "sdm-cli", Version: "0.102.3"}, Path: root},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, "sdm-cli", items[0].PackageId)
	assert.Equal(t, "device_manager", items[0].LaunchId)
}

func TestListLaunchItemsSubpackagePath(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)

	parent := slttestlib.TempDir(t)
	sub := filepath.Join(parent, "nested")
	assert.NoError(t, os.MkdirAll(sub, 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(sub, "apack.json"), testApackJSONBytes(t), 0o644))

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{Id: "root-pkg", Version: "1.0.0"},
			Path:    parent,
			Subpackages: []metadata.LocalSubPackage{
				{Id: "sub-id", Version: "2.0.0", Path: sub},
			},
		},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 2)
	assert.Equal(t, "sub-id", items[0].PackageId)
	assert.Equal(t, "2.0.0", items[0].PackageVersion)
	assert.Equal(t, sub, items[0].PackagePath)
}

func TestListLaunchItemsReadLocalsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().Return(nil, errors.New("read fail"))

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	_, err := api.ListLaunchItems()
	assert.EqualError(t, err, "read fail")
}

func TestListLaunchItemsSkipsInvalidLaunchUiFunction(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	tmp := slttestlib.TempDir(t)
	bad := `{
  "id": "x",
  "ui": {
    "launchItem:a": {
      "id": "bad-launch",
      "label": "Bad",
      "launchUiFunction": "missingFn"
    }
  },
  "function": {}
}`
	assert.NoError(t, os.WriteFile(filepath.Join(tmp, "apack.json"), []byte(bad), 0o644))
	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "p", Version: "1"}, Path: tmp},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 0)
}

func writeMinimalLaunchApack(t *testing.T, apackJSONPath, launchID, uiKeySuffix string) {
	t.Helper()
	body := fmt.Sprintf(`{
  "id": "mini",
  "ui": {
    "launchItem:%s": {
      "id": "%s",
      "label": "L",
      "launchUiFunction": "fn"
    }
  },
  "function": {"fn": {"cmd": "echo"}}
}`, uiKeySuffix, launchID)
	assert.NoError(t, os.WriteFile(apackJSONPath, []byte(body), 0o644))
}

func TestListLaunchItemsReadLocalsNilSlice(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().Return(nil, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Empty(t, items)
}

func TestListLaunchItemsRootPathEmptyUsesSubpackage(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	sub := slttestlib.TempDir(t)
	writeMinimalLaunchApack(t, filepath.Join(sub, "apack.json"), "lid", "a")

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{
			Package:     metadata.Package{Id: "root-id", Version: "0.0.0"},
			Path:        "",
			Subpackages: []metadata.LocalSubPackage{{Id: "sub-id", Version: "9.0.0", Path: sub}},
		},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, "sub-id", items[0].PackageId)
	assert.Equal(t, "lid", items[0].LaunchId)
}

func TestListLaunchItemsSkipsSubpackageWithEmptyPath(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(root, "apack.json"), testApackJSONBytes(t), 0o644))

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{Id: "root-pkg", Version: "1.0.0"},
			Path:    root,
			Subpackages: []metadata.LocalSubPackage{
				{Id: "skipped", Version: "1.0.0", Path: ""},
			},
		},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 2)
	assert.Equal(t, "root-pkg", items[0].PackageId)
}

func TestListLaunchItemsApackLinkLoadsLinkedFileSkipsMissing(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "plug"), 0o755))
	writeMinimalLaunchApack(t, filepath.Join(root, "plug", "apack.json"), "from-link", "x")
	link := `{"link": ["plug/apack.json", "nope.json"]}`
	assert.NoError(t, os.WriteFile(filepath.Join(root, "apack-link.json"), []byte(link), 0o644))

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg", Version: "1"}, Path: root},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, "from-link", items[0].LaunchId)
}

func TestListLaunchItemsApackLinkBadJSONThenGood(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "a"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(root, "a", "bad.json"), []byte("{"), 0o644))
	writeMinimalLaunchApack(t, filepath.Join(root, "a", "good.json"), "recovered", "z")
	link := `{"link": ["a/bad.json", "a/good.json"]}`
	assert.NoError(t, os.WriteFile(filepath.Join(root, "apack-link.json"), []byte(link), 0o644))

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg", Version: "1"}, Path: root},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, "recovered", items[0].LaunchId)
}

func TestListLaunchItemsSearchLinkRecursesSubdirs(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	link := `{"link": [{"type": "search"}]}`
	assert.NoError(t, os.WriteFile(filepath.Join(root, "apack-link.json"), []byte(link), 0o644))
	child := filepath.Join(root, "child")
	assert.NoError(t, os.MkdirAll(child, 0o755))
	writeMinimalLaunchApack(t, filepath.Join(child, "apack.json"), "from-child", "a")
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "emptydir"), 0o755))

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg", Version: "1"}, Path: root},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, "from-child", items[0].LaunchId)
}

func TestListLaunchItemsRootApackJsonLoadErrorIgnored(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(root, "apack.json"), []byte("{"), 0o644))

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg", Version: "1"}, Path: root},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Empty(t, items)
}

func TestListLaunchItemsSortsByPackageIdAndUiKey(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	dirB := slttestlib.TempDir(t)
	dirA := slttestlib.TempDir(t)
	writeMinimalLaunchApack(t, filepath.Join(dirB, "apack.json"), "same-id", "z")
	writeMinimalLaunchApack(t, filepath.Join(dirA, "apack.json"), "same-id", "a")

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg-b", Version: "1.0.0"}, Path: dirB},
		{Package: metadata.Package{Id: "pkg-a", Version: "1.0.0"}, Path: dirA},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 2)
	assert.Equal(t, "pkg-a", items[0].PackageId)
	assert.Equal(t, "launchItem:a", items[0].UiKey)
	assert.Equal(t, "pkg-b", items[1].PackageId)
	assert.Equal(t, "launchItem:z", items[1].UiKey)
}

func TestListLaunchItemsAppendSkipsInvalidUiEntries(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	body := `{
  "id": "edge",
  "ui": {
    "notLaunch": {"id": "x", "launchUiFunction": "fn"},
    "launchItem:s": "not-a-map",
    "launchItem:n": {"id": 7, "launchUiFunction": "fn"},
    "launchItem:e": {"id": "", "launchUiFunction": "fn"},
    "launchItem:f": {"id": "okbadfn", "launchUiFunction": 3},
    "launchItem:m": {"id": "ok2", "launchUiFunction": "missingFn"},
    "launchItem:ok": {
      "id": "ok3",
      "label": 99,
      "toolTip": true,
      "category": false,
      "launchUiFunction": "fn"
    }
  },
  "function": {"fn": {"cmd": "echo"}}
}`
	assert.NoError(t, os.WriteFile(filepath.Join(root, "apack.json"), []byte(body), 0o644))

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg", Version: "1"}, Path: root},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, "ok3", items[0].LaunchId)
	assert.Equal(t, "", items[0].Label)
	assert.Equal(t, "", items[0].ToolTip)
	assert.Equal(t, "", items[0].Category)
}

func TestListLaunchItemsNullStringFieldsInLaunchItem(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	body := `{
  "id": "nulls",
  "ui": {
    "launchItem:1": {
      "id": "lid",
      "label": null,
      "toolTip": null,
      "category": null,
      "launchUiFunction": "fn"
    }
  },
  "function": {"fn": {"cmd": "echo"}}
}`
	assert.NoError(t, os.WriteFile(filepath.Join(root, "apack.json"), []byte(body), 0o644))
	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg", Version: "1"}, Path: root},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, "", items[0].Label)
	assert.Equal(t, "", items[0].ToolTip)
	assert.Equal(t, "", items[0].Category)
}

func TestListLaunchItemsLinkedEmptyApackAddsNothing(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(root, "empty.json"), []byte("{}"), 0o644))
	link := `{"link": ["empty.json"]}`
	assert.NoError(t, os.WriteFile(filepath.Join(root, "apack-link.json"), []byte(link), 0o644))

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg", Version: "1"}, Path: root},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Empty(t, items)
}

func TestListLaunchItemsSortsSamePackageIdByVersion(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	parent := slttestlib.TempDir(t)
	d1 := filepath.Join(parent, "v1")
	d2 := filepath.Join(parent, "v2")
	assert.NoError(t, os.MkdirAll(d1, 0o755))
	assert.NoError(t, os.MkdirAll(d2, 0o755))
	writeMinimalLaunchApack(t, filepath.Join(d1, "apack.json"), "same", "a")
	writeMinimalLaunchApack(t, filepath.Join(d2, "apack.json"), "same", "a")

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{Id: "root", Version: "0"},
			Path:    parent,
			Subpackages: []metadata.LocalSubPackage{
				{Id: "mylib", Version: "2.0.0", Path: d2},
				{Id: "mylib", Version: "1.0.0", Path: d1},
			},
		},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 2)
	assert.Equal(t, "1.0.0", items[0].PackageVersion)
	assert.Equal(t, "2.0.0", items[1].PackageVersion)
}

func TestListLaunchItemsSortsByUiKeyWhenPackageAndLaunchIdMatch(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	parent := slttestlib.TempDir(t)
	d1 := filepath.Join(parent, "a")
	d2 := filepath.Join(parent, "b")
	assert.NoError(t, os.MkdirAll(d1, 0o755))
	assert.NoError(t, os.MkdirAll(d2, 0o755))
	writeMinimalLaunchApack(t, filepath.Join(d1, "apack.json"), "dup-launch", "z")
	writeMinimalLaunchApack(t, filepath.Join(d2, "apack.json"), "dup-launch", "a")

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{Id: "root", Version: "0"},
			Path:    parent,
			Subpackages: []metadata.LocalSubPackage{
				{Id: "mylib", Version: "2.0.0", Path: d2},
				{Id: "mylib", Version: "2.0.0", Path: d1},
			},
		},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 2)
	assert.Equal(t, "mylib", items[0].PackageId)
	assert.Equal(t, "dup-launch", items[0].LaunchId)
	assert.Equal(t, "launchItem:a", items[0].UiKey)
	assert.Equal(t, "launchItem:z", items[1].UiKey)
}

func TestLaunchUIMapStringNilMap(t *testing.T) {
	assert.Equal(t, "", launchUIMapString(nil, "label"))
}

func TestDedupeLaunchListItemsEmptyAndSingle(t *testing.T) {
	assert.Nil(t, dedupeLaunchListItems(nil))
	assert.Empty(t, dedupeLaunchListItems([]metadata.LaunchListItem{}))
	one := []metadata.LaunchListItem{{LaunchId: "x", PackageId: "p", PackagePath: "/a"}}
	assert.Equal(t, one, dedupeLaunchListItems(one))
}

func TestDedupeLaunchListItemsKeepsDistinctUiKeys(t *testing.T) {
	in := []metadata.LaunchListItem{
		{LaunchId: "same", PackageId: "pkg", PackageVersion: "1", PackagePath: "/x", UiKey: "launchItem:a"},
		{LaunchId: "same", PackageId: "pkg", PackageVersion: "1", PackagePath: "/x", UiKey: "launchItem:b"},
	}
	got := dedupeLaunchListItems(in)
	assert.Len(t, got, 2)
}

func TestDedupeLaunchListItemsCollapsesDifferentPackageIdSamePath(t *testing.T) {
	in := []metadata.LaunchListItem{
		{LaunchId: "device_manager", PackageId: "sdm-cli", PackageVersion: "0.102.3", PackagePath: "/sdm", UiKey: "launchItem"},
		{LaunchId: "device_manager", PackageId: "sdm-mcp", PackageVersion: "0.102.3", PackagePath: "/sdm", UiKey: "launchItem"},
	}
	got := dedupeLaunchListItems(in)
	assert.Len(t, got, 1)
	assert.Equal(t, "sdm-cli", got[0].PackageId)
}
