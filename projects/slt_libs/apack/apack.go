/*******************************************************************************
 * @file
 * @brief Invocation and cancellation of apack functions and installer engines.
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

//Package apack implementation
package apack

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	//P2Enigne const
	P2Enigne string = "p2"
	//GitEngine const
	GitEngine string = "gitengine"
	//ConanEngine const
	ConanEngine string = "conan"
)

type engineInfo struct {
	folder        string
	apackFilename string
}

var installerEnginesMap = map[string]engineInfo{
	P2Enigne:    {folder: "p2", apackFilename: "test_apack.json"},
	GitEngine:   {folder: "gitengine", apackFilename: "git_engine.json"},
	ConanEngine: {folder: "conan", apackFilename: "conan_engine.json"},
}

var (
	// apacksMap caches built-in engine apacks for one active installation.
	apacksMap map[string]*metadata.ApackStruct
	// apacksMapDir identifies the active installation that produced apacksMap.
	apacksMapDir string
	// apacksMapMutex protects the package-level engine apack cache and owner.
	apacksMapMutex sync.Mutex
)

var mutex sync.Mutex

// addBuiltInArgs adds built-in arguments to the argsMap that are available to all apack functions
func addBuiltInArgs(argsMap metadata.ApackArgsMap, apack *metadata.ApackStruct) metadata.ApackArgsMap {
	if argsMap == nil {
		argsMap = make(metadata.ApackArgsMap)
	}
	argsMap["apack.directory"] = apack.ApackDirectory
	return argsMap
}

// RunEngine dispatches one apack-engine operation. It captures the active
// installation directory once so engine metadata and later per-operation setup
// use one consistent installation while the command is prepared and started.
func (context *Apack) RunEngine(engineName string, functionName string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
	var err error
	var apack *metadata.ApackStruct
	ok := false

	sltDir := context.util.SltDir()

	apack, ok = getCachedEngineApack(sltDir, engineName)
	if !ok {
		engineInfo, ok := installerEnginesMap[engineName]
		if !ok {
			return nil, fmt.Errorf("unknown engine: %s", engineName)
		}
		apackFilename := filepath.Join(sltDir, "engines", engineInfo.folder, engineInfo.apackFilename)
		apack, err = context.loadApack(apackFilename, "", "")
		if err != nil {
			return nil, err
		}
		cacheEngineApack(sltDir, engineName, apack)
	}

	if apack == nil {
		return nil, fmt.Errorf("cannot load installer engine: %s", engineName)
	}
	return context.RunApackFunc(apack, functionName, params)
}

func getCachedEngineApack(sltDir string, engineName string) (*metadata.ApackStruct, bool) {
	apacksMapMutex.Lock()
	defer apacksMapMutex.Unlock()

	if apacksMapDir != sltDir {
		apacksMap = nil
		apacksMapDir = sltDir
	}
	if apacksMap == nil {
		return nil, false
	}
	apack, ok := apacksMap[engineName]
	return apack, ok
}

func cacheEngineApack(sltDir string, engineName string, apack *metadata.ApackStruct) {
	apacksMapMutex.Lock()
	defer apacksMapMutex.Unlock()

	if apacksMapDir != sltDir {
		return
	}
	if apacksMap == nil {
		apacksMap = make(map[string]*metadata.ApackStruct)
	}
	apacksMap[engineName] = apack
}

// RunApack func
func (context *Apack) RunApack(apackFilename string, functionName string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
	apack, err := context.loadApack(apackFilename, "", "")
	if err != nil {
		return nil, err
	}
	return context.RunApackFunc(apack, functionName, params)
}

// RunApackFunc - runs apack function
func (context *Apack) RunApackFunc(apack *metadata.ApackStruct, functionName string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
	cmdLine, err := getApackCommandLineArgs(apack, functionName)
	if err != nil {
		return nil, err
	}
	logger.Log("Apack RunApackFunc %s cmdArgs: %s", functionName, cmdLine)
	var (
		argsMap  metadata.ApackArgsMap
		envVars  []string
		consumer metadata.LineConsumer
	)
	if params != nil {
		argsMap = params.ArgsMap
		envVars = params.EnvVars
		consumer = params.Consumer
	}
	argsMap = addBuiltInArgs(argsMap, apack)
	out, err := parseFunction(cmdLine, argsMap)
	if err != nil {
		return nil, err
	}

	if err := context.substitutePredefinedApackExecutables(out.args); err != nil {
		return nil, fmt.Errorf("error substitute predefined apack executables for %s: %v", cmdLine, err)
	}

	cwd := ""
	if slices.Contains(sltCliApacksExecutables, out.executable) {
		actualExe := getApackQualifiedExecutable(out.executable)
		if _, ok := apack.Executable[actualExe]; ok {
			cwd = apack.ApackDirectory
		} else if cliApack := context.findApack(out.executable); cliApack != nil {
			cwd = apack.ApackDirectory
			apack = cliApack
		} else {
			return nil, fmt.Errorf("Apack not found for %s; function %s", out.executable, cmdLine)
		}
	}

	pe, err := findAndPrepareExecutable(out.executable, out.args, envVars, *apack)
	if cwd != "" {
		pe.Cwd = cwd
	}
	if err != nil {
		return nil, err
	}
	if params != nil && params.InheritStdio {
		return context.executeProgramInherited(pe)
	}
	return context.executeProgramUntilFinished(pe, consumer)
}

func (context *Apack) runUI(apack *metadata.ApackStruct, functionName string, params *metadata.ApackParams) (string, error) {
	cmdArgs, err := getApackCommandLineArgs(apack, functionName)
	if err != nil {
		return "", err
	}
	var argsString []string
	var envVars []string
	if params != nil {
		argsString = params.ArgsString
		envVars = params.EnvVars
	}
	//out, err := parseCommandLine(cmdArgs, nil, apack.Options)
	out, err := parseFunction(cmdArgs, nil)
	if err != nil {
		return "", err
	}
	if len(out.args) > 0 {
		argsString = append(argsString, out.args...)
	}
	pe, err := findAndPrepareExecutable(out.executable, argsString, envVars, *apack)
	if err != nil {
		return "", err
	}

	var wgAsync sync.WaitGroup
	var errStd error
	var stdRes string
	var mutexStd sync.Mutex
	completed := false
	wgAsync.Add(1)

	cmd := context.cmdUtil.PrepareCmd(pe.Path, pe.Args...).(CmdAPI)
	cmd.SetDir(pe.Cwd)
	cmd.SetEnv(pe.Env)

	//TODO: workaround for MCUDT-37489
	// stdout, err := cmd.StdoutPipe()
	// if err != nil {
	// 	logger.Log("Apack cannot get StdoutPipe: %s, %v\n", pe.path, err)
	// 	return "", err
	// }
	// defer stdout.Close()

	stderr, err := cmd.StderrPipe()
	if err != nil {
		logger.LogError("Apack cannot get StderrPipe: %s, %v", pe.Path, err)
		return "", err
	}
	defer stderr.Close()

	logger.Log("Apack runUI executing path: %s, args: %s", cmd.GetPath(), cmd.GetArgs())

	err = cmd.Start()
	if err != nil {
		logger.LogError("Apack cannot start: %s, %v", pe.Path, err)
		return "", err
	}
	pid := strconv.Itoa(cmd.GetPID())
	logger.Log("Apack run succesfully started: %s PID: %s", pe.Path, pid)
	go func() {
		stdRes, errStd = context.captureStdErr(cmd, stderr)
		mutexStd.Lock()
		if !completed {
			completed = true
			wgAsync.Done()
		}
		mutexStd.Unlock()
	}()

	go func() {
		time.Sleep(1 * time.Second)
		mutexStd.Lock()
		if !completed {
			completed = true
			wgAsync.Done()
		}
		mutexStd.Unlock()
	}()

	wgAsync.Wait()
	if errStd != nil {
		return stdRes, errStd
	}
	return pid, nil
}

func (context *Apack) captureStdErr(cmd CmdAPI, stderr io.ReadCloser) (string, error) {
	errData, err := io.ReadAll(stderr)
	if err != nil {
		return "", err
	}
	return string(errData), cmd.Wait()
}

func (context *Apack) loadApack(apackFilename, packageId, packageVersion string) (*metadata.ApackStruct, error) {
	var apack *metadata.ApackStruct

	if context.wing.PathExists(apackFilename) && filepath.Ext(apackFilename) == ".json" {
		buffer, err := os.ReadFile(apackFilename)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(buffer, &apack)
		if err != nil {
			errMsg := "apack file %s  parsing error: %w"
			return nil, fmt.Errorf(errMsg, apackFilename, err.Error())
		}

		flCheck := satisfiesFeatureRequirement(apack.RequiredFeatureLevel)
		if !flCheck.satisfied {
			errors := strings.Join(flCheck.missingFeatures, " ")
			return nil, fmt.Errorf("Required feature level check failed for %s: %s", apackFilename, errors)
		}
		apack.ApackDirectory = filepath.Dir(apackFilename)
		apack.ApackFileName = apackFilename
		apack.PackageVersion = packageVersion
		apack.PackageId = packageId
		return apack, nil
	}
	return nil, fmt.Errorf("loadApack: %s does not exist or does not have .json extension", apackFilename)
}

// Runs progra until program finishes, then resolves with the results.
func (context *Apack) executeProgramUntilFinished(pe *metadata.ApackExecutableData, f metadata.LineConsumer) (*metadata.ApackExecutionResults, error) {
	executeProgramUntilFinishedStart := time.Now()
	logger.Log("Apack executing %s %s", pe.Path, strings.Join(pe.Args, " "))

	var res metadata.ApackExecutionResults

	context.currentCmd = context.cmdUtil.PrepareCmd(pe.Path, pe.Args...).(CmdAPI)
	context.currentCmd.SetDir(pe.Cwd)
	context.currentCmd.SetEnv(pe.Env)

	stdout, err := context.currentCmd.StdoutPipe()
	if err != nil {
		logger.LogError("Apack cannot get StdoutPipe: %s, %v", pe.Path, err)
		return nil, err
	}

	stderr, err := context.currentCmd.StderrPipe()
	if err != nil {
		logger.LogError("Apack cannot get StderrPipe: %s, %v", pe.Path, err)
		return nil, err
	}

	err = context.currentCmd.Start()
	if err != nil {
		logger.LogError("Apack cannot start: %s, %v", pe.Path, err)
		return nil, err
	}
	logger.Log("Apack run succesfully started: %s", pe.Path)

	// The default bufio.Scanner token size is 64KB; some apack runs emit
	// single lines larger than that (e.g. verbose conan/cmake output), which
	// causes "bufio.Scanner: token too long" errors. Raise the cap.
	const scannerInitBuf = 1024 * 1024     // 1 MB starting buffer
	const scannerMaxBuf = 16 * 1024 * 1024 // 16 MB max line length

	stdoutScanner := bufio.NewScanner(stdout)
	stdoutScanner.Buffer(make([]byte, scannerInitBuf), scannerMaxBuf)
	stdoutScanner.Split(scanLines)
	stderrScanner := bufio.NewScanner(stderr)
	stderrScanner.Buffer(make([]byte, scannerInitBuf), scannerMaxBuf)
	stderrScanner.Split(scanLines)
	var sbStdoutBuf strings.Builder
	var sbStderrBuf strings.Builder

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		copyAndCapture(stderrScanner, f, &sbStderrBuf, "stderr")
		wg.Done()
	}()
	go func() {
		copyAndCapture(stdoutScanner, f, &sbStdoutBuf, "stdout")
		wg.Done()
	}()
	wg.Wait()

	err = context.currentCmd.Wait()

	res.Stdout = sbStdoutBuf.String()
	res.Stderr = sbStderrBuf.String()

	logger.Log("Apack execution took (ms): %d", time.Since(executeProgramUntilFinishedStart).Milliseconds())

	if err != nil {
		return &res, err
	}

	return &res, context.currentCmd.Cleanup()
}

// executeProgramInherited runs the tool with the parent process standard
// streams so the child can detect a terminal. Output is not captured.
func (context *Apack) executeProgramInherited(pe *metadata.ApackExecutableData) (*metadata.ApackExecutionResults, error) {
	executeStart := time.Now()
	logger.Log("Apack executing %s %s", pe.Path, strings.Join(pe.Args, " "))

	context.currentCmd = context.cmdUtil.PrepareCmd(pe.Path, pe.Args...).(CmdAPI)
	context.currentCmd.SetDir(pe.Cwd)
	context.currentCmd.SetEnv(pe.Env)
	context.currentCmd.SetStdio(os.Stdin, os.Stdout, os.Stderr)

	err := context.currentCmd.Start()
	if err != nil {
		logger.LogError("Apack cannot start: %s, %v", pe.Path, err)
		return nil, err
	}
	logger.Log("Apack run succesfully started: %s", pe.Path)

	err = context.currentCmd.Wait()
	logger.Log("Apack execution took (ms): %d", time.Since(executeStart).Milliseconds())
	if err != nil {
		return &metadata.ApackExecutionResults{}, err
	}
	return &metadata.ApackExecutionResults{}, context.currentCmd.Cleanup()
}

func copyAndCapture(scanner *bufio.Scanner, f metadata.LineConsumer, sb *strings.Builder, scannerType string) {
	for scanner.Scan() {
		out := scanner.Text()
		mutex.Lock()
		if f != nil {
			f(out)
		}
		mutex.Unlock()
		sb.WriteString(out)
		sb.WriteString("\n")
	}
	if err := scanner.Err(); err != nil {
		logger.LogError("apack %s scanner error: %v (captured %d bytes so far)", scannerType, err, sb.Len())
	}
	if sb.Len() > 0 {
		logger.Log("apack %s:\n%s\n", scannerType, sb.String())
	} else {
		logger.Log("apack %s: no output\n", scannerType)
	}
}

// ScanWords is a split function for a Scanner that returns each
// space-separated word of text, with surrounding spaces deleted. It will
// never return an empty string. The definition of space is set by
// unicode.IsSpace.
func scanLines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	// Skip leading spaces.
	start := 0
	for width := 0; start < len(data); start += width {
		var r rune
		r, width = utf8.DecodeRune(data[start:])
		if !isEndOfLine(r) {
			break
		}
	}
	// Scan until space, marking end of word.
	for width, i := 0, start; i < len(data); i += width {
		var r rune
		r, width = utf8.DecodeRune(data[i:])
		if isEndOfLine(r) {
			return i + width, data[start:i], nil
		}
	}
	// If we're at EOF, we have a final, non-empty, non-terminated word. Return it.
	if atEOF && len(data) > start {
		return len(data), data[start:], nil
	}
	// Request more data.
	return start, nil, nil
}

func isEndOfLine(r rune) bool {
	if r <= '\u00FF' {
		// Obvious ASCII ones: \t through \r plus space. Plus two Latin-1 oddballs.
		switch r {
		case '\n', '\r':
			return true
		case '\u0085', '\u00A0':
			return true
		}
		return false
	}
	// High-valued ones.
	if '\u2000' <= r && r <= '\u200a' {
		return true
	}
	switch r {
	case '\u1680', '\u2028', '\u2029', '\u202f', '\u205f', '\u3000':
		return true
	}
	return false
}

// Cancel func
func (context *Apack) Cancel() error {
	if context.currentCmd != nil {
		return context.currentCmd.Cancel()
	}
	return nil
}

// PrepareExe func - returns the full path to the executable, working directory, environment and args
func (context *Apack) PrepareExe(exeName string, apack *metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
	ex := apack.Executable
	if ex == nil {
		ex = make(map[string]metadata.ApackExecutable)
	}

	var validExecutable *metadata.ApackExecutable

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

		if actualPlatform != "" && (exeName == actualExe || exeName == "") {
			if platformMatches(actualPlatform, runtime.GOOS, runtime.GOARCH) {
				validExecutable = &value
				break
			}
		}
	}

	if validExecutable == nil {
		return nil, fmt.Errorf("executable for %s not found", exeName)
	}
	return prepareExecutable(*validExecutable, nil, nil, *apack)
}

// FindApackWithFunction finds the first apack with the specified function for the given package.
// Uses the cached apack registry for lookups.
// Returns the apack struct and true if found, or nil and false if not found.
func (context *Apack) FindApackWithFunction(pkg metadata.LocalPackage, functionName string) (*metadata.ApackStruct, bool) {
	if pkg.InstallerType != metadata.ArchiveEngine {
		return nil, false
	}

	registry, err := context.LoadApackRegistry()
	if err != nil {
		logger.LogError("FindApackWithFunction: registry unavailable: %v", err)
		return nil, false
	}

	if apacks, ok := (*registry)[pkg.Id]; ok {
		for i := range apacks {
			// Match by version and check for the function
			if apacks[i].PackageVersion == pkg.Version {
				if apacks[i].Function != nil {
					if _, hasFunction := apacks[i].Function[functionName]; hasFunction {
						return &apacks[i], true
					}
				}
			}
		}
	}

	return nil, false
}
