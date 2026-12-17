/*******************************************************************************
 * @file
 * @brief Asset synchronization and file locking interfaces.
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

//Package assets implementation
package assets

import (
	"slt/slt_libs/util"

	"github.com/rogpeppe/go-internal/lockedfile"
)

// AssetTypeManifest const
const AssetTypeManifest = "assetsManifest"

// AssetTypeGui const
const AssetTypeGui = "assetsGui"

// AssetTypeSettings const
const AssetTypeSettings = "assetsSettings"

// AssetsAPI interface
type AssetsAPI interface {
	SyncAssetByType(assetType string) (string, error)
	// SyncAssetByURL syncs one manifest URL. assetURL is used for cache-path identity and zip detection.
	// downloadURL overrides the actual HTTP download URL (empty means use assetURL).
	// timestampDownloadURL overrides the timestamp download URL (empty means derive from assetURL).
	SyncAssetByURL(assetURL string, downloadURL string, timestampDownloadURL string) (string, error)
}

// Assets struct
type Assets struct {
	util      util.UtilAPI
	wing      util.WingGoAPI
	system    util.SystemAPI
	fileMutex FileMutexAPI
}

// NewAssetsAPI constructor
func NewAssetsAPI() AssetsAPI {
	return &Assets{
		util:      util.NewUtilAPI(),
		wing:      util.NewWingGoAPI(),
		system:    util.NewSystemAPI(),
		fileMutex: NewFileMutexAPI(),
	}
}

// FileMutexAPI interface
type FileMutexAPI interface {
	Lock(path string) (unlock func(), err error)
}

// FileMutex struct
type FileMutex struct{}

// NewFileMutexAPI constructor
func NewFileMutexAPI() FileMutexAPI {
	return &FileMutex{}
}

// Lock func
func (i *FileMutex) Lock(path string) (unlock func(), err error) {
	mutex := lockedfile.MutexAt(path)
	return mutex.Lock()
}
