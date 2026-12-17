//go:build windows

/*******************************************************************************
 * @file
 * @brief Tests Windows network path, reparse point, and case comparison rules.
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

package installations

import (
	"io/fs"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/require"
)

func TestNormalizeRejectsUNCPath(t *testing.T) {
	api := &installations{fs: osFilesystem{}}
	_, err := api.normalize(`\\server\share\slt`)
	require.ErrorContains(t, err, "UNC/network")
}

func TestResolveSetReusesUncataloguedSltPathOnWindows(t *testing.T) {
	api := NewInstallationsAPI("")
	path := filepath.Join(slttestlib.TempDir(t), "work", "SLT")

	target, err := api.ResolveSet(Catalog{}, path)

	require.NoError(t, err)
	require.False(t, target.Existing)
	require.Equal(t, path, target.Path)
}

func TestIsPlatformAliasRejectsWindowsReparsePoint(t *testing.T) {
	info := reparsePointFileInfo{FileInfo: fakeFileInfo{}}
	require.True(t, isPlatformAlias(info))
}

func TestIsSystemSymlinkAlias(t *testing.T) {
	require.False(t, isSystemSymlinkAlias("blah"))
}

func TestRejectLinksRejectsWindowsReparsePoint(t *testing.T) {
	api := &installations{fs: stubLstatFS{info: reparsePointFileInfo{FileInfo: fakeFileInfo{}}}}
	err := api.rejectLinks(filepath.Join(slttestlib.TempDir(t), "slt"))
	require.ErrorContains(t, err, "non-local path alias")
}

type fakeFileInfo struct{}

func (fakeFileInfo) Name() string       { return "test" }
func (fakeFileInfo) Size() int64        { return 0 }
func (fakeFileInfo) Mode() fs.FileMode  { return 0 }
func (fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (fakeFileInfo) IsDir() bool        { return false }
func (fakeFileInfo) Sys() any           { return nil }

type reparsePointFileInfo struct{ fs.FileInfo }

func (reparsePointFileInfo) Sys() any {
	return &syscall.Win32FileAttributeData{FileAttributes: syscall.FILE_ATTRIBUTE_REPARSE_POINT}
}
