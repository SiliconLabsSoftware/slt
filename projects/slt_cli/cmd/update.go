/*******************************************************************************
 * @file
 * @brief Command-line updates of SLT and installed packages.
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

//Package cmd implementation
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/fatih/color"
	"github.com/minio/selfupdate"
	"github.com/spf13/cobra"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/logger"
)

var (
	sltUpdate          = false
	engineName         string
	forceUpdateVersion string
	updateList         bool
	updateAll          bool
	updatePath         string
	updateNoCleanup    bool
	updateDryRun       bool
	updateCheckUpdates = true
	updateForce        bool
)

const checkUpdatesStrConst = "check-updates"

func init() {
	rootCmd.AddCommand(updateCmd)
	updateCmd.PersistentFlags().StringVar(&engineName, "engine", "", "update engine to the latest versions")
	updateCmd.PersistentFlags().BoolVar(&sltUpdate, "self", false, "update SLT and engines to the latest versions")
	updateCmd.PersistentFlags().StringVar(&forceUpdateVersion, "force-update", "", "force update to the given version")
	updateCmd.PersistentFlags().MarkHidden("force-update")
	updateCmd.PersistentFlags().MarkHidden("engine")
	updateCmd.PersistentFlags().BoolVarP(&updateList, "list", "l", false, "list all packages available for update")
	updateCmd.PersistentFlags().BoolVarP(&updateAll, "all", "a", false, "update all available packages")
	updateCmd.PersistentFlags().StringVarP(&updatePath, "path", "p", "", "path to a single package folder to be updated")
	updateCmd.PersistentFlags().BoolVar(&updateNoCleanup, "no-cleanup", false, "if set - current version will not be removed")
	updateCmd.Flags().StringVarP(&argFileName, "file", "f", "", "update dependencies from recipe (deletes sibling lock, then installs)")
	updateCmd.Flags().BoolVar(&updateDryRun, "dry-run", false, "preview recipe dependency updates without installing or changing the lockfile")
	updateCmd.Flags().BoolVar(&updateCheckUpdates, checkUpdatesStrConst, true, "during dependency resolution, any package updates will be applied")
	updateCmd.Flags().BoolVar(&updateForce, "force", false, "pass through to recipe lint (findings as warnings, exit 0)")
	updateCmd.Flags().BoolVarP(&argSkipRunningCheck, "skip-running-check", "", false, "skip check for running processes, unsafe")
}

var updateCmd = &cobra.Command{
	Use:     "update [id id ...]",
	Short:   "Update packages",
	Long:    `Update packages to the latest available version`,
	GroupID: "package",
	Run: func(cmd *cobra.Command, args []string) {
		checkUpdatesExplicit := cmd.Flags().Changed(checkUpdatesStrConst)
		if err := validateRecipeUpdateExclusiveFlags(args, updateDryRun, checkUpdatesExplicit); err != nil {
			checkErr(err)
			return
		}

		if updateDryRun {
			runUpdateRecipeDryRun(cmd, args)
			return
		}

		recipeFile := argFileName
		recipeUpdateRequested := recipeFile != ""
		if !recipeUpdateRequested && len(args) == 0 && !updateList && !updateAll && updatePath == "" && !sltUpdate && engineName == "" {
			cwd, cwdErr := os.Getwd()
			checkErr(cwdErr)
			defaultRecipe := filepath.Join(cwd, "pkg.slt")
			if utilAPI.FileExists(defaultRecipe) {
				fmt.Println("Using local directory pkg.slt")
				recipeFile = defaultRecipe
				recipeUpdateRequested = true
			}
		}

		if recipeUpdateRequested {
			if sltUpdate || engineName != "" || len(args) > 0 || updateList || updateAll || updatePath != "" {
				checkErr(errors.New("wrong arguments: -f/--file cannot be combined with package ids, --path, --all, --list, or --self"))
				return
			}
			if strings.EqualFold(filepath.Ext(recipeFile), ".lock") {
				checkErr(fmt.Errorf("recipe update does not accept a .lock file: %s", recipeFile))
				return
			}

			createCancelChannel()
			valve := activateOutputSafetyValveIfJson()
			// Match install: only wire ProgressConsumer→log for JSON so progress
			// does not pollute stdout. Human mode keeps nil consumer → console via ReportProgess.
			if argJsonOutput {
				progressInfo := metadata.ProgressInfo{ProgressConsumer: logProgress}
				if err := coreAPI.SetProgressInfo(&progressInfo); err != nil {
					checkErr(err)
					return
				}
			}
			argsMap := commands.Args{
				metadata.ArgFileName:     recipeFile,
				metadata.ArgJsonOutput:   argJsonOutput,
				metadata.ArgCheckUpdates: resolveCheckUpdates(checkUpdatesExplicit, updateCheckUpdates, utilAPI.GetSettings()),
				metadata.ArgForce:        updateForce,
			}
			results, err := coreAPI.UpdateRecipe(argsMap)
			valve.closeOutputSafetyValve()
			printResult(results, err)
			return
		}

		// Early sanity checks and returns:
		if sltUpdate {
			engineMsg, sltMsg, err := runLockedSelfUpdate()
			if forceUpdateVersion == "" {
				printResult(engineMsg, err)
			}
			printResult(sltMsg, err)
			return
		} else if len(engineName) > 0 {
			printResult(runLockedEngineUpdate(engineName))
			return
		} else if len(args) == 0 && !updateList && !updateAll && updatePath == "" {
			cmd.Help()
			return
		} else if len(args) > 0 && updatePath != "" {
			checkErr(errors.New("Wrong arguments: both id(s) and path cannot be used together"))
			return //needed for the unit tests to pass
		}

		err := utilAPI.ValidateRefs(args)
		checkErr(err)

		// actual processing
		var argsMap = commands.Args{}
		argsMap["ids"] = args
		argsMap["list"] = updateList
		argsMap["all"] = updateAll
		argsMap["path"] = updatePath
		argsMap["noCleanup"] = updateNoCleanup
		argsMap[metadata.ArgSkipRunningCheck] = true

		// Check for running processes only when actually performing an update, not when listing
		if !updateList {
			runningArgs := commands.Args{"ids": args, "json": true}
			if updateAll || updatePath != "" {
				runningArgs["ids"] = []string{}
			}
			if err := ensureRunningProcessesStopped(runningArgs, updateAll, "update"); err != nil {
				checkErr(err)
				return
			}
		}

		createCancelChannel()

		valve := activateOutputSafetyValveIfJson()
		updatePkgs, err := coreAPI.Update(argsMap)
		valve.closeOutputSafetyValve()

		checkErr(err)
		if argJsonOutput {
			if len(updatePkgs) > 0 {
				data, err := json.MarshalIndent(updatePkgs, "", " ")
				if err != nil {
					checkErr(fmt.Errorf("error converting results for update to JSON: %v", err))
				}
				fmt.Fprintln(os.Stdout, string(data))
			} else {
				fmt.Fprintln(os.Stdout, "[]")
			}
		} else if updateList {
			color.Cyan("Updatable packages:\n")
			for _, pkg := range updatePkgs {
				if pkg.UpdatedPkg != nil {
					color.White("%s: current version: %s, latest version: %s\n", pkg.OriginalPkg.Id, pkg.OriginalPkg.Version, pkg.UpdatedPkg.Version)
				}
			}
		} else {
			color.Cyan("Updated packages:\n")
			if len(updatePkgs) == 0 {
				color.White("none\n")
				return
			}
			installedDeps := []metadata.LocalPackage{}
			for _, pkg := range updatePkgs {
				if pkg.OriginalPkg != nil && pkg.UpdatedPkg != nil {
					color.White("%s:\n", pkg.OriginalPkg.Id)
					color.White("  previous version: %s\n", pkg.OriginalPkg.Version)
					color.White("  updated to:       %s\n", pkg.UpdatedPkg.Version)
					color.White("  updated path:     %s\n", pkg.UpdatedPkg.Path)
				} else if pkg.OriginalPkg == nil && pkg.UpdatedPkg != nil {
					installedDeps = append(installedDeps, *pkg.UpdatedPkg)
				}
			}
			if len(installedDeps) > 0 {
				color.Cyan("Installed dependencies:\n")
				for _, pkg := range installedDeps {
					color.White("  %s; version: %s; path: %s\n", pkg.Id, pkg.Version, pkg.Path)
				}
			}
		}
	},
}

// runUpdateRecipeDryRun handles use case #5 CLI entry for `slt update --dry-run`.
// Package-mode conflicts for --dry-run / --check-updates are validated in updateCmd.Run
// via validateRecipeUpdateExclusiveFlags before this helper is called.
func runUpdateRecipeDryRun(cmd *cobra.Command, _ []string) {
	recipeFile := argFileName
	if recipeFile == "" {
		cwd, cwdErr := os.Getwd()
		checkErr(cwdErr)
		defaultRecipe := filepath.Join(cwd, "pkg.slt")
		if !utilAPI.FileExists(defaultRecipe) {
			cmd.Help()
			return
		}
		recipeFile = defaultRecipe
	} else {
		if !filepath.IsAbs(recipeFile) {
			absFile, absErr := filepath.Abs(recipeFile)
			checkErr(absErr)
			recipeFile = absFile
		}
		if !utilAPI.FileExists(recipeFile) {
			checkErr(fmt.Errorf("recipe file does not exist: %s", recipeFile))
			return
		}
	}

	if strings.EqualFold(filepath.Ext(recipeFile), ".lock") {
		checkErr(fmt.Errorf("recipe update does not accept a .lock file: %s", recipeFile))
		return
	}

	createCancelChannel()
	valve := activateOutputSafetyValveIfJson()
	argsMap := commands.Args{
		metadata.ArgFileName:     recipeFile,
		metadata.ArgJsonOutput:   argJsonOutput,
		metadata.ArgDryRun:       true,
		metadata.ArgCheckUpdates: resolveCheckUpdates(cmd.Flags().Changed(checkUpdatesStrConst), updateCheckUpdates, utilAPI.GetSettings()),
		metadata.ArgForce:        updateForce,
	}
	results, err := coreAPI.UpdateRecipeDryRun(argsMap)
	valve.closeOutputSafetyValve()
	if err == nil && printPackageDiffDryRunResult(results, true) {
		return
	}
	printResult(results, err)
}

// validateRecipeUpdateExclusiveFlags rejects --dry-run / explicit --check-updates
// when combined with package-update modes (ids, --path, --all, --list, --self, --engine).
// Recipe update (-f) and bare recipe discovery remain allowed; --dry-run may be
// combined with --check-updates.
func validateRecipeUpdateExclusiveFlags(args []string, dryRun, checkUpdatesExplicit bool) error {
	if !dryRun && !checkUpdatesExplicit {
		return nil
	}
	if sltUpdate || engineName != "" || len(args) > 0 || updateList || updateAll || updatePath != "" {
		return recipeUpdateExclusiveFlagsError(dryRun, checkUpdatesExplicit)
	}
	return nil
}

func recipeUpdateExclusiveFlagsError(dryRun, checkUpdatesExplicit bool) error {
	const conflictModes = "package ids, --path, --all, --list, --self, or --engine"
	switch {
	case dryRun && checkUpdatesExplicit:
		return fmt.Errorf("wrong arguments: --dry-run and --check-updates apply only to recipe update (-f or default pkg.slt); cannot be combined with %s", conflictModes)
	case dryRun:
		return fmt.Errorf("wrong arguments: --dry-run applies only to recipe update (-f or default pkg.slt); cannot be combined with %s", conflictModes)
	default:
		return fmt.Errorf("wrong arguments: --check-updates applies only to recipe update (-f or default pkg.slt); cannot be combined with %s", conflictModes)
	}
}

func runLockedSelfUpdate() (string, string, error) {
	var engineMsg string
	var sltMsg string

	err := coreAPI.WithCoreLock(func() error {
		var err error
		if forceUpdateVersion == "" {
			engineMsg, err = engineUpdate("")
			if err != nil {
				return err
			}
		}

		sltMsg, err = sltSelfUpdate()
		return err
	})

	return engineMsg, sltMsg, err
}

func runLockedEngineUpdate(engineName string) (string, error) {
	var msg string

	err := coreAPI.WithCoreLock(func() error {
		var err error
		msg, err = engineUpdate(engineName)
		return err
	})

	return msg, err
}

func sltSelfUpdate() (string, error) {
	var pkg *metadata.Package
	var err error
	if forceUpdateVersion != "" {
		pkg, err = findUpdatePkg(metadata.SltСliId, forceUpdateVersion)
	} else {
		pkg, err = findUpdatePkg(metadata.SltСliId, sltVersion)
	}
	if err != nil {
		return "", err
	}
	if pkg == nil {
		if forceUpdateVersion != "" {
			return fmt.Sprintf("SLT Core current version %s: no updates to version %s available\n", sltVersion, forceUpdateVersion), nil
		}
		return fmt.Sprintf("SLT Core current version %s: no updates available\n", sltVersion), nil
	}
	dir, err := installSlt(*pkg)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)

	var target string
	if runtime.GOOS == "windows" {
		//keep this line here, used for the debugging
		//target = filepath.Join("C:\\Development\\slt\\slt\\slt_cli", "slt.exe")
		target = filepath.Join(dir, "slt.exe")
	} else {
		target = filepath.Join(dir, "slt")
	}
	if utilSystemAPI.OSIsNotExist(target) {
		return "", fmt.Errorf("cannot find update file: %s", target)
	}

	updateFile, err := utilSystemAPI.OSOpen(target)
	if err != nil {
		return "", err
	}
	defer updateFile.Close()

	if err = applyUpdateFn(updateFile, selfupdate.Options{}); err != nil {
		return "", err
	}

	os.Remove(filepath.Join(utilAPI.SltDir(), "slt_template.ini"))

	exe, err := os.Executable()
	if err == nil {
		if _, err := coreAPI.SyncTools([]metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            metadata.SltСliId,
					Version:       sltVersion,
					InstallerType: metadata.ArchiveEngine,
					Label:         "SLT CLI",
					PackageType:   metadata.PackageTypeTools,
				},
				Path:      exe,
				Overwrite: true,
			},
		}, nil); err != nil {
			logger.LogError("ERROR: tools.json update error: %s", err)
		}
	} else {
		logger.LogError("ERROR: failed to update tools.json os.Executable failed: %s", err)
	}
	if argJsonOutput {
		return fmt.Sprintf(`{"SLTCoreVersion": "%s"}`, pkg.Version), nil
	}
	return fmt.Sprintf("SLT core: updated to the version: %s", pkg.Version), nil
}

func findUpdatePkg(name string, currentVersion string) (*metadata.Package, error) {
	var pkgs []metadata.Package
	var err error
	distroURI, err := utilAPI.GetConfigVal("distroUri")
	if err != nil || distroURI == "" {
		pkgs, err = coreAPI.SearchManifestPackages(name, currentVersion)
	} else {
		pkgs, err = coreAPI.SearchPackagesOnRemotes(name, currentVersion, metadata.ArchiveEngine)
	}
	if err != nil {
		return nil, err
	}

	if forceUpdateVersion != "" {
		idx := slices.IndexFunc(pkgs, func(p metadata.Package) bool { return p.Version == forceUpdateVersion })
		if idx == -1 {
			return nil, nil
		}
		return &pkgs[idx], nil
	}
	latestVersion, _ := semver.NewVersion(currentVersion)
	var latestPkg *metadata.Package

	for i, pkg := range pkgs {
		curver, err := semver.NewVersion(pkg.Version)
		if err != nil {
			return nil, err
		}
		if latestVersion.Compare(curver) < 0 {
			latestVersion = curver
			latestPkg = &pkgs[i]
		}
	}
	if latestPkg != nil {

		return latestPkg, nil
	}
	return nil, nil
}

func engineUpdate(engineName string) (string, error) {
	installedEngines := []enginesapi.EngineInfo{}
	var err error
	switch engineName {
	case metadata.ArchiveEngine:
		return "Archive engine is built-in to slt_cli, use 'slt update' command to update it", nil
	case "":
		forceUpdateVersion = ""
		if installedEngines, err = enginesManagerAPI.GetInstalledEngines(); err != nil {
			return "", err
		}
	default:
		engines, err := enginesManagerAPI.GetInstalledEngines()
		if err != nil {
			return "", err
		}
		idx := slices.IndexFunc(engines, func(e enginesapi.EngineInfo) bool { return e.Name == engineName })
		if idx == -1 {
			return "", fmt.Errorf("engine %s is not installed", engineName)
		}
		installedEngines = append(installedEngines, engines[idx])
	}

	locals, err := utilAPI.ReadLocals()
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, apackEngine := range installedEngines {
		if apackEngine.Name == metadata.ArchiveEngine {
			continue
		}
		idxLocals := slices.IndexFunc(locals, func(p metadata.LocalPackage) bool { return p.Id == apackEngine.Name })
		if idxLocals == -1 {
			return sb.String(), fmt.Errorf("engine %s is not installed", apackEngine.Name)
		}
		pkg, err := findUpdatePkg(apackEngine.Name, apackEngine.Version)
		if err != nil {
			return sb.String(), err
		}
		if pkg == nil {
			sb.WriteString(fmt.Sprintf("%s engine, current version %s: no updates found", apackEngine.Name, apackEngine.Version))
			continue
		}
		archive, err := getArchive(*pkg)
		if err != nil {
			return "", err
		}

		dirTarget := filepath.Join(wingAPI.SilabsDirectory(), "slt", "engines", apackEngine.Name)
		dirCopy := dirTarget + ".copy"
		if !utilSystemAPI.OSIsNotExist(dirCopy) {
			os.RemoveAll(dirCopy)
		}
		err = os.MkdirAll(dirCopy, os.ModePerm)
		if err != nil {
			return sb.String(), err
		}
		defer os.RemoveAll(dirCopy)

		target := filepath.Join(dirCopy, filepath.Base(archive.URL))
		if err = wingAPI.DownloadFileFromURL(archive.URL, target, archive.Signature); err != nil {
			return sb.String(), err
		}
		if err = wingAPI.Unzip(target, dirCopy); err != nil {
			return sb.String(), err
		}
		if err = os.RemoveAll(dirTarget); err != nil {
			return sb.String(), err
		}
		if err = os.Rename(dirCopy, dirTarget); err != nil {
			return sb.String(), err
		}
		locals[idxLocals].Version = pkg.Version
		if err = utilAPI.SaveLocals(locals); err != nil {
			return sb.String(), err
		}
		// initialize engine environment, i.e. install conan config files, for cmd execution
		initOutput, initErr := apackEngine.API.Initialize()
		logger.Log("engineUpdate Engine initialize. Output: '%s' Error: %v", initOutput, initErr)
		if initErr != nil {
			errMsg := fmt.Sprintf("Failed to initialize engine. Reason: %v", initErr)
			return "", errors.New(errMsg)
		}

		sb.WriteString(fmt.Sprintf("%s updated to the version: %s", apackEngine.Name, pkg.Version))
	}
	return sb.String(), nil
}

func installSlt(pkg metadata.Package) (string, error) {
	if pkg.InstallerType != metadata.ArchiveEngine {
		return "", fmt.Errorf("package %s: %s is wrong type for SLT engine, must be: %s",
			pkg.Id, pkg.InstallerType, metadata.ArchiveEngine)
	}
	if len(pkg.Archives) == 0 {
		return "", fmt.Errorf("package %s: no Archive info", pkg.Id)
	}
	archive, err := getArchive(pkg)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(os.TempDir(), pkg.Id)
	if err != nil {
		return "", fmt.Errorf("cannot create temp dir for SLT self-update: %v", err)
	}

	target := filepath.Join(dir, filepath.Base(archive.URL))
	if err = wingAPI.DownloadFileFromURL(archive.URL, target, archive.Signature); err != nil {
		return "", fmt.Errorf("SLT self-update, error downloading pkg: %s : %v", archive.URL, err)
	}
	if err = wingAPI.Unzip(target, dir); err != nil {
		return "", fmt.Errorf("SLT self-update, error unpacking pkg: %s, %s : %v", target, dir, err)
	}
	if err = utilSystemAPI.OSRemove(target); err != nil {
		return "", fmt.Errorf("SLT self-update, OS remove error: %s : %v", target, err)
	}
	return dir, nil
}

func getArchive(pkg metadata.Package) (*metadata.Archive, error) {
	for _, archive := range pkg.Archives {
		if archive.OS == runtime.GOOS && archive.Arch == runtime.GOARCH {
			if !strings.HasPrefix(archive.URL, "http") {
				url, err := makeUrlFromBase(archive.URL, pkg.SourceUrl)
				if err != nil {
					return nil, fmt.Errorf("package %s: cannot make URL for %s: %w", pkg.Id, archive.URL, err)
				}
				archive.URL = url
			}
			return &archive, nil
		}
	}
	return nil, fmt.Errorf("package %s: no archive URL for %s; %s", pkg.Id, runtime.GOOS, runtime.GOARCH)
}

func makeUrlFromBase(filePath string, sourceUrls ...string) (string, error) {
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
