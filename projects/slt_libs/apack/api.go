/*******************************************************************************
 * @file
 * @brief The apack execution interface and dependency constructors.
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

//Package apack implementation

package apack

import (
	"slt/slt_core/metadata"
	"slt/slt_libs/util"
)

// ApackAPI interface
type ApackAPI interface {
	RunEngine(engineName string, functionName string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error)
	RunApack(apackFilename string, functionName string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error)
	RunCliFunc(cliFuncName string, apack *metadata.ApackStruct, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error)
	LaunchUI(path string, launchId string, params *metadata.ApackParams) (string, error)
	ListLaunchItems() ([]metadata.LaunchListItem, error)
	Cancel() error
	CreateApackRegistry(toolsPkgsMap metadata.ToolsPackagesMap) (*metadata.ApackRegistry, error)
	LoadApackRegistry() (*metadata.ApackRegistry, error)
	PrepareExe(exeName string, apack *metadata.ApackStruct) (*metadata.ApackExecutableData, error)
	RunApackFunc(apack *metadata.ApackStruct, functionName string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error)
	FindApackWithFunction(pkg metadata.LocalPackage, functionName string) (*metadata.ApackStruct, bool)
	// ScanPackageApacks scans the package directory for apack files without using the registry.
	ScanPackageApacks(pkg metadata.LocalPackage) ([]metadata.ApackStruct, error)
}

// Apack struct
type Apack struct {
	cmdUtil CmdUtilAPI
	util    util.UtilAPI
	wing    util.WingGoAPI
	system  util.SystemAPI

	currentCmd    CmdAPI
	apackRegistry *metadata.ApackRegistry
	// apackRegistryDir identifies the active installation that produced
	// apackRegistry. A different active directory invalidates the cache.
	apackRegistryDir string
}

// NewApackAPI func
func NewApackAPI() ApackAPI {
	return &Apack{
		cmdUtil: NewCmdUtilAPI(),
		util:    util.NewUtilAPI(),
		wing:    util.NewWingGoAPI(),
		system:  util.NewSystemAPI(),
	}
}

// NewApackAPIExt func
func NewApackAPIExt(c CmdUtilAPI, u util.UtilAPI, w util.WingGoAPI, s util.SystemAPI) ApackAPI {
	return &Apack{
		cmdUtil: c,
		util:    u,
		wing:    w,
		system:  s,
	}
}
