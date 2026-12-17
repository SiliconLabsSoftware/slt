/*******************************************************************************
 * @file
 * @brief Tests resolution and launch of installed apack UI functions.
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
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	mock_apack "slt/slt_libs/mocks/apack"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
)

func TestLaunchUI(t *testing.T) {
	ctrl = gomock.NewController(t)
	apackFolder = filepath.Dir(filepath.Dir(apackFilename))
	stdOut := io.NopCloser(strings.NewReader("Stdout\n\n\n\n"))
	stdErr := io.NopCloser(strings.NewReader("Stderr\n\n\n\n"))

	cmdUtilMock = mock_apack.NewMockCmdUtilAPI(ctrl)
	cmdMock = mock_apack.NewMockCmdAPI(ctrl)
	cmdUtilMock = mock_apack.NewMockCmdUtilAPI(ctrl)
	cmdUtilMock.EXPECT().PrepareCmd(gomock.Any(), gomock.Any()).AnyTimes().Return(cmdMock)
	cmdMock.EXPECT().SetDir(gomock.Any()).AnyTimes()
	cmdMock.EXPECT().SetEnv(gomock.Any()).AnyTimes()
	cmdMock.EXPECT().StdoutPipe().AnyTimes().Return(stdOut, nil)
	cmdMock.EXPECT().StderrPipe().AnyTimes().Return(stdErr, nil)
	cmdMock.EXPECT().Start().AnyTimes().Return(nil)
	cmdMock.EXPECT().Wait().AnyTimes().Return(nil)
	cmdMock.EXPECT().GetPID().AnyTimes().Return(1234)
	cmdMock.EXPECT().GetPath().AnyTimes().Return("test path")
	cmdMock.EXPECT().GetArgs().AnyTimes().Return("test args")

	utilMock = mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GetConfigVal("archiveCacheFolder").AnyTimes().Return("engines", nil)
	utilMock.EXPECT().SltDir().AnyTimes().Return(apackFolder)
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)

	api := NewApackAPIExt(cmdUtilMock, utilMock, util.NewWingGoAPI(), util.NewSystemAPI())

	res, err := api.LaunchUI(apackFolder, "test_apack", &metadata.ApackParams{ArgsString: []string{"arg1", "arg2"}})
	assert.Nil(t, err)
	assert.Equal(t, res, "1234")

	_, err = api.LaunchUI(apackFolder, "wrong", nil)
	assert.True(t, strings.HasPrefix(err.Error(), "launchUiFunction function was not found in folder"))

	res, err = api.LaunchUI("", "test_apack", nil)
	assert.Nil(t, err)
	assert.Equal(t, res, "1234")

	_, err = api.LaunchUI("", "wrong", nil)
	assert.EqualError(t, err, "launchId wrong not found")
}

func TestSearchApacksForUifunctionError(t *testing.T) {
	ctrl = gomock.NewController(t)
	utilMock = mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GetConfigVal("archiveCacheFolder").Times(1).Return("", errors.New("GetConfigVal"))
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	apack := Apack{
		cmdUtil: NewCmdUtilAPI(),
		util:    utilMock,
		wing:    util.NewWingGoAPI(),
		system:  util.NewSystemAPI(),
	}

	data, str := apack.searchApacksForUifunction("none")

	assert.Nil(t, data)
	assert.Equal(t, "", str)
}

func TestScanApackLinkError(t *testing.T) {
	ctrl = gomock.NewController(t)
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist("test").Times(1).Return(false)
	systemMock.EXPECT().OSReadFile("test").Times(1).Return(nil, errors.New("OSReadFile error"))
	apack := Apack{
		cmdUtil: NewCmdUtilAPI(),
		util:    util.NewUtilAPI(),
		wing:    util.NewWingGoAPI(),
		system:  systemMock,
	}

	res := apack.scanApackLink("test")

	assert.Nil(t, res)
}

// Created by GitHub Copilot
func TestFindTheLatestApack(t *testing.T) {
	tests := []struct {
		name             string
		apackSearchMap   mapSearchApack
		localPkgs        []metadata.LocalPackage
		expectedApack    *metadata.ApackStruct
		expectedFunction string
		description      string
	}{
		{
			name:             "Empty apackSearchMap",
			apackSearchMap:   mapSearchApack{},
			localPkgs:        []metadata.LocalPackage{},
			expectedApack:    nil,
			expectedFunction: "",
			description:      "Should return nil when apackSearchMap is empty",
		},
		{
			name: "Single function with single apack",
			apackSearchMap: mapSearchApack{
				"testFunction": []metadata.ApackStruct{
					{ApackDirectory: "/path/to/apack1"},
				},
			},
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Version: "1.0.0"}, Path: "/path/to/apack1"},
			},
			expectedApack:    &metadata.ApackStruct{ApackDirectory: "/path/to/apack1"},
			expectedFunction: "testFunction",
			description:      "Should return the single apack when only one exists",
		},
		{
			name: "Multiple apacks with different versions",
			apackSearchMap: mapSearchApack{
				"testFunction": []metadata.ApackStruct{
					{ApackDirectory: "/path/to/apack1"},
					{ApackDirectory: "/path/to/apack2"},
					{ApackDirectory: "/path/to/apack3"},
				},
			},
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Version: "1.0.0"}, Path: "/path/to/apack1"},
				{Package: metadata.Package{Version: "2.1.0"}, Path: "/path/to/apack2"},
				{Package: metadata.Package{Version: "1.5.0"}, Path: "/path/to/apack3"},
			},
			expectedApack:    &metadata.ApackStruct{ApackDirectory: "/path/to/apack2"},
			expectedFunction: "testFunction",
			description:      "Should return the apack with the highest semantic version",
		},
		{
			name: "Multiple functions with different versions",
			apackSearchMap: mapSearchApack{
				"functionA": []metadata.ApackStruct{
					{ApackDirectory: "/path/to/apack1"},
				},
				"functionB": []metadata.ApackStruct{
					{ApackDirectory: "/path/to/apack2"},
				},
			},
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Version: "1.0.0"}, Path: "/path/to/apack1"},
				{Package: metadata.Package{Version: "2.0.0"}, Path: "/path/to/apack2"},
			},
			expectedApack:    &metadata.ApackStruct{ApackDirectory: "/path/to/apack2"},
			expectedFunction: "functionB",
			description:      "Should return the function with the highest version across all functions",
		},
		{
			name: "Apack not found in localPkgs",
			apackSearchMap: mapSearchApack{
				"testFunction": []metadata.ApackStruct{
					{ApackDirectory: "/path/to/missing"},
					{ApackDirectory: "/path/to/missing-2"},
				},
			},
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Version: "1.0.0"}, Path: "/path/to/different"},
			},
			expectedApack:    nil,
			expectedFunction: "",
			description:      "Should return nil when apack is not found in localPkgs",
		},
		{
			name: "Invalid semantic version",
			apackSearchMap: mapSearchApack{
				"testFunction": []metadata.ApackStruct{
					{ApackDirectory: "/path/to/apack1"},
					{ApackDirectory: "/path/to/apack2"},
				},
			},
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Version: "invalid-version"}, Path: "/path/to/apack1"},
				{Package: metadata.Package{Version: "1.0.0"}, Path: "/path/to/apack2"},
			},
			expectedApack:    &metadata.ApackStruct{ApackDirectory: "/path/to/apack2"},
			expectedFunction: "testFunction",
			description:      "Should handle invalid semantic versions and continue with valid ones",
		},
		{
			name: "Empty apacks array",
			apackSearchMap: mapSearchApack{
				"testFunction": []metadata.ApackStruct{},
			},
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Version: "1.0.0"}, Path: "/path/to/apack1"},
			},
			expectedApack:    nil,
			expectedFunction: "",
			description:      "Should return nil when apacks array is empty",
		},
		{
			name: "Pre-release versions",
			apackSearchMap: mapSearchApack{
				"testFunction": []metadata.ApackStruct{
					{ApackDirectory: "/path/to/apack1"},
					{ApackDirectory: "/path/to/apack2"},
				},
			},
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Version: "1.0.0-alpha"}, Path: "/path/to/apack1"},
				{Package: metadata.Package{Version: "1.0.0-beta"}, Path: "/path/to/apack2"},
			},
			expectedApack:    &metadata.ApackStruct{ApackDirectory: "/path/to/apack2"},
			expectedFunction: "testFunction",
			description:      "Should handle pre-release versions correctly",
		},
		{
			name: "Mixed valid and invalid versions",
			apackSearchMap: mapSearchApack{
				"testFunction": []metadata.ApackStruct{
					{ApackDirectory: "/path/to/apack1"},
					{ApackDirectory: "/path/to/apack2"},
					{ApackDirectory: "/path/to/apack3"},
				},
			},
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{Version: "not-a-version"}, Path: "/path/to/apack1"},
				{Package: metadata.Package{Version: "1.5.0"}, Path: "/path/to/apack2"},
				{Package: metadata.Package{Version: "1.1.0"}, Path: "/path/to/apack3"},
			},
			expectedApack:    &metadata.ApackStruct{ApackDirectory: "/path/to/apack2"},
			expectedFunction: "testFunction",
			description:      "Should find the highest valid version when mixed with invalid versions",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apack := &Apack{}
			resultApack, resultFunction := apack.findTheLatestApack(tt.apackSearchMap, tt.localPkgs)

			if tt.expectedApack == nil {
				assert.Nil(t, resultApack, tt.description)
			} else {
				assert.NotNil(t, resultApack, tt.description)
				assert.Equal(t, tt.expectedApack.ApackDirectory, resultApack.ApackDirectory, tt.description)
			}
			assert.Equal(t, tt.expectedFunction, resultFunction, tt.description)
		})
	}
}

// Created by GitHub Copilot
func TestReadLocalsAsync(t *testing.T) {
	tests := []struct {
		name             string
		mockReturn       []metadata.LocalPackage
		mockError        error
		expectedPackages []metadata.LocalPackage
		description      string
	}{
		{
			name: "Successful ReadLocals",
			mockReturn: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "test1", Version: "1.0.0"}, Path: "/path/to/test1"},
				{Package: metadata.Package{Id: "test2", Version: "2.0.0"}, Path: "/path/to/test2"},
			},
			mockError: nil,
			expectedPackages: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "test1", Version: "1.0.0"}, Path: "/path/to/test1"},
				{Package: metadata.Package{Id: "test2", Version: "2.0.0"}, Path: "/path/to/test2"},
			},
			description: "Should return local packages when ReadLocals succeeds",
		},
		{
			name:             "ReadLocals returns empty slice",
			mockReturn:       []metadata.LocalPackage{},
			mockError:        nil,
			expectedPackages: []metadata.LocalPackage{},
			description:      "Should return empty slice when no local packages are found",
		},
		{
			name:             "ReadLocals returns nil",
			mockReturn:       nil,
			mockError:        nil,
			expectedPackages: nil,
			description:      "Should return nil when ReadLocals returns nil",
		},
		{
			name:             "ReadLocals returns error",
			mockReturn:       nil,
			mockError:        errors.New("failed to read locals"),
			expectedPackages: nil,
			description:      "Should return nil when ReadLocals encounters an error",
		},
		{
			name: "ReadLocals returns error with partial data",
			mockReturn: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "partial", Version: "1.0.0"}, Path: "/path/to/partial"},
			},
			mockError: errors.New("partial read error"),
			expectedPackages: []metadata.LocalPackage{
				{Package: metadata.Package{Id: "partial", Version: "1.0.0"}, Path: "/path/to/partial"},
			},
			description: "Should return partial data even when ReadLocals returns an error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			utilMock := mock_util.NewMockUtilAPI(ctrl)
			utilMock.EXPECT().ReadLocals().Times(1).Return(tt.mockReturn, tt.mockError)

			apack := &Apack{
				util: utilMock,
			}

			// Call the function
			resultChan := apack.readLocalsAsync()

			// Verify channel is not nil
			assert.NotNil(t, resultChan, "Channel should not be nil")

			// Read from the channel with timeout to avoid hanging
			select {
			case result := <-resultChan:
				if tt.expectedPackages == nil {
					assert.Nil(t, result, tt.description)
				} else {
					assert.Equal(t, tt.expectedPackages, result, tt.description)
				}
			case <-time.After(1 * time.Second):
				t.Fatal("Test timed out waiting for result from channel")
			}
		})
	}
}
