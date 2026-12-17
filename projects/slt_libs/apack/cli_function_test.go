/*******************************************************************************
 * @file
 * @brief Tests lookup and execution of CLI functions declared by apacks.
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

// Created by GitHub Copilot
package apack

import (
	"errors"
	"slt/slt_core/metadata"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestRunCliFunc_Success tests successful execution of RunCliFunc
func TestRunCliFunc_Success(t *testing.T) {
	// Save original functions
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	originalParseFunction := parseFunctionFunc
	originalArgsToMap := argsToMapFunc
	originalFindAndPrepareExecutable := findAndPrepareExecutableFunc
	originalExecuteProgramUntilFinished := executeProgramUntilFinishedFunc

	defer func() {
		// Restore original functions
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
		parseFunctionFunc = originalParseFunction
		argsToMapFunc = originalArgsToMap
		findAndPrepareExecutableFunc = originalFindAndPrepareExecutable
		executeProgramUntilFinishedFunc = originalExecuteProgramUntilFinished
	}()

	// Mock getApackCommandLineArgs
	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "$(testexe) --arg ${value}", nil
	}

	// Mock parseFunction
	parseFunctionFunc = func(cmd string, argsMap metadata.ApackArgsMap) (*outputStruct, error) {
		return &outputStruct{
			executable: "testexe",
			args:       []string{"--arg", "testvalue"},
		}, nil
	}

	// Mock argsToMap
	argsToMapFunc = func(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
		return metadata.ApackArgsMap{"value": "testvalue"}, nil
	}

	// Mock findAndPrepareExecutable
	findAndPrepareExecutableFunc = func(executable string, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
		return &metadata.ApackExecutableData{
			Path: executable,
			Args: args,
			Env:  envVars,
			Cwd:  "",
		}, nil
	}

	// Mock executeProgramUntilFinished
	executeProgramUntilFinishedFunc = func(context *Apack, pe *metadata.ApackExecutableData, consumer metadata.LineConsumer) (*metadata.ApackExecutionResults, error) {
		return &metadata.ApackExecutionResults{
			Stdout: "success",
			Stderr: "",
		}, nil
	}

	// Create test data
	apack := &metadata.ApackStruct{
		ApackFileName:  "test.json",
		PackageId:      "test-package",
		PackageVersion: "1.0.0",
		CliContribution: map[string]metadata.CliContribution{
			"testfunc": {
				Function: "$(testexe) --arg ${value}",
			},
		},
	}

	params := &metadata.ApackParams{
		ArgsString: []string{"--arg", "testvalue"},
		EnvVars:    []string{},
	}

	context := &Apack{}

	// Execute
	result, err := context.RunCliFunc("testfunc", apack, params)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "success", result.Stdout)
}

// TestRunCliFunc_CliFunctionNotFound tests when CLI function is not found
func TestRunCliFunc_CliFunctionNotFound(t *testing.T) {
	apack := &metadata.ApackStruct{
		ApackFileName:   "test.json",
		PackageId:       "test-package",
		PackageVersion:  "1.0.0",
		CliContribution: map[string]metadata.CliContribution{},
	}

	params := &metadata.ApackParams{
		ArgsString: []string{},
	}

	context := &Apack{}

	result, err := context.RunCliFunc("nonexistent", apack, params)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "Cli function nonexistent not found")
}

// TestRunCliFunc_GetApackCommandLineArgsError tests error from getApackCommandLineArgs
func TestRunCliFunc_GetApackCommandLineArgsError(t *testing.T) {
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	defer func() {
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
	}()

	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "", errors.New("command line error")
	}

	apack := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			"testfunc": {
				Function: "$(testexe)",
			},
		},
	}

	params := &metadata.ApackParams{}
	context := &Apack{}

	result, err := context.RunCliFunc("testfunc", apack, params)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "command line error")
}

// TestRunCliFunc_ArgsToMapError tests error from argsToMap
func TestRunCliFunc_ArgsToMapError(t *testing.T) {
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	originalArgsToMap := argsToMapFunc
	defer func() {
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
		argsToMapFunc = originalArgsToMap
	}()

	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "$(testexe) --arg ${value}", nil
	}

	argsToMapFunc = func(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
		return nil, errors.New("args parsing error")
	}

	apack := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			"testfunc": {
				Function: "$(testexe)",
			},
		},
	}

	params := &metadata.ApackParams{
		ArgsString: []string{"invalid"},
	}

	context := &Apack{}

	result, err := context.RunCliFunc("testfunc", apack, params)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "error parsing arguments")
}

// TestRunCliFunc_ParseFunctionError tests error from parseFunction
func TestRunCliFunc_ParseFunctionError(t *testing.T) {
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	originalArgsToMap := argsToMapFunc
	originalParseFunction := parseFunctionFunc
	defer func() {
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
		argsToMapFunc = originalArgsToMap
		parseFunctionFunc = originalParseFunction
	}()

	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "$(testexe)", nil
	}

	argsToMapFunc = func(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
		return metadata.ApackArgsMap{}, nil
	}

	parseFunctionFunc = func(cmd string, argsMap metadata.ApackArgsMap) (*outputStruct, error) {
		return nil, errors.New("parse function error")
	}

	apack := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			"testfunc": {
				Function: "$(testexe)",
			},
		},
	}

	params := &metadata.ApackParams{}
	context := &Apack{}

	result, err := context.RunCliFunc("testfunc", apack, params)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "error parsing function")
}

// TestRunCliFunc_WithSltArgs tests with SLT specific arguments
func TestRunCliFunc_WithSltArgs(t *testing.T) {
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	originalParseFunction := parseFunctionFunc
	originalArgsToMap := argsToMapFunc
	originalFindAndPrepareExecutable := findAndPrepareExecutableFunc
	originalExecuteProgramUntilFinished := executeProgramUntilFinishedFunc

	defer func() {
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
		parseFunctionFunc = originalParseFunction
		argsToMapFunc = originalArgsToMap
		findAndPrepareExecutableFunc = originalFindAndPrepareExecutable
		executeProgramUntilFinishedFunc = originalExecuteProgramUntilFinished
	}()

	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "$(testexe) --slt ${slt} --slconf ${slconf}", nil
	}

	var capturedArgsMap metadata.ApackArgsMap
	parseFunctionFunc = func(cmd string, argsMap metadata.ApackArgsMap) (*outputStruct, error) {
		capturedArgsMap = argsMap
		return &outputStruct{
			executable: "testexe",
			args:       []string{},
		}, nil
	}

	argsToMapFunc = func(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
		return metadata.ApackArgsMap{}, nil
	}

	findAndPrepareExecutableFunc = func(executable string, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
		return &metadata.ApackExecutableData{}, nil
	}

	executeProgramUntilFinishedFunc = func(context *Apack, pe *metadata.ApackExecutableData, consumer metadata.LineConsumer) (*metadata.ApackExecutionResults, error) {
		return &metadata.ApackExecutionResults{Stdout: ""}, nil
	}

	apack := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			"testfunc": {
				Function: "$(testexe) --slt ${slt} --slconf ${slconf}",
			},
		},
	}

	params := &metadata.ApackParams{
		SltExe: "/path/to/slt",
		SlConf: "/path/to/slconf",
	}

	context := &Apack{}

	result, err := context.RunCliFunc("testfunc", apack, params)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "/path/to/slt", capturedArgsMap["slt"])
	assert.Equal(t, "/path/to/slconf", capturedArgsMap["slconf"])
}

// TestRunCliFunc_SltCliApack tests with SLT CLI apack executable (python/java)
func TestRunCliFunc_SltCliApack(t *testing.T) {
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	originalParseFunction := parseFunctionFunc
	originalArgsToMap := argsToMapFunc
	originalFindAndPrepareExecutable := findAndPrepareExecutableFunc
	originalExecuteProgramUntilFinished := executeProgramUntilFinishedFunc

	defer func() {
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
		parseFunctionFunc = originalParseFunction
		argsToMapFunc = originalArgsToMap
		findAndPrepareExecutableFunc = originalFindAndPrepareExecutable
		executeProgramUntilFinishedFunc = originalExecuteProgramUntilFinished
	}()

	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "$(python) script.py", nil
	}

	parseFunctionFunc = func(cmd string, argsMap metadata.ApackArgsMap) (*outputStruct, error) {
		return &outputStruct{
			executable: "python",
			args:       []string{"script.py"},
		}, nil
	}

	argsToMapFunc = func(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
		return metadata.ApackArgsMap{}, nil
	}

	var capturedCwd string
	var capturedPrepareApackDir string
	findAndPrepareExecutableFunc = func(executable string, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
		capturedPrepareApackDir = apack.ApackDirectory
		return &metadata.ApackExecutableData{
			Path: executable,
			Args: args,
			// Simulate prepareExecutable setting package/exe directory as Cwd.
			Cwd: "/path/to/python",
		}, nil
	}

	executeProgramUntilFinishedFunc = func(context *Apack, pe *metadata.ApackExecutableData, consumer metadata.LineConsumer) (*metadata.ApackExecutionResults, error) {
		capturedCwd = pe.Cwd
		return &metadata.ApackExecutionResults{Stdout: ""}, nil
	}

	pythonApack := metadata.ApackStruct{
		PackageId:      "python",
		ApackDirectory: "/path/to/python",
		Id:             "python",
	}

	registry := metadata.ApackRegistry{
		"python": {pythonApack},
	}

	apack := &metadata.ApackStruct{
		ApackDirectory: "/original/path",
		CliContribution: map[string]metadata.CliContribution{
			"testfunc": {
				Function: "$(python) script.py",
			},
		},
	}

	params := &metadata.ApackParams{}
	context := &Apack{
		apackRegistry: &registry,
	}

	result, err := context.RunCliFunc("testfunc", apack, params)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	// Runtime apack is used for executable lookup...
	assert.Equal(t, "/path/to/python", capturedPrepareApackDir)
	// ...but CWD stays the contributing apack dir so package-relative scripts resolve.
	assert.Equal(t, "/original/path", capturedCwd)
}

// TestRunCliFunc_SltCliApackNotFound tests error when SLT CLI apack not found in registry
func TestRunCliFunc_SltCliApackNotFound(t *testing.T) {
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	originalParseFunction := parseFunctionFunc
	originalArgsToMap := argsToMapFunc

	defer func() {
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
		parseFunctionFunc = originalParseFunction
		argsToMapFunc = originalArgsToMap
	}()

	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "$(python) script.py", nil
	}

	parseFunctionFunc = func(cmd string, argsMap metadata.ApackArgsMap) (*outputStruct, error) {
		return &outputStruct{
			executable: "python",
			args:       []string{"script.py"},
		}, nil
	}

	argsToMapFunc = func(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
		return metadata.ApackArgsMap{}, nil
	}

	registry := metadata.ApackRegistry{}

	apack := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			"testfunc": {
				Function: "$(python) script.py",
			},
		},
	}

	params := &metadata.ApackParams{}
	context := &Apack{
		apackRegistry: &registry,
	}

	result, err := context.RunCliFunc("testfunc", apack, params)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "Apack not found for python")
}

// TestRunCliFunc_FindAndPrepareExecutableError tests error from findAndPrepareExecutable
func TestRunCliFunc_FindAndPrepareExecutableError(t *testing.T) {
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	originalParseFunction := parseFunctionFunc
	originalArgsToMap := argsToMapFunc
	originalFindAndPrepareExecutable := findAndPrepareExecutableFunc

	defer func() {
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
		parseFunctionFunc = originalParseFunction
		argsToMapFunc = originalArgsToMap
		findAndPrepareExecutableFunc = originalFindAndPrepareExecutable
	}()

	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "$(testexe)", nil
	}

	parseFunctionFunc = func(cmd string, argsMap metadata.ApackArgsMap) (*outputStruct, error) {
		return &outputStruct{
			executable: "testexe",
			args:       []string{},
		}, nil
	}

	argsToMapFunc = func(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
		return metadata.ApackArgsMap{}, nil
	}

	findAndPrepareExecutableFunc = func(executable string, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
		return nil, errors.New("executable not found")
	}

	apack := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			"testfunc": {
				Function: "$(testexe)",
			},
		},
	}

	params := &metadata.ApackParams{}
	context := &Apack{}

	result, err := context.RunCliFunc("testfunc", apack, params)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "error prepare executable")
}

// TestRunCliFunc_ClearsPackageCwd ensures extensible CLI does not run in the
// package/exe directory returned by prepareExecutable (caller CWD is required
// so relative args like project.slcp resolve correctly).
func TestRunCliFunc_ClearsPackageCwd(t *testing.T) {
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	originalParseFunction := parseFunctionFunc
	originalArgsToMap := argsToMapFunc
	originalFindAndPrepareExecutable := findAndPrepareExecutableFunc
	originalExecuteProgramUntilFinished := executeProgramUntilFinishedFunc

	defer func() {
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
		parseFunctionFunc = originalParseFunction
		argsToMapFunc = originalArgsToMap
		findAndPrepareExecutableFunc = originalFindAndPrepareExecutable
		executeProgramUntilFinishedFunc = originalExecuteProgramUntilFinished
	}()

	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "$(slc) generate ${...arg}", nil
	}
	parseFunctionFunc = func(cmd string, argsMap metadata.ApackArgsMap) (*outputStruct, error) {
		return &outputStruct{executable: "slc", args: []string{"generate", "proj.slcp"}}, nil
	}
	argsToMapFunc = func(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
		return metadata.ApackArgsMap{"arg": []string{"proj.slcp"}}, nil
	}

	packageDir := `C:\Users\egbaykov\.silabs\slt\installs\archive\slc-cli\slc_cli`
	findAndPrepareExecutableFunc = func(executable string, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
		return &metadata.ApackExecutableData{
			Path: executable,
			Args: args,
			Cwd:  packageDir,
		}, nil
	}

	var capturedCwd string
	executeProgramUntilFinishedFunc = func(context *Apack, pe *metadata.ApackExecutableData, consumer metadata.LineConsumer) (*metadata.ApackExecutionResults, error) {
		capturedCwd = pe.Cwd
		return &metadata.ApackExecutionResults{Stdout: ""}, nil
	}

	apack := &metadata.ApackStruct{
		ApackDirectory: packageDir,
		CliContribution: map[string]metadata.CliContribution{
			"generate": {Function: "cli_generate"},
		},
	}

	result, err := (&Apack{}).RunCliFunc("generate", apack, &metadata.ApackParams{
		ArgsString: []string{"proj.slcp"},
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "", capturedCwd)
}

func TestRunCliFunc_InheritStdioSelectsInheritedExecutor(t *testing.T) {
	originalGetApackCommandLineArgs := getApackCommandLineArgsFunc
	originalParseFunction := parseFunctionFunc
	originalArgsToMap := argsToMapFunc
	originalFindAndPrepareExecutable := findAndPrepareExecutableFunc
	originalExecuteProgramUntilFinished := executeProgramUntilFinishedFunc
	originalExecuteProgramInherited := executeProgramInheritedFunc
	defer func() {
		getApackCommandLineArgsFunc = originalGetApackCommandLineArgs
		parseFunctionFunc = originalParseFunction
		argsToMapFunc = originalArgsToMap
		findAndPrepareExecutableFunc = originalFindAndPrepareExecutable
		executeProgramUntilFinishedFunc = originalExecuteProgramUntilFinished
		executeProgramInheritedFunc = originalExecuteProgramInherited
	}()

	getApackCommandLineArgsFunc = func(apack *metadata.ApackStruct, function string) (string, error) {
		return "$(testexe)", nil
	}
	parseFunctionFunc = func(cmd string, argsMap metadata.ApackArgsMap) (*outputStruct, error) {
		return &outputStruct{executable: "testexe"}, nil
	}
	argsToMapFunc = func(cmd string, args []string, slConf string, slt string) (metadata.ApackArgsMap, error) {
		return metadata.ApackArgsMap{}, nil
	}
	findAndPrepareExecutableFunc = func(executable string, args []string, envVars []string, apack metadata.ApackStruct) (*metadata.ApackExecutableData, error) {
		return &metadata.ApackExecutableData{Path: executable}, nil
	}

	pipeCalled := false
	inheritCalled := false
	executeProgramUntilFinishedFunc = func(context *Apack, pe *metadata.ApackExecutableData, consumer metadata.LineConsumer) (*metadata.ApackExecutionResults, error) {
		pipeCalled = true
		return &metadata.ApackExecutionResults{Stdout: "piped"}, nil
	}
	executeProgramInheritedFunc = func(context *Apack, pe *metadata.ApackExecutableData) (*metadata.ApackExecutionResults, error) {
		inheritCalled = true
		return &metadata.ApackExecutionResults{}, nil
	}

	apack := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			"testfunc": {Function: "$(testexe)"},
		},
	}
	context := &Apack{}

	piped, err := context.RunCliFunc("testfunc", apack, &metadata.ApackParams{})
	assert.NoError(t, err)
	assert.Equal(t, "piped", piped.Stdout)
	assert.True(t, pipeCalled)
	assert.False(t, inheritCalled)

	pipeCalled = false
	inherited, err := context.RunCliFunc("testfunc", apack, &metadata.ApackParams{InheritStdio: true})
	assert.NoError(t, err)
	assert.Empty(t, inherited.Stdout)
	assert.False(t, pipeCalled)
	assert.True(t, inheritCalled)
}
