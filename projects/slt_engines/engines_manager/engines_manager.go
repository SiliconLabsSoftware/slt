/*******************************************************************************
 * @file
 * @brief Discovery, initialization, and caching of installation-specific engines.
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

//Package enginesmanager implementation
package enginesmanager

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/Masterminds/semver/v3"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	sltengine "slt/slt_engines/slt_engine"
	"slt/slt_libs/logger"
	"slt/slt_libs/util"
)

var (
	engines                []enginesapi.EngineInfo
	sltEngineInfo          enginesapi.EngineInfo
	enginesInstallationDir string
)

const errorReadingLocalInfo = "error reading local info: %w"

// EngineManager struct
type EngineManager struct {
	util util.UtilAPI
	wing util.WingGoAPI

	progressInfo    *metadata.ProgressInfo
	installEngineFn func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error)
	sltVersion      string
}

// NewEngineManagerAPI constructor
func NewEngineManagerAPI() enginesapi.EngineManagerAPI {
	return &EngineManager{
		util:            util.NewUtilAPI(),
		wing:            util.NewWingGoAPI(),
		installEngineFn: sltengine.InstallEngine,
	}
}

// GetEngines returns slice of engines
func (context *EngineManager) GetEngines(filter string, manifest []metadata.Package) ([]enginesapi.EngineInfo, error) {
	context.resetEnginesForActiveInstallation()

	// Initialize engines if needed
	context.initializeEnginesIfNeeded()

	//special case for Archive (builtin) engine
	if filter == metadata.ArchiveEngine {
		idx := slices.IndexFunc(engines, func(i enginesapi.EngineInfo) bool {
			return i.Name == metadata.ArchiveEngine
		})
		if idx == -1 {
			return nil, errors.New("SLT initialization error Archive engine is not found")
		}
		return []enginesapi.EngineInfo{engines[idx]}, nil
	}

	// Resolve filter
	resolvedFilter, err := context.resolveEngineFilter(filter)
	if err != nil {
		return nil, err
	}

	// Start async local packages loading
	localPkgsLoader := context.startLocalPkgsLoader()

	// Process each engine
	ret := []enginesapi.EngineInfo{}
	saveLocals := false
	engineNames := strings.Split(resolvedFilter, " ")

	for _, engineName := range engineNames {
		engineInfo, needsSave, err := context.processEngine(engineName, manifest, localPkgsLoader)
		if err != nil {
			return nil, err
		}

		ret = append(ret, engineInfo)
		if needsSave {
			saveLocals = true
		}
	}

	// Save locals if any changes were made
	if saveLocals {
		localPkgs, err := localPkgsLoader.Get()
		if err != nil {
			return nil, fmt.Errorf(errorReadingLocalInfo, err)
		}
		if err := context.util.SaveLocals(*localPkgs); err != nil {
			return nil, fmt.Errorf("could not save locals during engine lookup: %w", err)
		}
	}

	return ret, nil
}

// Helper struct to manage async local packages loading
type localPkgsLoader struct {
	wg           sync.WaitGroup
	localPkgs    []metadata.LocalPackage
	err          error
	loaded       bool
	readLocalsFn func() ([]metadata.LocalPackage, error)
}

func (context *EngineManager) startLocalPkgsLoader() *localPkgsLoader {
	loader := &localPkgsLoader{
		readLocalsFn: context.util.ReadLocals,
	}
	loader.wg.Add(1)
	go func() {
		defer loader.wg.Done()
		loader.localPkgs, loader.err = loader.readLocalsFn()
	}()
	return loader
}

func (loader *localPkgsLoader) Get() (*[]metadata.LocalPackage, error) {
	if !loader.loaded {
		loader.wg.Wait()
		loader.loaded = true
	}
	return &loader.localPkgs, loader.err
}

func (context *EngineManager) initializeEnginesIfNeeded() {
	if engines == nil {
		context.getInstalledEngines()
	}
}

func (context *EngineManager) resolveEngineFilter(filter string) (string, error) {
	if filter == "" || strings.Contains(filter, "all") {
		resolvedFilter, err := context.util.GetConfigVal("engines")
		if err != nil {
			return "", err
		}
		return resolvedFilter, nil
	}
	return filter, nil
}

func (context *EngineManager) processEngine(engineName string, manifest []metadata.Package, loader *localPkgsLoader) (enginesapi.EngineInfo, bool, error) {
	// Check if engine already exists
	idx := slices.IndexFunc(engines, func(p enginesapi.EngineInfo) bool { return p.Name == engineName })

	if idx == -1 {
		// Engine not found - create new one
		return context.createNewEngine(engineName, loader, manifest)
	}

	if engineName == metadata.ArchiveEngine {
		return engines[idx], false, nil
	}

	// Engine exists - potentially update it
	return context.handleExistingEngine(idx, manifest, loader)
}

func (context *EngineManager) createNewEngine(engineName string, loader *localPkgsLoader, manifest []metadata.Package) (enginesapi.EngineInfo, bool, error) {
	localPkgs, err := loader.Get()
	if err != nil {
		return enginesapi.EngineInfo{}, false, fmt.Errorf(errorReadingLocalInfo, err)
	}

	engineVersion, saveNeeded, err := context.getOrInstallEngine(engineName, localPkgs, manifest)
	if err != nil {
		return enginesapi.EngineInfo{}, false, err
	}

	apackEngine := enginesapi.EngineInfo{
		Name:    engineName,
		Version: engineVersion,
		BuiltIn: false,
		API:     newApackEngine(engineName),
	}

	if saveNeeded {
		apackEngine.API.SetProgressInfo(context.progressInfo)
	}

	engines = append(engines, apackEngine)
	return apackEngine, saveNeeded, nil
}

var (
	//function pointer to override functions in unit tests
	engineManagerNewApackEngineFn = newApackEngine
)

func (context *EngineManager) getOrInstallEngine(engineName string, localPkgs *[]metadata.LocalPackage,
	manifest []metadata.Package) (string, bool, error) {
	idx := slices.IndexFunc(*localPkgs, func(p metadata.LocalPackage) bool { return p.Id == engineName })

	if idx == -1 {
		logger.Log("getOrInstallEngine: engine %s not in locals, installing...", engineName)
		// Engine not in locals - install it
		engineVersion, err := context.loadEngine(engineName, localPkgs, manifest)
		saveNeeded := false
		if err == nil {
			// initialize engine environment
			apack := engineManagerNewApackEngineFn(engineName)
			initOutput, initErr := apack.Initialize()
			logger.Log("getOrInstallEngine: engine %s initialize. Output: '%s'", engineName, initOutput)
			if initErr != nil {
				errMsg := fmt.Sprintf("getOrInstallEngine: failed to initialize engine %s. Reason: %v", engineName, initErr)
				return "", true, errors.New(errMsg)
			}
			saveNeeded = true
		}

		return engineVersion, saveNeeded, err
	}

	// Engine in locals - try to get version, fallback to install if needed
	logger.Log("getOrInstallEngine: engine %s in locals, getting version...", engineName)
	apack := engineManagerNewApackEngineFn(engineName)
	engineVersion, err := apack.Version()
	if err != nil {
		logger.Log("getOrInstallEngine: engine %s version failed, reinstalling...", engineName)
		// Version failed - reinstall
		engineVersion, installErr := context.loadEngine(engineName, localPkgs, manifest)
		saveNeeded := false
		if installErr == nil {
			initOutput, initErr := apack.Initialize()
			logger.Log("getOrInstallEngine: engine %s initialize. Output: '%s'", engineName, initOutput)
			if initErr != nil {
				errMsg := fmt.Sprintf("getOrInstallEngine: failed to initialize engine %s. Reason: %v", engineName, initErr)
				return "", true, errors.New(errMsg)
			}
			saveNeeded = true
		}
		return engineVersion, saveNeeded, installErr
	}
	logger.Log("getOrInstallEngine: engine %s version found, initializing...", engineName)
	// initialize engine
	initOutput, initErr := apack.Initialize()
	logger.Log("getOrInstallEngine: engine %s initialize. Output: '%s'", engineName, initOutput)
	if initErr != nil {
		errMsg := fmt.Sprintf("getOrInstallEngine: failed to initialize engine %s. Reason: %v", engineName, initErr)
		return "", true, errors.New(errMsg)
	}

	return engineVersion, false, nil
}

func (context *EngineManager) handleExistingEngine(idx int, manifest []metadata.Package, loader *localPkgsLoader) (enginesapi.EngineInfo, bool, error) {
	localPkgs, err := loader.Get()
	if err != nil {
		return enginesapi.EngineInfo{}, false, fmt.Errorf(errorReadingLocalInfo, err)
	}

	version, err := context.checkAndUpdateEngine(engines, idx, manifest, localPkgs)
	if err != nil {
		return enginesapi.EngineInfo{}, false, fmt.Errorf("error on engine %s update: %w", engines[idx].Name, err)
	}

	if version != "" {
		engines[idx].Version = version
		return engines[idx], true, nil
	}

	return engines[idx], false, nil
}

func (context *EngineManager) loadEngine(engineName string, localPkgs *[]metadata.LocalPackage, manifest []metadata.Package) (string, error) {
	sltVersion := context.sltVersion
	if sltVersion == "0.0.1" {
		sltVersion = ""
	}
	localPkg, err := context.installEngineFn(context.newInstallEngineParams(engineName, sltVersion, manifest))
	if err != nil {
		return "", err
	}
	*localPkgs = append(*localPkgs, *localPkg)
	return localPkg.Version, nil
}

// GetInstalledEngines  func: return slice of already installed engines
func (context *EngineManager) GetInstalledEngines() ([]enginesapi.EngineInfo, error) {
	context.resetEnginesForActiveInstallation()
	return context.getInstalledEngines()
}

func (context *EngineManager) getInstalledEngines() ([]enginesapi.EngineInfo, error) {
	if engines == nil {
		engines = []enginesapi.EngineInfo{}
		sltEngineInfo = enginesapi.EngineInfo{}
		sltEngineInfo.Name = metadata.ArchiveEngine
		sltEngineInfo.BuiltIn = true
		sltEngineInfo.API = sltengine.NewSltEngine()
		engines = append(engines, sltEngineInfo)
	}
	filter, err := context.util.GetConfigVal("engines")
	if err != nil {
		return nil, err
	}
	engineNames := strings.Split(filter, " ")
	localPkgs, err := context.util.ReadLocals()
	if err != nil {
		return nil, err
	}
	for _, engineName := range engineNames {
		if engineName == metadata.ArchiveEngine {
			continue
		}
		idx := slices.IndexFunc(engines, func(p enginesapi.EngineInfo) bool {
			return p.Name == engineName
		})
		if idx == -1 {
			idx := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.Id == engineName })
			if idx != -1 {
				apackEngine := enginesapi.EngineInfo{}
				apackEngine.Name = engineName
				apackEngine.Version = localPkgs[idx].Version
				apackEngine.BuiltIn = false
				apackEngine.API = newApackEngine(engineName)
				engines = append(engines, apackEngine)
			}
		}
	}
	return engines, nil
}

// resetEnginesForActiveInstallation discards cached engine APIs when the active
// installation changes. Engine Manager serves only the current installation;
// it must not retain a list of installation-specific engine instances.
func (context *EngineManager) resetEnginesForActiveInstallation() {
	activeDir := context.util.SltDir()
	if enginesInstallationDir == activeDir {
		return
	}
	if enginesInstallationDir == "" && engines != nil {
		// A pre-existing in-memory cache has no installation identity. This can
		// only occur while upgrading a running process or in focused tests, so
		// bind it to the current active installation once rather than discarding
		// it without evidence that it belongs elsewhere.
		enginesInstallationDir = activeDir
		return
	}

	logger.Log("Engine Manager: active installation changed from %q to %q; resetting engine cache", enginesInstallationDir, activeDir)
	engines = nil
	sltEngineInfo = enginesapi.EngineInfo{}
	enginesInstallationDir = activeDir
}

// newInstallEngineParams captures the active installation once at the Engine
// Manager-to-slt_engine boundary. Step 6c uses InstallDir for the engine
// binary destination.
func (context *EngineManager) newInstallEngineParams(engineName, engineVersion string, manifest []metadata.Package) *sltengine.InstallEngineParams {
	installDir := enginesInstallationDir
	if installDir == "" {
		// loadEngine and checkAndUpdateEngine are package-private but directly
		// exercised by tests. Production callers reach them through GetEngines,
		// which has already captured and recorded the active installation.
		installDir = context.util.SltDir()
	}

	return &sltengine.InstallEngineParams{
		Manifest:      manifest,
		EngineName:    engineName,
		EngineVersion: engineVersion,
		InstallDir:    installDir,
		Wing:          context.wing,
		System:        util.NewSystemAPI(),
		Util:          context.util,
	}
}

// SetProgressInfo func
func (context *EngineManager) SetProgressInfo(pi *metadata.ProgressInfo) error {
	context.progressInfo = pi
	engines, err := context.GetInstalledEngines()
	if err != nil {
		return err
	}
	for _, engine := range engines {
		engine.API.SetProgressInfo(pi)
	}
	return nil
}

// SetSltVersion func
// stores the current version of SLT executable
func (context *EngineManager) SetSltVersion(version string) {
	context.sltVersion = version
}

func (context *EngineManager) checkAndUpdateEngine(engines []enginesapi.EngineInfo, index int,
	manifest []metadata.Package, localPkgs *[]metadata.LocalPackage) (string, error) {
	logger.Log("checking %s update, current version: %s, slt version: %s", engines[index].Name, engines[index].Version, context.sltVersion)

	if context.sltVersion == "0.0.1" || context.sltVersion == "" {
		//do not perform engine update for the local builds
		return "", nil
	}
	if context.sltVersion != engines[index].Version {
		logger.LogError("SLT version %s is different from engine %s version %s; updating engine", context.sltVersion, engines[index].Name, engines[index].Version)
		localPkgEngine, err := context.installEngineFn(context.newInstallEngineParams(engines[index].Name, context.sltVersion, manifest))
		if err != nil {
			logger.LogError("error installing engine %s/%s: %v", engines[index].Name, engines[index].Version, err)
			sltVersion, parseErr := semver.NewVersion(context.sltVersion)
			if parseErr != nil {
				return "", fmt.Errorf("error parsing slt version %s: %w", context.sltVersion, parseErr)
			}
			engineVersion, parseErr := semver.NewVersion(engines[index].Version)
			if parseErr != nil {
				return "", fmt.Errorf("error parsing %s engine version %s: %w", engines[index].Name, engines[index].Version, parseErr)
			}
			if sltVersion.Major() != engineVersion.Major() || sltVersion.Minor() != engineVersion.Minor() {
				return "", fmt.Errorf("%s engine version %s is incompatible with slt version %s after failed update",
					engines[index].Name, engines[index].Version, context.sltVersion)
			}
			//in case if engine update failed, do not update engine version and return current version
			//and no error is returned - slt will use current version and continue with the execution
			return engines[index].Version, nil
		}
		idx := slices.IndexFunc(*localPkgs, func(p metadata.LocalPackage) bool {
			return p.Id == localPkgEngine.Id
		})
		if idx == -1 {
			return "", fmt.Errorf("%s engine update went wrong: engine was not found in local packages", engines[index].Name)
		}

		// initialize engine environment, i.e. install conan config files, for executing cmds
		initOutput, initErr := engines[index].API.Initialize()
		logger.Log("Engine initialization. Output: '%s' Error: %v", initOutput, initErr)
		if initErr != nil {
			errMsg := fmt.Sprintf("Failed to initialize engine. Reason: %v", initErr)
			return "", errors.New(errMsg)
		}

		(*localPkgs)[idx].Version = localPkgEngine.Version
		return localPkgEngine.Version, nil
	}
	return "", nil
}
