/*******************************************************************************
 * @file
 * @brief Tests command-line control of the local SLT daemon.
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
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"testing"

	mockCore "slt/slt_libs/mocks/core"
	mockDaemon "slt/slt_libs/mocks/web_server/daemon"
	"slt/slt_web_server/daemon"
	"slt/slt_web_server/webutil"

	"github.com/golang/mock/gomock"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

// Creates a new Daemon command to be tested in isolation, and roots it in a test command that has been with relevant
// global attributes that a real Daemon command would have when rooted with the primary 'rootCmd' in real operaiton (such as
// the --json flag)
// This returns the new root test command created.
func createTestDaemonCmd() *cobra.Command {
	testCmd := NewTestCmd()
	initRootCmdFlags(testCmd)
	InitDaemonCMD(testCmd)
	return testCmd
}

func NewTestCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "test",
		Short: "slt test cmd",
		Long:  `slt test cmd`,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Fprintf(cmd.OutOrStdout(), "SLT version: %s\n", sltVersion)
			} else {
				cmd.Help()
			}
		},
	}
}

func TestStart(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)
	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": false, "open": false, "port": 52000}

	daemonAPIMock.EXPECT().Start(argsMap).Times(1).Return("Daemon started", nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()

	actual := new(bytes.Buffer)
	testCmd.SetOut(actual)
	testCmd.SetErr(actual)
	testCmd.SetArgs([]string{"daemon", "-s"})

	err := testCmd.Execute()

	assert.Nil(t, err)
	assert.Equal(t, "Daemon started", actual.String())
}

func TestStartOpen(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)

	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": false, "open": true, "port": 52000}
	daemonAPIMock.EXPECT().Start(argsMap).Times(1).Return("Daemon started", nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-s", "-o"})

	err := testCmd.Execute()
	assert.Nil(t, err)
}

func TestStartLocal(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)

	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": true, "open": false, "port": 52000}
	daemonAPIMock.EXPECT().Start(argsMap).Times(1).Return("Daemon started", nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-s", "-l"})

	err := testCmd.Execute()
	assert.Nil(t, err)
}

func TestStartPort(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)

	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": false, "open": false, "port": 3000}
	daemonAPIMock.EXPECT().Start(argsMap).Times(1).Return("Daemon started", nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-s", "-p", "3000"})

	err := testCmd.Execute()
	assert.Nil(t, err)
}

func TestStartStopDaemonError(t *testing.T) {
	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "--start", "--stop"})

	err := testCmd.Execute()
	assert.Equal(t, "if any flags in the group [start stop run] are set none of the others can be; [start stop] were all set", err.Error())
}

func TestStartRunDaemonError(t *testing.T) {
	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "--start", "--run"})

	err := testCmd.Execute()
	assert.Equal(t, "if any flags in the group [start stop run] are set none of the others can be; [run start] were all set", err.Error())
}

func TestRunStopDaemonError(t *testing.T) {
	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "--run", "--stop"})

	err := testCmd.Execute()
	assert.Equal(t, "if any flags in the group [start stop run] are set none of the others can be; [run stop] were all set", err.Error())
}

func TestRun(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)

	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": false, "open": false, "port": 52000}
	daemonAPIMock.EXPECT().Run(argsMap).Times(1).Return(nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-r"})

	err := testCmd.Execute()

	assert.Nil(t, err)
}

func TestRunOpen(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)

	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": false, "open": true, "port": 52000}
	daemonAPIMock.EXPECT().Run(argsMap).Times(1).Return(nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-r", "-o"})

	err := testCmd.Execute()
	assert.Nil(t, err)
}

func TestRunLocal(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)

	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": true, "open": false, "port": 52000}
	daemonAPIMock.EXPECT().Run(argsMap).Times(1).Return(nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-r", "-l"})

	err := testCmd.Execute()
	assert.Nil(t, err)
}

func TestRunPort(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)

	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": false, "open": false, "port": 3000}
	daemonAPIMock.EXPECT().Run(argsMap).Times(1).Return(nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-r", "-p", "3000"})

	err := testCmd.Execute()
	assert.Nil(t, err)
}

func TestStop(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)

	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": false, "open": false, "port": 52000}
	daemonAPIMock.EXPECT().Stop(argsMap).Times(1).Return("daemon stopped", nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()
	actual := new(bytes.Buffer)
	testCmd.SetOut(actual)
	testCmd.SetErr(actual)
	testCmd.SetArgs([]string{"daemon", "-t"})

	err := testCmd.Execute()

	assert.Nil(t, err)
	assert.Equal(t, "daemon stopped", actual.String())
}

func TestStopLocal(t *testing.T) {
	ctrl := gomock.NewController(t)
	daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)

	argJsonOutput = false
	var argsMap = daemon.Args{"json": false, "local": true, "open": false, "port": 52000}
	daemonAPIMock.EXPECT().Stop(argsMap).Times(1).Return("daemon stopped", nil)
	daemonAPI = daemonAPIMock

	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-t", "-l"})

	err := testCmd.Execute()

	assert.Nil(t, err)
}

func TestStopOpenError(t *testing.T) {
	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-t", "-o"})

	err := testCmd.Execute()
	assert.Equal(t, "if any flags in the group [stop open] are set none of the others can be; [open stop] were all set", err.Error())
}

func TestStopPortError(t *testing.T) {
	testCmd := createTestDaemonCmd()

	testCmd.SetArgs([]string{"daemon", "-t", "-p=3000"})

	err := testCmd.Execute()
	assert.Equal(t, "if any flags in the group [stop port] are set none of the others can be; [port stop] were all set", err.Error())
}

func TestDaemonPropagatesSltVersionToWebutil(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		sltVersion     string
		initialWebutil string
		wantWebutil    string
		setupMock      func(*mockDaemon.MockDaemonAPI)
	}{
		{
			name:           "run sets webutil version",
			args:           []string{"daemon", "-r"},
			sltVersion:     "1.2.1-101",
			initialWebutil: "stale",
			wantWebutil:    "1.2.1-101",
			setupMock: func(m *mockDaemon.MockDaemonAPI) {
				m.EXPECT().Run(gomock.Any()).Times(1).Return(nil)
			},
		},
		{
			name:           "run sets local build version",
			args:           []string{"daemon", "-r"},
			sltVersion:     "0.0.1",
			initialWebutil: "",
			wantWebutil:    "0.0.1",
			setupMock: func(m *mockDaemon.MockDaemonAPI) {
				m.EXPECT().Run(gomock.Any()).Times(1).Return(nil)
			},
		},
		{
			name:           "start does not set webutil version",
			args:           []string{"daemon", "-s"},
			sltVersion:     "1.2.1-101",
			initialWebutil: "unchanged",
			wantWebutil:    "unchanged",
			setupMock: func(m *mockDaemon.MockDaemonAPI) {
				m.EXPECT().Start(gomock.Any()).Times(1).Return("Daemon started", nil)
			},
		},
		{
			name:           "stop does not set webutil version",
			args:           []string{"daemon", "-t"},
			sltVersion:     "1.2.1-101",
			initialWebutil: "unchanged",
			wantWebutil:    "unchanged",
			setupMock: func(m *mockDaemon.MockDaemonAPI) {
				m.EXPECT().Stop(gomock.Any()).Times(1).Return("daemon stopped", nil)
			},
		},
	}

	origSltVersion := sltVersion
	defer func() {
		sltVersion = origSltVersion
		webutil.SetSltVersion("")
	}()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			daemonAPIMock := mockDaemon.NewMockDaemonAPI(ctrl)
			tt.setupMock(daemonAPIMock)
			daemonAPI = daemonAPIMock

			sltVersion = tt.sltVersion
			webutil.SetSltVersion(tt.initialWebutil)
			argJsonOutput = false

			testCmd := createTestDaemonCmd()
			testCmd.SetArgs(tt.args)
			err := testCmd.Execute()
			assert.NoError(t, err)
			assert.Equal(t, tt.wantWebutil, webutil.GetSltVersion())
		})
	}
}

func TestDaemonInitializeInstallationLocationFlag(t *testing.T) {
	tests := []struct {
		name             string
		args             []string
		expectInitialize bool
	}{
		{
			name:             "start with initialization",
			args:             []string{"daemon", "--start", "--initialize-installation-location"},
			expectInitialize: true,
		},
		{
			name:             "normal start does not initialize",
			args:             []string{"daemon", "--start"},
			expectInitialize: false,
		},
	}

	originalCoreAPI := coreAPI
	originalDaemonAPI := daemonAPI
	originalJSON := argJsonOutput
	t.Cleanup(func() {
		coreAPI = originalCoreAPI
		daemonAPI = originalDaemonAPI
		argJsonOutput = originalJSON
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			coreMock := mockCore.NewMockCoreAPI(ctrl)
			daemonMock := mockDaemon.NewMockDaemonAPI(ctrl)
			coreAPI = coreMock
			daemonAPI = daemonMock
			argJsonOutput = false

			startCall := daemonMock.EXPECT().
				Start(daemon.Args{"json": false, "local": false, "open": false, "port": 52000}).
				Return("Daemon started", nil)
			if tt.expectInitialize {
				initializeCall := coreMock.EXPECT().
					InstallationInitializeLocationConfirmation().
					Return(nil)
				gomock.InOrder(initializeCall, startCall)
			}

			testCmd := createTestDaemonCmd()
			flag := daemonCmd.Flags().Lookup("initialize-installation-location")
			assert.NotNil(t, flag)
			assert.True(t, flag.Hidden)

			actual := new(bytes.Buffer)
			testCmd.SetOut(actual)
			testCmd.SetErr(actual)
			testCmd.SetArgs(tt.args)

			err := testCmd.Execute()

			assert.NoError(t, err)
			assert.Equal(t, "Daemon started", actual.String())
		})
	}
}

func TestDaemonInitializeInstallationLocationFlagErrors(t *testing.T) {
	const childModeEnv = "TEST_DAEMON_INITIALIZE_LOCATION_ERROR"
	if mode := os.Getenv(childModeEnv); mode != "" {
		ctrl := gomock.NewController(t)
		daemonAPI = mockDaemon.NewMockDaemonAPI(ctrl)
		coreAPI = mockCore.NewMockCoreAPI(ctrl)

		args := []string{"daemon", "--stop", "--initialize-installation-location"}
		if mode == "initialization-fails" {
			coreAPIMock := coreAPI.(*mockCore.MockCoreAPI)
			coreAPIMock.EXPECT().
				InstallationInitializeLocationConfirmation().
				Return(fmt.Errorf("initialization failed"))
			args = []string{"daemon", "--start", "--initialize-installation-location"}
		}

		testCmd := createTestDaemonCmd()
		testCmd.SetArgs(args)
		_ = testCmd.Execute()
		t.Fatalf("daemon command unexpectedly returned for mode %q", mode)
	}

	tests := []struct {
		name       string
		mode       string
		wantOutput string
	}{
		{
			name:       "flag requires start",
			mode:       "requires-start",
			wantOutput: "--initialize-installation-location requires --start",
		},
		{
			name:       "initialization failure prevents daemon start",
			mode:       "initialization-fails",
			wantOutput: "initialization failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestDaemonInitializeInstallationLocationFlagErrors$")
			cmd.Env = append(os.Environ(), childModeEnv+"="+tt.mode)
			output, err := cmd.CombinedOutput()

			assert.Error(t, err)
			assert.Contains(t, string(output), tt.wantOutput)
			assert.NotContains(t, string(output), "daemon command unexpectedly returned")
		})
	}
}
