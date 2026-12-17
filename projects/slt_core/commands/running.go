/*******************************************************************************
 * @file
 * @brief Detection and management of processes started from package installations.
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

//Package commands implementation
package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slt/slt_core/metadata"
	"time"

	"github.com/shirou/gopsutil/process"
)

var processes = process.Processes
var locateFunc = func(context *Core, args Args) (string, error) {
	return context.Locate(args)
}
var processTerminate = func(p *process.Process) error { return p.Terminate() }
var processKill = func(p *process.Process) error { return p.Kill() }

// stopRetryDelay is the delay between terminate/kill attempts (tests can override).
var stopRetryDelay = 500 * time.Millisecond

// pidExistsFn checks whether a process exists; tests can override for deterministic behavior.
var pidExistsFn = process.PidExists

// fnGetSystemProcesses returns the system process map; tests can override for deterministic behavior.
var fnGetSystemProcesses = func() (map[string][]*process.Process, error) { return getSystemProcesses() }

// targetProcessState is the process state for one explicitly selected
// installation. It is intentionally package-private until an installation
// command needs to expose this information across the Core/CLI boundary.
// Neither inspecting nor stopping this state reads or changes catalog active.
type targetProcessState struct {
	targetSltDir string
	packages     []metadata.LocalPackage
	running      []metadata.RunningPackage
}

// Running API implementation, checks for running processes by comparing system processes to paths from locate command.
func (context *Core) Running(args Args) ([]metadata.RunningPackage, error) {
	if context.progressInfo != nil {
		context.progressInfo.ReportProgess("Checking for running processes...")
	}
	locateArgs := Args{
		"ids":  args["ids"],
		"json": true,
	}

	if _, ok := args["refs"]; ok {
		locateArgs["ids"] = args["refs"]
	}
	locateArgs[metadata.ArgLimitLatestVersion] = true

	pkgsStr, err := locateFunc(context, locateArgs)
	if err != nil {
		return nil, err
	}

	var pkgs []metadata.LocalPackage

	if err := json.Unmarshal([]byte(pkgsStr), &pkgs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal pkgs string: %w", err)
	}

	return context.runningForTarget(pkgs, context.util.SltDir())
}

// runningForTarget returns packages from pkgs with processes running under their
// paths. targetSltDir identifies the installation whose protected engines must
// be excluded. It does not read or change the active installation.
func (context *Core) runningForTarget(pkgs []metadata.LocalPackage, targetSltDir string) ([]metadata.RunningPackage, error) {
	pkgs = filterPkgsForRunningList(pkgs, targetSltDir)

	processMap, err := fnGetSystemProcesses()
	if err != nil {
		log.Printf("error getting system process map: %v", err)
		return nil, err
	}
	return getSltProcesses(processMap, pkgs)
}

// inspectTargetProcesses reports running-process state for the supplied
// installation packages and directory. It does not prompt, stop a process,
// mutate the catalog, or resolve a different active installation.
func (context *Core) inspectTargetProcesses(pkgs []metadata.LocalPackage, targetSltDir string) (targetProcessState, error) {
	state := targetProcessState{
		targetSltDir: targetSltDir,
		packages:     pkgs,
	}
	running, err := context.runningForTarget(pkgs, targetSltDir)
	if err != nil {
		return state, err
	}
	state.running = running
	return state, nil
}

// filterPkgsForRunningList excludes packages that should not be shown or stopped when listing/stopping
// running processes: system package type, simplicity-installer/slt-cli by id, the current executable,
// and packages under sltDir/engines, matching uninstall and update behavior.
func filterPkgsForRunningList(pkgs []metadata.LocalPackage, sltDir string) []metadata.LocalPackage {
	exePath, err := os.Executable()
	if err != nil {
		exePath = ""
	}
	enginesDir := filepath.Join(sltDir, "engines")
	out := make([]metadata.LocalPackage, 0, len(pkgs))
	for _, p := range pkgs {
		if p.Id == "simplicity-installer" || p.Id == "slt-cli" {
			continue
		}
		if isProtectedPackage(p, exePath, enginesDir) {
			continue
		}
		out = append(out, p)
	}
	return out
}

// processMapByPath maps executable path to all processes running that executable
// (e.g. on Windows a parent and its children may share the same exe path).
func getSystemProcesses() (map[string][]*process.Process, error) {
	processes, err := processes()
	if err != nil {
		err = fmt.Errorf("could not get processes with error: %v", err)
		log.Println(err)
		return nil, err
	}

	processMap := make(map[string][]*process.Process)
	for _, p := range processes {
		exe, err := p.Exe()
		if err != nil {
			continue
		}
		key := path.Join(exe)
		processMap[key] = append(processMap[key], p)
	}
	return processMap, nil
}

func isFileExecutable(d os.DirEntry) bool {
	if d.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return filepath.Ext(d.Name()) == ".exe"
	}
	info, err := d.Info()
	if err != nil {
		err = fmt.Errorf("could not get info for file %s: %v", d.Name(), err)
		log.Println(err)
		return false
	}
	mode := info.Mode()
	return mode&0111 != 0
}

// getPackageDirPaths returns the set of directory paths to scan for a package (main path + subpackage paths).
func getPackageDirPaths(pkg metadata.LocalPackage) map[string]struct{} {
	paths := make(map[string]struct{})
	if pkg.Path != "" {
		paths[pkg.Path] = struct{}{}
	}
	for _, sub := range pkg.Subpackages {
		if sub.Path != "" {
			paths[sub.Path] = struct{}{}
		}
	}
	return paths
}

func getExecutableFiles(dirPath string) ([]string, error) {
	var executables []string
	err := filepath.WalkDir(dirPath, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if isFileExecutable(d) {
			executables = append(executables, path)
		}
		return nil
	})
	if err != nil {
		err = fmt.Errorf("could not get executable files with error %s: %v", dirPath, err)
		log.Println(err)
		return nil, err
	}
	return executables, nil
}

// pathProcessCache maps a directory path to the list of running processes found there.
// Used so multiple packages sharing the same path are only scanned once.
type pathProcessCache map[string][]*process.Process

// getProcessesAtPath scans dirPath for executables, matches against processMap, returns all processes found there.
// Result is stored in cache[dirPath] when cache is non-nil.
func getProcessesAtPath(processMap map[string][]*process.Process, dirPath string, cache pathProcessCache) ([]*process.Process, error) {
	if cache != nil {
		if procs, ok := cache[dirPath]; ok {
			return procs, nil
		}
	}
	executables, curErr := getExecutableFiles(dirPath)
	if curErr != nil {
		log.Printf("error reading dir %s: %v", dirPath, curErr)
		return nil, curErr
	}
	var procs []*process.Process
	for _, exePath := range executables {
		key := path.Join(exePath)
		for _, proc := range processMap[key] {
			procs = append(procs, proc)
		}
	}
	if cache != nil {
		cache[dirPath] = procs
	}
	return procs, nil
}

// getProcessesForPackage returns all running processes whose executable is under the package's paths.
// Processes are deduplicated by PID. When cache is non-nil, each path is only scanned once (shared across packages).
// Errors from scanning dirs are logged and joined into the returned error.
func getProcessesForPackage(processMap map[string][]*process.Process, pkg metadata.LocalPackage, cache pathProcessCache) ([]*process.Process, error) {
	dirPaths := getPackageDirPaths(pkg)
	seenPID := make(map[int32]struct{})
	var procs []*process.Process
	var err error
	for dirPath := range dirPaths {
		pathProcs, curErr := getProcessesAtPath(processMap, dirPath, cache)
		if curErr != nil {
			err = errors.Join(err, curErr)
			continue
		}
		for _, proc := range pathProcs {
			if _, ok := seenPID[proc.Pid]; !ok {
				seenPID[proc.Pid] = struct{}{}
				procs = append(procs, proc)
			}
		}
	}
	return procs, err
}

// sltExeSet is the set of executable paths that belong to SLT packages (for top-level filtering).
type sltExeSet map[string]struct{}

// isTopLevel returns true if proc is a top-level SLT process. The caller only passes
// processes already known to be SLT; we check whether the parent is in the SLT set—
// if there is no parent or the parent is not SLT, this process is top-level.
func isTopLevel(proc *process.Process, sltExe sltExeSet) bool {
	parent, err := proc.Parent()
	if err != nil || parent == nil {
		return true
	}
	parentExe, err := parent.Exe()
	if err != nil {
		return true
	}
	key := path.Join(parentExe)
	_, isSlt := sltExe[key]
	return !isSlt
}

// processInfoFromProc returns ProcessInfo for a process (PID and name).
func processInfoFromProc(proc *process.Process) metadata.ProcessInfo {
	info := metadata.ProcessInfo{Pid: proc.Pid}
	if name, err := proc.Name(); err == nil {
		info.Name = name
	}
	return info
}

// pkgProcs holds a package and its running SLT processes (before top-level filter).
type pkgProcs struct {
	pkg   metadata.LocalPackage
	procs []*process.Process
}

// getSltPackagesWithProcesses returns packages that have running SLT processes, the
// full process list per package, and the set of all SLT executable paths.
func getSltPackagesWithProcesses(processMap map[string][]*process.Process, pkgs []metadata.LocalPackage) ([]pkgProcs, sltExeSet, error) {
	visited := make(pathProcessCache)
	var withProcs []pkgProcs
	var err error
	for i := range pkgs {
		if pkgs[i].Hidden || pkgs[i].PackageType == "sdk" {
			continue
		}
		procs, curErr := getProcessesForPackage(processMap, pkgs[i], visited)
		if curErr != nil {
			err = errors.Join(err, curErr)
		}
		if len(procs) > 0 {
			withProcs = append(withProcs, pkgProcs{pkg: pkgs[i], procs: procs})
		}
	}
	sltExe := make(sltExeSet)
	for _, wp := range withProcs {
		for _, p := range wp.procs {
			exe, e := p.Exe()
			if e == nil {
				sltExe[path.Join(exe)] = struct{}{}
			}
		}
	}
	return withProcs, sltExe, err
}

func getSltProcesses(processMap map[string][]*process.Process, pkgs []metadata.LocalPackage) ([]metadata.RunningPackage, error) {
	withProcs, sltExe, err := getSltPackagesWithProcesses(processMap, pkgs)
	var runningPkgs []metadata.RunningPackage
	for _, wp := range withProcs {
		var topLevel []metadata.ProcessInfo
		for _, p := range wp.procs {
			if isTopLevel(p, sltExe) {
				topLevel = append(topLevel, processInfoFromProc(p))
			}
		}
		if len(topLevel) == 0 {
			for _, p := range wp.procs {
				topLevel = append(topLevel, processInfoFromProc(p))
			}
		}
		runningPkgs = append(runningPkgs, metadata.RunningPackage{LocalPackage: wp.pkg, Processes: topLevel})
	}
	return runningPkgs, err
}

// StopRunning stops all SLT processes for the packages identified by args (refs or ids).
// It tries up to three times: first Terminate, then Kill twice, with a delay between attempts.
// If any process is still running after three attempts, returns an error.
func (context *Core) StopRunning(args Args) error {
	locateArgs := Args{
		"ids":  args["ids"],
		"json": true,
	}
	if _, ok := args["refs"]; ok {
		locateArgs["ids"] = args["refs"]
	}

	pkgsStr, err := locateFunc(context, locateArgs)
	if err != nil {
		return err
	}

	var pkgs []metadata.LocalPackage
	if err := json.Unmarshal([]byte(pkgsStr), &pkgs); err != nil {
		return fmt.Errorf("failed to unmarshal pkgs string: %w", err)
	}

	return context.stopRunningForTarget(pkgs, context.util.SltDir())
}

// stopRunningForTarget stops processes belonging to pkgs for an explicit
// installation target. targetSltDir identifies protected engines to exclude;
// the helper neither reads nor changes the active installation.
func (context *Core) stopRunningForTarget(pkgs []metadata.LocalPackage, targetSltDir string) error {
	pkgs = filterPkgsForRunningList(pkgs, targetSltDir)

	processMap, err := fnGetSystemProcesses()
	if err != nil {
		return fmt.Errorf("could not get system processes: %w", err)
	}

	withProcs, sltExe, _ := getSltPackagesWithProcesses(processMap, pkgs)
	var reportProgress func(string)
	if context.progressInfo != nil {
		reportProgress = func(s string) { context.progressInfo.ReportProgess(s) }
	}
	if len(withProcs) > 0 && reportProgress != nil {
		reportProgress("Stopping running processes...")
	}
	return stopAllProcessesWithRetry(withProcs, sltExe, reportProgress)
}

// stopTargetProcesses stops processes for a previously inspected target with
// running processes. The system process map is deliberately read again so
// processes started after that non-empty inspection are handled too.
// Caller-owned confirmation belongs above this helper, not in Core's
// target-process contract.
func (context *Core) stopTargetProcesses(state targetProcessState) error {
	if len(state.running) == 0 {
		return nil
	}
	return context.stopRunningForTarget(state.packages, state.targetSltDir)
}

// uniqueProcessesByPID returns all processes from withProcs deduplicated by PID.
func uniqueProcessesByPID(withProcs []pkgProcs) []*process.Process {
	seen := make(map[int32]struct{})
	var out []*process.Process
	for _, wp := range withProcs {
		for _, p := range wp.procs {
			if _, ok := seen[p.Pid]; ok {
				continue
			}
			seen[p.Pid] = struct{}{}
			out = append(out, p)
		}
	}
	return out
}

// stillRunningPids returns PIDs from procs that still exist on the system.
func stillRunningPids(procs []*process.Process) []int32 {
	var pids []int32
	for _, p := range procs {
		exists, err := pidExistsFn(p.Pid)
		if err == nil && exists {
			pids = append(pids, p.Pid)
		}
	}
	return pids
}

// stopAllProcessesWithRetry stops all processes in withProcs. First attempt: Terminate only top-level
// processes; second and third: Kill all still-running (top-level and children). Waits stopRetryDelay
// between attempts. reportProgress, if non-nil, is called with status messages before each attempt.
// Returns an error if any process is still running after three attempts.
func stopAllProcessesWithRetry(withProcs []pkgProcs, sltExe sltExeSet, reportProgress func(string)) error {
	allProcs := uniqueProcessesByPID(withProcs)
	if len(allProcs) == 0 {
		return nil
	}

	topLevelProcs := make([]*process.Process, 0, len(allProcs))
	for _, p := range allProcs {
		if isTopLevel(p, sltExe) {
			topLevelProcs = append(topLevelProcs, p)
		}
	}

	applyToProcs := func(procs []*process.Process, fn func(*process.Process) error) {
		for _, p := range procs {
			_ = fn(p) // best-effort; we check still-running after
		}
	}

	procsByPID := make(map[int32]*process.Process)
	for _, p := range allProcs {
		procsByPID[p.Pid] = p
	}

	// Attempt 1: Terminate only top-level processes (children may exit when parent gets SIGTERM)
	applyToProcs(topLevelProcs, processTerminate)
	time.Sleep(stopRetryDelay)
	still := stillRunningPids(allProcs)
	if len(still) == 0 {
		return nil
	}

	// Attempt 2: Kill all still-running (top-level and any children)
	if reportProgress != nil {
		reportProgress("Killing still-running processes...")
	}
	procs2 := make([]*process.Process, 0, len(still))
	for _, pid := range still {
		procs2 = append(procs2, procsByPID[pid])
	}
	applyToProcs(procs2, processKill)
	time.Sleep(stopRetryDelay)
	still = stillRunningPids(procs2)
	if len(still) == 0 {
		return nil
	}

	// Attempt 3: Kill again
	if reportProgress != nil {
		reportProgress("Killing still-running processes (retry)...")
	}
	procs3 := make([]*process.Process, 0, len(still))
	for _, pid := range still {
		procs3 = append(procs3, procsByPID[pid])
	}
	applyToProcs(procs3, processKill)
	still = stillRunningPids(procs3)
	if len(still) == 0 {
		return nil
	}

	return fmt.Errorf("could not stop processes after 3 attempts (still running PIDs: %v)", still)
}

// stopTopLevelProcesses terminates only top-level processes in withProcs; used by tests.
func stopTopLevelProcesses(withProcs []pkgProcs, sltExe sltExeSet, terminateFn func(*process.Process) error) error {
	var errs []error
	for _, wp := range withProcs {
		for _, proc := range wp.procs {
			if !isTopLevel(proc, sltExe) {
				continue
			}
			if err := terminateFn(proc); err != nil {
				errs = append(errs, fmt.Errorf("terminate PID %d: %w", proc.Pid, err))
			}
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}
