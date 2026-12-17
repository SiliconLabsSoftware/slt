/*******************************************************************************
 * @file
 * @brief Parsing of Conan package IDs, channels, and command arguments.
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

package cmd

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"slt/slt_libs/logger"
)

// Constant Variables
var PKG_DEFAULT_USER string = "silabs"
var PKG_DEFAULT_CHANNEL string = "stable"
var SLT_CONAN_HOME_DEFAULT_DIR_PATH string = filepath.Join(".silabs", "slt", "installs", "conan")
var SLT_CONAN_ENGINE_DEFAULT_INSTALL_PATH string = filepath.Join(".silabs", "slt", "engines", "conan")
var SLT_CONAN_ENGINE_LOG_FILENAME string = "sltconan.log"
var CONAN_CFG_ZIP_FILENAME string = "slt-conan-config.zip"
var CONAN_CFG_SOURCE_DIRNAME string = "slt-conan-config"

var NEWLINE = GetOsNewline()
var UNC_PATH_PREFIX = "\\\\?\\"

// Conan Home - env
var ENV_VAR_CONAN_HOME string = "CONAN_HOME"
var ENV_VAR_SLT_CONAN_HOME string = "SLT_CONAN_HOME"
var ENV_VAR_SLT_CONAN_INSTALLATION string = "SLT_CONAN_INSTALLATION"
var ENV_VAR_CONAN_ENGINE_CFG_RESOURCES string = "SLT_CONAN_ENGINE_HOME_CFG_RESOURCES"
var ENV_VAR_SLT_UNC string = "SLT_UNC"
var CONAN_HOME_INIT_STATUS_MSG string = "Initialized conan home dir"

// Error Messages
const ERROR_KEYWORD string = "ERROR:"
const ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED string = `Unable to configure conan home directory. Reason: %v
* Failed to install or open conan configuration files at directory ~/.silabs/slt/installs/conan
* To resolve this issue, perform the following steps and then try running your command again: 
1) Ensure application 'conan_engine' has read/write permission for path ~/.silabs/slt/installs/conan
2) Execute command 'slt update --self' to install latest conan_engine, which includes a ZIP file with conan configuration files
3) Execute command 'conan_engine initialize' to install conan configuration files at ~/.silabs/slt/installs/conan`

const ERR_MSG_TMPLT_ID_REF_REQUIRED string = "error: %s. you must specify a value for one and only one of these required arguments: 'id' or 'ref'"
const ERR_MSG_MISSING_ID_REF string = "either id or ref must be specified"
const ERR_MSG_RECIPE_PATH_EMPTY string = "recipe path cannot be empty"
const ERR_MSG_CONAN_HOME_NO_PATH string = "failed to get path to conan home directory"
const ERR_MSG_CONAN_ENGINE_NO_EXE_PATH string = "failed to get path to conan engine executable"
const ERR_MSG_NO_CONFIG_RESOURCES_FOUND string = "no config resources found at '%s'"
const ERR_MSG_DOWNLOAD_FAILED string = "Error: download failed. Reason: "
const ERR_MSG_DOWNLOAD_CREATE_FAILED string = "Error: failed to create destination file for download. Reason: "
const ERR_MSG_DOWNLOAD_WRITE_FAILED string = "Error: failed to write data to destination file for download. Reason: "
const ERR_MSG_DOWNLOAD_ZERO_WRITE_FAILED string = "Error: Zero bytes of data written to "
const ERR_MSG_DOWNLOAD_DEST_NOT_DIR string = "Error: destination for download is not a directory. Reason: "
const ERR_MSG_DOWNLOAD_FAIL_RESPONSE string = "Error: Download URL '%s' returned HTTP response: %s"
const ERR_MSG_COMMON_OS_ARCH_MISSING_TMPLT string = "Argument '%s' missing value. Both arguments --os and --arch must have values."
const ERR_MSG_CREATE_TEMP_RECIPE_FAIL string = "failed to create temp recipe file. Reason: %v"
const ERR_MSG_RLOG_RENAME_FILE_FAIL string = "failed to rename file during log rotation. cause: %v"
const ERR_MSG_RLOG_REMOVE_FILE_FAIL string = "failed to remove old rotated log file '%v'. reason: %v"
const ERR_MSG_MISSING_RECIPE_PATH string = "recipe path cannot be empty"
const VALIDATE_PKG_VERSIONS_ERROR_MSG_PREFIX string = "Invalid version for these packages:"

// OS & Arch constants
var OS_NAME_MAC string = "darwin"
var OS_NAME_WIN string = "windows"
var OS_NAME_LINUX string = "linux"
var OS_ARCH_AMD64 string = "amd64"
var OS_ARCH_ARM64 string = "arm64"

// Progress
const PROGRESS_PREFIX string = "Progress::"
const PROGRESS_STATUS string = "Status::"
const PROGRESS_SUCCESS string = "Success::"
const PROGRESS_FAIL string = "Fail::"
const PROGRESS_DONE string = "DONE"
const PROGRESS_INIT_CONAN_HOME_DIR string = "Initialize Conan Home directory"
const PROGRESS_SECURITY_CHECK string = "Security Check"
const PROGRESS_VALIDATE_PACKAGE_VERSIONS string = "Validate Package Versions"
const PROGRESS_FIND_LATEST_VERSIONS_STATUS string = "Find Latest Package Versions"

// Logger
var conanLogger *logger.AsyncLogger = nil

// Regex
var GENERAL_VERSION_REGEX *regexp.Regexp = regexp.MustCompile(`^(?P<Major>\d+)\.(?P<Minor>\d+)(\.)?(?P<Patch>[[:graph:]]+).*$`)

// Unit Tests - global vars to capture output/error or
// inject values to control execution
var CONAN_TESTS_RUNNING bool = false
var SLT_CONAN_TEST_RESOURCES_PATH string = ""

var TestCommon_CreateRecipe_ErrorOutput string = ""
var TestCommon_CreateRecipe_Contents string = ""
var TestCommon_CreateRecipe_Error1 string = ""
var TestCommon_CreateRecipe_Error2 string = ""
var TestCommon_CreateRecipe_Error3 string = ""
var TestCommon_CreateRecipe_Error4 string = ""
var TestCommon_Download_Err1 string = ""
var TestCommon_Download_Err2 string = ""
var TestCommon_Download_Err3 string = ""
var TestCommon_Download_Err4 int = -1
var TestCommon_Download_Err5 string = ""
var TestCommon_HandleCmdErr string = ""
var TestCommon_ReportExecuteCmdError_Err string = ""
var TestCommon_ReportExecuteCmdError_StdOutput string = ""

// ============== EXECUTE CONAN METHODS ===============
type IExecConanCmd interface {
	Run() (string, error)
	SetArgs(args *[]string)
	SetStdoutListener(stdoutListener ConanCmdOutputListener)
	SetStderrListener(stderrListener ConanCmdOutputListener)
}

/*
Receive and process output from conan commands
@param string output from command
@return true when done reciving output; false
to continue receiving output
*/
type ConanCmdOutputListener func(string) bool

// ============== CONAN PACKAGE METHODS ===============

/*
Provide string with package IDs separated by commas

@param conanPkgs pointer to array with conan Package values
@return string with package IDs separated by commas; empty string
if array is empty or nil
*/
func GetIdsString(conanPkgs []ConanPkgRef) string {
	var bldr strings.Builder
	for _, pkgId := range conanPkgs {
		if bldr.Len() > 0 {
			bldr.WriteString(";")
		}
		bldr.WriteString(pkgId.getPkgNameAndVersion())
	}
	return bldr.String()
}

/*
Parse comma separated package IDs into individual pkg objects

@param ids string with package IDs separated by commas
@param isSearchAllRemotes set true to search local cache and all
remotes for matching packages; false to search only local cache and
production remote (currently *stable* remote)
@return On success, return Conan package references that contain package ID data.
On failure, return an empty package reference slice.
*/
func ParseIds(ids string, isSearchAllRemotes bool) []ConanPkgRef {
	// parse comma separated package IDs into individual pkg objects
	pkgRefs := PreProcessListIds(ids, isSearchAllRemotes)

	return pkgRefs
}

/*
When Package ID is missing values, e.g. only has name value slc_cli/*, find latest
version of package with same name, and fill in missing values
in Package (version, user, channel)

NB: this will execute {conan_engine.exe list --id pkgName/* --latest-pkgs --remote *}
command to find latest version of package in all remotes, if one exists. Caller must
select latest version from all package versions returned

@param pkgIds array of package lookup values; inputs are not modified
@param searchRemotesRange 1) * means search all remotes, 2) *stable*
means search local cache and *stable* (production) remote and 3)
empty string means search only local cache
@param tempRemoteUrls temporary remote URLs to use during lookup
@param remoteFiles optional remote configuration files to merge during lookup
@return latest resolved package reference, or nil if none was found
*/
func UpdatePackageIdsWithLatestVersion(pkgIds []ConanPkgRef, searchRemotesRange string, tempRemoteUrls []string, remoteFiles ...[]string) []ConanPkgRef {

	if len(pkgIds) > 0 {
		// process each package individually
		for _, pkgId := range pkgIds {

			// update when missing either Version/User/Channel value
			if len(pkgId.Name) > 0 && (strings.EqualFold(pkgId.Version, "*") || strings.EqualFold(pkgId.Version, "[>=0]") ||
				strings.EqualFold(pkgId.User, "*") || strings.EqualFold(pkgId.Channel, "*")) {

				var dataFound []ConanData

				// use list command's search function to find latest version of package
				remotesJsonStr := ""
				remotesFileName := ""
				remotesBackupFilename := ""
				userRemotesMerged := false
				allRemoteFiles := slices.Concat(remoteFiles...)
				if err := SetRemotes(tempRemoteUrls, allRemoteFiles, &remotesFileName,
					&remotesBackupFilename, &remotesJsonStr, &userRemotesMerged); err != nil {
					ConanLog("failed to set remotes for latest package lookup. Reason: %v", err)
					return nil
				}

				// use list command to find all packages in local cache
				listCmdArgs := ListCmdArgs{
					RemoteNamesToSearch:   "*", // search all remotes
					IsIncludeLocalCache:   false,
					IsIncludeOsArch:       false,
					IsIncludeProps:        false,
					IsIncludeReleaseNotes: false,
					IsReturnLatestPkgs:    true,
					IsReturnAllPkgs:       false,
					IsShowProgress:        false,
					ExtraArgs:             []string{},
				}
				ListSearchForPackage(pkgId, &dataFound, listCmdArgs, remotesJsonStr)

				if err := UnsetRemotes(&remotesFileName, &remotesBackupFilename, &userRemotesMerged); err != nil {
					ConanLog("failed to unset remotes after latest package lookup. Reason: %v", err)
				}

				if len(dataFound) > 0 {
					latestIndex := len(dataFound) - 1
					// get data with latest version of package ID
					latestPkgId := PreProcessPkgIds(dataFound[latestIndex].PkgId)
					if len(latestPkgId) > 0 {
						return latestPkgId
					}
				}
			}
		}
	}
	return nil
}

/*
Pre-process pacakge IDs since multiple package IDs may
be provided as comma separated list.

Input: list of package IDs separated by commas; if value is
empty, defaults to * which means to search for all packages.
*/
func PreProcessPkgIds(ids string) []ConanPkgRef {

	var pkgs []ConanPkgRef

	listIdsArr := strings.Split(ids, ";")

	versionRegex := regexp.MustCompile(`^\d+\.\d+(\.)?[[:graph:]]+.*$`)
	for _, anId := range listIdsArr {

		pkgRef := ConanPkgRef{Name: "*", Version: "*", User: "", Channel: "", IsPrerelease: false, IsForce: false, IsAll: false}

		pkgParts := strings.Split(anId, "@")

		nameVersion := ""
		userChannel := ""
		if len(pkgParts) == 2 {
			nameVersion = pkgParts[0]
			userChannel = pkgParts[1]
		} else if len(pkgParts) == 1 {
			nameVersion = pkgParts[0]
		} else {
			nameVersion = anId
		}

		idValues := strings.Split(nameVersion, "/")
		for idx, idValue := range idValues {

			if idx == 0 {
				pkgRef.Name = idValue
			}
			// if strings.EqualFold(strings.ToLower(idValue), "prerelease") {
			// 	pkgValues.IsPrerelease = true
			// }
			// if strings.EqualFold(strings.ToLower(idValue), "force") {
			// 	pkgValues.IsForce = true
			// }

			if versionRegex.MatchString(idValue) {
				//ConanLog("=== Regex Match for %s\n", idValue)
				pkgRef.Version = idValue
			}
		}
		if len(userChannel) > 0 {
			idValues = strings.Split(userChannel, "/")
			pkgRef.User = idValues[0]
			if len(idValues) == 2 {
				pkgRef.Channel = idValues[1]
			}
		}
		// append when last value is processed
		if len(pkgRef.Name) > 0 {
			pkgs = append(pkgs, pkgRef)
		}
	}

	return pkgs
}

/*
Select value for mutually exclusive arguments ID or Ref value.

@param id value for {--id} argument
@param ref value for {--ref} argument
@return value for id (1st choice) or ref (2nd choice); error has
message when invalid values for {--id} and/or {--ref} args; nil if valid
values
*/
func SelectArgIdRefValue(id string, ref string) (string, error) {
	// only one field can have a value. report error when none or both are setW
	if len(id) == 0 && len(ref) == 0 {
		return "", fmt.Errorf(ERR_MSG_TMPLT_ID_REF_REQUIRED, "missing value for required argument")
	}
	if len(id) > 0 && len(ref) > 0 {
		return "", fmt.Errorf(ERR_MSG_TMPLT_ID_REF_REQUIRED, "mutually exclusive arguments have values")
	}

	if len(id) > 0 {
		return id, nil
	} else {
		return ref, nil
	}
}

// =========== CONAN REF RESOURCES ==========

// data - input - used to store data about packages
// to search for using conan; raw data provided by SLT core
// Conan Format: name/version@user/channel#recipeRev:pkgid#pkgRev
type ConanPkgRef struct {
	Name           string
	Version        string
	User           string
	Channel        string
	Flags          []string //prerelease|force|tool_requires|build_requires|python_requires
	IsPrerelease   bool     // legacy prerelease setting
	IsForce        bool     // legacy force setting
	IsAll          bool
	RecipeRevision string //recipeRev
	ConanPkgId     string //pkgid
	InstallPath    string //path to install in CONAN_HOME dir
}

/*
*
Apply a release stream as the channel for references that omit one.

@param conanRefs package references to update in place.
@param releaseStream channel value supplied by the caller.
*/
func ApplyReleaseStream(conanRefs []ConanPkgRef, releaseStream string) {
	// Leave references unchanged when no release stream was supplied.
	if len(releaseStream) == 0 {
		return
	}
	// Set the release stream only on references without an explicit channel.
	for index := range conanRefs {
		if len(conanRefs[index].Channel) == 0 {
			conanRefs[index].Channel = releaseStream
		}
	}
}

/*
*
Update package reference values from another Conan package reference.

@param newPkg package reference that supplies the replacement name, version,
user, channel, flags, legacy flags, recipe revision, Conan package ID, and
install path values.
*/
func (p *ConanPkgRef) UpdatePkgData(newPkg ConanPkgRef) {
	// Replace the package name.
	p.Name = newPkg.Name
	// Replace the package version.
	p.Version = newPkg.Version
	// Replace the package user.
	p.User = newPkg.User
	// Replace the package channel.
	p.Channel = newPkg.Channel
	// Replace package flags.
	p.Flags = newPkg.Flags
	// Replace legacy prerelease flag.
	p.IsPrerelease = newPkg.IsPrerelease
	// Replace legacy force flag.
	p.IsForce = newPkg.IsForce
	// Replace all-packages flag.
	p.IsAll = newPkg.IsAll
	// Replace recipe revision.
	p.RecipeRevision = newPkg.RecipeRevision
	// Replace Conan package ID.
	p.ConanPkgId = newPkg.ConanPkgId
	// Replace installation path.
	p.InstallPath = newPkg.InstallPath
}

// isEqual compares all fields of ConanPkgRef for equality.
func (p *ConanPkgRef) isEqual(other *ConanPkgRef) bool {
	if p == nil || other == nil {
		return false
	}
	if p.Name != other.Name ||
		p.Version != other.Version ||
		p.User != other.User ||
		p.Channel != other.Channel ||
		p.IsAll != other.IsAll ||
		p.RecipeRevision != other.RecipeRevision {
		return false
	}
	if len(p.Flags) != len(other.Flags) {
		return false
	}
	for i := range p.Flags {
		if p.Flags[i] != other.Flags[i] {
			return false
		}
	}
	return true
}

func (p *ConanPkgRef) load(aRef string) {
	// ref format: <name>/<version>@<user>/<channel>|<flag1>|<flag2>#<recipeRevision>:<conanPkgId>
	// ref example: gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c:522dcea5982a3f8a5b624c16477e47195da2f84f
	pkg := ""
	recipeRev := ""
	conanPkgId := ""
	recipeRevIndex := strings.Index(aRef, "#")
	cPkgIdIndex := strings.Index(aRef, ":")

	if recipeRevIndex == -1 && cPkgIdIndex == -1 {
		pkg = aRef
	} else if recipeRevIndex >= 0 && cPkgIdIndex == -1 {
		recipeRevFound := false
		pkg, recipeRev, recipeRevFound = strings.Cut(aRef, "#")
		if recipeRevFound {
			(*p).RecipeRevision = strings.TrimSpace(recipeRev)
		}
	} else if recipeRevIndex == -1 && cPkgIdIndex >= 0 {
		cPkgIdFound := false
		pkg, conanPkgId, cPkgIdFound = strings.Cut(aRef, ":")
		if cPkgIdFound {
			(*p).ConanPkgId = strings.TrimSpace(conanPkgId)
		}
	} else if recipeRevIndex >= 0 && cPkgIdIndex >= 0 {
		recipeRevFound := false
		cPkgIdFound := false
		pkg, recipeRev, recipeRevFound = strings.Cut(aRef, "#")
		if recipeRevFound {
			recipeRev, conanPkgId, cPkgIdFound = strings.Cut(recipeRev, ":")
			if cPkgIdFound {
				(*p).ConanPkgId = strings.TrimSpace(conanPkgId)
			}
			(*p).RecipeRevision = strings.TrimSpace(recipeRev)
		}
	}

	/*if recipeRevFound {
		recipeRev, conanPkgId, cPkgIdFound := strings.Cut(recipeRev, ":")
		(*p).RecipeRevision = strings.TrimSpace(recipeRev)
		if cPkgIdFound {
			(*p).ConanPkgId = conanPkgId
		}
	} else {
		pkg, conanPkgId, cPkgIdFound := strings.Cut(rev, ":")
		if cPkgIdFound {
			(*p).ConanPkgId = conanPkgId
		}
	}*/

	// split by Flags
	parts := strings.Split(pkg, "|")
	if len(parts) > 0 {
		// Package: get value
		pkgId := strings.TrimSpace(parts[0])
		// Package: parse and set values from <name>/<version>@<user>/<channel>
		(*p).parseId(pkgId)
		// Flags: set values from <flag1>|<flag2>
		if len(parts) >= 2 {
			for _, flag := range parts[1:] {
				flag = strings.ToLower(strings.TrimSpace(flag))
				(*p).Flags = append((*p).Flags, flag)
			}
			sort.Strings((*p).Flags)
		}
	}
}

/*
*
Provide a package identifier using only the values specified in the reference.

@return On success, return the package identifier with available name, version,
user, and channel values. On failure, return an empty string when no name is set.
*/
func (p ConanPkgRef) getPkgNameAndVersion() string {
	return p.getPkgIdStr(true, false, false)
}

/*
Get the Conan package ID for the package reference.

@return Conan package ID string in format: name/version@user/channel#<recipe_revision>
*/
func (p *ConanPkgRef) getPkgId() string {
	return p.getPkgIdStr(true, true, false)
}

func (p *ConanPkgRef) getPkgIdStr(isIncludeVersionConv bool,
	isIncludeRev bool, isIncludeConanPkgId bool) string {

	if !(*p).hasName() {
		return ""
	}

	var pkgIdBldr strings.Builder
	pkgIdBldr.WriteString((*p).Name)

	// Version
	pkgIdBldr.WriteString("/")
	if isIncludeVersionConv || !(*p).hasVersion() {
		pkgIdBldr.WriteString(VersionConversion(*p))
	} else {
		pkgIdBldr.WriteString((*p).Version)
	}

	// User
	if len((*p).User) > 0 {
		pkgIdBldr.WriteString("@")
		pkgIdBldr.WriteString((*p).User)
	} else {
		//use default user
		pkgIdBldr.WriteString("@")
		pkgIdBldr.WriteString(PKG_DEFAULT_USER)
	}

	// Channel
	if len((*p).Channel) > 0 {
		pkgIdBldr.WriteString("/")
		pkgIdBldr.WriteString((*p).Channel)
	}

	// include recipe revision
	if isIncludeRev && (*p).hasRecipeRevision() {
		pkgIdBldr.WriteString("#")
		pkgIdBldr.WriteString((*p).RecipeRevision)
	}

	if isIncludeConanPkgId && (*p).hasConanPkgId() {
		pkgIdBldr.WriteString(":")
		pkgIdBldr.WriteString((*p).ConanPkgId)
	}

	return pkgIdBldr.String()
}

/*
Convert package version to conan format

@param p conan package data
@return package version in conan format
*/
func VersionConversion(p ConanPkgRef) string {
	versionTemplate := "[%s%s]"
	prereleaseFlag := ""
	if p.hasFlag(FLAG_PRERELEASE) &&
		!strings.Contains(strings.ToLower(p.Version), CONAN_VERSION_SETTING_INCLUDE_PRERELEASE) {
		prereleaseFlag = ",include_prerelease"
	}

	versionValue := strings.TrimSpace(p.Version)

	// Use Latest Version
	if len(versionValue) == 0 || strings.EqualFold(versionValue, "*") || strings.EqualFold(versionValue, "~") {
		// Convert to symbol >0 for latest version
		return fmt.Sprintf(versionTemplate, ">0", prereleaseFlag)
	} else if len(p.Version) > 0 {

		if rmVersionValue, hadPrefix := strings.CutPrefix(versionValue, "["); hadPrefix {
			versionValue, _ = strings.CutSuffix(rmVersionValue, "]")
		}

		// Use approximate equal version (~) or approximate equal version with
		// variability over last digit (^)
		if strings.HasPrefix(versionValue, "~") {

			return fmt.Sprintf(versionTemplate, versionValue, prereleaseFlag)

		} else if len(prereleaseFlag) > 0 {
			// convert 3.1.0,include_prerelease to >=3.1.0 <3.2.0,include_prerelease
			if rangeVersion, ok := convertPlainVersionToPreReleaseRange(versionValue); ok {
				return fmt.Sprintf(versionTemplate, rangeVersion, prereleaseFlag)
			}
			return fmt.Sprintf(versionTemplate, versionValue, prereleaseFlag)
		} else if HasConanVersionRange(versionValue) {
			// enclose version range in brackets
			return fmt.Sprintf(versionTemplate, versionValue, prereleaseFlag)
		}
	}

	// return as-is
	return p.Version
}

// Purpose: ensure that this specific version of pkg is used
var FLAG_FORCE string = "force"

// Purpose: use any available prerelease branches
var FLAG_PRERELEASE string = "prerelease"

// Purpose: provide package via --tool-requires argument to conan
var FLAG_TOOL_REQUIRES string = "tool-requires"

// Purpose: identify package as needed for build-requires in conan lockfile
var FLAG_BUILD_REQUIRES string = "build_requires"

// Purpose: identify package as needed for python_requires in conan lockfile
var FLAG_PYTHON_REQUIRES string = "python_requires"

// Purpose: parse version using regex. Taken from semver.org
//var SemVarRegex2 *regexp.Regexp = regexp.MustCompile(`^(?P<major>0|[1-9]\d*)\.(?P<minor>0|[1-9]\d*)\.(?P<patch>0|[1-9]\d*)(?:-(?P<prerelease>(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+(?P<buildmetadata>[0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)

// Purpose: parse version using regex
//var SemVerRegex *regexp.Regexp = regexp.MustCompile(`^\d+\.\d+(\.)?[[:graph:]]+.*$`)

var regexPlainSemVer = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)
var regexMajorMinor = regexp.MustCompile(`^(\d+)\.(\d+)$`)
var regexMajorOnly = regexp.MustCompile(`^(\d+)$`)

/*
Convert a plain version (without a prerelease qualifier) into a version range
suitable for prerelease resolution. Supports three formats: major.minor.patch
(lower bound unchanged, upper bound patch+1), major.minor (upper bound minor+1),
and major (upper bound major+1). Versions with a prerelease qualifier
(e.g. 3.0.1-alpha) do not match and are left unchanged by the caller.

@param version - the version string to evaluate
@return the range string and true when the version matches a supported format;
empty string and false otherwise
*/
func convertPlainVersionToPreReleaseRange(version string) (string, bool) {
	if matches := regexPlainSemVer.FindStringSubmatch(version); matches != nil {
		major := matches[1]
		minor := matches[2]
		patch, err := strconv.Atoi(matches[3])
		if err != nil {
			return "", false
		}
		return fmt.Sprintf(">=%s.%s.%d <%s.%s.%d", major, minor, patch, major, minor, patch+1), true
	}
	if matches := regexMajorMinor.FindStringSubmatch(version); matches != nil {
		major := matches[1]
		minor, err := strconv.Atoi(matches[2])
		if err != nil {
			return "", false
		}
		return fmt.Sprintf(">=%s.%d <%s.%d", major, minor, major, minor+1), true
	}
	if matches := regexMajorOnly.FindStringSubmatch(version); matches != nil {
		major, err := strconv.Atoi(matches[1])
		if err != nil {
			return "", false
		}
		return fmt.Sprintf(">=%d <%d", major, major+1), true
	}
	return "", false
}

func (p *ConanPkgRef) hasFlag(aFlag string) bool {
	aFlag = strings.TrimSpace(strings.ToLower(aFlag))
	if len(aFlag) > 0 {
		return slices.Index((*p).Flags, aFlag) > -1
	}

	return false
}

func (p *ConanPkgRef) hasName() bool {
	return len((*p).Name) > 0
}

func (p *ConanPkgRef) hasVersion() bool {
	return len((*p).Version) > 0
}

func (p *ConanPkgRef) hasUser() bool {
	return len((*p).User) > 0
}

func (p *ConanPkgRef) hasChannel() bool {
	return len((*p).Channel) > 0
}

func (p *ConanPkgRef) hasRecipeRevision() bool {
	return len((*p).RecipeRevision) > 0
}

func (p *ConanPkgRef) hasConanPkgId() bool {
	return len((*p).ConanPkgId) > 0
}

func (p *ConanPkgRef) parseId(aPkgId string) {

	//set defaults
	(*p).Name = "*"
	(*p).Version = ""
	(*p).User = ""
	(*p).Channel = ""
	(*p).Flags = make([]string, 0)
	(*p).IsAll = false

	//for _, anId := range listIdsArr {
	//versionRegex  := regexp.MustCompile(`^(~)?\d+\.\d+(\.)?[[:graph:]]+.*$`)
	pkgParts := strings.Split(aPkgId, "@")

	nameVersion := "*"
	userChannel := ""
	if len(pkgParts) == 2 {
		nameVersion = pkgParts[0]
		userChannel = pkgParts[1]
	} else if len(pkgParts) == 1 {
		nameVersion = pkgParts[0]
	} else {
		nameVersion = aPkgId
	}

	idValues := strings.Split(nameVersion, "/")
	for idx, idValue := range idValues {

		if idx == 0 {
			(*p).Name = idValue
		}
		if idx == 1 {
			(*p).Version = idValue
			//if strings.HasPrefix(idValue,"~") || strings.HasPrefix(idValue,"~")
		}
		//if SemVerRegex.MatchString(idValue) {
		//	(*p).Version = idValue
		//}
	}
	if len(userChannel) > 0 {
		idValues = strings.Split(userChannel, "/")
		(*p).User = idValues[0]
		if len(idValues) == 2 {
			(*p).Channel = idValues[1]
		}
	}
}

// isCheckUpdatesNotNeeded checks whether the given string is Conan reference that needs checking for updates while installation,
// i.e. checkupdate is not needed for the following format: name/version@user#recipeRevision. Channel and package ID are optional.
// Examples of valid refs that do not need check updates:
//
//	micriumos/6.1.0@silabs#887018bb8c98a4ade98a3af318c59dab
//	micriumos/6.1.0@silabs#887018bb8c98a4ade98a3af318c59dab:<packageID>
//	gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c
func (p *ConanPkgRef) isCheckUpdatesNotNeeded() bool {
	return p.hasRecipeRevision()
}

/*
Parse list of Conan References in string separated by semicolon

Input: list of Conan References separated by semicon; if list is
empty, defaults to * which means to search for all packages.
*/
func ParseConanRefs(refsList string) []ConanPkgRef {
	var refs []ConanPkgRef
	if len(refsList) == 0 {
		return refs
	}
	// remove quotes if present
	if strings.HasPrefix(refsList, "\"") && strings.HasSuffix(refsList, "\"") {
		refsList = refsList[1 : len(refsList)-1]
	}
	refsArr := strings.Split(refsList, ";")
	for _, aRefStr := range refsArr {
		aRefStr = strings.TrimSpace(aRefStr)
		if len(aRefStr) == 0 {
			continue
		}
		refValues := ConanPkgRef{Name: "*", Version: "", User: "silabs", Channel: "", Flags: []string{}, IsAll: false, RecipeRevision: "", ConanPkgId: ""}
		refValues.load(aRefStr)
		refs = append(refs, refValues)
	}
	return refs
}

func ConcatConanRefs(refs []ConanPkgRef, isIncludeVersionConv bool, isIncludeRev bool, isIncludeConanPkgId bool, delimiter string) string {
	if len(refs) > 0 {
		if len(delimiter) == 0 {
			delimiter = ";" // set default when no value
		}
		refIds := []string{}
		for _, ref := range refs {
			refIds = append(refIds, ref.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId))
		}
		return strings.Join(refIds, delimiter)
	}

	return ""
}

/*
Indicate if at least one of Conan References has an empty string
set for its Revision field

// ============ BUILD RECIPE METHODS ============

/*
Provide recipe file template

@param recipeClassName name of recipe class in template file
@return string with recipe file (.py) template
*/
func GetPythonRecipeTemplate(recipeClassName string) string {
	return strings.ReplaceAll(`from conan import ConanFile

class {RECIPE_NAME}(ConanFile):
	settings = "os", "arch"
{{.}}
`, "{RECIPE_NAME}", recipeClassName)
}

// function pointers to real functions
var (
	createConanRecipeFileHomeDirFunc = GetConanHomeDir
	createConanRecipeFileMkDirFunc   = os.Mkdir
)

/*
Create recipe file (.py) with package IDs, which will be used to execute
conan command

@param pkgValuesArr pointer to array with package IDs to specify in recipe
@param recipeClassName name of function defined in recipe, i.e. InstallRecipe,
DependenciesRecipe, etc
@return on failure, returns empty string and status of failure during file creation;
on success, string with path to recipe file and nil for error
*/
func CreateConanRecipeFile(conanRefs []ConanPkgRef, recipeClassName string) (string, error) {

	// confirm pkg ref or ID provided
	if len(conanRefs) == 0 {
		return "", errors.New(ERR_MSG_MISSING_ID_REF)
	}

	// generate Requires and Tool-Requires statements
	var requiresBldr strings.Builder
	var toolRequiresBldr strings.Builder
	for _, aPkg := range conanRefs {
		if aPkg.hasFlag(FLAG_PYTHON_REQUIRES) {
			continue
		}
		pkgId := aPkg.getPkgId()
		if aPkg.hasFlag(FLAG_BUILD_REQUIRES) {
			pkgId = aPkg.getPkgIdStr(false, true, false)
		}
		// TOOL-REQUIRES
		if aPkg.hasFlag(FLAG_TOOL_REQUIRES) {
			toolRequiresBldr.WriteString("\t\tself.tool_requires(\"")
			_, werr := toolRequiresBldr.WriteString(pkgId)
			if errMsg := TestCommon_CreateRecipe_Error1; len(errMsg) > 0 {
				werr = errors.New(errMsg)
			}
			if werr != nil {
				return "", werr
			}
			// add tab since conan recipe is python script, where indention matters
			toolRequiresBldr.WriteString("\", visible=True)")
			toolRequiresBldr.WriteString(GetOsNewline())
		} else {

			// REQUIRES
			requiresBldr.WriteString("\t\tself.requires(\"")
			_, werr := requiresBldr.WriteString(pkgId)
			if errMsg := TestCommon_CreateRecipe_Error1; len(errMsg) > 0 {
				werr = errors.New(errMsg)
			}
			if werr != nil {
				return "", werr
			}
			// add tab since conan recipe is python script, where indention matters
			requiresBldr.WriteString("\"")
			if aPkg.hasFlag(FLAG_FORCE) {
				requiresBldr.WriteString(",force=True")
			}
			requiresBldr.WriteString(")")
			requiresBldr.WriteString(GetOsNewline())
		}
	}

	// generate recipe content
	var recipeContentBldr strings.Builder
	// create requirements() function
	if requiresBldr.Len() > 0 {
		recipeContentBldr.WriteString("\tdef requirements(self):\n")
		recipeContentBldr.WriteString(requiresBldr.String())
	}

	// create build_requirements() function
	if toolRequiresBldr.Len() > 0 {
		if recipeContentBldr.Len() > 0 {
			recipeContentBldr.WriteString("\n")
		}
		recipeContentBldr.WriteString("\tdef build_requirements(self):\n")
		recipeContentBldr.WriteString(toolRequiresBldr.String())
	}

	// create 'conanfile.py' template as string
	recipeTmplInit := template.New("SLT Conan Recipe")
	recipeTmpl, terr := recipeTmplInit.Parse(GetPythonRecipeTemplate(recipeClassName))
	if errMsg := TestCommon_CreateRecipe_Error2; len(errMsg) > 0 {
		terr = errors.New(errMsg)
	}
	if terr != nil {
		return "", terr
	}

	// create temp file using 'conanfile.py' recipe format in CONAN_HOME dir
	// previously, we had used os.TempDir() to create the file, but that has
	// started to fail with permission denied errors on MacOs.
	conanHomeDir := createConanRecipeFileHomeDirFunc()
	if len(conanHomeDir) == 0 {
		errMsg := fmt.Sprintf(ERR_MSG_CREATE_TEMP_RECIPE_FAIL, ERR_MSG_CONAN_HOME_NO_PATH)
		return "", errors.New(errMsg)
	}

	tempDir := filepath.Join(conanHomeDir, "temp")
	if !IsDirectoryExists(tempDir) {
		createTmpDirErr := createConanRecipeFileMkDirFunc(tempDir, 0766)
		if createTmpDirErr != nil {
			errMsg := fmt.Sprintf(ERR_MSG_CREATE_TEMP_RECIPE_FAIL, createTmpDirErr)
			return "", errors.New(errMsg)
		}
	}
	recipeFile, ferr := os.CreateTemp(tempDir, "sltConanRecipe*.py")

	// testing - inject error for unit tests
	if errMsg := TestCommon_CreateRecipe_Error3; len(errMsg) > 0 {
		ferr = errors.New(errMsg)
	}
	if ferr != nil {
		if recipeFile != nil {
			recipeFile.Close()
			fileErr := os.Remove(recipeFile.Name())
			if fileErr != nil {
				fmt.Fprintln(os.Stderr, fileErr)
			}
		}
		errMsg := fmt.Sprintf(ERR_MSG_CREATE_TEMP_RECIPE_FAIL, ferr)
		return "", errors.New(errMsg)
	}

	// write recipe contents to temp file
	recipeTmpl.Execute(recipeFile, recipeContentBldr.String())
	recipeFilePath := recipeFile.Name()
	cerr := recipeFile.Close()

	// testing - inject error for unit tests
	if errMsg := TestCommon_CreateRecipe_Error4; len(errMsg) > 0 {
		cerr = errors.New(errMsg)
	}
	if cerr != nil {
		fileErr := os.Remove(recipeFile.Name())
		if fileErr != nil {
			fmt.Fprintln(os.Stderr, fileErr)
		}
		return recipeFilePath, cerr
	}

	return recipeFilePath, nil
}

/*
Create recipe file (.py) with package IDs, which will be used to execute
conan command and then write recipe contents to conan log file for debugging

@param pkgValuesArr pointer to array with package IDs to specify in recipe
@param recipeClassName name of function defined in recipe, i.e. InstallRecipe,
DependenciesRecipe, etc
@return on failure, returns empty string and status of failure during file creation;
on success, string with path to recipe file and nil for error
*/

func CreateAndLogRecipe(conanRefs []ConanPkgRef, recipeClassName string) (string, error) {

	recipePath, rerr := CreateConanRecipeFile(conanRefs, recipeClassName)
	// Handle error creating recipe file
	if rerr != nil {
		if recipePath != "" {
			rmRecipePathErr := os.Remove(recipePath)
			if rmRecipePathErr != nil {
				fmt.Fprintln(os.Stderr, rmRecipePathErr)
			}
		}
		TestCommon_CreateRecipe_ErrorOutput = rerr.Error()
		return "", rerr
	}

	// Write recipe contents to conan log file for debugging
	recipeFileContents, recipeFileContentsErr := os.ReadFile(recipePath)
	if errors.Is(recipeFileContentsErr, nil) && len(recipeFileContents) > 0 {
		ConanLog("%s recipe contents:\n%s\n\n", recipeClassName, string(recipeFileContents))
		if len(TestCommon_CreateRecipe_Contents) > 0 {
			TestCommon_CreateRecipe_Contents = string(recipeFileContents)
		}
	}

	return recipePath, nil
}

var (
	CreateConanLockfileOsWriteFunc = os.WriteFile
)

/*
Create conan lockfile in same directory as recipe file

@param conanLockfileContent content of conan lockfile
@param recipePath path to recipe file
@return on failure, returns empty string and status of failure during file creation;
on success, string with path to conan lockfile and nil for error
*/
func CreateConanLockfile(conanLockfileContent string, recipePath string) (string, error) {
	// confirm content provided
	if len(conanLockfileContent) == 0 {
		return "", nil // no lockfile needed
	}
	// confirm recipe path provided
	if len(recipePath) == 0 {
		return "", errors.New(ERR_MSG_MISSING_RECIPE_PATH)
	}

	/* create conan lockfile content
	conanLockfileContent, conanLockfileErr := CreateConanLockfileContent(lockfileDeps, recipePath)
	if conanLockfileErr != nil {
		ConanLogError("Failed to create conan lockfile. Error: %v\n", conanLockfileErr)
		return "", conanLockfileErr
	}
	ConanLog("Conan lockfile content:\n%s\n\n", conanLockfileContent)*/

	// create conan lockfile in same directory as recipe file
	dirPath := filepath.Dir(recipePath)
	conanLockfilePath := filepath.Join(dirPath, "conan.lock")
	writeConanLockfileErr := CreateConanLockfileOsWriteFunc(conanLockfilePath, []byte(conanLockfileContent), 0644)
	if writeConanLockfileErr != nil {
		return "", writeConanLockfileErr
	}

	return conanLockfilePath, nil
}

// template for conan lockfile
const CONAN_LOCKFILE_TEMPLATE = `{
  "version": "0.5",
  "requires": [
{{.Requires}}
  ],
  "build_requires": [
{{.BuildRequires}}
  ],
  "python_requires": [
{{.PythonRequires}}
  ]
}`

type ConanLockfileContent struct {
	Requires       string
	BuildRequires  string
	PythonRequires string
}

/*
Create conan lockfile content

@param lockfileDeps pointer to array with package IDs to specify in lockfile
@return on failure, returns empty string and status of failure during file content creation;
on success, string with conan lockfile content and nil for error
*/
func CreateConanLockfileContent(lockfileDeps []ConanPkgRef, lockfileBuildRequires []ConanPkgRef, lockfilePythonRequires []ConanPkgRef, templateString string) (string, error) {

	// confirm pkg ref or ID provided
	if len(lockfileDeps) == 0 {
		return "", errors.New(ERR_MSG_MISSING_ID_REF)
	}

	// collect Requires package IDs
	var requiresBldr strings.Builder
	var buildRequiresBldr strings.Builder
	var pythonRequiresBldr strings.Builder
	isIncludeVersionConv := false
	isIncludeRev := true
	isIncludeConanPkgId := false
	//lastIndex := len(*lockfileDeps) - 1
	for _, aPkg := range lockfileDeps {
		if requiresBldr.Len() > 0 {
			requiresBldr.WriteString(",")
			requiresBldr.WriteString(GetOsNewline())
		}
		// indent 4 spaces
		requiresBldr.WriteString("    \"")
		requiresBldr.WriteString(aPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId))
		requiresBldr.WriteString("\"")
	}
	for _, aBuildPkg := range lockfileBuildRequires {
		if buildRequiresBldr.Len() > 0 {
			buildRequiresBldr.WriteString(",")
			buildRequiresBldr.WriteString(GetOsNewline())
		}
		// indent 4 spaces
		buildRequiresBldr.WriteString("    \"")
		buildRequiresBldr.WriteString(aBuildPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId))
		buildRequiresBldr.WriteString("\"")
	}

	for _, aPythonReqPkg := range lockfilePythonRequires {
		if pythonRequiresBldr.Len() > 0 {
			pythonRequiresBldr.WriteString(",")
			pythonRequiresBldr.WriteString(GetOsNewline())
		}
		// indent 4 spaces
		pythonRequiresBldr.WriteString("    \"")
		pythonRequiresBldr.WriteString(aPythonReqPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId))
		pythonRequiresBldr.WriteString("\"")
	}
	conanLockfileContent := &ConanLockfileContent{
		Requires:       requiresBldr.String(),
		BuildRequires:  buildRequiresBldr.String(),
		PythonRequires: pythonRequiresBldr.String(),
	}

	// create 'conan.lock' template as string
	lockfileTmplInit := template.New("SLT Conan Lockfile")
	lockfileTmpl, terr := lockfileTmplInit.Parse(templateString)
	if terr != nil {
		return "", terr
	}

	// execute template to get lockfile content
	var lockfileContent strings.Builder
	lockfileContentErr := lockfileTmpl.Execute(&lockfileContent, conanLockfileContent)
	if lockfileContentErr != nil {
		return "", lockfileContentErr
	}

	return lockfileContent.String(), nil
}

/*
Delete recipe file after executing file

@param recipePath path to recipe file
@return error is nil on success; non-nil error indicates
failure to delete file
*/
func DeleteConanFile(filePath string) error {
	if len(filePath) == 0 {
		return nil
	}

	rmConanFileErr := os.Remove(filePath)
	if rmConanFileErr != nil {
		fmt.Fprintf(os.Stderr, "Failed to delete conan file at %s\n", filePath)
		ConanLogError("Install Command failed to delete conan file. Error: %v\nPath: %s\n", rmConanFileErr, filePath)
		return rmConanFileErr
	}
	ConanLog("Delete conan file at %s\n", filePath)

	return nil
}

// ============= TEXT METHODS ===============

/*
Provide newline char for respective OS

@return string with OS newline char (win=\r\n | macos=\r | linux=\n)
*/
func GetOsNewline() string {
	if IsWindowsOS() {
		return "\r\n"
	} else if IsMacOS() {
		return "\r"
	} else {
		return "\n"
	}
}

/*
Extract Build requirements package references from Conan command output.

@param cmdStdoutStderr combined standard output and standard error from Conan command
@return On success, non-empty list of Build requirements packages found; on failure,
return nil due to no values found or invalid input.
*/
func extractBuildRequiresDepsFromOutput(cmdStdoutStderr string) []ConanPkgRef {
	// return no values when command output is empty
	if len(strings.TrimSpace(cmdStdoutStderr)) == 0 {
		return nil
	}

	// define the Conan output section and Build requirements markers
	const dependencyGraphMarker = "======== Computing dependency graph ========"
	const necessaryPackagesMarker = "======== Computing necessary packages ========"
	const buildRequirementsMarker = "Build requirements"

	// track the dependency graph and build requirements sections while scanning lines
	inDependencyGraph := false
	inBuildRequirements := false
	foundBuildRequirements := false
	foundNecessaryPackages := false
	var buildRequiresDeps []ConanPkgRef

	// inspect only lines contained by the dependency graph section
	for _, outputLine := range strings.Split(cmdStdoutStderr, "\n") {
		line := strings.TrimSpace(outputLine)

		// begin processing when the dependency graph marker is found
		if !inDependencyGraph {
			if strings.Contains(line, dependencyGraphMarker) {
				inDependencyGraph = true
			}
			continue
		}

		// finish processing when the dependency graph section terminates
		if strings.Contains(line, necessaryPackagesMarker) {
			foundNecessaryPackages = true
			break
		}

		// begin collecting package references at the Build requirements subsection
		if strings.Contains(line, buildRequirementsMarker) {
			inBuildRequirements = true
			foundBuildRequirements = true
			continue
		}

		// skip lines outside the Build requirements subsection
		if !inBuildRequirements {
			continue
		}

		// isolate the Conan package reference before its status text
		pkgRefValue, _, hasStatusDelimiter := strings.Cut(line, " - ")
		pkgRefValue = strings.TrimSpace(pkgRefValue)
		if !hasStatusDelimiter || !strings.Contains(pkgRefValue, "#") {
			// stop collecting when a line is not a Build requirements package row
			inBuildRequirements = false
			continue
		}

		// parse the package reference and retain its Conan fields
		var pkgRef ConanPkgRef
		pkgRef.load(pkgRefValue)
		if !pkgRef.hasName() || !pkgRef.hasVersion() || !pkgRef.hasRecipeRevision() {
			// stop collecting when a line does not contain a valid package reference
			inBuildRequirements = false
			continue
		}
		buildRequiresDeps = append(buildRequiresDeps, pkgRef)
	}

	// reject incomplete sections and subsections without package values
	if !foundNecessaryPackages || !foundBuildRequirements || len(buildRequiresDeps) == 0 {
		return nil
	}

	// return the Build requirements package references in command output order
	return buildRequiresDeps
}

// ============ ERROR HANDLING METHODS ============

/*
Search output for error messages.

NB: finds first instance of keyword "error" within
output to determine if an error occurred

@param output string with output from stl dependencies command
@return nil if no error message found in output; error
with error message extracted from output
*/
func GetErrorFromOutput(output string) error {
	errorKeywordIndex := strings.Index(output, ERROR_KEYWORD)
	if errorKeywordIndex > -1 {
		// extract error message in output starting from index
		return errors.New(output[errorKeywordIndex:])
	}
	return nil
}

/*
Process output and error to report error to user

@param cmdOutput string with output from command; it may
contain error message with more details than the error
@param cmdErr error reported by command
@param showEmptyResult when true, write empty json array as cmd
result on stdout; on false, do not write result
*/
func HandleCmdError(cmdOutput string, cmdErr error, showEmptyResult bool) string {
	if CONAN_TESTS_RUNNING {
		if cmdErr != nil && len(TestCommon_HandleCmdErr) > 0 {
			TestCommon_HandleCmdErr = cmdErr.Error()
		}
	}
	errMsg := ""
	if len(cmdOutput) > 0 {
		var errorFromOutput error
		// find user-friendly error message
		newErrorMsg := TranslateErrorMessage(cmdOutput)
		if len(newErrorMsg) > 0 {
			errorFromOutput = errors.New(newErrorMsg)
		} else {
			// search output for error message, which may provide
			// more details about failure than cmdErr
			errorFromOutput = GetErrorFromOutput(cmdOutput)
		}

		if errorFromOutput != nil {
			ReportExecuteCmdError(errorFromOutput, showEmptyResult)
			errMsg = errorFromOutput.Error()
		} else {
			ReportExecuteCmdError(cmdErr, showEmptyResult)
			errMsg = cmdErr.Error()
		}
	} else {
		ReportExecuteCmdError(cmdErr, showEmptyResult)
		errMsg = cmdErr.Error()
	}
	return errMsg
}

/*
Report error that occurred while processing this command
while processing this command

NB: Write error message to stderr stream and return output of empty
JSON array '[]' to stdout stream for caller to process.

@param cmdError error from command to report to user on stderr
@param showEmptyResult when true, write empty json array as cmd
result on stdout; on false, do not write result
*/
func ReportExecuteCmdError(cmdError error, showEmptyResult bool) {
	//report error message on stderr
	fmt.Fprintln(os.Stderr, cmdError.Error())
	ConanLogError("Command error: %v", cmdError)
	if len(TestCommon_ReportExecuteCmdError_Err) > 0 {
		TestCommon_ReportExecuteCmdError_Err = cmdError.Error()
	}

	// return empty JSON array on stdout
	if showEmptyResult {
		json := "[]"
		fmt.Println(json)
		if len(TestCommon_ReportExecuteCmdError_StdOutput) > 0 {
			TestCommon_ReportExecuteCmdError_StdOutput = json
		}
	}
}

// =========== DIR AND FILES METHODS ============

/*
Indicate path to directory or not
@param dirPath path to directory
@return true if path to directory; false
if not directory or getting filesystem info
*/
func IsDirectory(dirPath string) (bool, error) {
	fileInfo, fileErr := os.Stat(dirPath)
	if fileErr != nil {
		return false, fileErr
	}

	return fileInfo.IsDir(), nil
}

/*
Indicate if directory exists or not

@param path to directory
@return true if path to directory and exists; false
if does not exist or is not directory
*/
func IsDirectoryExists(dirPath string) bool {
	exists, existsErr := IsDirectory(dirPath)

	if existsErr != nil && errors.Is(existsErr, os.ErrNotExist) {
		return false
	}

	return exists
}

/*
Indicate if the file exists or not
@param filePath path to file
@return true if file exists; false if file does
not exist or error getting file info
*/
func IsFileExists(filePath string) bool {
	// get file info
	fileInfo, fileErr := os.Stat(filePath)
	// confirm error is ErrNotExist
	if fileErr != nil && errors.Is(fileErr, os.ErrNotExist) {
		return false
	}
	if fileErr != nil {
		// an error other than ErrNotExist occurred
		return false
	}
	// no error but confirm it is not a directory
	return !fileInfo.IsDir()
}

func IsWindowsOS() bool {
	return runtime.GOOS == OS_NAME_WIN
}

func IsMacOS() bool {
	return runtime.GOOS == OS_NAME_MAC
}

func IsLinuxOS() bool {
	return runtime.GOOS == OS_NAME_LINUX
}

/*
Indicate if UNC prefix should be included in Conan Home directory path on Windows
This is controled by environment variable defined at ENV_VAR_SLT_UNC

@return true indicate to use UNC paths; false otherwise
*/
func IsUseUNC() bool {
	envVarValue, envVarExists := os.LookupEnv(ENV_VAR_SLT_UNC)
	return envVarExists && envVarValue == "1"
}

// =========== DOWNLOAD / NETWORK METHODS ============

/*
Download file from server

@param url string with URL to file on server to download
@param destDir directory to store downloaded file
@param destFilename filename to store downloaded file;
if empty string, filename within URL will be used
@return pair of string & error; on success, string is
path to downloaded file and error is nil; on failure,
string is empty string and error has reason for failure
*/
func DownloadFileFromServer(url string, destDir string, destFilename string) (string, error) {
	// validate URL
	if len(url) == 0 {
		return "", errors.New("error: URL is empty string")
	}

	// resolve path
	destDir = filepath.Clean(destDir)

	// ensure destination directory is directory
	_, isValidDirErr := IsDirectory(destDir)
	if isValidDirErr != nil {
		errMsg := ERR_MSG_DOWNLOAD_DEST_NOT_DIR + isValidDirErr.Error()
		return "", errors.New(errMsg)
	}

	// download file from server
	httpResp, httpErr := http.Get(url)

	// testing - inject error for unit test
	if len(TestCommon_Download_Err5) > 0 {
		httpErr = errors.New(TestCommon_Download_Err5)
	}

	if httpErr != nil {
		errMsg := ERR_MSG_DOWNLOAD_FAILED + httpErr.Error()
		return "", errors.New(errMsg)
	}

	// schedule close of body stream
	defer httpResp.Body.Close()

	// ensure download completed with http success status
	if httpResp.StatusCode != 200 {
		errMsg := fmt.Sprintf(ERR_MSG_DOWNLOAD_FAIL_RESPONSE, url, httpResp.Status)
		return "", errors.New(errMsg)
	}

	// create path to downloaded file
	urlFilename := path.Base(url)
	if len(destFilename) > 0 {
		urlFilename = destFilename
	}
	destFilePath := filepath.Join(destDir, urlFilename)

	// create downloaded file
	destFile, destFileErr := os.Create(destFilePath)

	// testing - inject error for unit test
	if len(TestCommon_Download_Err1) > 0 {
		destFileErr = errors.New(TestCommon_Download_Err1)
		destFile.Close()
	}

	// confirm successful file creation
	if destFileErr != nil {
		errMsg := ERR_MSG_DOWNLOAD_CREATE_FAILED + destFileErr.Error()
		return "", errors.New(errMsg)
	}

	// schedule closure of destination file
	defer destFile.Close()

	// transfer file data from HTTP body to destination file
	bufDestWriter := bufio.NewWriter(destFile)
	bufDestWriteCount, bufDestWriteErr := io.Copy(bufDestWriter, httpResp.Body)

	//  testing - inject error for unit test
	if len(TestCommon_Download_Err2) > 0 {
		bufDestWriteErr = errors.New(TestCommon_Download_Err2)
		destFile.Close()
	}
	// ensure no failure during transfer of data from http body to destination file
	if bufDestWriteErr != nil {
		errMsg := ERR_MSG_DOWNLOAD_WRITE_FAILED + bufDestWriteErr.Error()
		return "", errors.New(errMsg)
	}

	//  testing - inject error for unit test
	if len(TestCommon_Download_Err3) > 0 {
		bufDestWriteCount = 0
	}

	// ensure downloaded file is not empty
	if bufDestWriteCount == 0 {
		errMsg := ERR_MSG_DOWNLOAD_ZERO_WRITE_FAILED + destFilePath
		return "", errors.New(errMsg)
	}

	// provide path to downloaded file
	return destFilePath, nil

}

// ============== REMOTES.JSON METHODS ================

// struct represeting Conan JSON remote entry
type ConanRemote struct {
	Name       string `json:"name"`
	Url        string `json:"url"`
	Verify_ssl bool   `json:"verify_ssl"`
	// Enabled uses bool pointer to indicate if property has been set or not set in json
	// when pointer is nil, json does not have property set, so caller can assume enabled == true by default
	// when pointer is set, json has property set to value to use
	Enabled  *bool `json:"enabled,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
}

// struct representing JSON array of Conan remote entries
type ConanRemotes struct {
	Remotes []ConanRemote `json:"remotes"`
}

/*
Targeting JSON within remotes.json, convert JSON string to JSON objects

@param remotesJsonBytes JSON string in byte array format
@return ConanRemotes struct which represents array of remote entries;
empty struct on error converting JSON
*/
func DecodeRemotesJson(remotesJsonBytes []byte) ConanRemotes {
	// create data structure to store JSON objects
	jsonObj := ConanRemotes{}
	// convert JSON string to JSON objects
	jsonErr := json.Unmarshal(remotesJsonBytes, &jsonObj)
	// check for errors during conversion
	if jsonErr != nil {
		fmt.Fprintf(os.Stderr, "Error unmarshalling JSON.\nError: %s\nJSON: %s\n", jsonErr.Error(), string(remotesJsonBytes))
		return ConanRemotes{}
	}
	// provide JSON objects
	return jsonObj
}

/*
Find first matching remote name and return its URL
@param remoteName name of remote to find
@param decodedRemotes remote objects from remotes.json file
@return on success, URL for remote; on failure, empty string
due to not matching remote found or invalid inputs
*/
func findRemoteUrlByName(remoteName string, decodedRemotes ConanRemotes) string {

	if len(remoteName) > 0 && decodedRemotes.Remotes != nil && len(decodedRemotes.Remotes) > 0 {
		remoteUrl := ""
		// search for matching remote name to find URL, e.g. conan-silabs-net > https://conan.silabs.net
		for _, aRemote := range decodedRemotes.Remotes {
			if aRemote.Name == remoteName {
				remoteUrl = aRemote.Url
				break
			}
		}
		if len(remoteUrl) > 0 {
			return remoteUrl
		}
	}

	return ""
}

/*
Extract JSON array from conan remotes.json file
@param remotesJsonContents remotes json string, e.g. {"remotes":[{<remote1>},...]}
@return string with JSON array containing remotes, i.e. [{<remote1>},...];
empty JSON array for empty input;empty string on error
*/
func ExtractRemotesJsonArrayStr(remotesJsonContents string) string {
	if len(remotesJsonContents) == 0 {
		return "[]"
	}

	arrayStartIndex := strings.Index(remotesJsonContents, "[")
	arrayEndIndex := strings.Index(remotesJsonContents, "]")
	if arrayStartIndex < 0 || arrayEndIndex < 0 {
		ConanLog("Malformed remotes json. Missing start/ending array character in JSON: '%s'", remotesJsonContents)
		return "[]"
	}

	return remotesJsonContents[arrayStartIndex : arrayEndIndex+1]

}

// =============== CONAN LOGGER ================

var MAX_LOG_FILE_SIZE int64 = 1048576 // 1 MB = 1024 * 1024
var MAX_LOG_FILES_COUNT int = 10

/*
Intialize conan logger
*/
func InitLogger() {
	if CONAN_TESTS_RUNNING {
		// don't log anything for tests
		return
	}
	conanLogger = logger.NewAsyncLogger(SLT_CONAN_ENGINE_LOG_FILENAME)
	conanLogger.Info(fmt.Sprintf("========== Conan Engine started version: %s; timestamp: %s; PID: %d; args: %v ==========", version, conanConfigFilesTimestamp, os.Getpid(), strings.Join(os.Args, ", ")))
}

/*
Get path to default log file, e.g. ~/logs/{SLT_CONAN_ENGINE_LOG_FILENAME}

@return path to log file
*/
func GetConanLogFilePath() string {
	if conanLogger != nil {
		return conanLogger.LogFilePath()
	}
	return ""
}

/*
Log output to default log file

@param msg - string with message, which may contain formatting verbs like printf
@param v - zero or more argument values for verbs
*/
func ConanLog(msg string, v ...any) {
	if conanLogger != nil {
		conanLogger.Info(conanFormatMsg(msg, v))
	}
}

/*
Log error to default log file

@param msg - string with message, which may contain formatting verbs like printf
@param v - zero or more argument values for verbs
*/
func ConanLogError(msg string, v ...any) {
	if conanLogger != nil {
		conanLogger.Error(conanFormatMsg(msg, v))
	}
}

// conanFormatMsg applies fmt.Sprintf formatting only when args are provided.
// Takes a plain slice (not variadic) to avoid go vet identifying
// ConanLog/ConanLogError as printf wrapper functions.
func conanFormatMsg(msg string, args []any) string {
	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

/*
Close and flush the conan logger. This should be called before program exit
to ensure all buffered log messages are written to disk.
This function is safe to call multiple times.
*/
func CloseLogger() {
	if conanLogger != nil {
		conanLogger.Close()
	}
}

// =============== PROFILES ================

/*
Return name of profile file to use based on OS & Arch provided

@param targetOS target Operating System (OS) for package(s)
@param targetArch target OS Architecture for package(s)
@return string with conan profile filename for target OS & Arch; empty
string for empty input or no matching OS & Arch pair
*/
func findProfileFile(targetOS, targetArch string) string {

	if len(targetOS) == 0 || len(targetArch) == 0 {
		return ""
	}

	targetOsLc := strings.ToLower(targetOS)
	targetArchLc := strings.ToLower(targetArch)

	filename := ""
	// WINDOWS
	if targetOsLc == OS_NAME_WIN && targetArchLc == OS_ARCH_AMD64 {
		filename = OS_NAME_WIN + "_" + OS_ARCH_AMD64
	} else if targetOsLc == OS_NAME_WIN && targetArchLc == OS_ARCH_ARM64 {
		filename = OS_NAME_WIN + "_" + OS_ARCH_ARM64
		// MAC
	} else if targetOsLc == OS_NAME_MAC && targetArchLc == OS_ARCH_AMD64 {
		filename = OS_NAME_MAC + "_" + OS_ARCH_AMD64
	} else if targetOsLc == OS_NAME_MAC && targetArchLc == OS_ARCH_ARM64 {
		filename = OS_NAME_MAC + "_" + OS_ARCH_ARM64
		// LINUX
	} else if targetOsLc == OS_NAME_LINUX && targetArchLc == OS_ARCH_AMD64 {
		filename = OS_NAME_LINUX + "_" + OS_ARCH_AMD64
	} else if targetOsLc == OS_NAME_LINUX && targetArchLc == OS_ARCH_ARM64 {
		filename = OS_NAME_LINUX + "_" + OS_ARCH_ARM64
	}

	return filename
}

// struct for creating ZIP archive
// filename - relative file path within ZIP, e.g. <ZIP_ROOT>/file1.txt, <ZIP>/dir/file2.txt
// fileContent - string representation of file's contents
type ZipContent struct {
	Filename    string
	FileContent string
}

/*
Create ZIP archive file

@param parentDir directory to store ZIP archive file
@param zipFilename name of ZIP archive file
@param zipContents pointer to array with Zip contents, which
includes filename and its content
@return on success, path to ZIP archive file and nil for error;
on failure, empty string for path and error with failure
*/
func CreateZip(parentDir string, zipFilename string, zipContents *[]ZipContent) (string, error) {

	// Create a buffer to write our archive to.
	//buf := new(bytes.Buffer)
	zipPath := filepath.Join(parentDir, zipFilename)

	// create zip archive file
	zipArchive, zipArchiveErr := os.Create(zipPath)
	if zipArchiveErr != nil {
		return "", fmt.Errorf("Failed to create Zip archive. Error: %v\n", zipArchiveErr)
	}
	defer zipArchive.Close()

	// Create writer for new zip archive file
	writer := zip.NewWriter(zipArchive)

	for _, zipContent := range *zipContents {
		fileInZip, createFileInZipErr := writer.Create(zipContent.Filename)
		if createFileInZipErr != nil {
			return "", fmt.Errorf("Failed to create file in Zip file. Error: %v\n", createFileInZipErr)
		}

		_, writeFileInZipErr := fileInZip.Write([]byte(zipContent.FileContent))
		if writeFileInZipErr != nil {
			return "", fmt.Errorf("Failed to write file content in Zip file. Error: %v\n", writeFileInZipErr)
		}
	}
	closeWriterErr := writer.Close()
	if closeWriterErr != nil {
		return "", fmt.Errorf("Failed to close Zip file writer. Error: %v\n", closeWriterErr)
	}

	return zipPath, nil
}

// =============== VALIDATE VERSION ================
const VALIDATE_VERSION_FORMAT_EXAMPLES string = "Examples of acceptable version formats: >=1.0 <2.0 / >=1.5 / <3.0 / ~2.5.2 / 2.8.0 / 2.8.0-beta.1"
const VALIDATE_VERSION_EMPTY_ERROR_MSG string = "version is empty"
const VALIDATE_VERSION_WHITESPACE_ERROR_MSG string = "version range must not contain whitespace other than a single space between bounds"
const VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG string = "unsupported version format"
const VALIDATE_VERSION_LOWER_NOT_LESS_THAN_UPPER_ERROR_MSG string = "compound version range lower bound must be less than upper bound"
const CONAN_VERSION_SETTING_INCLUDE_PRERELEASE string = "include_prerelease"
const VALIDATE_VERSION_UNKNOWN_SETTING_ERR_MSG string = "unsupported version setting"
const VALIDATE_VERSION_EMPTY_SETTING_ERR_MSG string = "version setting is empty"
const VALIDATE_VERSION_EMPTY_RANGE_WITH_SETTINGS_ERR_MSG string = "version range expression is empty"
const VALIDATE_VERSION_DUPLICATE_SETTING_ERR_MSG string = "duplicate version setting"

// conanPackageVersionRegexp matches Conan package versions: dot-separated tokens of
// lowercase letters and digits, optional prerelease after '-', optional build after '+'.
var conanPackageVersionRegexp = regexp.MustCompile(
	`^[a-z0-9]+(?:\.[a-z0-9]+)*(?:-[a-z0-9]+(?:\.[a-z0-9]+)*)?(?:\+[a-z0-9]+(?:\.[a-z0-9]+)*)?$`,
)

/*
Validate package versions

@param pkgRefs pointer to array of package references
@return nil when all package versions are valid; otherwise an error
with error message containing invalid package versions
*/
func ValidateConanPkgVersions(pkgRefs []ConanPkgRef) error {
	// validate input
	if len(pkgRefs) == 0 {
		return nil
	}

	// validate each package version and collect errors
	var errMsgsCollector strings.Builder
	for _, pkgRef := range pkgRefs {
		if err := ValidateConanVersion(VersionConversion(pkgRef)); err != nil {
			ValidateConanPkgVersionsAddErrorMsg(&errMsgsCollector, pkgRef, err)
		}
	}

	// report errors
	if errMsgsCollector.Len() > 0 {
		return ValidateConanPkgVersionsGetErrorMsg(&errMsgsCollector)
	}

	// all valid package versions
	return nil
}

/*
ValidateVersionRange validates a Conan-style version range string.

Supported shapes:
  - Compound lower and upper bound, e.g. ">=1.0 <2.0", ">1.0 <=2.0"
  - Open-ended lower bound, e.g. ">=1.5", ">1.5"
  - Open-ended upper bound, e.g. "<3.0", "<=3.0"
  - Tilde range, e.g. "~1", "~2.5.2"
  - Exact version, e.g. "2.8.0", "1.2.3-beta", "1.2.3-pre.1.2.1+build.45.a"
  - Optional Conan version settings after a comma, e.g. "[>=3.0.1 <3.0.2,include_prerelease]"

Leading and trailing whitespace is trimmed. Optional surrounding '[' and ']' are
removed before validation. Comparison operators must be attached to the version
with no intervening space. Version settings, when present, appear after the first
comma and currently support only include_prerelease.

@param versionRange the version range string to validate
@return nil when valid; otherwise an error naming the violated condition and listing
acceptable format examples
*/
func ValidateConanVersion(versionRange string) error {
	normalized := strings.TrimSpace(versionRange)
	if normalized == "" {
		return newVersionRangeValidationError(VALIDATE_VERSION_EMPTY_ERROR_MSG, versionRange)
	}

	// remove optional surrounding '[' and ']'
	normalized = stripVersionRangeBrackets(normalized)
	if normalized == "" {
		return newVersionRangeValidationError(VALIDATE_VERSION_EMPTY_ERROR_MSG, versionRange)
	}

	// check for whitespace other than a single space between bounds
	if strings.ContainsAny(normalized, "\t\n\r") {
		return newVersionRangeValidationError(VALIDATE_VERSION_WHITESPACE_ERROR_MSG, versionRange)
	}

	rangeText, settings, splitErr := splitConanVersionSettings(normalized)
	if splitErr != nil {
		return newVersionRangeValidationError(splitErr.Error(), versionRange)
	}
	if err := validateConanVersionSettings(settings); err != nil {
		return newVersionRangeValidationError(err.Error(), versionRange)
	}

	// collect validators
	validators := []func(string) (bool, error){
		validateCompoundVersionRange,
		validateOpenEndedLowerVersionRange,
		validateOpenEndedUpperVersionRange,
		validateTildeVersionRange,
		validateExactVersionRange,
	}

	// validate for acceptable version formats
	for _, validate := range validators {
		matched, err := validate(rangeText)
		if !matched {
			// validator did not match version format. try next one.
			continue
		}
		if err == nil {
			// validator matched version format with no error.
			return nil
		}

		// validator matched version format with error.
		return newVersionRangeValidationError(err.Error(), versionRange)
	}

	// return error when no matching valid version format found
	return newVersionRangeValidationError(
		VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG,
		versionRange,
	)
}

/*
stripVersionRangeBrackets removes optional surrounding '[' and ']' from a trimmed
version range string.

Examples: "[>=1.0 <2.0]" becomes ">=1.0 <2.0"; "[]" becomes ""
*/
func stripVersionRangeBrackets(normalized string) string {
	normalized = strings.TrimSpace(normalized)
	if strings.HasPrefix(normalized, "[") && strings.HasSuffix(normalized, "]") {
		return strings.TrimSpace(normalized[1 : len(normalized)-1])
	}
	return normalized
}

/*
splitConanVersionSettings separates a normalized version range string from optional
Conan version settings appended after the first comma.

Examples:

	">=1.5" -> (">=1.5", nil, nil)
	">0,include_prerelease" -> (">0", ["include_prerelease"], nil)
	">=3.0.1 <3.0.2,include_prerelease" -> (">=3.0.1 <3.0.2", ["include_prerelease"], nil)
*/
func splitConanVersionSettings(normalized string) (rangeText string, settings []string, err error) {
	commaIdx := strings.Index(normalized, ",")
	if commaIdx < 0 {
		return normalized, nil, nil
	}

	rangeText = strings.TrimSpace(normalized[:commaIdx])
	if rangeText == "" {
		return "", nil, fmt.Errorf(VALIDATE_VERSION_EMPTY_RANGE_WITH_SETTINGS_ERR_MSG)
	}

	settingsPart := normalized[commaIdx+1:]
	if len(strings.TrimSpace(settingsPart)) == 0 {
		return "", nil, fmt.Errorf(VALIDATE_VERSION_EMPTY_SETTING_ERR_MSG)
	}

	rawSettings := strings.Split(settingsPart, ",")
	for _, setting := range rawSettings {
		setting = strings.TrimSpace(setting)
		if setting == "" {
			return "", nil, fmt.Errorf(VALIDATE_VERSION_EMPTY_SETTING_ERR_MSG)
		}
		settings = append(settings, setting)
	}

	return rangeText, settings, nil
}

/*
validateConanVersionSettings validates optional Conan version settings appended
after a version range expression.

Currently supported settings:
  - include_prerelease
*/
func validateConanVersionSettings(settings []string) error {
	if len(settings) == 0 {
		return nil
	}

	seenSettings := make(map[string]bool, len(settings))
	for _, setting := range settings {
		if seenSettings[setting] {
			return fmt.Errorf(VALIDATE_VERSION_DUPLICATE_SETTING_ERR_MSG)
		}
		seenSettings[setting] = true
		if setting != CONAN_VERSION_SETTING_INCLUDE_PRERELEASE {
			return fmt.Errorf(VALIDATE_VERSION_UNKNOWN_SETTING_ERR_MSG)
		}
	}

	return nil
}

/*
validateConanPackageVersion validates a Conan package version token.

Valid Examples: "1.2.3.a.8", "1.2.3-beta", "1.2.3-pre.1.2.1+build.45.a"
*/
func validateConanPackageVersion(versionText string) error {
	if versionText == "" {
		return fmt.Errorf(VALIDATE_VERSION_EMPTY_ERROR_MSG)
	}
	if !conanPackageVersionRegexp.MatchString(versionText) {
		return fmt.Errorf(VALIDATE_VERSION_UNSUPPORTED_FORMAT_ERROR_MSG)
	}
	return nil
}

func startsWithLowerComparisonOperator(boundExpr string) bool {
	return strings.HasPrefix(boundExpr, ">=") || strings.HasPrefix(boundExpr, ">")
}

func startsWithUpperComparisonOperator(boundExpr string) bool {
	return strings.HasPrefix(boundExpr, "<=") || strings.HasPrefix(boundExpr, "<")
}

/*
Identify if a version range string looks like a compound version range.

Examples: ">=1.0 <2.0", ">1.0 <=2.0"
*/
func looksLikeCompoundVersionRange(rangeText string) bool {
	if !strings.Contains(rangeText, " ") {
		return false
	}
	parts := strings.Fields(rangeText)
	if len(parts) < 2 {
		return false
	}
	return startsWithLowerComparisonOperator(parts[0]) || startsWithUpperComparisonOperator(parts[len(parts)-1])
}

// =============== VALIDATE VERSION VALIDATORS ================

const VALIDATE_VERSION_STANDALONE_EQ_OP_ERR_MSG = "standalone '=' operator is not allowed"
const VALIDATE_VERSION_MISSING_CMP_OP_ERR_MSG = "missing comparison operator"
const VALIDATE_VERSION_LOWER_BOUND_OP_ERR_MSG = "lower bound operator must be > or >="
const VALIDATE_VERSION_UPPER_BOUND_OP_ERR_MSG = "upper bound operator must be < or <="
const VALIDATE_VERSION_INVALID_TILDE_OP_ERR_MSG = "missing version after tilde operator"
const VALIDATE_VERSION_INVALID_2_CMPND_BOUND_ERR_MSG = "compound range must contain exactly two bounds"

/*
validateCompoundVersionRange validates a lower and upper bound separated by one space.

Examples: ">=1.0 <2.0", ">1.0 <=2.0"
*/
func validateCompoundVersionRange(rangeText string) (bool, error) {
	if !looksLikeCompoundVersionRange(rangeText) {
		return false, nil
	}
	parts := strings.Fields(rangeText)
	if len(parts) != 2 {
		return true, fmt.Errorf(VALIDATE_VERSION_INVALID_2_CMPND_BOUND_ERR_MSG)
	}
	if err := validateComparisonBound(parts[0], true); err != nil {
		return true, err
	}
	if err := validateComparisonBound(parts[1], false); err != nil {
		return true, err
	}

	// Compound bounds must have lower version value less than upper version value,
	// e.g. ">=1.0 <2.0" is valid while ">2026.6.3 <=2025.12.3" is invalid.
	_, lowerVersion, err := parseComparisonBound(parts[0])
	if err != nil {
		return true, err
	}
	_, upperVersion, err := parseComparisonBound(parts[1])
	if err != nil {
		return true, err
	}
	if compareConanVersionStrings(lowerVersion, upperVersion) >= 0 {
		return true, fmt.Errorf(VALIDATE_VERSION_LOWER_NOT_LESS_THAN_UPPER_ERROR_MSG)
	}
	return true, nil
}

/*
Validates a single lower bound.

Examples: ">=1.5", ">1.5"
*/
func validateOpenEndedLowerVersionRange(rangeText string) (bool, error) {
	if strings.Contains(rangeText, " ") {
		return false, nil
	}
	if !startsWithLowerComparisonOperator(rangeText) {
		return false, nil
	}
	if err := validateComparisonBound(rangeText, true); err != nil {
		return true, err
	}
	return true, nil
}

/*
Validates a single upper bound.

Examples: "<3.0", "<=3.0"
*/
func validateOpenEndedUpperVersionRange(rangeText string) (bool, error) {
	if strings.Contains(rangeText, " ") {
		return false, nil
	}
	if !startsWithUpperComparisonOperator(rangeText) {
		return false, nil
	}
	if err := validateComparisonBound(rangeText, false); err != nil {
		return true, err
	}
	return true, nil
}

/*
Validates a tilde prefix followed by a Conan package version.

Examples: "~1", "~2.5.2"
*/
func validateTildeVersionRange(rangeText string) (bool, error) {
	if !strings.HasPrefix(rangeText, "~") {
		return false, nil
	}
	versionText := rangeText[1:]
	if versionText == "" {
		return true, fmt.Errorf(VALIDATE_VERSION_INVALID_TILDE_OP_ERR_MSG)
	}
	if err := validateConanPackageVersion(versionText); err != nil {
		return true, err
	}
	return true, nil
}

/*
Validates a single exact version with no comparison or tilde operators.

Examples: "2.8.0", "1.2.3-beta"
*/
func validateExactVersionRange(rangeText string) (bool, error) {
	if strings.ContainsAny(rangeText, "<>~= ") {
		return false, nil
	}
	if err := validateConanPackageVersion(rangeText); err != nil {
		return true, err
	}
	return true, nil
}

/*
Validates a single comparison bound.

Examples: ">=1.5", "<=2.0"
*/
func validateComparisonBound(boundExpr string, isLower bool) error {
	operator, versionText, err := parseComparisonBound(boundExpr)
	if err != nil {
		return err
	}
	if isLower {
		if operator != ">" && operator != ">=" {
			return fmt.Errorf(VALIDATE_VERSION_LOWER_BOUND_OP_ERR_MSG)
		}
	} else {
		if operator != "<" && operator != "<=" {
			return fmt.Errorf(VALIDATE_VERSION_UPPER_BOUND_OP_ERR_MSG)
		}
	}
	return validateConanPackageVersion(versionText)
}

/*
Parses a comparison bound expression into an operator and version text.

Examples: ">=1.5", "<=2.0"
*/
func parseComparisonBound(boundExpr string) (operator string, versionText string, err error) {
	switch {
	case strings.HasPrefix(boundExpr, ">="):
		return ">=", boundExpr[2:], nil
	case strings.HasPrefix(boundExpr, "<="):
		return "<=", boundExpr[2:], nil
	case strings.HasPrefix(boundExpr, ">"):
		return ">", boundExpr[1:], nil
	case strings.HasPrefix(boundExpr, "<"):
		return "<", boundExpr[1:], nil
	case strings.HasPrefix(boundExpr, "="):
		return "", "", fmt.Errorf(VALIDATE_VERSION_STANDALONE_EQ_OP_ERR_MSG)
	default:
		return "", "", fmt.Errorf(VALIDATE_VERSION_MISSING_CMP_OP_ERR_MSG)
	}
}

// =============== VALIDATE VERSION ERROR MESSAGES ================

/*
Create new version range validation error

@param condition string with error message
@param original string with original version
@return error with error message containing condition and original version range
*/
func newVersionRangeValidationError(errMsg string, originalVersion string) error {
	return fmt.Errorf("%s: %q", errMsg, originalVersion)
}

/*
Add error message for invalid package version to error message collector

@param errMsgsCollector pointer to error message collector
@param pkgRef package reference
@param err error
*/
func ValidateConanPkgVersionsAddErrorMsg(errMsgsCollector *strings.Builder, pkgRef ConanPkgRef, err error) {
	if errMsgsCollector == nil || err == nil {
		return
	}
	errMsgsCollector.WriteString(" * ")
	errMsgsCollector.WriteString(pkgRef.getPkgIdStr(false, true, false))
	errMsgsCollector.WriteString(" - Error: ")
	errMsgsCollector.WriteString(err.Error())
	errMsgsCollector.WriteString("\n")
}

/*
Create error message for all invalid package versions

@param errMsgsCollector pointer to error message collector
@return error with error message containing invalid package versions
*/
func ValidateConanPkgVersionsGetErrorMsg(errMsgsCollector *strings.Builder) error {
	if errMsgsCollector == nil || errMsgsCollector.Len() == 0 {
		return nil
	}
	return fmt.Errorf("ERROR: %s\n%s\n - %s\n", VALIDATE_PKG_VERSIONS_ERROR_MSG_PREFIX, errMsgsCollector.String(), VALIDATE_VERSION_FORMAT_EXAMPLES)
}

/*
Indicate if package version has version range.
Examples: ">=1.0 <2.0", ">1.0 <=2.0", "~1.0", ">1.0"

@param versionRange string with version range
@return true if input has version range; false otherwise
*/
func HasConanVersionRange(versionRange string) bool {

	// quick check for comparison operators
	hasRangeOperator := strings.Contains(versionRange, ">=") ||
		strings.Contains(versionRange, ">") ||
		strings.Contains(versionRange, "<=") ||
		strings.Contains(versionRange, "<") ||
		strings.Contains(versionRange, "~")

	if hasRangeOperator {
		normalized := strings.TrimSpace(versionRange)
		if normalized == "" {
			return false
		}

		// remove optional surrounding '[' and ']'
		normalized = stripVersionRangeBrackets(normalized)
		if normalized == "" {
			return false
		}

		// check for whitespace other than a single space between bounds
		if strings.ContainsAny(normalized, "\t\n\r") {
			return false
		}

		// split version to exclude settings like include_prerelease, .e.g. ">=1.0 <2.0,include_prerelease"
		rangeText, _, splitErr := splitConanVersionSettings(normalized)
		if splitErr != nil {
			return false
		}

		// collect range validators
		validators := []func(string) (bool, error){
			validateCompoundVersionRange,
			validateOpenEndedLowerVersionRange,
			validateOpenEndedUpperVersionRange,
			validateTildeVersionRange,
		}

		// validate for acceptable version formats
		for _, validate := range validators {
			matched, err := validate(rangeText)
			if !matched {
				// validator did not match version format. try next one.
				continue
			}
			if err == nil {
				// validator matched version format with no error.
				return true
			}

		}
	}

	// version is not range
	return false
}
