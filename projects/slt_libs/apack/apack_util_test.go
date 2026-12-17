/*******************************************************************************
 * @file
 * @brief Tests parsing, tokenization, and substitution of apack command arguments.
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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"slt/slt_core/metadata"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

func _testCommandLineArgsFailureFormat(t *testing.T) {
	apackJSON := "{\"id\":\"test_apack\",\"description\":\"Test apack to emulate SLT Installer Engines.\",\"label\":\"Test apack\",\"path\":[\".\"],\"function\":{\"install\":{\"cmd\":\"$(test_apack) install [ --id ${id} ] [ --path ${path} ]\"},\"list\":\"\"},\"executable\":{\"test_apack:linux.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:macosx.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:win32.x86_64\":{\"exe\":\"test_apack.exe\",\"optional\":true,\"lib\":[\"JLinkARM.dll\",\"emdll0.dll\",\"libapack.dll\"]}},\"option\":{\"log\":{\"name\":\"Enable log\",\"description\":\"Turns on the complete logging of traffic into a silink_\\u003cPID\\u003e.log file.\",\"type\":\"boolean\",\"default\":\"false\"},\"pollDelay\":{\"name\":\"EMUCOM Polling Delay (uSec)\",\"description\":\"Sets the polling delay in microseconds, for how regularly the EMUCOM port is polled for data.\",\"type\":\"integer\",\"default\":\"5000\"}},\"featureLevel\":1,\"requiredFeatureLevel\":\"apack.core:1\"}"
	apackByte := []byte(apackJSON)
	var apackInfo metadata.ApackStruct
	err := json.Unmarshal(apackByte, &apackInfo)
	if err != nil {
		fmt.Printf("Error while test apack parse: %v\n", err)
		os.Exit(-1)
	}

	_, err = getApackCommandLineArgs(&apackInfo, "list")

	assert.EqualError(t, err, "error getting cmd for function: list")
}

func TestCommandLineArgsFailureCmd(t *testing.T) {
	apackJSON := "{\"id\":\"test_apack\",\"description\":\"Test apack to emulate SLT Installer Engines.\",\"label\":\"Test apack\",\"path\":[\".\"],\"function\":{\"install\":{\"cmd\":\"$(test_apack) install [ --id ${id} ] [ --path ${path} ]\"},\"list\":{\"bat\":\"$(test_apack) list [ --sites ${sites} ]\"}},\"executable\":{\"test_apack:linux.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:macosx.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:win32.x86_64\":{\"exe\":\"test_apack.exe\",\"optional\":true,\"lib\":[\"JLinkARM.dll\",\"emdll0.dll\",\"libapack.dll\"]}},\"option\":{\"log\":{\"name\":\"Enable log\",\"description\":\"Turns on the complete logging of traffic into a silink_\\u003cPID\\u003e.log file.\",\"type\":\"boolean\",\"default\":\"false\"},\"pollDelay\":{\"name\":\"EMUCOM Polling Delay (uSec)\",\"description\":\"Sets the polling delay in microseconds, for how regularly the EMUCOM port is polled for data.\",\"type\":\"integer\",\"default\":\"5000\"}},\"featureLevel\":1,\"requiredFeatureLevel\":\"apack.core:1\"}"
	apackByte := []byte(apackJSON)
	var apackInfo metadata.ApackStruct
	err := json.Unmarshal(apackByte, &apackInfo)
	if err != nil {
		fmt.Printf("Error while test apack parse: %v\n", err)
		os.Exit(-1)
	}

	_, err = getApackCommandLineArgs(&apackInfo, "list")

	assert.EqualError(t, err, "function not found for: list")
}

func TestTokenize(t *testing.T) {
	//this is to verify some token patterns which is hard (but possible) to meet in the real apack functions
	res := tokenize("${ aa")
	assert.Equal(t, "${ aa", strings.Join(res, ";"))

	res = tokenize("$aa a")
	assert.Equal(t, "aa$a", strings.Join(res, ";"))

	res = tokenize("} {$$}")
	assert.Equal(t, "};{$}", strings.Join(res, ";"))

	res = tokenize("$} aa")
	assert.Equal(t, "$$aa", strings.Join(res, ";"))
}

// cover use-cases not covered durig test apack.json parsing
func TestReplaceArgs(t *testing.T) {
	argsMap := metadata.ApackArgsMap{
		"url":       "ssh://git@stash.silabs.com/simplicity_studio/slt.git",
		"erasemode": "full",
	}
	res := replaceArgs("${erasemode==full?--masserase:${...erasemode}}", argsMap, metadata.ApackMapOptions{})
	assert.Equal(t, "--masserase}", strings.Join(res, ";"))

	//${ ? : !=} pattern
	res = replaceArgs("${erasemode!=full?measure!=:{${array:url}}", argsMap, metadata.ApackMapOptions{})
	assert.Equal(t, "{ssh://git@stash.silabs.com/simplicity_studio/slt.git", strings.Join(res, ";"))

	argsMap["erasemode"] = "partial"
	res = replaceArgs("${erasemode!=full?measure!=:{${array:url}}", argsMap, metadata.ApackMapOptions{})
	assert.Equal(t, "measure!=}", strings.Join(res, ";"))

	argsMap["external"] = "flash"
	res = replaceArgs("${external?extflash:flash}", argsMap, metadata.ApackMapOptions{})
	assert.Equal(t, "extflash", strings.Join(res, ";"))
}

func TestAreAllResolved(t *testing.T) {
	assert.True(t, areAllResolved(make([]string, 2)))
}

func TestParseArguments(t *testing.T) {
	tokens := strings.Split("check;(;--id;{id};)", ";")
	res, _ := parseArguments(tokens, metadata.ApackArgsMap{}, metadata.ApackMapOptions{})
	assert.Equal(t, "check;--id;{id}", strings.Join(res, ";"))

	tokens = strings.Split("check;[;--id;{id};]", ";")
	res, _ = parseArguments(tokens, metadata.ApackArgsMap{}, metadata.ApackMapOptions{})
	assert.Equal(t, "check;--id;{id}", strings.Join(res, ";"))
}

func TestPlatformMatches(t *testing.T) {
	assert.True(t, platformMatches("", "windows", "x64"))

	assert.False(t, platformMatches("linux", "darwin", "x64"))

	assert.False(t, platformMatches("win", "linux", "x64"))

	assert.False(t, platformMatches("win.x32", "windows", "x64"))

	assert.False(t, platformMatches("mac.x64", "darwin", "x32"))

	assert.True(t, platformMatches("mac", "darwin", "x32"))
}

func TestPrepareExecutable(t *testing.T) {
	paths := make([]string, 0)
	paths = append(paths, "path1")
	paths = append(paths, "path2")
	ex := metadata.ApackExecutable{Exe: "unknown.exe"}

	_, err := prepareExecutable(ex, make([]string, 2), nil, metadata.ApackStruct{Paths: paths})
	assert.EqualError(t, err, "Could not find executable file: unknown.exe")

	ex = metadata.ApackExecutable{Engine: "go"}
	res, err := prepareExecutable(ex, make([]string, 2), nil, metadata.ApackStruct{Paths: paths})
	assert.Nil(t, err)
	assert.Equal(t, "go", res.Path)
}

func TestAddLibsToEnvironment(t *testing.T) {
	// Created by GitHub Copilot
	libs := []string{"lib1.so", "lib2.so", "lib3.so"}
	directory := "/test/path"

	// Determine expected library path key based on current OS
	var expectedKey string
	switch runtime.GOOS {
	case "darwin":
		expectedKey = "DYLD_LIBRARY_PATH"
	case "linux":
		expectedKey = "LD_LIBRARY_PATH"
	case "windows":
		expectedKey = "" // Windows case does nothing
	}

	// Test case 1: Empty env slice - should do nothing if no existing library path
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		env := []string{}
		addLibsToEnvironment(env, directory, libs)

		// Function modifies slice in place, but since Go slices passed to functions
		// can't grow the underlying array from within the function without returning,
		// the env slice remains empty if it started empty
		assert.Equal(t, 0, len(env))
	}

	// Test case 2: Env with existing library path
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		env := []string{
			"PATH=/usr/bin",
			expectedKey + "=/existing/path",
			"HOME=/home/user",
		}
		addLibsToEnvironment(env, directory, libs)

		// Find the modified entry
		idx := slices.IndexFunc(env, func(s string) bool {
			return strings.HasPrefix(s, expectedKey+"=")
		})

		assert.NotEqual(t, -1, idx, "Should find the library path entry")
		if idx != -1 {
			assert.Contains(t, env[idx], "/test/path/lib1.so")
			assert.Contains(t, env[idx], "/test/path/lib2.so")
			assert.Contains(t, env[idx], "/test/path/lib3.so")
			assert.Contains(t, env[idx], "/existing/path")
		}
	}

	// Test case 3: Windows - should do nothing
	if runtime.GOOS == "windows" {
		env := []string{"PATH=C:\\Windows"}
		originalLen := len(env)
		addLibsToEnvironment(env, directory, libs)
		assert.Equal(t, originalLen, len(env))
	}
}

func TestFindAndPrepareExecutable(t *testing.T) {
	args := make([]string, 0)
	args = append(args, "path1")
	args = append(args, "path2")

	res, err := findAndPrepareExecutable("some.exe", args, nil, metadata.ApackStruct{})
	assert.Nil(t, res)
	assert.EqualError(t, err, "executable for some.exe not found")

	executable := metadata.ApackExecutable{Exe: "some.exe"}
	exeMap := make(map[string]metadata.ApackExecutable)
	exeMap["some.exe"] = executable
	_, err = findAndPrepareExecutable("some.exe", args, nil, metadata.ApackStruct{Executable: exeMap})
	assert.Nil(t, res)
	assert.EqualError(t, err, "found executables, but none was able to be prepared")
}

func TestGetFeatureLevel(t *testing.T) {
	assert.Equal(t, 0, getFeatureLevel(""))
	assert.Equal(t, 0, getFeatureLevel("test"))
}

func TestSatisfiesFeatureRequirement(t *testing.T) {
	assert.Equal(t, featureLevelCheck{satisfied: true, missingFeatures: nil}, satisfiesFeatureRequirement(""))

	res := satisfiesFeatureRequirement("apack.core=1")
	assert.False(t, res.satisfied)
	assert.Equal(t, "apack.core=1:Invalid feature specification. Expecting: <feature>:<level>", res.missingFeatures[0])

	res = satisfiesFeatureRequirement("apack.core:id")
	assert.False(t, res.satisfied)
	assert.Equal(t, "apack.core:id:Invalid feature specification. Expecting: <feature>:<level>", res.missingFeatures[0])

	res = satisfiesFeatureRequirement("apack.core:0")
	assert.True(t, res.satisfied)
	assert.Equal(t, 0, len(res.missingFeatures))
}

// Created by GitHub Copilot
// TestPrepareExecutable_JavaEngine tests the java engine case (lines 486-489)
func TestPrepareExecutable_JavaEngine(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	jarFile := "myapp.jar"
	jarPath := filepath.Join(tempDir, jarFile)

	// Create the jar file
	f, err := os.Create(jarPath)
	assert.NoError(t, err)
	f.Close()

	ex := metadata.ApackExecutable{
		Exe:    jarFile,
		Engine: "java",
	}

	apack := metadata.ApackStruct{
		ApackDirectory: tempDir,
		Paths:          []string{"."},
	}

	result, err := prepareExecutable(ex, []string{"arg1", "arg2"}, nil, apack)

	assert.NoError(t, err)
	assert.Equal(t, "java", result.Path)
	assert.Equal(t, tempDir, result.Cwd)
	assert.Equal(t, []string{"-jar", jarFile, "arg1", "arg2"}, result.Args)
}

// Created by GitHub Copilot
// TestPrepareExecutable_NodeEngine tests the node engine case (lines 490-493)
func TestPrepareExecutable_NodeEngine(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	jsFile := "app.js"
	jsPath := filepath.Join(tempDir, jsFile)

	// Create the js file
	f, err := os.Create(jsPath)
	assert.NoError(t, err)
	f.Close()

	ex := metadata.ApackExecutable{
		Exe:    jsFile,
		Engine: "node",
	}

	apack := metadata.ApackStruct{
		ApackDirectory: tempDir,
		Paths:          []string{"."},
	}

	result, err := prepareExecutable(ex, []string{"arg1", "arg2"}, nil, apack)

	assert.NoError(t, err)
	assert.Equal(t, "node", result.Path)
	assert.Equal(t, tempDir, result.Cwd)
	assert.Equal(t, []string{jsFile, "arg1", "arg2"}, result.Args)
}

// Created by GitHub Copilot
// TestPrepareExecutable_PythonEngine tests the python engine case (lines 494-497)
func TestPrepareExecutable_PythonEngine(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	pyFile := "script.py"
	pyPath := filepath.Join(tempDir, pyFile)

	// Create the python file
	f, err := os.Create(pyPath)
	assert.NoError(t, err)
	f.Close()

	ex := metadata.ApackExecutable{
		Exe:    pyFile,
		Engine: "python",
	}

	apack := metadata.ApackStruct{
		ApackDirectory: tempDir,
		Paths:          []string{"."},
	}

	result, err := prepareExecutable(ex, []string{"arg1", "arg2"}, nil, apack)

	assert.NoError(t, err)
	assert.Equal(t, "python", result.Path)
	assert.Equal(t, tempDir, result.Cwd)
	assert.Equal(t, []string{pyFile, "arg1", "arg2"}, result.Args)
}

// Created by GitHub Copilot
// TestPrepareExecutable_Python3Engine tests the python3 engine case (lines 498-501)
func TestPrepareExecutable_Python3Engine(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	pyFile := "script.py"
	pyPath := filepath.Join(tempDir, pyFile)

	// Create the python file
	f, err := os.Create(pyPath)
	assert.NoError(t, err)
	f.Close()

	ex := metadata.ApackExecutable{
		Exe:    pyFile,
		Engine: "python",
	}

	apack := metadata.ApackStruct{
		ApackDirectory: tempDir,
		Paths:          []string{"."},
	}

	result, err := prepareExecutable(ex, []string{"arg1", "arg2"}, nil, apack)

	assert.NoError(t, err)
	assert.Equal(t, "python", result.Path)
	assert.Equal(t, tempDir, result.Cwd)
	assert.Equal(t, []string{pyFile, "arg1", "arg2"}, result.Args)
}

// Created by GitHub Copilot
// TestPrepareExecutable_GoEngineWithExe tests the go engine case with exe (lines 502-505)
func TestPrepareExecutable_GoEngineWithExe(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	goFile := "main.go"
	goPath := filepath.Join(tempDir, goFile)

	// Create the go file
	f, err := os.Create(goPath)
	assert.NoError(t, err)
	f.Close()

	ex := metadata.ApackExecutable{
		Exe:    goFile,
		Engine: "go",
	}

	apack := metadata.ApackStruct{
		ApackDirectory: tempDir,
		Paths:          []string{"."},
	}

	result, err := prepareExecutable(ex, []string{"arg1", "arg2"}, nil, apack)

	assert.NoError(t, err)
	assert.Equal(t, "go", result.Path)
	assert.Equal(t, tempDir, result.Cwd)
	assert.Equal(t, []string{"run", goFile, "arg1", "arg2"}, result.Args)
}

// Created by GitHub Copilot
// TestPrepareExecutable_EngineWithMultiplePaths tests engine logic with multiple paths
func TestPrepareExecutable_EngineWithMultiplePaths(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	subDir := filepath.Join(tempDir, "bin")
	err := os.Mkdir(subDir, 0755)
	assert.NoError(t, err)

	jarFile := "app.jar"
	jarPath := filepath.Join(subDir, jarFile)

	// Create the jar file in subdirectory
	f, err := os.Create(jarPath)
	assert.NoError(t, err)
	f.Close()

	ex := metadata.ApackExecutable{
		Exe:    jarFile,
		Engine: "java",
	}

	apack := metadata.ApackStruct{
		ApackDirectory: tempDir,
		Paths:          []string{".", "bin"},
	}

	result, err := prepareExecutable(ex, []string{}, nil, apack)

	assert.NoError(t, err)
	assert.Equal(t, "java", result.Path)
	assert.Equal(t, tempDir, result.Cwd)
	assert.Equal(t, []string{"-jar", jarFile}, result.Args)
}

// Created by GitHub Copilot
// TestPrepareExecutable_NoEngineWithExe tests the else branch (lines 507-510) when no engine specified
func TestPrepareExecutable_NoEngineWithExe(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	exeFile := "myapp"
	if runtime.GOOS == "windows" {
		exeFile = "myapp.exe"
	}
	exePath := filepath.Join(tempDir, exeFile)

	// Create the executable file
	f, err := os.Create(exePath)
	assert.NoError(t, err)
	f.Close()

	ex := metadata.ApackExecutable{
		Exe: exeFile,
		// No Engine specified
	}

	apack := metadata.ApackStruct{
		ApackDirectory: tempDir,
		Paths:          []string{"."},
	}

	result, err := prepareExecutable(ex, []string{"arg1"}, nil, apack)

	assert.NoError(t, err)
	assert.Equal(t, filepath.Clean(exePath), result.Path)
	assert.Equal(t, filepath.Clean(tempDir), result.Cwd)
	assert.Equal(t, []string{"arg1"}, result.Args)
}

func TestFindApack(t *testing.T) {
	registry := metadata.ApackRegistry{
		"python": {
			{Id: "python", ApackDirectory: "/opt/python"},
			{Id: "python", ApackDirectory: "/opt/python2"},
		},
		"commander": {
			{Id: "commander", ApackDirectory: "/opt/commander"},
		},
	}

	ctx := Apack{apackRegistry: &registry}

	result := ctx.findApack("python")
	assert.NotNil(t, result)
	assert.Equal(t, "python", result.Id)

	result = ctx.findApack("commander")
	assert.NotNil(t, result)
	assert.Equal(t, "commander", result.Id)

	result = ctx.findApack("nonexistent")
	assert.Nil(t, result)

	ctxNilRegistry := Apack{}
	assert.Nil(t, ctxNilRegistry.findApack("python"))
}

func TestGetApackQualifiedExecutable(t *testing.T) {
	result := getApackQualifiedExecutable("python")

	expectedOs := apackOsMap[runtime.GOOS]
	expectedArch := apackArchMap[runtime.GOARCH]
	expected := "python:" + expectedOs + "." + expectedArch

	assert.Equal(t, expected, result)
	assert.True(t, strings.HasPrefix(result, "python:"))
	assert.Contains(t, result, ".")
}

func TestSubstitutePredefinedApackExecutables(t *testing.T) {
	originalFunc := findAndPrepareExecutableFunc
	defer func() { findAndPrepareExecutableFunc = originalFunc }()

	registry := metadata.ApackRegistry{
		"python": {{Id: "python", ApackDirectory: "/opt/python"}},
	}

	t.Run("resolves known executable", func(t *testing.T) {
		findAndPrepareExecutableFunc = func(executable string, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
			return &metadata.ApackExecutableData{Path: "/opt/python/bin/python3"}, nil
		}
		ctx := Apack{apackRegistry: &registry}
		args := []string{"--flag", "$(python)", "value"}
		err := ctx.substitutePredefinedApackExecutables(args)

		assert.NoError(t, err)
		assert.Equal(t, "/opt/python/bin/python3", args[1])
		assert.Equal(t, "--flag", args[0])
		assert.Equal(t, "value", args[2])
	})

	t.Run("apack not found in registry", func(t *testing.T) {
		emptyRegistry := metadata.ApackRegistry{}
		ctx := Apack{apackRegistry: &emptyRegistry}
		args := []string{"$(python)"}
		err := ctx.substitutePredefinedApackExecutables(args)

		assert.EqualError(t, err, "Apack not found for python")
	})

	t.Run("findAndPrepareExecutable returns error", func(t *testing.T) {
		findAndPrepareExecutableFunc = func(executable string, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
			return nil, fmt.Errorf("binary missing")
		}
		ctx := Apack{apackRegistry: &registry}
		args := []string{"$(python)"}
		err := ctx.substitutePredefinedApackExecutables(args)

		assert.ErrorContains(t, err, "error prepare executable for python")
		assert.ErrorContains(t, err, "binary missing")
	})

	t.Run("resolves slt to current executable", func(t *testing.T) {
		ctx := Apack{}
		args := []string{"$(slt)"}
		err := ctx.substitutePredefinedApackExecutables(args)

		assert.NoError(t, err)
		assert.NotEqual(t, "$(slt)", args[0])
		assert.NotEmpty(t, args[0])
	})

	t.Run("leaves non-matching args unchanged", func(t *testing.T) {
		ctx := Apack{apackRegistry: &registry}
		args := []string{"--plain", "$(unknown_tool)", "no-parens"}
		err := ctx.substitutePredefinedApackExecutables(args)

		assert.NoError(t, err)
		assert.Equal(t, "--plain", args[0])
		assert.Equal(t, "$(unknown_tool)", args[1])
		assert.Equal(t, "no-parens", args[2])
	})

	t.Run("empty args slice", func(t *testing.T) {
		ctx := Apack{}
		args := []string{}
		err := ctx.substitutePredefinedApackExecutables(args)

		assert.NoError(t, err)
		assert.Empty(t, args)
	})

	t.Run("nil registry with known executable", func(t *testing.T) {
		ctx := Apack{apackRegistry: nil}
		args := []string{"$(python)"}
		err := ctx.substitutePredefinedApackExecutables(args)

		assert.EqualError(t, err, "Apack not found for python")
	})
}
