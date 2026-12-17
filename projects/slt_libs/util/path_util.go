/*******************************************************************************
 * @file
 * @brief Normalization of recipe paths and derivation of lockfile locations.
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
	"os"
	"path/filepath"
	"strings"
)

const DefaultRecipeFileName = "pkg.slt"

// DefaultRecipePath returns the default recipe path in the current working directory.
func DefaultRecipePath() (string, error) {
	currentDir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(currentDir, DefaultRecipeFileName), nil
}

// NormalizeAbsolutePath converts a relative path to an absolute path.
func NormalizeAbsolutePath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	return filepath.Abs(path)
}

// NormalizeLockRecipePath defaults empty input to DefaultRecipePath and normalizes to absolute.
func NormalizeLockRecipePath(recipePath string) (string, error) {
	if recipePath == "" {
		return DefaultRecipePath()
	}
	return NormalizeAbsolutePath(recipePath)
}

// DeriveLockFilePath returns the sibling lockfile path for a recipe file.
func DeriveLockFilePath(recipePath string) string {
	if strings.HasSuffix(recipePath, ".lock") {
		return recipePath
	}
	return filepath.Join(filepath.Dir(recipePath), lockFileBasename(recipePath))
}

func lockFileBasename(recipePath string) string {
	baseName := filepath.Base(recipePath)
	if pos := strings.LastIndexByte(baseName, '.'); pos != -1 {
		return baseName[:pos] + ".lock"
	}
	return baseName + ".lock"
}

// NormalizeLockCreatePaths normalizes recipe and output paths for lock create.
func NormalizeLockCreatePaths(recipePath, outputPath string) (string, string, error) {
	var err error
	recipePath, err = NormalizeLockRecipePath(recipePath)
	if err != nil {
		return "", "", err
	}

	if outputPath == "" {
		outputPath = DeriveLockFilePath(recipePath)
	} else {
		outputPath, err = NormalizeAbsolutePath(outputPath)
		if err != nil {
			return "", "", err
		}
	}

	return recipePath, outputPath, nil
}

// NormalizeLockUpdatePaths normalizes the recipe path and lock path for lock update.
// When lockfilePath is empty, the sibling lock path is derived from the recipe.
func NormalizeLockUpdatePaths(recipePath, lockfilePath string) (string, string, error) {
	var err error
	recipePath, err = NormalizeLockRecipePath(recipePath)
	if err != nil {
		return "", "", err
	}

	if lockfilePath == "" {
		lockfilePath = DeriveLockFilePath(recipePath)
	} else {
		lockfilePath, err = NormalizeAbsolutePath(lockfilePath)
		if err != nil {
			return "", "", err
		}
	}

	return recipePath, lockfilePath, nil
}

// FileExists reports whether path exists and is accessible.
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (i *Util) NormalizeAbsolutePath(path string) (string, error) {
	return NormalizeAbsolutePath(path)
}

func (i *Util) NormalizeLockRecipePath(recipePath string) (string, error) {
	return NormalizeLockRecipePath(recipePath)
}

func (i *Util) DeriveLockFilePath(recipePath string) string {
	return DeriveLockFilePath(recipePath)
}

func (i *Util) NormalizeLockCreatePaths(recipePath, outputPath string) (string, string, error) {
	return NormalizeLockCreatePaths(recipePath, outputPath)
}

func (i *Util) NormalizeLockUpdatePaths(recipePath, lockfilePath string) (string, string, error) {
	return NormalizeLockUpdatePaths(recipePath, lockfilePath)
}

func (i *Util) FileExists(path string) bool {
	return FileExists(path)
}
