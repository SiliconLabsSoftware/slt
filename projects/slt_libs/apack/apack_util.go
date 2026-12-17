/*******************************************************************************
 * @file
 * @brief Parsing, tokenization, and substitution of apack command arguments.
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

package apack

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strconv"
	"strings"
)

type outputStruct struct {
	executable string
	args       []string
}

type featureLevelCheck struct {
	satisfied       bool
	missingFeatures []string
}

/**
 * This function processes cmd and create an array of command line.
 * Examples:
 *    "$(exe) ${arg}" wil
 * @param {*} cmd
 * @param {*} argMap object used for replacements
 * @param {*} options object containing options:
 *    {
 *       key: {
 *         name: ...
 *         description: ...
 *         type: ...
 *         default: ...
 *       },
 *       .
 *       .
 *    }
 * @returns Object containing 'executable' and 'args' keys.
 */
// func parseCommandLine(cmdLine string, argsMap metadata.ApackArgsMap, optionsMap metadata.ApackMapOptions) (*outputStruct, error) {
// 	var output outputStruct
// 	cmdLine = strings.TrimSpace(cmdLine)
// 	if !strings.HasPrefix(cmdLine, "$(") {
// 		return nil, fmt.Errorf(fmt.Sprintf("Commands need to start with '$(executable)' %s", cmdLine))
// 	}
// 	i := strings.Index(cmdLine, ")")
// 	output.executable = cmdLine[2:i]

// 	cli := strings.TrimSpace(cmdLine[i+1:])
// 	var err error
// 	output.args, err = parseArguments(tokenize(cli), argsMap, optionsMap)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &output, nil
// }

func getApackCommandLineArgs(apack *metadata.ApackStruct, functionName string) (string, error) {
	fn := apack.Function[functionName]
	if fn.Cmd == "" {
		return "", fmt.Errorf("function not found for: %s", functionName)
	}
	return fn.Cmd, nil
}

// Tokenizes a string s
func tokenize(cli string) []string {
	tokens := []string{}
	currentToken := ""
	state := 0 // 0 = normal, 1 = $, 2 = inside ${
	for i := 0; i < len(cli); i++ {
		c := string(cli[i])

		switch c {
		case " ":
			if len(currentToken) > 0 {
				switch state {
				case 2:
					currentToken += c
				case 1:
					currentToken += "$"
				case 0:
					tokens = append(tokens, currentToken)
					currentToken = ""
				}
			}
		case "$":
			switch state {
			case 0:
				state = 1
			case 1, 2:
				currentToken += c
				state = 0
			}
		case "{":
			switch state {
			case 1:
				state = 2
				currentToken += "${"
			case 0, 2:
				currentToken += c
			}
		case "}":
			switch state {
			case 0:
				currentToken += c
			case 1:
				currentToken += "$"
			case 2:
				currentToken += c
				state = 0
			}
		default:
			currentToken += c
		}
	}
	if len(currentToken) > 0 {
		tokens = append(tokens, currentToken)
	}
	return tokens
}

// Replaces any of the ${} constructs in a single token.
// It returns an array of tokens, possibly only one large, if
// there were not positionals.
func replaceArgs(s string, argMapNew metadata.ApackArgsMap, options metadata.ApackMapOptions) []string {
	//convert map[string]any  to map[string]string
	argMap := make(map[string]string)
	for k, v := range argMapNew {
		argMap[k] = fmt.Sprintf("%v", v)
	}

	output := s
	argKeys := make([]string, 0)
	for k := range argMap {
		argKeys = append(argKeys, k)
	}
	for _, k := range argKeys {
		output = strings.ReplaceAll(output, "${"+k+"}", argMap[k])
	}
	optKeys := make([]string, 0)
	for k := range options {
		optKeys = append(optKeys, k)
	}
	for _, k := range optKeys {
		output = strings.ReplaceAll(output, "${option:"+k+"}", options[k].Default)
	}
	a := strings.Index(output, "${")
	b := strings.Index(output, "?")
	c := strings.Index(output, ":")
	d := strings.Index(output, "}")
	if a != -1 && b > a && c > b && d > c {
		// We have a ${ ? : } pattern
		key := strings.TrimSpace(output[a+2 : b])
		firstValue := strings.TrimSpace(output[b+1 : c])
		secondValue := strings.TrimSpace(output[c+1 : d])
		doubleEq := strings.Index(key, "==")
		notEq := strings.Index(key, "!=")
		var val string
		if doubleEq != -1 {
			// equals
			k := strings.TrimSpace(key[0:doubleEq])
			v := strings.TrimSpace(key[doubleEq+2:])
			if argMap[k] == v {
				val = firstValue
			} else {
				val = secondValue
			}
		} else if notEq != -1 {
			// not equals
			k := strings.TrimSpace(key[0:notEq])
			v := strings.TrimSpace(key[notEq+2:])
			if argMap[k] != v {
				val = firstValue
			} else {
				val = secondValue
			}
		} else {
			// check for presence
			if argMap != nil && argMap[key] != "" {
				val = firstValue
			} else {
				val = secondValue
			}
		}
		output = output[0:a] + val + output[d+1:]
	}
	// Now we deal with the ${array:x} or ${...x} positionals, which
	// expand into the array of tokens. We need to deal with nesting, such as
	// token ${...a}${...b} which expands into a matrix of combinations.
	expandedPositionals := make([]string, 0)
	if len(output) > 0 {
		expandedPositionals = append(expandedPositionals, output)
	}
	for _, k := range argKeys {
		expanded := make([]string, 0)
		subTok := []string{"${array:" + k + "}", "${..." + k + "}"}
		for _, subT := range subTok {
			for _, i := range expandedPositionals {
				if strings.Contains(i, subT) {
					sub := argMap[k]
					expanded = append(expanded, strings.ReplaceAll(i, subT, sub))
				}
			}
		}
		// If something got replaced, we change the input array to the
		// expanded aray, and go to the next arg.
		if len(expanded) > 0 {
			expandedPositionals = expanded
		}
	}
	return expandedPositionals
}

func areAllResolved(group []string) bool {
	for _, g := range group {
		if strings.Contains(g, "${") {
			return false
		}
	}
	return true
}

func parseArguments(tokens []string, argMap metadata.ApackArgsMap, options metadata.ApackMapOptions) ([]string, error) {
	output := []string{}
	for _, tok := range tokens {
		args := replaceArgs(tok, argMap, options)
		output = append(output, args...)
	}
	ungrouped := []string{}
	state := 0
	lastGrouping := []string{}
	groupingPushed := false
	for _, tok := range output {
		switch state {
		case 0: // normal
			if tok == "(" {
				state = 1
				groupingPushed = false
			} else if tok == "[" {
				state = 2
				groupingPushed = false
				break
			} else {
				ungrouped = append(ungrouped, tok)
				break
			}
		case 1: // inside ()
			if tok == ")" || tok == "|" {
				if !groupingPushed {
					if areAllResolved(lastGrouping) {
						ungrouped = append(ungrouped, lastGrouping...)
						groupingPushed = true
					}
				}
				if tok == ")" {
					if !groupingPushed {
						return nil, fmt.Errorf("%s", fmt.Sprintf("none of the args in a ( ... ) group was present: %s",
							strings.Join(tokens, " ")))
					}
					state = 0
				}
				lastGrouping = []string{}
			} else {
				lastGrouping = append(lastGrouping, tok)
			}
		case 2: // inside []
			if tok == "]" || tok == "|" {
				if !groupingPushed {
					if areAllResolved(lastGrouping) {
						ungrouped = append(ungrouped, lastGrouping...)
						groupingPushed = true
					}
				}
				if tok == "]" {
					state = 0
				}
				lastGrouping = []string{}
			} else {
				lastGrouping = append(lastGrouping, tok)
			}
		}
	}
	return ungrouped, nil
}

func platformMatches(platformFromApackJson string, osRuntime string, osArch string) bool {
	if platformFromApackJson == "" || len(platformFromApackJson) == 0 {
		return true
	}

	// Match platform
	switch osRuntime {
	case "darwin":
		if !strings.HasPrefix(platformFromApackJson, "mac") {
			return false
		}
	case "linux":
		if !strings.HasPrefix(platformFromApackJson, "linux") {
			return false
		}
	case "windows":
		if !strings.HasPrefix(platformFromApackJson, "win") {
			return false
		}
	}

	// Match architecture if there is one
	i := strings.Index(platformFromApackJson, ".")
	if i != -1 {
		archFromApackJson := platformFromApackJson[i+1:]
		if strings.Contains(archFromApackJson, "64") && strings.Contains(osArch, "32") {
			return false
		}
		if strings.Contains(archFromApackJson, "32") && strings.Contains(osArch, "64") {
			return false
		}
	} else {
		return true
	}

	// We are matching by default if everything else fails.
	return true
}

// func getLibPathEnv(osRuntime string) string {
// 	switch osRuntime {
// 	case "darwin":
// 		return "DYLD_LIBRARY_PATH"
// 	case "linux":
// 		return "LD_LIBRARY_PATH"
// 	default:
// 		return ""
// 	}
// }

// func addLibsToEnvironmentPrev(directory string, libs []string, osRuntime string, libPathEnv string) []string {
// 	var fullPaths []string
// 	for _, l := range libs {
// 		fullPaths = append(fullPaths, filepath.Join(directory, l))
// 	}
// 	env := os.Environ()
// 	if osRuntime == "darwin" || osRuntime == "linux" {
// 		mapEnv := make(map[string]string)
// 		for _, e := range env {
// 			if i := strings.Index(e, "="); i >= 0 {
// 				mapEnv[e[:i]] = e[i+1:]
// 			}
// 		}
// 		var ldPath string
// 		var ok bool
// 		if ldPath, ok = mapEnv[libPathEnv]; !ok {
// 			ldPath = ""
// 		}
// 		for _, fp := range fullPaths {
// 			ldPath = ldPath + ":" + fp
// 			// Calls the writeFirmware function. At the time of writing this code,
// 			// it looked like this:
// 			//
// 			// "writeFirmware": {
// 			//    "cmd": "$(commander) --apack adapter fwupgrade ( --serialno ${sn} | --ip ${addr} ) ${file}"
// 			// }
// 		}
// 		mapEnv[libPathEnv] = ldPath

// 		env := make([]string, 0)
// 		for key, value := range mapEnv {
// 			item := key + "=" + value
// 			env = append(env, item)
// 		}
// 		return env
// 	}
// 	return env
// }

func addLibsToEnvironment(env []string, directory string, libs []string) {
	var fullPaths []string
	for _, l := range libs {
		fullPaths = append(fullPaths, filepath.Join(directory, l))
	}
	currentOS := runtime.GOOS
	var libPathKey string
	switch currentOS {
	case "darwin":
		libPathKey = "DYLD_LIBRARY_PATH="
	case "linux":
		libPathKey = "LD_LIBRARY_PATH="
	case "windows":
		// Windows handling - mystery as per original comment
		return
	}

	// Find the environment variable entry that starts with libPathKey
	idx := slices.IndexFunc(env, func(s string) bool {
		return strings.HasPrefix(s, libPathKey)
	})

	if idx != -1 {
		// Append the full paths to the existing value
		ldPath := env[idx]
		for _, fp := range fullPaths {
			ldPath = ldPath + ":" + fp
		}
		env[idx] = ldPath
	}
}

// func splitOnUnescapedWhitespace(s string) []string {
// 	var res []string
// 	var cur []rune
// 	escaped := false
// 	for _, char := range s {
// 		if char == '\\' && !escaped {
// 			escaped = true
// 			continue
// 		}
// 		if char == ' ' && !escaped {
// 			if len(cur) > 0 {
// 				res = append(res, string(cur))
// 				cur = nil
// 			}
// 		} else {
// 			cur = append(cur, char)
// 		}
// 		escaped = false
// 	}
// 	if len(cur) > 0 {
// 		res = append(res, string(cur))
// 	}
// 	return res
// }

// Taking the executable object from json, and the array of arguments,
// it prepares it with the correct data. Return value looks like this:
//
//	{
//	   path: <path to executable program>
//	   env: object containing environment to start the executable
//	   args: array of strings that are the arguments.
//	}
func prepareExecutable(ex metadata.ApackExecutable, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
	// First find the executable in the right path.
	var paths []string
	if apack.Paths != nil {
		paths = apack.Paths
	}
	var exeFullPath, exeFullDirectory string
	var exeAddOnArgs []string
	if ex.Engine != "" {
		switch ex.Engine {
		case "java":
			exeFullPath = "java"
			exeFullDirectory = apack.ApackDirectory
			if ex.Exe != "" {
				exeAddOnArgs = []string{"-jar", ex.Exe}
			} else {
				exeAddOnArgs = []string{"-jar"}
			}
		case "node":
			exeFullPath = "node"
			exeFullDirectory = apack.ApackDirectory
			if ex.Exe != "" {
				exeAddOnArgs = []string{ex.Exe}
			}
		case "python":
			exeFullPath = "python"
			exeFullDirectory = apack.ApackDirectory
			if ex.Exe != "" {
				exeAddOnArgs = []string{ex.Exe}
			}
		case "go":
			exeFullPath = "go"
			exeFullDirectory = apack.ApackDirectory
			if ex.Exe != "" {
				exeAddOnArgs = []string{"run", ex.Exe}
			}
		default:
			return nil, fmt.Errorf("Engine %s not supported without specifying an executable file", ex.Engine)
		}
	} else if ex.Exe != "" {
		apackDirectory := apack.ApackDirectory
		for _, p := range paths {
			dirP := filepath.Join(apackDirectory, p)
			exe := filepath.Join(dirP, ex.Exe)
			_, err := os.Stat(exe)
			if err != nil {
				// file does not exist
				continue
			}
			exeAddOnArgs = ex.Args
			exeFullPath = filepath.Clean(exe)
			exeFullDirectory = filepath.Clean(dirP)
			break
		}
	}
	if exeFullPath == "" {
		return nil, errors.New("Could not find executable file: " + ex.Exe)
	}

	env := os.Environ()
	if len(envVars) > 0 {
		env = append(env, envVars...)
	}

	// Handle libraries
	addLibsToEnvironment(env, exeFullDirectory, ex.Lib)

	var finalArgs []string
	finalArgs = append(finalArgs, exeAddOnArgs...)
	finalArgs = append(finalArgs, args...)
	return &metadata.ApackExecutableData{Path: exeFullPath, Cwd: exeFullDirectory, Env: env, Args: finalArgs}, nil
}

// Finds the executable under the given name for the current platform
// Returns value is an object containing 'path' and 'env'
func findAndPrepareExecutable(exeName string, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
	ex := apack.Executable
	if ex == nil {
		ex = make(map[string]metadata.ApackExecutable)
	}

	var validExecutables []metadata.ApackExecutable

	for e, value := range ex {
		i := strings.Index(e, ":")
		var actualExe string
		var actualPlatform string
		if i == -1 {
			actualExe = e
			actualPlatform = ""
		} else {
			actualExe = e[:i]
			actualPlatform = e[i+1:]
		}

		if exeName == actualExe {
			if platformMatches(actualPlatform, runtime.GOOS, runtime.GOARCH) {
				validExecutables = append(validExecutables, value)
			}
		}
	}

	if len(validExecutables) == 0 {
		return nil, fmt.Errorf("executable for %s not found", exeName)
	}

	for _, validExecutable := range validExecutables {
		pe, err := prepareExecutable(validExecutable, args, envVars, apack)
		if err != nil {
			continue
		}
		return pe, nil
	}

	return nil, errors.New("found executables, but none was able to be prepared")
}

func getFeatureLevel(feature string) int {
	levels := map[string]int{
		"apack.core": 15,
	}

	if feature == "" {
		return 0
	} else {
		fl, ok := levels[feature]
		if !ok {
			return 0
		}
		return fl
	}
}

// This function gets the "requiredFeatureLevel" and reports the result.
// The format of the string is:
//
//	<feature1>:level1;<feature2>:<level2>; ...
//
// For example:
//
//	'wing.core:0;apack.core:11'
//
// Returns value is an object that looks like this:
//
//	{
//	   satisfied: <true> | <false>
//	   missingFeatures: [ "feature1: has xxx, requires yyy",
//	                      "feature2: has xxx, requires yyy"
//	                      ... ]
//	}
func satisfiesFeatureRequirement(requiredFeatureLevel string) featureLevelCheck {
	if requiredFeatureLevel == "" {
		return featureLevelCheck{
			satisfied:       true,
			missingFeatures: nil,
		}
	}
	var res featureLevelCheck
	res.satisfied = true

	type featureLevel struct {
		feature string
		level   int
		error   string
	}
	var featureLevels []featureLevel

	tokens := strings.Split(strings.TrimSpace(requiredFeatureLevel), ";")
	for _, token := range tokens {
		t := strings.Split(strings.TrimSpace(token), ":")
		if len(t) != 2 {
			featureLevels = append(featureLevels, featureLevel{
				feature: token,
				error:   "Invalid feature specification. Expecting: <feature>:<level>",
			})
		} else {
			l, err := strconv.Atoi(strings.TrimSpace(t[1]))
			if err != nil {
				featureLevels = append(featureLevels, featureLevel{
					feature: token,
					error:   "Invalid feature specification. Expecting: <feature>:<level>",
				})
			} else {
				featureLevels = append(featureLevels, featureLevel{
					feature: strings.TrimSpace(t[0]),
					level:   l,
				})
			}
		}
	}

	for _, f := range featureLevels {
		if f.error != "" {
			res.satisfied = false
			res.missingFeatures = append(res.missingFeatures, fmt.Sprintf("%s:%s", f.feature, f.error))
		} else if f.level < 1 {
			// We always match level 0 of any feature
			continue
		} else {
			presentLevel := getFeatureLevel(f.feature)
			if f.level > presentLevel {
				res.satisfied = false
				res.missingFeatures =
					append(res.missingFeatures, fmt.Sprintf("%s: has %d requires %d", f.feature, presentLevel, f.level))
			}
		}
	}

	return res
}

func (context *Apack) substitutePredefinedApackExecutables(args []string) error {
	//now we need to check if arg.args contains unresolved sltCliApacksExecutables:
	//it is necessary to iter over args and check if there is $(sltCliApacksExecutables[i])
	for i := range args {
		if strings.HasPrefix(args[i], "$(") && strings.HasSuffix(args[i], ")") {
			exeName := args[i][len("${") : len(args[i])-len("}")]
			if slices.Contains(sltCliApacksExecutables, exeName) {
				if exeApack := context.findApack(exeName); exeApack != nil {
					pe, err := findAndPrepareExecutableFunc(exeName, nil, nil, *exeApack)
					if err != nil {
						return fmt.Errorf("error prepare executable for %s: %v", exeName, err)
					}
					logger.Log("resolved argument %s to %s", args[i], pe.Path)
					args[i] = pe.Path
				} else {
					return fmt.Errorf("Apack not found for %s", exeName)
				}
			} else if exeName == "slt" {
				exe, err := os.Executable()
				if err != nil {
					return fmt.Errorf("error getting executable for slt: %v", err)
				}
				args[i] = exe
			}
		}
	}
	return nil
}

func (context *Apack) findApack(apackId string) *metadata.ApackStruct {
	if context.apackRegistry == nil {
		return nil
	}
	for _, apacks := range *context.apackRegistry {
		if len(apacks) > 0 && apacks[0].Id == apackId {
			return &apacks[0]
		}
	}
	return nil
}

// apackOsMap maps runtime.GOOS to the apack platform OS name.
// To add a new OS, add a mapping: "freebsd": "freebsd",
var apackOsMap = map[string]string{
	"linux":   "linux",
	"darwin":  "macosx",
	"windows": "win32",
}

// apackArchMap maps runtime.GOARCH to the apack platform architecture name.
// To add a new architecture, add a mapping: "riscv64": "riscv64",
var apackArchMap = map[string]string{
	"amd64": "x86_64",
	"arm64": "aarch64",
	"386":   "x86",
	"arm":   "arm",
}

func getApackQualifiedExecutable(executable string) string {
	osName, ok := apackOsMap[runtime.GOOS]
	if !ok {
		osName = runtime.GOOS
	}
	archName, ok := apackArchMap[runtime.GOARCH]
	if !ok {
		archName = runtime.GOARCH
	}
	return executable + ":" + osName + "." + archName
}
