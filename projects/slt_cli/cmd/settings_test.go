/*******************************************************************************
 * @file
 * @brief Tests SLT settings commands and installation selection prompts.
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
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
)

func TestSettingsReset(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilAPIMock = mockUtil.NewMockUtilAPI(ctrl)
	utilAPI = utilAPIMock
	utilAPIMock.EXPECT().DeleteConfig().Times(1).Return(nil)
	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"settings", "reset"})

	err := rootCmd.Execute()

	assert.Nil(t, err)
	assert.Equal(t, "SLT settings have been reset", actual.String())
}

func sampleInstallationList() metadata.InstallationList {
	return metadata.InstallationList{
		Active: `/home/user/.silabs/slt`,
		Installations: []metadata.InstallationInfo{
			{Path: `/home/user/.silabs/slt`},
			{Path: `/work/other/slt`, Missing: true},
		},
	}
}

func TestPrintInstallationList(t *testing.T) {
	tests := []struct {
		name     string
		json     bool
		result   metadata.InstallationList
		contains []string
	}{
		{
			name:   "text marks active and missing",
			json:   false,
			result: sampleInstallationList(),
			contains: []string{
				`/home/user/.silabs/slt (active)`,
				`/work/other/slt (missing)`,
			},
		},
		{
			name:   "json emits catalog shape",
			json:   true,
			result: sampleInstallationList(),
			contains: []string{
				`"active":"/home/user/.silabs/slt"`,
				`"path":"/work/other/slt"`,
				`"missing":true`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origJSON := argJsonOutput
			argJsonOutput = tt.json
			defer func() { argJsonOutput = origJSON }()

			var buf bytes.Buffer
			err := printInstallationList(&buf, tt.result)
			assert.NoError(t, err)
			out := buf.String()
			for _, want := range tt.contains {
				assert.Contains(t, out, want)
			}
		})
	}
}

func TestAuthorizeInstallationStopRunning(t *testing.T) {
	origNI := nonInteractive
	origJSON := argJsonOutput
	origCI := os.Getenv("SLT_CI")
	defer func() {
		nonInteractive = origNI
		argJsonOutput = origJSON
		_ = os.Setenv("SLT_CI", origCI)
	}()

	tests := []struct {
		name  string
		force bool
		ni    bool
		json  bool
		ci    string
		want  bool
	}{
		{name: "interactive default", force: false, ni: false, json: false, ci: "false", want: false},
		{name: "force", force: true, ni: false, json: false, ci: "false", want: true},
		{name: "non-interactive", force: false, ni: true, json: false, ci: "false", want: true},
		{name: "json", force: false, ni: false, json: true, ci: "false", want: true},
		{name: "SLT_CI", force: false, ni: false, json: false, ci: "true", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nonInteractive = tt.ni
			argJsonOutput = tt.json
			assert.NoError(t, os.Setenv("SLT_CI", tt.ci))
			assert.Equal(t, tt.want, authorizeInstallationStopRunning(tt.force))
		})
	}
}

func TestRunInstallationMutation(t *testing.T) {
	origNI := nonInteractive
	origJSON := argJsonOutput
	origCI := os.Getenv("SLT_CI")
	origPrompt := promptStopRunningFn
	defer func() {
		nonInteractive = origNI
		argJsonOutput = origJSON
		_ = os.Setenv("SLT_CI", origCI)
		promptStopRunningFn = origPrompt
	}()

	list := sampleInstallationList()
	conflict := &commands.InstallationProcessesRunningError{
		TargetSltDir: `/home/user/.silabs/slt`,
		Running: []metadata.RunningPackage{
			{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "app", Version: "1.0.0"}, Path: "/app"}},
		},
	}

	tests := []struct {
		name          string
		force         bool
		ci            string
		promptYes     bool
		mutate        func(calls *int) func(bool) (metadata.InstallationList, error)
		wantCalls     int
		wantErrSubstr string
		wantActive    string
	}{
		{
			name:  "authorized first call succeeds",
			force: true,
			ci:    "false",
			mutate: func(calls *int) func(bool) (metadata.InstallationList, error) {
				return func(stopRunning bool) (metadata.InstallationList, error) {
					*calls++
					assert.True(t, stopRunning)
					return list, nil
				}
			},
			wantCalls:  1,
			wantActive: list.Active,
		},
		{
			name:      "conflict declined",
			force:     false,
			ci:        "false",
			promptYes: false,
			mutate: func(calls *int) func(bool) (metadata.InstallationList, error) {
				return func(stopRunning bool) (metadata.InstallationList, error) {
					*calls++
					assert.False(t, stopRunning)
					return metadata.InstallationList{}, conflict
				}
			},
			wantCalls:     1,
			wantErrSubstr: "must be stopped first",
		},
		{
			name:      "conflict approved retries with stop",
			force:     false,
			ci:        "false",
			promptYes: true,
			mutate: func(calls *int) func(bool) (metadata.InstallationList, error) {
				return func(stopRunning bool) (metadata.InstallationList, error) {
					*calls++
					if *calls == 1 {
						assert.False(t, stopRunning)
						return metadata.InstallationList{}, conflict
					}
					assert.True(t, stopRunning)
					return list, nil
				}
			},
			wantCalls:  2,
			wantActive: list.Active,
		},
		{
			name:  "non-conflict error not retried",
			force: false,
			ci:    "false",
			mutate: func(calls *int) func(bool) (metadata.InstallationList, error) {
				return func(stopRunning bool) (metadata.InstallationList, error) {
					*calls++
					return metadata.InstallationList{}, errors.New("catalog boom")
				}
			},
			wantCalls:     1,
			wantErrSubstr: "catalog boom",
		},
		{
			name:  "partial failure returns catalog and error",
			force: true,
			ci:    "false",
			mutate: func(calls *int) func(bool) (metadata.InstallationList, error) {
				return func(stopRunning bool) (metadata.InstallationList, error) {
					*calls++
					return list, errors.New("incomplete discovery projection")
				}
			},
			wantCalls:     1,
			wantActive:    list.Active,
			wantErrSubstr: "incomplete discovery projection",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nonInteractive = false
			argJsonOutput = false
			assert.NoError(t, os.Setenv("SLT_CI", tt.ci))
			promptStopRunningFn = func([]metadata.RunningPackage, string) bool { return tt.promptYes }

			calls := 0
			result, err := runInstallationMutation("installation set", tt.force, tt.mutate(&calls))
			assert.Equal(t, tt.wantCalls, calls)
			assert.Equal(t, tt.wantActive, result.Active)
			if tt.wantErrSubstr == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.wantErrSubstr)
			}
		})
	}
}

func TestConfirmInstallationDelete(t *testing.T) {
	origNI := nonInteractive
	origJSON := argJsonOutput
	origCI := os.Getenv("SLT_CI")
	origReader := confirmReader
	defer func() {
		nonInteractive = origNI
		argJsonOutput = origJSON
		_ = os.Setenv("SLT_CI", origCI)
		confirmReader = origReader
	}()

	tests := []struct {
		name    string
		force   bool
		ci      string
		input   string
		wantErr string
	}{
		{name: "force skips prompt", force: true, ci: "false", input: "", wantErr: ""},
		{name: "yes confirms", force: false, ci: "false", input: "yes\n", wantErr: ""},
		{name: "no cancels", force: false, ci: "false", input: "n\n", wantErr: "installation delete cancelled"},
		{name: "SLT_CI skips prompt", force: false, ci: "true", input: "", wantErr: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nonInteractive = false
			argJsonOutput = false
			assert.NoError(t, os.Setenv("SLT_CI", tt.ci))
			confirmReader = strings.NewReader(tt.input)

			err := confirmInstallationDelete(`/work/slt`, tt.force)
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.wantErr)
			}
		})
	}
}

func TestSettingsInstallationCommands(t *testing.T) {
	list := sampleInstallationList()

	tests := []struct {
		name          string
		args          []string
		setup         func(*mockCore.MockCoreAPI)
		ci            string
		confirmInput  string
		promptYes     bool
		wantExit      bool
		wantOutSubstr []string
		wantErrSubstr string
	}{
		{
			name: "list text",
			args: []string{"settings", "installation", "list"},
			setup: func(m *mockCore.MockCoreAPI) {
				m.EXPECT().InstallationList().Return(list, nil)
			},
			ci: "true",
			wantOutSubstr: []string{
				`/home/user/.silabs/slt (active)`,
				`/work/other/slt (missing)`,
			},
		},
		{
			name: "list json",
			args: []string{"settings", "installation", "list", "--json"},
			setup: func(m *mockCore.MockCoreAPI) {
				m.EXPECT().InstallationList().Return(list, nil)
			},
			ci: "true",
			wantOutSubstr: []string{
				`"active":"/home/user/.silabs/slt"`,
				`"missing":true`,
			},
		},
		{
			name: "list error",
			args: []string{"settings", "installation", "list"},
			setup: func(m *mockCore.MockCoreAPI) {
				m.EXPECT().InstallationList().Return(metadata.InstallationList{}, errors.New("list failed"))
			},
			ci:            "true",
			wantExit:      true,
			wantErrSubstr: "list failed",
		},
		{
			name:          "set missing path",
			args:          []string{"settings", "installation", "set"},
			setup:         func(m *mockCore.MockCoreAPI) {},
			ci:            "true",
			wantExit:      true,
			wantErrSubstr: "installation path is not provided",
		},
		{
			name: "set success authorizes stop under SLT_CI",
			args: []string{"settings", "installation", "set", `/work/new`},
			setup: func(m *mockCore.MockCoreAPI) {
				m.EXPECT().InstallationSet(`/work/new`, true).Return(list, nil)
			},
			ci:            "true",
			wantOutSubstr: []string{`/home/user/.silabs/slt (active)`},
		},
		{
			name: "set complete destination is passed to Core unchanged",
			args: []string{"settings", "installation", "set", `/work/new/slt`},
			setup: func(m *mockCore.MockCoreAPI) {
				m.EXPECT().InstallationSet(`/work/new/slt`, true).Return(list, nil)
			},
			ci:            "true",
			wantOutSubstr: []string{`/home/user/.silabs/slt (active)`},
		},
		{
			name: "set surfaces destination validation from Core",
			args: []string{"settings", "installation", "set", `/work/slt/slt`},
			setup: func(m *mockCore.MockCoreAPI) {
				m.EXPECT().InstallationSet(`/work/slt/slt`, true).Return(metadata.InstallationList{},
					&commands.InstallationValidationError{Err: errors.New("nested slt/slt installation paths are not allowed")})
			},
			ci:            "true",
			wantExit:      true,
			wantErrSubstr: "nested slt/slt",
		},
		{
			name: "set process conflict then retry",
			args: []string{"settings", "installation", "set", `/work/new`},
			setup: func(m *mockCore.MockCoreAPI) {
				conflict := &commands.InstallationProcessesRunningError{
					TargetSltDir: `/home/user/.silabs/slt`,
					Running: []metadata.RunningPackage{
						{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "app", Version: "1.0"}, Path: "/app"}},
					},
				}
				m.EXPECT().InstallationSet(`/work/new`, false).Return(metadata.InstallationList{}, conflict)
				m.EXPECT().InstallationSet(`/work/new`, true).Return(list, nil)
			},
			ci:            "false",
			promptYes:     true,
			wantOutSubstr: []string{`/home/user/.silabs/slt (active)`},
		},
		{
			name: "delete force success",
			args: []string{"settings", "installation", "delete", `/work/other/slt`, "--force"},
			setup: func(m *mockCore.MockCoreAPI) {
				m.EXPECT().InstallationDelete(`/work/other/slt`, true).Return(list, nil)
			},
			ci:            "false",
			wantOutSubstr: []string{`/home/user/.silabs/slt (active)`},
		},
		{
			name:          "delete cancelled",
			args:          []string{"settings", "installation", "delete", `/work/other/slt`},
			setup:         func(m *mockCore.MockCoreAPI) {},
			ci:            "false",
			confirmInput:  "no\n",
			wantExit:      true,
			wantErrSubstr: "installation delete cancelled",
		},
		{
			name: "delete confirmed then succeeds",
			args: []string{"settings", "installation", "delete", `/work/other/slt`},
			setup: func(m *mockCore.MockCoreAPI) {
				m.EXPECT().InstallationDelete(`/work/other/slt`, false).Return(list, nil)
			},
			ci:            "false",
			confirmInput:  "yes\n",
			wantOutSubstr: []string{`/home/user/.silabs/slt (active)`},
		},
		{
			name: "delete partial failure prints catalog and error",
			args: []string{"settings", "installation", "delete", `/work/other/slt`, "--force"},
			setup: func(m *mockCore.MockCoreAPI) {
				m.EXPECT().InstallationDelete(`/work/other/slt`, true).Return(list, errors.New("incomplete shortcut reconciliation"))
			},
			ci:            "false",
			wantExit:      true,
			wantOutSubstr: []string{`/home/user/.silabs/slt (active)`},
			wantErrSubstr: "incomplete shortcut reconciliation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearAllCommandLine()
			settingsInstallationDeleteForce = false
			nonInteractive = false
			argJsonOutput = false
			assert.NoError(t, os.Setenv("SLT_CI", tt.ci))
			t.Cleanup(func() {
				_ = os.Setenv("SLT_CI", "true")
				settingsInstallationDeleteForce = false
			})

			ctrl := gomock.NewController(t)
			coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
			coreAPI = coreAPIMock
			tt.setup(coreAPIMock)

			origPrompt := promptStopRunningFn
			origReader := confirmReader
			promptStopRunningFn = func([]metadata.RunningPackage, string) bool { return tt.promptYes }
			confirmReader = strings.NewReader(tt.confirmInput)
			defer func() {
				promptStopRunningFn = origPrompt
				confirmReader = origReader
			}()

			exitCalled := false
			origExit := exitFn
			exitFn = func(code int) {
				assert.Equal(t, 1, code)
				exitCalled = true
			}
			defer func() { exitFn = origExit }()

			rootCmd.SetArgs(tt.args)
			stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
				_ = rootCmd.Execute()
			})

			assert.Equal(t, tt.wantExit, exitCalled)
			for _, want := range tt.wantOutSubstr {
				assert.Contains(t, stdout, want)
			}
			if tt.wantErrSubstr != "" {
				assert.Contains(t, stderr, tt.wantErrSubstr)
			}
		})
	}
}

func TestSettingsInstallationListPrintError(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	coreAPIMock.EXPECT().InstallationList().Return(sampleInstallationList(), nil)

	origPrint := printInstallationListFunc
	t.Cleanup(func() {
		printInstallationListFunc = origPrint
		clearAllCommandLine()
	})
	printInstallationListFunc = func(io.Writer, metadata.InstallationList) error {
		return errors.New("print failed")
	}

	exitCalled := false
	origExit := exitFn
	exitFn = func(code int) {
		assert.Equal(t, 1, code)
		exitCalled = true
	}
	t.Cleanup(func() { exitFn = origExit })

	rootCmd.SetArgs([]string{"settings", "installation", "list"})
	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		_ = rootCmd.Execute()
	})
	assert.True(t, exitCalled)
	assert.Contains(t, stderr, "print failed")
}
