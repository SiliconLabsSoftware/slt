/*******************************************************************************
 * @file
 * @brief Resolution of archive package dependencies from remote and local metadata.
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

//Package sltengine implementation - dependencies API
package sltengine

import (
	"fmt"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/logger"
	"slt/slt_libs/util"

	"golang.org/x/exp/slices"
)

// GetDependencies func
func (context *SltEngine) GetDependencies(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
	localPkgs := params.LocalPkgs
	manifestOnly := isManifestOnlyEngine(params.EngineOps)
	// manifest-only mode must not use the offline local-cache path or remotes.
	isOffline := isOfflineEngine(params.EngineOps) && !manifestOnly
	var localPkgsChan <-chan util.AsyncResult
	if localPkgs == nil {
		localPkgsChan = util.RunAsync(func() ([]metadata.LocalPackage, error) {
			return context.util.ReadLocals()
		}, isUnitTestEnvironment)
	} else {
		localPkgsChan = nil
	}

	context.independentPkgs = []metadata.Package{}
	isForce := false
	offlineArchivePkgs := []metadata.Package{}
	if isOffline {
		var err error
		localPkgs, err = extractLocalPkgs(localPkgs, localPkgsChan)
		if err != nil {
			return nil, fmt.Errorf("sltEngine: error reading local packages: %w", err)
		}
		localPkgsChan = nil
		offlineArchivePkgs = localArchivePackages(localPkgs)
	}

	res := []metadata.Dependency{}
	for _, recipePkg := range params.RecipePkgs {
		if recipePkg.Force {
			isForce = true
		}
		if context.isCancelled.Load() {
			return nil, metadata.ErrCancelled
		}
		//current logic - we are adding current pkg to dependencies list
		//since GetDependencies build the complete list of pkgs to be installed
		selfDependency := metadata.Dependency{
			CrossBoundary: []metadata.Dependency{},
		}
		resolveBase := resolveParams{
			manifest:           params.Manifest,
			offlineArchivePkgs: offlineArchivePkgs,
			isOffline:          isOffline,
			manifestOnly:       manifestOnly,
		}
		rootResolve := resolveBase
		rootResolve.id = recipePkg.Id
		rootResolve.version = recipePkg.Version
		rootResolve.isLatest = true
		manifestPkg, err := context.resolveArchivePackage(rootResolve)
		if err != nil {
			return nil, err
		}

		selfDependency.Id = recipePkg.Id
		selfDependency.Version = manifestPkg.Version
		selfDependency.InstallerType = manifestPkg.InstallerType
		selfDependency.PackageType = manifestPkg.PackageType
		selfDependency.Reference = archiveDependencyReference(selfDependency.Id, selfDependency.Version)
		res = appendDependency(res, selfDependency)
		selfIdx := len(res) - 1
		if len(manifestPkg.Dependencies) > 0 {
			for _, dep := range manifestPkg.Dependencies {
				depResolve := resolveBase
				depResolve.id = dep.Id
				depResolve.version = dep.Version
				depResolve.isLatest = dep.IsLatest()
				depPkg, err := context.resolveArchiveDependencyPackage(depResolve)
				if err != nil {
					return nil, err
				}
				if depPkg.SubPackage == false {
					context.independentPkgs = append(context.independentPkgs, metadata.Package{
						Id:      depPkg.Id,
						Version: depPkg.Version,
					})
				}

				dependency := metadata.Dependency{
					Id:            depPkg.Id,
					Version:       depPkg.Version,
					InstallerType: depPkg.InstallerType,
					PackageType:   depPkg.PackageType,
					Reference:     archiveDependencyReference(depPkg.Id, depPkg.Version),
				}

				if dependency.InstallerType != selfDependency.InstallerType {
					//if installer type is not Archive - this is cross boundary deps for the parent pkg (selfDependency)
					res[selfIdx].CrossBoundary = append(res[selfIdx].CrossBoundary, dependency)
				} else {
					//if same installer type - we need to recursively scan for any sub-dependencies and cross boundaries
					subDeps, err := context.buildDependenciesWithResolver(params.Manifest, offlineArchivePkgs, depPkg, isOffline, manifestOnly)
					if err != nil {
						return nil, err
					}
					for _, subDep := range subDeps {
						subDependency := metadata.Dependency{
							Id:            subDep.Id,
							Version:       subDep.Version,
							InstallerType: subDep.InstallerType,
							PackageType:   subDep.PackageType,
							Reference:     archiveDependencyReference(subDep.Id, subDep.Version),
						}
						if subDependency.InstallerType == dependency.InstallerType {
							res = appendDependency(res, subDependency)
						} else {
							dependency.CrossBoundary = appendDependency(dependency.CrossBoundary, subDependency)
						}
					}
					res = appendDependency(res, dependency)
				}
			}
		}
	}

	if localPkgsChan != nil {
		var errChan error
		localPkgs, errChan = extractLocalPkgs(localPkgs, localPkgsChan)
		if errChan != nil {
			logger.LogError("Error extracting local packages: %v", errChan)
		}
	}
	if !isForce {
		context.util.UpdateDependenciesWithLocalPkgs(res, localPkgs)
	}
	return res, nil
}

type localPkgKey struct {
	id, version string
}

type localPkgMap map[localPkgKey]*metadata.LocalPackage

// extra logic to avoid duplicates
func appendDependency(slice []metadata.Dependency, elem metadata.Dependency) []metadata.Dependency {
	idx := slices.IndexFunc(slice, func(p metadata.Dependency) bool { return p.Id == elem.Id && p.Version == elem.Version })
	if idx == -1 {
		return append(slice, elem)
	}
	return slice
}

func archiveDependencyReference(id string, version string) string {
	if version == "" {
		return id
	}
	return fmt.Sprintf("%s/%s", id, version)
}

func isOfflineEngine(engineOps *enginesapi.EngineOptions) bool {
	if engineOps == nil || engineOps.Options == nil {
		return false
	}
	val, ok := engineOps.Options["offline"].(bool)
	return ok && val
}

func isManifestOnlyEngine(engineOps *enginesapi.EngineOptions) bool {
	if engineOps == nil || engineOps.Options == nil {
		return false
	}
	val, ok := engineOps.Options[enginesapi.EngineOptionsManifestOnly].(bool)
	return ok && val
}

func extractLocalPkgs(localPkgs []metadata.LocalPackage, localPkgsChan <-chan util.AsyncResult) ([]metadata.LocalPackage, error) {
	if localPkgsChan == nil {
		return localPkgs, nil
	}
	return util.ExtractAsyncData[[]metadata.LocalPackage](<-localPkgsChan, "ReadLocals")
}

func localArchivePackages(localPkgs []metadata.LocalPackage) []metadata.Package {
	ret := make([]metadata.Package, 0, len(localPkgs))
	for _, localPkg := range localPkgs {
		if localPkg.InstallerType != metadata.ArchiveEngine {
			continue
		}
		ret = append(ret, *localPkg.ConvertToPackage())
	}
	return ret
}

// resolveParams holds inputs for archive package resolution helpers.
type resolveParams struct {
	// manifest is the package set searched for online / manifest-only resolution
	// (generic or lock-manifest).
	manifest []metadata.Package
	// offlineArchivePkgs is the local-cache archive set used when isOffline is true.
	offlineArchivePkgs []metadata.Package
	// isOffline searches offlineArchivePkgs instead of remotes on miss.
	isOffline bool
	// manifestOnly searches only manifest; never remotes or offline locals.
	manifestOnly bool
	// id is the package id to resolve.
	id string
	// version is the requested version / constraint string.
	version string
	// allowVersionMismatchFallback (deps only): if SearchManifestPackage returns a
	// package whose Version differs from version and isLatest is false, reject that
	// hit and fall through (remotes when online; fail when manifestOnly).
	allowVersionMismatchFallback bool
	// isLatest is true when the request means "latest" (empty or "~" version).
	isLatest bool
}

func (context *SltEngine) resolveArchivePackage(p resolveParams) (metadata.Package, error) {
	idVersion := archiveDependencyReference(p.id, p.version)
	if p.manifestOnly {
		pkg, err := metadata.SearchManifestPackage(p.manifest, p.id, p.version, false)
		if err == nil && (!p.allowVersionMismatchFallback || p.isLatest || p.version == pkg.Version) {
			return pkg, nil
		}
		// Only an engine root may use a single-version lock pin by ID.
		// Requirements declared by Archive packages keep their normal version checks.
		if !p.allowVersionMismatchFallback {
			var pin *metadata.Package
			for i := range p.manifest {
				if p.manifest[i].Id != p.id {
					continue
				}
				if pin != nil {
					pin = nil
					break // Ambiguous pin: keep the original failure below.
				}
				pin = &p.manifest[i]
			}
			if pin != nil {
				if archive := pin.GetArchive(); archive != nil && archive.ForceClean {
					note := fmt.Sprintf("%s: using locked %s; recipe specifies %s.", p.id, pin.Version, p.version)
					if context.progressInfo == nil {
						fmt.Println(note)
					} else {
						context.progressInfo.ReportProgess(note)
					}
					return *pin, nil
				}
			}
		}
		return metadata.Package{}, fmt.Errorf(pkgsNotFound, idVersion)
	}

	searchPkgs := p.manifest
	if p.isOffline {
		searchPkgs = p.offlineArchivePkgs
	}

	pkg, err := metadata.SearchManifestPackage(searchPkgs, p.id, p.version, false)
	if err == nil && (!p.allowVersionMismatchFallback || p.isLatest || p.version == pkg.Version) {
		return pkg, nil
	}
	if p.isOffline {
		return metadata.Package{}, fmt.Errorf(pkgsNotFound, idVersion)
	}
	if err := context.retrieveRemoteInfo(); err != nil {
		return metadata.Package{}, fmt.Errorf(errorGettingRemoteInfo, err)
	}
	if context.remoteInfo == nil {
		return metadata.Package{}, fmt.Errorf(pkgsNotFound, idVersion)
	}
	if ok, _, _ := context.searchRemote(&pkg, p.id, p.version, context.remoteInfo); !ok {
		return metadata.Package{}, fmt.Errorf("sltEngine: cannot find archive package '%s' on remotes", idVersion)
	}
	return pkg, nil
}

func (context *SltEngine) resolveArchiveDependencyPackage(p resolveParams) (metadata.Package, error) {
	if p.manifestOnly {
		p.offlineArchivePkgs = nil
		p.isOffline = false
		p.allowVersionMismatchFallback = true
		return context.resolveArchivePackage(p)
	}
	if !p.isOffline {
		p.offlineArchivePkgs = nil
		p.allowVersionMismatchFallback = true
		return context.resolveArchivePackage(p)
	}

	if pkg, err := metadata.SearchManifestPackage(p.offlineArchivePkgs, p.id, p.version, false); err == nil {
		return pkg, nil
	}
	pkg, err := metadata.SearchManifestPackage(p.manifest, p.id, p.version, false)
	if err == nil && pkg.InstallerType != metadata.ArchiveEngine {
		return pkg, nil
	}
	return metadata.Package{}, fmt.Errorf(pkgsNotFound, archiveDependencyReference(p.id, p.version))
}

func (context *SltEngine) buildDependencies(manifest []metadata.Package, pkg metadata.Package) ([]metadata.Dependency, error) {
	return context.buildDependenciesManifestOnly(manifest, pkg)
}

func (context *SltEngine) buildDependenciesManifestOnly(manifest []metadata.Package, pkg metadata.Package) ([]metadata.Dependency, error) {
	visited := make(map[string]bool)
	return context.buildDependenciesManifestOnlyRecursive(manifest, pkg, visited)
}

func (context *SltEngine) buildDependenciesManifestOnlyRecursive(
	manifest []metadata.Package,
	pkg metadata.Package,
	visited map[string]bool,
) ([]metadata.Dependency, error) {
	res := make([]metadata.Dependency, 0)
	pkgKey := fmt.Sprintf("%s@%s", pkg.Id, pkg.Version)
	if visited[pkgKey] {
		return res, nil
	}
	visited[pkgKey] = true

	for _, dep := range pkg.Dependencies {
		depPkg, err := metadata.SearchManifestPackage(manifest, dep.Id, dep.Version, false)
		if err != nil {
			return nil, fmt.Errorf("sltEngine: package %s not found in manifest", dep.IdVersion())
		}
		dependency := metadata.Dependency{
			Id:            depPkg.Id,
			Version:       depPkg.Version,
			InstallerType: depPkg.InstallerType,
			PackageType:   depPkg.PackageType,
			Reference:     archiveDependencyReference(depPkg.Id, depPkg.Version),
		}
		if depPkg.SubPackage == false {
			context.independentPkgs = append(context.independentPkgs, metadata.Package{
				Id:      depPkg.Id,
				Version: depPkg.Version,
			})
		}
		subDeps, err := context.buildDependenciesManifestOnlyRecursive(manifest, depPkg, visited)
		if err != nil {
			return nil, err
		}
		res = append(res, dependency)
		res = append(res, subDeps...)
	}
	return res, nil
}

func (context *SltEngine) buildDependenciesWithResolver(
	manifest []metadata.Package,
	offlineArchivePkgs []metadata.Package,
	pkg metadata.Package,
	isOffline bool,
	manifestOnly bool,
) ([]metadata.Dependency, error) {
	visited := make(map[string]bool)
	return context.buildDependenciesRecursive(manifest, offlineArchivePkgs, pkg, visited, isOffline, manifestOnly)
}

func (context *SltEngine) buildDependenciesRecursive(
	manifest []metadata.Package,
	offlineArchivePkgs []metadata.Package,
	pkg metadata.Package,
	visited map[string]bool,
	isOffline bool,
	manifestOnly bool,
) ([]metadata.Dependency, error) {
	res := make([]metadata.Dependency, 0)
	// Create a unique key for this package (id + version)
	pkgKey := fmt.Sprintf("%s@%s", pkg.Id, pkg.Version)
	// Check for circular dependency
	if visited[pkgKey] {
		return res, nil
	}
	visited[pkgKey] = true

	for _, dep := range pkg.Dependencies {
		depPkg, err := context.resolveArchiveDependencyPackage(resolveParams{
			manifest:           manifest,
			offlineArchivePkgs: offlineArchivePkgs,
			isOffline:          isOffline,
			manifestOnly:       manifestOnly,
			id:                 dep.Id,
			version:            dep.Version,
			isLatest:           dep.IsLatest(),
		})
		if err != nil {
			return nil, err
		}
		dependency := metadata.Dependency{
			Id:            depPkg.Id,
			Version:       depPkg.Version,
			InstallerType: depPkg.InstallerType,
			PackageType:   depPkg.PackageType,
			Reference:     archiveDependencyReference(depPkg.Id, depPkg.Version),
		}
		if depPkg.SubPackage == false {
			context.independentPkgs = append(context.independentPkgs, metadata.Package{
				Id:      depPkg.Id,
				Version: depPkg.Version,
			})
		}
		subDeps, err := context.buildDependenciesRecursive(manifest, offlineArchivePkgs, depPkg, visited, isOffline, manifestOnly)
		if err != nil {
			return nil, err
		}
		res = append(res, dependency)
		res = append(res, subDeps...)
	}
	return res, nil
}
