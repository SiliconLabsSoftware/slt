/*******************************************************************************
 * @file
 * @brief Selectable release-stream and dependency checks for recipes.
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
	"strings"
	"unicode"

	"slt/slt_core/metadata"
)

const (
	lintCheckReleaseStream = "release-stream"
	lintCheckVersion       = "version"
	lintCheckChannel       = "channel"
	lintCheckAll           = "all"
	lintCheckNone          = "none"

	lintSkippedVersion0Msg = "lint - skipped: recipe version is 0 (release-stream lint applies when version >= 1)"
)

// pkgLintKnownChecks is the registry of selectable PkgLint rule IDs (extensible).
var pkgLintKnownChecks = []string{
	lintCheckReleaseStream,
	lintCheckVersion,
	lintCheckChannel,
}

type pkgLintCheckSet map[string]struct{}

func (s pkgLintCheckSet) has(id string) bool {
	_, ok := s[id]
	return ok
}

func allPkgLintChecks() pkgLintCheckSet {
	out := make(pkgLintCheckSet, len(pkgLintKnownChecks))
	for _, id := range pkgLintKnownChecks {
		out[id] = struct{}{}
	}
	return out
}

func pkgLintChecksAllowedMsg() string {
	return "all, none, " + strings.Join(pkgLintKnownChecks, ", ")
}

// parsePkgLintChecks builds the enabled-check set from CLI/Core args tokens.
// raw nil means the flag was omitted → all checks. Empty after trim → error.
// Token "all" enables every known check. Token "none" enables no checks (lint OK, no findings).
// Unknown names → error. "all" and "none" together → error.
func parsePkgLintChecks(raw []string) (pkgLintCheckSet, error) {
	if raw == nil {
		return allPkgLintChecks(), nil
	}
	tokens := make([]string, 0, len(raw))
	for _, part := range raw {
		for _, t := range strings.Split(part, ",") {
			t = strings.TrimSpace(t)
			if t != "" {
				tokens = append(tokens, t)
			}
		}
	}
	if len(tokens) == 0 {
		return nil, fmt.Errorf("invalid --checks: at least one check is required (allowed: %s)", pkgLintChecksAllowedMsg())
	}
	hasAll := false
	hasNone := false
	for _, t := range tokens {
		switch t {
		case lintCheckAll:
			hasAll = true
		case lintCheckNone:
			hasNone = true
		}
	}
	if hasAll && hasNone {
		return nil, fmt.Errorf("invalid --checks: cannot combine %q and %q", lintCheckAll, lintCheckNone)
	}
	if hasNone {
		return pkgLintCheckSet{}, nil
	}
	if hasAll {
		return allPkgLintChecks(), nil
	}
	known := make(map[string]struct{}, len(pkgLintKnownChecks))
	for _, id := range pkgLintKnownChecks {
		known[id] = struct{}{}
	}
	out := make(pkgLintCheckSet)
	for _, t := range tokens {
		if _, ok := known[t]; !ok {
			return nil, fmt.Errorf("invalid lint check %q (allowed: %s)", t, pkgLintChecksAllowedMsg())
		}
		out[t] = struct{}{}
	}
	return out, nil
}

func parsePkgLintChecksFromArgs(args Args) (pkgLintCheckSet, error) {
	if _, present := args[metadata.ArgPkgLintChecks]; !present {
		return allPkgLintChecks(), nil
	}
	raw, err := extractOption(args, metadata.ArgPkgLintChecks, []string(nil))
	if err != nil {
		return nil, wrongTypeWarning(args[metadata.ArgPkgLintChecks], raw, metadata.ArgPkgLintChecks)
	}
	return parsePkgLintChecks(raw)
}

type pkgLintError struct {
	Check   string `json:"check"`
	Package string `json:"package"`
	Message string `json:"message"`
}

type pkgLintResult struct {
	Status   string         `json:"status"`
	Recipe   string         `json:"recipe"`
	Errors   []pkgLintError `json:"errors"`
	Warnings []pkgLintError `json:"warnings"`
}

// PkgLint validates a recipe against release-stream lint rules.
//
// Args:
//   - "fileName" (string): path to the input recipe file (already resolved by CLI; must exist)
//   - "force" (bool, default false): findings are warnings + exit 0; without force, findings are errors + non-zero
//   - "json" (bool, default false): JSON output instead of human text
//   - "checks" ([]string, optional): lint rule IDs to run (release-stream, version, channel, all, or none).
//     Omitted → all checks. "none" → skip all rules (lint OK, no findings/warnings).
//     Used by slt pkg lint --checks; update / pkg add / pkg remove omit this and always run all checks.
//
// Recipe version gate: checks run only when recipe Version >= 1. Version 0 → skip checks
// (human skip info; JSON is plain ok with empty errors/warnings).
//
// Scope: [dependency] entries only (plus top-level release-stream / version).
// Collect every finding from enabled checks (no fail-fast).
//
// Checks (Version >= 1):
//  1. Conan only (after installer resolution): exact version with a third numeric segment
//     (patch) fails (e.g. "1.2.3", "1.2.3-rc1", "1.2.3.4"). Skip for "~", "~1.2", ranges,
//     exact without third segment ("1.2", "1"), empty. Non-Conan → skip. Skip when escape=true.
//  2. Conan only (after installer resolution): explicit recipe channel or ref channel that equals
//     top-level release-stream fails. Missing / different channel OK. Channel value from recipe only.
//     Skip package when escape=true. Skip check when release-stream is missing (check 3 covers that).
//  3. release-stream required — missing top-level release-stream is a finding.
//
// Installer resolution (lazy): recipe installer if set; else manifest installerType only when
// needed by an enabled Conan check (version/channel); else assume Conan. Does not use pkg-types.
// See release-stream-dev.md § "2. slt pkg lint".
func (c *Core) PkgLint(args Args) (string, error) {
	fileName, err := extractOption(args, metadata.ArgFileName, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgFileName], fileName, metadata.ArgFileName)
	}
	if fileName == "" {
		return "", fmt.Errorf("fileName is required")
	}

	force, err := extractOption(args, metadata.ArgForce, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgForce], force, metadata.ArgForce)
	}

	isJSON, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgJsonOutput], isJSON, metadata.ArgJsonOutput)
	}

	checks, err := parsePkgLintChecksFromArgs(args)
	if err != nil {
		return "", err
	}

	recipe, err := c.ReadRecipeFile(fileName)
	if err != nil {
		return "", err
	}

	if recipe.Version < 1 {
		return formatPkgLintSkipped(fileName, isJSON)
	}

	findings, err := c.collectPkgLintFindings(recipe, checks)
	if err != nil {
		return "", err
	}
	return formatPkgLintOutput(fileName, findings, force, isJSON)
}

func (c *Core) collectPkgLintFindings(recipe *metadata.Recipe, checks pkgLintCheckSet) ([]pkgLintError, error) {
	var findings []pkgLintError

	// Check 3: release-stream required.
	if checks.has(lintCheckReleaseStream) && strings.TrimSpace(recipe.ReleaseStream) == "" {
		findings = append(findings, pkgLintError{
			Check:   lintCheckReleaseStream,
			Message: "release-stream is not set",
		})
	}

	needInstallers := checks.has(lintCheckVersion) || checks.has(lintCheckChannel)
	var resolvedInstallers []string
	if needInstallers {
		var err error
		resolvedInstallers, err = c.resolvePkgLintInstallers(recipe.Packages)
		if err != nil {
			return nil, err
		}
	}

	// Check 1: exact versions with a patch (third numeric segment) — Conan only.
	if checks.has(lintCheckVersion) {
		for i, pkg := range recipe.Packages {
			if resolvedInstallers[i] != metadata.ConanEngine {
				continue
			}
			if pkg.Escape {
				continue
			}
			if !isExactVersionConstraint(pkg.Version) {
				continue
			}
			if versionHasPatchComponent(pkg.Version) {
				findings = append(findings, pkgLintError{
					Check:   lintCheckVersion,
					Package: pkg.Id,
					Message: fmt.Sprintf("version %q is pinned to a patch version (use ~ or a range)", pkg.Version),
				})
			}
		}
	}

	// Check 2: Conan channel must not duplicate release-stream.
	if checks.has(lintCheckChannel) {
		releaseStream := strings.TrimSpace(recipe.ReleaseStream)
		if releaseStream != "" {
			for i, pkg := range recipe.Packages {
				if resolvedInstallers[i] != metadata.ConanEngine {
					continue
				}
				if pkg.Escape {
					continue
				}

				channel, ok := explicitPkgLintChannel(pkg)
				if !ok {
					continue // missing channel → OK
				}
				if channel == releaseStream {
					findings = append(findings, pkgLintError{
						Check:   lintCheckChannel,
						Package: pkg.Id,
						Message: fmt.Sprintf("channel %q duplicates release-stream %q", channel, releaseStream),
					})
				}
			}
		}
	}

	return findings, nil
}

// resolvePkgLintInstallers returns installer type per package index.
// Recipe installer wins; unset installers trigger lazy manifest load.
// Still unknown → assume Conan. Pkg-types are not used (package type ≠ installer type).
func (c *Core) resolvePkgLintInstallers(pkgs []metadata.RecipePackage) ([]string, error) {
	resolved := make([]string, len(pkgs))
	needsLookup := false
	for i, pkg := range pkgs {
		if strings.TrimSpace(pkg.InstallerType) != "" {
			resolved[i] = pkg.InstallerType
			continue
		}
		needsLookup = true
	}
	if !needsLookup {
		return resolved, nil
	}

	manifest, err := c.loadPkgLintManifest()
	if err != nil {
		return nil, err
	}

	for i, pkg := range pkgs {
		if resolved[i] != "" {
			continue
		}
		resolved[i] = resolvePkgLintInstaller(pkg, manifest)
	}
	return resolved, nil
}

// resolvePkgLintInstaller picks installer for a package with unset recipe installer.
// Manifest installerType (exact or latest via SearchManifestPackage) → assume Conan.
func resolvePkgLintInstaller(pkg metadata.RecipePackage, manifest []metadata.Package) string {
	if found, err := metadata.SearchManifestPackage(manifest, pkg.Id, pkg.ManifestSearchVersion(), pkg.ManifestSearchAllowPrerelease()); err == nil {
		if it := strings.TrimSpace(found.InstallerType); it != "" {
			return it
		}
	}
	return metadata.ConanEngine
}

func (c *Core) loadPkgLintManifest() ([]metadata.Package, error) {
	fn := c.readManifestFn
	if fn == nil {
		fn = c.readManifest
	}
	manifest, err := fn(nil, "")
	if err != nil {
		return nil, fmt.Errorf("pkg lint: could not read manifest for installer resolution: %w", err)
	}
	return manifest, nil
}

// explicitPkgLintChannel returns a channel set explicitly on the recipe via ref or channel=.
// Manifest is not consulted. Missing channel → ok=false.
func explicitPkgLintChannel(pkg metadata.RecipePackage) (string, bool) {
	if strings.TrimSpace(pkg.Reference) != "" {
		return channelFromRef(pkg.Reference)
	}
	if ch := strings.TrimSpace(pkg.Channel); ch != "" {
		return ch, true
	}
	return "", false
}

func channelFromRef(ref string) (string, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", false
	}
	if i := strings.Index(ref, "#"); i >= 0 {
		ref = ref[:i]
	}
	if i := strings.Index(ref, "|"); i >= 0 {
		ref = ref[:i]
	}
	parsed, err := metadata.MakeReсipeFromRef(ref)
	if err != nil || parsed == nil {
		return "", false
	}
	if parsed.Channel == "" {
		return "", false
	}
	return parsed.Channel, true
}

func versionHasPatchComponent(version string) bool {
	v := strings.TrimSpace(version)
	if v == "" {
		return false
	}
	core := v
	if i := strings.IndexAny(core, "-+"); i >= 0 {
		core = core[:i]
	}
	parts := strings.Split(core, ".")
	if len(parts) < 3 {
		return false
	}
	for _, part := range parts[:3] {
		if part == "" || !isAllDigits(part) {
			return false
		}
	}
	return true
}

func isAllDigits(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func formatPkgLintSkipped(recipePath string, isJSON bool) (string, error) {
	if isJSON {
		payload, err := json.MarshalIndent(pkgLintResult{
			Status:   "ok",
			Recipe:   recipePath,
			Errors:   []pkgLintError{},
			Warnings: []pkgLintError{},
		}, "", "  ")
		if err != nil {
			return "", err
		}
		return string(payload), nil
	}
	return lintSkippedVersion0Msg, nil
}

func formatPkgLintOutput(recipePath string, findings []pkgLintError, force bool, isJSON bool) (string, error) {
	if findings == nil {
		findings = []pkgLintError{}
	}

	if isJSON {
		result := pkgLintResult{
			Status:   "ok",
			Recipe:   recipePath,
			Errors:   []pkgLintError{},
			Warnings: []pkgLintError{},
		}
		if len(findings) > 0 {
			if force {
				result.Warnings = findings
			} else {
				result.Status = "error"
				result.Errors = findings
			}
		}
		payload, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return "", err
		}
		if len(findings) > 0 && !force {
			return string(payload), fmt.Errorf("lint failed with %d error(s)", len(findings))
		}
		return string(payload), nil
	}

	if len(findings) == 0 {
		return "lint - OK", nil
	}

	header := "Lint errors:\n"
	if force {
		header = "Lint warnings:\n"
	}
	var sb strings.Builder
	sb.WriteString(header)
	for _, f := range findings {
		msg := f.Message
		if f.Check == lintCheckReleaseStream {
			msg = fmt.Sprintf("%s in %s", f.Message, recipePath)
		}
		if f.Package != "" {
			sb.WriteString(fmt.Sprintf("[%s] %s: %s\n", f.Check, f.Package, msg))
		} else {
			sb.WriteString(fmt.Sprintf("[%s] %s\n", f.Check, msg))
		}
	}
	report := strings.TrimRight(sb.String(), "\n")
	if force {
		return report, nil
	}
	return report, fmt.Errorf("lint failed with %d error(s)", len(findings))
}
