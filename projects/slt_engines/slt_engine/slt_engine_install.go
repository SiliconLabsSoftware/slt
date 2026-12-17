/*******************************************************************************
 * @file
 * @brief Archive package installation, cache selection, and composite package handling.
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

//Package sltengine implementation - install API
package sltengine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/logger"
	"slt/wing/w_api"
	"strings"
	"time"

	"golang.org/x/exp/slices"
)

type pkgCombo struct {
	sltPkg *metadata.Package
	wPkg   *w_api.WingPackage
}

// InstallPackages func
func (context *SltEngine) InstallPackages(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
	archiveFolder, err := context.configureArchiveCache()
	if err != nil {
		return nil, err
	}

	apackJSON := filepath.Join(archiveFolder, "apack-link.json")
	if context.system.OSIsNotExist(apackJSON) {
		os.WriteFile(apackJSON, []byte(`{"version":"2","link":[{"type":"search"}]}`), 0666)
	}

	ret := make([]metadata.LocalPackage, 0)
	localInfo, err := context.wing.ReadLocalInfo()
	if err != nil {
		return nil, fmt.Errorf("Archive engine error reading local info: %w", err)
	}

	defer func() {
		context.installingPkg = ""
		context.independentPkgs = []metadata.Package{}
	}()

	var sb strings.Builder
	compositePkgs := []pkgCombo{}

	for _, refStr := range params.Refs {
		if context.isCancelled.Load() {
			break
		}
		recipePkg, err := metadata.MakeReсipeFromRef(refStr)
		if err != nil {
			return nil, err
		}
		isForce := params.Force || recipePkg.Force

		ref := metadata.Ref{
			Id:      recipePkg.Id,
			Version: recipePkg.Version,
		}

		var installPkg *w_api.WingPackage
		pkg := metadata.Package{}
		if ref.Version != "" {
			var err error
			pkg, err = metadata.SearchManifestPackage(params.Manifest, ref.Id, recipePkg.ManifestSearchVersion(), recipePkg.ManifestSearchAllowPrerelease())
			if err != nil || context.preparePkgUrl(&pkg, params.ResolveRestrictedURL) != nil {
				if context.remoteInfo == nil {
					if err := context.retrieveRemoteInfo(); err != nil {
						return nil, fmt.Errorf(errorGettingRemoteInfo, err)
					}
				}
				if context.remoteInfo == nil {
					return nil, fmt.Errorf(pkgsNotFound, ref.IdVersion())
				}
				_, _, wPkg := context.searchRemote(&pkg, ref.Id, ref.Version, context.remoteInfo)
				if wPkg == nil {
					return nil, fmt.Errorf("sltEngine: package %s is not found", ref.IdVersion())
				}
				installPkg = wPkg
			} else if installPkg, err = toWingPkg(pkg, context.independentPkgs, isForce); err != nil {
				return nil, err
			} else if len(pkg.Dependencies) > 0 {
				compositePkgs = append(compositePkgs, pkgCombo{
					sltPkg: &pkg,
					wPkg:   installPkg,
				})
				//we will install pkg with deps at the end of installation
				continue
			}
		}

		if err := context.doInstall(&ret, installPkg, &ref, isForce, localInfo, pkg); err != nil {
			sb.WriteString(fmt.Sprintf("sltEngine error install pkg %s: %v\n", ref.IdVersion(), err))
		}
	}

	if context.isCancelled.Load() {
		sb.WriteString(metadata.ErrCancelled.Error())
		return ret, errors.New(sb.String())
	}

	//now installing group pkgs
	if len(compositePkgs) > 0 {
		context.doInstallCompositePkgs(compositePkgs, &ret, params.Force, localInfo, params.Manifest, &sb)
	}

	context.installPostProcessing(compositePkgs, ret)

	context.installingPkg = ""
	var retErr error
	if sb.Len() > 0 {
		retErr = errors.New(sb.String())
	}
	if len(ret) > 0 {
		return ret, retErr
	}
	return nil, retErr
}

// configureArchiveCache binds Wing's process-global download cache to the
// active SLT installation for the current archive operation.
func (context *SltEngine) configureArchiveCache() (string, error) {
	archiveSetting, err := context.util.GetConfigVal("archiveCacheFolder")
	if err != nil {
		return "", fmt.Errorf("sltEngine error: cannot detect cache folder: %w", err)
	}

	archiveFolder := filepath.Join(context.util.SltDir(), archiveSetting)
	if err = context.wing.EnsureDirectory(archiveFolder); err != nil {
		return "", fmt.Errorf("sltEngine error: cannot detect create folder %s, error: %w", archiveFolder, err)
	}
	context.wing.SetDownloadCacheDirectory(archiveFolder)
	return archiveFolder, nil
}

func checkForTheNewerVersion(subPkg metadata.Package, ret *[]metadata.LocalPackage) string {
	archive := subPkg.GetArchive()
	if archive == nil {
		return ""
	}
	if !archive.ForceClean {
		return ""
	}
	idx := slices.IndexFunc(*ret, func(d metadata.LocalPackage) bool {
		return subPkg.Id == d.Id
	})
	if idx == -1 {
		return ""
	}
	subPkgVersion, err := metadata.PkgSemVer(subPkg.Version, subPkg.InstallerType)
	if err != nil {
		logger.LogError("sltEngine error: cannot parse subPkgVersion %s: %v", subPkg.Version, err)
		return ""
	}
	installedPkgVersion, err := metadata.PkgSemVer((*ret)[idx].Version, (*ret)[idx].InstallerType)
	if err != nil {
		logger.LogError("sltEngine error: cannot parse installedPkgVersion %s: %v", subPkg.Version, err)
		return ""
	}
	if installedPkgVersion.GreaterThan(subPkgVersion) {
		return (*ret)[idx].Version
	}
	return ""
}

const errorMessage = "sltEngine doInstallCompositePkgs %s missing dependency: %s\n"

func (context *SltEngine) doInstallCompositePkgs(compositePkgs []pkgCombo, ret *[]metadata.LocalPackage, force bool,
	localInfo *w_api.WingLocalInfo, manifest []metadata.Package, sb *strings.Builder) {
	for _, compositePkg := range compositePkgs {
		//first check all the sub-pkgs are installed
		subPkgsInstalled := true
		forceClean := true
		if compositePkg.sltPkg == nil {
			continue
		}
		for _, subPkg := range compositePkg.sltPkg.Dependencies {
			idx := slices.IndexFunc(*ret, func(d metadata.LocalPackage) bool {
				return subPkg.Id == d.Id && (subPkg.Version == d.Version || subPkg.Version == "")
			})
			if idx == -1 {
				//first check if the subpkg is already installed
				idx := slices.IndexFunc(localInfo.Packages, func(p *w_api.WingLocalPackage) bool {
					return subPkg.Id == p.Id && (subPkg.Version == p.Version || subPkg.Version == "")
				})
				if idx != -1 {
					//the subpkg is already installed; apply the same rule as for subpkgs installed in this run:
					//a versioned (non force-clean) subpackage keeps the composite pkg versioned
					if manifestSubPkg, err := metadata.SearchManifestPackage(manifest, subPkg.Id, subPkg.Version, false); err == nil &&
						manifestSubPkg.SubPackage && !localInfo.Packages[idx].ForceClean {
						forceClean = false
					}
					continue
				}
				manifestPkg, err := metadata.SearchManifestPackage(manifest, subPkg.Id, subPkg.Version, false)
				if err != nil {
					sb.WriteString(fmt.Sprintf(errorMessage, compositePkg.sltPkg.IdVersion(), subPkg.IdVersion()))
					subPkgsInstalled = false
					break
				}
				if len(manifestPkg.Dependencies) == 0 && manifestPkg.InstallerType == compositePkg.sltPkg.InstallerType {
					if newerVersion := checkForTheNewerVersion(manifestPkg, ret); newerVersion != "" {
						sb.WriteString(fmt.Sprintf(errorMessage, compositePkg.sltPkg.IdVersion(), subPkg.IdVersion()))
						sb.WriteString(fmt.Sprintf("Only single installation of %s is allowed and newer version: %s is already installed\n", manifestPkg.Id, newerVersion))
						subPkgsInstalled = false
					} else {
						//or error otherwise
						sb.WriteString(fmt.Sprintf(errorMessage, compositePkg.sltPkg.IdVersion(), subPkg.IdVersion()))
						subPkgsInstalled = false
						break
					}
				}
			} else if (*ret)[idx].SubPackage && !(*ret)[idx].Overwrite {
				forceClean = false
			}
		}
		if subPkgsInstalled {
			if forceClean && compositePkg.wPkg != nil {
				compositePkg.wPkg.ForceClean = true
			}
			if err := context.doInstall(ret, compositePkg.wPkg, &metadata.Ref{
				Id: compositePkg.sltPkg.Id, Version: compositePkg.sltPkg.Version,
			}, force, localInfo, *compositePkg.sltPkg); err != nil {
				sb.WriteString(fmt.Sprintf("sltEngine error install pkg %s: %v\n", compositePkg.sltPkg.IdVersion(), err))
			}
		} else {
			sb.WriteString(fmt.Sprintf("sltEngine error composite package %s was not installed\n", compositePkg.sltPkg.IdVersion()))
		}
	}
}

func (context *SltEngine) doInstall(ret *[]metadata.LocalPackage, installPkg *w_api.WingPackage,
	ref *metadata.Ref, force bool, localInfo *w_api.WingLocalInfo, manifestPkg metadata.Package) error {
	idVer := ref.Id + "/" + ref.Version
	logger.Log("ArchiveEngine doInstall: %s", idVer)
	installTime := time.Now()
	if installPkg != nil {
		fmt.Printf("Installing package %s, url: %s\n", installPkg.Id, installPkg.Url)
	}
	wLocal, err := context.wing.InstallPackage(ref.Id, ref.Version, force, nil, context.remoteInfo, localInfo, installPkg)
	if err != nil {
		logger.LogError("ArchiveEngine doInstall %s: error: %v", idVer, err)
		return err
	} else if wLocal != nil {
		logger.Log("ArchiveEngine doInstall for %s: took ms: %d", idVer, time.Since(installTime).Milliseconds())

		*ret = append(*ret, metadata.LocalPackage{
			Package: metadata.Package{
				Id:                wLocal.Id,
				InstallerType:     metadata.ArchiveEngine,
				Label:             wLocal.Name,
				Version:           wLocal.Version,
				Tags:              wLocal.Tags,
				CompatibleVersion: wLocal.CompatibleVersion,
				Description:       manifestPkg.Description,
				SubPackage:        manifestPkg.SubPackage,
				SltPropertyMap:    manifestPkg.SltPropertyMap,
				Hidden:            manifestPkg.Hidden,
				SaveContent:       manifestPkg.SaveContent,
				ShortcutConfigs:   manifestPkg.ShortcutConfigs,
			},
			Path:         wLocal.InstallPath,
			DownloadFile: wLocal.DownloadFile,
			Overwrite:    wLocal.ForceClean,
			Content:      wLocal.Content,
		})
	}
	if context.progressInfo != nil {
		context.progressInfo.UpdateProgress(ref.Id, ref.Version)
	}
	return nil
}

func (context *SltEngine) installPostProcessing(compositePkgs []pkgCombo, ret []metadata.LocalPackage) {
	//post processing; special logic for Archives Group packages
	//we need to store the installed subpackges for GroupPackage to be able to uninstall the entire group
	for _, compositePkg := range compositePkgs {
		idx1 := slices.IndexFunc(ret, func(p metadata.LocalPackage) bool {
			return p.Id == compositePkg.sltPkg.Id && p.Version == compositePkg.sltPkg.Version
		})
		if idx1 != -1 {
			//we found group in the installed pkgs; we need to populate dependencies for it
			for _, depsPkg := range compositePkg.sltPkg.Dependencies {
				idx2 := slices.IndexFunc(ret, func(p metadata.LocalPackage) bool {
					return p.Id == depsPkg.Id && (p.Version == depsPkg.Version || depsPkg.Version == "")
				})
				if idx2 != -1 {
					//we found candidate for dependencies, now check it if is independent pkg
					idx3 := slices.IndexFunc(context.independentPkgs, func(p metadata.Package) bool {
						return p.Id == depsPkg.Id && (p.Version == depsPkg.Version || depsPkg.Version == "")
					})
					if idx3 == -1 {
						//not independent pkg, let's save it as dependency to current group
						if ret[idx1].Subpackages == nil {
							ret[idx1].Subpackages = []metadata.LocalSubPackage{}
						}
						ret[idx1].Subpackages = append(ret[idx1].Subpackages, metadata.LocalSubPackage{
							Id:      ret[idx2].Id,
							Version: ret[idx2].Version,
							Path:    ret[idx2].Path,
						})
						ret[idx2].SubPackage = true
					}
				}
			}
		}
	}
}

func (context *SltEngine) getInstallPath(wLocal *w_api.WingLocalPackage, archiveFolder string) (string, error) {
	installPath := wLocal.InstallPath
	if installPath == "" && wLocal.DownloadFile != "" {
		folderZip, err := context.wing.GetFolderFromZip(wLocal.DownloadFile)
		if err != nil {
			return "", err
		}
		return filepath.Join(archiveFolder, folderZip), nil
	} else if installPath != "" {
		installPathBase := filepath.Base(filepath.Dir(installPath))
		archiveBase := filepath.Base(archiveFolder)
		if installPathBase == archiveBase {
			return installPath, nil
		}
		folderZip, err := context.wing.GetFolderFromZip(wLocal.DownloadFile)
		if err != nil {
			return "", err
		}
		return filepath.Join(installPath, folderZip), nil
	}
	return "", fmt.Errorf("cannot determine the install path for %s", wLocal.Id)
}

func (context *SltEngine) preparePkgUrl(p *metadata.Package, resolver enginesapi.RestrictedURLResolver) error {
	if p == nil {
		return fmt.Errorf("null pointer to metadata.Package")
	}
	if (len(p.Dependencies) > 0 && len(p.Archives) == 0) || p.IsVirtual() {
		return nil
	}
	idx := slices.IndexFunc(p.Archives, func(a metadata.Archive) bool {
		return (a.OS == "*" && a.Arch == "*") || (a.OS == runtime.GOOS && a.Arch == runtime.GOARCH)
	})
	if idx == -1 {
		return fmt.Errorf("Package %s, version %s does not contain the archive for target OS", p.Id, p.Version)
	}

	if p.RequiresAuth() {
		if resolver == nil {
			return fmt.Errorf("package %s is restricted and requires authentication; please log in first", p.Id)
		}
		downloadURL, err := resolver(p.Archives[idx].URL)
		if err != nil {
			return fmt.Errorf("failed to resolve restricted URL for package %s: %w", p.Id, err)
		}
		p.Archives[idx].URL = downloadURL
		return nil
	}

	if p.Archives[idx].URL != "*" && !strings.HasPrefix(p.Archives[idx].URL, "http") {
		completeUrl, err := makeUrlFromBase(p.Archives[idx].URL, context.util, p.SourceUrl)
		if err != nil {
			return fmt.Errorf("cannot create complete URL, file: %s, %w", p.Archives[idx].URL, err)
		}
		p.Archives[idx].URL = completeUrl
	}

	return context.system.VerifyUrl(p.Archives[idx].URL)
}

func toWingPkg(pkg metadata.Package, independentPkgs []metadata.Package, force bool) (*w_api.WingPackage, error) {
	wPkg := w_api.WingPackage{
		Id:                pkg.Id,
		Name:              pkg.Label,
		Version:           pkg.Version,
		Os:                runtime.GOOS,
		Arch:              runtime.GOARCH,
		CompatibleVersion: pkg.CompatibleVersion,
	}
	wPkg.Tags = append(wPkg.Tags, pkg.Tags...)

	if (len(pkg.Dependencies) > 0 && len(pkg.Archives) == 0) || pkg.IsVirtual() {
		wPkg.Url = "*"
		wPkg.Os = "*"
		wPkg.Arch = "*"
	} else {
		idx := slices.IndexFunc(pkg.Archives, func(a metadata.Archive) bool {
			return (runtime.GOOS == a.OS && runtime.GOARCH == a.Arch) || (a.OS == "*" && a.Arch == "*")
		})
		if idx == -1 {
			return nil, fmt.Errorf("%s and %s not supported by %s package", runtime.GOOS, runtime.GOARCH, pkg.Id)
		}

		wPkg.Url = pkg.Archives[idx].URL
		wPkg.Dir = pkg.Archives[idx].Dir
		wPkg.Content = pkg.Archives[idx].Content
		wPkg.SaveContent = pkg.SaveContent
		wPkg.Build = pkg.Archives[idx].Build
		wPkg.ReadmeUrl = pkg.Archives[idx].ReadmeUrl
		// The installer treats pkg.ForceClean as a request to install every package into the same non-versioned
		// directory. We do not want to do that when the user requests '--force' because the user is simply asking
		// to reinstall the same package.
		wPkg.ForceClean = pkg.Archives[idx].ForceClean
		wPkg.Hash = pkg.Archives[idx].Signature
	}

	idx := slices.IndexFunc(independentPkgs, func(p metadata.Package) bool { return p.Id == wPkg.Id && p.Version == wPkg.Version })
	if idx != -1 {
		wPkg.IndependentPackage = true
	}

	return &wPkg, nil
}
