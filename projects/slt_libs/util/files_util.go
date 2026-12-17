/*******************************************************************************
 * @file
 * @brief Cleanup and ZIP archiving of directory contents.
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

package util

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var osRemoveAll = os.RemoveAll

// CleanupDir - cleans the given dir
func (i *Util) CleanupDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	names, _ := d.Readdirnames(-1)
	for _, name := range names {
		err = osRemoveAll(filepath.Join(dir, name))
		if err != nil {
			return err
		}
	}
	return nil
}

// ZipDir - zips given dir into given name
func (i *Util) ZipDir(dir string, name string) (string, error) {
	if i.system.OSIsNotExist(dir) {
		return "", fmt.Errorf("dir does not exist: %s", dir)
	}
	parent := filepath.Dir(dir)
	zipName := filepath.Join(parent, name)
	zipFile, err := i.system.OSCreate(zipName)
	if err != nil {
		return "", err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	walker := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		file, err := i.system.OSOpen(path)
		if err != nil {
			return err
		}
		defer file.Close()
		base := filepath.Base(path)
		f, err := i.system.ZipWriterCreate(zipWriter, base)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, file)
		if err != nil {
			return err
		}
		return nil
	}
	err = filepath.Walk(dir, walker)
	return zipName, err
}
