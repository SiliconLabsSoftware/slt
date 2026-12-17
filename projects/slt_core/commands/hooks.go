/*******************************************************************************
 * @file
 * @brief Discovery and execution of archive package lifecycle hooks.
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

//Package commands implementation
package commands

import (
	"fmt"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

// HookResult holds the result of a hook execution (e.g. postinstall, preuninstall) for a single package.
type HookResult struct {
	PackageId string
	Success   bool
	Result    *metadata.ApackExecutionResults
	Error     error
}

// executeHooks runs the named hook (e.g. "postinstall", "preuninstall") from apack.json for the given packages.
// Returns a slice of results for packages that had the hook (skips packages without the hook).
func (context *Core) executeHooks(pkgs []metadata.LocalPackage, hookName string) []HookResult {
	var results []HookResult

	for _, pkg := range pkgs {
		if pkg.InstallerType != metadata.ArchiveEngine {
			continue
		}

		apack, found := context.apack.FindApackWithFunction(pkg, hookName)
		if !found {
			continue
		}

		if context.progressInfo != nil {
			context.progressInfo.ReportProgess(fmt.Sprintf("Running %s hook for %s...", hookName, pkg.IdVersion()))
		}
		logger.Log("Executing %s hook for package %s from %s", hookName, pkg.IdVersion(), apack.ApackFileName)

		result, err := context.apack.RunApackFunc(apack, hookName, nil)

		hookResult := HookResult{
			PackageId: pkg.Id,
			Result:    result,
			Error:     err,
			Success:   err == nil,
		}
		results = append(results, hookResult)

		if err != nil {
			if result != nil {
				logger.Log("%s stderr: %s", hookName, result.Stderr)
			}
			errorMsg := fmt.Sprintf("Warning: %s hook failed for package %s: %v", hookName, pkg.IdVersion(), err)
			logger.Log(errorMsg)
			if context.progressInfo != nil {
				context.progressInfo.ReportProgess(errorMsg)
			}
		} else {
			logger.Log("%s hook completed successfully for package %s", hookName, pkg.IdVersion())
			if context.progressInfo != nil {
				context.progressInfo.ReportProgess(fmt.Sprintf("%s hook completed for %s", hookName, pkg.IdVersion()))
			}
		}
	}

	return results
}

// findArchivePackageByRef returns the archive package in localPkgs matching pkgRef (latest version if Version is empty).
func findArchivePackageByRef(localPkgs []metadata.LocalPackage, pkgRef *metadata.Ref) (*metadata.LocalPackage, error) {
	if pkgRef.Version == "" {
		var candidatePkgs []metadata.LocalPackage
		for i := range localPkgs {
			if localPkgs[i].Id == pkgRef.Id && localPkgs[i].InstallerType == metadata.ArchiveEngine {
				candidatePkgs = append(candidatePkgs, localPkgs[i])
			}
		}
		if len(candidatePkgs) == 0 {
			return nil, fmt.Errorf("package %s not found in installed packages", pkgRef.Id)
		}
		latestPkg, _, err := findLatestPackage(candidatePkgs)
		if err != nil {
			return nil, fmt.Errorf("failed to determine latest version: %w", err)
		}
		return &latestPkg, nil
	}
	for i := range localPkgs {
		if localPkgs[i].Id == pkgRef.Id && localPkgs[i].Version == pkgRef.Version && localPkgs[i].InstallerType == metadata.ArchiveEngine {
			return &localPkgs[i], nil
		}
	}
	return nil, fmt.Errorf("package %s version %s not found in installed packages", pkgRef.Id, pkgRef.Version)
}

// runHookForPackage runs the named hook for a single package identified by ref (e.g. "id" or "id/version").
// Used by RunPostInstall and RunPreUninstall.
func (context *Core) runHookForPackage(args Args, hookName string) (string, error) {
	ref, ok := args["ref"].(string)
	if !ok || ref == "" {
		return "", fmt.Errorf("package reference (ref) is required")
	}

	pkgRef, err := metadata.MakeRef(ref)
	if err != nil {
		return "", fmt.Errorf("invalid package reference: %w", err)
	}

	localPkgs, err := context.util.ReadLocals()
	if err != nil {
		return "", fmt.Errorf("failed to read installed packages: %w", err)
	}

	targetPkg, err := findArchivePackageByRef(localPkgs, pkgRef)
	if err != nil {
		return "", err
	}

	results := context.executeHooks([]metadata.LocalPackage{*targetPkg}, hookName)
	if len(results) == 0 {
		return "", fmt.Errorf("package %s does not have a %s function in its apack.json", targetPkg.IdVersion(), hookName)
	}

	result := results[0]
	if !result.Success {
		stderr := ""
		if result.Result != nil {
			stderr = result.Result.Stderr
		}
		return "", fmt.Errorf("%s hook failed: %w\n%s", hookName, result.Error, stderr)
	}

	logHookResult(hookName, targetPkg.IdVersion(), result.Result)
	return fmt.Sprintf("%s hook completed successfully for package %s", hookName, targetPkg.IdVersion()), nil
}

// logHookResult logs stdout/stderr from a hook result if present.
func logHookResult(hookName, pkgId string, res *metadata.ApackExecutionResults) {
	if res == nil {
		return
	}
	if res.Stdout != "" {
		logger.Log("%s stdout: %s", hookName, res.Stdout)
	}
	if res.Stderr != "" {
		logger.Log("%s stderr: %s", hookName, res.Stderr)
	}
}
