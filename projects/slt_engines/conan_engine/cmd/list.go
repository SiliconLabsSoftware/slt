/*******************************************************************************
 * @file
 * @brief Conan package listing with version, prerelease, and channel filters.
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
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// args - input - required
var listId string

// args - input - optional
var listRemote string
var listRemoteFiles []string
var listReleaseStream bool

// args - output - optional
var listPkgsAll bool
var listPrettyPrint bool
var listPkgsLatest bool
var listLocalCache bool
var listOsArch bool
var listShowProgress bool
var listOutputFile string
var listInsecure bool
var listProps bool
var listReleaseNotes bool

// var listInstalled bool

const ERR_MSG_LIST_MISSING_ID_ARG string = "list command is missing required argument. Expected: --id pkg/version@user/channel#revision"

// data  - output - store data found by conan list cmd
// used to convert data into JSON format for SLT core
type ConanData struct {
	Id             string            `json:"id"`
	Version        string            `json:"version"`
	Source         string            `json:"source"`
	Installed      bool              `json:"installed"`
	PkgId          string            `json:"pkgId"`
	Reference      string            `json:"ref,omitempty"`
	InstallerType  string            `json:"installerType"`
	Archives       []Archive         `json:"archives"`
	SltPropertyMap map[string]string `json:"sltPropertyMap,omitempty"`
	SourceUrl      string            `json:"sourceUrl"`
	RecipeRev      string            `json:"recipeRev,omitempty"`
	ConanPkgId     string            `json:"conanPkgId,omitempty"`
}

// subset of Archive struct at slt_core/metadata/manifest.go
type Archive struct {
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	ConanPkgId string `json:"conanPkgId,omitempty"`
}

func init() {

	rootCmd.AddCommand(listCmd)

	// Required - Input
	listCmd.Flags().StringVar(&listId, "id", "", "Source: identifiers for packages to find. Required argument. Specify one or more package IDs separated by semicolons, e.g. \"pkgID1;pkgID2;pkgID3\". Package ID format is 'name/version@user/channel'. Specify \"*\" (include double quotes) to find all packages.")
	listCmd.MarkFlagRequired("id")
	listCmd.Flags().BoolVar(&listReleaseStream, "release-stream", false, "Output: results include release stream value of packages, if available.")

	// Source
	listCmd.Flags().StringVar(&listRemote, "remote", "", "Source: Name of remote(s) to search. Accepts wildcards ('*') in remote name, e.g. 'dev*'. Specify \"*\" by itself to search all remotes. Defaults to \"*\" when --remote and --local-cache arguments are NOT specified.")
	listCmd.Flags().StringArrayVar(&listRemoteFiles, "remote-files", nil, "Remote JSON file paths to temporarily merge before executing Conan.")
	listCmd.Flags().BoolVar(&listLocalCache, "local-cache", false, "Source: include installed packages in local cache. Specify both --local-cache and --remote \"*\" to list all packages in local cache and remotes.")

	// Output
	listCmd.Flags().BoolVar(&listPkgsAll, "all-pkgs", false, "Output: results include all packages found per remote. When --all-pkgs or --latest-pkgs are NOT specified, default results will be oldest and latest versions for each package per remote.")
	listCmd.Flags().BoolVar(&listPkgsLatest, "latest-pkgs", false, "Output: results only include latest version of each package per remote.")
	listCmd.Flags().BoolVar(&listOsArch, "os-arch", false, "Output: results include supported OS and Architecture for each package, when values are available. Property is always included in results with default value set to empty array.")
	listCmd.Flags().BoolVar(&listPrettyPrint, "pretty-print", false, "Output: print JSON output with indentation.")
	listCmd.Flags().BoolVar(&listProps, "props", false, "Output: results include values for custom package properties. Properties are always included in results with default values set.")
	listCmd.Flags().BoolVar(&listReleaseNotes, "release-notes", false, "Output: results include Release Notes for packages, if available. This value may be a URL to an external document with Release Notes.")
	listCmd.Flags().BoolVar(&listShowProgress, "show-progress", false, "Output: show progress of command execution.")
	listCmd.Flags().StringVar(&listOutputFile, "output-file", "", "Output: Path to a file where command output (JSON) will be written instead of stdout. The file and parent directories must have write access. If the file already exists, its contents will be overwritten without warning.")
	listCmd.Flags().BoolVar(&listInsecure, "insecure", false, "Security: allow use of conan remotes with HTTP URLs or verify_ssl=false. By using this flag, you acknowledge and accept potential risks of using insecure connections.")
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "list packages available",
	Long:  "List packages in the local cache or in conan remote repositories.",
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== LIST COMMAND ==========================")
		listCmdArgs := ListCmdArgs{
			PackageIds:             listId,
			RemoteNamesToSearch:    listRemote,
			IsReturnAllPkgs:        listPkgsAll,
			IsIncludeLocalCache:    listLocalCache,
			IsReturnLatestPkgs:     listPkgsLatest,
			IsIncludeOsArch:        listOsArch,
			IsIncludeProps:         listProps,
			IsAllowInsecureRemotes: listInsecure,
			IsPrettyPrintJson:      listPrettyPrint,
			IsShowProgress:         listShowProgress,
			IsIncludeReleaseNotes:  listReleaseNotes,
			OutputFile:             listOutputFile,
			IsIncludeReleaseStream: listReleaseStream,
			ExtraArgs:              args,
			RemoteFiles:            [][]string{listRemoteFiles},
		}
		return ExecuteListCmd(listCmdArgs)
	},
}

// Global Variables for Tests
var TestList_ErrorOutput string = ""
var TestList_SuccessOutput string = ""
var TestList_ProgressStdout_Logger strings.Builder
var TestList_ProgressStderr_Logger strings.Builder
var TestList_ConanCmd string
var TestList_ParseAndDecodeErrorMsg string = ""

// writeListJsonOutputToFile writes list command JSON output to --output-file.
// Overridable in unit tests to simulate file write failures.
var writeListJsonOutputToFile = writeInstallJsonOutputToFile

// ListCmdArgs contains input arguments for ExecuteListCmd.
type ListCmdArgs struct {
	PackageIds             string // package IDs to search for; empty to search for all packages; '*' to search for all packages; 'pkgID1;pkgID2;pkgID3' to search for specific packages
	RemoteNamesToSearch    string // name of conan remote(s) to search; empty to search all remotes; '*' to search all remotes; 'dev*' to search all dev remotes
	IsReturnAllPkgs        bool   // true to return all packages found; false to return packages found using algorithms (e.g. oldest & latest, latest version)
	IsIncludeLocalCache    bool   // true to include local cache; false otherwise
	IsReturnLatestPkgs     bool   // true to return only latest version of each package found; false to return packages found using algorithms (e.g. oldest & latest, all packages)
	IsIncludeOsArch        bool   // true to include targeted OS and Architecture for each package; false otherwise
	IsIncludeProps         bool   // true to include custom package properties; false otherwise
	IsAllowInsecureRemotes bool   // true to allow use of conan remotes with HTTP URLs or verify_ssl=false; false otherwise
	IsPrettyPrintJson      bool   // true to print JSON output with indention; false to print JSON output without indention
	IsShowProgress         bool   // true to show progress of command execution; false otherwise
	IsIncludeReleaseNotes  bool   // true to include release notes; false otherwise
	OutputFile             string //path to write JSON output instead of stdout; empty writes to stdout
	IsIncludeReleaseStream bool   // true to include release stream for packages, if available; false otherwise
	ExtraArgs              []string
	RemoteFiles            [][]string // remote JSON file paths to temporarily merge before executing Conan
}

func (l *ListCmdArgs) toString() string {
	return fmt.Sprintf(`List Command Args:
PackageIds: %s
RemoteNamesToSearch: %s
IsReturnAllPkgs: %t
IsIncludeLocalCache: %t
IsReturnLatestPkgs: %t
IsIncludeOsArch: %t
IsIncludeProps: %t
IsAllowInsecureRemotes: %t
IsPrettyPrintJson: %t
IsShowProgress: %t
IsIncludeReleaseNotes: %t
OutputFile: %s
ReleaseStream: %t
ExtraArgs: %v
RemoteFiles: %v`,
		l.PackageIds, l.RemoteNamesToSearch, l.IsReturnAllPkgs, l.IsIncludeLocalCache,
		l.IsReturnLatestPkgs, l.IsIncludeOsArch, l.IsIncludeProps, l.IsAllowInsecureRemotes,
		l.IsPrettyPrintJson, l.IsShowProgress, l.IsIncludeReleaseNotes, l.OutputFile,
		l.IsIncludeReleaseStream, l.ExtraArgs, l.RemoteFiles)
}

/*
Execute {conan list} command to find packages available in local cache and remotes

@param mainArgs input arguments for the list command
*/
func ExecuteListCmd(mainArgs ListCmdArgs) error {

	// log input argument values for debugging
	ConanLog("%s\n", mainArgs.toString())

	ListProgressStdoutWriters = append(ListProgressStdoutWriters, os.Stdout)

	// configure conan home directory before executing conan commands
	if mainArgs.IsShowProgress {
		output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_INIT_CONAN_HOME_DIR)
		getListProgressStdoutWriter().Write([]byte(output))
	}
	InitializeConanHomeDir()

	// check for security issues
	securityErrors := SecurityCheckWithInsecureSetting(mainArgs.IsAllowInsecureRemotes)
	if len(*securityErrors) > 0 {
		// report issues found
		ReportSecurityErrors(securityErrors)
		return nil
	}

	// when --remote not set and --localcache not set, set to search all remotes by default
	if len(mainArgs.RemoteNamesToSearch) == 0 && !mainArgs.IsIncludeLocalCache {
		mainArgs.RemoteNamesToSearch = "*"
		ConanLog("Set remoteNamesToSearch = *\n")
	}

	remotesJsonStr := ""
	userRemotesMerged := false
	var err error
	// merge remotes.json files before executing command
	ConanLog("Temporarily merge remotes.json files.\n")
	remotesJsonStr, err = mergeRemotesJsonFromFiles(firstRemoteFilesArg(mainArgs.RemoteFiles))
	if err != nil {
		return fmt.Errorf("failed to merge files '%s' and '%s'. Reason: %v",
			USER_REMOTES_JSON_FILENAME, SLT_REMOTES_JSON_FILENAME, err)
	}
	userRemotesMerged = true

	dataFound := []ConanData{}
	// parse package IDs to find
	pkgRefs := PreProcessListIds(mainArgs.PackageIds, mainArgs.IsReturnAllPkgs)
	for _, pkgRef := range pkgRefs {

		// search for packages within remotes and/or local-cache
		searchError := ListSearchForPackage(pkgRef, &dataFound, mainArgs, remotesJsonStr)

		if searchError != nil {
			if len(TestList_ErrorOutput) > 0 {
				TestList_ErrorOutput = searchError.Error()
			}
			return searchError
		}
	}

	if userRemotesMerged {
		ConanLog("Restore remotes.json back to original content.\n")
		if err := restoreRemotesJsonFileContent(); err != nil {
			return fmt.Errorf("failed to restore remotes.json.\nReason: %v", err)
		}
	}

	if mainArgs.IsShowProgress {
		// write progress DONE statement to indicate final progress statement
		output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_DONE)
		getListProgressStdoutWriter().Write([]byte(output))
	}

	jsonOutput, jsonErr := createJsonFromDataFound(&dataFound, mainArgs.IsPrettyPrintJson)

	if jsonErr != nil {
		if len(TestList_ErrorOutput) > 0 {
			TestList_ErrorOutput = jsonErr.Error()
		}
		return jsonErr
	}

	TestList_SuccessOutput = string(jsonOutput)
	ConanLog("List Command return output:\n%s\n", string(jsonOutput))

	if len(mainArgs.OutputFile) > 0 {
		writeErr := writeListJsonOutputToFile(mainArgs.OutputFile, string(jsonOutput))
		if writeErr != nil {
			TestList_ErrorOutput = writeErr.Error()
			fmt.Fprintln(os.Stderr, "Error: packages were found successfully, but "+writeErr.Error())
			ConanLogError("Error writing JSON output to file. Cause: %v\n", writeErr)
		} else {
			ConanLog("Success! List Command output written to file: %s\n", mainArgs.OutputFile)
		}
	} else {
		fmt.Println(string(jsonOutput))
	}

	return nil
}

func BuildConanListCmd(cmdArgs *[]string, packageId string, mainArgs ListCmdArgs) error {

	//confirm required input is provided
	if len(packageId) == 0 {
		return errors.New(ERR_MSG_LIST_MISSING_ID_ARG)
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "list", "--format", "json")

	if mainArgs.IsIncludeLocalCache {
		*cmdArgs = append(*cmdArgs, "--cache")
	}

	if len(mainArgs.RemoteNamesToSearch) > 0 {
		*cmdArgs = append(*cmdArgs, "--remote", mainArgs.RemoteNamesToSearch)
	}

	// include 'options' data in output, which contains the values for various properties
	isIncludeOptionProps := mainArgs.IsIncludeOsArch || mainArgs.IsIncludeProps || mainArgs.IsIncludeReleaseNotes || mainArgs.IsIncludeReleaseStream

	// ID/pattern is last arg
	if packageId == "*" && isIncludeOptionProps {
		*cmdArgs = append(*cmdArgs, "*/*@*:*")
	} else if packageId != "*" && len(packageId) > 0 && isIncludeOptionProps {
		// append revision wildcard to force query to include OS & arch
		*cmdArgs = append(*cmdArgs, packageId+":*")
	} else {
		// use package ID value as-is
		*cmdArgs = append(*cmdArgs, packageId)
	}

	return nil

}

/*
Pre-process pacakge IDs since multiple package IDs may
be provided as comma separated list.

Input: list of package IDs separated by commas; if value is
empty, defaults to * which means to search for all packages.
*/
func PreProcessListIds(listIds string, isSearchAllRemotes bool) []ConanPkgRef {

	var pkgs []ConanPkgRef
	// A) ID: "*"
	// no value or default value provided. this means to search for all packages
	if len(listIds) == 0 || strings.EqualFold(listIds, "\"*\"") || strings.EqualFold(listIds, "*") {
		allPkg := ConanPkgRef{Name: "*", Version: "", User: "*", Channel: "", Flags: []string{FLAG_PRERELEASE}, IsPrerelease: false, IsForce: false, IsAll: false}
		if listPkgsAll {
			allPkg.IsAll = isSearchAllRemotes
		}

		pkgs = append(pkgs, allPkg)

		return pkgs
	}

	// B) ID: name/version@user/channel,...
	listIdsArr := strings.Split(listIds, ";")
	// regex used decompose package version value
	versionRegex := regexp.MustCompile(`^\d+\.\d+(\.)?[[:graph:]]*.*$`)

	// process each package ID
	for _, listId := range listIdsArr {

		// create object used to store package ID
		//field values and related settings
		pkgRef := ConanPkgRef{Name: "*", Version: "*", User: "*", Channel: "", IsPrerelease: false, IsForce: false, IsAll: false}
		// indicate to search for package in local
		// cache & all remotes (prod & non-prod)
		if listPkgsAll {
			pkgRef.IsAll = isSearchAllRemotes
		}

		// parse package ID by delimiter
		pkgParts := strings.Split(listId, "@")

		// parse ID into field values, e.g name, version, etc
		nameVersion := ""
		userChannel := ""
		// handle name
		if len(pkgParts) == 2 {
			nameVersion = pkgParts[0]
			userChannel = pkgParts[1]
		} else if len(pkgParts) == 1 {
			nameVersion = pkgParts[0]
		} else {
			nameVersion = listId
		}

		// handle version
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
				//fmt.Printf("=== Regex Match for %s", idValue)
				pkgRef.Version = idValue
			}
		}
		// handle user & channel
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
Execute list command to search for packages

@param pkgToFind Pkg to search for, e.g. simplicity-commander/1.16.3
@paramdataFound array to store packages found during search
@param mainArgs list command input arguments
@param remotesStr merged remotes JSON
@Return: error when building list command or executing list command; nil if no error
*/
func ListSearchForPackage(pkgToFind ConanPkgRef, dataFound *[]ConanData,
	mainArgs ListCmdArgs, remotesStr string) error {
	var cmdArgs []string

	// package ID to find
	pkgId := pkgToFind.getPkgNameAndVersion()
	ConanLog("========== ListSearchForPackage: %s ==========\n", pkgId)

	// build conan "list" command args to find package
	buildCmdErr := BuildConanListCmd(&cmdArgs, pkgId, mainArgs)

	if buildCmdErr != nil {
		return buildCmdErr
	}

	// listeners used to report conan cmd progress
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener

	if mainArgs.IsShowProgress {
		// currently not used
		stdoutListener = nil
		//progress output from conan cmds are sent to stderr, not stdout
		stderrListener = ListProgressStderrListener
	}

	// execute conan "list" and get output & error
	cmdOutput, cmdOutputErr := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	if cmdOutputErr != nil {
		if len(cmdOutput) > 0 {
			// search output for error message, which may provide
			// more details about failure than cmdErr
			errorFromOutput := GetErrorFromOutput(cmdOutput)
			// report error to user
			if errorFromOutput != nil {
				showEmptyResult := true
				ReportExecuteCmdError(errorFromOutput, showEmptyResult)
				if len(TestList_ErrorOutput) > 0 {
					TestList_ErrorOutput = errorFromOutput.Error()
				}
			}
		}
		// provide error as-is
		return cmdOutputErr
	} else {
		// output has data for package. process data and store in dataFound
		PostProcessListOutput(cmdOutput, mainArgs, dataFound, remotesStr)
	}

	return nil
}

/*
Post process ouptut from {conan.exe list <package>} command.

Input: output from command in JSON format
Input: array to store data about packages found
*/
func PostProcessListOutput(cmdOutput string, mainArgs ListCmdArgs, conanData *[]ConanData,
	remotesJsonStr string) {

	var decodedRemotes ConanRemotes
	if len(remotesJsonStr) > 0 {
		decodedRemotes = DecodeRemotesJson([]byte(remotesJsonStr))
	}

	// output data may start with status before data in JSON format; extract JSON from output
	jsonStr := extractJsonContent(cmdOutput)

	// convert JSON string to JSON objects
	var jsonData map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &jsonData)

	if err == nil {
		// loop over each remote node in JSON and extract package data found
		for remoteName, remotePkgsData := range jsonData {
			pkgRemoteUrl := findRemoteUrlByName(remoteName, decodedRemotes)

			// A) structure of json with package data without OS & arch
			// {"remoteName":{"pkgID1":{},"pkgID2":{},...}}
			remotePkgs := remotePkgsData.(map[string]interface{})
			var tempData []ConanData

			// loop over each package in the remote node, e.g. "pkgID1":{},"pkgID2":{},...
			for pkgId, recipeRevJson := range remotePkgs {

				// skip when no package data is available
				if strings.Contains(strings.ToLower(pkgId), "error") {
					continue
				}
				var cData ConanData

				// initialize new package data
				cData.Source = remoteName
				cData.Installed = false
				cData.InstallerType = "conan"
				cData.Archives = make([]Archive, 0)
				cData.SltPropertyMap = make(map[string]string)
				cData.SourceUrl = pkgRemoteUrl

				// indicate package is local, meaning it is installed
				// in local cache
				if strings.HasPrefix(strings.ToLower(remoteName), "local") {
					cData.Installed = true
				}
				// get package data if no error is associated with it
				if !strings.HasPrefix(strings.ToLower(pkgId), "error") {
					pkgIdData := strings.Split(pkgId, "@")
					if len(pkgIdData) >= 1 {
						pkgNameVers := strings.Split(pkgIdData[0], "/")
						if len(pkgNameVers) == 2 {
							cData.Id = pkgNameVers[0]
							cData.Version = pkgNameVers[1]
							cData.PkgId = pkgId
							cData.Reference = pkgId
						}
					}
				}
				if mainArgs.IsIncludeOsArch || mainArgs.IsIncludeProps ||
					mainArgs.IsIncludeReleaseNotes || mainArgs.IsIncludeReleaseStream {
					if cData.Installed {
						// for installed packages, populate OS & Arch with user's OS settings
						var osArchValue Archive
						osArchValue.OS = normalizeOsName(runtime.GOOS)
						osArchValue.Arch = normalizeArchName(runtime.GOARCH)
						cData.Archives = append(cData.Archives, osArchValue)
					} //else {
					// B) structure of json. pkgRevJson begins at revisions node which has
					// compatibleVersion, subPackage, OS & arch
					// {"remoteName":{"pkgID1":{"revisions":{"pkgRevID":{"packages":{
					//	"osPkgRevID":{
					//    "info":{
					//      "options":{"compatibleVersion":"2.3.0","subPackage": "False"},
					//      "settings":{"arch":"osArchID","os":"osNameID"}
					//     }}}}}},...}}
					recipeRevision := recipeRevJson.(map[string]interface{})

					if recipeRevision != nil {
						extractInfoDataFromJson(recipeRevision, &cData, mainArgs)
					}
				}
				SortOsAndArch(&cData.Archives)
				// add new pkg data to temp array
				if len(cData.Id) > 0 { //&& pkgIndex == -1 {
					tempData = append(tempData, cData)
				}
			}

			// add packages to conanData
			if len(tempData) == 1 {
				*conanData = append(*conanData, tempData[0])
			} else if len(tempData) >= 2 {

				// when 2 or more results for a given package,
				// choose which package data to return.
				// A) LATEST PKG
				if mainArgs.IsReturnLatestPkgs {
					// sort packages oldest to latest
					SortConanDataByNameAndVersion(&tempData)
					// get latest version for each unique pkg
					latestPkgsArr := GetConanDataLatestVersionPkgs(&tempData)
					// add latest pkgs
					*conanData = append(*conanData, *latestPkgsArr...)
					// B) ALL PKGS
				} else if mainArgs.IsReturnAllPkgs { //strings.EqualFold(pkgToFind.Name, "*") {
					// sort packages oldest to latest
					SortConanDataByNameAndVersion(&tempData)
					// add everything
					*conanData = append(*conanData, tempData...)
				} else {
					// C) OLDEST & LATEST PKGS
					SortConanDataByNameAndVersion(&tempData)

					oldestLatestPkgsArr := GetConanDataOldestAndLatestVersionPkgs(&tempData)
					// add oldest & latest
					*conanData = append(*conanData, *oldestLatestPkgsArr...)
				}
			}
		}
		// Final Sort of All Data
		SortConanDataByNameAndVersion(conanData)
	} else {
		fmt.Println("Error when converting string to objects", err)
	}
}

/*
Extract JSON from {conan.exe list <package>} output.

NB: Some implementations of conan.exe include status information
that proceeds the JSON, so we need to filter the data to get the
JSON.

@param cmdOutput string with {conan.exe list <package>} output,
including JSON with package data.
@return string with JSON string; string with empty JSON object
if input is invalid or JSON cannot be found.
*/
func extractJsonContent(cmdOutput string) string {
	// 1. set default output
	json := "{}"

	if len(cmdOutput) > 0 {
		// 2. search for first '{' at start of JSON
		jsonStartIndex := strings.Index(cmdOutput, "{")
		if jsonStartIndex >= 0 {
			// 3. get substring with JSON data
			json = string(cmdOutput[jsonStartIndex:])
		}
	}

	return json
}

/*
Sort array of Archives,  OS then Arch alphabetically
@param reference to array of archives
*/
func SortOsAndArch(osArch *[]Archive) {
	sorter := func(a, b Archive) int {
		// OS comparison
		osLcA := strings.ToLower(a.OS)
		osLcB := strings.ToLower(b.OS)
		isOsMatch := cmp.Compare(osLcA, osLcB)
		if isOsMatch != 0 {
			return isOsMatch
		}

		// Arch comparison
		archLcA := strings.ToLower(a.Arch)
		archLcB := strings.ToLower(b.Arch)
		isArchMatch := cmp.Compare(archLcA, archLcB)
		if isArchMatch != 0 {
			return isArchMatch
		}

		// both match, which should not happen
		return 0

	}
	slices.SortFunc(*osArch, sorter)
}

/*
compareConanChannelStrings orders channel strings segment-wise across '.' and '-'.
NB: Digit-only segments compare as integers; all other segments compare case-insensitively.
Channel strings are parsed from ConanData.PkgId.
@param a string with channel string to compare
@param b string with channel string to compare
@return int with comparison result
0 if a and b are equal
1 if a is greater than b
-1 if a is less than b
*/
func compareConanChannelStrings(a, b string) int {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == b {
		return 0
	}

	segA := splitByVersionBoundaries(a, false)
	segB := splitByVersionBoundaries(b, false)
	return compareVersionGroups(segA, segB)
}

// SortConanDataByNameAndVersion sorts dataFound by package Id (lexicographic), then by Version
// using segment-wise alphanumeric ordering suitable for Conan-style refs: the major (first) segment
// must be numeric; remaining segments are split on '.' and '-' and compared per segment (integer
// compare when both segments are all digits, otherwise case-insensitive string compare). A numeric-dot
// release (e.g. "2.9.0") sorts after a prerelease with the same numeric prefix (e.g. "2.9.0-beta.1").
// Versions whose first segment is not all digits fall back to full-string comparison. When Id and
// Version compare equal, package User and Channel parsed from PkgId are compared. Channel numeric
// segments compare as integers. Source is the final tie-breaker for matching package references.
func SortConanDataByNameAndVersion(dataFound *[]ConanData) {
	sorter := func(a, b ConanData) int {
		// Sort by package id
		if idCmp := cmp.Compare(a.Id, b.Id); idCmp != 0 {
			return idCmp
		}
		// Sort by version (segment-wise alphanumeric)
		if a.Version == "1" && strings.HasPrefix(b.Version, "1.") || b.Version == "1" && strings.HasPrefix(a.Version, "1.") {
			ConanLog("=== SortConanDataByNameAndVersion - Version: %s, %s\n", a.Version, b.Version)
		}
		if verCmp := compareConanVersionStrings(a.Version, b.Version); verCmp != 0 {
			return verCmp
		}
		// Tie-break by parsed package user and channel.
		var aRef ConanPkgRef
		aRef.load(a.PkgId)
		var bRef ConanPkgRef
		bRef.load(b.PkgId)
		if userCmp := cmp.Compare(aRef.User, bRef.User); userCmp != 0 {
			return userCmp
		}
		if channelCmp := compareConanChannelStrings(aRef.Channel, bRef.Channel); channelCmp != 0 {
			return channelCmp
		}
		// Final tie-break: remote / source name.
		if sourceCmp := cmp.Compare(a.Source, b.Source); sourceCmp != 0 {
			return sourceCmp
		}
		// Tie-break just so we get a stable sort
		// but these are considered equal!
		return cmp.Compare(a.PkgId, b.PkgId)
	}
	slices.SortFunc(*dataFound, sorter)
}

/*
Transform conan data found to JSON format

@param dataFound array with conan data for packages found
@return pair of byte array with data in JSON format and error
if one occurred during transformation
*/
func createJsonFromDataFound(dataFound *[]ConanData, isPrettyPrint bool) ([]byte, error) {
	var jsonOutput []byte
	var jsonErr error
	if isPrettyPrint {
		// create JSON with 2-space indentation
		jsonOutput, jsonErr = json.MarshalIndent(dataFound, "", "  ")
	} else {
		// create JSON without indentation
		jsonOutput, jsonErr = json.Marshal(dataFound)
	}

	return jsonOutput, jsonErr
}

/*
Return latest version of each unique package in provided array of ConanData
NB: assumes ConanData is sorted by name and version, oldest to latest

@param sortedConanData array of ConanData sorted by name and version, oldest to latest
@return array latest version of each unique package. never null.
*/
func GetConanDataLatestVersionPkgs(sortedConanData *[]ConanData) *[]ConanData {
	latestPkgs := []ConanData{}

	// assumes ConanData is sorted by name and version, oldest to latest
	if sortedConanData != nil && len(*sortedConanData) > 0 {

		startIndex := 0

		// loop over conanData seeking different pkg names
		for index := 0; index < len(*sortedConanData); index++ {
			// compare pkg names to find next different pkg name
			if strings.EqualFold((*sortedConanData)[startIndex].Id, (*sortedConanData)[index].Id) {
				// pkg names match. continue to next pkg
				continue
			} else {
				// pkg names do not match, so next different pkg found
				// store pkg at index-1 as latest pkg of its kind
				latestPkgs = append(latestPkgs, (*sortedConanData)[index-1])
				// set move start index to current index
				startIndex = index
			}
		}
		// add pkg at last index since it's the latest for its kind
		latestPkgs = append(latestPkgs, (*sortedConanData)[len(*sortedConanData)-1])
	}

	return &latestPkgs
}

/*
Return oldest and latest version of each unique package in provided array of ConanData
NB: assumes ConanData is sorted by name and version, oldest to latest

@param sortedConanData array of ConanData sorted by name and version, oldest to latest
@return array latest version of each unique package. never null.
*/
func GetConanDataOldestAndLatestVersionPkgs(sortedConanData *[]ConanData) *[]ConanData {
	latestPkgs := []ConanData{}

	// assumes ConanData is sorted by name and version, oldest to latest
	if sortedConanData != nil && len(*sortedConanData) > 0 {

		startIndex := 0

		// loop over conanData seeking different pkg names
		for index := 0; index < len(*sortedConanData); index++ {
			// compare pkg names to find next different pkg name
			if strings.EqualFold((*sortedConanData)[startIndex].Id, (*sortedConanData)[index].Id) {
				// pkg names match. continue to next pkg
				continue
			} else {
				// add oldest
				latestPkgs = append(latestPkgs, (*sortedConanData)[startIndex])

				// pkg names do not match, so next different pkg found
				// store pkg at index-1 as latest pkg of its kind
				if startIndex != index-1 {
					latestPkgs = append(latestPkgs, (*sortedConanData)[index-1])
				}
				// set move start index to current index
				startIndex = index
			}
		}
		// last package: add oldest
		latestPkgs = append(latestPkgs, (*sortedConanData)[startIndex])
		// last package: add latest
		if startIndex != len(*sortedConanData)-1 {
			latestPkgs = append(latestPkgs, (*sortedConanData)[len(*sortedConanData)-1])
		}
	}

	return &latestPkgs
}

/*
Parse JSON to extract values for package

@param pkgRevJson JSON for a package that contains values to extract
@param cData object to store values extracted
@param mainArgs list command arguments that control OS/architecture, properties,
release notes, and release stream extraction

NB: general format of JSON
// B) structure of json. pkgRevJson begins at revisions node which has
// compatibleVersion, subPackage, OS & arch
// {"remoteName":{"pkgID1":{"revisions":{"recipeRevID":{"packages":{
//	"osPkgRevID":{
//    "info":{
//      "options":{"compatibleVersion":"2.3.0","subPackage": "False"},
//      "settings":{"arch":"osArchID","os":"osNameID"}
//     }}}}}},...}}
*/
func extractInfoDataFromJson(pkgRevJson map[string]interface{}, cData *ConanData,
	mainArgs ListCmdArgs) {

	if !mainArgs.IsIncludeOsArch && !mainArgs.IsIncludeProps &&
		!mainArgs.IsIncludeReleaseNotes && !mainArgs.IsIncludeReleaseStream {
		return
	}

	//var archs []Archive
	if pkgRevJson != nil {
		// get recipe 'revisions' node if it exists
		recipeRevNodes, recipeRevNodesExist := pkgRevJson["revisions"]
		if recipeRevNodesExist {
			// get map of 'recipeRevID'
			recipeRevs := recipeRevNodes.(map[string]interface{})
			// loop over 'recipeRevID' nodes
			for recipeRevId, recipeRevNode := range recipeRevs {
				//fmt.Println("recipeRevId: " + recipeRevId)
				if len(recipeRevId) > 0 {
					cData.RecipeRev = recipeRevId
				}
				if recipeRevNode != nil {
					// get map of recipe revision values, which contains 'packages' node
					recipeRevValues := recipeRevNode.(map[string]interface{})
					if recipeRevValues != nil {
						// get 'packages' node
						pkgsNode, pkgsNodeExist := recipeRevValues["packages"]
						if pkgsNodeExist {
							// get map where key is OS package revisions, i.e. 'osPkgRevID'
							osPkgNodes := pkgsNode.(map[string]interface{})
							if osPkgNodes != nil {
								// loop over each 'osPkgRevID', one for each OS+Architecture combo
								for osPkgRevId, osPkgRevNode := range osPkgNodes {
									if len(osPkgNodes) == 1 && len(osPkgRevId) > 0 {
										cData.ConanPkgId = osPkgRevId
									}
									//fmt.Println("osPkgRevId: " + osPkgRevId)
									// for each 'osPkgRevID', get map where key is 'info'
									infoNode := osPkgRevNode.(map[string]interface{})
									if infoNode != nil {
										// get 'info' map
										infoMap, infoMapExists := infoNode["info"]
										if infoMapExists {
											infoMapNode := infoMap.(map[string]interface{})
											if infoMapNode != nil {
												if mainArgs.IsIncludeOsArch {
													// get 'settings' map
													extractOsArchFromJson(&infoMapNode, osPkgRevId, cData)
												}
												if mainArgs.IsIncludeProps || mainArgs.IsIncludeReleaseNotes ||
													mainArgs.IsIncludeReleaseStream {
													// get 'options' map
													extractOptionPropsFromJson(&infoMapNode, mainArgs.IsIncludeProps,
														mainArgs.IsIncludeReleaseNotes, mainArgs.IsIncludeReleaseStream, cData)
													if mainArgs.IsIncludeReleaseStream {
														// if release stream is not already in the sltPropertyMap, add it
														// from the package reference channel
														_, relStreamExists := cData.SltPropertyMap["releaseStream"]
														if !relStreamExists {
															var pkgRef ConanPkgRef
															pkgRef.load(cData.PkgId)
															if pkgRef.Channel != "" {
																cData.SltPropertyMap["releaseStream"] = pkgRef.Channel
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}

}

/*
Parse JSON to extract OS & Arch values for package

@param pkgRevJson JSON 'info' node for a package that contains values to extract
@param cData object to store values extracted
@param includeOsArch extract package values for OS & arch and store in cData object

NB: general format of JSON
// B) structure of json. pkgRevJson begins at revisions node which has
// compatibleVersion, subPackage, OS & arch
// {"remoteName":{"pkgID1":{"revisions":{"recipeRevID":{"packages":{
//	"osPkgRevID":{
//    "info":{
//      "options":{"compatibleVersion":"2.3.0","subPackage": "False"},
//      "settings":{"arch":"osArchID","os":"osNameID"}
//     }}}}}},...}}
*/
func extractOsArchFromJson(infoMapNode *map[string]interface{}, conanPkgId string, cData *ConanData) {
	if infoMapNode == nil {
		return
	}

	settingsMap, settingsMapExists := (*infoMapNode)["settings"]
	if settingsMapExists {
		// get map of OS & Arch values in 'settings' node
		osAndArchNode := settingsMap.(map[string]interface{})
		if osAndArchNode != nil {
			// extract OS & Arch for OS package revision
			var osArchValues Archive
			osName := osAndArchNode["os"]
			if osName != nil && len(osName.(string)) > 0 {
				osArchValues.OS = normalizeOsName(osName.(string))
			}

			archName := osAndArchNode["arch"]
			if archName != nil && len(archName.(string)) > 0 {
				osArchValues.Arch = normalizeArchName(archName.(string))
			}
			if len(osArchValues.OS) > 0 || len(osArchValues.Arch) > 0 {
				osArchValues.ConanPkgId = conanPkgId
				(*cData).Archives = append((*cData).Archives, osArchValues)
			}

		}
	}
}

/*
Parse JSON 'options' node extract property values for package

@param infoMapNode JSON 'info' node for a package that contains values to extract
@param isIncludeProps extract custom package properties
@param isIncludeReleaseNotes extract the release notes URL
@param isIncludeReleaseStream extract the release stream value
@param cData object to store values extracted

NB: general format of JSON
// B) structure of json. pkgRevJson begins at revisions node which has
// compatibleVersion, subPackage, OS & arch
// {"remoteName":{"pkgID1":{"revisions":{"recipeRevID":{"packages":{
//	"osPkgRevID":{
//    "info":{
//      "options":{"compatibleVersion":"2.3.0","subPackage": "False", "release_notes":"<URL>", "packageType":"<type>","releaseStream":"<releaseId>"},
//      "settings":{"arch":"osArchID","os":"osNameID"}
//     }}}}}},...}}
*/
func extractOptionPropsFromJson(infoMapNode *map[string]interface{},
	isIncludeProps bool, isIncludeReleaseNotes bool, isIncludeReleaseStream bool, cData *ConanData) {
	if infoMapNode == nil {
		return
	}

	// initialize props map if needed
	if (*cData).SltPropertyMap == nil {
		(*cData).SltPropertyMap = make(map[string]string)
	}

	optionsMap, optionsMapExists := (*infoMapNode)["options"]
	if optionsMapExists {
		// get map of property values in 'options' node
		optionsNode := optionsMap.(map[string]interface{})
		if len(optionsNode) > 0 {
			// add values to SltPropertyMap
			for key, value := range optionsNode {
				optionValue := ""
				if value != nil {
					optionValue = fmt.Sprint(value)
				}

				if len(optionValue) > 0 {
					if isIncludeProps && key != "releaseNotesUrl" && key != "releaseStream" {
						(*cData).SltPropertyMap[key] = optionValue
					}

					if isIncludeReleaseNotes && key == "releaseNotesUrl" {
						(*cData).SltPropertyMap[key] = optionValue
					}

					if isIncludeReleaseStream && key == "releaseStream" {
						(*cData).SltPropertyMap[key] = optionValue
					}
				}
			}
		}
	}
}

/*
Provide normalized OS name for one provided.

@param osName original OS name
@return normalized OS name based on GO values, using variables
OS_NAME_MAC, OS_NAME_WIN or OS_NAME_LINUX. when input does not match,
it is returned as is.
*/
func normalizeOsName(osName string) string {
	osNameLc := strings.ToLower(osName)
	if strings.Contains(osNameLc, "mac") || strings.Contains(osNameLc, "osx") ||
		strings.Contains(osNameLc, "darwin") {
		return OS_NAME_MAC
	}

	if strings.Contains(osNameLc, "win") {
		return OS_NAME_WIN
	}

	if strings.Contains(osNameLc, "linux") || strings.Contains(osNameLc, "nix") {
		return OS_NAME_LINUX
	}
	// unknown os name, so return as-is
	return osName
}

/*
Provide normalized architecture name for one provided.

@param osArch original arch name
@return normalized arch based on GO values, using variables
OS_ARCH_AMD64 and OS_ARCH_ARM64. when input does not match,
it is returned as is.
*/
func normalizeArchName(osArch string) string {
	osArchLc := strings.ToLower(osArch)

	if strings.Contains(osArchLc, "x86") || strings.Contains(osArchLc, "amd64") ||
		strings.Contains(osArchLc, "x64") {
		return OS_ARCH_AMD64
	}

	if strings.Contains(osArchLc, "arm64") || strings.Contains(osArchLc, "aarch64") ||
		strings.Contains(osArchLc, "armv8") {
		return OS_ARCH_ARM64
	}

	// unknown arch, so return as-is
	return osArch
}

// ============= PROGRESS REPORTING =================

// when variable flag is true indicates pacakges are actively being queried for
var ListProgressListActive bool = true

// when variable flag is true indicates list cmd encountered error/failure
var ListProgressListError bool = false

// Writers used to print progress statements to stdout
var ListProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var ListProgressStderrWriters []io.Writer = []io.Writer{}

/*
Listener/handler for reporting progress of command.

NB: implements function type ConanCmdOutputListener
for type IExecConanCmd interface. See common.go for definitions

@param line output from {conan.exe command <args>}
@return true indicates progress reporting is complete either due to
termination of successful or failed installation; false indicates
progress reporting is active
*/
func ListProgressStderrListener(line string) bool {

	failureKeyword := "ERROR"
	// confirm for keyword indicating error output from conan command.
	// terminate progress reporting when error found
	if ListProgressListError || strings.Contains(line, failureKeyword) {
		// set flag indicating list conan command encountered error/failure
		ListProgressListError = true
		// true indicates progress reporting is complete
		return true
	}

	// check for opening brace of JSON output from conan
	// command and stop reporting progress
	if strings.EqualFold("{", line) {
		// stop this listener from reporting any more progress
		ListProgressListActive = false

		// true indicates progress reporting is complete to caller
		return true
	}

	// when variable flag is true indicates pacakges are actively being installed
	if ListProgressListActive {
		if len(line) > 0 {
			// write progress statement about current package being installed right now
			output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, line)
			getListProgressStdoutWriter().Write([]byte(output))
			return false
		}
	}
	return false

}

/*
Used to write command prgoress output to 1+ writers
*/
var ListProgressStdoutWriter io.Writer

/*
Provider writer to capture output to stdout

NB: ListProgressStdoutWriter is a Multiwriter that contains writers added to
ListProgressStdoutWriters, which is an array of writers used to capture output
to streams such as os.stdout / application logging / writer for tests
*/
func getListProgressStdoutWriter() io.Writer {
	if ListProgressStdoutWriter == nil {
		ListProgressStdoutWriter = io.MultiWriter(ListProgressStdoutWriters...)
	}
	return ListProgressStdoutWriter
}
