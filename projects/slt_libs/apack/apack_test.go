/*******************************************************************************
 * @file
 * @brief Tests invocation and cancellation of apack functions and installer engines.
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
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slt/slt_core/metadata"
	mock_apack "slt/slt_libs/mocks/apack"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

var wd string
var apackFilename string
var wrongApackFilename string
var apackFolder string
var apackExe string
var apackStream string

const apackJSONValid = "{\"id\":\"test_apack\",\"description\":\"Test apack to emulate SLT Installer Engines.\",\"label\":\"Test apack\",\"path\":[\".\"],\"function\":{\"install\":{\"cmd\":\"$(test_apack) install [ --id ${id} ] [ --path ${path} ]\"},\"list\":{\"cmd\":\"$(test_apack) list [ --sites ${sites} ]\"}},\"executable\":{\"test_apack:linux.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:macosx.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:win32.x86_64\":{\"exe\":\"test_apack.exe\",\"optional\":true,\"lib\":[\"JLinkARM.dll\",\"emdll0.dll\",\"libapack.dll\"]}},\"option\":{\"log\":{\"name\":\"Enable log\",\"description\":\"Turns on the complete logging of traffic into a silink_\\u003cPID\\u003e.log file.\",\"type\":\"boolean\",\"default\":\"false\"},\"pollDelay\":{\"name\":\"EMUCOM Polling Delay (uSec)\",\"description\":\"Sets the polling delay in microseconds, for how regularly the EMUCOM port is polled for data.\",\"type\":\"integer\",\"default\":\"5000\"}},\"featureLevel\":1,\"requiredFeatureLevel\":\"apack.core:1\"}"
const dyldLibPath = "DYLD_LIBRARY_PATH"
const ldLibPath = "LD_LIBRARY_PATH"
const testLibPath = "TEST_ENV"

var cmdUtilMock *mock_apack.MockCmdUtilAPI
var cmdMock *mock_apack.MockCmdAPI
var wingMock *mock_util.MockWingGoAPI
var utilMock *mock_util.MockUtilAPI
var ctrl *gomock.Controller
var apackAPI ApackAPI

func initMocks(t *testing.T) {
	apacksMapMutex.Lock()
	apacksMap = nil
	apacksMapDir = ""
	apacksMapMutex.Unlock()

	ctrl = gomock.NewController(t)
	cmdUtilMock = mock_apack.NewMockCmdUtilAPI(ctrl)
	cmdMock = mock_apack.NewMockCmdAPI(ctrl)
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	utilMock = mock_util.NewMockUtilAPI(ctrl)
	apackAPI = NewApackAPIExt(cmdUtilMock, utilMock, wingMock, util.NewSystemAPI())

	cmdUtilMock.EXPECT().PrepareCmd(gomock.Any(), gomock.Any()).AnyTimes().Return(cmdMock)
}

func newApackImplExtTest() Apack {
	return Apack{
		cmdUtil: cmdUtilMock,
		util:    utilMock,
		wing:    wingMock,
	}
}

func newApackImplTest() Apack {
	return Apack{
		cmdUtil: NewCmdUtilAPI(),
		util:    util.NewUtilAPI(),
		wing:    util.NewWingGoAPI(),
	}
}

func TestMain(m *testing.M) {

	slttestlib.BeginPackageTests()
	removeCancelFilesFn := func() {
		filepath.Walk(".", func(path string, info fs.FileInfo, err error) error {
			if !info.IsDir() && strings.HasSuffix(info.Name(), ".cancel") {
				os.Remove(path)
			}
			return nil
		})
	}
	removeCancelFilesFn()

	os.Setenv("UNIT_TESTING_ACTIVE", "1")
	var err error
	wd, err = os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	mocksEngines := filepath.Join(wd, "../mocks/apack/engines")
	apackFilename = filepath.Join(mocksEngines, "test_apack.json")
	wrongApackFilename = filepath.Join(mocksEngines, "test_apack_wrong.json")
	if _, err := os.Stat(apackFilename); errors.Is(err, os.ErrNotExist) {
		fmt.Println(err)
		os.Exit(-1)
	}

	// Copy engines fixtures into the sandbox (do not write under mocks/).
	apackRoot := filepath.Join(slttestlib.PackageTestDir(), "apack")
	apackFolder = filepath.Join(apackRoot, "engines")
	if err := os.MkdirAll(apackFolder, 0o755); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	// Root-level apack-link.json is required for LaunchUI folder scans.
	mocksApackRoot := filepath.Join(wd, "../mocks/apack")
	if err := copyFileForTest(filepath.Join(mocksApackRoot, "apack-link.json"), filepath.Join(apackRoot, "apack-link.json")); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	entries, err := os.ReadDir(mocksEngines)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		src := filepath.Join(mocksEngines, e.Name())
		dst := filepath.Join(apackFolder, e.Name())
		if err := copyFileForTest(src, dst); err != nil {
			fmt.Println(err)
			os.Exit(-1)
		}
	}
	apackFilename = filepath.Join(apackFolder, "test_apack.json")
	wrongApackFilename = filepath.Join(apackFolder, "test_apack_wrong.json")

	if osName := runtime.GOOS; osName == "windows" {
		apackExe = filepath.Join(apackFolder, "test_apack.exe")
	} else {
		apackExe = filepath.Join(apackFolder, "test_apack")
	}
	fExe, err := os.Create(apackExe)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	fExe.Close()
	_ = os.Chmod(apackExe, 0o755)

	m.Run()

	os.Remove(apackExe)
	os.Unsetenv(testLibPath)
	os.Unsetenv("UNIT_TESTING_ACTIVE")
	removeCancelFilesFn()
}

func copyFileForTest(src, dst string) error {
	in, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, in, 0o644)
}

func TestRunApack(t *testing.T) {
	initMocks(t)
	stdOut := io.NopCloser(strings.NewReader("Stdout\n\n\n\n"))
	stdErr := io.NopCloser(strings.NewReader("Stderr\n\n\n\n"))

	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	cmdMock.EXPECT().SetDir(gomock.Any()).Times(1)
	cmdMock.EXPECT().SetEnv(gomock.Any()).Times(1)
	cmdMock.EXPECT().StdoutPipe().Times(1).Return(stdOut, nil)
	cmdMock.EXPECT().StderrPipe().Times(1).Return(stdErr, nil)
	cmdMock.EXPECT().Start().Times(1).Return(nil)
	cmdMock.EXPECT().Wait().Times(1).Do(func() {
		stdOut.Close()
		stdErr.Close()
	}).Return(nil)
	cmdMock.EXPECT().Cleanup().Times(1).Return(nil)

	res, err := apackAPI.RunApack(apackFilename, "list", &metadata.ApackParams{
		Consumer: printApack})

	assert.Nil(t, err)
	assert.Equal(t, "Stdout", strings.TrimSuffix(res.Stdout, "\n"))
	assert.Equal(t, "Stderr", strings.TrimSuffix(res.Stderr, "\n"))
	assert.True(t, len(apackStream) > 0)

	cmdMock.EXPECT().Cancel().Times(1).Return(errors.New("error cancel"))
	err = apackAPI.Cancel()
	assert.EqualError(t, err, "error cancel")
}

func printApack(s string) {
	apackStream = s
}

func TestApackCancel(t *testing.T) {
	initMocks(t)
	err := apackAPI.Cancel()
	assert.Nil(t, err)
}

func TestApi(t *testing.T) {
	sltApack := newApackImplTest()
	assert.False(t, sltApack.wing.PathExists("not exist"))

	sltApack.util.SltDir()
	cmd := sltApack.cmdUtil.PrepareCmd("none").(CmdAPI)
	cmd.SetDir("")
	var env []string
	cmd.SetEnv(env)
	_, err := cmd.StdoutPipe()
	assert.Nil(t, err)
	_, err = cmd.StderrPipe()
	assert.Nil(t, err)
	err = cmd.Start()
	assert.NotNil(t, err)
	err = cmd.Wait()
	assert.NotNil(t, err)
	assert.Equal(t, -1, cmd.GetPID())

	cmd = prepareTestCmd(0)
	err = cmd.Start()
	assert.NoError(t, err)
	assert.NotEqual(t, -1, cmd.GetPID())
	err = cmd.Wait()
	assert.NoError(t, err)

	sltApack = newApackImplTest()
	_, err = sltApack.RunApack("unknown", "unknown", nil)
	assert.Contains(t, err.Error(), "loadApack: unknown does not exist or does not have .json extension")

	apackAPI := NewApackAPI()
	assert.NotNil(t, apackAPI)
}

func TestRunEngine(t *testing.T) {
	initMocks(t)
	initRunEngine()

	cmdMock.EXPECT().Cleanup().Times(1).Return(nil)
	res, err := apackAPI.RunEngine("testEngine", "list", nil)

	assert.Nil(t, err)
	assert.Equal(t, "Stdout", strings.TrimSuffix(res.Stdout, "\n"))
	assert.Equal(t, "Stderr", strings.TrimSuffix(res.Stderr, "\n"))
}

func TestRunEngineReloadsCacheAfterActiveInstallationChange(t *testing.T) {
	initMocks(t)

	const engineName = "active-change-engine"
	previousEngineInfo, hadPreviousEngineInfo := installerEnginesMap[engineName]
	t.Cleanup(func() {
		if hadPreviousEngineInfo {
			installerEnginesMap[engineName] = previousEngineInfo
		} else {
			delete(installerEnginesMap, engineName)
		}
	})
	installerEnginesMap[engineName] = engineInfo{folder: "engine", apackFilename: "engine.json"}

	createInstallation := func(name string) string {
		installDir := filepath.Join(slttestlib.TempDir(t), name, "slt")
		engineDir := filepath.Join(installDir, "engines", "engine")
		assert.NoError(t, os.MkdirAll(engineDir, 0o755))

		data, err := os.ReadFile(apackFilename)
		assert.NoError(t, err)
		assert.NoError(t, os.WriteFile(filepath.Join(engineDir, "engine.json"), data, 0o644))
		return installDir
	}

	installDirA := createInstallation("a")
	installDirB := createInstallation("b")
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	utilMock.EXPECT().SltDir().Times(2).Return(installDirA).Return(installDirB)

	_, err := apackAPI.RunEngine(engineName, "unknown", nil)
	assert.EqualError(t, err, "function not found for: unknown")

	_, err = apackAPI.RunEngine(engineName, "unknown", nil)
	assert.EqualError(t, err, "function not found for: unknown")

	apacksMapMutex.Lock()
	defer apacksMapMutex.Unlock()
	assert.Equal(t, installDirB, apacksMapDir)
	assert.Equal(t, filepath.Join(installDirB, "engines", "engine"), apacksMap[engineName].ApackDirectory)
}

func TestRunEngineMissingAllArgsFailure(t *testing.T) {
	initMocks(t)

	engineInfo := engineInfo{folder: "", apackFilename: "test_apack.json"}
	installerEnginesMap["testEngine"] = engineInfo

	apackParent := filepath.Dir(apackFolder)

	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	utilMock.EXPECT().SltDir().AnyTimes().Return(apackParent)

	_, err := apackAPI.RunEngine("testEngine", "check", nil)
	assert.Contains(t, err.Error(), "required parameter is missing in command")
}

func TestRunEngineMissingSomeArgsFailure(t *testing.T) {
	initMocks(t)

	engineInfo := engineInfo{folder: "", apackFilename: "test_apack.json"}
	installerEnginesMap["testEngine"] = engineInfo

	apackParent := filepath.Dir(apackFolder)

	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	utilMock.EXPECT().SltDir().AnyTimes().Return(apackParent)
	argsMap := metadata.ApackArgsMap{
		"serialno": "12323232",
		"address":  "address",
	}

	_, err := apackAPI.RunEngine("testEngine", "test", &metadata.ApackParams{ArgsMap: argsMap})
	assert.Contains(t, err.Error(), "required parameter is missing in command")
}

func TestRunEngineUnknownEngine(t *testing.T) {
	initMocks(t)

	utilMock.EXPECT().SltDir().AnyTimes().Return("")
	installerEnginesMap = make(map[string]engineInfo)
	apacksMap = make(map[string]*metadata.ApackStruct)

	_, err := apackAPI.RunEngine("unknownEngine", "list", nil)

	assert.EqualError(t, err, "unknown engine: unknownEngine")
}

func TestRunEngineApackNullFailure(t *testing.T) {
	initMocks(t)

	utilMock.EXPECT().SltDir().AnyTimes().Return("")
	apacksMap = make(map[string]*metadata.ApackStruct)
	apacksMap["nullEngine"] = nil

	_, err := apackAPI.RunEngine("nullEngine", "list", nil)

	assert.EqualError(t, err, "cannot load installer engine: nullEngine")
}

func TestRunEngineApackLoadFailure(t *testing.T) {
	initMocks(t)

	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(false)
	engineInfo := engineInfo{folder: "", apackFilename: "json.json"}
	installerEnginesMap["testEngine"] = engineInfo
	utilMock.EXPECT().SltDir().AnyTimes().Return("")

	_, err := apackAPI.RunEngine("testEngine", "list", nil)

	assert.Contains(t, err.Error(), "does not exist or does not have .json extension")
}

func TestRunApackLoadFailure(t *testing.T) {
	initMocks(t)
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(false)

	_, err := apackAPI.RunApack("none", "list", nil)

	assert.Contains(t, err.Error(), "loadApack: none does not exist or does not have .json extension")
}

func initRunEngine() {
	engineInfo := engineInfo{folder: "", apackFilename: "test_apack.json"}
	installerEnginesMap["testEngine"] = engineInfo

	stdOut := io.NopCloser(strings.NewReader("Stdout"))
	stdErr := io.NopCloser(strings.NewReader("Stderr"))
	apackParent := filepath.Dir(apackFolder)

	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	utilMock.EXPECT().SltDir().Times(1).Return(apackParent)
	cmdMock.EXPECT().SetDir(gomock.Any()).Times(1).Return()
	cmdMock.EXPECT().SetEnv(gomock.Any()).Times(1)
	cmdMock.EXPECT().StdoutPipe().Times(1).Return(stdOut, nil)
	cmdMock.EXPECT().StderrPipe().Times(1).Return(stdErr, nil)
	cmdMock.EXPECT().Start().Times(1).Return(nil)
	cmdMock.EXPECT().Wait().Times(1).Do(func() {
		stdOut.Close()
		stdErr.Close()
	}).Return(nil)
}

func TestRunEngineFunctionNotFound(t *testing.T) {
	initMocks(t)

	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	engineInfo := engineInfo{folder: "", apackFilename: "test_apack.json"}
	installerEnginesMap["testEngine"] = engineInfo
	apackParent := filepath.Dir(apackFolder)
	utilMock.EXPECT().SltDir().AnyTimes().Return(apackParent)

	_, err := apackAPI.RunEngine("testEngine", "unknwon", nil)

	assert.EqualError(t, err, "function not found for: unknwon")
}

func TestRunApackParseCommandLineFailure(t *testing.T) {
	initMocks(t)

	apackJSON := "{\"id\":\"test_apack\",\"description\":\"Test apack to emulate SLT Installer Engines.\",\"label\":\"Test apack\",\"path\":[\".\"],\"function\":{\"install\":{\"cmd\":\"$(test_apack) install [ --id ${id} ] [ --path ${path} ]\"},\"list\":{\"cmd\":\"(test_apack) list [ --sites ${sites} ]\"}},\"executable\":{\"test_apack:linux.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:macosx.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:win32.x86_64\":{\"exe\":\"test_apack.exe\",\"optional\":true,\"lib\":[\"JLinkARM.dll\",\"emdll0.dll\",\"libapack.dll\"]}},\"option\":{\"log\":{\"name\":\"Enable log\",\"description\":\"Turns on the complete logging of traffic into a silink_\\u003cPID\\u003e.log file.\",\"type\":\"boolean\",\"default\":\"false\"},\"pollDelay\":{\"name\":\"EMUCOM Polling Delay (uSec)\",\"description\":\"Sets the polling delay in microseconds, for how regularly the EMUCOM port is polled for data.\",\"type\":\"integer\",\"default\":\"5000\"}},\"featureLevel\":1,\"requiredFeatureLevel\":\"apack.core:1\"}"
	apackByte := []byte(apackJSON)
	var apackInfo metadata.ApackStruct
	err := json.Unmarshal(apackByte, &apackInfo)
	if err != nil {
		fmt.Printf("Error while test apack parse: %v\n", err)
		os.Exit(-1)
	}

	sltApack := newApackImplTest()
	_, err = sltApack.RunApackFunc(&apackInfo, "list", nil)

	assert.Contains(t, err.Error(), "executable not found in command")
}

func TestRunApackFindExecutableFailure(t *testing.T) {
	initMocks(t)

	apackJSON := "{\"id\":\"test_apack\",\"description\":\"Test apack to emulate SLT Installer Engines.\",\"label\":\"Test apack\",\"path\":[\".\"],\"function\":{\"install\":{\"cmd\":\"$(test_apack) install [ --id ${id} ] [ --path ${path} ]\"},\"list\":{\"cmd\":\"$(wrong) list [ --sites ${sites} ]\"}},\"executable\":{\"test_apack:linux.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:macosx.x86_64\":{\"exe\":\"test_apack\",\"optional\":true},\"test_apack:win32.x86_64\":{\"exe\":\"test_apack.exe\",\"optional\":true,\"lib\":[\"JLinkARM.dll\",\"emdll0.dll\",\"libapack.dll\"]}},\"option\":{\"log\":{\"name\":\"Enable log\",\"description\":\"Turns on the complete logging of traffic into a silink_\\u003cPID\\u003e.log file.\",\"type\":\"boolean\",\"default\":\"false\"},\"pollDelay\":{\"name\":\"EMUCOM Polling Delay (uSec)\",\"description\":\"Sets the polling delay in microseconds, for how regularly the EMUCOM port is polled for data.\",\"type\":\"integer\",\"default\":\"5000\"}},\"featureLevel\":1,\"requiredFeatureLevel\":\"apack.core:1\"}"
	apackByte := []byte(apackJSON)
	var apackInfo metadata.ApackStruct
	err := json.Unmarshal(apackByte, &apackInfo)
	if err != nil {
		fmt.Printf("Error while test apack parse: %v\n", err)
		os.Exit(-1)
	}

	sltApack := newApackImplTest()
	_, err = sltApack.RunApackFunc(&apackInfo, "list", nil)

	assert.EqualError(t, err, "executable for wrong not found")
}

func TestRunApackStdoutFailure(t *testing.T) {
	initMocks(t)
	sltApack := newApackImplExtTest()

	apackByte := []byte(apackJSONValid)
	var apackInfo metadata.ApackStruct
	err := json.Unmarshal(apackByte, &apackInfo)
	if err != nil {
		fmt.Printf("Error while test apack parse: %v\n", err)
		os.Exit(-1)
	}
	apackParent := filepath.Dir(apackFolder)
	apackInfo.ApackDirectory = apackFolder

	utilMock.EXPECT().SltDir().AnyTimes().Return(apackParent)
	cmdMock.EXPECT().SetDir(gomock.Any()).Times(1).Return()
	cmdMock.EXPECT().SetEnv(gomock.Any()).Times(1)
	cmdMock.EXPECT().StdoutPipe().Times(1).Return(nil, errors.New("StdoutPipe failure"))

	_, err = sltApack.RunApackFunc(&apackInfo, "list", nil)

	assert.EqualError(t, err, "StdoutPipe failure")
}

func testApackInfo(t *testing.T) metadata.ApackStruct {
	t.Helper()
	var apackInfo metadata.ApackStruct
	err := json.Unmarshal([]byte(apackJSONValid), &apackInfo)
	assert.NoError(t, err)
	apackInfo.ApackDirectory = apackFolder
	return apackInfo
}

func toolExitError(t *testing.T, code int) error {
	t.Helper()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", fmt.Sprintf("exit %d", code))
	} else {
		cmd = exec.Command("sh", "-c", fmt.Sprintf("exit %d", code))
	}
	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != code {
		t.Fatalf("expected exit status %d, got %v", code, err)
	}
	return err
}

func TestRunApackFuncInheritStdio(t *testing.T) {
	initMocks(t)
	sltApack := newApackImplExtTest()
	apackInfo := testApackInfo(t)

	utilMock.EXPECT().SltDir().AnyTimes().Return(filepath.Dir(apackFolder))
	cmdMock.EXPECT().SetDir(gomock.Any()).Times(1)
	cmdMock.EXPECT().SetEnv(gomock.Any()).Times(1)
	cmdMock.EXPECT().SetStdio(os.Stdin, os.Stdout, os.Stderr).Times(1)
	cmdMock.EXPECT().Start().Times(1).Return(nil)
	cmdMock.EXPECT().Wait().Times(1).Return(nil)
	cmdMock.EXPECT().Cleanup().Times(1).Return(nil)

	res, err := sltApack.RunApackFunc(&apackInfo, "list", &metadata.ApackParams{InheritStdio: true})

	assert.NoError(t, err)
	assert.Empty(t, res.Stdout)
	assert.Empty(t, res.Stderr)
}

func TestRunApackFuncInheritStdioExitError(t *testing.T) {
	initMocks(t)
	sltApack := newApackImplExtTest()
	apackInfo := testApackInfo(t)
	exitErr := toolExitError(t, 2)

	utilMock.EXPECT().SltDir().AnyTimes().Return(filepath.Dir(apackFolder))
	cmdMock.EXPECT().SetDir(gomock.Any()).Times(1)
	cmdMock.EXPECT().SetEnv(gomock.Any()).Times(1)
	cmdMock.EXPECT().SetStdio(os.Stdin, os.Stdout, os.Stderr).Times(1)
	cmdMock.EXPECT().Start().Times(1).Return(nil)
	cmdMock.EXPECT().Wait().Times(1).Return(exitErr)

	res, err := sltApack.RunApackFunc(&apackInfo, "list", &metadata.ApackParams{InheritStdio: true})

	var got *exec.ExitError
	assert.ErrorAs(t, err, &got)
	assert.Equal(t, 2, got.ExitCode())
	assert.Empty(t, res.Stdout)
	assert.Empty(t, res.Stderr)
}

func TestRunApackStdErrFailure(t *testing.T) {
	initMocks(t)
	sltApack := newApackImplExtTest()

	apackByte := []byte(apackJSONValid)
	var apackInfo metadata.ApackStruct
	err := json.Unmarshal(apackByte, &apackInfo)
	if err != nil {
		fmt.Printf("Error while test apack parse: %v\n", err)
		os.Exit(-1)
	}
	apackParent := filepath.Dir(apackFolder)
	apackInfo.ApackDirectory = apackFolder
	stdOut := io.NopCloser(strings.NewReader("stdOut"))

	utilMock.EXPECT().SltDir().AnyTimes().Return(apackParent)
	cmdMock.EXPECT().SetDir(gomock.Any()).Times(1).Return()
	cmdMock.EXPECT().SetEnv(gomock.Any()).Times(1)
	cmdMock.EXPECT().StdoutPipe().Times(1).Return(stdOut, nil)
	cmdMock.EXPECT().StderrPipe().Times(1).Return(nil, errors.New("StderrPipe failure"))

	_, err = sltApack.RunApackFunc(&apackInfo, "list", nil)

	assert.EqualError(t, err, "StderrPipe failure")
}

func TestRunApackStartFailure(t *testing.T) {
	initMocks(t)
	sltApack := newApackImplExtTest()

	apackByte := []byte(apackJSONValid)
	var apackInfo metadata.ApackStruct
	err := json.Unmarshal(apackByte, &apackInfo)
	if err != nil {
		fmt.Printf("Error while test apack parse: %v\n", err)
		os.Exit(-1)
	}
	apackParent := filepath.Dir(apackFolder)
	apackInfo.ApackDirectory = apackFolder
	stdOut := io.NopCloser(strings.NewReader("stdOut"))
	stdErr := io.NopCloser(strings.NewReader("stdOut"))

	utilMock.EXPECT().SltDir().AnyTimes().Return(apackParent)
	cmdMock.EXPECT().SetDir(gomock.Any()).Times(1).Return()
	cmdMock.EXPECT().SetEnv(gomock.Any()).Times(1)
	cmdMock.EXPECT().StdoutPipe().Times(1).Return(stdOut, nil)
	cmdMock.EXPECT().StderrPipe().Times(1).Return(stdErr, nil)
	cmdMock.EXPECT().Start().Times(1).Return(errors.New("Start failure"))

	_, err = sltApack.RunApackFunc(&apackInfo, "list", nil)

	assert.EqualError(t, err, "Start failure")
}

func TestRunApackWaitFailure(t *testing.T) {
	initMocks(t)
	sltApack := newApackImplExtTest()

	apackByte := []byte(apackJSONValid)
	var apackInfo metadata.ApackStruct
	err := json.Unmarshal(apackByte, &apackInfo)
	if err != nil {
		fmt.Printf("Error while test apack parse: %v\n", err)
		os.Exit(-1)
	}
	apackParent := filepath.Dir(apackFolder)
	apackInfo.ApackDirectory = apackFolder
	stdOut := io.NopCloser(strings.NewReader("stdOut"))
	stdErr := io.NopCloser(strings.NewReader("stdOut"))

	utilMock.EXPECT().SltDir().AnyTimes().Return(apackParent)
	cmdMock.EXPECT().SetDir(gomock.Any()).Times(1).Return()
	cmdMock.EXPECT().SetEnv(gomock.Any()).Times(1)
	cmdMock.EXPECT().StdoutPipe().Times(1).Return(stdOut, nil)
	cmdMock.EXPECT().StderrPipe().Times(1).Return(stdErr, nil)
	cmdMock.EXPECT().Start().Times(1).Return(nil)
	cmdMock.EXPECT().Wait().Times(1).Return(errors.New("Wait failure"))

	_, err = sltApack.RunApackFunc(&apackInfo, "list", nil)

	assert.EqualError(t, err, "Wait failure")
}

func TestLoadApackReadFileFailure(t *testing.T) {
	initMocks(t)
	sltApack := newApackImplExtTest()

	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)

	_, err := sltApack.loadApack("unknown", "", "")

	assert.NotNil(t, err)
}

func TestLoadApackJsonParseFailure(t *testing.T) {
	initMocks(t)
	sltApack := newApackImplExtTest()

	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)

	_, err := sltApack.loadApack(apackExe, "", "")

	assert.Contains(t, err.Error(), "does not exist or does not have .json extension")
}

func TestLoadApackFeatureLevelFailure(t *testing.T) {
	initMocks(t)
	sltApack := newApackImplExtTest()

	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)

	_, err := sltApack.loadApack(wrongApackFilename, "", "")
	assert.True(t, strings.Contains(err.Error(), "Required feature level check failed"))
}

func TestIsEndOfLine(t *testing.T) {
	assert.True(t, isEndOfLine('\u0085'))
	assert.True(t, isEndOfLine('\u2000'))
	assert.True(t, isEndOfLine('\u1680'))
	assert.False(t, isEndOfLine('\u200b'))
}

// Created by GitHub Copilot
func TestPrepareExe(t *testing.T) {
	// Create a temporary directory for the test
	tempDir := slttestlib.TempDir(t)

	// Create a test executable file
	exeName := "test_exe"
	if runtime.GOOS == "windows" {
		exeName = "test_exe.exe"
	}
	exePath := filepath.Join(tempDir, exeName)
	err := os.WriteFile(exePath, []byte("test"), 0755)
	assert.NoError(t, err)

	// Construct the executable key with platform
	var exeKey string
	if strings.HasPrefix(runtime.GOOS, "darwin") {
		exeKey = fmt.Sprintf("test_exe:%s.%s", "macosx", runtime.GOARCH)
	} else {
		exeKey = fmt.Sprintf("test_exe:%s.%s", runtime.GOOS, runtime.GOARCH)
	}

	// Create an ApackStruct with a valid executable for the current platform
	apack := metadata.ApackStruct{
		Id:             "test_apack",
		ApackDirectory: tempDir,
		Paths:          []string{"."},
		Executable: map[string]metadata.ApackExecutable{
			exeKey: {
				Exe:      exeName,
				Optional: false,
			},
		},
	}

	// Create Apack context
	context := newApackImplTest()

	// Call PrepareExe
	result, err := context.PrepareExe("test_exe", &apack)

	// Verify results
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, filepath.Clean(exePath), result.Path)
	assert.Equal(t, filepath.Clean(tempDir), result.Cwd)
}

// Created by GitHub Copilot
func TestPrepareExe_ExecutableNotFound(t *testing.T) {
	// Create a temporary directory for the test
	tempDir := slttestlib.TempDir(t)

	// Create an ApackStruct with an executable for a different platform (not matching current platform)
	wrongPlatform := "unknown.unknown"
	if runtime.GOOS == "linux" {
		wrongPlatform = "windows.x86_64"
	} else {
		wrongPlatform = "linux.x86_64"
	}

	apack := metadata.ApackStruct{
		Id:             "test_apack",
		ApackDirectory: tempDir,
		Paths:          []string{"."},
		Executable: map[string]metadata.ApackExecutable{
			"test_exe:" + wrongPlatform: {
				Exe:      "test_exe.exe",
				Optional: false,
			},
		},
	}

	// Create Apack context
	context := newApackImplTest()

	// Call PrepareExe - should return error since no matching platform executable exists
	result, err := context.PrepareExe("test_exe", &apack)

	// Verify error is returned
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "executable for test_exe not found")
}

// Created by GitHub Copilot
func TestRunApackFunc_CliApackNotFound(t *testing.T) {
	// Create an apack with a function that uses python (which is in sltCliApacksExecutables)
	apackJSON := `{
		"id":"test_apack",
		"description":"Test apack",
		"label":"Test apack",
		"path":["."],
		"function":{
			"test_func":{
				"cmd":"$(python) --version"
			}
		},
		"executable":{
			"python":{
				"exe":"python",
				"optional":true
			}
		}
	}`

	var apack metadata.ApackStruct
	err := json.Unmarshal([]byte(apackJSON), &apack)
	assert.NoError(t, err)

	apack.ApackDirectory = "/test/dir"

	// Create context with empty apackRegistry
	context := newApackImplTest()
	emptyRegistry := make(metadata.ApackRegistry)
	context.apackRegistry = &emptyRegistry

	// Call RunApackFunc - should fail because python is not in the registry
	_, err = context.RunApackFunc(&apack, "test_func", nil)

	// Verify error is returned (line 118)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Apack not found for python")
}

// Created by GitHub Copilot
// TestLoadApack_NonJsonExtension verifies that loadApack returns an error when the file extension is not .json
func TestLoadApack_NonJsonExtension(t *testing.T) {
	initMocks(t)
	defer ctrl.Finish()

	context := newApackImplExtTest()
	nonJsonFilename := "/path/to/file.txt"

	// Mock PathExists to return true
	wingMock.EXPECT().PathExists(nonJsonFilename).Return(true)

	// Call loadApack with non-.json file
	_, err := context.loadApack(nonJsonFilename, "", "")

	// Verify error is returned
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not have .json extension")
}

func TestAddBuiltInArgs(t *testing.T) {
	apack := &metadata.ApackStruct{
		ApackDirectory: "/test/apack/dir",
	}

	t.Run("adds built-in args to nil map", func(t *testing.T) {
		result := addBuiltInArgs(nil, apack)

		assert.NotNil(t, result)
		assert.Equal(t, "/test/apack/dir", result["apack.directory"])
	})

	t.Run("adds built-in args to existing map", func(t *testing.T) {
		existingMap := metadata.ApackArgsMap{
			"existingKey": "existingValue",
		}

		result := addBuiltInArgs(existingMap, apack)

		assert.Equal(t, "existingValue", result["existingKey"])
		assert.Equal(t, "/test/apack/dir", result["apack.directory"])
	})
}

func TestBuiltInArgsInParseFunction(t *testing.T) {
	apack := &metadata.ApackStruct{
		ApackDirectory: "/my/apack/path",
	}

	t.Run("apack.directory is substituted in command line", func(t *testing.T) {
		argsMap := addBuiltInArgs(nil, apack)
		cmd := "$(myexe) --path ${apack.directory}"

		result, err := parseFunction(cmd, argsMap)

		assert.NoError(t, err)
		assert.Equal(t, "myexe", result.executable)
		assert.Contains(t, result.args, "--path")
		assert.Contains(t, result.args, "/my/apack/path")
	})

	t.Run("apack.directory is omitted when addBuiltInArgs not called", func(t *testing.T) {
		// When addBuiltInArgs is NOT called, apack.directory is not in the argsMap
		// and should be omitted from the result
		argsMap := metadata.ApackArgsMap{} // empty map, no built-in args
		cmd := "$(myexe) --path ${apack.directory}"

		result, err := parseFunction(cmd, argsMap)

		assert.NoError(t, err)
		assert.Equal(t, "myexe", result.executable)
		// The arg is omitted entirely when not provided
		assert.Equal(t, []string{"--path"}, result.args)
		assert.NotContains(t, result.args, "/my/apack/path")
	})
}

// TestRunApackScannerBufferExceedsDefault verifies that executeProgramUntilFinished
// raises the stdout/stderr bufio.Scanner buffer above the default
// bufio.MaxScanTokenSize (64 KB). The scanner buffer settings are local to the
// function and not directly observable from a test, so this verifies the change
// behaviorally: a single line longer than the default cap must round-trip
// through RunApack and end up in res.Stdout / res.Stderr. Without the
// .Buffer() call, copyAndCapture would hit bufio.ErrTooLong and drop the line.
func TestRunApackScannerBufferExceedsDefault(t *testing.T) {
	tests := []struct {
		name    string
		lineLen int
	}{
		{name: "well under default 64 KB cap (1 KB)", lineLen: 1024},
		{name: "just over default 64 KB cap", lineLen: bufio.MaxScanTokenSize + 1024},
		{name: "comfortably above default cap (256 KB)", lineLen: 256 * 1024},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initMocks(t)

			longLine := strings.Repeat("a", tt.lineLen)
			stdOut := io.NopCloser(strings.NewReader(longLine + "\n"))
			stdErr := io.NopCloser(strings.NewReader(longLine + "\n"))

			wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
			cmdMock.EXPECT().SetDir(gomock.Any()).Times(1)
			cmdMock.EXPECT().SetEnv(gomock.Any()).Times(1)
			cmdMock.EXPECT().StdoutPipe().Times(1).Return(stdOut, nil)
			cmdMock.EXPECT().StderrPipe().Times(1).Return(stdErr, nil)
			cmdMock.EXPECT().Start().Times(1).Return(nil)
			cmdMock.EXPECT().Wait().Times(1).Do(func() {
				stdOut.Close()
				stdErr.Close()
			}).Return(nil)
			cmdMock.EXPECT().Cleanup().Times(1).Return(nil)

			res, err := apackAPI.RunApack(apackFilename, "list", nil)

			assert.Nil(t, err)
			assert.Equal(t, tt.lineLen, len(strings.TrimSuffix(res.Stdout, "\n")),
				"stdout long line was truncated; scanner buffer likely too small")
			assert.Equal(t, tt.lineLen, len(strings.TrimSuffix(res.Stderr, "\n")),
				"stderr long line was truncated; scanner buffer likely too small")
		})
	}
}

func TestSendInterrupt(t *testing.T) {
	// Non-windows sendInterrupt is a no-op stub. On Windows, a non-existent pid
	// may return an error after exercising GenerateConsoleCtrlEvent.
	err := sendInterrupt(os.Getpid() + 1_000_000)
	if runtime.GOOS != "windows" {
		assert.NoError(t, err)
	}
}
