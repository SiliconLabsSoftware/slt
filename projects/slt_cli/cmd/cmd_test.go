/*******************************************************************************
 * @file
 * @brief Tests command dispatch, flag forwarding, and root error handling.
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

/*Api
*/

package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/fatih/color"
	"github.com/golang/mock/gomock"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	mockApack "slt/slt_libs/mocks/apack"
	mockAssets "slt/slt_libs/mocks/assets"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

var (
	assetsAPIMock *mockAssets.MockAssetsAPI
	apackAPIMock  *mockApack.MockApackAPI
	coreAPIMock   *mockCore.MockCoreAPI
	utilAPIMock   *mockUtil.MockUtilAPI
	wingAPIMock   *mockUtil.MockWingGoAPI
	systemAPIMock *mockUtil.MockSystemAPI
)

func exitFnTest(_ int) {
	//do nothing, just avoid os.exit in tests
}

func TestMain(m *testing.M) {

	slttestlib.BeginPackageTests()
	os.Setenv("UNIT_TESTING_ACTIVE", "1")
	os.Setenv("SLT_CI", "true")
	exitFn = exitFnTest

	m.Run()

	os.Unsetenv("UNIT_TESTING_ACTIVE")
	os.Remove("manifest.json")
	os.RemoveAll("test/")

	pwd, _ := os.Getwd()
	var manifestDir string
	var testFile string
	if strings.HasSuffix(pwd, "cmd") {
		manifestDir = "manifest"
		testFile = "test.test"
	} else {
		manifestDir = filepath.Join(pwd, "cmd", "manifest/")
		testFile = filepath.Join(pwd, "cmd", "test.test")
	}
	os.RemoveAll(manifestDir)
	os.Remove(testFile)
}

func verifyError(t *testing.T, env string, testName string, expected string, checkPrefix bool) {
	cmd := exec.Command(os.Args[0], testName)
	cmd.Env = append(os.Environ(), env)
	stdout, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	gotBytes, _ := io.ReadAll(stdout)
	actual := string(gotBytes)
	err := cmd.Wait()
	if e, ok := err.(*exec.ExitError); !ok || e.Success() {
		t.Fatalf("Process ran with err %v, want exit status 1", err)
	}

	trimmed := strings.TrimSuffix(actual, "\n")

	//uncomment to dump the error to a file
	// var b strings.Builder
	// b.WriteString(testName + "\n")
	// b.WriteString("expected:\n")
	// b.WriteString(expected)
	// b.WriteString("\n\nactual:\n")
	// b.WriteString(trimmed)
	// b.WriteByte('\n')
	// if werr := os.WriteFile("verify_error_dump.txt", []byte(b.String()), 0644); werr != nil {
	// 	t.Logf("verify_error_dump.txt: %v", werr)
	// }

	if checkPrefix {
		assert.True(t, strings.HasPrefix(actual, expected), actual)
	} else {
		assert.Contains(t, expected, trimmed)
	}
}

// Clears every global variable that could possible be used in the command line so tests don't bleed into each other.
func clearAllCommandLine() {
	// Command handlers can subscribe to Ctrl+C directly, bypassing Execute's
	// normal deferred cleanup.  Remove any subscription left by a previous test
	// so it cannot intercept interrupts sent to the test process.
	if shutdownSignal != nil {
		signal.Stop(shutdownSignal)
		shutdownSignal = nil
	}
	once = sync.Once{}

	// daemon
	port = 0
	start = false
	run = false
	stop = false
	open = false
	local = false

	// install
	installNoLock = false
	installForce = false
	installSettings = ""
	installCheckUpdates = true

	// uninstall
	uninstallForce = false

	// running
	runStop = false

	// update
	sltUpdate = false
	argSkipRunningCheck = false
	engineName = ""
	forceUpdateVersion = ""
	updateList = false
	updateAll = false
	updatePath = ""
	updateNoCleanup = false
	updateDryRun = false
	updateCheckUpdates = true
	updateForce = false

	// manifest
	manifestPath = ""
	manifestEnginesUsed = ""
	manifestSinglefile = false
	manifestArchive = false
	manifestVerify = false
	manifestDistro = ""
	manifestSettings = ""
	manifestRecipe = ""

	// launch
	launchPackageId = ""
	launchArguments = ""
	launchList = false
	launchListMin = false

	// list
	listPackageIds = false
	listDeps = false
	listFilterVersion = ""
	listVersions = false
	listSettings = ""
	listReleaseStream = ""

	// locate
	argIsAll = false
	argSlconfFile = ""
	argIgnoreSlconf = false

	// default
	defaultAll = false

	// download
	downloadPath = ""
	downloadReleaseStream = ""

	// common (root.go)
	argEngine = ""
	argFileName = ""
	argUncOutput = false
	argJsonOutput = false
	argTokenFile = ""

	// lock create
	lockCreateOutput = ""
	lockOffline = false
	lockCreateCheckUpdates = true

	// lock update
	lockUpdateLockfile = ""
	lockUpdateDryRun = false
	lockUpdateCheckUpdates = true

	// pkg lint
	pkgLintForce = false
	pkgLintChecks = ""

	// pkg add
	pkgAddForce = false
	pkgAddEscape = false
	pkgAddEngine = ""

	// pkg remove
	pkgRemoveForce = false

	// Cobra command line flags
	// See https://github.com/spf13/cobra/issues/2163 for an example of why this is necessary
	// we can clear out our global variables, but it is necessary to reset command line flags 'changed'
	// parameters. Otherwise, certain command line features (such as 'are two flags mutually exclusive') will
	// fail in non-obvious ways since the command line THINKS they are set, just set to the default (but still
	// user set)
	for _, cmd := range rootCmd.Commands() {
		cmd.Flags().VisitAll(func(flag *pflag.Flag) {
			flag.Changed = false
		})
		for _, sub := range cmd.Commands() {
			sub.Flags().VisitAll(func(flag *pflag.Flag) {
				flag.Changed = false
			})
		}
	}
	exitFn = exitFnTest

	// Reset command output/error writers to nil so cmd.OutOrStdout() returns os.Stdout
	// This is important for tests using StealOutErrAndReport, which mocks os.Stdout
	rootCmd.SetOut(nil)
	rootCmd.SetErr(nil)
}

func TestRootCmdError(t *testing.T) {
	if os.Getenv("TEST_ROOT_CMD_ERROR") == "1" {
		// This subprocess uses a synthetic root command that deliberately fails.
		// Do not start the unrelated production SyncTools background operation,
		// which would otherwise initialize the Jenkins service profile.
		updateToolsAsyncFn = func(done chan struct{}) { close(done) }
		testCmd := &cobra.Command{
			Use:   "slt",
			Short: "Test cmd",
			Long:  `Test cmd.`,
			RunE: func(_ *cobra.Command, _ []string) error {
				return errors.New("Root cmd error")
			},
		}
		rootCmd = testCmd
		Execute()
		return
	}
	verifyError(t, "TEST_ROOT_CMD_ERROR=1", "-test.run=TestRootCmdError", "Error: Root cmd error", true)
}

func TestListCmd(t *testing.T) {
	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().List(gomock.Any()).Times(1).Return("OK", nil)
	coreAPI = coreAPIMock
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().ValidateRefs(gomock.Any()).Times(1).Return(nil)
	utilAPICopy := utilAPI
	defer func(copyAPI util.UtilAPI) {
		utilAPI = copyAPI
	}(utilAPICopy)

	utilAPI = mockUtilAPI
	mockUtilAPI.EXPECT().LoadSettings("test\test.ini").AnyTimes().Return(map[string]string{}, nil)

	rootCmd.SetArgs([]string{"list", "id", "-p", "--json", "-f", "filename", "-d", "--versions", "--version", "1.2.3", "--settings", "test\test.ini", "--release-stream", "2026-12"})
	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.Execute()

	w.Close()
	out, _ := io.ReadAll(r)
	assert.Equal(t, "OK\n", string(out))
}

func TestListCmdForwardsReleaseStream(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().List(gomock.Any()).Times(1).DoAndReturn(func(args commands.Args) (string, error) {
		assert.Equal(t, "2026-12", args[metadata.ArgReleaseStream])
		assert.Equal(t, []string{"aiml"}, args["ids"])
		assert.Equal(t, true, args["deps"])
		assert.Equal(t, true, args["listVersions"])
		return `{"releaseStreams":["2026-12"],"packages":["aiml/3.0.0"]}`, nil
	})
	coreAPI = coreAPIMock

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().ValidateRefs(gomock.Any()).Times(1).Return(nil)
	utilAPICopy := utilAPI
	defer func(copyAPI util.UtilAPI) {
		utilAPI = copyAPI
	}(utilAPICopy)
	utilAPI = mockUtilAPI

	rootCmd.SetArgs([]string{"list", "aiml", "--release-stream", "2026-12", "--deps", "--versions", "--json"})
	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.Execute()

	w.Close()
	out, _ := io.ReadAll(r)
	assert.Contains(t, string(out), "aiml/3.0.0")
	clearAllCommandLine()
}

func TestMcpCmd(t *testing.T) {
	// The MCP command blocks on RunMCPServer which runs indefinitely.
	// We can only verify that the command is properly registered.
	// Full integration testing of MCP server is done in mcp package tests.
	clearAllCommandLine()

	// Verify the mcp command exists and is hidden
	mcpCommand, _, err := rootCmd.Find([]string{"mcp"})
	assert.NoError(t, err, "mcp command should exist")
	assert.NotNil(t, mcpCommand, "mcp command should be found")
	assert.True(t, mcpCommand.Hidden, "mcp command should be hidden")
	assert.Equal(t, "mcp", mcpCommand.Use, "mcp command should have correct Use")

	clearAllCommandLine()
}

// Locate has some defaults that are inverses of what the core defaults are. It's imperative those are set correctly.
func TestLocateCmd(t *testing.T) {
	// two test cases, because slconf location and ignoring it and mutually exclusive
	testCases := []struct {
		name string
		args []string
		// the expected arguments sent to the core api's Locate command. This is tested only if the command succeed
		expected commands.Args
	}{
		{
			name: "Locate with slconf",
			args: []string{"locate", "pkgA", "pkgB", "--json", "--all", "--use-unc", "--slconf", "test/slconf.yaml"},
			expected: commands.Args{
				"ids":                          []string{"pkgA", "pkgB"},
				metadata.ArgJsonOutput:         true,
				"uncOutput":                    runtime.GOOS == "windows",
				metadata.ArgSlconfFile:         "test/slconf.yaml",
				metadata.ArgLimitLatestVersion: false,
				metadata.ArgUseSlconf:          true,
			},
		},
		{
			name: "Locate without slconf",
			args: []string{"locate", "pkgA", "pkgB", "--json", "--all", "--use-unc", "--ignore-slconf"},
			expected: commands.Args{
				"ids":                          []string{"pkgA", "pkgB"},
				metadata.ArgJsonOutput:         true,
				"uncOutput":                    runtime.GOOS == "windows",
				metadata.ArgSlconfFile:         "",
				metadata.ArgLimitLatestVersion: false,
				metadata.ArgUseSlconf:          false,
			},
		},
		{
			name: "Locate defaults",
			args: []string{"locate", "--use-unc"},
			expected: commands.Args{
				"ids":                          []string{},
				metadata.ArgJsonOutput:         false,
				"uncOutput":                    runtime.GOOS == "windows",
				metadata.ArgSlconfFile:         "",
				metadata.ArgLimitLatestVersion: true,
				metadata.ArgUseSlconf:          true,
			},
		},
		{
			name: "Locate full ref with user",
			args: []string{"locate", "boards/1.2.0@silabs"},
			expected: commands.Args{
				"ids":                          []string{"boards/1.2.0@silabs"},
				metadata.ArgJsonOutput:         false,
				"uncOutput":                    false,
				metadata.ArgSlconfFile:         "",
				metadata.ArgLimitLatestVersion: true,
				metadata.ArgUseSlconf:          true,
			},
		},
		{
			name: "Locate full ref with user and channel",
			args: []string{"locate", "boards/1.2.0@silabs/2027-06"},
			expected: commands.Args{
				"ids":                          []string{"boards/1.2.0@silabs/2027-06"},
				metadata.ArgJsonOutput:         false,
				"uncOutput":                    false,
				metadata.ArgSlconfFile:         "",
				metadata.ArgLimitLatestVersion: true,
				metadata.ArgUseSlconf:          true,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			clearAllCommandLine()
			utilAPI = util.NewUtilAPI()
			// mock expectation ensures all command arguments are translated into the args map properly
			ctrl := gomock.NewController(t)
			coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
			coreAPIMock.EXPECT().Locate(tc.expected).Times(1).Return("OK", nil)
			coreAPI = coreAPIMock

			rootCmd.SetArgs(tc.args)
			stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
				err := rootCmd.Execute()
				assert.Nil(t, err)
			})

			assert.Equal(t, "", stderr)
			assert.Equal(t, "OK\n", stdout)
		})
	}
}

// Ensures that if a path is given AND we are told to ignore slconf files, we explode. Okay, not really, but the user
// shouldn't be able to set two mutually exclusive options.
// This applies to both Locate and Where commands
func TestLocateWhereCmdExclusiveOptions(t *testing.T) {
	testCases := []struct {
		name string
		args []string
		// the arguments, space separated, that we expected to be mutually exclusive but were not
		expectedErr string
	}{
		{
			name:        "Locate with slconf and ignore-slconf",
			args:        []string{"locate", "dance_of_pales", "--slconf", "dead_gardens.slconf", "--ignore-slconf"},
			expectedErr: "[slconf ignore-slconf]",
		},
		{
			name:        "Where with slconf and ignore-slconf",
			args:        []string{"where", "dance_of_pales", "--slconf", "dead_gardens.slconf", "--ignore-slconf"},
			expectedErr: "[slconf ignore-slconf]",
		},
	}

	for _, tc := range testCases {
		clearAllCommandLine()
		rootCmd.SetArgs(tc.args)
		// steal output just to make it quiet -- we don't care about it here.
		slttestlib.StealOutErrAndReport(t, func() {
			err := rootCmd.Execute()
			if assert.NotNil(t, err) {
				assert.Contains(t, err.Error(), "[slconf ignore-slconf]")
			}
		})
	}
}

func TestLaunchCmd(t *testing.T) {
	clearAllCommandLine()
	t.Run("Standard Launch", func(t *testing.T) {
		clearAllCommandLine()
		ctrl := gomock.NewController(t)
		coreAPIMock = mockCore.NewMockCoreAPI(ctrl)

		var argsMap = commands.Args{}
		argsMap["launchId"] = "idLaunch"
		argsMap["packageId"] = "idPackage"
		argsMap[metadata.ArgJsonOutput] = true
		argsMap["args"] = []string{"arg1", "arg2"}

		coreAPIMock.EXPECT().Launch(argsMap).Times(1).Return("OK", nil)
		coreAPI = coreAPIMock

		rootCmd.SetArgs([]string{"launch", "idLaunch", "-p", "idPackage", "--json", "-a", "arg1 arg2"})
		rescueStdout := os.Stdout
		defer func() {
			os.Stdout = rescueStdout
		}()
		r, w, _ := os.Pipe()
		os.Stdout = w
		rootCmd.Execute()
		w.Close()
		out, _ := io.ReadAll(r)
		assert.Equal(t, "OK\n", string(out))
	})

	t.Run("Launch list", func(t *testing.T) {
		clearAllCommandLine()
		ctrl := gomock.NewController(t)
		coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
		coreAPIMock.EXPECT().Launch(gomock.Any()).Do(func(args commands.Args) {
			assert.True(t, args["list"].(bool))
		}).Return("[]", nil)
		coreAPI = coreAPIMock

		rootCmd.SetArgs([]string{"launch", "--list", "--json"})
		rescueStdout := os.Stdout
		defer func() {
			os.Stdout = rescueStdout
		}()
		r, w, _ := os.Pipe()
		os.Stdout = w
		rootCmd.Execute()
		w.Close()
		out, _ := io.ReadAll(r)
		assert.Equal(t, "[]\n", string(out))
	})

	t.Run("Launch list min", func(t *testing.T) {
		clearAllCommandLine()
		ctrl := gomock.NewController(t)
		coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
		coreAPIMock.EXPECT().Launch(gomock.Any()).Do(func(args commands.Args) {
			assert.True(t, args["list"].(bool))
			assert.True(t, args["listMin"].(bool))
		}).Return("a,b", nil)
		coreAPI = coreAPIMock

		rootCmd.SetArgs([]string{"launch", "--list", "--min", "--json"})
		rescueStdout := os.Stdout
		defer func() {
			os.Stdout = rescueStdout
		}()
		r, w, _ := os.Pipe()
		os.Stdout = w
		rootCmd.Execute()
		w.Close()
		out, _ := io.ReadAll(r)
		assert.Equal(t, "a,b\n", string(out))
	})

	// Ensure error reporting doesn't care about --json, but it does correctly return a non-zero status.
	t.Run("Launch with missing id", func(t *testing.T) {
		clearAllCommandLine()
		rootCmd.SetArgs([]string{"launch", "-p", "idPackage", "--json"})
		exitCalled := false
		exitFn = func(code int) {
			assert.Equal(t, 1, code)
			exitCalled = true
		}
		defer func() {
			exitFn = exitFnTest
		}()
		_, stderr := slttestlib.StealOutErrAndReport(t, func() {
			rootCmd.Execute()
		})
		assert.Contains(t, stderr, "launch-Id is not provided")
		assert.True(t, exitCalled)
	})

	// Same validation path as above, but without --json so activateOutputSafetyValveIfJson returns nil;
	// closeOutputSafetyValve on nil must run before checkErr (see launch.go missing launch-Id branch).
	t.Run("Launch with missing id without json", func(t *testing.T) {
		clearAllCommandLine()
		rootCmd.SetArgs([]string{"launch", "-p", "idPackage"})
		exitCalled := false
		exitFn = func(code int) {
			assert.Equal(t, 1, code)
			exitCalled = true
		}
		defer func() {
			exitFn = exitFnTest
		}()
		stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
			rootCmd.Execute()
		})
		assert.Contains(t, stdout+stderr, "launch-Id is not provided")
		assert.True(t, exitCalled)
	})
}

// When a simple command is run with --json, if that command was to have printed to either standard out or colour out, non of that
// actually ends up captured by the command.
func TestJsonStealsStdoutProperly(t *testing.T) {
	// To test this, we are stealing the OS output -- which itself is going to be stolen right back. We know it will have worked if
	// what we steal records nothing. Bit confusing to grok at first.

	// Each test case tests every command that accepts --json we have.
	// Normal tests ensure expected output already in non-json modes,
	// so these tests are specifically 'json mode, unexpected stdout/err output'. The general idea of each test is simple -- do we
	// print out ONLY what is returned by the core api method, and if the core api method was to have extra print statements, did we
	// ignore them? This should be true for pretty much ANY command.
	// We do NOT test here anything where the specific command might restore stdout before the CoreAPI method is called, such as
	// argument validation. That is the purview of other specific tests to ensure, not us. Once again, this is intended as a sanity
	// based very, VERY generic test.
	// This is only a subsection of commands that are relevant for --json.
	testCases := []struct {
		name string
		// input. In specialised cases, a command may have multiple forms we test.
		command []string
		// the specific core api call that is expected. The applyMock function is itself called with a function that
		// we expect to be attacked to whatever CoreApi call the command is intended to invoke. In more specific scenarios, the
		// test case may include additional mocks.
		applyMock func(*mockCore.MockCoreAPI, func(commands.Args) (string, error))
		// no expected output, as expectation is always the same -- nothing goes to stdout and stderr.
	}{
		{"No args install", []string{"install", "walters.spg"}, func(m *mockCore.MockCoreAPI, returnOutput func(commands.Args) (string, error)) {
			m.EXPECT().Install(gomock.Any()).DoAndReturn(returnOutput)
			m.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
		}},
		{"Basic launch", []string{"launch", "hatchworth"}, func(m *mockCore.MockCoreAPI, returnOutput func(commands.Args) (string, error)) {
			m.EXPECT().Launch(gomock.Any()).DoAndReturn(returnOutput)
		}},
		{"No args list", []string{"list"}, func(m *mockCore.MockCoreAPI, returnOutput func(commands.Args) (string, error)) {
			m.EXPECT().List(gomock.Any()).DoAndReturn(returnOutput)
		}},
		{"No args locate", []string{"locate"}, func(m *mockCore.MockCoreAPI, returnOutput func(commands.Args) (string, error)) {
			m.EXPECT().Locate(gomock.Any()).DoAndReturn(returnOutput)
		}},
		{"No args where", []string{"where"}, func(m *mockCore.MockCoreAPI, returnOutput func(commands.Args) (string, error)) {
			m.EXPECT().Locate(gomock.Any()).DoAndReturn(returnOutput)
		}},
		{"No args lock create", []string{"lock", "create"}, func(m *mockCore.MockCoreAPI, returnOutput func(commands.Args) (string, error)) {
			m.EXPECT().LockCreate(gomock.Any()).DoAndReturn(returnOutput)
			m.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
		}},
		{"No args lock update", []string{"lock", "update"}, func(m *mockCore.MockCoreAPI, returnOutput func(commands.Args) (string, error)) {
			m.EXPECT().LockUpdate(gomock.Any()).DoAndReturn(returnOutput)
			m.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
		}},
		{"Editable add", []string{"editable", "add", "pkg/1.0.0", "--path", "C:\\temp\\pkg"}, func(m *mockCore.MockCoreAPI, returnOutput func(commands.Args) (string, error)) {
			m.EXPECT().EditableAdd(gomock.Any()).DoAndReturn(returnOutput)
			m.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
		}},
		{"Editable remove", []string{"editable", "remove", "pkg/1.0.0"}, func(m *mockCore.MockCoreAPI, returnOutput func(commands.Args) (string, error)) {
			m.EXPECT().EditableRemove(gomock.Any()).DoAndReturn(returnOutput)
			m.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
		}},
	}

	// notes:
	// 1) update and running does things a bit differently -- what is returned is an update/running process list, and then the command itself is
	// responsible for printing and formatting. As such this generic test can't easily test it and update is complex enough on
	// its own that tests for it are relegated to their own test file.
	// 2) daemon doesn't call core api, and the json argument is simply forwarded but otherwise has no actual bearing on behaviour

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			clearAllCommandLine()
			ctrl := gomock.NewController(t)
			coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
			exitFn = func(_ int) {
				t.Fatal("Unexpected early exit from command")
			}
			// this return isn't real json, but in real application, the issue is not 'the core api doesn't return json', that part is tested
			// elsewhere. The real thing here is 'in --json form, this is the ONLY thing output', no stray fmt.Println or anything gets
			// into the output.
			mockFunc := func(_ commands.Args) (string, error) {
				color.Red("This is a Red Star")
				fmt.Print("Don't sing these lyrics")
				return "{ Steam Centurion }", nil
			}
			tc.applyMock(coreAPIMock, mockFunc)
			coreAPI = coreAPIMock
			logCap := captureValveLogs()
			stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
				localArgs := tc.command
				localArgs = append(localArgs, "--json")
				rootCmd.SetArgs(localArgs)
				rootCmd.Execute()
			})
			printValveLogs(t, logCap)
			// all commands print a newline.
			assert.Equal(t, "{ Steam Centurion }\n", stdout)
			assert.Empty(t, stderr)
		})
	}

	// restore standard valve logging
	handleValvePrintFn = logger.Log
}

// If this fails, it's because a new command was added. Make sure that command obeys the stdout restoration rules properly
// and either add it to the above test or implement a similar test for it in more dedicated
// test functions. This test is basically intended for developers to not forget to test an otherwise not immediately obvious aspect
// of new commands!
// Note: This may false-flag if a test were to add a command to 'rootCmd' directly without cleaning up and removing it.
func TestOutdatedAlertForStdoutSteal(t *testing.T) {
	availableCommands := rootCmd.Commands()
	// apack, auth, daemon, default, download, editable, install, launch, list, locate, lock, log, manifest, mcp, pkg, postinstall, preuninstall, running, settings, uninstall, update, where
	// if this is run with all tests, the default helpers 'completion' and 'help' end up added as part of main testing.
	// Make this test agnostic to whether it is run in isolation or not.
	var commandNames []string
	for _, cmd := range availableCommands {
		if cmd.Name() != "completion" && cmd.Name() != "help" {
			commandNames = append(commandNames, cmd.Name())
		}
	}

	if len(commandNames) != 22 {
		t.Errorf("Expected 22 commands, got %d: %v", len(commandNames), commandNames)
	}
}

// Sets the log function for the safety valve to add to an in-memory slice, returning a handle for that data.
func captureValveLogs() *logCapture {
	var logCap logCapture
	handleValvePrintFn = func(format string, args ...any) {
		logCap.logs = append(logCap.logs, fmt.Sprintf(format, args...))
	}
	return &logCap
}

// companion to 'captureValveLogs', print out what was captured.
func printValveLogs(t *testing.T, logCap *logCapture) {
	if t.Failed() {
		for _, log := range logCap.logs {
			t.Log(log)
		}
	}
}

type logCapture struct {
	logs []string
}

// Created by GitHub Copilot
func TestCreateCancelChannel_CallsCancelOnSignal(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)

	// Save original values
	originalCoreAPI := coreAPI
	originalShutdownSignal := shutdownSignal

	// Track cancel call
	cancelCalled := false

	// Restore after test - but wait for goroutine to complete first
	defer func() {
		// Give time for any pending goroutines to finish
		time.Sleep(150 * time.Millisecond)
		if shutdownSignal != nil {
			signal.Stop(shutdownSignal)
			shutdownSignal = nil
		}
		coreAPI = originalCoreAPI
		shutdownSignal = originalShutdownSignal
		// Reset once for next test
		once = sync.Once{}
	}()

	// Set mocks
	coreAPI = coreAPIMock
	shutdownSignal = nil // Reset so createCancelChannel creates a new one
	once = sync.Once{}   // Reset once so Cancel can be called

	// Expect Cancel to be called
	coreAPIMock.EXPECT().Cancel().DoAndReturn(func() error {
		cancelCalled = true
		return nil
	})

	// Create the cancel channel
	createCancelChannel()

	// Verify channel was created
	assert.NotNil(t, shutdownSignal)

	// Send a signal
	shutdownSignal <- syscall.SIGINT

	// Give goroutine time to process the signal
	time.Sleep(100 * time.Millisecond)

	// Verify Cancel was called - this is the key behavior we're testing
	assert.True(t, cancelCalled, "coreAPI.Cancel() should have been called when signal was received")
}
