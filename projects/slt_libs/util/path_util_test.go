/*******************************************************************************
 * @file
 * @brief Tests normalization of recipe paths and derivation of lockfile locations.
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

//Package util unit tests
package util

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

func TestNormalizeLockCreatePaths(t *testing.T) {
	cwd, err := os.Getwd()
	require.NoError(t, err)

	tests := []struct {
		name           string
		fileName       string
		output         string
		expectedFile   string
		expectedOutput string
	}{
		{
			name:           "defaults from current directory",
			fileName:       "",
			output:         "",
			expectedFile:   filepath.Join(cwd, DefaultRecipeFileName),
			expectedOutput: filepath.Join(cwd, "pkg.lock"),
		},
		{
			name:           "derives output from explicit file",
			fileName:       filepath.Join(cwd, "nested", "project.slt"),
			output:         "",
			expectedFile:   filepath.Join(cwd, "nested", "project.slt"),
			expectedOutput: filepath.Join(cwd, "nested", "project.lock"),
		},
		{
			name:           "normalizes relative file and output",
			fileName:       filepath.Join("relative", "pkg.slt"),
			output:         filepath.Join("locks", "pkg.lock"),
			expectedFile:   filepath.Join(cwd, "relative", "pkg.slt"),
			expectedOutput: filepath.Join(cwd, "locks", "pkg.lock"),
		},
		{
			name:           "uses lock extension rule for extensionless file",
			fileName:       filepath.Join(cwd, "pkg"),
			output:         "",
			expectedFile:   filepath.Join(cwd, "pkg"),
			expectedOutput: filepath.Join(cwd, "pkg.lock"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualFile, actualOutput, err := NormalizeLockCreatePaths(tt.fileName, tt.output)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedFile, actualFile)
			assert.Equal(t, tt.expectedOutput, actualOutput)
		})
	}
}

func TestNormalizeLockUpdatePaths(t *testing.T) {
	cwd, err := os.Getwd()
	require.NoError(t, err)

	tests := []struct {
		name           string
		fileName       string
		lockfile       string
		expectedFile   string
		expectedOutput string
	}{
		{
			name:           "defaults from current directory",
			fileName:       "",
			lockfile:       "",
			expectedFile:   filepath.Join(cwd, DefaultRecipeFileName),
			expectedOutput: filepath.Join(cwd, "pkg.lock"),
		},
		{
			name:           "derives lock from explicit recipe file",
			fileName:       filepath.Join(cwd, "nested", "recipe.slt"),
			lockfile:       "",
			expectedFile:   filepath.Join(cwd, "nested", "recipe.slt"),
			expectedOutput: filepath.Join(cwd, "nested", "recipe.lock"),
		},
		{
			name:           "normalizes relative file path",
			fileName:       filepath.Join("relative", "recipe.slt"),
			lockfile:       "",
			expectedFile:   filepath.Join(cwd, "relative", "recipe.slt"),
			expectedOutput: filepath.Join(cwd, "relative", "recipe.lock"),
		},
		{
			name:           "uses explicit lockfile path",
			fileName:       filepath.Join(cwd, "nested", "recipe.slt"),
			lockfile:       filepath.Join("locks", "custom.lock"),
			expectedFile:   filepath.Join(cwd, "nested", "recipe.slt"),
			expectedOutput: filepath.Join(cwd, "locks", "custom.lock"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualFile, actualOutput, err := NormalizeLockUpdatePaths(tt.fileName, tt.lockfile)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedFile, actualFile)
			assert.Equal(t, tt.expectedOutput, actualOutput)
		})
	}
}

func TestDeriveLockFilePath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "returns existing lock path unchanged",
			input:    `C:\temp\pkg.lock`,
			expected: `C:\temp\pkg.lock`,
		},
		{
			name:     "derives lock name from recipe path",
			input:    `C:\temp\pkg.slt`,
			expected: `C:\temp\pkg.lock`,
		},
		{
			name:     "derives lock name from extensionless path",
			input:    `C:\temp\pkg`,
			expected: `C:\temp\pkg.lock`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, DeriveLockFilePath(tt.input))
		})
	}
}

func TestUtilPathMethodsDelegateToPackageFunctions(t *testing.T) {
	utilAPI := NewUtilAPI()

	recipePath, err := utilAPI.NormalizeLockRecipePath("")
	require.NoError(t, err)

	expectedRecipe, err := DefaultRecipePath()
	require.NoError(t, err)
	assert.Equal(t, expectedRecipe, recipePath)
	assert.Equal(t, DeriveLockFilePath(recipePath), utilAPI.DeriveLockFilePath(recipePath))

	absPath, err := utilAPI.NormalizeAbsolutePath(filepath.Join("nested", "pkg.slt"))
	require.NoError(t, err)
	expectedAbs, err := NormalizeAbsolutePath(filepath.Join("nested", "pkg.slt"))
	require.NoError(t, err)
	assert.Equal(t, expectedAbs, absPath)

	createRecipe, createLock, err := utilAPI.NormalizeLockCreatePaths("", "")
	require.NoError(t, err)
	expectedRecipePath, expectedLockPath, err := NormalizeLockCreatePaths("", "")
	require.NoError(t, err)
	assert.Equal(t, expectedRecipePath, createRecipe)
	assert.Equal(t, expectedLockPath, createLock)

	updateRecipe, updateLock, err := utilAPI.NormalizeLockUpdatePaths("", "")
	require.NoError(t, err)
	expectedUpdateRecipe, expectedUpdateLock, err := NormalizeLockUpdatePaths("", "")
	require.NoError(t, err)
	assert.Equal(t, expectedUpdateRecipe, updateRecipe)
	assert.Equal(t, expectedUpdateLock, updateLock)
}

func TestFileExists(t *testing.T) {
	tempFile := filepath.Join(slttestlib.TempDir(t), "exists.txt")
	require.NoError(t, os.WriteFile(tempFile, []byte("x"), 0o644))

	assert.True(t, FileExists(tempFile))
	assert.False(t, FileExists(filepath.Join(slttestlib.TempDir(t), "missing.txt")))
}
