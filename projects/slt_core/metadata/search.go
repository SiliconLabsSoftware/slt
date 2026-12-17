/*******************************************************************************
 * @file
 * @brief Matching of manifest versions and installer engines to package queries.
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
	"regexp"
	"strconv"
	"strings"

	"github.com/Masterminds/semver/v3"
)

var (
	regexSemVerWithoutQualifier = regexp.MustCompile(`^(\d+).(\d+).(\d+)`)
	formatStrMax                = "%d.0.0"
	formatStrMax2               = "%d.%d.0"
)

// SearchManifestPackages - returns all the packages by id, returned slice is unsorted
func SearchManifestPackages(manifest []Package, id string) ([]Package, error) {
	ret := []Package{}

	for _, pkg := range manifest {
		if pkg.IsInstallable() && pkg.Id == id {
			ret = append(ret, pkg)
		}
	}
	if len(ret) == 0 {
		return nil, fmt.Errorf("Package: %s not found in the manifest", id)
	}
	return ret, nil
}

// SearchManifestEngine - gives engine name by id/version.
// SearchClosest() selects the installer of the closest manifest version; see SearchManifestPackage.
func SearchManifestEngine(manifest []Package, id string, version string, allowPrerelease bool, opts ...ManifestSearchOption) (string, error) {
	pkg, err := SearchManifestPackage(manifest, id, version, allowPrerelease, opts...)
	if err != nil {
		return "", err
	}
	engine := pkg.InstallerType
	if engine == "" {
		return "", fmt.Errorf("Installer type is not found for package %s/%s", id, version)
	}
	return engine, nil
}

// SearchManifestClosestPackage - search for the package by id and version
// if version is empty - searches for the latest version
// if version starts with ~ - returns biggest version which are compatible
// otherwise return closest pkg which version is less or equal the requested version or error
// version - by default it is expected to be a semver but if not: MAJOR.MINOR.PATCH will be used for comparison
// seacrhClosest - if true: return the version which is <= latest (if version is not provided) or version (if provided) or error
// func SearchManifestClosestPackage_Old(manifest []Package, id string, version string, seacrhClosest bool) (Package, error) {
// 	var minVersion *semver.Version
// 	var maxVersion *semver.Version
// 	latestVersion, _ := semver.NewVersion("0.0.0")
// 	var latestPkg Package
// 	var useTilda bool
// 	var err error
// 	var searchLatest bool

// 	if version == "" || version == "~" {
// 		//search for the latest
// 		searchLatest = true
// 	} else {
// 		if strings.HasPrefix(version, "~") {
// 			minVersion, maxVersion, err = semVersFromTilda(version)
// 			if err != nil {
// 				return latestPkg, fmt.Errorf("Package %s; version: %s - version conversion error", id, version)
// 			}
// 			useTilda = true
// 		} else {
// 			_, err = PkgSemVer(version, "")
// 			if err != nil {
// 				return latestPkg, fmt.Errorf("Package %s; version: %s; error: %s - malformed version error", id, version, err.Error())
// 			}
// 		}
// 	}

// 	for _, pkg := range manifest {
// 		if pkg.Id == id {
// 			if pkg.Version == version {
// 				//exact version match - return it
// 				return pkg, nil
// 			} else if useTilda {
// 				//serch via compatibility format https://confluence.silabs.com/display/SS/SLT+Lock+and+Recipe+Files#SLTLockandRecipeFiles-versionCompatibilityVersionCompatibilityFormat
// 				if pkg.Version == "" && latestPkg.Id == "" {
// 					//pick the latest as most comptible for now
// 					latestPkg = pkg
// 				} else {
// 					pkgVersion, err := PkgSemVer(pkg.Version, pkg.InstallerType)
// 					if err != nil {
// 						return latestPkg, fmt.Errorf("Package: %s version %s, conversion error: %s", pkg.Id, pkg.Version, err.Error())
// 					}
// 					minCheck := pkgVersion.Compare(minVersion)
// 					maxCheck := pkgVersion.Compare(maxVersion)
// 					if minCheck >= 0 && maxCheck < 0 {
// 						//if there are few compatible version - pick the latest
// 						if latestVersion.Compare(pkgVersion) <= 0 {
// 							latestVersion = pkgVersion
// 							latestPkg = pkg
// 						}
// 					}
// 				}
// 			} else if searchLatest {
// 				//search for the latest
// 				pkgVersion, err := PkgSemVer(pkg.Version, pkg.InstallerType)
// 				if err != nil {
// 					return latestPkg, fmt.Errorf("Package: %s version: %s, conversion error: %s", pkg.Id, pkg.Version, err.Error())
// 				}
// 				if latestVersion.Compare(pkgVersion) <= 0 {
// 					latestVersion = pkgVersion
// 					latestPkg = pkg
// 				}
// 			} else if seacrhClosest {
// 				//check for the closest version
// 				if pkg.Version == "" && latestPkg.Id == "" {
// 					//latest could be closest unless better candidates
// 					latestPkg = pkg
// 				}
// 				pkgVersion, err := PkgSemVer(pkg.Version, pkg.InstallerType)
// 				if err != nil {
// 					return latestPkg, fmt.Errorf("Package: %s version %s, conversion error: %s", pkg.Id, pkg.Version, err.Error())
// 				}
// 				if latestVersion.Compare(pkgVersion) <= 0 {
// 					latestVersion = pkgVersion
// 					latestPkg = pkg
// 				}
// 			}
// 		} //if pkg.Id == id {
// 	}
// 	if latestPkg.Id == "" {
// 		return latestPkg, fmt.Errorf("Package: %s; version: %s not found in the manifest", id, version)
// 	}
// 	return latestPkg, nil
// }

// func getNextValue(curVal string) (string, error) {
// 	intVal, err := strconv.Atoi(curVal)
// 	if err != nil {
// 		return "", fmt.Errorf("%s - Atoi conversion error: %s", curVal, err.Error())
// 	}
// 	intVal++
// 	return strconv.Itoa(intVal), nil
// }

// semVersFromTilda takes a string version starting with ~ and returns inclusive min and exclusive max
// semver bounds (pkgVersion >= min && pkgVersion < max), aligned with the numeric tilde bands used
// by SearchManifestClosestPackage (sltTildeNumericBounds).
//
// Rules (core before the first '-', dot-separated numeric segments only):
//
//	~1.2.3.4.5 — min: 1.2.3-4.5, exclusive max: 1.2.4
//	~1.2.3.4 — min: 1.2.3-4, exclusive max: 1.2.4
//	~1.2.3 — min: 1.2.3, exclusive max: 1.2.4  (i.e. >=1.2.3.0 and <1.2.4.0)
//	~1.2   — min: 1.2.0, exclusive max: 1.3.0
//	~1     — min: 1.0.0, exclusive max: 2.0.0
//
// With more than three numeric segments before the first '-', the minimum is MAJOR.MINOR.PATCH
// with the remaining segments (and any suffix after the first '-') folded into the prerelease
// (e.g. 1.2.3.4 -> 1.2.3-4); the exclusive max is still the next patch after the first three
// components (<1.2.4), same as ~1.2.3. For at most three such segments, the minimum comes from
// PkgSemVer(rest, "").
//
// The string might not be valid semver; min uses PkgSemVer or semver.NewVersion as above. The
// dot-separated numeric core before the first '-' determines segment parsing and the max bound.
func semVersFromTilda(version string) (*semver.Version, *semver.Version, error) {
	if !strings.HasPrefix(version, "~") {
		return nil, nil, fmt.Errorf("%s is not Tilda version", version)
	}

	rest := strings.TrimSpace(strings.TrimPrefix(version, "~"))
	if rest == "" {
		return nil, nil, fmt.Errorf("version: %s - expected version after ~", version)
	}

	core, dashTail, hasDash := strings.Cut(rest, "-")
	var parts []string
	for _, p := range strings.Split(core, ".") {
		p = strings.TrimSpace(p)
		if p == "" {
			return nil, nil, fmt.Errorf("version: %s - empty segment in compatibility base", version)
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return nil, nil, fmt.Errorf("version: %s - segment %q must be numeric for ~ compatibility", version, p)
			}
		}
		parts = append(parts, p)
	}
	if len(parts) == 0 {
		return nil, nil, fmt.Errorf("version: %s - expected numeric segments after ~", version)
	}

	ints := make([]int, len(parts))
	for i, p := range parts {
		n, aerr := strconv.Atoi(p)
		if aerr != nil {
			return nil, nil, fmt.Errorf("version: %s - segment %q: %w", version, p, aerr)
		}
		ints[i] = n
	}

	var maxStr string
	switch len(ints) {
	case 1:
		maxStr = fmt.Sprintf(formatStrMax, ints[0]+1)
	case 2:
		maxStr = fmt.Sprintf(formatStrMax2, ints[0], ints[1]+1)
	default:
		maxStr = fmt.Sprintf("%d.%d.%d", ints[0], ints[1], ints[2]+1)
	}
	maxVersion, err := semver.NewVersion(maxStr)
	if err != nil {
		return nil, nil, fmt.Errorf("version: %s - max bound %q: %w", version, maxStr, err)
	}

	var minVersion *semver.Version
	if len(parts) > 3 {
		pre := strings.Join(parts[3:], ".")
		if hasDash {
			if t := strings.TrimSpace(dashTail); t != "" {
				pre = pre + "." + t
			}
		}
		minStr := fmt.Sprintf("%s.%s.%s-%s", parts[0], parts[1], parts[2], pre)
		minVersion, err = semver.NewVersion(minStr)
		if err != nil {
			return nil, nil, fmt.Errorf("version: %s - min bound %q: %w", version, minStr, err)
		}
	} else {
		minVersion, err = PkgSemVer(rest, "")
		if err != nil {
			return nil, nil, fmt.Errorf("version: %s - version conversion error: %w", version, err)
		}
	}

	return minVersion, maxVersion, nil
}

// PkgSemVer function
func PkgSemVer(v string, engine string) (*semver.Version, error) {
	if v == "" {
		return semver.NewVersion("0.0.0")
	}
	if strings.HasPrefix(v, "~") {
		minVer, _, err := semVersFromTilda(v)
		return minVer, err
	}
	if engine == "p2" {
		return semVerWithoutQualifier(v)
	}
	ret, err := semver.NewVersion(v)
	if err == nil {
		return ret, nil
	}
	silabsVersion := ProcessSilabsVersion(v)
	return semver.NewVersion(silabsVersion)
}

func semVerWithoutQualifier(v string) (*semver.Version, error) {
	if strings.HasPrefix(v, "~") {
		minVer, _, err := semVersFromTilda(v)
		return minVer, err
	}
	if regexSemVerWithoutQualifier == nil {
		return nil, fmt.Errorf("reSemVerWithoutQualifier error")
	}
	matches := regexSemVerWithoutQualifier.FindStringSubmatch(v)
	if len(matches) != 4 {
		return nil, fmt.Errorf("Version %s, has wrong format", v)
	}
	return semver.NewVersion(fmt.Sprintf("%s.%s.%s", matches[1], matches[2], matches[3]))
}

// SearchManifestPackagesByRefs func
// func SearchManifestPackagesByRefs(refs []string, manifest []Package) ([]Package, error) {
// 	ret := make([]Package, 0)
// 	for _, ref := range refs {
// 		vals := strings.Split(ref, "/")
// 		if len(vals) < 2 {
// 			return nil, fmt.Errorf("wrong ref: %s", ref)
// 		}

// 		idx := slices.IndexFunc(manifest, func(p Package) bool {
// 			return p.Id == vals[0] && p.Version == vals[1]
// 		})

// 		if idx == -1 {
// 			return nil, fmt.Errorf("cannot find package %s, version %s in manifest", vals[0], vals[1])
// 		}
// 		ret = append(ret, manifest[idx])
// 	}
// 	return ret, nil
// }

// SilabsSemVarRegex - regex used to parse Silabs software versions. uses capturing
// groups to identify and extract version parts that conform to
// format {<Major>.<Minor>.<Patch>-<Qualifier>}
var SilabsSemVarRegex = regexp.MustCompile(`^(?P<major>\d+)(\.(?P<minor>\d+))?(\.(?P<patch>\d+))?([\.\-](?P<qualifier>[[:graph:]]*))?$`)

/*
	ProcessSilabsVersion func

Process software version into Semantic Version (aka SemVer) format,
{<Major>.<Minor>.<Patch>-<Qualifier>}, converting versions that do
NOT conform to SemVer format into SemVer format.

NB: most software versions for software created by Silabs or used
by Silabs conforms to SemVer, but a few do not such as GCC ARM
versions (12.2.rel1). This function has the ability
to parse them and transform the to SemVer format. See unit
tests for version formats supported.

NB: when software version is missing values for <Minor> or <Patch>,
they will be substituted with zero value. Likewise, when no value is
present for <Qualifier>, it will be excluded from return value.

NB: assumes value for <Major> is always present

NB: examples of versions it handles: 12.2.rel1 / 10.3-2021.10 /
4.5.0-ifc1 / 3.2.0-test.rev3 /2024.02.29-nightly / 2024.6.0-0.dev /
5.8.0.0 / 1.17.3 / 17

@param version string with Silabs software version
@return string with version in SemVer format
*/
func ProcessSilabsVersion(version string) string {
	// use regex to parse version into {<Major>.<Minor>.<Patch>-<Qualifier>}
	subexpValues := SilabsSemVarRegex.FindStringSubmatch(version)

	// get regex capturing group names, {<Major>.<Minor>.<Patch>-<Qualifier>}
	subexpNames := SilabsSemVarRegex.SubexpNames()

	// string builder to create SemVer version
	var semVerBldr strings.Builder
	if len(subexpValues) > 0 {
		for _, capGroupName := range subexpNames {
			// find index of capturing group in matched value
			index := SilabsSemVarRegex.SubexpIndex(capGroupName)

			if index > -1 && len(strings.TrimSpace(subexpValues[index])) > 0 {
				// value is present. add it to string builder
				if semVerBldr.Len() > 0 {
					// add version delimiter
					if !strings.EqualFold(capGroupName, "qualifier") {
						semVerBldr.WriteString(".")
					} else {
						semVerBldr.WriteString("-")
					}
				}
				semVerBldr.WriteString(strings.TrimSpace(subexpValues[index]))
			} else {
				// no value present. substitute with default value for minor & patch,
				// and ignore qualifier if not present
				if strings.EqualFold(capGroupName, "minor") || strings.EqualFold(capGroupName, "patch") {
					// add version delimiter
					if semVerBldr.Len() > 0 {
						semVerBldr.WriteString(".")
					}
					semVerBldr.WriteString("0")
				}
			}
		}
	}
	return semVerBldr.String()
}

// SearchLocalPackage func
// search for the latest package version in local packages
// if version is specified - searches the exact version matching
// if version is empty - searches for the latest version
func SearchLocalPackage(localPkgs []LocalPackage, id string, version string) (*LocalPackage, error) {
	var latestPkg *LocalPackage
	latestVersion, _ := semver.NewVersion("0.0.0")

	for i := range localPkgs {
		pkg := &localPkgs[i]
		if pkg.Id == id {
			if version != "" {
				// Exact version match requested
				if pkg.Version == version {
					return pkg, nil
				}
			} else {
				// Search for latest version
				pkgVersion, err := PkgSemVer(pkg.Version, pkg.InstallerType)
				if err != nil {
					// Skip packages with invalid versions
					continue
				}
				if latestVersion.Compare(pkgVersion) <= 0 {
					latestVersion = pkgVersion
					latestPkg = pkg
				}
			}
		}
	}

	if version != "" {
		// Exact version was requested but not found
		return nil, fmt.Errorf("Package %s version %s not found in local packages", id, version)
	}

	if latestPkg == nil {
		return nil, fmt.Errorf("Package %s not found in local packages", id)
	}

	return latestPkg, nil
}

// SearchManifestClosestPackage searches manifest packages by id and version.
//
// Rules:
//
//   - First call SearchManifestPackage(manifest, id, version).
//   - If it succeeds: return that result.
//   - If it fails: search for at least one package with the given id.
//   - If none are found: return an error.
//   - IF ONLY ID IS FOUND - THAT FUNC WILL RETURN IT NO MATTER WHAT VERSION IS.
// func SearchManifestClosestPackage(manifest []Package, id string, version string) (Package, error) {
// 	pkg, err := SearchManifestPackage(manifest, id, version)
// 	if err == nil {
// 		return pkg, nil
// 	}

// 	for i := range manifest {
// 		if manifest[i].Id == id {
// 			return manifest[i], nil
// 		}
// 	}
// 	return Package{}, fmt.Errorf("package: %q; version: %q not found in the manifest", id, version)
// }

// sltSilabsVerRe parses Silabs-style version strings into a SemVer-shaped string (local to SearchManifestClosestPackage).
// var sltSilabsVerRe = regexp.MustCompile(`^(?P<major>\d+)(\.(?P<minor>\d+))?(\.(?P<patch>\d+))?([\.\-](?P<qualifier>[[:graph:]]*))?$`)

// func sltSilabsToSemVerString(version string) string {
// 	subexpValues := sltSilabsVerRe.FindStringSubmatch(version)
// 	subexpNames := sltSilabsVerRe.SubexpNames()
// 	var b strings.Builder
// 	if len(subexpValues) > 0 {
// 		for _, capGroupName := range subexpNames {
// 			index := sltSilabsVerRe.SubexpIndex(capGroupName)
// 			if index > -1 && len(strings.TrimSpace(subexpValues[index])) > 0 {
// 				if b.Len() > 0 {
// 					if !strings.EqualFold(capGroupName, "qualifier") {
// 						b.WriteString(".")
// 					} else {
// 						b.WriteString("-")
// 					}
// 				}
// 				b.WriteString(strings.TrimSpace(subexpValues[index]))
// 			} else {
// 				if strings.EqualFold(capGroupName, "minor") || strings.EqualFold(capGroupName, "patch") {
// 					if b.Len() > 0 {
// 						b.WriteString(".")
// 					}
// 					b.WriteString("0")
// 				}
// 			}
// 		}
// 	}
// 	return b.String()
// }

// func sltParseComparableSemVer(v string) (*semver.Version, error) {
// 	v = strings.TrimSpace(v)
// 	if v == "" {
// 		return semver.NewVersion("0.0.0")
// 	}
// 	if sv, err := semver.NewVersion(v); err == nil {
// 		return sv, nil
// 	}
// 	norm := sltSilabsToSemVerString(v)
// 	if norm == "" {
// 		return nil, fmt.Errorf("cannot normalize version %q", v)
// 	}
// 	sv, err := semver.NewVersion(norm)
// 	if err != nil {
// 		return nil, fmt.Errorf("cannot parse normalized version %q: %w", norm, err)
// 	}
// 	return sv, nil
// }

// sltPickClosestNotExceeding returns the candidate with the greatest comparable version that is still
// <= targetVersion. Candidates that cannot be normalized are skipped.
// func sltPickClosestNotExceeding(cands []Package, targetVersion string, id string) (Package, error) {
// 	targetV, err := sltParseComparableSemVer(targetVersion)
// 	if err != nil {
// 		return Package{}, fmt.Errorf("package %q: cannot compare to requested version %q: %w", id, targetVersion, err)
// 	}
// 	var best Package
// 	var bestV *semver.Version
// 	found := false
// 	for i := range cands {
// 		pv, perr := sltParseComparableSemVer(cands[i].Version)
// 		if perr != nil {
// 			continue
// 		}
// 		if pv.Compare(targetV) > 0 {
// 			continue
// 		}
// 		if !found || pv.Compare(bestV) > 0 {
// 			found = true
// 			bestV = pv
// 			best = cands[i]
// 		}
// 	}
// 	if !found {
// 		return Package{}, fmt.Errorf("package %q version %q not found in manifest", id, targetVersion)
// 	}
// 	return best, nil
// }

// func sltTildeNumericBounds(rest string) (min *semver.Version, maxEx *semver.Version, err error) {
// 	parts := strings.Split(rest, ".")
// 	ints := make([]int, len(parts))
// 	for i, p := range parts {
// 		p = strings.TrimSpace(p)
// 		n, e := strconv.Atoi(p)
// 		if e != nil {
// 			return nil, nil, fmt.Errorf("tilde base %q: %w", rest, e)
// 		}
// 		ints[i] = n
// 	}
// 	var minStr string
// 	switch len(ints) {
// 	case 1:
// 		minStr = fmt.Sprintf(formatStrMax, ints[0])
// 	case 2:
// 		minStr = fmt.Sprintf(formatStrMax2, ints[0], ints[1])
// 	default:
// 		ss := make([]string, len(ints))
// 		for i, x := range ints {
// 			ss[i] = strconv.Itoa(x)
// 		}
// 		minStr = strings.Join(ss, ".")
// 	}
// 	last := ints[len(ints)-1] + 1
// 	prefix := ints[:len(ints)-1]
// 	var maxStr string
// 	switch len(prefix) {
// 	case 0:
// 		maxStr = fmt.Sprintf(formatStrMax, last)
// 	case 1:
// 		maxStr = fmt.Sprintf(formatStrMax2, prefix[0], last)
// 	default:
// 		ss := make([]string, len(prefix))
// 		for i, x := range prefix {
// 			ss[i] = strconv.Itoa(x)
// 		}
// 		maxStr = strings.Join(ss, ".") + "." + strconv.Itoa(last)
// 	}
// 	min, err = sltParseComparableSemVer(minStr)
// 	if err != nil {
// 		return nil, nil, fmt.Errorf("tilde min %q: %w", minStr, err)
// 	}
// 	maxEx, err = sltParseComparableSemVer(maxStr)
// 	if err != nil {
// 		return nil, nil, fmt.Errorf("tilde max %q: %w", maxStr, err)
// 	}
// 	return min, maxEx, nil
// }

func sltIsStrictSemver(s string) bool {
	if s == "" {
		return true
	}
	_, err := semver.NewVersion(s)
	return err == nil
}

func sltSemVerOrZero(s string) *semver.Version {
	if s == "" {
		v, _ := semver.NewVersion("0.0.0")
		return v
	}
	v, _ := semver.NewVersion(s)
	return v
}

func sltPickNewest(pkgs []Package) Package {
	if len(pkgs) == 1 {
		return pkgs[0]
	}
	allStrict := true
	for i := range pkgs {
		if !sltIsStrictSemver(pkgs[i].Version) {
			allStrict = false
			break
		}
	}
	best := 0
	for i := 1; i < len(pkgs); i++ {
		var c int
		if allStrict {
			c = sltSemVerOrZero(pkgs[best].Version).Compare(sltSemVerOrZero(pkgs[i].Version))
		} else {
			c = sltExtendedCompare(pkgs[best].Version, pkgs[i].Version)
		}
		if c == 0 {
			c = sltCompareSegmentCount(pkgs[best].Version, pkgs[i].Version)
		}
		if c < 0 {
			best = i
		}
	}
	return pkgs[best]
}

func sltSplitCorePre(v string) (core, pre string) {
	i := strings.IndexByte(v, '-')
	if i < 0 {
		return v, ""
	}
	return v[:i], v[i+1:]
}

type sltSeg struct {
	num   *int
	raw   string
	numOK bool
}

func sltParseCoreSegments(core string) []sltSeg {
	if core == "" {
		return nil
	}
	parts := strings.Split(core, ".")
	out := make([]sltSeg, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		if n, err := strconv.Atoi(p); err == nil {
			out = append(out, sltSeg{num: &n, numOK: true})
		} else {
			out = append(out, sltSeg{raw: p, numOK: false})
		}
	}
	return out
}

// sltCompareSeg orders two dot-separated version segments.
// Both-numeric segments compare as integers. A numeric segment is older than a
// non-numeric segment. Otherwise the raw strings compare lexicographically.
func sltCompareSeg(aSeg, bSeg sltSeg) int {
	if aSeg.numOK && bSeg.numOK {
		if *aSeg.num < *bSeg.num {
			return -1
		}
		if *aSeg.num > *bSeg.num {
			return 1
		}
		return 0
	}
	if aSeg.numOK && !bSeg.numOK {
		return -1
	}
	if !aSeg.numOK && bSeg.numOK {
		return 1
	}
	return strings.Compare(aSeg.raw, bSeg.raw)
}

func sltSegAt(segs []sltSeg, idx int) sltSeg {
	if idx < len(segs) {
		return segs[idx]
	}
	zero := 0
	return sltSeg{num: &zero, numOK: true}
}

// sltCompareSegments compares dot-separated segments with implicit zero padding.
// A missing segment equals numeric 0, so "1.2" equals "1.2.0" and "rc" equals "rc.0".
// A numeric segment is older than a non-numeric segment.
func sltCompareSegments(a, b string) int {
	sa := sltParseCoreSegments(a)
	sb := sltParseCoreSegments(b)
	n := len(sa)
	if len(sb) > n {
		n = len(sb)
	}
	for i := 0; i < n; i++ {
		if c := sltCompareSeg(sltSegAt(sa, i), sltSegAt(sb, i)); c != 0 {
			return c
		}
	}
	return 0
}

// sltCompareSegmentCount breaks a padded tie. Fewer explicit segments sorts older,
// so "1.2" sorts before "1.2.0" and "rc" sorts before "rc.0".
func sltCompareSegmentCount(a, b string) int {
	ca, pa := sltSplitCorePre(strings.TrimSpace(a))
	cb, pb := sltSplitCorePre(strings.TrimSpace(b))
	if c := sltCmpLen(len(sltParseCoreSegments(ca)), len(sltParseCoreSegments(cb))); c != 0 {
		return c
	}
	return sltCmpLen(len(sltParseCoreSegments(pa)), len(sltParseCoreSegments(pb)))
}

func sltCmpLen(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// sltExtendedCompare orders versions when the candidate set is not all strict SemVer.
// String segments rank newer than numeric segments at the same position (e.g. 1.2.rel1 > 1.2.33).
// Trailing implicit zeros compare equal; sltOrderVersions breaks that tie for display.
func sltExtendedCompare(a, b string) int {
	ca, pa := sltSplitCorePre(strings.TrimSpace(a))
	cb, pb := sltSplitCorePre(strings.TrimSpace(b))
	if c := sltCompareSegments(ca, cb); c != 0 {
		return c
	}
	if pa == "" && pb != "" {
		return 1
	}
	if pa != "" && pb == "" {
		return -1
	}
	return sltCompareSegments(pa, pb)
}

// sltOrderVersions is the list and latest-selection order. Padded comparison
// comes first. When that comparison is equal, the shorter explicit form is older.
func sltOrderVersions(a, b string) int {
	if c := sltExtendedCompare(a, b); c != 0 {
		return c
	}
	return sltCompareSegmentCount(a, b)
}

// SearchDependenciesPackage searches for the closest dependency by id and version
// same logic as SearchManifestClosestPackage but for []Dependency
func SearchDependenciesPackage(dependencies []Dependency, id string, version string) (Dependency, error) {
	manifest := make([]Package, 0, len(dependencies))
	for i := range dependencies {
		manifest = append(manifest, Package{
			Id:            dependencies[i].Id,
			Version:       dependencies[i].Version,
			InstallerType: dependencies[i].InstallerType,
		})
	}

	pkg, err := SearchManifestPackage(manifest, id, version, false)
	if err != nil {
		return Dependency{}, err
	}

	for i := range dependencies {
		if dependencies[i].Id == pkg.Id &&
			dependencies[i].Version == pkg.Version &&
			dependencies[i].InstallerType == pkg.InstallerType {
			return dependencies[i], nil
		}
	}

	return Dependency{}, fmt.Errorf("dependency: %q; version %q not found", id, pkg.Version)
}

// SearchRecipePackage searches for the closest recipe package by id and version
func SearchRecipePackage(recipies []RecipePackage, id string, version string) (RecipePackage, error) {
	manifest := make([]Package, 0, len(recipies))
	for i := range recipies {
		manifest = append(manifest, Package{
			Id:            recipies[i].Id,
			Version:       recipies[i].Version,
			InstallerType: recipies[i].InstallerType,
		})
	}

	pkg, err := SearchManifestPackage(manifest, id, version, false)
	if err != nil {
		return RecipePackage{}, err
	}

	for i := range recipies {
		if recipies[i].Id == pkg.Id &&
			recipies[i].Version == pkg.Version &&
			recipies[i].InstallerType == pkg.InstallerType {
			return recipies[i], nil
		}
	}

	return RecipePackage{}, fmt.Errorf("dependency: %q; version %q not found", id, pkg.Version)
}
