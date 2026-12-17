/*******************************************************************************
 * @file
 * @brief Tests Git engine installation arguments and root command errors.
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
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	mockApack "slt/slt_libs/mocks/apack"
	mockUtil "slt/slt_libs/mocks/util"
)

var apackApiMock *mockApack.MockApackAPI
var utilApiMock *mockUtil.MockUtilAPI

func initMocks(t *testing.T) {
	mockController := gomock.NewController(t)

	utilApiMock = mockUtil.NewMockUtilAPI(mockController)
	utilAPI = utilApiMock

	apackApiMock = mockApack.NewMockApackAPI(mockController)
	apackAPI = apackApiMock
}

func TestInstall(t *testing.T) {
	initMocks(t)
	utilApiMock.EXPECT().SltDir().AnyTimes().Return("dir")
	path := filepath.Join(utilAPI.SltDir(), "engines", "gitengine", "git", "git.json")
	apackApiMock.EXPECT().RunApack(path, "clone", gomock.Any()).Do(func(string, string, *metadata.ApackParams) {
		printApack("{cloned to path}")
	}).Times(1).Return(nil, nil)

	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"install", "--path", "install-path", "--url", "install-url"})
	err := rootCmd.Execute()

	assert.Nil(t, err)
	assert.Equal(t, "{cloned to path}", strings.TrimSuffix(actual.String(), "\n"))
}

func verifyError(t *testing.T, env string, testName string, expected string, checkPrefix bool, checkArgs bool) {
	cmd := exec.Command(os.Args[0], testName)
	cmd.Env = append(os.Environ(), env)
	stdout, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	gotBytes, _ := io.ReadAll(stdout)
	actual := string(gotBytes)
	err := cmd.Wait()
	if e, ok := err.(*exec.ExitError); !checkArgs && (!ok || e.Success()) {
		t.Fatalf("Process ran with err %v, want exit status 1", err)
	}
	if checkPrefix {
		assert.True(t, strings.HasPrefix(actual, expected))
	} else {
		assert.Equal(t, expected, strings.TrimSuffix(actual, "\n"))
	}
}

func TestInstallWrongArgsError(t *testing.T) {
	if os.Getenv("TEST_WRONG_ARGS_ERROR") == "1" {
		rootCmd.SetArgs([]string{"install"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t, "TEST_WRONG_ARGS_ERROR=1", "-test.run=TestInstallWrongArgsError", "Error: required flag(s)", true, true)
}

func TestInstallApackError(t *testing.T) {
	if os.Getenv("TEST_APACK_ERROR") == "1" {
		initMocks(t)
		utilApiMock.EXPECT().SltDir().AnyTimes().Return("dir")
		apackApiMock.EXPECT().RunApack(
			gomock.Any(), "clone", gomock.Any()).Times(1).Return(nil, errors.New("apack error"))

		rootCmd.SetArgs([]string{"install", "--path", "install-path", "--url", "install-url"})
		rootCmd.Execute()
		return
	}

	verifyError(t, "TEST_APACK_ERROR=1", "-test.run=TestInstallApackError", "Error: apack error", false, false)
}

func TestRootCmdError(t *testing.T) {
	if os.Getenv("TEST_ROOT_CMD_ERROR") == "1" {
		testCmd := &cobra.Command{
			Use:   "slt",
			Short: "Test cmd",
			Long:  `Test cmd.`,
			RunE: func(cmd *cobra.Command, args []string) error {
				return errors.New("Root cmd error")
			},
		}
		rootCmd = testCmd
		Execute()
		return
	}
	verifyError(t, "TEST_ROOT_CMD_ERROR=1", "-test.run=TestRootCmd", "Error: Root cmd error", true, false)
}

func TestMain(m *testing.M) {
	os.Setenv("UNIT_TESTING_ACTIVE", "1")

	m.Run()

	os.Unsetenv("UNIT_TESTING_ACTIVE")
}
