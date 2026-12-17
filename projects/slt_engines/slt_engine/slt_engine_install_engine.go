/*******************************************************************************
 * @file
 * @brief Retrieval and installation of installer engines from manifest sources.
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

//Package sltengine implementation - install engine API
package sltengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slt/slt_core/metadata"
	"slt/slt_libs/assets"
	"slt/slt_libs/logger"
	"slt/slt_libs/util"
	"strings"

	"golang.org/x/exp/slices"
)

// InstallEngineParams struct
// contains the parameters for the InstallEngine function
type InstallEngineParams struct {
	EngineName    string
	EngineVersion string
	// InstallDir is the active installation directory captured by Engine Manager
	// for this install or update operation.
	InstallDir string
	Wing       util.WingGoAPI
	System     util.SystemAPI
	Util       util.UtilAPI
	Manifest   []metadata.Package
	Assets     assets.AssetsAPI
}

// InstallEngine func installs an engine from the manifest or remotes
func InstallEngine(params *InstallEngineParams) (*metadata.LocalPackage, error) {
	localPkg := metadata.LocalPackage{}
	pkgUrl := ""
	pkgVersion := ""
	pkgSignature := ""
	manifest := params.Manifest
	var err error

	if manifest == nil {
		logger.Log("manifest is not provided, retrieving it via assets")
		if params.Assets == nil {
			params.Assets = assets.NewAssetsAPI()
		}
		manifest, err = retrieveManifest(params)
		if err != nil {
			strErr := fmt.Sprintf("cannot retrieve manifest: %v", err)
			logger.LogError(strErr)
			return nil, errors.New(strErr)
		}
	}

	pkgUrl, pkgVersion, pkgSignature, err = searchEngineInManifest(params.EngineName, params.EngineVersion, manifest)
	if err != nil {
		logger.Log("cannot find %s engine version %s in manifest: %v, let's try to find it on remotes", params.EngineName, params.EngineVersion, err)
		distroURI, err := params.Util.GetConfigVal("distroUri")
		if err != nil || distroURI == "" {
			if err != nil {
				logger.LogError("error getting distroURI: %v", err)
			}
			strErr := fmt.Sprintf("distroURI is not set, cannot find %s engine version %s on remotes", params.EngineName, params.EngineVersion)
			logger.LogError(strErr)
			return nil, errors.New(strErr)
		}
		params.Wing.SetRootDistroUrl(distroURI)
		wRemoteInfo, url, err := params.Wing.ReadRemoteInfo()
		if err != nil {
			strErr := fmt.Sprintf("installEngine error while reading remote url %s: %v", url, err)
			logger.LogError(strErr)
			return nil, errors.New(strErr)
		}
		wPkg, err := params.Wing.SearchClosestPackage(params.EngineName, params.EngineVersion, wRemoteInfo, false)
		if err != nil {
			pkgRef := params.EngineName
			if params.EngineVersion != "" {
				pkgRef = fmt.Sprintf("%s/%s", params.EngineName, params.EngineVersion)
			}
			strErr := fmt.Sprintf("InstallEngine: engine %s not found on remotes: %v", pkgRef, err)
			logger.LogError(strErr)
			return nil, errors.New(strErr)
		}
		pkgUrl = wPkg.Url
		pkgVersion = wPkg.Version
		pkgSignature = wPkg.Hash
	} else {
		if !strings.HasPrefix(pkgUrl, "http") {
			pkgUrl, err = makeUrlFromBase(pkgUrl, params.Util, engineSourceURL(params.EngineName, params.EngineVersion, manifest))
			if err != nil {
				return nil, fmt.Errorf("package %s: cannot make URL for %s: %w", params.EngineName, pkgUrl, err)
			}
		}
	}

	tempDir, err := os.MkdirTemp(os.TempDir(), params.EngineName)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tempDir)
	target := filepath.Join(tempDir, filepath.Base(pkgUrl))
	if err = params.Wing.DownloadFileFromURL(pkgUrl, target, pkgSignature); err != nil {
		return nil, err
	}
	if params.InstallDir == "" {
		return nil, errors.New("InstallEngine: active installation directory is required")
	}
	dir := filepath.Join(params.InstallDir, "engines", params.EngineName)
	// when updating engine, remove all existing files
	if !params.System.OSIsNotExist(dir) {
		if err = params.Util.CleanupDir(dir); err != nil {
			return nil, err
		}
	}
	if err = params.Wing.Unzip(target, dir); err != nil {
		return nil, err
	}
	localPkg.Id = params.EngineName
	localPkg.InstallerType = metadata.ArchiveEngine
	localPkg.Version = pkgVersion
	localPkg.Path = dir
	localPkg.Hidden = true
	return &localPkg, nil
}

func engineSourceURL(engineName string, engineVersion string, manifest []metadata.Package) string {
	engine, err := metadata.SearchManifestPackage(manifest, engineName, engineVersion, false)
	if err != nil {
		return ""
	}
	return engine.SourceUrl
}

func searchEngineInManifest(engineName string, engineVersion string, manifest []metadata.Package) (string, string, string, error) {
	pkgRef := engineName
	if engineVersion != "" {
		pkgRef = fmt.Sprintf("%s/%s", engineName, engineVersion)
	}
	engine, err := metadata.SearchManifestPackage(manifest, engineName, engineVersion, false)
	if err != nil {
		strErr := fmt.Sprintf("cannot find engine %s in manifest: %v", pkgRef, err)
		logger.LogError(strErr)
		return "", "", "", errors.New(strErr)
	}
	idx := slices.IndexFunc(engine.Archives, func(a metadata.Archive) bool {
		return (a.OS == runtime.GOOS && a.Arch == "") || (a.OS == runtime.GOOS && a.Arch == runtime.GOARCH)
	})
	if idx == -1 {
		strErr := fmt.Sprintf("cannot find engine %s in manifest: no URL found for %s-%s", pkgRef, runtime.GOOS, runtime.GOARCH)
		logger.LogError(strErr)
		return "", "", "", errors.New(strErr)
	}
	return engine.Archives[idx].URL, engine.Version, engine.Archives[idx].Signature, nil
}

func retrieveManifest(params *InstallEngineParams) ([]metadata.Package, error) {
	dir, err := params.Assets.SyncAssetByType(assets.AssetTypeManifest)
	if err != nil {
		return nil, err
	}
	d, err := params.System.OSOpen(dir)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	manifests, err := d.Readdirnames(-1)
	if err != nil {
		return nil, err
	}
	var res []metadata.Package
	for _, manifest := range manifests {
		if filepath.Ext(manifest) != ".json" {
			continue
		}
		var pkgsRaw []metadata.Package
		fileName := filepath.Join(dir, manifest)

		data, err := params.System.OSReadFile(fileName)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &pkgsRaw); err != nil {
			return nil, fmt.Errorf("JSON file %s parsing error: %w", fileName, err)
		}
		res = append(res, pkgsRaw...)
	}
	return res, nil
}
