/*******************************************************************************
 * @file
 * @brief Loading, merging, and path resolution of project .slconf files.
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

// Package commands contains logic to prepare the .slconf file.
//
package commands

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"slt/slt_libs/util"
	"strings"

	gotoml "github.com/pelletier/go-toml/v2"
)

type slConfComments map[string]string
type slConfData map[string]any

// Returns a set of all unique paths in the slConfData. If the data is nil or empty,
// an empty set is returned. The returned set is itself never nil.
// The returned paths may still be a mix of absolute and relative paths. It is up to the caller to root
// them all under a common base path for path comparison purposes.
// There is no guarantee that the paths returned by this are 'paths' or just strings that looked like paths.
// Because this search cannot possbly be aware of every context of every external tool, it has to be permissive.
// As such, algorithms should expect that whilst this WILL contain _every_ path, it may also contain things that
// aren't paths.
// Finally, to ensure true path uniqueness, this cleans the paths to lexically remove redundant path elements.
func (slconf *slConfData) allProbablePaths() map[string]struct{} {
	paths := make(map[string]struct{})
	traverseTomlAndDo(*slconf, func(v any) any {
		if str, ok := v.(string); ok {
			// it would normally make sense to ask if this is supposed to be a path in the first place,
			// but even a single word like
			// apple 'might' be a relative path. Because we are context-free searching unstructured .slconf data, we
			// need to be very permissive about what we think are paths.
			paths[filepath.Clean(str)] = struct{}{}
		}
		return nil
	})
	return paths
}

// returns a new slConfData where all 'include' keys have been followed (if relative, based on the
// passed confHome) and those slconf files also parsed, and finally all maps merged where included files
// take precedence according to the standard SLT Config merge rules. If there are issues parsing any of the
// included files, this returns an error and an empty conf data object.
// it is an error to call this on 'nil' types
func (slconf *slConfData) resolveInclusions(confHome string, system util.SystemAPI) (slConfData, error) {
	if slconf == nil {
		return nil, errors.New("cannot resolve inclusions on nil configuration data -- likely earlier unhandled error")
	}

	merged := mergeMaps(nil, *slconf)

	// first, if confHome is a file, go up one level to turn it into a directory
	if strings.HasSuffix(confHome, ".slconf") {
		confHome = filepath.Dir(confHome)
	}

	includedData, exists := (*slconf)["include"]
	// no includes mean the original data is just fine -- but as part of our contract we say we
	// return a new map, so make sure we do that
	if !exists {
		return merged, nil
	}

	// the include data is not necessarily a type of []string, but a type of []any that happens to include strings.
	// there is quite a difference.
	includeSlice, ok := includedData.([]any)
	if !ok {
		return nil, fmt.Errorf(".slconf at %s has include entry that isn't even an array (got %v of type %T)",
			confHome, includedData, includedData)
	}
	includeStringSlice := make([]string, len(includeSlice))
	for i, v := range includeSlice {
		if str, ok := v.(string); ok {
			includeStringSlice[i] = str
		} else {
			return nil, fmt.Errorf(".slconf at %s has include entry that isn't an actual string array (got %v of type %T)",
				confHome, includedData, includedData)
		}
	}

	for _, includePath := range includeStringSlice {
		// only join if the include path is relative
		includedConf := includePath
		if !filepath.IsAbs(includePath) {
			includedConf = filepath.Join(confHome, includePath)
		}

		includeData, _, err := readSlConf(includedConf, false, system)
		if err != nil {
			return nil, fmt.Errorf("error loading include file %s: %w", includePath, err)
		}
		merged = mergeMaps(merged, includeData)
	}

	// One last cleanup -- we resolved inclusions, so we don't need them anymore. Removed them from the merged
	// map
	delete(merged, "include")
	return merged, nil
}

// Reads the slconf file if it is valid. If it is not or the file does not exist, returns an error
func readSlConf(slConfFile string, isUnc bool, system util.SystemAPI) (slConfData, slConfComments, error) {
	if !system.OSIsNotExist(slConfFile) {
		data, err := system.OSReadFile(slConfFile)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to read .slconf file %s: %w", slConfFile, err)
		}
		var m1 slConfData
		err = gotoml.Unmarshal(data, &m1)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to load .slconf file at %s: %w", slConfFile, err)
		}

		comments := collectComments(data, isUnc)
		return m1, comments, nil
	} else {
		return nil, nil, fmt.Errorf(".slconf file %s does not exist", slConfFile)
	}
}

var (
	//matches comma and comment (if present) for the TOML archive item
	tomlCommRegEx = regexp.MustCompile(`^(\s*"[^"]*")(\s*)(,?)(\s*)(#?.*)$`)

	// pathRegEx matches Windows and Unix paths, with or without quotes, for comment reinsertion.
	pathRegEx = regexp.MustCompile(`['"]?(\\\?\\[A-Za-z]:\\[^'"\],\s]+|[A-Za-z]:\\[^'"\],\s]+|\/[^'"\],\s]+)['"]?`)
)

const slconfExtension = ".slconf"

// Deep copies a map based on the Sl Configuration spec -- meaning this is not a general catch-all deep copy, but rather
// one specific to the kinds of data that would appear (for instance, this won't properly deep copy pointers). It
// also assumes the keys of the map are all strings as opposed to generic comparables.
// Returns a emtpy map if passed nil.
func slconfMapDeepCopy(theOriginal map[string]any) map[string]any {
	result := make(map[string]any, len(theOriginal))
	for k, v := range theOriginal {
		if vmap, ok := v.(map[string]any); ok {
			result[k] = mergeMaps(vmap, map[string]any{}) // deep copy
		} else if vslice, ok := v.([]any); ok {
			newSlice := make([]any, len(vslice))
			copy(newSlice, vslice)
			result[k] = newSlice
		} else {
			result[k] = v
		}
	}
	return result
}

// Merges the dst and src maps. Order is important -- src takes precedence over dst. If a key'd scalar value
// appears in source, then it overtakes what appears in destination. If a key'd slice appears, src's slice will
// occur AFTER dst's slice. Finally, if a key'd map appears, this function will recurse into it with the same
// logic. Nil may be passed, and the result will just be the non nil map. If both are nil, this still creates
// and returns an empty map, NOT nil.
func mergeMaps(dst, src map[string]any) map[string]any {
	// merge logic direction won't just 'naturally' work in this case, since we would otherwise
	// be starting with an empty map. If nil is passed for dst just immediately return a deep copy of the source
	if dst == nil {
		return slconfMapDeepCopy(src)
	}

	// Start with destination as the primary (it will be the data being 'overwritten' or 'prepended' by any merge
	// logic so it must start first)
	result := slconfMapDeepCopy(dst)

	// Merge src into result
	for k, v := range src {
		// Additional maps recurse
		if vmap, ok := v.(map[string]any); ok {
			// Existing map of same key -- merge maps of the values of the keys
			if dstmap, ok := result[k].(map[string]any); ok {
				result[k] = mergeMaps(dstmap, vmap)
			} else if result[k] == nil {
				// completely new map -- this map becomes the value for the new key
				// we still run mergeMaps with nil because we want to make a copy.
				result[k] = mergeMaps(nil, vmap)
			}
		} else if vslice, ok := v.([]any); ok {
			// Slices are combined, with the destination appears appearing first.
			if dstslice, ok := result[k].([]any); ok {
				result[k] = append(dstslice, vslice...)
			} else if result[k] == nil {
				// If the destination slice doesn't exist, create it as with maps, make copies
				// not references
				newSlice := make([]any, len(vslice))
				copy(newSlice, vslice)
				result[k] = newSlice
			}
		} else {
			result[k] = v
		}
	}
	return result
}

// removeUncPrefix removes the UNC prefix from a Windows path if present.
// This is needed for compatibility with Windows file APIs and TOML output.
func removeUncPrefix(s string) string {
	trimmed := strings.TrimSpace(s)
	const uncPrefix = "\\\\?\\"
	if strings.HasPrefix(trimmed, uncPrefix) {
		return trimmed[len(uncPrefix):]
	} else {
		// Do not modify the original string if it wasn't even a path in the first place. Some slconf data might
		// actually depend on spaces not being trimmed.
		return s
	}
}

// normalizePaths recursively normalizes all strings in the structure (removes UNC prefix) and
// returns a reference to the new structure.
// Handles slConfData, map[string]any, []any, and string types.
// Used to ensure all paths in the config are in a standard format before writing TOML.
func normalizePaths(v any) any {
	return traverseTomlAndDo(v, func(value any) any {
		switch val := value.(type) {
		case string:
			// since non-paths wouldn't even have this, and thus be affected,
			// this should be safe to call on every element.
			return removeUncPrefix(val)
		default:
			return val
		}
	})
}

// Captures the specific map type, as long as it is some type of 'string/any' and traverses it.
func traverseInnerMapAnyType[T ~map[string]any](val T, apply func(any) any) {
	for k, x := range val {
		modded := traverseTomlAndDo(x, apply)
		val[k] = modded
	}
}

// Traverses a structure that is either slConfData directly, or some substructure within the data. It performs
// an operation on each relevant field (only types that are applicable to .slconf files) and if the operation returns
// an object of the same type, the field is updated in-place. The function should not otherwise directly modify
// the map. The function may choose to just return what it was passed if it is merely choosing to read and
// not modify anything for other purposes.
// this function returns the modified form of v in the event that v is passed by value. If v is a pointer,
// there is no need to assign the return of this function.
func traverseTomlAndDo(v any, apply func(any) any) any {
	switch val := v.(type) {
	// ---- Part 1: Collections
	// Each of these types is merely a container for more types. We don't modify the structure of
	// maps, only values, so the apply function is never called here. It's just passed on.
	// To avoid pointer/value confusion, the return type is always used even if it wasn't strictly necessary
	// panic: interface conversion: interface {} is commands.slConfData, not map[string]interface {} [recovered]
	// case slConfData, map[string]any:
	// 	traverseInnerMapAnyType(val.(slConfData), apply)
	case slConfData:
		traverseInnerMapAnyType(val, apply)
	case map[string]any:
		traverseInnerMapAnyType(val, apply)
	case []any:
		for i, x := range val {
			modded := traverseTomlAndDo(x, apply)
			val[i] = modded
		}
	// ---- Part 2: Actual values
	// Here we actually have pointers to some underlying value, and we seek to potentially change it with
	// the apply function.
	case string:
		return apply(val)
	}

	// Otherwise no modifications
	return v

	// TODO currently this traversal ignores non-string values
}

// valueCommentRegEx is your regular expression
var (
	// kvRegEx matches TOML key-value lines with a comment, e.g. key = "value" # comment
	kvRegEx = regexp.MustCompile(`^\s*[^=\s]+\s*=\s*"([^"]+)"\s*,?\s*#\s*(.+)$`)
	// arrRegEx matches TOML array values with a comment, e.g. "value" # comment
	arrRegEx = regexp.MustCompile(`^\s*"([^"]+)"\s*,?\s*#\s*(.+)$`)
)

// collectComments scans TOML data and collects comments for each value.
// Returns a map of value string to comment string.
// Used to preserve comments when merging and rewriting TOML files.
func collectComments(data []byte, isUnc bool) slConfComments {
	prepareCommentFunc := func(regex *regexp.Regexp, line string, commentMap slConfComments) bool {
		if m := regex.FindStringSubmatch(line); len(m) == 3 {
			val := strings.ReplaceAll(m[1], `\\`, `\`)
			// Remove UNC prefix if needed
			if isUnc {
				val = removeUncPrefix(val)
			}
			comment := m[2]
			// Warn if a duplicate key is found
			if _, exists := commentMap[val]; exists {
				log.Printf("Duplicate comment key detected: %q (existing: %q, new: %q)", val, commentMap[val], comment)
			}
			// Store the comment for this value
			commentMap[val] = comment
			return true
		}
		return false
	}

	commentMap := make(slConfComments)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	// Scan each line of the TOML data
	for scanner.Scan() {
		line := scanner.Text()
		// Try to match a key-value line with a comment
		if prepareCommentFunc(kvRegEx, line, commentMap) {
			continue
		}
		// Try to match a array-value line with a comment
		prepareCommentFunc(arrRegEx, line, commentMap)
	}
	// Return the map of value-to-comment
	return commentMap
}

// prepareSlConf merges and normalizes all relevant .slconf files for installed packages,
// collects comments, and writes the merged config to the destination directory.
// Handles UNC path normalization and error reporting.
func (context *Core) prepareSlConf(slConfDir string, destDir string, recipeFilename string,
	installedPackages []metadata.LocalPackage, installErrors *strings.Builder) error {

	// Get the UNC setting from config
	uncSetting, _ := context.util.GetConfigVal("useUnc")
	isUnc := uncSetting == "true"

	// Confirm target directory for updated SLConf file exists
	if context.system.OSIsNotExist(destDir) {
		return fmt.Errorf("non-existent target directory for updated SLConf file at %s", destDir)
	}

	// Initialize master config and comments
	masterSlConf := slConfData{}
	masterComments := slConfComments{}
	enginesSet := map[string]bool{}
	var err error

	// Iterate over all installed packages
	for _, pkg := range installedPackages {
		// Only process each installer type once
		if !enginesSet[pkg.InstallerType] {
			var slConf slConfData
			var comments slConfComments

			enginesSet[pkg.InstallerType] = true

			if pkg.InstallerType == metadata.ArchiveEngine {
				if err := context.generateSlConfForArchivePkgs(installedPackages, slConfDir); err != nil {
					return err
				}
			}
			// Read the slconf and comments for this engine
			slConf, comments, err = context.readSlConfForEngine(pkg.InstallerType, slConfDir, isUnc)
			if err != nil {
				// Record error and skip this engine
				installErrors.WriteString(fmt.Sprintf("failed to read SLConf file for %s: %v\n", pkg.InstallerType, err))
				continue
			}
			// Merge comments, warn on duplicates
			for k, v := range comments {
				if _, exists := masterComments[k]; exists {
					logger.Log("Duplicate comment key detected during merge: %q (existing: %q, new(from file2): %q)", k, masterComments[k], v)
				}
				masterComments[k] = v
			}
			// Merge the slconf data
			if len(masterSlConf) == 0 {
				masterSlConf = slConf
			} else {
				masterSlConf = mergeMaps(masterSlConf, slConf)
			}
		}
	}

	// Normalize all paths if UNC is enabled
	if isUnc {
		normalized := normalizePaths(masterSlConf)
		masterSlConf = normalized.(slConfData)
	}

	sortSlConfDataByValue(masterSlConf)

	// Write the merged config and comments to disk
	return context.saveSlConf(masterSlConf, masterComments, destDir, recipeFilename)
}

// readSlConfForEngine loads a .slconf file for a given engine, parses it into slConfData,
// and collects comments. This only returns an error if the file read fails (such as an IO error
// or it isn't the correct format). If the file doesn't exist, this returns 'nil' for every return.
// It is not considered an error that an engine doesn't have an .slconf file, only that it has a bad one.
func (context *Core) readSlConfForEngine(engine string, dir string, isUnc bool) (slConfData, slConfComments, error) {
	slConfFile := filepath.Join(dir, engine+slconfExtension)
	// check now to avoid the otherwise error state 'readSlConf' has for non-existant files.
	if context.system.OSIsNotExist(slConfFile) {
		return nil, nil, nil
	} else {
		return context.readSlConfForContext(slConfFile, isUnc)
	}
}

// Reads a single .slconf using the context's system configuration for OS operations. Primarily just calls
// the non-Core method's 'readSlConf'
func (context *Core) readSlConfForContext(slConfFile string, isUnc bool) (slConfData, slConfComments, error) {
	return readSlConf(slConfFile, isUnc, context.system)
}

// saveSlConf encodes the merged slConfData and comments to TOML and writes it to disk.
// Also handles post-processing for quote style and comment reinsertion.
func (context *Core) saveSlConf(masterSlConf slConfData, masterComments slConfComments, destDir string, recipeFilename string) error {
	// convert TOML objects back to TOML string
	// Make this pretty by using the encoder APIs
	var buf bytes.Buffer
	var err error
	encoder := gotoml.NewEncoder(&buf)
	encoder.SetArraysMultiline(true)

	updatedErr := encoder.Encode(&masterSlConf)
	if updatedErr != nil {
		return updatedErr
	}
	updatedContent := buf.String()
	updatedContent = strings.ReplaceAll(updatedContent, "'", "\"")
	if len(masterComments) == 0 {
		updatedContent = escapeSingleBackslashes(updatedContent)
	}

	autogenFolder := filepath.Join(destDir, "autogen")
	if context.system.OSIsNotExist(autogenFolder) {
		if err := context.system.OSMkdirAll(autogenFolder, os.ModePerm); err != nil {
			return fmt.Errorf("failed to create autogen folder %s: %v", autogenFolder, err)
		}
	}

	// create target slconf file path
	destSlconfFilename := filepath.Join(autogenFolder, "slt.slconf")
	if len(recipeFilename) > 0 {
		basename := recipeFilename[0 : len(recipeFilename)-len(filepath.Ext(recipeFilename))]
		destSlconfFilename = basename + slconfExtension
	}
	updatedSlconfFile := filepath.Join(autogenFolder, destSlconfFilename)
	confFile, err := context.system.OSCreate(updatedSlconfFile)
	if err != nil {
		return fmt.Errorf("failed to create SLConf file %s: %v", updatedSlconfFile, err)
	}

	// build up content for slconf file
	var updatedFileContent strings.Builder
	// add content
	updatedFileContent.WriteString("# Generated by the .slconf exporter. Modifications will be overwritten.\n")
	updatedFileContent.WriteString(updatedContent)
	// write updated content to slconf file
	if _, err = context.system.FileWrite(confFile, []byte(updatedFileContent.String())); err != nil {
		confFile.Close()
		return fmt.Errorf("failed to write to SLConf file %s: %v", updatedSlconfFile, err)
	}
	confFile.Close()

	if len(masterComments) > 0 {
		fileWithComments, err := context.writeCommentsToFile(updatedSlconfFile, masterComments)
		if err != nil {
			return fmt.Errorf("failed to write comments to file %s: %v", updatedSlconfFile, err)
		}
		if err := context.system.OSRename(fileWithComments, updatedSlconfFile); err != nil {
			return fmt.Errorf("failed to rename file %s to %s: %v", fileWithComments, updatedSlconfFile, err)
		}
	}

	return context.updateUserConf(destDir, updatedSlconfFile)
}

// createNewUserSlConf creates a new user .slconf file with an include array containing the given item.
// It escapes backslashes for TOML compatibility and writes a generated header.
func (context *Core) createNewUserSlConf(userConfFilename string, includeItem string) error {
	// Create the user configuration file (overwrites if exists)
	userConfFile, err := context.system.OSCreate(userConfFilename)
	if err != nil {
		// Return error if file creation fails
		return fmt.Errorf("failed to create user configuration file %s: %v", userConfFilename, err)
	}
	defer userConfFile.Close()

	// Prepare the initial content: header and include array with the provided item
	// The include array is formatted for TOML, and the path is double-quoted
	line := fmt.Sprintf("# Generated by .slconf exporter.\ninclude = [\n  \"%s\"\n]", includeItem)

	// Escape backslashes for TOML double-quoted strings
	//escaped := strings.ReplaceAll(line, `\`, `\\`)

	// Write the content to the file
	_, err = context.system.FileWrite(userConfFile, []byte(line))
	if err != nil {
		// Return error if writing fails
		return fmt.Errorf("failed to write to user configuration file %s: %v", userConfFilename, err)
	}

	// Success
	return nil
}

// updateUserConf updates the user.slconf file to include the new slconf file in the include array.
// If the file does not exist, it creates a new one. It ensures the include array is properly formatted
// and avoids duplicate entries. Handles TOML escaping and file I/O errors.
func (context *Core) updateUserConf(destDir string, updatedSlconfFile string) error {
	// Build the user.slconf filename in the destination directory
	userConfFilename := filepath.Join(destDir, "user.slconf")

	// Compute the relative path to the new slconf file for the include array
	includeItem, err := filepath.Rel(destDir, updatedSlconfFile)
	if err != nil {
		return fmt.Errorf("failed to get relative path %s and %s: %v", destDir, updatedSlconfFile, err)
	}
	// Escape backslashes for TOML double-quoted strings
	includeItem = strings.ReplaceAll(includeItem, `\`, `\\`)

	// If the user.slconf file does not exist, create a new one with the include item
	if context.system.OSIsNotExist(userConfFilename) {
		return context.createNewUserSlConf(userConfFilename, includeItem)
	}

	// Open the existing user.slconf file for reading
	userConfFile, err := context.system.OSOpen(userConfFilename)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer userConfFile.Close()

	// Read all lines from the file
	var lines []string
	scanner := bufio.NewScanner(userConfFile)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("reading file lines: %w", err)
	}

	// Find the include array and determine where to insert the new item
	inInclude := false
	includeStart := -1  // index of closing ] for multiline include
	singleLineIdx := -1 // index of a single-line include = [ ... ]

	for i, line := range lines {
		trim := strings.TrimSpace(line)
		// Detect the start of the include array
		if !inInclude && strings.HasPrefix(trim, "include") && strings.Contains(trim, "[") {
			// Remove any trailing comment for parsing
			if idx := strings.Index(trim, "#"); idx != -1 {
				trim = trim[:idx]
			}
			// Single-line include array: include = [ "a", "b" ]
			if strings.Contains(trim, "]") {
				openIdx := strings.Index(trim, "[")
				closeIdx := strings.LastIndex(trim, "]")
				if openIdx == -1 || closeIdx <= openIdx {
					return fmt.Errorf("%s is corrupted, include array is not properly defined", userConfFilename)
				}
				content := trim[openIdx+1 : closeIdx]
				for item := range strings.SplitSeq(content, ",") {
					if !validateNewIncludeItem(item, includeItem, userConfFilename) {
						return nil
					}
				}
				singleLineIdx = i
				break
			}
			inInclude = true
			continue
		}
		if inInclude {
			// Detect the end of the include array
			if strings.Contains(trim, "]") {
				inInclude = false
				includeStart = i
				break
			}
			// Remove any trailing comment for parsing
			if idx := strings.Index(trim, "#"); idx != -1 {
				trim = trim[:idx]
			}
			// Extract the item value (removing quotes and commas)
			if !validateNewIncludeItem(trim, includeItem, userConfFilename) {
				return nil
			}
		}
	}

	// If the include array was not properly closed, report corruption
	if inInclude && includeStart == -1 {
		return fmt.Errorf("%s is corrupted, include array is not properly defined", userConfFilename)
	}

	// addCommaFn ensures the previous line in the array ends with a comma before adding a new item
	addCommaFn := func(line string) string {
		// This regex matches: optional space, quoted string, optional space, optional comma, optional space, comment
		// Example:   "value"    # comment
		matches := tomlCommRegEx.FindStringSubmatch(line)
		if len(matches) == 0 || len(matches) < 6 || matches[3] == "," {
			return line // not matching, return as-is
		}

		// Reconstruct: [quoted string][space][,][space][comment]
		space := matches[2]
		if space == "" {
			space = " "
		}
		return fmt.Sprintf("%s,%s%s", matches[1], space, matches[5])
	}

	// Insert the new include item into the array or create a new array if not found
	if singleLineIdx != -1 {
		lines[singleLineIdx] = insertIntoSingleLineInclude(lines[singleLineIdx], includeItem)
	} else if includeStart != -1 && includeStart < len(lines) {
		// Add a comma to the previous item if needed
		lines[includeStart-1] = addCommaFn(lines[includeStart-1])
		// Add the new item as a new line in the array
		newLine := fmt.Sprintf("  \"%s\",", includeItem)
		newLines := append([]string(nil), lines[:includeStart]...)
		newLines = append(newLines, newLine)
		newLines = append(newLines, lines[includeStart:]...)
		lines = newLines
	} else {
		// If no include array found, append a new one at the end
		newLine := fmt.Sprintf("\ninclude = [\n  \"%s\"\n]", includeItem)
		newLine = strings.ReplaceAll(newLine, `\`, `\\`)
		lines = append(lines, newLine)
	}

	// Write the updated lines back to the user.slconf file
	userConfFile.Close()
	outFile, err := os.Create(userConfFilename)
	if err != nil {
		return fmt.Errorf("failed to open file for writing: %w", err)
	}
	defer outFile.Close()
	for _, line := range lines {
		fmt.Fprintln(outFile, line)
	}
	return nil
}

func validateNewIncludeItem(trim string, includeItem string, userConfFilename string) bool {
	trim = strings.TrimSpace(trim)
	if trim == "" {
		return true
	}
	item := strings.Trim(trim, `",`)
	if item != "" && strings.Contains(item, includeItem) {
		// Item already exists, no need to add
		logger.Log("item %s already exists in %s", includeItem, userConfFilename)
		return false
	}
	return true
}

// insertIntoSingleLineInclude adds includeItem to a single-line TOML include array.
// Comments may appear inside the array text or after the closing bracket; only the
// span between '[' and its matching ']' (first ']' outside quoted strings) is modified.
// Duplicate quoted items are left unchanged.
func insertIntoSingleLineInclude(line string, includeItem string) string {
	openIdx := strings.Index(line, "[")
	if openIdx == -1 {
		return line
	}
	closeIdx := findIncludeArrayClose(line, openIdx)
	if closeIdx <= openIdx {
		return line
	}

	inner := strings.TrimSpace(line[openIdx+1 : closeIdx])
	quoted := fmt.Sprintf("\"%s\"", includeItem)
	if strings.Contains(inner, quoted) {
		return line
	}

	var newInner string
	switch {
	case inner == "":
		newInner = quoted
	case strings.HasSuffix(inner, ","):
		newInner = fmt.Sprintf("%s %s", inner, quoted)
	default:
		newInner = fmt.Sprintf("%s, %s", inner, quoted)
	}

	return line[:openIdx+1] + newInner + line[closeIdx:]
}

// findIncludeArrayClose returns the index of the ']' that closes the array opened at
// openIdx, ignoring brackets that appear inside double-quoted strings. This keeps
// trailing comments such as `# see [docs]` from being treated as the array closer.
func findIncludeArrayClose(line string, openIdx int) int {
	var inStringExit byte = 0 // character that closes the string (0 means not in a string)
	escape := false
	for i := openIdx + 1; i < len(line); i++ {
		c := line[i]
		if escape {
			escape = false
			continue
		}
		if inStringExit != 0 {
			switch c {
			case '\\':
				escape = true
			case inStringExit:
				inStringExit = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			inStringExit = c
			continue
		}
		if c == ']' {
			return i
		}
	}
	return -1
}

// writeCommentsToFile scans a TOML file and re-inserts comments for values using masterComments.
// Returns the new filename with comments added.
func (context *Core) writeCommentsToFile(filename string, masterComments slConfComments) (string, error) {
	// Open the input TOML file for reading
	input, err := context.system.OSOpen(filename)
	if err != nil {
		return "", err
	}
	defer input.Close()

	// Prepare the output file where comments will be re-inserted
	outputName := filename + ".with_comments"
	output, err := context.system.OSCreate(outputName)
	if err != nil {
		return "", err
	}
	defer output.Close()

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Text()
		updatedLine := line

		// Try to match a path (Windows or Unix) in the line for comment lookup
		if m := pathRegEx.FindStringSubmatch(line); len(m) == 2 {
			key := m[1]
			// Escape backslashes in the value part
			escapedKey := strings.ReplaceAll(key, `\`, `\\`)
			updatedLine = strings.Replace(line, key, escapedKey, 1)
			// If a comment exists for this value, and it's not already present, add it
			if comment, ok := masterComments[key]; ok {
				if !strings.Contains(updatedLine, "# "+comment) {
					// Add the comment at the end of the line, after trimming any trailing comma
					//updatedLine = strings.TrimRight(updatedLine, ",") + `   # ` + comment
					updatedLine = updatedLine + `    # ` + comment
				}
			}
		}
		// Write the (possibly updated) line to the output file
		fmt.Fprintln(output, updatedLine)
	}
	// Check for any scanning errors
	if err := scanner.Err(); err != nil {
		return "", err
	}
	// Return the name of the new file with comments
	return outputName, nil
}

// generateSlConfForArchivePkgs generates a .slconf file for archive engine packages.
// It collects tool, SDK, and toolchain paths from the provided packages,
// builds a TOML structure, and writes it to a file with proper escaping.
func (context *Core) generateSlConfForArchivePkgs(pkgs []metadata.LocalPackage, dir string) error {
	// Prepare TOML sections for core, slc, and toolchain
	core := slConfData{}
	slc := slConfData{}
	toolchain := slConfData{}

	// Slices to collect tool and SDK paths
	toolPaths := []string{}
	sdkPaths := []string{}

	// Iterate over all packages to collect relevant paths
	for _, pkg := range pkgs {
		// Only process archive engine packages and skip virtual or group packages (no download file)
		if pkg.InstallerType == metadata.ArchiveEngine && (pkg.DownloadFile != "" || pkg.Editable) {
			switch pkg.PackageType {
			case metadata.PackageTypeTools, metadata.PackageTypeApack:
				// Add tool path if not already present
				if !slices.Contains(toolPaths, pkg.Path) {
					toolPaths = append(toolPaths, pkg.Path)
				}
			case metadata.PackageTypeSdk:
				// Add SDK path if not already present
				if !slices.Contains(sdkPaths, pkg.Path) {
					sdkPaths = append(sdkPaths, pkg.Path)
				}
			case metadata.PackageTypeToolchain:
				// Find the toolchain key from tags and add to toolchain section
				key := findParamInTagSlice(pkg.Tags, metadata.SlConf, metadata.PackageTypeToolchain)
				if key != "" {
					toolchain[key] = pkg.Path
				} else {
					logger.Log("toolchain info not found for %s", pkg.IdVersion())
				}
			}
		}
	}

	// Add collected tool and SDK paths to their respective sections if present
	if len(toolPaths) > 0 {
		core["tool-path"] = toolPaths
	}
	if len(sdkPaths) > 0 {
		slc["sdk-package-path"] = sdkPaths
	}

	// Build the final TOML structure with non-empty sections
	result := map[string]any{}
	if len(core) > 0 {
		result["core"] = core
	}
	if len(slc) > 0 {
		result["slc"] = slc
	}
	if len(toolchain) > 0 {
		result["toolchain"] = toolchain
	}

	// Encode the structure to TOML with multiline arrays
	var buf bytes.Buffer
	encoder := gotoml.NewEncoder(&buf)
	encoder.SetArraysMultiline(true)
	if err := encoder.Encode(&result); err != nil {
		return err
	}

	// Post-process TOML output for double quotes and escaped backslashes
	output := buf.String()
	output = strings.ReplaceAll(output, "'", "\"")    // Replace single quotes with double quotes
	output = strings.ReplaceAll(output, "\\", "\\\\") // Escape backslashes for TOML double-quoted strings

	// Write the final TOML output to the archive engine .slconf file
	filename := filepath.Join(dir, metadata.ArchiveEngine+slconfExtension)
	return os.WriteFile(filename, []byte(output), 0644)
}

// FindParamInTagSlice searches for a paramKey in the tagValue of a prefixKey.
// example for the manifest metadata:
//  "packageType": "toolchain",
//	"tags": [ "slconf:toolchain=llvm" ]

func findParamInTagSlice(tags []string, prefixKey, paramKey string) string {
	prefix := prefixKey + ":"
	for _, tag := range tags {
		if strings.HasPrefix(tag, prefix) {
			// Get the value part after the prefix
			value := strings.TrimPrefix(tag, prefix)
			// Split by semicolon
			parts := strings.Split(value, ";")
			for _, part := range parts {
				kv := strings.SplitN(part, "=", 2)
				if len(kv) == 2 && kv[0] == paramKey {
					// Encode the result to TOML, ensuring multiline arrays
					return kv[1]
				}
			}
		}
	}
	return ""
}

// Created by GitHub Copilot
// sortSlConfDataByValue sorts the values of a slConfData map in-place if they are slices of strings or maps.
// For slices, it sorts the slice by string value. For nested maps, it recurses.
func sortSlConfDataByValue(data slConfData) {
	// Write the TOML output to the archive engine .slconf file
	for _, v := range data {
		switch vv := v.(type) {
		case []any:
			// Only sort if all elements are strings
			allStrings := true
			strSlice := make([]string, len(vv))
			for i, elem := range vv {
				s, ok := elem.(string)
				if !ok {
					allStrings = false
					break
				}
				strSlice[i] = s
			}
			if allStrings {
				slices.Sort(strSlice)
				// Convert back to []any
				for i, s := range strSlice {
					vv[i] = s
				}
			}
		case map[string]any:
			// Recurse into nested map
			sortSlConfDataByValue(vv)
		}
	}
}

// EscapeSingleBackslashes doubles only single '\' (not already doubled) in each line.
func escapeSingleBackslashes(input string) string {
	lines := strings.Split(input, "\n")
	for i, line := range lines {
		var b strings.Builder
		runes := []rune(line)
		for j := 0; j < len(runes); j++ {
			if runes[j] == '\\' {
				// Check if next is also '\'
				if j+1 < len(runes) && runes[j+1] == '\\' {
					// Already doubled, copy both and skip next
					b.WriteRune(runes[j])
					b.WriteRune(runes[j+1])
					j++ // Skip next
				} else {
					// Single backslash, double it
					b.WriteString("\\\\")
				}
			} else {
				b.WriteRune(runes[j])
			}
		}
		lines[i] = b.String()
	}
	return strings.Join(lines, "\n")
}
