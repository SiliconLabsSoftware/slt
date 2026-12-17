/*******************************************************************************
 * @file
 * @brief Tests detection and management of processes started from package installations.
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

package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slt/slt_core/metadata"
	"slt/slt_libs/util"
	"testing"

	slttestlib "slt/slt_test_lib"

	"github.com/shirou/gopsutil/process"
	"github.com/stretchr/testify/assert"
)

func cleanupRunningTest() {
	processes = process.Processes

}

func TestRunning(t *testing.T) {
	execPath, err := os.Executable()
	assert.NoError(t, err)
	// Package path is the directory containing the test binary so it survives the filter (not the exe path itself).
	pkgDir := filepath.Dir(execPath)
	pkgPathJSON, _ := json.Marshal(pkgDir)
	nonexistingJSON, _ := json.Marshal("/nonexistingpath")

	// Use execPath as the process map key so it matches getProcessesAtPath lookup (path.Join(exePath))
	// regardless of /private prefix or other platform differences between os.Executable() and process.Exe().
	proc, err := process.NewProcess(int32(os.Getpid()))
	assert.NoError(t, err)
	oldGetSystemProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{path.Join(execPath): {proc}}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = oldGetSystemProcesses })

	oldLocate := locateFunc
	t.Cleanup(func() {
		locateFunc = oldLocate
	})
	locateFunc = func(context *Core, args Args) (string, error) {
		return `[{"id":"pkgA","version":"1.0.0","path":` + string(pkgPathJSON) + `}, {"id":"pkgC","version":"1.0.0","path":` + string(nonexistingJSON) + `}]`, nil
	}

	args := Args{"refs": []string{"pkgA"}, "json": true}
	core := Core{util: util.NewUtilAPI()}
	pkgs, err := core.Running(args)
	assert.NotNil(t, err, "expected error from scanning nonexisting path")
	assert.Equal(t, 1, len(pkgs), "expected 1 running package (test binary in pkgA dir)")
	assert.Equal(t, "pkgA", pkgs[0].Id)
}

func TestRunningForTargetUsesSuppliedInstallation(t *testing.T) {
	targetA := slttestlib.TempDir(t)
	targetB := slttestlib.TempDir(t)
	userPackageDir := slttestlib.TempDir(t)
	enginePackageDir := filepath.Join(targetA, "engines", "conan")
	assert.NoError(t, os.MkdirAll(enginePackageDir, 0755))

	userExecutable := filepath.Join(userPackageDir, "user.exe")
	engineExecutable := filepath.Join(enginePackageDir, "engine.exe")
	assert.NoError(t, os.WriteFile(userExecutable, []byte("user"), 0755))
	assert.NoError(t, os.WriteFile(engineExecutable, []byte("engine"), 0755))

	proc, err := process.NewProcess(int32(os.Getpid()))
	assert.NoError(t, err)
	oldGetSystemProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{
			path.Join(userExecutable):   {proc},
			path.Join(engineExecutable): {proc},
		}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = oldGetSystemProcesses })

	pkgs := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "user-package", Version: "1.0.0"}, Path: userPackageDir},
		{Package: metadata.Package{Id: "engine-package", Version: "1.0.0"}, Path: enginePackageDir},
	}
	core := Core{}

	// For target A, its engine package is protected.
	running, err := core.runningForTarget(pkgs, targetA)
	assert.NoError(t, err)
	assert.Len(t, running, 1)
	assert.Equal(t, "user-package", running[0].Id)

	// The same packages can be queried for target B without consulting SltDir.
	// targetA's engine is an ordinary package relative to targetB, so both are reported.
	running, err = core.runningForTarget(pkgs, targetB)
	assert.NoError(t, err)
	assert.Len(t, running, 2)
}

func TestRunningForTargetProcessQueryError(t *testing.T) {
	oldGetSystemProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return nil, errors.New("process query failed")
	}
	t.Cleanup(func() { fnGetSystemProcesses = oldGetSystemProcesses })

	running, err := (&Core{}).runningForTarget(nil, slttestlib.TempDir(t))
	assert.Nil(t, running)
	assert.EqualError(t, err, "process query failed")
}

func TestRunningForTargetNoProcesses(t *testing.T) {
	packageDir := slttestlib.TempDir(t)
	oldGetSystemProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = oldGetSystemProcesses })

	running, err := (&Core{}).runningForTarget([]metadata.LocalPackage{{
		Package: metadata.Package{Id: "package", Version: "1.0.0"},
		Path:    packageDir,
	}}, slttestlib.TempDir(t))
	assert.NoError(t, err)
	assert.Empty(t, running)
}

func TestInspectTargetProcessesReturnsExplicitTargetState(t *testing.T) {
	targetSltDir := slttestlib.TempDir(t)
	packageDir := slttestlib.TempDir(t)
	executable := filepath.Join(packageDir, "package.exe")
	assert.NoError(t, os.WriteFile(executable, []byte("package"), 0755))
	proc, err := process.NewProcess(int32(os.Getpid()))
	assert.NoError(t, err)

	oldGetSystemProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{path.Join(executable): {proc}}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = oldGetSystemProcesses })

	pkgs := []metadata.LocalPackage{{
		Package: metadata.Package{Id: "package", Version: "1.0.0"},
		Path:    packageDir,
	}}
	state, err := (&Core{}).inspectTargetProcesses(pkgs, targetSltDir)
	assert.NoError(t, err)
	assert.Equal(t, targetSltDir, state.targetSltDir)
	assert.Equal(t, pkgs, state.packages)
	assert.Len(t, state.running, 1)
	assert.Equal(t, "package", state.running[0].Id)
}

func TestStopTargetProcessesSkipsEmptyState(t *testing.T) {
	oldGetSystemProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		t.Fatal("empty target state must not query system processes")
		return nil, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = oldGetSystemProcesses })

	err := (&Core{}).stopTargetProcesses(targetProcessState{targetSltDir: slttestlib.TempDir(t)})
	assert.NoError(t, err)
}

func TestStopRunningForTargetUsesSuppliedInstallation(t *testing.T) {
	targetA := slttestlib.TempDir(t)
	targetB := slttestlib.TempDir(t)
	enginePackageDir := filepath.Join(targetA, "engines", "conan")
	assert.NoError(t, os.MkdirAll(enginePackageDir, 0755))
	engineExecutable := filepath.Join(enginePackageDir, "engine.exe")
	assert.NoError(t, os.WriteFile(engineExecutable, []byte("engine"), 0755))

	proc, err := process.NewProcess(int32(os.Getpid()))
	assert.NoError(t, err)
	oldGetSystemProcesses := fnGetSystemProcesses
	oldTerminate := processTerminate
	oldKill := processKill
	oldPIDExists := pidExistsFn
	oldDelay := stopRetryDelay
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{path.Join(engineExecutable): {proc}}, nil
	}
	var terminated []int32
	processTerminate = func(p *process.Process) error {
		terminated = append(terminated, p.Pid)
		return nil
	}
	processKill = func(*process.Process) error { return nil }
	pidExistsFn = func(int32) (bool, error) { return false, nil }
	stopRetryDelay = 0
	t.Cleanup(func() {
		fnGetSystemProcesses = oldGetSystemProcesses
		processTerminate = oldTerminate
		processKill = oldKill
		pidExistsFn = oldPIDExists
		stopRetryDelay = oldDelay
	})

	pkgs := []metadata.LocalPackage{{
		Package: metadata.Package{Id: "engine-package", Version: "1.0.0"},
		Path:    enginePackageDir,
	}}
	core := Core{}

	// The engine is protected for its own installation, so it is not stopped.
	assert.NoError(t, core.stopRunningForTarget(pkgs, targetA))
	assert.Empty(t, terminated)

	// The same path is not an engine of target B; it is stopped successfully.
	assert.NoError(t, core.stopRunningForTarget(pkgs, targetB))
	assert.Equal(t, []int32{proc.Pid}, terminated)
}

func TestStopRunningForTargetRetriesAndReturnsFailure(t *testing.T) {
	packageDir := slttestlib.TempDir(t)
	executable := filepath.Join(packageDir, "package.exe")
	assert.NoError(t, os.WriteFile(executable, []byte("package"), 0755))
	proc, err := process.NewProcess(int32(os.Getpid()))
	assert.NoError(t, err)

	oldGetSystemProcesses := fnGetSystemProcesses
	oldTerminate := processTerminate
	oldKill := processKill
	oldPIDExists := pidExistsFn
	oldDelay := stopRetryDelay
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{path.Join(executable): {proc}}, nil
	}
	terminateCalls := 0
	killCalls := 0
	processTerminate = func(*process.Process) error {
		terminateCalls++
		return nil
	}
	processKill = func(*process.Process) error {
		killCalls++
		return nil
	}
	pidExistsFn = func(int32) (bool, error) { return true, nil }
	stopRetryDelay = 0
	t.Cleanup(func() {
		fnGetSystemProcesses = oldGetSystemProcesses
		processTerminate = oldTerminate
		processKill = oldKill
		pidExistsFn = oldPIDExists
		stopRetryDelay = oldDelay
	})

	err = (&Core{}).stopRunningForTarget([]metadata.LocalPackage{{
		Package: metadata.Package{Id: "package", Version: "1.0.0"},
		Path:    packageDir,
	}}, slttestlib.TempDir(t))
	assert.ErrorContains(t, err, "could not stop processes after 3 attempts")
	assert.Equal(t, 1, terminateCalls)
	assert.Equal(t, 2, killCalls)
}

func TestGetSystemProcesses(t *testing.T) {
	pid := int32(os.Getpid())
	execPath, _ := os.Executable()
	processesInput := []*process.Process{
		{
			Pid: pid,
		},
	}
	processes = func() ([]*process.Process, error) {
		return processesInput, nil
	}
	t.Cleanup(cleanupRunningTest)

	processMap, err := getSystemProcesses()
	assert.Nil(t, err)
	assert.Equal(t, 1, len(processMap))

	for key, value := range processMap {
		assert.Equal(t, filepath.Base(key), filepath.Base(execPath))
		assert.Len(t, value, 1)
		assert.Equal(t, value[0].Pid, pid)
		break
	}
}

func TestGetSystemProcessesError(t *testing.T) {
	processes = func() ([]*process.Process, error) {
		return nil, errors.New("some get processes error")
	}
	t.Cleanup(cleanupRunningTest)
	processMap, err := getSystemProcesses()
	assert.Nil(t, processMap)
	assert.Equal(t, "could not get processes with error: some get processes error", err.Error())
}

func TestGetSystemProcessesExeError(t *testing.T) {
	processesInput := []*process.Process{
		{
			Pid: -1,
		},
	}
	processes = func() ([]*process.Process, error) {
		return processesInput, nil
	}
	t.Cleanup(cleanupRunningTest)

	processMap, err := getSystemProcesses()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(processMap))
}

func TestIsFileExecutable(t *testing.T) {
	tmpDir := slttestlib.TempDir(t)
	nonExecFile := filepath.Join(tmpDir, "nonExecFile")
	os.WriteFile(nonExecFile, []byte("Just some text"), 0644)

	execFile := filepath.Join(tmpDir, "execFile.exe")
	os.WriteFile(execFile, []byte("#!/bin/bash\necho Hello"), 0755)

	d1, _ := os.ReadDir(tmpDir)
	for _, d := range d1 {
		if d.Name() == "execFile.exe" {
			assert.True(t, isFileExecutable(d))
		} else if d.Name() == "nonExecFile" {
			assert.False(t, isFileExecutable(d))
		}
	}
}

func TestGetPackageDirPaths(t *testing.T) {
	// Package without subpackages: only main path
	pkgB := metadata.LocalPackage{
		Path: "path/to/pkgB",
	}
	paths := getPackageDirPaths(pkgB)
	assert.Contains(t, paths, "path/to/pkgB")
	assert.Equal(t, 1, len(paths))

	// Package with subpackages: main path + sub paths (empty sub path excluded)
	pkgA := metadata.LocalPackage{
		Path: "path/to/pkgA",
		Subpackages: []metadata.LocalSubPackage{
			{Id: "pkgA.sub", Path: "path/to/pkgA/sub"},
			{Id: "pkgA.empty", Path: ""},
		},
	}
	paths = getPackageDirPaths(pkgA)
	assert.Contains(t, paths, "path/to/pkgA")
	assert.Contains(t, paths, "path/to/pkgA/sub")
	assert.Equal(t, 2, len(paths))

	// Empty main path is excluded when empty
	pkgEmpty := metadata.LocalPackage{
		Path: "",
		Subpackages: []metadata.LocalSubPackage{
			{Id: "sub", Path: "only/sub"},
		},
	}
	paths = getPackageDirPaths(pkgEmpty)
	assert.Contains(t, paths, "only/sub")
	assert.Equal(t, 1, len(paths))
}

func TestFilterPkgsForRunningList(t *testing.T) {
	exePath, err := os.Executable()
	assert.NoError(t, err)

	sltDir := filepath.Join("test", "slt")
	enginesDir := filepath.Join(sltDir, "engines")

	pkgCurrentExe := metadata.LocalPackage{
		Package: metadata.Package{Id: "current-exe", Version: "1.0.0"},
		Path:    exePath,
	}
	pkgUnderEngines := metadata.LocalPackage{
		Package: metadata.Package{Id: "system-pkg", Version: "1.0.0"},
		Path:    filepath.Join(enginesDir, "some-engine"),
	}
	pkgUser := metadata.LocalPackage{
		Package: metadata.Package{Id: "user-pkg", Version: "1.0.0"},
		Path:    "/user/path/pkg",
	}

	// All three input; current exe and engine package are filtered out
	pkgs := []metadata.LocalPackage{pkgCurrentExe, pkgUnderEngines, pkgUser}
	out := filterPkgsForRunningList(pkgs, sltDir)
	assert.Len(t, out, 1)
	assert.Equal(t, "user-pkg", out[0].Id)
	assert.Equal(t, "/user/path/pkg", out[0].Path)

	// Only current exe and engine package: result is empty
	out = filterPkgsForRunningList([]metadata.LocalPackage{pkgCurrentExe, pkgUnderEngines}, sltDir)
	assert.Empty(t, out)

	// Path that contains engines dir but is not exactly under it (edge case: engines as substring)
	pkgFakeEngines := metadata.LocalPackage{
		Package: metadata.Package{Id: "fake-engines", Version: "1.0.0"},
		Path:    filepath.Join("/other", enginesDir, "nested"),
	}
	out = filterPkgsForRunningList([]metadata.LocalPackage{pkgFakeEngines}, sltDir)
	assert.Empty(t, out)

	// Empty sltDir: enginesDir is "engines", so path containing "engines" is filtered
	out = filterPkgsForRunningList([]metadata.LocalPackage{pkgUnderEngines}, "")
	assert.Empty(t, out)

	// System package type is always filtered out (check before exePath/enginesDir)
	pkgSystemType := metadata.LocalPackage{
		Package: metadata.Package{Id: "some-system", Version: "1.0.0", PackageType: metadata.PackageTypeSystem},
		Path:    "/some/path/outside/engines",
	}
	out = filterPkgsForRunningList([]metadata.LocalPackage{pkgSystemType, pkgUser}, sltDir)
	assert.Len(t, out, 1)
	assert.Equal(t, "user-pkg", out[0].Id)

	// slt-cli and simplicity-installer by id are always filtered out (check before exePath/enginesDir)
	pkgSltCli := metadata.LocalPackage{
		Package: metadata.Package{Id: "slt-cli", Version: "1.0.0"},
		Path:    "/usr/local/bin/slt",
	}
	pkgSimplicityInstaller := metadata.LocalPackage{
		Package: metadata.Package{Id: "simplicity-installer", Version: "1.0.0"},
		Path:    "/Applications/Simplicity Installer.app",
	}
	out = filterPkgsForRunningList([]metadata.LocalPackage{pkgSltCli, pkgSimplicityInstaller, pkgUser}, sltDir)
	assert.Len(t, out, 1)
	assert.Equal(t, "user-pkg", out[0].Id)
}

func TestGetExecutableFiles(t *testing.T) {
	tmpDir := slttestlib.TempDir(t)
	nonExecFile := filepath.Join(tmpDir, "nonExecFile")
	os.WriteFile(nonExecFile, []byte("Just some text"), 0644)

	execFile := filepath.Join(tmpDir, "execFile.exe")
	os.WriteFile(execFile, []byte("#!/bin/bash\necho Hello"), 0755)

	executables, err := getExecutableFiles(tmpDir)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(executables))
	assert.Contains(t, executables, execFile)
}

func TestGetExecutableFilesError(t *testing.T) {
	executables, err := getExecutableFiles("/path/that/does/not/exist")
	assert.NotNil(t, err)
	assert.Nil(t, executables)
}

func TestGetProcessesForPackage(t *testing.T) {
	tmpDir := slttestlib.TempDir(t)
	execFile := filepath.Join(tmpDir, "execFile.exe")
	os.WriteFile(execFile, []byte("#!/bin/bash\necho Hello"), 0755)
	pid := int32(1234)

	processMap := map[string][]*process.Process{
		path.Join(execFile): {{Pid: pid}},
	}
	pkg := metadata.LocalPackage{
		Path: tmpDir,
	}
	procs, err := getProcessesForPackage(processMap, pkg, nil)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(procs))
	assert.Equal(t, pid, procs[0].Pid)

	// No matching processes: use an existing dir with no executables in processMap
	emptyDir := slttestlib.TempDir(t)
	pkgNoMatch := metadata.LocalPackage{Path: emptyDir}
	procs, err = getProcessesForPackage(processMap, pkgNoMatch, nil)
	assert.Nil(t, err)
	assert.Equal(t, 0, len(procs))
}

func TestGetSltProcesses(t *testing.T) {
	tmpDir := slttestlib.TempDir(t)
	execFile := filepath.Join(tmpDir, "execFile.exe")
	os.WriteFile(execFile, []byte("#!/bin/bash\necho Hello"), 0755)
	pid := int32(os.Getpid())

	processMap := map[string][]*process.Process{
		path.Join(execFile): {{
			Pid: pid,
		}},
	}

	pkgA := metadata.LocalPackage{
		Path: path.Join(tmpDir),
		Subpackages: []metadata.LocalSubPackage{
			{
				Id:   "pkgA.sub",
				Path: "path/to/pkgA/sub",
			},
		},
	}
	pkgB := metadata.LocalPackage{
		Path: "path/to/pkgB",
	}
	pkgC := metadata.LocalPackage{
		Path: "path/to/pkgC",
		Subpackages: []metadata.LocalSubPackage{
			{
				Id:   "pkgC.sub",
				Path: path.Join(tmpDir),
			},
		},
	}
	pkgs := []metadata.LocalPackage{pkgA, pkgB, pkgC}

	runningPkgs, err := getSltProcesses(processMap, pkgs)
	assert.NotNil(t, err)
	assert.Equal(t, 2, len(runningPkgs))
	assert.Equal(t, pkgA.Id, runningPkgs[0].Id)
	assert.Equal(t, pkgA.Path, runningPkgs[0].Path)
	assert.Len(t, runningPkgs[0].Processes, 1)
	assert.Equal(t, pid, runningPkgs[0].Processes[0].Pid)
	assert.Equal(t, pkgC.Id, runningPkgs[1].Id)
	assert.Len(t, runningPkgs[1].Processes, 1)
}

func TestRunningErrors(t *testing.T) {
	locateFuncOri := locateFunc
	processesOri := processes
	defer func() {
		locateFunc = locateFuncOri
		processes = processesOri
	}()
	locateFunc = func(context *Core, args Args) (string, error) {
		return "", errors.New("locateFunc error")
	}
	core := Core{util: util.NewUtilAPI()}
	args := Args{
		"ids":  []string{},
		"refs": []string{},
	}

	ret, err := core.Running(args)
	assert.Nil(t, ret)
	assert.EqualError(t, err, "locateFunc error")

	locateFunc = func(context *Core, args Args) (string, error) {
		return "blah", nil
	}
	ret, err = core.Running(args)
	assert.Nil(t, ret)
	assert.Contains(t, err.Error(), "failed to unmarshal pkgs string")

	locateFunc = func(context *Core, args Args) (string, error) {
		return "[]", nil
	}
	processes = func() ([]*process.Process, error) {
		return nil, errors.New("processes error")
	}
	ret, err = core.Running(args)
	assert.Nil(t, ret)
	assert.Contains(t, err.Error(), "could not get processes with error")
}

// getProcessesAtPath with cache: first call fills cache, second call returns cached result
func TestGetProcessesAtPathCache(t *testing.T) {
	tmpDir := slttestlib.TempDir(t)
	execFile := filepath.Join(tmpDir, "execFile.exe")
	os.WriteFile(execFile, []byte("#!/bin/bash\necho Hello"), 0755)
	pid := int32(1234)
	processMap := map[string][]*process.Process{
		path.Join(execFile): {{Pid: pid}},
	}
	cache := make(pathProcessCache)

	procs1, err1 := getProcessesAtPath(processMap, tmpDir, cache)
	assert.Nil(t, err1)
	assert.Len(t, procs1, 1)
	assert.Equal(t, pid, procs1[0].Pid)
	assert.Len(t, cache, 1)
	assert.Contains(t, cache, tmpDir)

	// Second call with same dirPath returns from cache (no second getExecutableFiles)
	procs2, err2 := getProcessesAtPath(processMap, tmpDir, cache)
	assert.Nil(t, err2)
	assert.Equal(t, procs1, procs2)
}

// getProcessesAtPath with cache=nil does not store
func TestGetProcessesAtPathNoCache(t *testing.T) {
	tmpDir := slttestlib.TempDir(t)
	execFile := filepath.Join(tmpDir, "exe.exe")
	os.WriteFile(execFile, []byte("x"), 0755)
	processMap := map[string][]*process.Process{path.Join(execFile): {{Pid: 1}}}

	procs, err := getProcessesAtPath(processMap, tmpDir, nil)
	assert.Nil(t, err)
	assert.Len(t, procs, 1)
}

// isTopLevel: process with no parent (or Parent error) is top-level -> true
func TestIsTopLevelNoParent(t *testing.T) {
	// Use current process; with empty sltExeSet, parent not in set -> top-level
	proc, err := process.NewProcess(int32(os.Getpid()))
	assert.Nil(t, err)
	got := isTopLevel(proc, sltExeSet{})
	assert.True(t, got)
}

// isTopLevel: parent not in sltExe -> true (top-level)
func TestIsTopLevelParentNotInSlt(t *testing.T) {
	proc, err := process.NewProcess(int32(os.Getpid()))
	assert.Nil(t, err)
	sltExe := sltExeSet{"/other/exe": struct{}{}}
	got := isTopLevel(proc, sltExe)
	assert.True(t, got)
}

// processInfoFromProc returns Pid and Name when available
func TestProcessInfoFromProc(t *testing.T) {
	proc, err := process.NewProcess(int32(os.Getpid()))
	assert.Nil(t, err)
	info := processInfoFromProc(proc)
	assert.Equal(t, int32(os.Getpid()), info.Pid)
	// Name may or may not be set depending on platform
}

// StopRunning: locateFunc error
func TestStopRunningLocateError(t *testing.T) {
	oldLocate := locateFunc
	defer func() { locateFunc = oldLocate }()
	locateFunc = func(context *Core, args Args) (string, error) {
		return "", errors.New("locate error")
	}
	core := Core{util: util.NewUtilAPI()}
	err := core.StopRunning(Args{"refs": []string{"pkg/1.0.0"}})
	assert.NotNil(t, err)
	assert.EqualError(t, err, "locate error")
}

// StopRunning: unmarshal error
func TestStopRunningUnmarshalError(t *testing.T) {
	oldLocate := locateFunc
	oldProcesses := processes
	defer func() {
		locateFunc = oldLocate
		processes = oldProcesses
	}()
	locateFunc = func(context *Core, args Args) (string, error) {
		return "not json", nil
	}
	processes = func() ([]*process.Process, error) {
		return []*process.Process{}, nil
	}
	core := Core{util: util.NewUtilAPI()}
	err := core.StopRunning(Args{"refs": []string{"pkg/1.0.0"}})
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to unmarshal pkgs string")
}

// StopRunning: getSystemProcesses error
func TestStopRunningGetProcessesError(t *testing.T) {
	oldLocate := locateFunc
	oldProcesses := processes
	defer func() {
		locateFunc = oldLocate
		processes = oldProcesses
	}()
	locateFunc = func(context *Core, args Args) (string, error) {
		return "[]", nil
	}
	processes = func() ([]*process.Process, error) {
		return nil, errors.New("processes error")
	}
	core := Core{util: util.NewUtilAPI()}
	err := core.StopRunning(Args{"refs": []string{}})
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "could not get system processes")
}

// StopRunning: success with no running processes (nothing to terminate)
func TestStopRunningSuccessNoRunning(t *testing.T) {
	oldLocate := locateFunc
	oldProcesses := processes
	defer func() {
		locateFunc = oldLocate
		processes = oldProcesses
	}()
	// Package with path that does not exist -> getExecutableFiles errors, no procs to terminate
	locateFunc = func(context *Core, args Args) (string, error) {
		return fmt.Sprintf(`[{"id":"pkg","version":"1.0.0","path":"%s"}]`, path.Join("/nonexistent")), nil
	}
	pid := int32(os.Getpid())
	processes = func() ([]*process.Process, error) {
		p, _ := process.NewProcess(pid)
		return []*process.Process{p}, nil
	}
	core := Core{util: util.NewUtilAPI()}
	err := core.StopRunning(Args{"refs": []string{"pkg/1.0.0"}})
	assert.Nil(t, err)
}

// stopTopLevelProcesses: terminate fails -> error with "terminate PID" and joined errs
func TestStopTopLevelProcessesTerminateError(t *testing.T) {
	proc, err := process.NewProcess(int32(os.Getpid()))
	assert.Nil(t, err)
	withProcs := []pkgProcs{{
		pkg:   metadata.LocalPackage{Package: metadata.Package{Id: "pkg", Version: "1.0.0"}, Path: "/any"},
		procs: []*process.Process{proc},
	}}
	terminateErr := errors.New("terminate failed")
	err = stopTopLevelProcesses(withProcs, sltExeSet{}, func(*process.Process) error { return terminateErr })
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "terminate PID")
	assert.Contains(t, err.Error(), "terminate failed")
}

// uniqueProcessesByPID: empty withProcs -> empty slice
func TestUniqueProcessesByPIDEmpty(t *testing.T) {
	got := uniqueProcessesByPID(nil)
	assert.Empty(t, got)
	got = uniqueProcessesByPID([]pkgProcs{})
	assert.Empty(t, got)
}

// uniqueProcessesByPID: deduplicates by PID across packages
func TestUniqueProcessesByPIDDeduplicates(t *testing.T) {
	proc, _ := process.NewProcess(int32(os.Getpid()))
	withProcs := []pkgProcs{
		{pkg: metadata.LocalPackage{}, procs: []*process.Process{proc}},
		{pkg: metadata.LocalPackage{}, procs: []*process.Process{proc}},
	}
	got := uniqueProcessesByPID(withProcs)
	assert.Len(t, got, 1)
	assert.Equal(t, proc.Pid, got[0].Pid)
}

// stillRunningPids: pidExistsFn returns false for all -> empty
func TestStillRunningPidsNone(t *testing.T) {
	orig := pidExistsFn
	defer func() { pidExistsFn = orig }()
	pidExistsFn = func(pid int32) (bool, error) { return false, nil }
	proc, _ := process.NewProcess(int32(os.Getpid()))
	got := stillRunningPids([]*process.Process{proc})
	assert.Empty(t, got)
}

// stillRunningPids: pidExistsFn returns true for given PID -> that PID returned
func TestStillRunningPidsSome(t *testing.T) {
	orig := pidExistsFn
	defer func() { pidExistsFn = orig }()
	pidExistsFn = func(pid int32) (bool, error) {
		return pid == 42, nil
	}
	procs := []*process.Process{{Pid: 41}, {Pid: 42}, {Pid: 43}}
	got := stillRunningPids(procs)
	assert.Equal(t, []int32{42}, got)
}

// stopAllProcessesWithRetry: empty withProcs -> nil
func TestStopAllProcessesWithRetryEmpty(t *testing.T) {
	err := stopAllProcessesWithRetry(nil, nil, nil)
	assert.NoError(t, err)
	err = stopAllProcessesWithRetry([]pkgProcs{}, nil, nil)
	assert.NoError(t, err)
}

// stopAllProcessesWithRetry: all exit after first terminate (pidExists false) -> nil
func TestStopAllProcessesWithRetrySuccessAfterTerminate(t *testing.T) {
	origTerminate := processTerminate
	origKill := processKill
	origPidExists := pidExistsFn
	origDelay := stopRetryDelay
	defer func() {
		processTerminate = origTerminate
		processKill = origKill
		pidExistsFn = origPidExists
		stopRetryDelay = origDelay
	}()
	processTerminate = func(*process.Process) error { return nil }
	processKill = func(*process.Process) error { return nil }
	pidExistsFn = func(int32) (bool, error) { return false, nil } // none still running after terminate
	stopRetryDelay = 0

	withProcs := []pkgProcs{{
		pkg:   metadata.LocalPackage{},
		procs: []*process.Process{{Pid: 12345}},
	}}
	err := stopAllProcessesWithRetry(withProcs, sltExeSet{}, nil)
	assert.NoError(t, err)
}

// stopAllProcessesWithRetry: still running after 3 attempts -> error with PIDs
func TestStopAllProcessesWithRetryStillRunningAfterThreeAttempts(t *testing.T) {
	origTerminate := processTerminate
	origKill := processKill
	origPidExists := pidExistsFn
	origDelay := stopRetryDelay
	defer func() {
		processTerminate = origTerminate
		processKill = origKill
		pidExistsFn = origPidExists
		stopRetryDelay = origDelay
	}()
	processTerminate = func(*process.Process) error { return nil }
	processKill = func(*process.Process) error { return nil }
	pidExistsFn = func(int32) (bool, error) { return true, nil } // always still running
	stopRetryDelay = 0

	withProcs := []pkgProcs{{
		pkg:   metadata.LocalPackage{},
		procs: []*process.Process{{Pid: 99}},
	}}
	err := stopAllProcessesWithRetry(withProcs, sltExeSet{}, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "could not stop processes after 3 attempts")
	assert.Contains(t, err.Error(), "99")
}

// stopAllProcessesWithRetry: success after second attempt (kill) -> nil
func TestStopAllProcessesWithRetrySuccessAfterKill(t *testing.T) {
	origTerminate := processTerminate
	origKill := processKill
	origPidExists := pidExistsFn
	origDelay := stopRetryDelay
	defer func() {
		processTerminate = origTerminate
		processKill = origKill
		pidExistsFn = origPidExists
		stopRetryDelay = origDelay
	}()
	processTerminate = func(*process.Process) error { return nil }
	processKill = func(*process.Process) error { return nil }
	callCount := 0
	pidExistsFn = func(int32) (bool, error) {
		callCount++
		// still running after attempt 1 (terminate), gone after attempt 2 (first kill)
		return callCount < 2, nil
	}
	stopRetryDelay = 0

	withProcs := []pkgProcs{{
		pkg:   metadata.LocalPackage{},
		procs: []*process.Process{{Pid: 88}},
	}}
	err := stopAllProcessesWithRetry(withProcs, sltExeSet{}, nil)
	assert.NoError(t, err)
}

// StopRunning: success with running processes (stopAllProcessesWithRetry succeeds)
func TestStopRunningSuccessWithRunningProcesses(t *testing.T) {
	oldLocate := locateFunc
	oldProcesses := processes
	oldTerminate := processTerminate
	oldKill := processKill
	oldPidExists := pidExistsFn
	oldDelay := stopRetryDelay
	defer func() {
		locateFunc = oldLocate
		processes = oldProcesses
		processTerminate = oldTerminate
		processKill = oldKill
		pidExistsFn = oldPidExists
		stopRetryDelay = oldDelay
	}()

	execPath, _ := os.Executable()
	pkgDir := filepath.Dir(execPath)
	locateFunc = func(context *Core, args Args) (string, error) {
		pkgs := []metadata.LocalPackage{{
			Package: metadata.Package{Id: "pkg", Version: "1.0.0"},
			Path:    pkgDir,
		}}
		b, _ := json.Marshal(pkgs)
		return string(b), nil
	}
	pid := int32(os.Getpid())
	processes = func() ([]*process.Process, error) {
		p, _ := process.NewProcess(pid)
		return []*process.Process{p}, nil
	}
	processTerminate = func(*process.Process) error { return nil }
	processKill = func(*process.Process) error { return nil }
	pidExistsFn = func(int32) (bool, error) { return false, nil }
	stopRetryDelay = 0

	core := Core{util: util.NewUtilAPI()}
	err := core.StopRunning(Args{"refs": []string{"pkg/1.0.0"}})
	assert.NoError(t, err)
}
