/*******************************************************************************
 * @file
 * @brief Temporary changes to Conan profile replacement rules during dependency resolution.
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

package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Purpose: dependency intentionally leaves release-stream constraints (SLT-only flag).
var FLAG_ESCAPE string = "escape"

const profileSectionReplaceRequires = "[replace_requires]"
const profileSectionReplaceToolRequires = "[replace_tool_requires]"
const dependenciesDefaultProfileName = "default"
const escapeTempProfilePrefix = "slt-escape-"

type profileEscapeBackup struct {
	tempProfilePath string
	applied         bool
}

type escapeProfileOps struct {
	copyProfile func(sourceProfileName string) (tempProfileName, tempProfilePath string, err error)
	patch       func(profilePath string, escapedRefs []ConanPkgRef) error
	remove      func(tempProfilePath string) error
}

var productionEscapeProfileOps = escapeProfileOps{
	copyProfile: copyConanProfile,
	patch:       patchProfileEscapeReplaceRequires,
	remove:      removeEscapeTempProfile,
}

// resolveDependenciesProfileName returns the Conan profile name for dependencies.
// Mirrors install: explicit profile when set, otherwise "default".
func resolveDependenciesProfileName(profileFilename string) string {
	name := strings.TrimSpace(profileFilename)
	if name != "" {
		return name
	}
	return dependenciesDefaultProfileName
}

func conanProfileFilePath(profileName string) (string, error) {
	conanHome := GetConanHomeDir()
	if conanHome == "" {
		return "", errors.New(ERR_MSG_CONAN_HOME_NO_PATH)
	}
	return filepath.Join(conanHome, "profiles", profileName), nil
}

func collectEscapedConanRefs(refs []ConanPkgRef) []ConanPkgRef {
	escaped := make([]ConanPkgRef, 0)
	for _, ref := range refs {
		if ref.hasFlag(FLAG_ESCAPE) {
			escaped = append(escaped, ref)
		}
	}
	return escaped
}

func escapeReplaceRequiresLine(pkg ConanPkgRef) string {
	return fmt.Sprintf("%s/*@*/*: %s", pkg.Name, pkg.getPkgId())
}

func isProfileSectionHeader(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")
}

func findProfileSectionIndex(lines []string, sectionHeader string) int {
	for i, line := range lines {
		if strings.TrimSpace(line) == sectionHeader {
			return i
		}
	}
	return -1
}

func profileSectionHasExactLine(content, sectionHeader, line string) bool {
	lines := strings.Split(content, "\n")
	sectionIdx := findProfileSectionIndex(lines, sectionHeader)
	if sectionIdx < 0 {
		return false
	}
	for i := sectionIdx + 1; i < len(lines); i++ {
		if isProfileSectionHeader(lines[i]) {
			break
		}
		if strings.TrimSpace(lines[i]) == line {
			return true
		}
	}
	return false
}

func dedupeReplaceRequiresLines(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}
	seen := make(map[string]struct{}, len(lines))
	deduped := make([]string, 0, len(lines))
	for _, line := range lines {
		if _, exists := seen[line]; exists {
			continue
		}
		seen[line] = struct{}{}
		deduped = append(deduped, line)
	}
	return deduped
}

func appendLinesToProfileSection(content, sectionHeader string, newLines []string) string {
	if len(newLines) == 0 {
		return content
	}

	var linesToAdd []string
	for _, line := range newLines {
		if profileSectionHasExactLine(content, sectionHeader, line) {
			continue
		}
		linesToAdd = append(linesToAdd, line)
	}
	if len(linesToAdd) == 0 {
		return content
	}

	if strings.TrimSpace(content) == "" {
		var b strings.Builder
		b.WriteString(sectionHeader)
		b.WriteByte('\n')
		for _, line := range linesToAdd {
			b.WriteString(line)
			b.WriteByte('\n')
		}
		return b.String()
	}

	lines := strings.Split(content, "\n")
	sectionIdx := findProfileSectionIndex(lines, sectionHeader)
	if sectionIdx < 0 {
		var b strings.Builder
		b.WriteString(strings.TrimRight(content, "\n"))
		b.WriteByte('\n')
		b.WriteString(sectionHeader)
		b.WriteByte('\n')
		for _, line := range linesToAdd {
			b.WriteString(line)
			b.WriteByte('\n')
		}
		return b.String()
	}

	insertAt := len(lines)
	for i := sectionIdx + 1; i < len(lines); i++ {
		if isProfileSectionHeader(lines[i]) {
			insertAt = i
			break
		}
	}

	updated := make([]string, 0, len(lines)+len(linesToAdd))
	updated = append(updated, lines[:insertAt]...)
	updated = append(updated, linesToAdd...)
	updated = append(updated, lines[insertAt:]...)
	return strings.Join(updated, "\n")
}

func copyConanProfile(sourceProfileName string) (tempProfileName, tempProfilePath string, err error) {
	sourcePath, err := conanProfileFilePath(sourceProfileName)
	if err != nil {
		return "", "", err
	}
	content, err := os.ReadFile(sourcePath)
	if err != nil {
		return "", "", fmt.Errorf("read conan profile %s: %w", sourcePath, err)
	}

	conanHome := GetConanHomeDir()
	profilesDir := filepath.Join(conanHome, "profiles")
	tempFile, err := os.CreateTemp(profilesDir, escapeTempProfilePrefix+"*")
	if err != nil {
		return "", "", fmt.Errorf("create escape temp profile: %w", err)
	}
	tempProfilePath = tempFile.Name()
	tempProfileName = filepath.Base(tempProfilePath)

	if _, err := tempFile.Write(content); err != nil {
		_ = tempFile.Close()
		_ = os.Remove(tempProfilePath)
		return "", "", fmt.Errorf("copy conan profile to %s: %w", tempProfilePath, err)
	}
	if err := tempFile.Close(); err != nil {
		_ = os.Remove(tempProfilePath)
		return "", "", fmt.Errorf("close escape temp profile %s: %w", tempProfilePath, err)
	}
	return tempProfileName, tempProfilePath, nil
}

func removeEscapeTempProfile(tempProfilePath string) error {
	if tempProfilePath == "" {
		return nil
	}
	if err := os.Remove(tempProfilePath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("remove escape temp profile %s: %w", tempProfilePath, err)
	}
	ConanLog("Removed escape temp profile %s\n", tempProfilePath)
	return nil
}

func patchProfileEscapeReplaceRequires(profilePath string, escapedRefs []ConanPkgRef) error {
	var requiresLines []string
	var toolRequiresLines []string
	for _, ref := range escapedRefs {
		line := escapeReplaceRequiresLine(ref)
		if ref.hasFlag(FLAG_TOOL_REQUIRES) {
			toolRequiresLines = append(toolRequiresLines, line)
		} else {
			requiresLines = append(requiresLines, line)
		}
	}
	requiresLines = dedupeReplaceRequiresLines(requiresLines)
	toolRequiresLines = dedupeReplaceRequiresLines(toolRequiresLines)

	contentBytes, err := os.ReadFile(profilePath)
	if err != nil {
		return fmt.Errorf("read conan profile %s: %w", profilePath, err)
	}
	content := string(contentBytes)
	content = appendLinesToProfileSection(content, profileSectionReplaceRequires, requiresLines)
	content = appendLinesToProfileSection(content, profileSectionReplaceToolRequires, toolRequiresLines)

	fileMode := os.FileMode(0o600)
	if info, statErr := os.Stat(profilePath); statErr == nil {
		fileMode = info.Mode().Perm()
	}
	if err := os.WriteFile(profilePath, []byte(content), fileMode); err != nil {
		return fmt.Errorf("write conan profile %s: %w", profilePath, err)
	}
	return nil
}

func applyEscapeReplaceRequiresToProfileWithOps(
	baseProfileName string,
	escapedRefs []ConanPkgRef,
	ops escapeProfileOps,
) (string, *profileEscapeBackup, error) {
	if len(escapedRefs) == 0 {
		return baseProfileName, nil, nil
	}

	tempProfileName, tempProfilePath, err := ops.copyProfile(baseProfileName)
	if err != nil {
		return "", nil, err
	}
	backup := &profileEscapeBackup{
		tempProfilePath: tempProfilePath,
	}
	if err := ops.patch(tempProfilePath, escapedRefs); err != nil {
		return "", nil, errors.Join(err, ops.remove(tempProfilePath))
	}
	backup.applied = true
	ConanLog("Applied escape replace_requires to temp profile %s (from %s) for %d ref(s)\n",
		tempProfilePath, baseProfileName, len(escapedRefs))
	return tempProfileName, backup, nil
}

// applyEscapeReplaceRequiresToProfile copies the base profile to a temp file, patches
// escape replace_requires there, and returns the temp profile name for Conan --profile.
// The base profile is never modified.
func applyEscapeReplaceRequiresToProfile(baseProfileName string, escapedRefs []ConanPkgRef) (string, *profileEscapeBackup, error) {
	return applyEscapeReplaceRequiresToProfileWithOps(baseProfileName, escapedRefs, productionEscapeProfileOps)
}

func restoreProfileEscapeBackup(backup *profileEscapeBackup) error {
	if backup == nil || !backup.applied {
		return nil
	}
	return removeEscapeTempProfile(backup.tempProfilePath)
}
