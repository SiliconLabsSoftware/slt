/*******************************************************************************
 * @file
 * @brief Starting, running, and stopping the local web daemon.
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

package daemon

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"slt/slt_core/auth"
	"slt/slt_web_server/service/websocket"

	"github.com/mattn/go-isatty"

	"github.com/pkg/browser"
)

var execCommand = exec.Command
var readFile = os.ReadFile
var removeFile = os.Remove
var mkdirAll = os.MkdirAll
var createFile = os.Create
var jsonMarshalIndent = json.MarshalIndent
var GOOS = runtime.GOOS
var filepathAbs = filepath.Abs
var browserOpenURL = browser.OpenURL
var isTerminal = isatty.IsTerminal

var killProcess = killProcessWrapper
var initAuthStorage = auth.InitAuthStorage

var LockFile = "daemon.lock"
var DaemonLogFile = "daemon.log"
var StartLogFile = "start.log"
var StopLogFile = "stop.log"
var DefaultPort = 52000

var logger *log.Logger = nil

const localhost = "127.0.0.1"
const errorUnableToCreateLockFile string = "unable to create lock file with error: %v"

type Lock struct {
	PID int    `json:"pid"`
	URL string `json:"url"`
}

type DaemonResult struct {
	Status string `json:"status"`
	Data   Lock   `json:"data"`
	Error  string `json:"error"`
}

func (s *daemonAPI) Start(args Args) (string, error) {
	var port = 0
	var local = false
	var open = false
	var isJSON = false

	if _, ok := args["port"]; ok {
		port = args["port"].(int)
	}

	if _, ok := args["local"]; ok {
		local = args["local"].(bool)
	}

	if _, ok := args["open"]; ok {
		open = args["open"].(bool)
	}

	if _, ok := args["json"]; ok {
		isJSON = args["json"].(bool)
	}

	result := DaemonResult{"SLT Daemon did not start", Lock{}, ""}

	err := setupOutputFiles(local)
	if err != nil {
		return errorResult(result, err, isJSON)
	}

	f, err := createLogFile(StartLogFile)
	if err != nil {
		return errorResult(result, err, isJSON)
	}
	defer f.Close()

	logger = getLogger(f)

	lock, err := getRunning()
	if err != nil {
		return errorResult(result, err, isJSON)
	}
	if lock.PID != 0 {
		if open {
			browserOpenURL(lock.URL)
		}
		result.Status = "SLT Daemon already running"
		result.Data = lock
		return startedResult(result, isJSON)
	}

	os.Remove(DaemonLogFile)

	cmd, err := createCmd(port, local, open)
	if err != nil {
		return errorResult(result, err, isJSON)
	}

	lock, err = startDaemon(cmd)

	if err != nil {
		return errorResult(result, err, isJSON)
	}

	result.Status = "SLT Daemon successfully started"
	result.Data = lock
	return startedResult(result, isJSON)
}

func (s *daemonAPI) Run(args Args) error {
	var port = 0
	var local = false
	var open = false
	var dev = false

	if _, ok := args["port"]; ok {
		port = args["port"].(int)
	}

	if _, ok := args["local"]; ok {
		local = args["local"].(bool)
	}

	if _, ok := args["open"]; ok {
		open = args["open"].(bool)
	}

	if _, ok := args["dev"]; ok {
		dev = args["dev"].(bool)
	}

	err := setupOutputFiles(local)
	if err != nil {
		return err
	}

	// Redirect stdout/stderr to log file only when not in dev and not attached to a TTY
	redirectToFile := !dev && !isTerminal(os.Stdout.Fd())
	if redirectToFile {
		f, err := createLogFile(DaemonLogFile)
		if err != nil {
			return err
		}
		stdout := os.Stdout
		stderr := os.Stderr
		defer func() {
			os.Stdout = stdout
			os.Stderr = stderr
			f.Close()
		}()
		log.SetOutput(f)
		os.Stdout = f
		os.Stderr = f
		log.Println("Daemon log file created at: ", DaemonLogFile)
	}

	if port < 1024 || port > 65535 {
		log.Printf("Provided port outside range of 1024-65535. Using default port %v\n", DefaultPort)
		port = DefaultPort
	}
	openPort, err := getOpenPort(localhost, port)

	if err != nil {
		return err
	}

	url := localhost + ":" + strconv.Itoa(openPort)

	err = createLockFile(os.Getpid(), "http://"+url)

	if err != nil {
		return err
	}

	// Initialize auth storage
	if err := initAuthStorage(); err != nil {
		log.Printf("Failed to initialize auth storage: %v", err)
		return err
	}

	createStopSignal()
	app := createApp()
	stopInstallationEvents := startInstallationEvents(utilAPI.GlobalSltDir(), websocket.SendMessageToClient)
	defer stopInstallationEvents()

	if open {
		browserOpenURL("http://" + url)
	}
	return listenApp(app, url)
}

func (s *daemonAPI) Stop(args Args) (string, error) {
	var local = false
	var isJSON = false

	if _, ok := args["local"]; ok {
		local = args["local"].(bool)
	}

	if _, ok := args["json"]; ok {
		isJSON = args["json"].(bool)
	}
	result := DaemonResult{"SLT Daemon could not be stopped", Lock{}, ""}

	err := setupOutputFiles(local)
	if err != nil {
		return errorResult(result, err, isJSON)
	}

	f, err := createLogFile(StopLogFile)
	if err != nil {
		return errorResult(result, err, isJSON)
	}
	defer f.Close()

	logger = getLogger(f)

	lock, err := stopDaemon()

	result.Data = lock

	if err != nil {
		return errorResult(result, err, isJSON)
	}

	result.Status = "SLT Daemon successfully stopped"
	return stoppedResult(result, isJSON)
}

func errorResult(result DaemonResult, err error, isJSON bool) (string, error) {
	if err != nil && isJSON {
		result.Error = err.Error()
		ret, jsonErr := jsonMarshalIndent(result, "", " ")
		if jsonErr == nil {
			return string(ret), err
		}
	}
	return "", err
}

func startedResult(result DaemonResult, isJSON bool) (string, error) {
	logger.Println(result)
	var err error
	if isJSON {
		ret, err := jsonMarshalIndent(result, "", " ")
		if err == nil {
			return string(ret), err
		}
	}
	return fmt.Sprintf("%v \nServer listening on: %v \nPID [%v] \n", result.Status, result.Data.URL, result.Data.PID), err
}

func stoppedResult(result DaemonResult, isJSON bool) (string, error) {
	logger.Println(result)
	var err error
	if isJSON {
		ret, err := jsonMarshalIndent(result, "", " ")
		if err == nil {
			return string(ret), err
		}
	}

	return fmt.Sprintf("%v \nServer stopped listening on: %v \nKilled PID [%v] and removed lockfile \n", result.Status, result.Data.URL, result.Data.PID), err
}

func getExecPath() (string, error) {
	// this is necessary to work in bat on windows
	if GOOS == "windows" {
		execPath, err := filepathAbs(os.Args[0])
		if err != nil {
			err = fmt.Errorf("could not turn path absolute with error: %v", err)
			logger.Println(err)
			return "", err
		}
		return execPath, nil
	}
	return os.Args[0], nil
}

func setupOutputFiles(local bool) error {
	var outDir string

	if local {
		excePath, err := getExecPath()
		if err != nil {
			return err
		}
		outDir = filepath.Dir(excePath)
	} else {
		outDir = filepath.Join(utilAPI.GlobalSltDir(), "daemon")

		err := mkdirAll(outDir, os.ModePerm)
		if err != nil {
			return fmt.Errorf("unable to create daemon directory with error: %v", err)
		}
	}
	// The daemon lock is runtime state, not a log file.
	LockFile = filepath.Join(outDir, "daemon.lock")

	logDir, err := prepareLogDirectoryFn()
	if err != nil {
		return fmt.Errorf("unable to create log directory with error: %v", err)
	}

	DaemonLogFile = filepath.Join(logDir, "daemon.log")
	StartLogFile = filepath.Join(logDir, "start.log")
	StopLogFile = filepath.Join(logDir, "stop.log")
	return nil
}

var prepareLogDirectoryFn = prepareLogDirectory

func prepareLogDirectory() (string, error) {
	// Log files go to ~/.silabs/logs/slt/
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("unable to get user home directory with error: %v", err)
	}
	logDir := filepath.Join(homeDir, ".silabs", "logs", "slt")
	err = mkdirAll(logDir, os.ModePerm)
	if err != nil {
		return "", fmt.Errorf("unable to create log directory with error: %v", err)
	}
	return logDir, nil
}

func createLogFile(fileName string) (*os.File, error) {
	f, err := createFile(fileName)
	if err != nil {
		err = fmt.Errorf("could not create log file with error: %v", err)
		return nil, err
	}
	return f, nil
}

func getLogger(f *os.File) *log.Logger {
	return log.New(f, "", log.LstdFlags|log.Lshortfile|log.Lmicroseconds)
}

func createLockFile(pid int, url string) error {
	file, err := createFile(LockFile)
	if err != nil {
		err = fmt.Errorf(errorUnableToCreateLockFile, err)
		logger.Println(err)
		return err
	}

	defer file.Close()

	lock := Lock{pid, url}
	output, err := jsonMarshalIndent(lock, "", " ")

	if err != nil {
		err = fmt.Errorf(errorUnableToCreateLockFile, err)
		logger.Println(err)
		return err
	}

	_, err = file.Write(output)

	if err != nil {
		err = fmt.Errorf(errorUnableToCreateLockFile, err)
		logger.Println(err)
		return err
	}
	//TODO: is it necessary to check error here too?
	file.Sync() // flush to disk
	return nil
}

func readLockfile() (Lock, error) {
	lock := Lock{}

	_, err := os.Stat(LockFile)

	if err != nil {
		err = fmt.Errorf("SLT Daemon not running with error: %v", err)
		logger.Println(err)
		return lock, err
	}

	data, err := readFile(LockFile)
	if err != nil {
		err = fmt.Errorf("SLT Daemon not running with error: %v", err)
		logger.Println(err)
		return lock, err
	}

	err = json.Unmarshal(data, &lock)

	if err != nil {
		err = fmt.Errorf("unable to read and parse lock found in \n %v with error: %v", LockFile, err)
		logger.Println(err)
		return lock, err
	}

	return lock, nil
}

func createStopSignal() {
	// Make arrangement to remove lockfile upon receiving the SIGTERM from kill command
	// it could be debated if it's enough that the stop process removes the lock file, and it's probably not good they both try to remove?
	// this could be could in case something else tries to stop the daemon, but we do clean up stale lock files in start
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, os.Kill, syscall.SIGTERM)

	go func() {
		signalType := <-ch
		signal.Stop(ch)
		log.Println("Exit command received. Exiting...")
		log.Println("Received signal type: ", signalType)

		err := os.Remove(LockFile)

		if err != nil {
			log.Printf("Unable to remove lockfile [%v] with error: %v \n", LockFile, err)
			os.Exit(1)
		} else {
			log.Printf("Removed lockfile [%v] \n", LockFile)
			os.Exit(0)
		}
	}()
}

func pidRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	if GOOS == "windows" {
		return true
	}
	// Process exist but is it still running? (not supported on windows)
	err = signalProcess(process, syscall.Signal(0))
	if err == nil {
		return true
	}
	if err.Error() == "os: process already finished" {
		return false
	}
	errno, ok := err.(syscall.Errno)
	if !ok {
		return false
	}
	switch errno {
	case syscall.ESRCH:
		return false
	case syscall.EPERM:
		return true
	}
	return false
}

func getRunning() (Lock, error) {
	lock := Lock{}
	_, err := os.Stat(LockFile)
	if err != nil {
		//lockfile doesn't exist, proceed
		return lock, nil
	}

	lock, err = readLockfile()
	if err != nil {
		return lock, err
	}

	if lock.PID != 0 && pidRunning(int(lock.PID)) {
		return lock, nil
	}

	logger.Println("Lockfile found but process not running. Attempting to remove old/stale lock file.")
	err = removeFile(LockFile)
	if err != nil {
		err = fmt.Errorf("SLT Daemon not running and failed cleaning up old/stale lock file with error: %v", err)
		logger.Println(err)
		return Lock{}, err
	}
	return Lock{}, nil
}

func createCmd(port int, local bool, open bool) (*exec.Cmd, error) {
	execPath, err := getExecPath()
	if err != nil {
		return nil, err
	}

	args := []string{"daemon", "--run", "--port=" + strconv.Itoa(port)}

	if local {
		args = append(args, "--local")
	}
	if open {
		args = append(args, "--open")
	}
	return execCommand(execPath, args...), nil
}

func startDaemon(cmd *exec.Cmd) (Lock, error) {
	lock := Lock{}
	if err := cmd.Start(); err != nil {
		err = fmt.Errorf("could not start SLT Dameon with error: %v", err)
		logger.Println(err)
		return lock, err
	}

	// TODO: I would prefer to use a stdout pipe to get the output of the daemon directly, but that overflows and crashes after parent shuts down
	// relying on file instead, I probbly want to check the content of the file for fiber started eventually
	ticker := time.NewTicker(50 * time.Millisecond)
	counter := 0
	for ; true; <-ticker.C {
		if counter > 100 {
			break
		}
		if fi, err := os.Stat(DaemonLogFile); err == nil {
			if fi.Size() > 500 {
				break
			}
		}
		counter++
	}

	lock, err := readLockfile()
	if err != nil {
		return lock, err
	}
	return lock, nil
}

func stopDaemon() (Lock, error) {
	lock, err := readLockfile()
	if err != nil {
		return lock, err
	}

	process, err := os.FindProcess(lock.PID)

	if err != nil {
		err = fmt.Errorf("unable to find PID [%v] with error: %v", lock.PID, err)
		logger.Println(err)
		return lock, err
	}

	logger.Printf("Killing PID [%v]\n", lock.PID)
	err = killProcess(process)

	if err != nil {
		err = fmt.Errorf("unable to kill PID [%v] with error: %v", lock.PID, err)
		logger.Println(err)
		return lock, err
	}

	logger.Printf("Killed PID [%v]\n", lock.PID)

	err = removeFile(LockFile)

	if err != nil {
		err = fmt.Errorf("unable to remove lockfile for PID [%v] with error: %v", lock.PID, err)
		logger.Println(err)
		return lock, err
	}

	logger.Printf("Removed lockfile for PID [%v]\n", lock.PID)

	return lock, nil
}
