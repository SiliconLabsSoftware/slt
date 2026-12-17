/*******************************************************************************
 * @file
 * @brief Tests starting, running, and stopping the local web daemon.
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
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slt/slt_core/auth"
	mock_util "slt/slt_libs/mocks/util"
	mockDistraction "slt/slt_libs/mocks/web_server/service/distraction"
	mockInstall "slt/slt_libs/mocks/web_server/service/install"
	"slt/slt_web_server/service/distraction"
	"slt/slt_web_server/service/install"
	"strconv"
	"strings"
	"syscall"
	"testing"

	slttestlib "slt/slt_test_lib"

	"github.com/gofiber/fiber/v2"
	"github.com/golang/mock/gomock"
	"github.com/mattn/go-isatty"
	"github.com/pkg/browser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func cleanupTest() {
	GOOS = runtime.GOOS
	filepathAbs = filepath.Abs
	execCommand = exec.Command
	browserOpenURL = browser.OpenURL
	isTerminal = isatty.IsTerminal
	jsonMarshalIndent = json.MarshalIndent
	mkdirAll = os.MkdirAll
	createFile = os.Create
	readFile = os.ReadFile
	removeFile = os.Remove
	listenApp = listenAppWrapper
	signalProcess = signalProcessWrapper
	killProcess = killProcessWrapper
	closePort = closePortWrapper
	listenPort = listenPortWrapper
	newInstallService = install.NewService
	newDistractionService = distraction.NewService
	initAuthStorage = auth.InitAuthStorage
}

func setupTestLogger(t *testing.T, tempDir string) {
	f, _ := createLogFile(filepath.Join(tempDir, "test.log"))
	logger = getLogger(f)
	t.Cleanup(func() { f.Close() })
}

func setupOutputFilesError(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	setupTestLogger(t, tempDir)
	GOOS = "windows"

	filepathAbs = func(path string) (string, error) {
		assert.Equal(t, os.Args[0], path)
		return "", errors.New("some abs error")
	}
}

func fakeExecCommand(t *testing.T, subTest string, tempDir string, expectedArgs []string) func(command string, args ...string) *exec.Cmd {
	return func(command string, args ...string) *exec.Cmd {
		assert.Equal(t, expectedArgs, args)
		cs := []string{"-test.run=" + subTest, "--", command}
		cs = append(cs, args...)
		execPath, _ := filepathAbs(os.Args[0])
		cmd := exec.Command(execPath, cs...)
		cmd.Env = append(os.Environ(), "RUN_SUB_TEST=1", "TEMPDIR="+tempDir)
		return cmd
	}
}

func fakePrepareLogDirectoryFn(dir string) func() (string, error) {
	return func() (string, error) {
		return dir, nil
	}
}

func setupTestLogDirectory(t *testing.T) string {
	tempDir := slttestlib.TempDir(t)
	prepareLogDirectoryFn = fakePrepareLogDirectoryFn(tempDir)
	t.Cleanup(func() { prepareLogDirectoryFn = prepareLogDirectory })
	return tempDir
}

func TestSubRun(t *testing.T) {
	if os.Getenv("RUN_SUB_TEST") != "1" {
		return
	}
	api := NewDaemonAPI()
	tempDir := os.Getenv("TEMPDIR")
	prepareLogDirectoryFn = fakePrepareLogDirectoryFn(tempDir)

	ctrl := gomock.NewController(t)
	newInstallService = func() install.Service { return mockInstall.NewMockService(ctrl) }
	newDistractionService = func() distraction.Service { return mockDistraction.NewMockService(ctrl) }
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	// Startup resolves global state for output files and installation events.
	utilMockAPI.EXPECT().GlobalSltDir().Times(2).Return(tempDir)
	utilAPI = utilMockAPI
	// Mock InitAuthStorage to avoid creating real file locks
	initAuthStorage = func() error { return nil }
	// Mock the port probe so getOpenPort always reports the requested port,
	// even if 4000 is taken by another process. Without this the daemon
	// walks to 4050, 4100, ... and the parent's URL assertions fail.
	listenPort = func(network string, address string) (net.Listener, error) { return nil, nil }
	closePort = func(ln net.Listener) error { return nil }

	var argsMap = Args{"port": 4000}
	api.Run(argsMap)

	os.Exit(0)
}

func TestStart(t *testing.T) {
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	tempDir := setupTestLogDirectory(t)

	utilMockAPI.EXPECT().GlobalSltDir().Times(2).Return(tempDir)
	utilAPI = utilMockAPI

	expectedArgs := []string{"daemon", "--run", "--port=4000"}
	execCommand = fakeExecCommand(t, "TestSubRun", tempDir, expectedArgs)
	t.Cleanup(cleanupTest)

	var argsMap = Args{"port": 4000}

	ret, err := api.Start(argsMap)
	fmt.Println(ret)

	require.NoError(t, err)

	PID, _ := strconv.Atoi(strings.Split(strings.Split(ret, "[")[1], "]")[0])

	expectation, _ := startedResult(DaemonResult{"SLT Daemon successfully started", Lock{PID, "http://127.0.0.1:4000"}, ""}, false)

	assert.Equal(t, expectation, ret)

	argsMap = Args{}
	ret, err = api.Stop(argsMap)

	require.NoError(t, err)

	expectation, _ = stoppedResult(DaemonResult{"SLT Daemon successfully stopped", Lock{PID, "http://127.0.0.1:4000"}, ""}, false)

	assert.Equal(t, expectation, ret)

	_, err = os.Stat(filepath.Join(tempDir, "daemon", "daemon.lock"))
	assert.ErrorIs(t, err, os.ErrNotExist)
	_, err = os.Stat(filepath.Join(tempDir, "start.log"))
	assert.Nil(t, err)
	_, err = os.Stat(filepath.Join(tempDir, "daemon.log"))
	assert.Nil(t, err)
	_, err = os.Stat(filepath.Join(tempDir, "stop.log"))
	assert.Nil(t, err)
}

func TestStartAlreadyRunning(t *testing.T) {
	api := NewDaemonAPI()

	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	tempDir := setupTestLogDirectory(t)

	utilMockAPI.EXPECT().GlobalSltDir().Times(3).Return(tempDir)
	utilAPI = utilMockAPI

	expectedArgs := []string{"daemon", "--run", "--port=4000"}
	execCommand = fakeExecCommand(t, "TestSubRun", tempDir, expectedArgs)
	t.Cleanup(cleanupTest)

	var argsMap = Args{"port": 4000}
	ret, err := api.Start(argsMap)

	assert.Nil(t, err)

	PID, _ := strconv.Atoi(strings.Split(strings.Split(ret, "[")[1], "]")[0])

	expectation, _ := startedResult(DaemonResult{"SLT Daemon successfully started", Lock{PID, "http://127.0.0.1:4000"}, ""}, false)

	assert.Equal(t, expectation, ret)

	ret, err = api.Start(argsMap)

	assert.Nil(t, err)

	expectation, _ = startedResult(DaemonResult{"SLT Daemon already running", Lock{PID, "http://127.0.0.1:4000"}, ""}, false)

	assert.Equal(t, expectation, ret)

	argsMap = Args{}
	ret, err = api.Stop(argsMap)

	assert.Nil(t, err)

	expectation, _ = stoppedResult(DaemonResult{"SLT Daemon successfully stopped", Lock{PID, "http://127.0.0.1:4000"}, ""}, false)
	assert.Equal(t, expectation, ret)
}

func fakeExecNonExistingCommand(t *testing.T, subTest string, tempDir string, expectedArgs []string) func(command string, args ...string) *exec.Cmd {
	return func(command string, args ...string) *exec.Cmd {
		cmd := exec.Command("nonexistingcommand")
		return cmd
	}
}

func TestSubRunError(t *testing.T) {
	if os.Getenv("RUN_SUB_TEST") != "2" {
		return
	}
	os.Exit(0)
}

func TestStartDaemonNotStartingError(t *testing.T) {
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	tempDir := setupTestLogDirectory(t)

	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(tempDir)
	utilAPI = utilMockAPI

	expectedArgs := []string{"daemon", "--run", "--port=4000", "", ""}
	execCommand = fakeExecNonExistingCommand(t, "TestSubRunError", tempDir, expectedArgs)
	t.Cleanup(cleanupTest)

	var argsMap = Args{"port": 4000}

	ret, err := api.Start(argsMap)

	assert.True(t, strings.HasPrefix(err.Error(), "could not start SLT Dameon with error: exec:"))

	expectation, _ := errorResult(DaemonResult{"SLT Daemon did not start", Lock{}, ""}, err, false)

	assert.Equal(t, expectation, ret)

	_, err = os.Stat(filepath.Join(tempDir, "daemon", "daemon.lock"))
	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
	_, err = os.Stat(filepath.Join(tempDir, "start.log"))
	assert.Nil(t, err)
	_, err = os.Stat(filepath.Join(tempDir, "daemon.log"))
	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
	_, err = os.Stat(filepath.Join(tempDir, "stop.log"))
	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
}

func fakeExecEmptyTestCommand(t *testing.T, subTest string, tempDir string, expectedArgs []string) func(command string, args ...string) *exec.Cmd {
	return func(command string, args ...string) *exec.Cmd {
		assert.Equal(t, expectedArgs, args)
		cs := []string{"-test.run=" + subTest, "--", command}
		cs = append(cs, args...)
		cmd := exec.Command(os.Args[0], cs...)

		cmd.Env = append(os.Environ(), "RUN_SUB_TEST=2", "TEMPDIR="+tempDir)
		return cmd
	}
}

func TestStartDaemonNotRunningError(t *testing.T) {
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	tempDir := setupTestLogDirectory(t)

	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(tempDir)
	utilAPI = utilMockAPI

	expectedArgs := []string{"daemon", "--run", "--port=4000"}
	execCommand = fakeExecEmptyTestCommand(t, "TestSubRunError", tempDir, expectedArgs)
	t.Cleanup(cleanupTest)

	var argsMap = Args{"port": 4000}

	ret, err := api.Start(argsMap)

	assert.NotNil(t, err)

	expectation, _ := errorResult(DaemonResult{"SLT Daemon did not start", Lock{}, ""}, err, false)

	assert.Equal(t, expectation, ret)

	_, err = os.Stat(filepath.Join(tempDir, "daemon", "daemon.lock"))
	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
	_, err = os.Stat(filepath.Join(tempDir, "start.log"))
	assert.Nil(t, err)
	_, err = os.Stat(filepath.Join(tempDir, "daemon.log"))
	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
	_, err = os.Stat(filepath.Join(tempDir, "stop.log"))
	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
}

func TestStartOutputFilesError(t *testing.T) {
	setupOutputFilesError(t)
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	res, err := api.Start(Args{"port": 6000, "local": true})

	assert.Equal(t, "could not turn path absolute with error: some abs error", err.Error())
	assert.Equal(t, "", res)
}

func TestStartGetLoggerError(t *testing.T) {
	createFile = func(name string) (*os.File, error) {
		return nil, errors.New("some create error")
	}
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	res, err := api.Start(Args{"port": 6000, "local": true})

	assert.Equal(t, "could not create log file with error: some create error", err.Error())
	assert.Equal(t, "", res)
}

func TestStartGetRunningOpenJson(t *testing.T) {
	api := NewDaemonAPI()
	tempDir := setupTestLogDirectory(t)

	setupTestLogger(t, tempDir)

	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(tempDir)
	utilAPI = utilMockAPI

	os.MkdirAll(filepath.Join(tempDir, "daemon"), os.ModePerm)
	LockFile = filepath.Join(tempDir, "daemon", "daemon.lock")

	lock := Lock{os.Getpid(), "http://someurl.com"}
	createLockFile(lock.PID, lock.URL)

	browserOpenURL = func(url string) error {
		assert.Equal(t, lock.URL, url)
		return nil
	}
	t.Cleanup(cleanupTest)
	res, err := api.Start(Args{"port": 6000, "open": true, "json": true})

	result := DaemonResult{}
	_ = json.Unmarshal([]byte(res), &result)

	assert.Nil(t, err)
	assert.Equal(t, "SLT Daemon already running", result.Status)
}

func TestStartGetRunningError(t *testing.T) {
	api := NewDaemonAPI()
	tempDir := setupTestLogDirectory(t)

	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(tempDir)
	utilAPI = utilMockAPI

	err := os.MkdirAll(filepath.Join(tempDir, "daemon"), os.ModePerm)
	assert.Nil(t, err)
	LockFile = filepath.Join(tempDir, "daemon", "daemon.lock")

	lock := Lock{666666, "http://someurl.com"}
	err = createLockFile(lock.PID, lock.URL)
	assert.Nil(t, err)
	removeFile = func(name string) error {
		assert.Equal(t, LockFile, name)
		return errors.New("some remove error")
	}
	t.Cleanup(cleanupTest)

	res, err := api.Start(Args{"port": 6000})

	assert.Equal(t, "SLT Daemon not running and failed cleaning up old/stale lock file with error: some remove error", err.Error())
	assert.Equal(t, "", res)
}

func TestStartCreateCmdError(t *testing.T) {
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	tempDir := setupTestLogDirectory(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(tempDir)
	utilAPI = utilMockAPI

	GOOS = "windows"
	filepathAbs = func(path string) (string, error) {
		assert.Equal(t, os.Args[0], path)
		return "", errors.New("some abs error")
	}
	t.Cleanup(cleanupTest)

	res, err := api.Start(Args{"port": 6000})

	assert.Equal(t, "could not turn path absolute with error: some abs error", err.Error())
	assert.Equal(t, "", res)
}

func TestRun(t *testing.T) {
	listenApp = func(app *fiber.App, addr string) error {
		assert.Equal(t, "127.0.0.1:6000", addr)
		return nil
	}
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	tempDir := setupTestLogDirectory(t)

	utilMockAPI.EXPECT().GlobalSltDir().Times(2).Return(tempDir)
	utilAPI = utilMockAPI

	err := api.Run(Args{"port": 6000})
	assert.Nil(t, err)
}

func TestRunPortOutsideRange(t *testing.T) {
	DefaultPort = 54321
	listenApp = func(app *fiber.App, addr string) error {
		assert.Equal(t, "127.0.0.1:54321", addr)
		return nil
	}
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	tempDir := setupTestLogDirectory(t)

	utilMockAPI.EXPECT().GlobalSltDir().Times(2).Return(tempDir)
	utilAPI = utilMockAPI

	err := api.Run(Args{"port": 70000})
	assert.Nil(t, err)
}

func TestRunOpenBrowser(t *testing.T) {
	browserOpenURL = func(url string) error {
		assert.Equal(t, "http://127.0.0.1:7000", url)
		return nil
	}
	listenApp = func(app *fiber.App, addr string) error {
		assert.Equal(t, "127.0.0.1:7000", addr)
		return nil
	}
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	tempDir := setupTestLogDirectory(t)

	utilMockAPI.EXPECT().GlobalSltDir().Times(2).Return(tempDir)
	utilAPI = utilMockAPI

	err := api.Run(Args{"port": 7000, "open": true})
	assert.Nil(t, err)
}

func TestRunOutputFilesError(t *testing.T) {
	setupOutputFilesError(t)
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	err := api.Run(Args{"port": 8000, "local": true})

	assert.Equal(t, "could not turn path absolute with error: some abs error", err.Error())
}

func TestRunCreateDaemonLogfileError(t *testing.T) {
	// Exercise log redirection even when go test runs in an interactive terminal.
	isTerminal = func(uintptr) bool { return false }
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	tempDir := setupTestLogDirectory(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)

	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(tempDir)
	utilAPI = utilMockAPI

	createFile = func(name string) (*os.File, error) {
		if strings.HasSuffix(name, "daemon.log") {
			return nil, errors.New("some daemon.log error")
		} else {
			return os.Create(name)
		}
	}
	err := api.Run(Args{"port": 10000})

	require.EqualError(t, err, "could not create log file with error: some daemon.log error")
}

func TestRunGetOpenPortError(t *testing.T) {
	setupTestLogDirectory(t)
	closePort = func(ln net.Listener) error {
		return errors.New("some close listen error")
	}
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	err := api.Run(Args{"port": 11000, "local": true})

	assert.Equal(t, "could not stop listening on port :11000 with error: some close listen error", err.Error())
}

func TestRunCreateLockFileError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)

	createFile = func(name string) (*os.File, error) {
		if strings.HasSuffix(name, "daemon.lock") {
			return nil, errors.New("some create error")
		}
		return os.Create(name)
	}
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	err := api.Run(Args{"port": 12000, "local": true})

	assert.Equal(t, "unable to create lock file with error: some create error", err.Error())
}

func TestStop(t *testing.T) {
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)
	tempDir := setupTestLogDirectory(t)

	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(tempDir)
	utilAPI = utilMockAPI

	res, err := api.Stop(Args{})
	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
	assert.Equal(t, "", res)
}

func TestStopJson(t *testing.T) {
	api := NewDaemonAPI()
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)
	tempDir := setupTestLogDirectory(t)

	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(tempDir)
	utilAPI = utilMockAPI

	res, err := api.Stop(Args{"json": true})

	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
	result := DaemonResult{}
	_ = json.Unmarshal([]byte(res), &result)

	assert.Equal(t, "SLT Daemon could not be stopped", result.Status)
}

func TestStopOutputFilesError(t *testing.T) {
	setupOutputFilesError(t)
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	res, err := api.Stop(Args{"port": 6000, "local": true})

	assert.Equal(t, "could not turn path absolute with error: some abs error", err.Error())
	assert.Equal(t, "", res)
}

func TestStopGetLoggerError(t *testing.T) {
	createFile = func(name string) (*os.File, error) {
		return nil, errors.New("some create error")
	}
	t.Cleanup(cleanupTest)
	api := NewDaemonAPI()
	res, err := api.Stop(Args{"port": 6000, "local": true})

	assert.Equal(t, "could not create log file with error: some create error", err.Error())
	assert.Equal(t, "", res)
}

func TestErrorResultJson(t *testing.T) {
	inputerr := errors.New("some start error")
	dResult := DaemonResult{"SLT Daemon could not start", Lock{5421, "http://127.0.0.1:4000"}, inputerr.Error()}

	ret, err := errorResult(dResult, inputerr, true)
	assert.Equal(t, "{\n \"status\": \"SLT Daemon could not start\",\n \"data\": {\n  \"pid\": 5421,\n  \"url\": \"http://127.0.0.1:4000\"\n },\n \"error\": \"some start error\"\n}", ret)
	assert.Equal(t, inputerr, err)
}

func TestErrorResultJsonMarshalIndentError(t *testing.T) {
	inputerr := errors.New("some start error")
	dResult := DaemonResult{"SLT Daemon could not start", Lock{5421, "http://127.0.0.1:4000"}, inputerr.Error()}

	jsonMarshalIndent = func(v any, prefix string, indent string) ([]byte, error) {
		return nil, errors.New("some json marshal error")
	}
	t.Cleanup(cleanupTest)

	ret, err := errorResult(dResult, inputerr, true)
	assert.Equal(t, "", ret)
	assert.Equal(t, inputerr, err)
}

func TestErrorResultString(t *testing.T) {
	inputerr := errors.New("some start error")
	dResult := DaemonResult{"SLT Daemon could not start", Lock{5421, "http://127.0.0.1:4000"}, inputerr.Error()}

	ret, err := errorResult(dResult, inputerr, false)
	fmt.Println(ret)
	assert.Equal(t, "", ret)
	assert.Equal(t, inputerr, err)
}

func TestStartResultJson(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	dResult := DaemonResult{"SLT Daemon started", Lock{5421, "http://127.0.0.1:4000"}, ""}

	ret, err := startedResult(dResult, true)
	assert.Nil(t, err)
	assert.Equal(t, "{\n \"status\": \"SLT Daemon started\",\n \"data\": {\n  \"pid\": 5421,\n  \"url\": \"http://127.0.0.1:4000\"\n },\n \"error\": \"\"\n}", ret)
}

func TestStartResultJsonMarshalIndentError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	dResult := DaemonResult{"SLT Daemon started", Lock{5421, "http://127.0.0.1:4000"}, ""}

	jsonMarshalIndent = func(v any, prefix string, indent string) ([]byte, error) {
		return nil, errors.New("some json marshal error")
	}
	t.Cleanup(cleanupTest)

	ret, err := startedResult(dResult, true)
	assert.Nil(t, err)
	assert.Equal(t, "SLT Daemon started \nServer listening on: http://127.0.0.1:4000 \nPID [5421] \n", ret)
}

func TestStartResultJsonString(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	dResult := DaemonResult{"SLT Daemon started", Lock{5421, "http://127.0.0.1:4000"}, ""}

	ret, err := startedResult(dResult, false)
	assert.Nil(t, err)
	assert.Equal(t, "SLT Daemon started \nServer listening on: http://127.0.0.1:4000 \nPID [5421] \n", ret)
}

func TestStoppedResultJson(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	dResult := DaemonResult{"SLT Daemon stopped", Lock{5421, "http://127.0.0.1:4000"}, ""}

	ret, err := stoppedResult(dResult, true)
	assert.Nil(t, err)
	assert.Equal(t, "{\n \"status\": \"SLT Daemon stopped\",\n \"data\": {\n  \"pid\": 5421,\n  \"url\": \"http://127.0.0.1:4000\"\n },\n \"error\": \"\"\n}", ret)
}

func TestStoppedResultJsonMarshalIndentError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	dResult := DaemonResult{"SLT Daemon stopped", Lock{5421, "http://127.0.0.1:4000"}, ""}

	jsonMarshalIndent = func(v any, prefix string, indent string) ([]byte, error) {
		return nil, errors.New("some json marshal error")
	}
	t.Cleanup(cleanupTest)

	ret, err := stoppedResult(dResult, true)
	assert.Nil(t, err)
	assert.Equal(t, "SLT Daemon stopped \nServer stopped listening on: http://127.0.0.1:4000 \nKilled PID [5421] and removed lockfile \n", ret)
}

func TestStoppedResultJsonString(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	dResult := DaemonResult{"SLT Daemon stopped", Lock{5421, "http://127.0.0.1:4000"}, ""}

	ret, err := stoppedResult(dResult, false)
	assert.Nil(t, err)
	assert.Equal(t, "SLT Daemon stopped \nServer stopped listening on: http://127.0.0.1:4000 \nKilled PID [5421] and removed lockfile \n", ret)
}

func TestGetExecPathDarwin(t *testing.T) {
	GOOS = "darwin"
	t.Cleanup(cleanupTest)
	execPath, err := getExecPath()
	assert.Nil(t, err)
	assert.Equal(t, os.Args[0], execPath)
}

func TestGetExecPathWindows(t *testing.T) {
	GOOS = "windows"
	t.Cleanup(cleanupTest)
	execPath, err := getExecPath()
	assert.Nil(t, err)
	assert.True(t, filepath.IsAbs(execPath))
}

func TestGetExecPathAbsError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	GOOS = "windows"
	inputerr := errors.New("some abs error")
	filepathAbs = func(path string) (string, error) {
		assert.Equal(t, os.Args[0], path)
		return "", inputerr
	}
	t.Cleanup(cleanupTest)

	res, err := getExecPath()
	assert.Equal(t, "could not turn path absolute with error: some abs error", err.Error())
	assert.Equal(t, "", res)
}

func TestSetupOutputFilesLocal(t *testing.T) {
	homeDir := slttestlib.FakeHome(t)
	slttestlib.SeedSilabsLayout(t, homeDir)
	prepareLogDirectoryFn = prepareLogDirectory
	logDir := filepath.Join(homeDir, ".silabs", "logs", "slt")

	GOOS = "darwin"
	t.Cleanup(cleanupTest)
	err := setupOutputFiles(true)

	assert.Nil(t, err)
	outDir := filepath.Dir(os.Args[0])
	assert.Equal(t, filepath.Join(outDir, "daemon.lock"), LockFile)
	assert.Equal(t, filepath.Join(logDir, "daemon.log"), DaemonLogFile)
	assert.Equal(t, filepath.Join(logDir, "start.log"), StartLogFile)
	assert.Equal(t, filepath.Join(logDir, "stop.log"), StopLogFile)
}

func TestSetupOutputFilesLocalExecError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	GOOS = "windows"
	inputerr := errors.New("some abs error")
	filepathAbs = func(path string) (string, error) {
		assert.Equal(t, os.Args[0], path)
		return "", inputerr
	}
	t.Cleanup(cleanupTest)

	err := setupOutputFiles(true)
	assert.Equal(t, "could not turn path absolute with error: some abs error", err.Error())
}

func TestSetupOutputFilesGlobal(t *testing.T) {
	logDir := setupTestLogDirectory(t)
	globalSltDir := slttestlib.TempDir(t)
	activeSltDir := slttestlib.TempDir(t)
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)
	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(globalSltDir)
	utilMockAPI.EXPECT().SltDir().Times(0).Return(activeSltDir)
	utilAPI = utilMockAPI
	err := setupOutputFiles(false)

	assert.Nil(t, err)
	outDir := filepath.Join(globalSltDir, "daemon")
	_, err = os.Stat(outDir)
	assert.Nil(t, err)
	assert.Equal(t, filepath.Join(outDir, "daemon.lock"), LockFile)
	assert.Equal(t, filepath.Join(logDir, "daemon.log"), DaemonLogFile)
	assert.Equal(t, filepath.Join(logDir, "start.log"), StartLogFile)
	assert.Equal(t, filepath.Join(logDir, "stop.log"), StopLogFile)
}

func TestSetupOutputFilesGlobalMkdirError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	ctrl := gomock.NewController(t)
	utilMockAPI := mock_util.NewMockUtilAPI(ctrl)
	utilMockAPI.EXPECT().GlobalSltDir().Times(1).Return(tempDir)
	utilAPI = utilMockAPI

	inputerr := errors.New("some mkdir error")
	mkdirAll = func(path string, perm fs.FileMode) error {
		assert.Equal(t, filepath.Join(tempDir, "daemon"), path)
		return inputerr
	}
	t.Cleanup(cleanupTest)

	err := setupOutputFiles(false)

	assert.Equal(t, "unable to create daemon directory with error: some mkdir error", err.Error())
}

func TestCreateLogFile(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	f, err := createLogFile(filepath.Join(tempDir, "test.log"))
	t.Cleanup(func() { f.Close() })
	assert.Nil(t, err)
	_, err = os.Stat(filepath.Join(tempDir, "test.log"))
	assert.Nil(t, err)
}

func TestCreateLogFileError(t *testing.T) {
	inputerr := errors.New("some create error")
	fileName := "somefilename"
	createFile = func(name string) (*os.File, error) {
		assert.Equal(t, fileName, name)
		return nil, inputerr
	}
	t.Cleanup(cleanupTest)
	file, err := createLogFile(fileName)
	assert.Nil(t, file)
	assert.Equal(t, "could not create log file with error: some create error", err.Error())
}

func TestCreateLockFile(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	inputLock := Lock{5421, "http://someurl.com"}

	err := createLockFile(inputLock.PID, inputLock.URL)
	assert.Nil(t, err)

	lock, err := readLockfile()

	assert.Nil(t, err)
	assert.Equal(t, inputLock, lock)
}

func TestCreateLockFileCreateError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	inputLock := Lock{5421, "http://someurl.com"}

	createFile = func(name string) (*os.File, error) {
		assert.Equal(t, LockFile, name)
		return nil, errors.New("some create error")
	}
	t.Cleanup(cleanupTest)

	err := createLockFile(inputLock.PID, inputLock.URL)
	assert.Equal(t, "unable to create lock file with error: some create error", err.Error())
}

func TestCreateLockFileMarshalIndentError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	inputLock := Lock{5421, "http://someurl.com"}

	inputerr := errors.New("some json marshal error")

	jsonMarshalIndent = func(v any, prefix string, indent string) ([]byte, error) {
		return nil, inputerr
	}
	t.Cleanup(cleanupTest)

	err := createLockFile(inputLock.PID, inputLock.URL)
	assert.Equal(t, "unable to create lock file with error: some json marshal error", err.Error())
}

func TestCreateLockFileWriteError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	inputLock := Lock{5421, "http://someurl.com"}
	createFile = func(name string) (*os.File, error) {
		assert.Equal(t, LockFile, name)
		return nil, nil
	}
	t.Cleanup(cleanupTest)

	err := createLockFile(inputLock.PID, inputLock.URL)
	assert.Equal(t, "unable to create lock file with error: invalid argument", err.Error())
}

func TestReadLockfileStatError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	setupTestLogger(t, tempDir)
	lock, err := readLockfile()
	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
	assert.Equal(t, Lock{}, lock)
}

func TestReadLockfileReadFileError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	readFile = func(filename string) ([]byte, error) {
		assert.Equal(t, LockFile, filename)
		return nil, os.ErrNotExist
	}
	t.Cleanup(cleanupTest)

	setupTestLogger(t, tempDir)
	f, _ := os.Create(LockFile)
	f.Close()
	lock, err := readLockfile()
	assert.Equal(t, "SLT Daemon not running with error: file does not exist", err.Error())
	assert.Equal(t, Lock{}, lock)
}

func TestReadLockfileUnmarshalError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	setupTestLogger(t, tempDir)
	f, _ := os.Create(LockFile)
	f.Close()
	lock, err := readLockfile()
	assert.Equal(t, "unable to read and parse lock found in \n "+LockFile+" with error: unexpected end of JSON input", err.Error())
	assert.Equal(t, Lock{}, lock)
}

func TestPidRunning(t *testing.T) {
	pid := os.Getpid()
	assert.True(t, pidRunning(pid))
}

func TestPidRunningFindProcessError(t *testing.T) {
	assert.False(t, pidRunning(666666))
}

func TestPidRunningAlreadyError(t *testing.T) {
	GOOS = "darwin"

	inputerr := errors.New("os: process already finished")
	signalProcess = func(process *os.Process, sig os.Signal) error {
		assert.Equal(t, syscall.Signal(0), sig)
		return inputerr
	}
	t.Cleanup(cleanupTest)

	pid := os.Getpid()
	assert.False(t, pidRunning(pid))
}

func TestPidRunningNotOkErr(t *testing.T) {
	GOOS = "darwin"

	inputerr := errors.New("some random err")
	signalProcess = func(process *os.Process, sig os.Signal) error {
		assert.Equal(t, syscall.Signal(0), sig)
		return inputerr
	}
	t.Cleanup(cleanupTest)
	pid := os.Getpid()
	assert.False(t, pidRunning(pid))
}

func TestPidRunningEsrchrror(t *testing.T) {
	GOOS = "darwin"
	signalProcess = func(process *os.Process, sig os.Signal) error {
		assert.Equal(t, syscall.Signal(0), sig)
		return syscall.ESRCH
	}
	t.Cleanup(cleanupTest)
	pid := os.Getpid()
	assert.False(t, pidRunning(pid))
}

func TestPidRunningEpermError(t *testing.T) {
	GOOS = "darwin"
	signalProcess = func(process *os.Process, sig os.Signal) error {
		assert.Equal(t, syscall.Signal(0), sig)
		return syscall.EPERM
	}
	t.Cleanup(cleanupTest)
	pid := os.Getpid()
	assert.True(t, pidRunning(pid))
}

func TestPidRunningOtherSyscallError(t *testing.T) {
	GOOS = "darwin"
	signalProcess = func(process *os.Process, sig os.Signal) error {
		assert.Equal(t, syscall.Signal(0), sig)
		return syscall.EINVAL
	}
	t.Cleanup(cleanupTest)
	pid := os.Getpid()
	assert.False(t, pidRunning(pid))
}

func TestGetRunning(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	LockFile = filepath.Join(tempDir, "daemon.lock")

	lock, err := getRunning()

	assert.Nil(t, err)
	assert.Equal(t, Lock{}, lock)
}

func TestGetRunningAlready(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	lock := Lock{os.Getpid(), "http://someurl.com"}

	createLockFile(lock.PID, lock.URL)

	ret, err := getRunning()

	assert.Nil(t, err)
	assert.Equal(t, lock, ret)
}

func TestGetRunningLockExistNotRunning(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	lock := Lock{666666, "http://someurl.com"}

	createLockFile(lock.PID, lock.URL)

	ret, err := getRunning()

	assert.Nil(t, err)
	assert.Equal(t, Lock{}, ret)
}

func TestGetRunningRemoveLockFileError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	lock := Lock{666666, "http://someurl.com"}

	inputError := errors.New("some remove error")
	removeFile = func(name string) error {
		assert.Equal(t, LockFile, name)
		return inputError
	}
	t.Cleanup(cleanupTest)
	createLockFile(lock.PID, lock.URL)

	ret, err := getRunning()

	assert.Equal(t, "SLT Daemon not running and failed cleaning up old/stale lock file with error: some remove error", err.Error())
	assert.Equal(t, Lock{}, ret)
}

func TestCreateCmd(t *testing.T) {
	cmd, err := createCmd(2020, false, false)
	assert.Nil(t, err)
	args := cmd.Args
	fmt.Println(args)
	assert.Equal(t, "daemon", args[1])
	assert.Equal(t, "--run", args[2])
	assert.Equal(t, "--port=2020", args[3])
	assert.Equal(t, 4, len(args))
}

func TestCreateCmdLocalAndOpen(t *testing.T) {
	cmd, err := createCmd(2020, true, true)
	assert.Nil(t, err)
	args := cmd.Args
	fmt.Println(args)
	assert.Equal(t, "daemon", args[1])
	assert.Equal(t, "--run", args[2])
	assert.Equal(t, "--port=2020", args[3])
	assert.Equal(t, "--local", args[4])
	assert.Equal(t, "--open", args[5])
	assert.Equal(t, 6, len(args))
}

func TestCreateCmdError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	GOOS = "windows"
	inputerr := errors.New("some abs error")
	filepathAbs = func(path string) (string, error) {
		assert.Equal(t, os.Args[0], path)
		return "", inputerr
	}
	t.Cleanup(cleanupTest)

	cmd, err := createCmd(2020, false, false)
	assert.Equal(t, "could not turn path absolute with error: some abs error", err.Error())
	assert.Nil(t, cmd)
}

func TestStopDaemonReadLockError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	LockFile = filepath.Join(tempDir, "daemon.lock")

	lock, err := stopDaemon()
	assert.True(t, strings.Contains(err.Error(), "no such file or directory") || strings.Contains(err.Error(), "cannot find the file specified"))
	assert.Equal(t, Lock{}, lock)
}

func TestStopDaemonFindProcessError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	lock := Lock{os.Getpid(), "http://someurl.com"}

	createLockFile(lock.PID, lock.URL)
	inputerr := errors.New("some kill process error")
	killProcess = func(process *os.Process) error {
		return inputerr
	}
	t.Cleanup(cleanupTest)

	ret, err := stopDaemon()
	assert.Equal(t, "unable to kill PID ["+strconv.Itoa(lock.PID)+"] with error: some kill process error", err.Error())
	assert.Equal(t, lock, ret)
}

func TestStopDaemonRemoveError(t *testing.T) {
	tempDir := setupTestLogDirectory(t)
	setupTestLogger(t, tempDir)
	LockFile = filepath.Join(tempDir, "daemon.lock")
	lock := Lock{os.Getpid(), "http://someurl.com"}

	createLockFile(lock.PID, lock.URL)
	killProcess = func(process *os.Process) error {
		return nil
	}
	inputError := errors.New("some remove error")
	removeFile = func(name string) error {
		assert.Equal(t, LockFile, name)
		return inputError
	}

	t.Cleanup(cleanupTest)

	ret, err := stopDaemon()
	assert.Equal(t, "unable to remove lockfile for PID ["+strconv.Itoa(lock.PID)+"] with error: some remove error", err.Error())
	assert.Equal(t, lock, ret)
}
