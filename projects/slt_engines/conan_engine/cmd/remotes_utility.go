/*******************************************************************************
 * @file
 * @brief Backup, normalization, temporary replacement, and restoration of Conan remotes.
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
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// RemotesWrapper struct is used to wrap the remotes data for JSON serialization.
type RemotesWrapper struct {
	Remotes []TempRemoteData `json:"remotes"`
}

var (
	remotesUtilityCopyFileFunc    = copyFile
	remotesUtilityJsonMarshalFunc = json.MarshalIndent
	remotesUtilityWriteFileFunc   = os.WriteFile
	remotesUtilityRenameFunc      = os.Rename
)

/*
*
removeDuplicateAndNormalizeRemoteURLs removes later remotes whose normalized URL matches an earlier remote.

@param remotes []string with remote URLs to filter
@return []string with first-occurrence remote URLs retained in input order
*/
func removeDuplicateAndNormalizeRemoteURLs(remotes []string) []string {
	// Track normalized URL keys already retained in the filtered remote list.
	seenURLs := make(map[string]struct{}, len(remotes))
	filteredRemotes := make([]string, 0, len(remotes))

	// Retain the first remote for each normalized URL and discard later duplicates.
	for _, remote := range remotes {
		normalizedURL := normalizeRemoteURL(remote)
		if _, exists := seenURLs[normalizedURL]; exists {
			// Log the original duplicate URL before removing it from the replacement list.
			ConanLog("Discarded duplicate remote URL: %s\n", remote)
			continue
		}
		seenURLs[normalizedURL] = struct{}{}
		filteredRemotes = append(filteredRemotes, normalizedURL)
	}

	return filteredRemotes
}

// if force is true - if previous backup is detected, it will be overwritten
// returns path to remotes.json, path to backup remotes, error
func replaceRemotes(force bool, remotes []string) (string, string, string, error) {
	// Get the path to the Conan home directory.
	conanHome := GetConanHomeDir()

	// Define the path to the remotes.json file.
	remotesFilename := filepath.Join(conanHome, "remotes.json")
	// Verify that the remotes.json file exists before proceeding.
	if _, err := os.Stat(remotesFilename); err != nil {
		return "", "", "", fmt.Errorf("Can not find remotes file: %s", remotesFilename)
	}
	// Define the path for the backup file.
	backupFileName := filepath.Join(conanHome, "remotes_backup.json")
	// If force is not enabled, check if a backup already exists to prevent overwriting.
	if !force {
		if _, err := os.Stat(backupFileName); err == nil {
			return "", "", "", fmt.Errorf("Backup file already exists: %s", backupFileName)
		}
	}
	// Remove normalized duplicate URLs before generating temporary remote names.
	uniqueRemotes := removeDuplicateAndNormalizeRemoteURLs(remotes)

	// Generate and validate temporary remote names before modifying remotes.json.
	ConanLog("Starting temporary remote name generation.\n")
	tempRemoteNames, err := generateTemporaryRemoteNames(uniqueRemotes)
	if err != nil {
		ConanLogError("Failed to generate temporary remote names: %v\n", err)
		return "", "", "", err
	}
	ConanLog("Successfully generated temporary remote names.\n")

	// Create a backup of the current remotes.json file.
	if err := remotesUtilityCopyFileFunc(remotesFilename, backupFileName); err != nil {
		return "", "", "", fmt.Errorf("Failed to create backup file %s: %v", backupFileName, err)
	}
	// Define a temporary file name for writing the new remotes configuration.
	remotesFilenameSlt := filepath.Join(conanHome, "remotes.slt.copy.json")

	// Prepare the data for the new remotes from the input slice.
	remotesData := []TempRemoteData{}
	for index, remote := range uniqueRemotes {
		// Append the new remote data to the slice.
		remotesData = append(remotesData, TempRemoteData{
			Name:      tempRemoteNames[index],
			URL:       remote,
			VerifySsl: true,
		})
	}

	// Marshal the remotes data into a formatted JSON byte slice.
	wrapper := RemotesWrapper{Remotes: remotesData}
	jsonData, err := remotesUtilityJsonMarshalFunc(wrapper, "", "  ")
	if err != nil {
		return "", "", "", fmt.Errorf("failed to marshal remotes data: %v", err)
	}

	// Write the new JSON data to the temporary file.
	if err := remotesUtilityWriteFileFunc(remotesFilenameSlt, jsonData, 0644); err != nil {
		os.Remove(remotesFilenameSlt)
		return "", "", "", fmt.Errorf("failed to write remotes file %s: %v", remotesFilenameSlt, err)
	}

	// Atomically replace the original remotes.json with the new one by renaming the temporary file.
	if err := remotesUtilityRenameFunc(remotesFilenameSlt, remotesFilename); err != nil {
		return "", "", "", fmt.Errorf("failed to rename remotes file %s to %s: %v", remotesFilenameSlt, remotesFilename, err)
	}

	// Return the paths to the original and backup files on success.
	return remotesFilename, backupFileName, string(jsonData), nil
}

func restoreRemotes(remotesFilename, backupFileName string) error {
	if remotesFilename == "" {
		conanHome := GetConanHomeDir()
		remotesFilename = filepath.Join(conanHome, "remotes.json")
		if _, err := os.Stat(remotesFilename); err != nil {
			return fmt.Errorf("Can not find remotes file: %s", remotesFilename)
		}
	}
	if _, err := os.Stat(remotesFilename); err != nil {
		return fmt.Errorf("Remotes file does not exist: %s", remotesFilename)
	}
	if _, err := os.Stat(backupFileName); err != nil {
		return fmt.Errorf("Backup file does not exist: %s", backupFileName)
	}
	return os.Rename(backupFileName, remotesFilename)
}

func checkAndRestoreRemotesFromBackup() error {
	conanHome := GetConanHomeDir()
	remotesFilename := filepath.Join(conanHome, "remotes.json")
	backupFileName := filepath.Join(conanHome, "remotes_backup.json")
	if _, err := os.Stat(backupFileName); err == nil {
		ConanLog("Backup file %s exists, restoring from ", backupFileName)
		return os.Rename(backupFileName, remotesFilename)
	}
	return nil
}

/*
SetRemotes temporarily configures remotes for Conan command execution. Two scenarios:
- If remote URLs are provided, replace them in primary remotes.json.
- If remote files are provided, merge them into primary remotes.json.

@param tempRemoteUrls []string with temporary remote URLs to replace in primary remotes.json
@param remoteFiles []string with remote files to merge into primary remotes.json
@param remotesFileName *string with remotes filename
@param remotesBackupFilename *string with remotes backup filename
@param modifiedRemotesJsonStr *string with modified remotes JSON string
@param userRemotesMerged *bool with user remotes merged
@return error if any
*/
func SetRemotes(tempRemoteUrls []string, remoteFiles []string, remotesFileName *string, remotesBackupFilename *string, modifiedRemotesJsonStr *string, userRemotesMerged *bool) error {
	ConanLog("SetRemotes: \ntempRemoteUrls: %+v \nremoteFiles: %+v\nremotesFileName: %s \nremotesBackupFilename: %s\nremotesJsonStr: %s\nuserRemotesMerged: %v\n", tempRemoteUrls, remoteFiles, *remotesFileName, *remotesBackupFilename, *modifiedRemotesJsonStr, *userRemotesMerged)
	if len(tempRemoteUrls) > 0 {
		var err error
		*remotesFileName, *remotesBackupFilename, *modifiedRemotesJsonStr, err = replaceRemotes(true, tempRemoteUrls)
		if err != nil {
			return fmt.Errorf("error remotes update: %w", err)
		}
		ConanLog("Temporarily replaced remotes.json files with temporary remotes.\nContent: %s\n", *modifiedRemotesJsonStr)
	} else {
		var err error
		// Merge remotes.json files before executing the command.
		*modifiedRemotesJsonStr, err = mergeRemotesJsonFromFiles(remoteFiles)
		if err != nil {
			return fmt.Errorf("failed to merge files '%s' and '%s'. Reason: %v",
				USER_REMOTES_JSON_FILENAME, SLT_REMOTES_JSON_FILENAME, err)
		}
		*userRemotesMerged = true
		ConanLog("Temporarily merged remotes.json files.\nContent: %s\n", *modifiedRemotesJsonStr)
	}
	return nil
}

/*
UnsetRemotes reverses SetRemotes. If remotes were replaced, it restores the
backup; if remotes were merged, it restores the original remotes.json content.

@param remotesFileName *string with remotes filename
@param remotesBackupFilename *string with remotes backup filename
@param userRemotesMerged *bool with user remotes merged
@return error if any
*/
func UnsetRemotes(remotesFileName *string, remotesBackupFilename *string, userRemotesMerged *bool) error {
	ConanLog("UnsetRemotes: \nremotesFileName: %s\nremotesBackupFilename: %s\nuserRemotesMerged: %v\n", *remotesFileName, *remotesBackupFilename, *userRemotesMerged)
	if *remotesBackupFilename != "" && *remotesFileName != "" {
		// Remove temporary remotes by restoring the backup.
		if err := restoreRemotes(*remotesFileName, *remotesBackupFilename); err != nil {
			return fmt.Errorf("error restoring remotes: %w", err)
		}
	}

	if *userRemotesMerged {
		ConanLog("Restore remotes.json back to original content.\n")
		if err := restoreRemotesJsonFileContent(); err != nil {
			return fmt.Errorf("failed to restore remotes.json.\nReason: %v", err)
		}
	}
	return nil
}

const USER_REMOTES_JSON_FILENAME string = "remotes.json"
const SLT_REMOTES_JSON_FILENAME string = "slt-remotes.json"
const ERR_MSG_REMOTES_UTIL_MERGE_JSON_FAIL string = `failed to convert merged remotes to json string. 
Combined remotes: %v
Failure: %v`
const ERR_MSG_REMOTES_JSON_READ_FAIL string = `failed to read contents from remotes file. 
File: %s
Failure: %v`
const ERR_MSG_REMOTES_JSON_NOT_EXIST string = `%v 
Execute command 'slt update --self' to install missing remotes file. Then try again.
Remote File: %s`
const ERR_MSG_REMOTES_JSON_WRITE_FAIL string = `failed to write contents to remotes file. 
Remote File: %s
Failure: %v
Content: %v`

// function pointers to real functions
var (
	remotesUtilOsWriteFileFunc        = os.WriteFile
	remotesUtilOsReadFileFunc         = os.ReadFile
	remotesUtilOsStatFunc             = os.Stat
	remotesUtilJsonMarshallIndentFunc = json.MarshalIndent
	remotesUtilGetRemotesPathFunc     = getRemotesJsonFilePath
	remotesUtilLoadRemotesFunc        = loadRemotesFromJsonFile
	remotesUtilGetConanHomeDirFunc    = func() (string, error) { return GetConanHomeDir(), nil }
	remotesUtilWriteRemotesFileFunc   = writeRemotesJsonToFile
)

/*
Merge remotes json files together for conan command execution

@return on success, string with contents of merged remotes.json
files and nil for error; on failure, empty string for remotes JSON
and cause for error
*/
func mergeRemotesJson() (string, error) {
	return mergeRemotesJsonFromFiles(nil)
}

func mergeRemotesJsonFromFiles(files []string) (string, error) {
	// for loading user remotes
	var userRemotesArr *ConanRemoteJson
	var userRemotesJsonFilePath string
	var userRemotesErr error

	// for loading slt remotes
	var sltRemotesArr *ConanRemoteJson
	var sltRemotesJsonFilePath string
	var sltRemotesErr error

	// load remotes using threads/goroutines
	var wgMergeRemotesJson sync.WaitGroup
	loadSltRemotesFromFiles := len(files) > 0
	if loadSltRemotesFromFiles {
		wgMergeRemotesJson.Add(1)
	} else {
		wgMergeRemotesJson.Add(2)
	}

	// thread for loading user remotes
	go func() {
		defer wgMergeRemotesJson.Done()

		userRemotesArr, userRemotesJsonFilePath, userRemotesErr = loadRemotes(USER_REMOTES_JSON_FILENAME, true)
	}()

	if loadSltRemotesFromFiles {
		sltRemotesArr, sltRemotesErr = loadAndMergeRemoteFiles(files)
		sltRemotesJsonFilePath = "remote-files"
	} else {
		// thread for loading slt remotes
		go func() {
			defer wgMergeRemotesJson.Done()

			sltRemotesArr, sltRemotesJsonFilePath, sltRemotesErr = loadRemotes(SLT_REMOTES_JSON_FILENAME, false)
		}()
	}

	// block until all remotes loaded
	wgMergeRemotesJson.Wait()

	// check for errors while loading remotes
	if userRemotesErr != nil {
		return "", userRemotesErr
	}

	if sltRemotesErr != nil {
		ConanLog("Warning! Failed to load '%s'. Only remotes from '%s' will be used for executing command. Error: %v",
			SLT_REMOTES_JSON_FILENAME, USER_REMOTES_JSON_FILENAME, sltRemotesErr)
		sltRemotesArr = &ConanRemoteJson{}
	}

	// merge remotes into combined remotes json
	mergedRemotesJsonStr, mergedRemotesJsonErr := combineRemotes(userRemotesArr, sltRemotesArr)
	if mergedRemotesJsonErr != nil {
		return "", mergedRemotesJsonErr
	}

	// overwrite user remotes.json with merged remotes json
	if err := remotesUtilWriteRemotesFileFunc(userRemotesJsonFilePath, mergedRemotesJsonStr); err != nil {
		return "", err
	}

	// log success status
	userRemotesFilename := filepath.Base(userRemotesJsonFilePath)
	sltRemotesFilename := filepath.Base(sltRemotesJsonFilePath)
	ConanLog("Success! Temporarily merged remote file '%s' with '%s' into '%s'. Merged Content:\n'%s'\n",
		sltRemotesFilename, userRemotesFilename, userRemotesFilename, mergedRemotesJsonStr)

	// return original content of user remotes.json
	return mergedRemotesJsonStr, nil
}

func mergeRemotesJsonWithSltRemotes(sltRemotesArr *ConanRemoteJson) (string, error) {
	userRemotesArr, userRemotesJsonFilePath, userRemotesErr := loadRemotes(USER_REMOTES_JSON_FILENAME, true)
	if userRemotesErr != nil {
		return "", userRemotesErr
	}
	if sltRemotesArr == nil {
		sltRemotesArr = &ConanRemoteJson{}
	}
	mergedRemotesJsonStr, mergedRemotesJsonErr := combineRemotes(userRemotesArr, sltRemotesArr)
	if mergedRemotesJsonErr != nil {
		return "", mergedRemotesJsonErr
	}
	if err := remotesUtilWriteRemotesFileFunc(userRemotesJsonFilePath, mergedRemotesJsonStr); err != nil {
		return "", err
	}
	ConanLog("Success! Temporarily merged supplied SLT remotes with '%s'. Merged Content:\n'%s'\n",
		filepath.Base(userRemotesJsonFilePath), mergedRemotesJsonStr)
	return mergedRemotesJsonStr, nil
}

func firstRemoteFilesArg(remoteFiles [][]string) []string {
	if len(remoteFiles) == 0 {
		return nil
	}
	return remoteFiles[0]
}

func loadAndMergeRemoteFiles(paths []string) (*ConanRemoteJson, error) {
	merged := ConanRemoteJson{}
	seenURLs := map[string]struct{}{}
	namesToURL := map[string]string{}
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		if _, err := remotesUtilOsStatFunc(path); err != nil {
			ConanLog("remote file %s is not readable, skipping: %v", path, err)
			continue
		}
		remotes, err := remotesUtilLoadRemotesFunc(path)
		if err != nil {
			return nil, fmt.Errorf("failed to load remote file %s: %w", path, err)
		}
		for _, remote := range *remotes {
			normalizedURL := normalizeRemoteURL(remote.Url)
			if normalizedURL == "" {
				continue
			}
			if previousURL, exists := namesToURL[remote.Name]; exists && previousURL != normalizedURL {
				return nil, fmt.Errorf("remote name %q maps to multiple URLs: %s and %s", remote.Name, previousURL, normalizedURL)
			}
			namesToURL[remote.Name] = normalizedURL
			if _, ok := seenURLs[normalizedURL]; ok {
				continue
			}
			seenURLs[normalizedURL] = struct{}{}
			merged = append(merged, remote)
		}
	}
	return &merged, nil
}

// normalizeRemoteURL trims whitespace, lowercases scheme/host, and strips
// trailing path slashes so equivalent remotes dedupe consistently.
func normalizeRemoteURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String()
}

/*
Load remotes json from file into JSON objects

@param remotesFilename name of remotes json file; see getRemotesJsonFilePath() for details
@param isStoreContent true to store remotes json file content temporarily; false otherwise
@return triple of pointer to array of remotes JSON object, absolute remotes json file path
and error; on success, pointer to array of remotes JSON object, absolute remotes json file
path and nil for error; on failure, nil pointer for array,
*/
func loadRemotes(remotesFilename string, isStoreContent bool) (*ConanRemoteJson, string, error) {
	ConanLog("Load remotes from '%s'\n", remotesFilename)

	// get path to remotes json file
	jsonFilePath, err := remotesUtilGetRemotesPathFunc(remotesFilename)
	if err != nil {
		return nil, "", fmt.Errorf("failed to find file '%s'. Reason: %v", remotesFilename, err)
	}

	// load remotes as JSON objects
	remotesArr, parseRemotesErr := remotesUtilLoadRemotesFunc(jsonFilePath)
	if parseRemotesErr != nil {
		return nil, "", fmt.Errorf("failed to parse json contents. File: %s\nReason: %v", jsonFilePath, parseRemotesErr)
	}

	// store remotes json content for later use
	if isStoreContent {
		// load remotes json content
		jsonFileContent, jsonFileContentErr := remotesUtilOsReadFileFunc(jsonFilePath)
		if jsonFileContentErr != nil {
			return nil, "", fmt.Errorf("failed to read contents from user remotes.json. Reason: %v", jsonFileContentErr)
		}
		// store in global var
		setRemotesJsonContent(string(jsonFileContent))
	}

	return remotesArr, jsonFilePath, nil
}

/*
Get path to remotes json file.
@param filename - name of remotes json file
@return pair of string & error; on success, string is path set to
the current Conan home directory and nil for error; on failure, empty
string for path and error with cause for failure
*/
func getRemotesJsonFilePath(filename string) (string, error) {
	conanHomeDir, err := remotesUtilGetConanHomeDirFunc()
	if err != nil {
		return "", err
	}
	path := filepath.Join(conanHomeDir, filename)

	// confirm file exists
	_, fileInfoErr := remotesUtilOsStatFunc(path)
	if fileInfoErr != nil {
		return "", fmt.Errorf(ERR_MSG_REMOTES_JSON_NOT_EXIST, fileInfoErr, path)
	}

	ConanLog("Resolved remotes JSON file path: %s\n", path)
	return path, nil

}

/*
Load remotes from json file into json objects

@param jsonFilePath string with path to remotes json file
@return pair of pointer to array of JSON objects & error; on success,
pointer to array of JSON Objects and nil for error; on failure, nil
pointer and error with cause for failure
*/
func loadRemotesFromJsonFile(jsonFilePath string) (*ConanRemoteJson, error) {

	// get content from remotes json file
	jsonFileContent, jsonFileContentErr := remotesUtilOsReadFileFunc(jsonFilePath)
	if jsonFileContentErr != nil {
		return nil, fmt.Errorf(ERR_MSG_REMOTES_JSON_READ_FAIL, jsonFilePath, jsonFileContentErr)
	}
	jsonFileContentStr := string(jsonFileContent)

	// find indices of JSON array containing remotes data from JSON string
	jsonArrStartIndex := strings.Index(jsonFileContentStr, "[")
	jsonArrEndIndex := strings.LastIndex(jsonFileContentStr, "]")

	// check indices for validity
	isValidStartIndex := jsonArrStartIndex >= 0 && jsonArrStartIndex < len(jsonFileContentStr)
	isValidEndIndex := jsonArrEndIndex > jsonArrStartIndex && jsonArrEndIndex < len(jsonFileContentStr)

	// manually extract string with JSON array containing remotes data from JSON string
	jsonFileContentStrArr := ""
	if isValidStartIndex && isValidEndIndex {
		//if jsonArrStartIndex >= 0 && jsonArrStartIndex < len(jsonFileContentStr) &&
		//	jsonArrEndIndex > jsonArrStartIndex && jsonArrEndIndex < len(jsonFileContentStr) {
		jsonFileContentStrArr = jsonFileContentStr[jsonArrStartIndex : jsonArrEndIndex+1]

	}

	//convert JSON array containing remotes data to array of JSON objects
	userRemotesArr, parseUserRemotesErr := ParseRemotesJson(jsonFileContentStrArr)

	return userRemotesArr, parseUserRemotesErr

}

/*
Combine remotes from various remotes files into single remotes JSON.

NB: 1) SLT remotes will be after user remotes in JSON. 2) user remotes
that are duplicates in SLT remotes will be excluded.

@param userRemotesArr array with user remotes, i.e. internal conan remotes
@param sltRemotesArr array with slt remotes, i.e. public conan remotes
@return string & error pair: on success, string is remotes JSON containing
SLT remotes followed by user remotes and nil for error; on failure, empty
string and error with cause for failure
*/
func combineRemotes(userRemotesArr, sltRemotesArr *ConanRemoteJson) (string, error) {
	if userRemotesArr == nil {
		return "", errors.New("no user remotes provided")
	}
	if sltRemotesArr == nil {
		return "", errors.New("no slt remotes provided")
	}

	// identify non-duplicate slt remotes
	addSltRemoteIndices := make([]int, 0)
	for index, sltRemote := range *sltRemotesArr {
		// find matching remote by URL
		found := -1
		for _, userRemote := range *userRemotesArr {
			if sltRemote.Url == userRemote.Url {
				found = index
				break
			}
		}
		if found == -1 {
			// track non-duplicate remotes
			addSltRemoteIndices = append(addSltRemoteIndices, index)
		}
	}
	var allRemotes ConanRemoteJson
	// aggreate remotes: user remotes followed by slt remotes, in order specified
	allRemotes = append(allRemotes, *userRemotesArr...)
	for index := 0; index < len(addSltRemoteIndices); index++ {
		allRemotes = append(allRemotes, (*sltRemotesArr)[addSltRemoteIndices[index]])
	}

	allRemotesJson, allRemotesJsonErr := remotesUtilJsonMarshallIndentFunc(&allRemotes, "", "  ")
	if allRemotesJsonErr != nil {
		return "", fmt.Errorf(ERR_MSG_REMOTES_UTIL_MERGE_JSON_FAIL, allRemotes, allRemotesJsonErr)
	}
	// create content with merged remotes to update remotes.json
	mergedRemotesJsonStr := fmt.Sprintf(`{  
  "remotes": %s
}`, string(allRemotesJson))
	ConanLog("Merged remotes JSON:\n%s\n", mergedRemotesJsonStr)

	return mergedRemotesJsonStr, nil

}

/*
Write JSON content to specified remotes file
@return on success, nil for error; on failure, error with cause for
write failure
*/
func writeRemotesJsonToFile(remotesJsonFilePath, remotesJsonContent string) error {

	remotesJsonWriteFileErr := remotesUtilOsWriteFileFunc(remotesJsonFilePath, []byte(remotesJsonContent), 0775)

	if remotesJsonWriteFileErr != nil {
		return fmt.Errorf(ERR_MSG_REMOTES_JSON_WRITE_FAIL, remotesJsonFilePath, remotesJsonWriteFileErr, remotesJsonContent)
	}

	return nil
}

/*
Restore remotes.json content to state before conan command execution
@return on success, nil for error; on failure, error with cause for
failure
*/
func restoreRemotesJsonFileContent() error {
	var err error
	targetJsonFile, err := getRemotesJsonFilePath(USER_REMOTES_JSON_FILENAME)
	if err != nil {
		return fmt.Errorf("failed to get path to '%s' file. Error: %v", USER_REMOTES_JSON_FILENAME, err)
	}
	targetJsonFileContent := getRemotesJsonContent()
	defer setRemotesJsonContent("")

	if err := remotesUtilWriteRemotesFileFunc(targetJsonFile, targetJsonFileContent); err != nil {
		return fmt.Errorf("failed to restore remotes content. Reason: %v\nFile Path: %s\nFile Content: '%s'\n",
			err, targetJsonFile, targetJsonFileContent)
	}

	ConanLog("Success! Restored Remotes JSON:\nFilePath:'%s'\nContent: '%s'\n", targetJsonFile, targetJsonFileContent)

	return nil
}

var remotesJsonContent string = ""

/*
Store remotes JSON string.
@param remotes JSON string
*/
func setRemotesJsonContent(content string) {
	remotesJsonContent = content
}

/*
Return stored remotes JSON content
@return stored remotes JSON; empty string if not set
*/
func getRemotesJsonContent() string {
	return remotesJsonContent
}

/*
Read remotes json file into JSON objects
@return pair of pointer to array of JSON objects & error; on success,
pointer to array of JSON Objects and nil for error; on failure, nil
pointer and error with cause for failure
*/
func readRemotesJson() (*ConanRemoteJson, error) {
	jsonFilePath, err := getRemotesJsonFilePath(USER_REMOTES_JSON_FILENAME)
	if err != nil {
		return nil, fmt.Errorf("failed to find %s. Reason: %v", USER_REMOTES_JSON_FILENAME, err)
	}

	conanRemotesData, parseErr := loadRemotesFromJsonFile(jsonFilePath)
	if parseErr != nil {
		return nil, fmt.Errorf("failed to parse %s. Reason: %v", USER_REMOTES_JSON_FILENAME, parseErr)
	}

	return conanRemotesData, nil
}

// ============== GENERATE TEMP REMOTE NAMES ============
/*
*
generateTemporaryRemoteNames validates remote URLs and creates unique readable Conan remote names.

Temp Remote Name Formats (https://hostname/path1/path2/basename):
basename
basename_hostname
basename_hostname_<sanitized-parent-path>
basename_hostname_<sanitized-parent-path>_<short-hash>

Examples of Temp Remote Names:
---Basename---
https://repos.silabs.net/api/conan/silabs-conan-production -> silabs-conan-production

---basename_hostname---
https://public.silabs.net/artifactory/api/silabs-conan-production -> silabs-conan-production_public-silabs-net
https://internal.silabs.net/artifactory/api/silabs-conan-production -> silabs-conan-production_internal-silabs-net

---basename_hostname_<sanitized-parent-path>---
https://silabs.net/artifactory/api/prod/silabs-conan-production -> silabs-conan-production_silabs-net_prod
https://silabs.net/artifactory/api/staging/silabs-conan-production -> silabs-conan-production_silabs-net_staging

@param remotes []string with remote URLs in their requested precedence order
@return pair of generated remote names and error; on success the error is nil
*/
func generateTemporaryRemoteNames(remotes []string) ([]string, error) {
	ConanLog("Generating temporary remote names for %d remotes.\n", len(remotes))
	sources := make([]temporaryRemoteNameSource, len(remotes))
	seenURLs := make(map[string]struct{}, len(remotes))
	hostnameCounts := make(map[string]int, len(remotes))

	// Validate and normalize every URL before creating or replacing any remotes file.
	for index, remote := range remotes {
		// Parse & validate remote URL
		// Example: https://silabs.net/Conan/Bluetooth%20Mesh/Sdks/ -> https://silabs.net/conan/bluetooth%20mesh/sdks
		normalizedURL, parsedURL, err := normalizeTemporaryRemoteURL(remote)
		if err != nil {
			return nil, err
		}
		// Report duplicates
		if _, exists := seenURLs[normalizedURL]; exists {
			err := fmt.Errorf("duplicate normalized remote URL %q", parsedURL.String())
			ConanLogError("Temporary remote name generation failed: %v\n", err)
			return nil, err
		}
		seenURLs[normalizedURL] = struct{}{}
		hostname := parsedURL.Hostname()
		hostnameCounts[hostname]++
		sources[index] = temporaryRemoteNameSource{
			normalizedURL:  normalizedURL,
			hostname:       hostname,
			parentSegments: temporaryRemotePathSegments(parsedURL), //e.g. bluetooth%20mesh -> bluetooth-mesh
		}
	}

	// Derive each basename after hostname counts are known for fallback handling
	// Example: https://silabs.net/artifactory/api/silabs-conan-production -> basename: silabs-conan-production, parentSegments: [artifactory, api]
	for index := range sources {
		pathSegments := sources[index].parentSegments
		if len(pathSegments) > 0 {
			sources[index].basename = pathSegments[len(pathSegments)-1]
			sources[index].parentSegments = pathSegments[:len(pathSegments)-1]
		}
		// Basename fallback when hostname is unique, use hostname as basename, e.g. https://unique.silabs.net/ -> unique.silabs.net
		if sources[index].basename == "" && hostnameCounts[sources[index].hostname] == 1 {
			sources[index].basename = sanitizeTemporaryRemoteNameComponent(sources[index].hostname)
			//ConanLog("Using a unique hostname as the temporary remote basename.\n")
		}
		// Basename fallback when hostname is not unique, use 'remote'
		if sources[index].basename == "" {
			sources[index].basename = "remote"
			//ConanLog("Using the temporary remote basename fallback.\n")
		}
	}

	// Group sources that must use parent paths to distinguish the same basename and hostname
	// Example: groupKey is sdksNULsilabs.net for https://silabs.net/public/sdks & https://silabs.net/restrictedAccess/sdks
	groupIndicesByKey := make(map[string][]int, len(sources))
	for index, source := range sources {
		groupKey := source.basename + "\x00" + source.hostname
		groupIndicesByKey[groupKey] = append(groupIndicesByKey[groupKey], index)
	}

	// Build unique temp remote name
	names := make([]string, len(sources))
	usedNames := make(map[string]struct{}, len(sources))
	for index, source := range sources {
		groupIndices := groupIndicesByKey[source.basename+"\x00"+source.hostname]
		sanitizedHostname := sanitizeTemporaryRemoteNameComponent(source.hostname) //e.g. conan.silabs.net -> conan-silabs-net
		candidate := source.basename

		// Use a parent-path candidate for every source in a same-hostname basename collision group.
		// Example: https://silabs.net/public/sdks -> sdks_silabs-net_public
		// https://silabs.net/restrictedAccess/sdks -> sdks_silabs-net_restrictedaccess
		if len(groupIndices) > 1 {
			parentPath := minimalTemporaryRemoteParentPath(index, groupIndices, sources)
			candidate = source.basename + "_" + sanitizedHostname
			if parentPath != "" {
				candidate += "_" + parentPath
			}
		} else if _, exists := usedNames[candidate]; exists {
			// Add the hostname when another remote already uses the basename.
			candidate = source.basename + "_" + sanitizedHostname
		}

		// Temp Remote name still not unique, so add a stable hash only if the readable candidate still collides.
		if _, exists := usedNames[candidate]; exists {
			urlHash := fmt.Sprintf("%x", sha256.Sum256([]byte(source.normalizedURL)))[:8]
			candidate += "_" + urlHash
			//ConanLog("Added a stable hash to a temporary remote name candidate.\n")
		}
		// Fail when unique temp remote name not successfully generated
		if _, exists := usedNames[candidate]; exists {
			err := fmt.Errorf("unable to allocate a unique temporary remote name for URL %q", source.normalizedURL)
			//ConanLogError("Temporary remote name generation failed: %v\n", err)
			return nil, err
		}

		// Record the selected name so later remotes can deterministically avoid it.
		usedNames[candidate] = struct{}{}
		names[index] = candidate
		ConanLog("Allocated Temporary Remote Name: %s\n\tNormalized URL: %s\n", candidate, source.normalizedURL)
	}
	ConanLog("Generated %d temporary remote names.\n", len(names))

	return names, nil
}

/*
Storage of remote URL data for generating temp remote name
*/
type temporaryRemoteNameSource struct {
	normalizedURL  string
	hostname       string
	basename       string
	parentSegments []string
}

/*
*
normalizeTemporaryRemoteURL validates and normalizes a URL used to create a temporary Conan remote name.

@param rawURL string with the remote URL to normalize
@return triple of normalized URL, parsed URL, and error; on success the error is nil
*/
func normalizeTemporaryRemoteURL(rawURL string) (string, *url.URL, error) {
	// Trim whitespace before validating the supplied remote URL.
	trimmedURL := strings.TrimSpace(rawURL)
	if trimmedURL == "" {
		err := errors.New("remote URL is empty")
		ConanLogError("Temporary remote name generation failed: %v\n", err)
		return "", nil, err
	}

	// Parse the URL and require an absolute remote endpoint.
	parsedURL, err := url.Parse(trimmedURL)
	if err != nil {
		ConanLogError("Temporary remote name generation failed to parse URL: %v\n", err)
		return "", nil, fmt.Errorf("invalid remote URL: %w", err)
	}
	// Confirm scheme and hostname are set
	if parsedURL.Scheme == "" || parsedURL.Hostname() == "" {
		err := errors.New("remote URL must include a scheme and hostname")
		ConanLogError("Temporary remote name generation failed: %v\n", err)
		return "", nil, err
	}

	// Normalize equivalent URL components before comparisons and hash generation.
	parsedURL.Scheme = strings.ToLower(parsedURL.Scheme)
	parsedURL.Host = strings.ToLower(parsedURL.Host)
	parsedURL.Path = strings.TrimRight(parsedURL.Path, "/")
	parsedURL.RawPath = ""
	parsedURL.Fragment = ""
	//ConanLog("Normalized temporary remote URL for rawURL %s.\n", rawURL)

	return parsedURL.String(), parsedURL, nil
}

/*
*
sanitizeTemporaryRemoteNameComponent converts text to Conan-safe remote-name characters.

@param value string with a URL-derived name component
@return string containing only ASCII letters, digits, underscores, and hyphens
*/
func sanitizeTemporaryRemoteNameComponent(value string) string {
	// Replace each unsafe character run between usable characters with one hyphen, conan.silabs.net -> conan-silabs-net.
	var sanitized strings.Builder
	needsSeparator := false
	// Iterate over each character in the value
	for _, character := range value {
		isSafe := character >= 'A' && character <= 'Z' ||
			character >= 'a' && character <= 'z' ||
			character >= '0' && character <= '9' ||
			character == '_' || character == '-'
		if !isSafe {
			needsSeparator = sanitized.Len() > 0
			continue
		}
		if needsSeparator && sanitized.Len() > 0 {
			sanitized.WriteByte('-')
		}
		sanitized.WriteRune(character)
		needsSeparator = false
	}
	//ConanLog("Sanitized a temporary remote name component. Original: %s, Sanitized: %s\n", value, sanitized.String())

	return sanitized.String()
}

/*
*
temporaryRemotePathSegments returns sanitized non-empty path segments from a normalized URL.

@param parsedURL *url.URL with a validated and normalized remote URL
@return []string with sanitized path segments ordered from root to leaf
*/
func temporaryRemotePathSegments(parsedURL *url.URL) []string {
	// Split the normalized path and retain only usable Conan-name components, e.g. https://conan.silabs.net/Bluetooth%20Mesh/ -> [silabs, net]
	pathSegments := strings.Split(strings.Trim(parsedURL.EscapedPath(), "/"), "/")
	sanitizedSegments := make([]string, 0, len(pathSegments))
	for _, pathSegment := range pathSegments {
		// Decode the path segment, e.g. Bluetooth%20Mesh -> Bluetooth Mesh
		decodedSegment, err := url.PathUnescape(pathSegment)
		if err != nil {
			ConanLogError("Temporary remote name generation failed to decode a path segment: %v\n", err)
			continue
		}
		// Sanitize the path segment, e.g. Bluetooth Mesh -> bluetooth-mesh
		if sanitizedSegment := sanitizeTemporaryRemoteNameComponent(decodedSegment); sanitizedSegment != "" {
			sanitizedSegments = append(sanitizedSegments, sanitizedSegment)
		}
	}
	//ConanLog("Collected %d temporary remote path segments.\n", len(sanitizedSegments))

	return sanitizedSegments
}

/*
*
minimalTemporaryRemoteParentPath returns the shortest parent-path suffix unique within a collision group.
Example:
https://repos.silabs.net/conan/public/sdks -> public
https://repos.silabs.net/conan/restrictedAccess/public/sdks -> restrictedAccess_public

@param sourceIndex int with the source whose parent path is required
@param groupIndices []int with sources sharing a basename and hostname
@param sources []temporaryRemoteNameSource with normalized URL naming data
@return string with the minimal unique sanitized parent-path suffix, or an empty string if none exists
*/
func minimalTemporaryRemoteParentPath(sourceIndex int, groupIndices []int, sources []temporaryRemoteNameSource) string {
	// Consider progressively longer suffixes of the source's parent path.
	parentSegments := sources[sourceIndex].parentSegments
	for segmentCount := 1; segmentCount <= len(parentSegments); segmentCount++ {
		candidate := strings.Join(parentSegments[len(parentSegments)-segmentCount:], "_")
		isUnique := true

		// Compare the candidate against every other source in the collision group.
		for _, otherIndex := range groupIndices {
			if otherIndex == sourceIndex {
				continue
			}
			otherSegments := sources[otherIndex].parentSegments
			if len(otherSegments) < segmentCount {
				continue
			}
			otherCandidate := strings.Join(otherSegments[len(otherSegments)-segmentCount:], "_")
			if candidate == otherCandidate {
				isUnique = false
				break
			}
		}
		if isUnique {
			ConanLog("Selected a minimal temporary remote parent-path suffix.\n")
			return candidate
		}
	}
	ConanLog("No unique temporary remote parent-path suffix is available.\n")

	return ""
}
