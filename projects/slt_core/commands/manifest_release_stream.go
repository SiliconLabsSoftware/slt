/*******************************************************************************
 * @file
 * @brief Collection of release-stream data from package manifests.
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

//Package commands implementation
package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"slt/slt_core/metadata"
)

// manifestReleaseStreamData holds release-stream values and package id indexes from
// a full manifest directory scan (public + restricted sources when synced).
type manifestReleaseStreamData struct {
	streams           []string
	streamAwareIds    map[string]bool
	manifestIds       map[string]bool
	installableIds    []string
	installableByType map[string]string // id → first-seen PackageType
	// streamPackages maps each release-stream name to installable packages that
	// declare that stream in sltPropertyMap.releaseStream (all versions kept).
	streamPackages map[string][]metadata.Package
}

func (context *Core) collectManifestReleaseStreamData() (manifestReleaseStreamData, error) {
	if context.manifestReleaseStreamScanFn != nil {
		return context.manifestReleaseStreamScanFn()
	}
	return context.scanManifestReleaseStreamData()
}

func (context *Core) scanManifestReleaseStreamData() (manifestReleaseStreamData, error) {
	dirs, err := context.syncManifestDirs()
	if err != nil {
		return manifestReleaseStreamData{}, err
	}

	streamSet := map[string]bool{}
	streamAwareIds := map[string]bool{}
	manifestIds := map[string]bool{}
	installableSet := map[string]bool{}
	installableByType := map[string]string{}
	streamPackages := map[string][]metadata.Package{}
	var installableIds []string

	for _, src := range dirs {
		d, err := os.Open(src.Dir)
		if err != nil {
			return manifestReleaseStreamData{}, err
		}

		manifests, _ := d.Readdirnames(-1)
		d.Close()
		for _, manifest := range manifests {
			fileName := filepath.Join(src.Dir, manifest)
			data, err := context.system.OSReadFile(fileName)
			if err != nil {
				return manifestReleaseStreamData{}, err
			}
			var packages []metadata.Package
			if err = json.Unmarshal(data, &packages); err != nil {
				return manifestReleaseStreamData{}, fmt.Errorf("JSON file %s parsing error: %w", fileName, err)
			}
			for _, pkg := range packages {
				pkg.FillMissingConanReference()
				manifestIds[pkg.Id] = true
				stream := ""
				if raw, ok := pkg.SltPropertyMap[metadata.ReleaseStreamKey]; ok {
					stream = strings.TrimSpace(raw)
					if stream != "" {
						streamSet[stream] = true
						streamAwareIds[pkg.Id] = true
					}
				}
				if !pkg.IsInstallable() || pkg.PackageType == metadata.PackageTypeSystem || pkg.SubPackage {
					continue
				}
				if !installableSet[pkg.Id] {
					installableIds = append(installableIds, pkg.Id)
					installableSet[pkg.Id] = true
					installableByType[pkg.Id] = pkg.PackageType
				}
				if stream != "" {
					streamPackages[stream] = append(streamPackages[stream], pkg)
				}
			}
		}
	}

	streams := make([]string, 0, len(streamSet))
	for stream := range streamSet {
		streams = append(streams, stream)
	}
	return manifestReleaseStreamData{
		streams:           streams,
		streamAwareIds:    streamAwareIds,
		manifestIds:       manifestIds,
		installableIds:    installableIds,
		installableByType: installableByType,
		streamPackages:    streamPackages,
	}, nil
}
