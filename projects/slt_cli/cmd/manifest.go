/*******************************************************************************
 * @file
 * @brief Command-line generation of package manifests.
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
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/Masterminds/semver/v3"
	"github.com/spf13/cobra"

	"slt/slt_core/metadata"
)

var (
	manifestPath        string
	manifestEnginesUsed string
	marshalIndentProd   = json.MarshalIndent
	manifestSinglefile  bool
	manifestArchive     bool
	manifestVerify      bool
	manifestDistro      string
	manifestSettings    string
	manifestRecipe      string
)

const manifestDir = "manifest"

// PkgTypes struct - assets for package types
func init() {
	manifestCmd.Hidden = true
	manifestCmd.Flags().StringVarP(&manifestPath, "folder", "f", "", "path to where mainfest files shall be saved, by default 'manifest' folder will be created in cur dir")
	manifestCmd.Flags().StringVarP(&manifestEnginesUsed, "engines", "e", "", "comma seprated names for engines for which manifest to be generated. if set to 'all' or not set - all the engies to be used")
	manifestCmd.Flags().BoolVarP(&manifestSinglefile, "single", "s", false, "all data will be written into single manifest.json file")
	manifestCmd.Flags().BoolVarP(&manifestArchive, "archive", "a", false, "manifest.zip will be created")
	manifestCmd.Flags().BoolVarP(&manifestVerify, "verify", "v", false, "verify manifest content")
	manifestCmd.Flags().StringVarP(&manifestDistro, "distro", "d", "", "url to distro.json; can also be file://")
	manifestCmd.Flags().StringVar(&manifestSettings, "settings", "", "path to slt.ini file, local one")
	manifestCmd.Flags().StringVarP(&manifestRecipe, "recipe", "r", "", "path to recipe, local one")

	rootCmd.AddCommand(manifestCmd)
}

var manifestCmd = &cobra.Command{
	Use:   "manifest",
	Short: "Generate manifest",
	Long:  "Generate manifest, admin command. Creates manifest file for each engine and stores it into manifest folder",
	Run: func(cmd *cobra.Command, args []string) {
		res, err := generateManifest()
		cobra.CheckErr(err)
		for _, item := range res {
			fmt.Fprintln(cmd.OutOrStdout(), item)
		}
	},
}

func generateManifest() ([]string, error) {
	ret := []string{}
	manifest := []metadata.Package{}
	settings := map[string]string{}
	var err error
	var recipeErr error
	var recipe *metadata.Recipe
	var wgRecipe sync.WaitGroup

	if manifestRecipe != "" {
		manifestSinglefile = true
		wgRecipe.Add(1)
		// Guarantees the goroutine is joined on every (including early-return) path.
		// The inline Wait() below is still required to synchronize the read of recipe/recipeErr.
		defer wgRecipe.Wait()
		go func() {
			defer wgRecipe.Done()
			recipe, recipeErr = coreAPI.ReadRecipeFile(manifestRecipe)
		}()
	}

	if manifestSettings != "" {
		if settings, err = utilAPI.LoadSettings(manifestSettings); err != nil {
			return nil, fmt.Errorf("error loading setting for manifest generation: %s, %w", manifestSettings, err)
		}
	}

	if manifestDistro != "" &&
		(strings.HasPrefix(manifestDistro, "http://") || strings.HasPrefix(manifestDistro, "https://") || strings.HasPrefix(manifestDistro, "file://")) {
		_, err := url.ParseRequestURI(manifestDistro)
		cobra.CheckErr(err)
		settings["distroUri"] = manifestDistro
	}

	if len(settings) > 0 {
		<-updateToolsDone
		// Update settings with the collected values
		if err := utilAPI.UpdateSettings(settings); err != nil {
			return nil, fmt.Errorf("error updating settings for manifest generation: %w", err)
		}
	}

	var dir string
	if manifestPath != "" {
		dir = filepath.Join(manifestPath, manifestDir)
	} else {
		pwd, _ := os.Getwd()
		dir = filepath.Join(pwd, manifestDir)
	}
	if utilSystemAPI.OSIsNotExist(dir) {
		if err := utilSystemAPI.OSMkdirAll(dir, os.ModePerm); err != nil {
			return nil, err
		}
	} else {
		if err := utilAPI.CleanupDir(dir); err != nil {
			return nil, err
		}
	}

	//reading pkg types from assets
	pkgTypesFilename, err := assetsAPI.SyncAssetByType("assetsPkgTypes")
	if err != nil {
		return nil, err
	}
	var pkgTypes []metadata.PkgTypes
	data, err := utilSystemAPI.OSReadFile(pkgTypesFilename)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &pkgTypes); err != nil {
		return nil, fmt.Errorf("JSON file %s parsing error: %s", pkgTypesFilename, err)
	}

	enginesManagerAPI.SetSltVersion(sltVersion)
	enginesInfo, err := enginesManagerAPI.GetEngines(manifestEnginesUsed, nil)
	if err != nil {
		return nil, err
	}
	for _, engine := range enginesInfo {
		packages, err := engine.API.List(nil)
		if err != nil {
			return nil, err
		}
		for i := range packages {
			if packages[i].InstallerType == "" {
				packages[i].InstallerType = engine.Name
			}

			if packages[i].SltPropertyMap != nil {
				if val, ok := packages[i].SltPropertyMap["compatibleVersion"]; ok {
					packages[i].CompatibleVersion = val
				}
				if val, ok := packages[i].SltPropertyMap["packageType"]; ok {
					packages[i].PackageType = val
				}
				if val, ok := packages[i].SltPropertyMap["subPackage"]; ok {
					if boolVar, err := strconv.ParseBool(val); err == nil {
						packages[i].SubPackage = boolVar
					}
				}
			}

			idx := slices.IndexFunc(pkgTypes, func(p metadata.PkgTypes) bool { return p.Id == packages[i].Id })
			if idx != -1 {
				if packages[i].PackageType == "" {
					//set pkg type is empty
					//PackageTypeSoftware - default type
					packages[i].PackageType = pkgTypes[idx].PackageType
				}
				if packages[i].SltPropertyMap == nil {
					packages[i].SltPropertyMap = make(map[string]string)
				}
				if pkgTypes[idx].Icon != "" {
					packages[i].SltPropertyMap["icon"] = pkgTypes[idx].Icon
				}
			}
			if packages[i].PackageType == "" {
				packages[i].PackageType = metadata.PackageTypeSoftware
			}
		}

		packages = deduplicatePackages(packages)
		manifest = append(manifest, packages...)

		if !manifestSinglefile {
			jsonContent, err := marshalIndentProd(packages, "", " ")
			if err != nil {
				return nil, err
			}
			fileName := filepath.Join(dir, engine.Name+"-manifest.json")
			f, err := utilSystemAPI.OSCreate(fileName)
			if err != nil {
				return nil, err
			}
			_, err = utilSystemAPI.FileWrite(f, jsonContent)
			f.Close()
			if err != nil {
				return nil, err
			}
			ret = append(ret, fileName)
		}
	}

	if manifestRecipe != "" {
		wgRecipe.Wait()
		if recipeErr != nil {
			return nil, fmt.Errorf("error reading recipe: %s: %w", manifestRecipe, recipeErr)
		}
		if manifest, err = preparePkgsForRecipe(manifest, recipe); err != nil {
			return nil, fmt.Errorf("error preparing pkgs for recipe: %s: %w", manifestRecipe, err)
		}
	}

	strErr := verifyManifestToString(manifest)
	if strErr != "" {
		if manifestVerify {
			return nil, fmt.Errorf("%s", strErr)
		}
		ret = append(ret, "Manifest is generated with the following findings:")
		ret = append(ret, strErr)
	}

	if manifestSinglefile {
		jsonContent, err := marshalIndentProd(manifest, "", " ")
		if err != nil {
			return nil, err
		}
		fileName := filepath.Join(dir, "manifest.json")
		f, err := utilSystemAPI.OSCreate(fileName)
		if err != nil {
			return nil, err
		}
		_, err = utilSystemAPI.FileWrite(f, jsonContent)
		f.Close()
		if err != nil {
			return nil, err
		}
		ret = append(ret, fileName)
	}

	if manifestArchive {
		zip, err := utilAPI.ZipDir(dir, "manifest.zip")
		if err != nil {
			return nil, err
		}
		ret = append(ret, zip)
	}

	return ret, nil
}

func verifyManifest(manifest []metadata.Package) error {
	for i, pkg := range manifest {
		if pkg.Id == "" {
			return fmt.Errorf("Package number %d: Id is missed", i)
		}
		if pkg.InstallerType == "" {
			return fmt.Errorf("Package %s: InstallerType is missed", pkg.Id)
		}
		if pkg.InstallerType == "archive" && pkg.Version == "" {
			return fmt.Errorf("Package %s: is archive; and must have version", pkg.Id)
		}
		if pkg.Version != "" && pkg.InstallerType == "archive" {
			_, err := semver.NewVersion(pkg.Version)
			if err != nil {
				return fmt.Errorf("Package %s, version %s: must be Semanitc, parsing error: %w", pkg.Id, pkg.Version, err)
			}
		}
		if pkg.Dependencies != nil {
			for _, dep := range pkg.Dependencies {
				if dep.Version == "" {
					idx := slices.IndexFunc(manifest, func(p metadata.Package) bool { return p.Id == dep.Id })
					if idx == -1 {
						return fmt.Errorf("%s composite pkg: %s, dependency not found: %s", pkg.InstallerType, pkg.Id, dep.Id)
					}
				} else {
					idx := slices.IndexFunc(manifest, func(p metadata.Package) bool {
						return p.Id == dep.Id && p.Version == dep.Version
					})
					if idx == -1 {
						return fmt.Errorf("%s composite pkg: %s, dependency no version found for id %s/%s", pkg.InstallerType, pkg.Id, dep.Id, dep.Version)
					}
				}
			}
		}
		if pkg.InstallerType == "archive" && len(pkg.Dependencies) == 0 && len(pkg.Archives) == 0 {
			return fmt.Errorf("Pkg %s: no dependencies and no archives defined", pkg.Id)
		}
		if pkg.InstallerType == "archive" && len(pkg.Dependencies) == 0 {
			if len(pkg.Archives) == 1 && pkg.Archives[0].OS == "*" && pkg.Archives[0].Arch == "*" {
				continue
			}
			idx := slices.IndexFunc(pkg.Archives, func(p metadata.Archive) bool {
				return p.OS == "windows" && p.Arch == "amd64"
			})
			if idx == -1 {
				return fmt.Errorf("Archive pkg: %s, Windows AMD64 archive is missed", pkg.Id)
			}
			idx = slices.IndexFunc(pkg.Archives, func(p metadata.Archive) bool {
				return p.OS == "linux" && p.Arch == "amd64"
			})
			if idx == -1 {
				return fmt.Errorf("Archive pkg: %s, Linux AMD64 archive is missed", pkg.Id)
			}
			idx = slices.IndexFunc(pkg.Archives, func(p metadata.Archive) bool {
				return p.OS == "darwin" && p.Arch == "amd64"
			})
			if idx == -1 {
				return fmt.Errorf("Archive pkg: %s, Darwin AMD64 archive is missed", pkg.Id)
			}
		}

		for j := len(manifest) - 1; j >= 0; j-- {
			if i == j {
				break
			}
			if manifest[j].Id == pkg.Id {
				if pkg.Version == manifest[j].Version {
					return fmt.Errorf("pkg %s: two instances with the same version: engine1: %s; engine2: %s; version: %s",
						pkg.Id, pkg.InstallerType, manifest[j].InstallerType, pkg.Version)
				}
			}
		}
	}
	return nil
}

func verifyManifestToString(manifest []metadata.Package) string {
	var sb strings.Builder
	for i, pkg := range manifest {
		if pkg.Id == "" {
			sb.WriteString(fmt.Sprintf("Package number %d: Id is missed\n", i))
		}
		if pkg.InstallerType == "" {
			sb.WriteString(fmt.Sprintf("Package %s: InstallerType is missed\n", pkg.Id))
		}
		if pkg.InstallerType == "archive" && pkg.Version == "" {
			sb.WriteString(fmt.Sprintf("Package %s: is archive; and must have version\n", pkg.Id))
		}
		if pkg.Version != "" && pkg.InstallerType == "archive" {
			_, err := semver.NewVersion(pkg.Version)
			if err != nil {
				sb.WriteString(fmt.Sprintf("Package %s, version %s: must be Semanitc, parsing error: %s\n", pkg.Id, pkg.Version, err))
			}
		}
		if pkg.Dependencies != nil {
			for _, dep := range pkg.Dependencies {
				if dep.Version == "" {
					idx := slices.IndexFunc(manifest, func(p metadata.Package) bool { return p.Id == dep.Id })
					if idx == -1 {
						sb.WriteString(fmt.Sprintf("%s composite pkg: %s, dependency not found: %s\n", pkg.InstallerType, pkg.Id, dep.Id))
					}
				} else {
					idx := slices.IndexFunc(manifest, func(p metadata.Package) bool {
						return p.Id == dep.Id && p.Version == dep.Version
					})
					if idx == -1 {
						sb.WriteString(fmt.Sprintf("%s composite pkg: %s, dependency no version found for id %s/%s\n", pkg.InstallerType, pkg.Id, dep.Id, dep.Version))
					}
				}
			}
		}
		if pkg.InstallerType == "archive" && len(pkg.Dependencies) == 0 && len(pkg.Archives) == 0 {
			sb.WriteString(fmt.Sprintf("Pkg %s: no dependencies and no archives defined\n", pkg.Id))
		}
		if pkg.InstallerType == "archive" && len(pkg.Dependencies) == 0 {
			if len(pkg.Archives) == 1 && pkg.Archives[0].OS == "*" && pkg.Archives[0].Arch == "*" {
				continue
			}
			idx := slices.IndexFunc(pkg.Archives, func(p metadata.Archive) bool {
				return p.OS == "windows" && p.Arch == "amd64"
			})
			if idx == -1 {
				sb.WriteString(fmt.Sprintf("Archive pkg: %s, Windows AMD64 archive is missed\n", pkg.Id))
			}
			idx = slices.IndexFunc(pkg.Archives, func(p metadata.Archive) bool {
				return p.OS == "linux" && p.Arch == "amd64"
			})
			if idx == -1 {
				sb.WriteString(fmt.Sprintf("Archive pkg: %s, Linux AMD64 archive is missed\n", pkg.Id))
			}
			idx = slices.IndexFunc(pkg.Archives, func(p metadata.Archive) bool {
				return p.OS == "darwin" && p.Arch == "amd64"
			})
			if idx == -1 {
				sb.WriteString(fmt.Sprintf("Archive pkg: %s, Darwin AMD64 archive is missed\n", pkg.Id))
			}
		}

		for j := len(manifest) - 1; j >= 0; j-- {
			if i == j {
				break
			}
			if manifest[j].Id == pkg.Id {
				if pkg.Version == manifest[j].Version {
					sb.WriteString(fmt.Sprintf("pkg %s: duplicates: engine1: %s; engine2: %s; version: %s\n",
						pkg.Id, pkg.InstallerType, manifest[j].InstallerType, pkg.Version))
				}
			}
		}
	}
	return sb.String()
}

func preparePkgsForRecipe(manifest []metadata.Package, recipe *metadata.Recipe) ([]metadata.Package, error) {
	ret := []metadata.Package{}
	for _, recipePkg := range recipe.Packages {
		pkg, err := metadata.SearchManifestPackage(manifest, recipePkg.Id, recipePkg.ManifestSearchVersion(), recipePkg.ManifestSearchAllowPrerelease())
		if err != nil {
			if recipePkg.Optional {
				fmt.Printf("Warning: package %s not found in the manifest\n", recipePkg.IdVersion())
				continue
			}
			return nil, fmt.Errorf("error searching manifest for package %s: %w", recipePkg.IdVersion(), err)
		}
		if checkDuplicates(ret, pkg) {
			ret = append(ret, pkg)
		}
		for _, dep := range pkg.Dependencies {
			depPkg, err := metadata.SearchManifestPackage(manifest, dep.Id, dep.Version, false)
			if err != nil {
				fmt.Printf("Warning: dependency package %s not found; group pkg: %s\n", dep.IdVersion(), pkg.IdVersion())
			}
			if checkDuplicates(ret, depPkg) {
				ret = append(ret, depPkg)
			}
		}
	}
	return ret, nil
}

func checkDuplicates(pkgs []metadata.Package, pkg metadata.Package) bool {
	idx := slices.IndexFunc(pkgs, func(p metadata.Package) bool {
		return p.Id == pkg.Id && p.Version == pkg.Version
	})
	return idx == -1
}

func deduplicatePackages(in []metadata.Package) []metadata.Package {
	if len(in) < 2 {
		return in
	}
	out := make([]metadata.Package, 0, len(in))
	for _, cand := range in {
		dup := false
		for i := range out {
			if cand.IsEqual(out[i]) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, cand)
		}
	}
	return out
}
