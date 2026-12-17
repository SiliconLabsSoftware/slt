/*******************************************************************************
 * @file
 * @brief Closest-match selection among candidate manifest package versions.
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

//Package metadata implementation
package metadata

import (
	"fmt"
	"slt/slt_libs/logger"
	"strconv"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// ManifestSearchOption adjusts SearchManifestPackage and SearchManifestEngine.
type ManifestSearchOption func(*manifestSearchConfig)

type manifestSearchConfig struct {
	closest bool
}

// SearchClosest requests the greatest manifest version that does not exceed the
// constraint when no version satisfies it. See SearchManifestPackage.
func SearchClosest() ManifestSearchOption {
	return func(cfg *manifestSearchConfig) {
		cfg.closest = true
	}
}

func manifestSearchConfigFrom(opts []ManifestSearchOption) manifestSearchConfig {
	var cfg manifestSearchConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// SearchManifestPackage searches the manifest for packages with the given id and returns the latest
// package whose version satisfies the version constraint.
//
// Requirements copied from `slt_cli/docs/dev/search-dev.md`:
//
// Function contract
//
//   - SearchManifestPackage(manifest []Package, id string, version string, allowPrerelease bool, opts ...ManifestSearchOption) (Package, error)
//   - Callers holding a RecipePackage with PreRelease set pass
//     recipePkg.ManifestSearchVersion() as version and recipePkg.ManifestSearchAllowPrerelease()
//     as allowPrerelease. The version rewrite applies Conan floors
//     (~11.2 → >=11.2.0-0 <11.3.0-0, >=11.2.0 <11.3.0 → >=11.2.0-0 <11.3.0-0,
//     plain 11.2.0 → >=11.2.0-0 <11.2.1-0); empty version and bare ~ are unchanged.
//     allowPrerelease is required for ">" / "<=" forms that cannot encode allowance in the string.
//   - Input version is assumed to be already sanitized by
//     ValidateVersionAgainstSltSpec in `slt_libs/util/version_validate.go`.
//   - "Latest" means greatest according to the SLT ordering rules below.
//   - When every candidate version is strict SemVer, the SemVer fast path may be used
//     (same result, faster).
//   - If no package matches id, or no candidate version satisfies the constraint, return an error.
//   - SearchClosest() changes only the no-candidate case: return the greatest manifest
//     version that does not exceed the request. An exact or in-band match still wins,
//     and callers that omit SearchClosest() (including install) are unchanged.
//     Exact version: greatest version <= the request. Tilde: greatest version below
//     the band's exclusive maximum (the latest in-band version when the band is
//     non-empty, otherwise the greatest version below that band). Comparison range:
//     greatest version that satisfies the upper bound, ignoring a lower bound the
//     manifest does not meet. Empty version and bare "~" stay "latest".
//     Prerelease exclusion is unchanged.
//   - Leading and trailing whitespace in version is trimmed before interpretation.
//   - Duplicate manifest entries (same id and Version): return the first match and emit log.info.
//   - Error strings match V1 SearchManifestClosestPackage for equivalent failures.
//
// # Version constraint matching
//
// Exact version
//
//   - A plain version string with no leading range operator and no "~" prefix matches by exact
//     string equality after trimming the request.
//   - Exact match is not normalized: 1.2.3 does not match 1.2.3.0 or 1.2.3.4.
//   - When exact match fails and the request is a bare numeric MAJOR.MINOR (e.g. 3.0), retry as
//     ~MAJOR.MINOR and return the latest manifest version in that compatibility band.
//
// Latest
//
//   - Empty version ("") or "~" returns the latest version available for that id.
//
// Comparison-operator ranges
//
//   - Supported expressions: >X, >=X, <X, <=X.
//   - Two comparison expressions separated by exactly one space form an intersection.
//   - Range satisfaction and "pick latest" use the same version compare function as the version
//     sorting rules below, including the SemVer fast path when applicable.
//   - Conan prerelease default: for comparison-range matching, manifest prerelease versions are
//     excluded unless the constraint itself specifies a prerelease.
//
// Tilde (compatibility) ranges
//
//   - ~1.2.3  => >= 1.2.3.0 and < 1.3.0.0
//   - ~1.2    => >= 1.2.0 and < 1.3.0
//   - ~1      => >= 1.0.0 and < 2.0.0
//   - ~       => any version; return the greatest compatible version
//   - Extended Conan rule (4+ numeric core segments): minimum is the specified version; exclusive
//     maximum increments the minor (second) component and zero-pads the remaining positions.
//     Example: ~2.5.1.3 => >=2.5.1.3 <2.6.0.0
//   - Tilde with prerelease in the constraint follows Conan behavior: band expansion applies only
//     to the numeric core before the first '-'. Example:
//     ~2.5.2-beta.2 => >=2.5.2-beta.2 and <2.6.0
//   - For ~major.minor.patch… forms, return the latest manifest version inside the computed band.
//   - Conan prerelease default also applies to tilde band matching unless the tilde constraint
//     includes a prerelease.
//   - Tilde band membership for manifest candidates uses the same compare function as version
//     sorting below. SLT-style versions such as 1.2.rel1 are included or excluded by that ordering,
//     not by numeric parsing alone.
//
// SLT version format
//
//   - Allowed characters: ~, _, -, ., and alphanumeric characters only (plus > and < when used as
//     leading range operators).
//   - Components are dot-separated: MAJOR.MINOR.PATCH.MICRO.SUBMICRO…
//   - The major segment must be numeric.
//   - Subsequent segments may be numeric or non-empty strings built from allowed characters.
//   - A prerelease suffix starts at the first '-'; the remainder is one label and may contain '.'
//     and '-'.
//
// # Version sorting
//
// Comparison strategy (performance)
//
//   - Before comparing candidates, check whether every candidate version is strict SemVer.
//   - If yes, compare with standard SemVer (fast path).
//   - If any candidate is SLT-style, use the full SLT ordering rules for the whole candidate set.
//
// Ordering rules
//
//   - Increase in fidelity: 1.2.3.4 > 1.2.3 > 1.2.3-alpha
//   - String segments at the same fidelity: 1.2.rel1.3 > 1.2.rel1 > 1.2.rel1-alpha
//   - String vs numeric segment comparison: 1.2.rel1 > 1.2.33 > 1.2.9
//   - Prerelease vs release: 1.2.3.4 > 1.2.3.4-beta1 > 1.2.3 > 1.2.3-beta1
//   - Mixed fidelity and string segments:
//     1.rel > 1.2.rel2.3 > 1.2.rel1.3 > 1.2.3.alpha > 1.2.3.4
//
// Errors (match V1 for equivalent failures)
//
//   - No packages for id: `package: %q; version: %q not found in the manifest`
//   - Exact version not found: `package: %q; version %q not found in the manifest`
//   - Invalid version (for example "~" not at start): `package %q: invalid version %q`
//   - Tilde parse failure: `package %q: %w`
//   - No version in tilde band: `package %q: no version in compatibility range %q`
func SearchManifestPackage(manifest []Package, id string, version string, allowPrerelease bool, opts ...ManifestSearchOption) (Package, error) {
	closest := manifestSearchConfigFrom(opts).closest
	v := strings.TrimSpace(version)
	cands := sltSearchManifestCollectCandidates(manifest, id)
	if len(cands) == 0 {
		return Package{}, fmt.Errorf("package: %q; version: %q not found in the manifest", id, version)
	}

	if v == "" || v == "~" {
		return sltPickNewest(cands), nil
	}

	if strings.HasPrefix(v, ">") || strings.HasPrefix(v, "<") {
		return sltSearchManifestByComparisons(cands, id, v, allowPrerelease, closest)
	}

	if strings.Contains(v, "~") {
		if !strings.HasPrefix(v, "~") {
			return Package{}, fmt.Errorf("package %q: invalid version %q", id, v)
		}
		return sltSearchManifestByTilde(cands, id, v, allowPrerelease, closest)
	}

	for i := range cands {
		if cands[i].Version == v {
			return cands[i], nil
		}
	}
	if sltIsBareMajorMinorNumericVersion(v) {
		return sltSearchManifestByTilde(cands, id, "~"+v, allowPrerelease, closest)
	}
	if closest {
		allow := allowPrerelease || sltSearchManifestHasPrerelease(v)
		if best, ok := sltSearchManifestPickAtMost(cands, v, true, allow); ok {
			return best, nil
		}
	}
	return Package{}, fmt.Errorf("package: %q; version %q not found in the manifest", id, v)
}

// sltIsBareMajorMinorNumericVersion reports whether v is exactly two numeric dot-separated
// segments with no range operator, tilde, or prerelease/build suffix (e.g. 3.0, not 3.0.1 or ~3.0).
func sltIsBareMajorMinorNumericVersion(v string) bool {
	if v == "" || strings.Contains(v, " ") {
		return false
	}
	if strings.HasPrefix(v, "~") || strings.HasPrefix(v, ">") || strings.HasPrefix(v, "<") {
		return false
	}
	if strings.ContainsAny(v, "-+") {
		return false
	}
	core := v
	parts := strings.Split(core, ".")
	if len(parts) != 2 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	return true
}

type sltManifestCompareExpr struct {
	op      string
	version string
}

type sltManifestComparator struct {
	allStrict bool
}

func sltSearchManifestCollectCandidates(manifest []Package, id string) []Package {
	cands := make([]Package, 0)
	seen := make(map[string]bool)
	logged := make(map[string]bool)
	for i := range manifest {
		if manifest[i].Id != id {
			continue
		}
		if seen[manifest[i].Version] && !logged[manifest[i].Version] {
			logger.Log("SearchManifestPackage: duplicate manifest entries for package %s version %s", id, manifest[i].Version)
			logged[manifest[i].Version] = true
		}
		seen[manifest[i].Version] = true
		cands = append(cands, manifest[i])
	}
	return cands
}

func newSltManifestComparator(cands []Package) sltManifestComparator {
	allStrict := true
	for i := range cands {
		if !sltIsStrictSemver(cands[i].Version) {
			allStrict = false
			break
		}
	}
	return sltManifestComparator{allStrict: allStrict}
}

func (c sltManifestComparator) compare(a, b string) int {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if c.allStrict {
		av, aerr := semver.NewVersion(a)
		bv, berr := semver.NewVersion(b)
		if aerr == nil && berr == nil {
			return av.Compare(bv)
		}
	}
	return sltSearchManifestExtendedCompare(a, b)
}

func (c sltManifestComparator) order(a, b string) int {
	if cmp := c.compare(a, b); cmp != 0 {
		return cmp
	}
	return sltCompareSegmentCount(a, b)
}

func (c sltManifestComparator) pickLatest(pkgs []Package) (Package, bool) {
	if len(pkgs) == 0 {
		return Package{}, false
	}
	best := 0
	for i := 1; i < len(pkgs); i++ {
		if c.order(pkgs[i].Version, pkgs[best].Version) > 0 {
			best = i
		}
	}
	return pkgs[best], true
}

// CompareVersionStrings compares two version strings using SLT manifest ordering rules.
// Returns -1 if a < b, 0 if equal, 1 if a > b.
// Padded versions such as 1.2 and 1.2.0 compare equal for ranges. For this order,
// the shorter explicit form is older, so 1.2 sorts before 1.2.0.
func CompareVersionStrings(a, b string) int {
	return sltOrderVersions(a, b)
}

// PickLatestVersionString returns the greatest version string in versions using SLT
// manifest ordering, or ("", false) when versions is empty.
func PickLatestVersionString(versions []string) (string, bool) {
	if len(versions) == 0 {
		return "", false
	}
	best := strings.TrimSpace(versions[0])
	for i := 1; i < len(versions); i++ {
		candidate := strings.TrimSpace(versions[i])
		if CompareVersionStrings(candidate, best) > 0 {
			best = candidate
		}
	}
	return best, true
}

func sltSearchManifestExtendedCompare(a, b string) int {
	return sltExtendedCompare(a, b)
}

func sltSearchManifestByComparisons(cands []Package, id string, v string, allowPrerelease bool, closest bool) (Package, error) {
	exprs, allowFromConstraint, err := sltSearchManifestParseCompareExprs(v)
	if err != nil {
		return Package{}, fmt.Errorf("package %q: invalid version %q", id, v)
	}
	allow := allowPrerelease || allowFromConstraint
	cmp := newSltManifestComparator(cands)
	matches := make([]Package, 0)
	for i := range cands {
		if !allow && sltSearchManifestHasPrerelease(cands[i].Version) {
			continue
		}
		ok := true
		for _, expr := range exprs {
			if !sltSearchManifestCompareSatisfied(cmp, cands[i].Version, expr) {
				ok = false
				break
			}
		}
		if ok {
			matches = append(matches, cands[i])
		}
	}
	if best, ok := cmp.pickLatest(matches); ok {
		return best, nil
	}
	if closest {
		if best, ok := sltSearchManifestClosestComparison(cands, cmp, exprs, allow); ok {
			return best, nil
		}
	}
	return Package{}, fmt.Errorf("package: %q; version %q not found in the manifest", id, v)
}

func sltSearchManifestByTilde(cands []Package, id string, v string, allowPrerelease bool, closest bool) (Package, error) {
	rest := strings.TrimSpace(strings.TrimPrefix(v, "~"))
	if rest == "" {
		return sltPickNewest(cands), nil
	}

	minV, maxV, allowFromConstraint, err := sltSearchManifestTildeBounds(rest)
	if err != nil {
		return Package{}, fmt.Errorf("package %q: %w", id, err)
	}
	allow := allowPrerelease || allowFromConstraint

	cmp := newSltManifestComparator(cands)
	matches := make([]Package, 0)
	for i := range cands {
		if !allow && sltSearchManifestHasPrerelease(cands[i].Version) {
			continue
		}
		if cmp.compare(cands[i].Version, minV) >= 0 && cmp.compare(cands[i].Version, maxV) < 0 {
			matches = append(matches, cands[i])
		}
	}
	if best, ok := cmp.pickLatest(matches); ok {
		return best, nil
	}
	if closest {
		if best, ok := sltSearchManifestPickAtMost(cands, maxV, false, allow); ok {
			return best, nil
		}
	}
	return Package{}, fmt.Errorf("package %q: no version in compatibility range %q", id, v)
}

// sltSearchManifestPickAtMost returns the greatest candidate that does not exceed ceiling.
// inclusive reports whether a candidate equal to ceiling qualifies.
func sltSearchManifestPickAtMost(cands []Package, ceiling string, inclusive bool, allowPrerelease bool) (Package, bool) {
	cmp := newSltManifestComparator(cands)
	matches := make([]Package, 0)
	for i := range cands {
		if !allowPrerelease && sltSearchManifestHasPrerelease(cands[i].Version) {
			continue
		}
		c := cmp.compare(cands[i].Version, ceiling)
		if (inclusive && c <= 0) || (!inclusive && c < 0) {
			matches = append(matches, cands[i])
		}
	}
	return cmp.pickLatest(matches)
}

// sltSearchManifestClosestComparison drops lower bounds when the range is empty
// and an upper bound exists, returning the greatest version below that ceiling.
// A lower-bound-only constraint becomes a ceiling: nothing met the floor, so the
// greatest version that does not exceed it is the closest.
func sltSearchManifestClosestComparison(cands []Package, cmp sltManifestComparator, exprs []sltManifestCompareExpr, allowPrerelease bool) (Package, bool) {
	hasUpper := false
	for _, expr := range exprs {
		if expr.op == "<" || expr.op == "<=" {
			hasUpper = true
			break
		}
	}
	matches := make([]Package, 0)
	for i := range cands {
		if !allowPrerelease && sltSearchManifestHasPrerelease(cands[i].Version) {
			continue
		}
		ok := true
		for _, expr := range exprs {
			check := expr
			if hasUpper {
				if expr.op == ">" || expr.op == ">=" {
					continue
				}
			} else if expr.op == ">=" {
				check.op = "<"
			} else if expr.op == ">" {
				check.op = "<="
			}
			if !sltSearchManifestCompareSatisfied(cmp, cands[i].Version, check) {
				ok = false
				break
			}
		}
		if ok {
			matches = append(matches, cands[i])
		}
	}
	return cmp.pickLatest(matches)
}

func sltSearchManifestParseCompareExprs(v string) ([]sltManifestCompareExpr, bool, error) {
	parts := strings.Split(v, " ")
	if len(parts) == 0 || len(parts) > 2 {
		return nil, false, fmt.Errorf("invalid comparison expression")
	}
	exprs := make([]sltManifestCompareExpr, 0, len(parts))
	allowPrerelease := false
	for _, part := range parts {
		if part == "" {
			return nil, false, fmt.Errorf("empty comparison expression")
		}
		expr, err := sltSearchManifestParseCompareExpr(part)
		if err != nil {
			return nil, false, err
		}
		if sltSearchManifestHasPrerelease(expr.version) {
			allowPrerelease = true
		}
		exprs = append(exprs, expr)
	}
	return exprs, allowPrerelease, nil
}

func sltSearchManifestParseCompareExpr(part string) (sltManifestCompareExpr, error) {
	switch {
	case strings.HasPrefix(part, ">="):
		return sltManifestCompareExpr{op: ">=", version: part[2:]}, nil
	case strings.HasPrefix(part, "<="):
		return sltManifestCompareExpr{op: "<=", version: part[2:]}, nil
	case strings.HasPrefix(part, ">"):
		return sltManifestCompareExpr{op: ">", version: part[1:]}, nil
	case strings.HasPrefix(part, "<"):
		return sltManifestCompareExpr{op: "<", version: part[1:]}, nil
	default:
		return sltManifestCompareExpr{}, fmt.Errorf("missing comparison operator")
	}
}

func sltSearchManifestCompareSatisfied(cmp sltManifestComparator, candidateVersion string, expr sltManifestCompareExpr) bool {
	c := cmp.compare(candidateVersion, expr.version)
	switch expr.op {
	case ">":
		return c > 0
	case ">=":
		return c >= 0
	case "<":
		return c < 0
	case "<=":
		return c <= 0
	default:
		return false
	}
}

func sltSearchManifestTildeBounds(rest string) (string, string, bool, error) {
	core, pre, hasPre := strings.Cut(rest, "-")
	parts := strings.Split(core, ".")
	if len(parts) == 0 {
		return "", "", false, fmt.Errorf("version: %s - expected numeric segments after ~", rest)
	}

	ints := make([]int, len(parts))
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return "", "", false, fmt.Errorf("version: %s - empty segment in compatibility base", rest)
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return "", "", false, fmt.Errorf("tilde base %q: %w", rest, err)
		}
		ints[i] = n
	}

	minV := sltSearchManifestTildeMin(rest, core, pre, hasPre, ints)
	maxV := sltSearchManifestTildeMax(ints)
	return minV, maxV, hasPre, nil
}

func sltSearchManifestTildeMin(rest, core, pre string, hasPre bool, ints []int) string {
	switch len(ints) {
	case 1:
		if len(pre) > 0 {
			return fmt.Sprintf("%d.0.0-%s", ints[0], pre)
		}
		return fmt.Sprintf("%d.0.0", ints[0])
	case 2:
		if len(pre) > 0 {
			return fmt.Sprintf("%d.%d.0-%s", ints[0], ints[1], pre)
		}
		return fmt.Sprintf("%d.%d.0", ints[0], ints[1])
	default:
		if hasPre {
			return rest
		}
		return core
	}
}

func sltSearchManifestTildeMax(ints []int) string {
	switch len(ints) {
	case 1:
		return fmt.Sprintf("%d.0.0", ints[0]+1)
	case 2:
		return fmt.Sprintf("%d.%d.0", ints[0], ints[1]+1)
	default:
		width := 4
		if len(ints) > 4 {
			width = len(ints) + 1
		}
		parts := []string{strconv.Itoa(ints[0]), strconv.Itoa(ints[1] + 1)}
		for len(parts) < width {
			parts = append(parts, "0")
		}
		return strings.Join(parts, ".")
	}
}

func sltSearchManifestHasPrerelease(v string) bool {
	_, pre := sltSplitCorePre(strings.TrimSpace(v))
	return pre != ""
}
