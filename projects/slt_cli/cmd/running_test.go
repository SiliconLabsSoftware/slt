/*******************************************************************************
 * @file
 * @brief Tests CLI inspection and stopping of running package processes.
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
	"io"
	"os"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	slttestlib "slt/slt_test_lib"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// running with no --list nor --stop shows help
func TestRunningShowsHelpWhenNoFlag(t *testing.T) {
	clearAllCommandLine()
	rootCmd.SetArgs([]string{"running"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		// Point Cobra at the captured streams (other tests may have set rootCmd.Out/Err to buffers)
		rootCmd.SetOut(os.Stdout)
		rootCmd.SetErr(os.Stderr)
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
	// Cobra sends help to stderr by default
	helpOutput := stdout + stderr
	assert.Contains(t, helpOutput, "Usage:")
	assert.Contains(t, helpOutput, "running")
	assert.Contains(t, helpOutput, "--list")
	assert.Contains(t, helpOutput, "--stop")
}

// All possible arguments for running are indeed detected and forwarded into the argument map.
func TestRunningSeesAllArgs(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	argsMap := commands.Args{}
	argsMap["refs"] = []string{"pkgA/1.2.3"}
	argsMap[metadata.ArgJsonOutput] = true

	coreAPIMock.EXPECT().Running(argsMap).Times(1).Return([]metadata.RunningPackage{}, nil)

	rootCmd.SetArgs([]string{"running", "--list", "pkgA/1.2.3", "--json"})
	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := rootCmd.Execute()
	w.Close()

	if assert.Nil(t, err) {
		data, _ := io.ReadAll(r)
		assert.Equal(t, "[]\n", string(data))
	}
}

// runListRunning with packages that have Processes (human output)
func TestRunningListRunningWithPackagesAndProcesses(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	argsMap := commands.Args{}
	argsMap["refs"] = []string{}
	argsMap[metadata.ArgJsonOutput] = false

	running := []metadata.RunningPackage{
		{
			LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/path/a"},
			Processes:    []metadata.ProcessInfo{{Pid: 100, Name: "myproc"}, {Pid: 101, Name: ""}},
		},
	}
	coreAPIMock.EXPECT().Running(gomock.Any()).DoAndReturn(func(a commands.Args) ([]metadata.RunningPackage, error) {
		assert.False(t, a[metadata.ArgJsonOutput].(bool))
		return running, nil
	}).Times(1)

	rootCmd.SetArgs([]string{"running", "--list"})
	stdout, _ := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
	assert.Contains(t, stdout, "Running processes:")
	assert.Contains(t, stdout, "Id: pkgA")
	assert.Contains(t, stdout, "Version: 1.0.0")
	assert.Contains(t, stdout, "Path: /path/a")
	assert.Contains(t, stdout, "Process: myproc (PID 100)")
	assert.Contains(t, stdout, "Process: Process (PID 101)")
}

// runStopRunning with explicit refs, json output, success
func TestRunningStopWithRefsJsonSuccess(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	argJsonOutput = true
	defer func() { argJsonOutput = false }()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	coreAPIMock.EXPECT().StopRunning(commands.Args{"refs": []string{"pkgA/1.0.0"}, "json": true}).Return(nil).Times(1)

	rootCmd.SetArgs([]string{"running", "--stop", "pkgA/1.0.0", "--json"})
	stdout, _ := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
	assert.Equal(t, `{"stopped":true}`+"\n", stdout)
}

// runStopRunning with explicit refs, non-json success
func TestRunningStopWithRefsNonJsonSuccess(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	coreAPIMock.EXPECT().StopRunning(commands.Args{"refs": []string{"pkgB"}, "json": true}).Return(nil).Times(1)

	rootCmd.SetArgs([]string{"running", "--stop", "pkgB"})
	stdout, _ := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
	assert.Contains(t, stdout, "Stopped running processes")
}

// runStopRunning with no refs: fetches running then stops all (non-json, no running)
func TestRunningStopNoRefsNoRunningNonJson(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	coreAPIMock.EXPECT().Running(commands.Args{"refs": []string{}, "json": true}).Return([]metadata.RunningPackage{}, nil).Times(1)

	rootCmd.SetArgs([]string{"running", "--stop"})
	stdout, _ := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
	assert.Contains(t, stdout, "No running processes to stop")
}

// runStopRunning with no refs: no running, json output
func TestRunningStopNoRefsNoRunningJson(t *testing.T) {
	clearAllCommandLine()
	argJsonOutput = true
	defer func() { argJsonOutput = false }()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	coreAPIMock.EXPECT().Running(commands.Args{"refs": []string{}, "json": true}).Return([]metadata.RunningPackage{}, nil).Times(1)

	rootCmd.SetArgs([]string{"running", "--stop", "--json"})
	stdout, _ := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
	assert.Equal(t, `{"stopped":false,"message":"No running processes to stop"}`+"\n", stdout)
}

// runStopRunning with no refs: has running processes, then StopRunning called
func TestRunningStopNoRefsWithRunningProcesses(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	running := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/a"}},
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgB", Hidden: true}, Path: "/b"}},
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "sdk", PackageType: "sdk"}, Path: "/sdk"}},
	}
	coreAPIMock.EXPECT().Running(commands.Args{"refs": []string{}, "json": true}).Return(running, nil).Times(1)
	coreAPIMock.EXPECT().StopRunning(commands.Args{"refs": []string{"pkgA/1.0.0"}, "json": true}).Return(nil).Times(1)

	rootCmd.SetArgs([]string{"running", "--stop"})
	slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})
}

// runStopRunning when StopRunning returns error: checkErr exits
func TestRunningStopStopRunningError(t *testing.T) {
	clearAllCommandLine()
	argJsonOutput = true
	defer func() { argJsonOutput = false }()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	coreAPIMock.EXPECT().StopRunning(gomock.Any()).Return(assert.AnError).Times(1)

	exitCalled := false
	origExit := exitFn
	defer func() { exitFn = origExit }()
	exitFn = func(code int) {
		exitCalled = true
		panic("exit")
	}

	rootCmd.SetArgs([]string{"running", "--stop", "pkgA/1.0.0", "--json"})
	func() {
		defer func() {
			if r := recover(); r != nil {
				if s, ok := r.(string); ok && s == "exit" {
					return
				}
				panic(r)
			}
		}()
		_, _ = slttestlib.StealOutErrAndReport(t, func() {
			_ = rootCmd.Execute()
		})
	}()
	assert.True(t, exitCalled, "exitFn should have been called on StopRunning error")
}

// getRunningFiltered returns refs and toStop; excludes current exe and optionally hidden/sdk
func TestGetRunningFiltered(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	exePath, _ := os.Executable()
	running := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: exePath}},  // same as current exe -> excluded
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgB", Version: "2.0.0"}, Path: "/other"}}, // included
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "hidden", Version: "1.0.0", Hidden: true}, Path: "/h"}},
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "sdk", PackageType: "sdk"}, Path: "/sdk"}},
	}
	coreAPIMock.EXPECT().Running(gomock.Any()).Return(running, nil).Times(1)

	refs, toStop, err := getRunningFiltered(commands.Args{"refs": []string{}}, exePath, true)
	assert.Nil(t, err)
	// filterAll=true: current exe excluded, hidden and sdk filtered out, so only pkgB
	assert.Len(t, refs, 1)
	assert.Len(t, toStop, 1)
	assert.Equal(t, []string{"pkgB/2.0.0"}, refs)
	assert.Equal(t, "pkgB", toStop[0].Id)
}

// getRunningFiltered with filterAll false keeps hidden/sdk
func TestGetRunningFilteredFilterAllFalse(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	running := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA"}, Path: "/a"}},
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "hidden", Version: "1.0.0", Hidden: true}, Path: "/h"}},
	}
	coreAPIMock.EXPECT().Running(gomock.Any()).Return(running, nil).Times(1)

	refs, toStop, err := getRunningFiltered(commands.Args{}, "/not/current/exe", false)
	assert.Nil(t, err)
	assert.Len(t, refs, 2)
	assert.Len(t, toStop, 2)
	assert.Contains(t, refs, "pkgA")
	assert.Contains(t, refs, "hidden/1.0.0")
}

// refsToDisplay
func TestRefsToDisplay(t *testing.T) {
	assert.Equal(t, "", refsToDisplay(nil))
	assert.Equal(t, "a", refsToDisplay([]string{"a"}))
	assert.Equal(t, "a, b, c", refsToDisplay([]string{"a", "b", "c"}))
}

// ensureRunningProcessesStopped with argSkipRunningCheck returns nil
func TestEnsureRunningProcessesStoppedSkipCheck(t *testing.T) {
	clearAllCommandLine()
	argSkipRunningCheck = true
	defer func() { argSkipRunningCheck = false }()

	err := ensureRunningProcessesStopped(commands.Args{}, true, "uninstall")
	assert.Nil(t, err)
}

// ensureRunningProcessesStopped non-interactive: no refs -> nil
func TestEnsureRunningProcessesStoppedNonInteractiveNoRefs(t *testing.T) {
	clearAllCommandLine()
	nonInteractive = true
	argSkipRunningCheck = false
	defer func() {
		nonInteractive = false
		argSkipRunningCheck = false
	}()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	exePath, _ := os.Executable()
	coreAPIMock.EXPECT().Running(gomock.Any()).Return([]metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "me"}, Path: exePath}},
	}, nil).Times(1)

	err := ensureRunningProcessesStopped(commands.Args{"refs": []string{}}, true, "uninstall")
	assert.Nil(t, err)
}

// ensureRunningProcessesStopped non-interactive: has refs -> StopRunning called
func TestEnsureRunningProcessesStoppedNonInteractiveHasRefs(t *testing.T) {
	clearAllCommandLine()
	nonInteractive = true
	argSkipRunningCheck = false
	defer func() {
		nonInteractive = false
		argSkipRunningCheck = false
	}()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	coreAPIMock.EXPECT().Running(gomock.Any()).Return([]metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/a"}},
	}, nil).Times(1)
	coreAPIMock.EXPECT().StopRunning(commands.Args{"refs": []string{"pkgA/1.0.0"}, "json": true}).Return(nil).Times(1)

	err := ensureRunningProcessesStopped(commands.Args{"refs": []string{}}, true, "uninstall")
	assert.Nil(t, err)
}

// ensureRunningProcessesStopped interactive: has refs, user accepts, StopRunning succeeds -> nil
func TestEnsureRunningProcessesStoppedInteractiveSuccess(t *testing.T) {
	clearAllCommandLine()
	nonInteractive = false
	argSkipRunningCheck = false
	defer func() {
		nonInteractive = false
		argSkipRunningCheck = false
	}()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	running := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/a"}},
	}
	coreAPIMock.EXPECT().Running(gomock.Any()).Return(running, nil).Times(1)
	coreAPIMock.EXPECT().StopRunning(commands.Args{"refs": []string{"pkgA/1.0.0"}, "json": true}).Return(nil).Times(1)

	origPrompt := promptStopRunningFn
	defer func() { promptStopRunningFn = origPrompt }()
	promptStopRunningFn = func([]metadata.RunningPackage, string) bool { return true }

	err := ensureRunningProcessesStopped(commands.Args{"refs": []string{}}, true, "uninstall")
	assert.Nil(t, err)
}

// ensureRunningProcessesStopped interactive: has refs, user accepts, StopRunning returns error -> error propagated
func TestEnsureRunningProcessesStoppedInteractiveStopRunningError(t *testing.T) {
	clearAllCommandLine()
	nonInteractive = false
	argSkipRunningCheck = false
	defer func() {
		nonInteractive = false
		argSkipRunningCheck = false
	}()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	running := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/a"}},
	}
	coreAPIMock.EXPECT().Running(gomock.Any()).Return(running, nil).Times(1)
	coreAPIMock.EXPECT().StopRunning(gomock.Any()).Return(assert.AnError).Times(1)

	origPrompt := promptStopRunningFn
	defer func() { promptStopRunningFn = origPrompt }()
	promptStopRunningFn = func([]metadata.RunningPackage, string) bool { return true }

	err := ensureRunningProcessesStopped(commands.Args{"refs": []string{}}, true, "uninstall")
	assert.ErrorIs(t, err, assert.AnError)
}

// promptStopRunningFn: user answers Y -> true
func TestPromptStopRunningFnYes(t *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()
	r, w, _ := os.Pipe()
	os.Stdin = r
	w.Write([]byte("y\n"))
	w.Close()

	got := promptStopRunningFn([]metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/a"}, Processes: []metadata.ProcessInfo{{Pid: 42, Name: "proc"}}},
	}, "uninstall")
	assert.True(t, got)
}

// promptStopRunningFn: user answers n -> false
func TestPromptStopRunningFnNo(t *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()
	r, w, _ := os.Pipe()
	os.Stdin = r
	w.Write([]byte("n\n"))
	w.Close()

	got := promptStopRunningFn([]metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/a"}},
	}, "update")
	assert.False(t, got)
}

// promptStopRunningFn: empty read -> false
func TestPromptStopRunningFnEmptyRead(t *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()
	r, w, _ := os.Pipe()
	os.Stdin = r
	w.Close() // no write, so Scan() will get EOF

	got := promptStopRunningFn([]metadata.RunningPackage{{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "x"}, Path: "/x"}}}, "uninstall")
	assert.False(t, got)
}

// runInteractive: getRunningFiltered returns error -> error propagated
func TestRunInteractiveStopOnceRunningError(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	coreAPIMock.EXPECT().Running(gomock.Any()).Return(nil, assert.AnError).Times(1)

	exePath, _ := os.Executable()
	err := runInteractive(commands.Args{}, exePath, true, "uninstall")
	assert.ErrorIs(t, err, assert.AnError)
}

// runInteractive: no packages to stop -> nil
func TestRunInteractiveStopOnceNoPackages(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	exePath, _ := os.Executable()
	coreAPIMock.EXPECT().Running(gomock.Any()).Return([]metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "me"}, Path: exePath}},
	}, nil).Times(1)

	err := runInteractive(commands.Args{}, exePath, true, "uninstall")
	assert.Nil(t, err)
}

// runInteractive: user declines -> error lists packages and processes like the prompt
func TestRunInteractiveStopOnceUserDeclines(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	running := []metadata.RunningPackage{
		{
			LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/a"},
			Processes:    []metadata.ProcessInfo{{Pid: 82663, Name: "sdm-gui"}},
		},
	}
	coreAPIMock.EXPECT().Running(gomock.Any()).Return(running, nil).Times(1)

	origPrompt := promptStopRunningFn
	defer func() { promptStopRunningFn = origPrompt }()
	promptStopRunningFn = func([]metadata.RunningPackage, string) bool { return false }

	exePath, _ := os.Executable()
	err := runInteractive(commands.Args{}, exePath, true, "uninstall")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot proceed")
	assert.Contains(t, err.Error(), "pkgA/1.0.0")
	assert.Contains(t, err.Error(), "sdm-gui")
	assert.Contains(t, err.Error(), "PID 82663")
}

// TestFormatRunningPackagesForDisplay: formats packages and processes like the prompt (metadata package)
func TestFormatRunningPackagesForDisplay(t *testing.T) {
	got := metadata.FormatRunningPackagesForDisplay(nil)
	assert.Empty(t, got)

	got = metadata.FormatRunningPackagesForDisplay([]metadata.RunningPackage{})
	assert.Empty(t, got)

	got = metadata.FormatRunningPackagesForDisplay([]metadata.RunningPackage{
		{
			LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "sdm", Version: "0.101.4"}},
			Processes:    []metadata.ProcessInfo{{Pid: 82663, Name: "sdm-gui"}},
		},
	})
	assert.Contains(t, got, "  sdm/0.101.4")
	assert.Contains(t, got, "    sdm-gui (PID 82663)")

	// empty process name becomes "Process"
	got = metadata.FormatRunningPackagesForDisplay([]metadata.RunningPackage{
		{
			LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkg", Version: "1.0.0"}},
			Processes:    []metadata.ProcessInfo{{Pid: 42, Name: ""}},
		},
	})
	assert.Contains(t, got, "  pkg/1.0.0")
	assert.Contains(t, got, "    Process (PID 42)")
}

// runInteractive: user accepts, StopRunning succeeds -> nil (no re-check loop)
func TestRunInteractiveStopOnceUserAcceptsSuccess(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	running := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/a"}},
	}
	coreAPIMock.EXPECT().Running(gomock.Any()).Return(running, nil).Times(1)
	coreAPIMock.EXPECT().StopRunning(commands.Args{"refs": []string{"pkgA/1.0.0"}, "json": true}).Return(nil).Times(1)

	origPrompt := promptStopRunningFn
	defer func() { promptStopRunningFn = origPrompt }()
	promptStopRunningFn = func([]metadata.RunningPackage, string) bool { return true }

	exePath, _ := os.Executable()
	err := runInteractive(commands.Args{}, exePath, true, "uninstall")
	assert.Nil(t, err)
}

// runInteractive: user accepts, StopRunning returns error -> error propagated
func TestRunInteractiveStopOnceStopRunningError(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	running := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/a"}},
	}
	coreAPIMock.EXPECT().Running(gomock.Any()).Return(running, nil).Times(1)
	coreAPIMock.EXPECT().StopRunning(gomock.Any()).Return(assert.AnError).Times(1)

	origPrompt := promptStopRunningFn
	defer func() { promptStopRunningFn = origPrompt }()
	promptStopRunningFn = func([]metadata.RunningPackage, string) bool { return true }

	exePath, _ := os.Executable()
	err := runInteractive(commands.Args{}, exePath, true, "uninstall")
	assert.ErrorIs(t, err, assert.AnError)
}
