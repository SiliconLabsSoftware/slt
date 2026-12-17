/*******************************************************************************
 * @file
 * @brief Filesystem operations used to create, inspect, and delete installation roots.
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
	"os"
)

// filesystem is the narrow filesystem seam used by installation lifecycle and
// path validation code. It keeps failure tests deterministic without importing
// the broader util package.
type filesystem interface {
	MkdirAll(string, fs.FileMode) error
	Stat(string) (fs.FileInfo, error)
	Lstat(string) (fs.FileInfo, error)
	ReadDir(string) ([]os.DirEntry, error)
	CreateTemp(string, string) (*os.File, error)
	Remove(string) error
	RemoveAll(string) error
	Rename(string, string) error
}

type osFilesystem struct{}

func (osFilesystem) MkdirAll(path string, perm fs.FileMode) error { return os.MkdirAll(path, perm) }
func (osFilesystem) Stat(path string) (fs.FileInfo, error)        { return os.Stat(path) }
func (osFilesystem) Lstat(path string) (fs.FileInfo, error)       { return os.Lstat(path) }
func (osFilesystem) ReadDir(path string) ([]os.DirEntry, error)   { return os.ReadDir(path) }
func (osFilesystem) CreateTemp(dir, pattern string) (*os.File, error) {
	return os.CreateTemp(dir, pattern)
}
func (osFilesystem) Remove(path string) error             { return os.Remove(path) }
func (osFilesystem) RemoveAll(path string) error          { return os.RemoveAll(path) }
func (osFilesystem) Rename(oldPath, newPath string) error { return os.Rename(oldPath, newPath) }
