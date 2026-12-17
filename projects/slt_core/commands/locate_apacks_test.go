/*******************************************************************************
 * @file
 * @brief Tests discovery of apacks in installed package locations.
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

// Created by GitHub Copilot
package commands

import (
	"slt/slt_core/metadata"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLocateApacks_HappyPath(t *testing.T) {
	// Save original coreLocateFunc and restore after test
	originalCoreLocateFunc := coreLocateFunc
	defer func() { coreLocateFunc = originalCoreLocateFunc }()

	// Create test apack registry
	apackRegistry := metadata.ApackRegistry{
		"test_pkg1": []metadata.ApackStruct{
			{
				Id:             "test_pkg1",
				PackageVersion: "1.0.0",
				ApackFileName:  "/path/to/test_pkg1.json",
			},
		},
		"test_pkg2": []metadata.ApackStruct{
			{
				Id:             "test_pkg2",
				PackageVersion: "2.0.0",
				ApackFileName:  "/path/to/test_pkg2_v2.json",
			},
			{
				Id:             "test_pkg2",
				PackageVersion: "1.0.0",
				ApackFileName:  "/path/to/test_pkg2_v1.json",
			},
		},
		"test_pkg3": []metadata.ApackStruct{
			{
				Id:             "test_pkg3",
				PackageVersion: "3.0.0",
				ApackFileName:  "/path/to/test_pkg3.json",
			},
		},
	}

	// Mock coreLocateFunc to return test local packages
	coreLocateFunc = func(context *Core, params *locateParams) ([]metadata.LocalPackage, error) {
		return []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:      "test_pkg1",
					Version: "1.0.0",
				},
				Path: "/path/to/test_pkg1",
			},
			{
				Package: metadata.Package{
					Id:      "test_pkg2",
					Version: "2.0.0",
				},
				Path: "/path/to/test_pkg2",
			},
		}, nil
	}

	// Create Core context
	core := &Core{}

	// Create args
	args := Args{
		metadata.ArgSlconfFile: "/path/to/slconf",
		"id":                   "",
		"skipSlconf":           false,
		"locateAll":            false,
	}

	// Execute
	result, slconfFile, err := core.LocateApacks(&apackRegistry, args)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, "/path/to/slconf", slconfFile)
	assert.Equal(t, 2, len(result), "Should return 2 apacks")

	// Verify first apack (single apack in registry)
	assert.Equal(t, "test_pkg1", result[0].Id)
	assert.Equal(t, "1.0.0", result[0].PackageVersion)
	assert.Equal(t, "/path/to/test_pkg1.json", result[0].ApackFileName)

	// Verify second apack (multiple apacks in registry, matches version)
	assert.Equal(t, "test_pkg2", result[1].Id)
	assert.Equal(t, "2.0.0", result[1].PackageVersion)
	assert.Equal(t, "/path/to/test_pkg2_v2.json", result[1].ApackFileName)
}

func TestLocateApacks_WithId(t *testing.T) {
	// Save original coreLocateFunc and restore after test
	originalCoreLocateFunc := coreLocateFunc
	defer func() { coreLocateFunc = originalCoreLocateFunc }()

	// Create test apack registry
	apackRegistry := metadata.ApackRegistry{
		"specific_pkg": []metadata.ApackStruct{
			{
				Id:             "specific_pkg",
				PackageVersion: "1.5.0",
				ApackFileName:  "/path/to/specific.json",
			},
		},
	}

	// Mock coreLocateFunc to return test local package
	coreLocateFunc = func(context *Core, params *locateParams) ([]metadata.LocalPackage, error) {
		// Verify that ids parameter was set correctly
		assert.Equal(t, []string{"specific_pkg"}, params.ids)
		return []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:      "specific_pkg",
					Version: "1.5.0",
				},
				Path: "/path/to/specific_pkg",
			},
		}, nil
	}

	// Create Core context
	core := &Core{}

	// Create args with specific id
	args := Args{
		metadata.ArgSlconfFile: "",
		"id":                   "specific_pkg",
		"skipSlconf":           true,
		"locateAll":            false,
	}

	// Execute
	result, slconfFile, err := core.LocateApacks(&apackRegistry, args)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, "", slconfFile)
	assert.Equal(t, 1, len(result), "Should return 1 apack")
	assert.Equal(t, "specific_pkg", result[0].Id)
	assert.Equal(t, "1.5.0", result[0].PackageVersion)
}

func TestLocateApacks_SkipSlconf(t *testing.T) {
	// Save original coreLocateFunc and restore after test
	originalCoreLocateFunc := coreLocateFunc
	defer func() { coreLocateFunc = originalCoreLocateFunc }()

	// Create test apack registry
	apackRegistry := metadata.ApackRegistry{
		"test_pkg": []metadata.ApackStruct{
			{
				Id:             "test_pkg",
				PackageVersion: "1.0.0",
				ApackFileName:  "/path/to/test.json",
			},
		},
	}

	// Mock coreLocateFunc to verify skipSlconf parameter
	coreLocateFunc = func(context *Core, params *locateParams) ([]metadata.LocalPackage, error) {
		// Verify that useSlconf is false when skipSlconf is true
		assert.False(t, params.useSlconf)
		return []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:      "test_pkg",
					Version: "1.0.0",
				},
				Path: "/path/to/test_pkg",
			},
		}, nil
	}

	// Create Core context
	core := &Core{}

	// Create args with skipSlconf = true
	args := Args{
		metadata.ArgSlconfFile: "",
		"id":                   "",
		"skipSlconf":           true,
		"locateAll":            false,
	}

	// Execute
	result, _, err := core.LocateApacks(&apackRegistry, args)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, 1, len(result))
}

func TestLocateApacks_LocateAll(t *testing.T) {
	// Save original coreLocateFunc and restore after test
	originalCoreLocateFunc := coreLocateFunc
	defer func() { coreLocateFunc = originalCoreLocateFunc }()

	// Create test apack registry
	apackRegistry := metadata.ApackRegistry{
		"test_pkg": []metadata.ApackStruct{
			{
				Id:             "test_pkg",
				PackageVersion: "1.0.0",
				ApackFileName:  "/path/to/test.json",
			},
		},
	}

	// Mock coreLocateFunc to verify locateAll parameter
	coreLocateFunc = func(context *Core, params *locateParams) ([]metadata.LocalPackage, error) {
		// Verify that isLimitVersions is false when locateAll is true
		assert.False(t, params.isLimitVersions)
		return []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:      "test_pkg",
					Version: "1.0.0",
				},
				Path: "/path/to/test_pkg",
			},
		}, nil
	}

	// Create Core context
	core := &Core{}

	// Create args with locateAll = true
	args := Args{
		metadata.ArgSlconfFile: "",
		"id":                   "",
		"skipSlconf":           false,
		"locateAll":            true,
	}

	// Execute
	result, _, err := core.LocateApacks(&apackRegistry, args)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, 1, len(result))
}

func TestLocateApacks_NoMatchingApack(t *testing.T) {
	// Save original coreLocateFunc and restore after test
	originalCoreLocateFunc := coreLocateFunc
	defer func() { coreLocateFunc = originalCoreLocateFunc }()

	// Create test apack registry (doesn't contain the packages returned by coreLocate)
	apackRegistry := metadata.ApackRegistry{
		"other_pkg": []metadata.ApackStruct{
			{
				Id:             "other_pkg",
				PackageVersion: "1.0.0",
				ApackFileName:  "/path/to/other.json",
			},
		},
	}

	// Mock coreLocateFunc to return packages not in registry
	coreLocateFunc = func(context *Core, params *locateParams) ([]metadata.LocalPackage, error) {
		return []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:      "missing_pkg",
					Version: "1.0.0",
				},
				Path: "/path/to/missing_pkg",
			},
		}, nil
	}

	// Create Core context
	core := &Core{}

	// Create args
	args := Args{
		metadata.ArgSlconfFile: "",
		"id":                   "",
		"skipSlconf":           false,
		"locateAll":            false,
	}

	// Execute
	result, _, err := core.LocateApacks(&apackRegistry, args)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, 0, len(result), "Should return empty slice when no matching apacks found")
}

func TestLocateApacks_VersionMismatch(t *testing.T) {
	// Save original coreLocateFunc and restore after test
	originalCoreLocateFunc := coreLocateFunc
	defer func() { coreLocateFunc = originalCoreLocateFunc }()

	// Create test apack registry with different version
	apackRegistry := metadata.ApackRegistry{
		"test_pkg": []metadata.ApackStruct{
			{
				Id:             "test_pkg",
				PackageVersion: "2.0.0",
				ApackFileName:  "/path/to/test_v2.json",
			},
			{
				Id:             "test_pkg",
				PackageVersion: "3.0.0",
				ApackFileName:  "/path/to/test_v3.json",
			},
		},
	}

	// Mock coreLocateFunc to return package with version 1.0.0 (not in registry)
	coreLocateFunc = func(context *Core, params *locateParams) ([]metadata.LocalPackage, error) {
		return []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:      "test_pkg",
					Version: "1.0.0",
				},
				Path: "/path/to/test_pkg",
			},
		}, nil
	}

	// Create Core context
	core := &Core{}

	// Create args
	args := Args{
		metadata.ArgSlconfFile: "",
		"id":                   "",
		"skipSlconf":           false,
		"locateAll":            false,
	}

	// Execute
	result, _, err := core.LocateApacks(&apackRegistry, args)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, 0, len(result), "Should return empty slice when version doesn't match")
}

// Created by GitHub Copilot
func TestLocateApacks_CoreLocateError(t *testing.T) {
	// Save original coreLocateFunc and restore after test
	originalCoreLocateFunc := coreLocateFunc
	defer func() { coreLocateFunc = originalCoreLocateFunc }()

	// Create test apack registry
	apackRegistry := metadata.ApackRegistry{
		"test_pkg": []metadata.ApackStruct{
			{
				Id:             "test_pkg",
				PackageVersion: "1.0.0",
				ApackFileName:  "/path/to/test.json",
			},
		},
	}

	// Mock coreLocateFunc to return an error (line 48)
	coreLocateFunc = func(context *Core, params *locateParams) ([]metadata.LocalPackage, error) {
		return nil, assert.AnError
	}

	// Create Core context
	core := &Core{}

	// Create args
	args := Args{
		metadata.ArgSlconfFile: "",
		"id":                   "",
		"skipSlconf":           false,
		"locateAll":            false,
	}

	// Execute - Should trigger line 49 (error locating packages)
	result, slconfFile, err := core.LocateApacks(&apackRegistry, args)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "", slconfFile)
	assert.Contains(t, err.Error(), "error locating packages")
}

// Created by GitHub Copilot
func TestLocateApacks_ArgumentTypeErrors(t *testing.T) {
	// Create empty apack registry
	apackRegistry := metadata.ApackRegistry{}

	// Create Core context
	core := &Core{}

	// Test all argument type errors in subtests
	testCases := []struct {
		name        string
		args        Args
		expectedErr string
		lineNumber  int
	}{
		{
			name: "SlconfFile wrong type",
			args: Args{
				metadata.ArgSlconfFile: 123, // wrong type: should be string
				"id":                   "",
				"skipSlconf":           false,
				"locateAll":            false,
			},
			expectedErr: "slconfFile",
			lineNumber:  24,
		},
		{
			name: "Id wrong type",
			args: Args{
				metadata.ArgSlconfFile: "",
				"id":                   456, // wrong type: should be string
				"skipSlconf":           false,
				"locateAll":            false,
			},
			expectedErr: "id",
			lineNumber:  28,
		},
		{
			name: "SkipSlconf wrong type",
			args: Args{
				metadata.ArgSlconfFile: "",
				"id":                   "",
				"skipSlconf":           "true", // wrong type: should be bool
				"locateAll":            false,
			},
			expectedErr: "skipSlconf",
			lineNumber:  32,
		},
		{
			name: "LocateAll wrong type",
			args: Args{
				metadata.ArgSlconfFile: "",
				"id":                   "",
				"skipSlconf":           false,
				"locateAll":            "true", // wrong type: should be bool
			},
			expectedErr: "locateAll",
			lineNumber:  36,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Execute
			result, slconfFile, err := core.LocateApacks(&apackRegistry, tc.args)

			// Assert - Should trigger error on the respective line
			assert.Error(t, err, "Line %d should return error for %s", tc.lineNumber, tc.expectedErr)
			assert.Nil(t, result)
			assert.Equal(t, "", slconfFile)
			assert.Contains(t, err.Error(), tc.expectedErr)
		})
	}
}
