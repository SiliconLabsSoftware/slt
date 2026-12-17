/*******************************************************************************
 * @file
 * @brief Listing and extraction of ZIP archive entries.
 *******************************************************************************
 * # License
 * <b>Copyright 2023 Silicon Laboratories Inc. www.silabs.com</b>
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
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

func Unzip(src string, dest string) error {
	dest = filepath.Clean(dest) + string(os.PathSeparator)

	r, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("unzip: error opening zip file %s: %w", src, err)
	}
	defer r.Close()

	if err = os.MkdirAll(dest, 0755); err != nil {
		return fmt.Errorf("unzip: error creating destination directory %s: %w", dest, err)
	}

	// First pass: validate all paths and create directories without opening
	// zip entries, since directory metadata is available from the file header.
	for _, f := range r.File {
		if GetCancelToken() {
			return nil
		}
		destinationFile := filepath.Join(dest, f.Name)
		if !strings.HasPrefix(destinationFile, dest) {
			return fmt.Errorf("unzip: %s: illegal file path", destinationFile)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(destinationFile, f.Mode()); err != nil {
				return fmt.Errorf("unzip: error creating destination directory %s: %w", destinationFile, err)
			}
		}
	}

	// Second pass: extract files and symlinks in parallel using a worker pool.
	// Parallel reads from the zip archive are safe because each zip.File.Open()
	// creates an independent SectionReader using ReadAt on the underlying file.
	numWorkers := runtime.NumCPU()
	sem := make(chan struct{}, numWorkers)
	errs := make(chan error, len(r.File))
	var wg sync.WaitGroup

	for _, f := range r.File {
		if GetCancelToken() {
			break
		}
		if f.FileInfo().IsDir() {
			continue
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(f *zip.File) {
			defer wg.Done()
			defer func() { <-sem }()
			if !GetCancelToken() {
				if err := extractZipEntry(f, dest); err != nil {
					errs <- err
				}
			}
		}(f)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		return err
	}
	return nil
}

func extractZipEntry(f *zip.File, dest string) error {
	destinationFile := filepath.Join(dest, f.Name)
	if !strings.HasPrefix(destinationFile, dest) {
		return fmt.Errorf("extractZipEntry %s: illegal file path", destinationFile)
	}

	rc, err := f.Open()
	if err != nil {
		return fmt.Errorf("extractZipEntry: error opening zip file %s: %w", f.Name, err)
	}
	defer rc.Close()

	if f.Mode()&fs.ModeSymlink != 0 {
		linkContent, err := io.ReadAll(rc)
		if err != nil {
			return fmt.Errorf("extractZipEntry: error reading symlink content %s: %w", f.Name, err)
		}

		os.Remove(destinationFile)

		if err = os.Symlink(string(linkContent), destinationFile); err != nil {
			return fmt.Errorf("extractZipEntry: error creating symlink %s: %w", destinationFile, err)
		}
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(destinationFile), os.ModePerm); err != nil {
		return fmt.Errorf("extractZipEntry: error creating destination directory %s: %w", filepath.Dir(destinationFile), err)
	}
	outFile, err := os.OpenFile(destinationFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
	if err != nil {
		return fmt.Errorf("extractZipEntry: error opening destination file %s: %w", destinationFile, err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, rc)
	if err != nil {
		return fmt.Errorf("extractZipEntry: error copying file %s to %s: %w", outFile.Name(), f.Name, err)
	}
	return nil
}

// GetFolderFromZip gets first folder from within zip archive
func GetFolderFromZip(src string) (string, error) {
	r, err := zip.OpenReader(src)
	if err != nil {
		return "", err
	}
	defer r.Close()

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			return f.FileInfo().Name(), nil
		}
		rootDir := filepath.Dir(f.Name)
		if rootDir != "." {
			prevDir := rootDir
			for {
				rootDir = filepath.Dir(prevDir)
				if rootDir == "." {
					return prevDir, nil
				}
				prevDir = rootDir
			}
		}
	}
	return "", nil
}

func ListZipFiles(src string, dest string) ([]string, error) {
	r, err := zip.OpenReader(src)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	files := make([]string, 0)
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		files = append(files, filepath.Join(dest, f.Name))
	}
	return files, nil
}
