/*******************************************************************************
 * @file
 * @brief Setup of the Conan engine CLI and execution of Conan subprocesses.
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
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

// to set version by build: go build -ldflags "-X slt/slt_engines/conan_engine/cmd.version=0.0.2"
var version = "0.0.1"

// to set timestamp by build: go build -ldflags "-X slt/slt_engines/conan_engine/cmd.conanConfigFilesTimestamp=20260207161407000000336"
var conanConfigFilesTimestamp = "0"
var showVersion = false

// Unit Tests - global vars to capture output/error or
// inject values to control execution
var TestRoot_ExecuteConanCmd_Error_Output string = ""
var TestRoot_ExecuteConanCmd_FullCmd string = ""
var TestRoot_ExecuteConanCmd_ConanExePath string = ""
var TestRoot_ExecuteConanCmd_Cmd1_Output string = ""
var TestRoot_ExecuteConanCmd_Cmd2_Output string = ""
var TestRoot_ExecuteConanCmd_Cmd1_Error string = ""
var TestRoot_ExecuteConanCmd_Cmd2_Error string = ""

func init() {
	rootCmd.PersistentFlags().BoolVar(&showVersion, "version", false, "print version info")

	// add commands with subcommands
	rootCmd.AddCommand(remoteCmd)
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "conan_engine",
	Short: "SLT Conan Installer Engine",
	Long: `SLT Conan Installer Engine provides an interface for maintaining resources 
	managed by Silicon Labs conan packages.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
	Run: func(cmd *cobra.Command, args []string) {
		if showVersion {
			fmt.Fprintf(cmd.OutOrStdout(), "version: %s\n", version)
		} else {
			cmd.Help()
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	// Ensure logger is closed and flushed before exit
	defer CloseLogger()

	// Log which command is being executed
	if len(os.Args) > 1 {
		ConanLog("conan_engine version: %s", version)
		ConanLog("Executing command: %s", os.Args[1])
	}

	err := rootCmd.Execute()
	if err != nil {
		CloseLogger() // Close before os.Exit since defer won't run
		os.Exit(1)
	}
}

//========== HELPER FUNCTIONS =============

/*
Execute conan command and print output to stdout
Input: string with conan command & args to execute

Return: pair of CMD Stdout & Stderr and any error
*/
func ExecuteConanCmd(conanCmdArgs *[]string) (string, error) {
	if CONAN_TESTS_RUNNING {
		// when 2 or more commands executed, clear out previous error msg
		TestRoot_ExecuteConanCmd_Error_Output = ""
	}
	// find path to conan executable
	conanExe := GetConanExePath()
	conanCmd := exec.Command(conanExe, *conanCmdArgs...)
	commandForLog := conanCommandForLog(conanCmd)

	// let user know the command we are about to execute
	cmdExecutionMsg := fmt.Sprintf("Execution: %s\n", commandForLog)
	ConanLog("%v\n", cmdExecutionMsg)
	if CONAN_TESTS_RUNNING {
		fmt.Print(cmdExecutionMsg)
	}

	// execute the command and get the output
	// TODO how to provide output in real time for long running commands, e.g. install

	// create shutdown channel to cancel cmd when interrupt (CTRL+C) is sent
	shutdownCmdChan := make(chan os.Signal, 1)
	signal.Notify(shutdownCmdChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-shutdownCmdChan
		if conanCmd != nil {
			ConanLog("CTRL+C received, conanCmd: %s\n", commandForLog)
			shutdownCmd(conanCmd, commandForLog)
		} else {
			ConanLog("CTRL+C received, no conanCmd")
		}
		CloseLogger()
		os.Exit(0)
	}()

	conanCmd.Env = os.Environ()
	// set CONAN_HOME=<SLT Conan Home Dir> on porcess before executing command
	conanCmd.Env = append(conanCmd.Env, fmt.Sprintf("CONAN_HOME=%s", GetConanHomeDir()))
	ConanLog("Command execution environment vars: %v\n", conanCmd.Env)
	cmdStdoutStderr, err := conanCmd.CombinedOutput()
	ConanLog("Command execution output: %v\n", string(cmdStdoutStderr))
	if err != nil {
		ConanLogError("Command execution error: %v\n", err)
	}

	if CONAN_TESTS_RUNNING {
		cmdOutput := string(cmdStdoutStderr)
		var cmdError error
		// set values for unit test to verify execution
		TestRoot_ExecuteConanCmd_FullCmd = cmdExecutionMsg
		if err != nil {
			TestRoot_ExecuteConanCmd_Error_Output = err.Error()
		}

		testConanCmd := &exec.Cmd{
			Path: "conan",
			Args: append([]string{"conan"}, (*conanCmdArgs)...),
		}
		testCommandForLog := conanCommandForLog(testConanCmd)
		fmt.Fprintf(rootCmd.OutOrStdout(), "Executing: %s", testCommandForLog)

		if len(TestRoot_ExecuteConanCmd_Cmd1_Output) > 0 {
			cmdOutput = TestRoot_ExecuteConanCmd_Cmd1_Output
			// for 2nd command execution
			if len(TestRoot_ExecuteConanCmd_Cmd2_Output) > 0 {
				TestRoot_ExecuteConanCmd_Cmd1_Output = TestRoot_ExecuteConanCmd_Cmd2_Output
			}
		}

		if len(TestRoot_ExecuteConanCmd_Cmd1_Error) > 0 {
			cmdError = errors.New(TestRoot_ExecuteConanCmd_Cmd1_Error)

			// for 2nd command execution
			if len(TestRoot_ExecuteConanCmd_Cmd2_Error) > 0 {
				TestRoot_ExecuteConanCmd_Cmd1_Error = TestRoot_ExecuteConanCmd_Cmd2_Error
			}
		}

		// since conan executable is not available, return from
		// method early to avoid err leading to test failure
		return cmdOutput, cmdError
	} //else {
	//print output (stdout and stderr) to stdout
	//fmt.Printf("%s\n", cmdStdoutStderr)
	//}

	// handle error
	return string(cmdStdoutStderr), err
}

/*
Provide path to conan executable from a source that has an
executable. Sources of executable (by search order) are:
1) {SltConanInstallerEngineDir}/conan/
2) SLT_CONAN_INSTALLATION env var
3) PATH env var

Return: path to conan executable if found; empty string if not found
*/
func GetConanExePath() string {
	// 1. find conan exe is in same directory as this application
	conanExe := GetConanExePathFromSltInstallation()

	// 2. find conan exe using env var SLT_CONAN_INSTALLATION
	if strings.EqualFold(strings.TrimSpace(conanExe), "") {
		conanExe = GetConanExePathFromSltEnvVar()
	}

	// 3. find conan exe using env var PATH
	if strings.EqualFold(strings.TrimSpace(conanExe), "") {

		var err error
		conanExe, err = exec.LookPath("conan")
		if err != nil {
			fmt.Printf("Failed to find conan executable on PATH. Error: %s\n", err.Error())
		}
	}

	return conanExe
}

/*
Provide path to conan executable in SLT Conan installation.

Assumption: relative to this executable, a subdirectory contains the conan
installation with the conan executable, e.g. {currentDirectory}/conan/conan.exe

Return: path to conan executable if found; empty string if not found or error
*/
func GetConanExePathFromSltInstallation() string {
	// get path to this executable
	var currExe string
	var currExeErr error
	if CONAN_TESTS_RUNNING {
		// set up for unit tests
		if len(TestInitialize_ConanEngine_Exe_Path) > 0 {
			currExe = TestInitialize_ConanEngine_Exe_Path
		}

		if len(TestInitialize_ConanEngine_Exe_Path_Err) > 0 {
			currExeErr = errors.New(TestInitialize_ConanEngine_Exe_Path_Err)
		} else {
			currExeErr = nil
		}
		// set up for system tests
		if strings.EqualFold(currExe, "") {
			currExe = TestRoot_ExecuteConanCmd_ConanExePath
			currExeErr = nil
		}
	} else {
		// get path to real SLT conan installer engine executable
		currExe, currExeErr = os.Executable()
	}

	if currExeErr == nil {
		// get path to directory with this executable
		currExeDir := filepath.Dir(currExe)

		// create path to conan executable relative to directory with this executable
		sltConanInstall := AppendConanExeNameToPath(currExeDir)

		if IsConanExeValid(sltConanInstall) {
			return sltConanInstall
		}
	}
	return ""
}

/*
Provide path to conan executable from SLT Conan Environment
Variable SLT_CONAN_INSTALLATION.

ASSUMPTION: environment variable value may contain multiple paths to directories
with conan installation. Searches for conan executable in {dir} or {dir}/conan/.
First conan executable found is used.

@return: path to conan executable if found; empty string if not found or error
*/
func GetConanExePathFromSltEnvVar() string {
	sltEnvVar, isEnvVarSet := os.LookupEnv(ENV_VAR_SLT_CONAN_INSTALLATION)

	if isEnvVarSet {
		// get all paths in env var value
		envVarPaths := filepath.SplitList(sltEnvVar)
		for _, envVarPath := range envVarPaths {
			envVarPath = filepath.Clean(envVarPath)
			// check for exe in {dir}
			conanExePath := filepath.Join(envVarPath, GetConanExeName())
			if IsConanExeValid(conanExePath) {
				return conanExePath
			}
			// check for exe in {dir}/conan/
			conanExePath = AppendConanExeNameToPath(sltEnvVar)
			if IsConanExeValid(conanExePath) {
				return conanExePath
			}
		}
	}

	//fmt.Println("SLT_CONAN_INSTALLATION is not set")
	return ""
}

/*
Append conan executable name to path provided

Return: updated path with conan executable name
*/
func AppendConanExeNameToPath(currExeDir string) string {
	return filepath.Join(currExeDir, "conan", GetConanExeName())
}

/*
Provide conan executable name including OS file extension, if any.

Return: string with name of conan executable
*/
func GetConanExeName() string {
	if IsWindowsOS() {
		return "conan.exe"
	} else {
		return "conan"
	}
}

/*
Verify that path to conan executable exists, is regular file with executable
permission. Note: on Windows, it is assumed file has execute permission.

Return: true if path is valid; false if is not valid or invalid input
*/
func IsConanExeValid(conanExePath string) bool {
	sltConanInstallInfo, sltConanInstallErr := os.Stat(conanExePath)
	if sltConanInstallErr == nil {

		isRegularFile := sltConanInstallInfo.Mode().IsRegular()
		// determine executable perm based on OS
		isExecutable := IsWindowsOS() || (!IsWindowsOS() && sltConanInstallInfo.Mode().Perm()&0001 != 0)

		return isRegularFile && isExecutable
	}

	return false
}

/*
Unit Tests: provides test instance(s) of IExecConanCmd; when a Conan Engine
executes multiple commands, add one for command to this array
*/
var TestConanCmdExecutors []IExecConanCmd

/*
Create IExecConanCmd for executing {conan.exe command}

Production/Dev: provides instance of ExecConanCmd{} for command to execute
Unit Tests: provides test instance(s) from TestConanCmdExecutors[] array;
when a Conan Engine executes mult
*/
func createConanExec() IExecConanCmd {
	// use pre-defined executors for test cases
	if len(TestConanCmdExecutors) >= 1 {
		// use first executor available
		testExecutor := TestConanCmdExecutors[0]

		// remove first executor from array
		if len(TestConanCmdExecutors) >= 2 {
			TestConanCmdExecutors = TestConanCmdExecutors[1:]
		} else if len(TestConanCmdExecutors) == 1 {
			TestConanCmdExecutors = []IExecConanCmd{}
		}
		return testExecutor
	}
	// provide new, empty executor
	return &ExecConanCmd{}
}

/*
Execute {conan.exe command} and provide stdout/stderr to listener,
which can report progress of command execution to caller of conan engine

@param executor - instance of IExecConanCmd to execute {conan.exe command};
when nil, uses createConanExec() to obtain instance
@param conanCmdArgs - command and arguments to be executed by {conan.exe}
@param stdoutListener - listener/handler to report output from stdout
@param stderrListener - listener/handler to report output from stderr
@return pair of string & error; on success, string contains all output
(stdout + stderr) from command and error is nil; on error, string is
empty and error has error from executed command
*/
func ExecuteConanCmdWithProgress(executor IExecConanCmd,
	conanCmdArgs *[]string,
	stdoutListener ConanCmdOutputListener,
	stderrListener ConanCmdOutputListener) (string, error) {
	if executor == nil {
		executor = createConanExec()
	}

	executor.SetArgs(conanCmdArgs)
	executor.SetStdoutListener(stdoutListener)
	executor.SetStderrListener(stderrListener)

	return executor.Run()
}

/*
Implementation for interface IExecConanCmd
*/
type ExecConanCmd struct {
	cmdArgs        *[]string
	stdoutListener ConanCmdOutputListener
	stderrListener ConanCmdOutputListener
}

/*
Set args for {conan.exe command <args/flags>}, including {command}
@param args - array with command & arguments for conan.exe to execute
*/
func (e *ExecConanCmd) SetArgs(args *[]string) {
	e.cmdArgs = args
}

/*
Set listener/handler for stdout from {conan.exe command}. Only set if non-nil.
@param stdoutListener - listener/handler for stdout
*/
func (e *ExecConanCmd) SetStdoutListener(stdoutListener ConanCmdOutputListener) {
	if stdoutListener != nil {
		e.stdoutListener = stdoutListener
	}
}

/*
Set listener/handler for stderr from {conan.exe command}. Only set if non-nil.
@param stderrListener - listener/handler for stderr
*/
func (e *ExecConanCmd) SetStderrListener(stderrListener ConanCmdOutputListener) {
	if stderrListener != nil {
		e.stderrListener = stderrListener
	}
}

/*
Execute {conan.exe command} and provide stdout/stderr output from executed
command to listeners/handlers from client

IMPORTANT: when go executes {conan.exe command}, progress output is sent to
stderr, and final output is sent to stderr for error and stdout for success output

@ExecConanCmd - cmdArgs: arguments for {conan.exe command}
@ExecConanCmd - stdoutListener: listener/handler for stdout from {conan.exe command}
@ExecConanCmd - stderrListener: listener/handler for stderr from {conan.exe command}
@return pair of string & error; on success, string contains all output
(stdout + stderr) from command and error is nil, caller to post-process complete output;
on error, string is empty and error has error from executed command
*/
func (e *ExecConanCmd) Run() (string, error) {

	// get path to conan executable; when running from non-production/build
	// evironment, set path in env var SLT_CONAN_INSTALLATION
	conanExePath := GetConanExePath()

	// create the command with args
	conanCmd := exec.Command(conanExePath, *e.cmdArgs...)
	commandForLog := conanCommandForLog(conanCmd)
	ConanLog("Command execution: %s\n", commandForLog)

	myPid := os.Getpid()
	ConanLog("PID: %d; creating shutdown channels for command: %s\n", myPid, commandForLog)

	//create context to notify this func is completed
	ctx, doneSignalWaiting := context.WithCancel(context.Background())
	defer doneSignalWaiting()

	// create shutdown channel to listen for interrupt signals
	shutdownCmdChan := make(chan os.Signal, 1)
	signal.Notify(shutdownCmdChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	//create shutdown channel based on cancel file existence
	exePath, err := os.Executable()
	if err != nil {
		ConanLogError("Error getting executable path: %v\n", err)
		return "", fmt.Errorf("error getting executable path: %v", err)
	}
	cancelFile := filepath.Join(filepath.Dir(exePath), fmt.Sprintf("%d.cancel", myPid))
	ConanLog("Cancel file function tracking started for: %s\n", cancelFile)
	cancelFileChan := make(chan struct{}, 1)
	go func(cmdName string) {
		for {
			select {
			case <-ctx.Done():
				// Main function is exiting, so exit goroutine
				ConanLog("Cancel file poller exiting due to context done, cmd: %s\n", cmdName)
				return
			default:
				//tracking cancel file
				if _, err := os.Stat(cancelFile); err == nil {
					ConanLog("Cancel file detected: %s\n", cancelFile)
					cancelFileChan <- struct{}{}
					//wait for 100 ms to make sure file is closed after creation
					time.Sleep(100 * time.Millisecond)
					os.Remove(cancelFile)
					return
				}
				time.Sleep(200 * time.Millisecond)
			}
		}
	}(commandForLog)

	defer func() {
		signal.Stop(shutdownCmdChan)
		close(shutdownCmdChan)
	}()

	//function to process cancel signal, both via file and via notify
	cancelOnce := sync.Once{}
	cancelFunc := func() {
		ConanLog("shutdown cmd interrupt received. Canceling command: %s\n", commandForLog)
		shutdownCmd(conanCmd, commandForLog)
	}
	go func(cmdName string) {
		for {
			select {
			case sig := <-shutdownCmdChan:
				if sig != nil {
					ConanLog("shutdownCmdChan cmd interrupt received for %s\n", cmdName)
					cancelOnce.Do(cancelFunc)
				}
			case <-cancelFileChan:
				ConanLog("cancel file detected for %s\n", cmdName)
				cancelOnce.Do(cancelFunc)
			case <-ctx.Done():
				return
			}
		}
	}(commandForLog)

	// set CONAN_HOME=<SLT Conan Home Dir> on process before executing command
	// set CC= and CXX= to empty values. Prevents conan executable from automatically
	// detecting user's toolchain type/version when set. Failed detections can cause
	// conan_engine to find keyword ERROR: in cmd output, which conan_engine interprets
	// as cmd failure, even though command succeeds.
	conanCmd.Env = os.Environ()
	conanCmd.Env = append(conanCmd.Env,
		"CC=",
		"CXX=",
		fmt.Sprintf("CONAN_HOME=%s", GetConanHomeDir()))
	ConanLog("Command execution evironment variables: %v\n", conanCmd.Env)

	// get stdout pipe for output after command completes successfully
	stdoutPipe, stdoutErr := conanCmd.StdoutPipe()
	if stdoutErr != nil {
		return "", stdoutErr
	}

	// get stderr pipe for output with 1) progress status from command or
	// 2) after command completes with error
	stderrPipe, stderrErr := conanCmd.StderrPipe()
	if stderrErr != nil {
		return "", stderrErr
	}

	// start command execution
	ConanLog("Command execution started\n")
	startErr := conanCmd.Start()
	if startErr != nil {
		return "", startErr
	}

	// wrap stdout & stderr streams in scanners to parse output
	// line-by-line and provide listeners/handlers
	stdoutScanner := bufio.NewScanner(stdoutPipe)
	stderrScanner := bufio.NewScanner(stderrPipe)

	// collects ALL output from stdout or stderr
	var stdoutCollector strings.Builder
	var stderrCollector strings.Builder

	// use WaitGroup to wait for output to complete from
	// both stdout or stderr; go func() are threads to process
	// output from a stream until no more output
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		// decrement waitGroup count to indicate no more output
		defer wg.Done()
		// handle any output from stdout stream
		ProcessConanCmdOutput(stdoutScanner, &stdoutCollector, e.stdoutListener, "stdout")
	}()
	go func() {
		// decrement waitGroup count to indicate no more output
		defer wg.Done()
		// handle any output from stderr stream
		ProcessConanCmdOutput(stderrScanner, &stderrCollector, e.stderrListener, "stderr")
	}()
	// halt until no more output from stdout & stderr
	wg.Wait()

	// wait until command completes
	waitErr := conanCmd.Wait()
	ConanLog("Command execution done.\n")

	if waitErr != nil {
		// add error to stdout & stderr output
		stderrCollector.WriteString(waitErr.Error())
		ConanLogError("Command execution error: %v\n", waitErr)
	}

	// provide ALL output from stdout & stderr as string for
	// post-processing by conan_engine command. leave error nil
	// since previous errors were returned immediately
	stderrCollector.WriteString(stdoutCollector.String())

	return stderrCollector.String(), nil
}

var mutex sync.Mutex

/*
Process output from executed conan command on stdout/stderr and push
output various listeners/handlers

@param outputScanner receives output from stdout or stderr from conan
command being executed; used parse output line by line and provide to
listeners/handlers
@param outputCollector collects all out output from stdout or stderr
@param outputListener listener/handler for conan engine command; this
is intended to receive and processe output to report conan command
progress to conan engine caller
@param outputType name of stream; stdout or stderr
*/
func ProcessConanCmdOutput(outputScanner *bufio.Scanner, outputCollector *strings.Builder,
	outputListener ConanCmdOutputListener, outputType string) {
	done := false
	for outputScanner.Scan() {
		text := strings.TrimSpace(outputScanner.Text())
		mutex.Lock()
		if outputListener != nil && !done {
			done = outputListener(text)
		}
		mutex.Unlock()
		outputCollector.WriteString(text)
		outputCollector.WriteString("\n")
	}
	if outputCollector.Len() > 0 {
		ConanLog("%s:\n%s\n", outputType, outputCollector.String())
	} else {
		ConanLog("%s: no output\n", outputType)
	}
}

/*
When cancel signal (CTRL+C) is submitted, cancel conan cmd object

@param conanCmd conan cmd to cancel
@param commandForLog redacted command string safe to write to logs
*/
func shutdownCmd(conanCmd *exec.Cmd, commandForLog string) {
	if conanCmd == nil {
		return
	}
	ConanLog("shutdownCmd. Canceled Command: %s\n", commandForLog)
	if conanCmd.Process != nil {
		if runtime.GOOS == "windows" {
			err := conanCmd.Process.Kill()
			if err != nil {
				ConanLogError("conanCmd.Process.Kill() for process %d, error: %v\n", conanCmd.Process.Pid, err)
			}
		} else {
			err := conanCmd.Process.Signal(syscall.SIGINT)
			if err != nil {
				ConanLogError("Sent syscall.SIGINT conanCmd process %d, error: %v\n", conanCmd.Process.Pid, err)
			}
		}
	}
}

// conanCommandForLog returns a copy of the command formatted for logging.
// Conan requires the remote-login password on argv, so mask it in the copy
// while leaving the command and arguments used for execution unchanged.
func conanCommandForLog(conanCmd *exec.Cmd) string {
	if conanCmd == nil {
		return ""
	}

	safeCmd := *conanCmd
	safeCmd.Args = append([]string(nil), conanCmd.Args...)
	if len(safeCmd.Args) >= 3 && safeCmd.Args[1] == "remote" && safeCmd.Args[2] == "login" {
		for i := 3; i < len(safeCmd.Args); i++ {
			switch {
			case safeCmd.Args[i] == "-p" || safeCmd.Args[i] == "--password":
				if i+1 < len(safeCmd.Args) {
					safeCmd.Args[i+1] = "***"
					i++
				}
			case strings.HasPrefix(safeCmd.Args[i], "-p="):
				safeCmd.Args[i] = "-p=***"
			case strings.HasPrefix(safeCmd.Args[i], "--password="):
				safeCmd.Args[i] = "--password=***"
			}
		}
	}
	return safeCmd.String()
}
