/*******************************************************************************
 * @file
 * @brief Creation of ZIP archives.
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

package w_go

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Zips the entire directory, recursively, into a destination file.
// All paths are relativized aginst the root of the directory.
func Zip(sourceDirectory string, destinationFile string) error {
	zipFile, err := os.Create(destinationFile)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	walkFunc := func(filePath string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Base(filePath) == filepath.Base(destinationFile) {
			return nil
		}

		f, err := os.Open(filePath)
		if err != nil {
			return err
		}
		defer f.Close()

		relPath, err := filepath.Rel(sourceDirectory, filePath)
		if err != nil {
			return err
		}

		fh := &zip.FileHeader{
			Name:     relPath,
			Modified: time.Now(),
			Method:   zip.Deflate,
		}
		fw, err := zipWriter.CreateHeader(fh)
		if err != nil {
			return err
		}

		_, err = io.Copy(fw, f)
		if err != nil {
			return err
		}

		return nil
	}

	return filepath.WalkDir(sourceDirectory, walkFunc)
}
