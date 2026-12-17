/*******************************************************************************
 * @file
 * @brief The web utility interface and shared SLT version state.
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

package webutil

import (
	"slt/slt_core/commands"
	"slt/slt_libs/assets"
	"slt/slt_libs/util"
	"slt/slt_web_server/api/presenter"
)

var utilAPI util.UtilAPI
var assetsAPI assets.AssetsAPI
var coreAPI commands.CoreAPI

// sltVersion is the SLT executable version, set from the CLI before the daemon runs.
var sltVersion string

var guiDirs map[string]string
var settingsMap map[string]map[string]string
var settingsDIR string

type WebUtilAPI interface {
	GetGuiDir() (string, error)
	GetCoreInstance(clientId string, progress presenter.Progress) (commands.CoreAPI, error)
}

type webUtilAPI struct {
}

// SetSltVersion stores the SLT executable version for Core instances created by the web server.
func SetSltVersion(version string) {
	sltVersion = version
}

// GetSltVersion returns the stored SLT executable version.
func GetSltVersion() string {
	return sltVersion
}

func NewWebUtilAPI() WebUtilAPI {
	utilAPI = util.NewUtilAPI()
	coreAPI = commands.NewCoreAPI()
	coreAPI.SetSltVersion(sltVersion)
	assetsAPI = assets.NewAssetsAPI()
	return &webUtilAPI{}
}
