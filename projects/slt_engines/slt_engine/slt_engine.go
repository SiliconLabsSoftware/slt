/*******************************************************************************
 * @file
 * @brief Archive installer engine setup and retrieval of remote distribution information.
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

//Package sltengine implementation
package sltengine

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"sync/atomic"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/logger"
	"slt/slt_libs/util"
	"slt/wing/w_api"
	"slt/wing/w_go"
)

const pkgsNotFound = "sltEngine: package %s not found"
const errorGettingRemoteInfo = "sltEngine: error getting remote info: %w"

// isUnitTestEnvironment is set true for the sltengine package test binary via TestMain (slt_engine_test.go).
var isUnitTestEnvironment bool

// SltEngine struct
type SltEngine struct {
	util   util.UtilAPI
	system util.SystemAPI
	wing   util.WingGoAPI
	//states
	remotesURL      []string
	installingPkg   string
	remoteInfo      []*w_api.WingSite
	progressInfo    *metadata.ProgressInfo
	independentPkgs []metadata.Package
	isCancelled     atomic.Bool
	baseUrl         string
}

// NewSltEngine SltEngine constructor
func NewSltEngine() enginesapi.EngineAPI {
	return &SltEngine{
		util:   util.NewUtilAPI(),
		system: util.NewSystemAPI(),
		wing:   util.NewWingGoAPI(),
	}
}

// NewSltEngineExt SltEngine test constructor
func NewSltEngineExt(utilAPI util.UtilAPI, sysAPI util.SystemAPI, wingAPI util.WingGoAPI) SltEngine {
	return SltEngine{
		util:   utilAPI,
		system: sysAPI,
		wing:   wingAPI,
	}
}

// Remotes API implementation
func (context *SltEngine) Remotes() ([]string, error) {
	distro, err := context.util.GetDistro()
	if err != nil {
		return nil, err
	}
	if distro == nil {
		return nil, nil
	}
	distroURI, err := context.util.GetConfigVal("distroUri")
	if err != nil {
		return nil, err
	}

	var ret = make([]string, 0)
	for _, site := range distro.Sites {
		if len(site.URL) == 0 {
			return nil, fmt.Errorf("distro %s site %s does not contain URL", distroURI, site.Id)
		}
		_, err := url.ParseRequestURI(site.URL)
		if err != nil {
			i := strings.LastIndex(distroURI, "/")
			remote := distroURI[0:i+1] + site.URL
			ret = append(ret, remote)
		} else {
			ret = append(ret, site.URL)
		}
	}
	return ret, nil
}

func (context *SltEngine) searchRemote(pkg *metadata.Package, id string, version string, wRemoteInfo []*w_api.WingSite) (bool, *w_api.WingGroup, *w_api.WingPackage) {
	wCompositePkg, _ := context.wing.SearchClosestCompositePackage(id, version, wRemoteInfo, false)
	if wCompositePkg != nil {
		pkg.Dependencies = make([]metadata.DependencyManifest, 0)
		pkg.Id = wCompositePkg.Id
		pkg.Version = wCompositePkg.Version
		pkg.InstallerType = metadata.ArchiveEngine
		for _, groupItem := range wCompositePkg.GroupPackages {
			pkg.Dependencies = append(pkg.Dependencies, metadata.DependencyManifest{
				Id:      groupItem.Id,
				Version: groupItem.Version,
			})
		}
		return true, wCompositePkg, nil
	}
	wPkg, _ := context.wing.SearchClosestPackage(id, version, wRemoteInfo, false)
	if wPkg != nil && context.verifyWingPkgUrl(wPkg) == nil {
		pkg.Id = wPkg.Id
		pkg.Version = wPkg.Version
		pkg.InstallerType = metadata.ArchiveEngine
		pkg.Dependencies = make([]metadata.DependencyManifest, 0)

		if wPkg.IndependentPackage == true {
			context.independentPkgs = append(context.independentPkgs, metadata.Package{
				Id:      wPkg.Id,
				Version: wPkg.Version,
			})
		}
		return true, nil, wPkg
	}
	return false, nil, nil
}

func (context *SltEngine) retrieveRemoteInfo() error {
	if context.remoteInfo == nil {
		distroUrl, err := context.util.GetConfigVal("distroUri")
		if err != nil {
			return err
		}
		if len(distroUrl) == 0 {
			context.remoteInfo = nil
			return nil
		}
		context.wing.SetRootDistroUrl(distroUrl)
		context.remoteInfo, _, err = context.wing.ReadRemoteInfo()
		if err != nil {
			return fmt.Errorf("Archive engine error reading remote info %s: %w", distroUrl, err)
		}
	}
	return nil
}

func makeUrlFromBase(filePath string, utilAPI util.UtilAPI, sourceUrls ...string) (string, error) {
	var err error
	var val string
	if len(sourceUrls) > 0 && sourceUrls[0] != "" {
		val = sourceUrls[0]
	} else if val, err = utilAPI.GetConfigVal("assetsManifest"); err != nil {
		return "", fmt.Errorf("cannot get assetsManifest config: %w", err)
	}
	url, err := url.Parse(val)
	if err != nil {
		return "", fmt.Errorf("cannot make URL for %s: %w", val, err)
	}
	baseURL := fmt.Sprintf("%s://%s%s", url.Scheme, url.Host, path.Dir(url.Path))
	return fmt.Sprintf("%s/%s", baseURL, filePath), nil
}

// Version func
func (context *SltEngine) Version() (string, error) {
	return "", errors.New("version cmd is not supported for embedded engine")
}

func (context *SltEngine) printProgress(s string) {
	if context.progressInfo != nil && context.progressInfo.ProgressConsumer != nil {
		if context.installingPkg != "" && !strings.Contains(s, context.installingPkg) {
			s = fmt.Sprintf("%s: %s", context.installingPkg, s)
		}
		context.progressInfo.ReportProgess(s)
	}
}

// SetProgressInfo func
func (context *SltEngine) SetProgressInfo(pi *metadata.ProgressInfo) {
	context.progressInfo = pi
	w_go.SetLineConsumer(context.printProgress)
}

func (context *SltEngine) readRemoteInfo() {
	distroURI, err := context.util.GetConfigVal("distroUri")
	if err != nil {
		logger.LogError("cannot get distroUri setting: %v", err)
		return
	}
	if len(distroURI) == 0 {
		context.remoteInfo = nil
		return
	}
	context.wing.SetRootDistroUrl(distroURI)
	var urlInfo *url.URL
	context.remoteInfo, urlInfo, err = context.wing.ReadRemoteInfo()
	if err != nil {
		if urlInfo != nil {
			logger.LogError("Archive engine error reading remote info, urlInfo %s: %v", urlInfo.String(), err)
		} else {
			logger.LogError("Archive engine error reading remote info%v", err)
		}
		context.remoteInfo = nil
	}
}

func (context *SltEngine) resetRemoteInfo() {
	context.remoteInfo = nil
}

func (context *SltEngine) verifyWingPkgUrl(p *w_api.WingPackage) error {
	if p == nil {
		return fmt.Errorf("null pointer to WingPackage")
	}
	return context.system.VerifyUrl(p.Url)
}

// Cancel func
func (context *SltEngine) Cancel(userConsole bool) error {
	//mutex not needed here - managed by core
	context.isCancelled.Store(true)
	context.wing.SetCancel(true)
	return nil
}

// ResetCancel func
func (context *SltEngine) ResetCancel() {
	context.isCancelled.Store(false)
	context.wing.SetCancel(false)
}

// DownloadMetadata func -not supported for now
func (context *SltEngine) DownloadMetadata(_ []string, _ string, _ enginesapi.EngineOptions, _ ...[]string) (map[string]string, error) {
	return nil, errors.New("DownloadMetadata is not supported by SLT engine")
}

// Perform engine initialization to setup engine environment for its command execution
func (context *SltEngine) Initialize() (string, error) {
	// do nothing for now
	return "", nil
}

// RemoteLogin is a no-op for the built-in SLT (archive) engine: archive
// downloads use presigned URLs resolved per-call by the core, so there is
// no per-remote credential to cache.
func (context *SltEngine) RemoteLogin(_ []string, _ string, _ string) error { return nil }

// ClearAuth is a no-op for the built-in SLT (archive) engine; see
// RemoteLogin for the rationale.
func (context *SltEngine) ClearAuth(_ ...[]string) error { return nil }
