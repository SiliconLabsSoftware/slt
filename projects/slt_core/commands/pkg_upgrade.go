/*******************************************************************************
 * @file
 * @brief Rewriting of stream-aware dependencies during recipe upgrades.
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
	"path/filepath"
	"strings"

	"slt/slt_core/metadata"
)

type pkgUpgradeInfoResponse struct {
	Status  string `json:"status"`
	Recipe  string `json:"recipe"`
	Warning string `json:"warning,omitempty"`
}

// PkgUpgrade moves a recipe onto a target release stream, rewrites eligible dependency
// versions to ~, then runs the same post-edit path as UpdateRecipe.
// See release-stream-dev.md § "slt pkg upgrade".
func (context *Core) PkgUpgrade(args Args) (string, error) {
	fileName, err := extractOption(args, metadata.ArgFileName, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgFileName], fileName, metadata.ArgFileName)
	}
	if fileName == "" {
		return "", fmt.Errorf("recipe file path is required")
	}

	fileName, err = context.util.NormalizeLockRecipePath(fileName)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(filepath.Ext(fileName), ".lock") {
		return "", fmt.Errorf("pkg upgrade does not accept a .lock file: %s", fileName)
	}
	if !context.util.FileExists(fileName) {
		return "", fmt.Errorf("recipe file does not exist: %s", fileName)
	}

	isJSON, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgJsonOutput], isJSON, metadata.ArgJsonOutput)
	}

	force, err := extractOption(args, metadata.ArgForce, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgForce], force, metadata.ArgForce)
	}

	flagStream, err := extractOption(args, metadata.ArgReleaseStream, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgReleaseStream], flagStream, metadata.ArgReleaseStream)
	}
	flagStream = strings.TrimSpace(flagStream)

	engineOptions, err := createEngineOptions(args)
	if err != nil {
		return "", err
	}

	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()

	recipe, err := context.ReadRecipeFile(fileName)
	if err != nil {
		return "", err
	}
	if err := validateRecipeEarlyGates(recipe, RecipeGateUpdate); err != nil {
		return "", err
	}
	if err := validatePkgUpgradeRecipeReleaseStream(recipe); err != nil {
		return "", err
	}

	manifestData, err := context.collectManifestReleaseStreamData()
	if err != nil {
		return "", err
	}

	target, err := resolveUpgradeTargetStream(manifestData.streams, flagStream)
	if err != nil {
		return "", err
	}

	currentStream := strings.TrimSpace(recipe.ReleaseStream)
	streamChanged := currentStream != target
	depChanges, _ := countPkgUpgradeDepChanges(recipe, manifestData.streamAwareIds, manifestData.manifestIds)
	needSave := streamChanged || depChanges > 0

	var infoMsg string
	switch {
	case currentStream == target:
		infoMsg = fmt.Sprintf("%s is already set in recipe", target)
	case depChanges == 0:
		infoMsg = fmt.Sprintf("release-stream would change to %s; no dependency versions changed", target)
	}

	var rewriteWarnings []string
	if needSave {
		rewriteWarnings = applyPkgUpgradeRewrites(recipe, target, manifestData.streamAwareIds, manifestData.manifestIds)
		if err := context.SaveRecipeFile(fileName, recipe); err != nil {
			return "", fmt.Errorf("failed to save recipe after upgrade: %w", err)
		}
	}

	lintReport, lintErr := context.PkgLint(Args{
		metadata.ArgFileName:   fileName,
		metadata.ArgForce:      force,
		metadata.ArgJsonOutput: isJSON,
	})
	if lintErr != nil {
		return formatUpdateLintBlock(lintReport), lintErr
	}
	emitUpdateLintReport(context, lintReport)

	res, installErr := context.backupSiblingLockAndInstall(fileName, recipe, isJSON, &engineOptions)
	if !isJSON {
		if streamChanged {
			res = prependPkgUpgradeStreamSet(res, target)
		}
		if infoMsg != "" {
			res = prependPkgUpgradeInfo(res, infoMsg)
		}
	}
	if installErr != nil && len(rewriteWarnings) > 0 {
		res = appendPkgUpgradeWarnings(res, rewriteWarnings)
	}
	return res, installErr
}

func validatePkgUpgradeRecipeReleaseStream(recipe *metadata.Recipe) error {
	if recipe == nil {
		return fmt.Errorf("recipe is required")
	}
	if strings.TrimSpace(recipe.ReleaseStream) == "" {
		return fmt.Errorf("release-stream is not set in recipe")
	}
	return nil
}

func resolveUpgradeTargetStream(streams []string, flagStream string) (string, error) {
	if len(streams) == 0 {
		return "", fmt.Errorf("no release streams found in manifest")
	}
	if flagStream == "" {
		latest, ok := metadata.PickLatestVersionString(streams)
		if !ok {
			return "", fmt.Errorf("no release streams found in manifest")
		}
		return latest, nil
	}
	for _, stream := range streams {
		if stream == flagStream {
			return flagStream, nil
		}
	}
	return "", fmt.Errorf("release stream %q not found in manifest", flagStream)
}

func countPkgUpgradeDepChanges(recipe *metadata.Recipe, streamAwareIds, manifestIds map[string]bool) (int, []string) {
	if recipe == nil {
		return 0, nil
	}
	var warnings []string
	changes := 0
	for i := range recipe.Packages {
		pkg := &recipe.Packages[i]
		if pkg.Escape {
			continue
		}
		if !manifestIds[pkg.Id] {
			warnings = append(warnings, fmt.Sprintf("package %q not found in manifest", pkg.Id))
			continue
		}
		if !streamAwareIds[pkg.Id] {
			continue
		}
		if strings.TrimSpace(pkg.Version) != "~" {
			changes++
		}
	}
	return changes, warnings
}

func applyPkgUpgradeRewrites(recipe *metadata.Recipe, targetStream string, streamAwareIds, manifestIds map[string]bool) []string {
	recipe.ReleaseStream = targetStream
	recipe.ReleaseStreamPresent = true

	var warnings []string
	seenMissing := map[string]bool{}
	for i := range recipe.Packages {
		pkg := &recipe.Packages[i]
		if pkg.Escape {
			continue
		}
		if !manifestIds[pkg.Id] {
			if !seenMissing[pkg.Id] {
				seenMissing[pkg.Id] = true
				warnings = append(warnings, fmt.Sprintf("package %q not found in manifest", pkg.Id))
			}
			continue
		}
		if !streamAwareIds[pkg.Id] {
			continue
		}
		pkg.Version = "~"
	}
	return warnings
}

func formatPkgUpgradeInfo(recipePath, warning string, isJSON bool) string {
	if isJSON {
		payload, err := json.Marshal(pkgUpgradeInfoResponse{
			Status:  "ok",
			Recipe:  recipePath,
			Warning: warning,
		})
		if err != nil {
			return warning
		}
		return string(payload)
	}
	return warning
}

func prependPkgUpgradeStreamSet(res, targetStream string) string {
	msg := fmt.Sprintf("release-stream is set to %s", targetStream)
	if strings.TrimSpace(res) == "" {
		return msg
	}
	return msg + "\n" + strings.TrimRight(res, "\n")
}

func prependPkgUpgradeInfo(res, info string) string {
	if strings.TrimSpace(info) == "" {
		return res
	}
	if strings.TrimSpace(res) == "" {
		return info
	}
	return info + "\n" + strings.TrimRight(res, "\n")
}

func appendPkgUpgradeWarnings(res string, warnings []string) string {
	if len(warnings) == 0 {
		return res
	}
	var sb strings.Builder
	if strings.TrimSpace(res) != "" {
		sb.WriteString(strings.TrimRight(res, "\n"))
		sb.WriteByte('\n')
	}
	for _, w := range warnings {
		sb.WriteString("Warning: ")
		sb.WriteString(w)
		sb.WriteByte('\n')
	}
	return sb.String()
}
