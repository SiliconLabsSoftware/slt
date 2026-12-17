/*******************************************************************************
 * @file
 * @brief Synchronized reading and writing of local package metadata.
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

//Package util implementation
package util

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/rogpeppe/go-internal/lockedfile"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

// ReadLocals : return local packages info
func (i *Util) ReadLocals() ([]metadata.LocalPackage, error) {
	var ret []metadata.LocalPackage

	// Keep the file, lock, and any cleanup writeback in one active-installation
	// snapshot when another process changes the catalog concurrently.
	sltDir := i.SltDir()
	localFilename := filepath.Join(sltDir, "local.json")
	if i.system.OSIsNotExist(localFilename) {
		return []metadata.LocalPackage{}, nil
	}

	lockFile := filepath.Join(sltDir, "local.lock")
	unlockFunc, err := fileMutexLockFunc(i, lockFile)
	if err != nil {
		return nil, fmt.Errorf("ReadLocals: lock file %s creation error: %w", lockFile, err)
	}
	defer i.FileMutexUnlock(unlockFunc, lockFile)

	data, err := i.system.OSReadFile(localFilename)
	if err != nil {
		return nil, fmt.Errorf("error reading file %s: %w", localFilename, err)
	}

	if err := json.Unmarshal(data, &ret); err != nil {
		return nil, fmt.Errorf("JSON file %s parsing error: %w", localFilename, err)
	}

	updateRequired := false
	//cleanup missed pkgs
	if !isTestMode {
		for idx := len(ret) - 1; idx >= 0; idx-- {
			if i.system.OSIsNotExist(ret[idx].Path) {
				ret = append(ret[:idx], ret[idx+1:]...)
				updateRequired = true
				continue
			}
			if ret[idx].Content != "" {
				contentPath := filepath.Join(ret[idx].Path, ret[idx].Content)
				if i.system.OSIsNotExist(contentPath) {
					ret = append(ret[:idx], ret[idx+1:]...)
					updateRequired = true
					continue
				}
			}
			for idxSubPkg := len(ret[idx].Subpackages) - 1; idxSubPkg >= 0; idxSubPkg-- {
				if i.system.OSIsNotExist(ret[idx].Subpackages[idxSubPkg].Path) {
					ret[idx].Subpackages = append(ret[idx].Subpackages[:idxSubPkg], ret[idx].Subpackages[idxSubPkg+1:]...)
					updateRequired = true
				}
			}
		}
	}

	sort.Slice(ret, func(i, j int) bool {
		return ret[i].Id < ret[j].Id
	})

	if updateRequired {
		// Lock is still held - call unlocked version to avoid deadlock
		return ret, i.saveLocalsUnlocked(sltDir, ret)
	}

	return ret, nil
}

// SaveLocals - saves pkg to local.json (acquires lock)
func (i *Util) SaveLocals(pkgs []metadata.LocalPackage) error {
	// Keep the lock and atomic replacement in one active-installation snapshot.
	sltDir := i.SltDir()
	lockFile := filepath.Join(sltDir, "local.lock")
	unlockFunc, err := fileMutexLockFunc(i, lockFile)
	if err != nil {
		return fmt.Errorf("SaveLocals: lock file %s creation error: %w", lockFile, err)
	}
	defer i.FileMutexUnlock(unlockFunc, lockFile)
	return i.saveLocalsUnlocked(sltDir, pkgs)
}

// saveLocalsUnlocked - internal function that saves without acquiring lock
// Caller must hold the lock before calling this function
func (i *Util) saveLocalsUnlocked(sltDir string, pkgs []metadata.LocalPackage) error {
	localCopy := filepath.Join(sltDir, "local.json.copy")
	local := filepath.Join(sltDir, "local.json")

	f, err := i.system.OSCreate(localCopy)
	if err != nil {
		return fmt.Errorf("SaveLocals: failed to create temp file %s: %w", localCopy, err)
	}
	defer func() {
		f.Close()
		os.Remove(localCopy)
	}()

	data, err := json.MarshalIndent(pkgs, "", " ")
	if err != nil {
		return fmt.Errorf("JSON parsing error: %w", err)
	}

	if _, err = i.system.FileWrite(f, data); err != nil {
		return fmt.Errorf("SaveLocals: failed to write to %s: %w", localCopy, err)
	}

	if err = f.Close(); err != nil {
		return fmt.Errorf("SaveLocals: failed to close %s: %w", localCopy, err)
	}

	if err = i.system.OSRename(localCopy, local); err != nil {
		return fmt.Errorf("SaveLocals: failed to rename %s to %s: %w", localCopy, local, err)
	}

	return nil
}

var fileMutexLockFunc = (*Util).FileMutexLock

// FileMutexLock - lock file creating and waiting on mutex on it
// Retries a few times to handle race conditions with concurrent lock file deletion on Windows
func (i *Util) FileMutexLock(lockPath string) (func(), error) {
	dir := filepath.Dir(lockPath)
	if i.system.OSIsNotExist(dir) {
		logger.Log("FileMutexLock: directory %s does not exist", dir)
		err := i.system.OSMkdirAll(dir, 0755)
		if err != nil {
			logger.LogError("FileMutexLock: failed to create directory %s: %v", dir, err)
			return nil, err
		}
	}

	mutex := lockedfile.MutexAt(lockPath)

	const maxRetries = 5
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		unlock, err := mutex.Lock()
		if err == nil {
			return unlock, nil
		}
		logger.LogError("FileMutexLock: error locking file %s: %v", lockPath, err)
		logger.LogError("FileMutexLock: retrying... (attempt %d of %d)", attempt+1, maxRetries)
		lastErr = err
		// Brief sleep before retry - increases slightly each attempt
		time.Sleep(time.Duration(100*(attempt+1)) * time.Millisecond)
	}
	return nil, lastErr
}

// FileMutexUnlock - removing lock
func (i *Util) FileMutexUnlock(unlock func(), lockFilename string) {
	if unlock != nil {
		unlock()
	}
	//os.Remove(lockFilename)
}

// GetDistro : get distro info from remote
func (i *Util) GetDistro() (*metadata.Distro, error) {
	distroURI, err := i.GetConfigVal("distroUri")
	if err != nil {
		return nil, err
	}

	if distroURI == "" {
		return nil, nil
	}

	distroURL, err := url.Parse(distroURI)
	if err != nil {
		return nil, err
	}

	var body []byte
	if distroURL.Scheme == "file" {
		if i.system.OSIsNotExist(distroURL.Path) {
			return nil, fmt.Errorf("distro file %s does not exist", distroURL.Path)
		}
		if body, err = i.system.OSReadFile(distroURL.Path); err != nil {
			return nil, fmt.Errorf("distro file %s read error: %w", distroURL.Path, err)
		}
	} else {
		resp, err := http.Get(distroURI)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, err = i.system.IOReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("util.GetDistro url: %s; error: %w", distroURI, err)
		}
	}
	var distro *metadata.Distro
	if err = json.Unmarshal(body, &distro); err != nil {
		return nil, fmt.Errorf("`remotes` slt response %s parsing error: %w", string(body), err)
	}
	if len(distro.Sites) == 0 {
		return nil, fmt.Errorf("distro %s does not contain sites info", distroURI)
	}
	return distro, nil
}

const uncPrefix = "\\\\?\\"

// ConvertToFromUnc - convert path to UNC or normal one
// useUncOutput- is set to true - the output will be in UNC format
func (i *Util) ConvertToFromUnc(useUncOutput bool, path string) string {
	//if string is a UNC one
	if strings.HasPrefix(path, uncPrefix) {
		if useUncOutput {
			return path
		}
		return strings.Replace(path, uncPrefix, "", 1)
	}
	//if string is a normal one
	if useUncOutput {
		return uncPrefix + path
	}
	return path
}

// UpdateDependenciesWithLocalPkgs sets LocalPackage for each dependency - if it exists in localPkgs
func (i *Util) UpdateDependenciesWithLocalPkgs(res []metadata.Dependency, localPkgs []metadata.LocalPackage) {
	mapKeys, mapRefs := localPackagesToMaps(localPkgs)
	var apply func([]metadata.Dependency)
	apply = func(deps []metadata.Dependency) {
		for i := range deps {
			var localPkg *metadata.LocalPackage
			var ok bool
			if deps[i].InstallerType == metadata.ArchiveEngine || deps[i].Path != "" {
				if deps[i].Reference != "" {
					localPkg, ok = mapRefs[deps[i].Reference]
				} else {
					localPkg, ok = mapKeys[localPkgKey{id: deps[i].Id, version: deps[i].Version}]
				}
				if ok {
					deps[i].LocalPackage = localPkg
					if deps[i].Path == "" {
						deps[i].Path = localPkg.Path
					}
					if deps[i].Reference == "" {
						deps[i].Reference = localPkg.Reference
					}
					if deps[i].PackageType == "" {
						deps[i].PackageType = localPkg.PackageType
					}
				}
			}
			if len(deps[i].CrossBoundary) > 0 {
				apply(deps[i].CrossBoundary)
			}
		}
	}
	apply(res)
}

type localPkgKey struct {
	id, version string
}

type localPkgMapKeys map[localPkgKey]*metadata.LocalPackage
type localPkgMapRefs map[string]*metadata.LocalPackage

// localPackagePathIndex maps id+version to Path. First entry in localPkgs wins for a given key
// (same order as slices.IndexFunc in a linear search).
func localPackagesToMaps(localPkgs []metadata.LocalPackage) (localPkgMapKeys, localPkgMapRefs) {
	mapKeys := localPkgMapKeys{}
	mapRefs := localPkgMapRefs{}
	for i := range localPkgs {
		p := localPkgs[i]
		if p.Reference != "" {
			if _, ok := mapRefs[p.Reference]; !ok {
				mapRefs[p.Reference] = &p
			}
		} else {
			k := localPkgKey{id: p.Id, version: p.Version}
			if _, ok := mapKeys[k]; !ok {
				mapKeys[k] = &p
			}
		}
	}
	return mapKeys, mapRefs
}
