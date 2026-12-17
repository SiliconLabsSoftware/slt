/*******************************************************************************
 * @file
 * @brief Tests cancellation of active core operations and reset of cancellation state.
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

//Package metadata unit tests
package commands

import (
	"errors"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

var progressInfo = metadata.ProgressInfo{
	ProgressConsumer: logProgressTest,
}

func intitMockCancel(t *testing.T) {
	ctrl := gomock.NewController(t)
	enginesAPIMockConan = mockEnginesapi.NewMockEngineAPI(ctrl)
	enginesAPIMockArchive = mockEnginesapi.NewMockEngineAPI(ctrl)
	enginesManagerAPIMock = mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{
		{
			Name: "conan",
			API:  enginesAPIMockConan,
		},
		{
			Name: "archive",
			API:  enginesAPIMockArchive,
		},
	}, nil)

	enginesManagerAPIMock.EXPECT().SetProgressInfo(&progressInfo).AnyTimes().Return(nil)

	sb.Reset()
}
func TestCancelCase1(t *testing.T) {
	intitMockCancel(t)
	enginesAPIMockConan.EXPECT().Cancel(true).Return(errors.New("conan error")).Times(1)
	enginesAPIMockArchive.EXPECT().Cancel(true).Return(errors.New("archive error")).Times(1)
	core := &Core{
		engineManager: enginesManagerAPIMock,
	}
	core.userConsole = true

	core.SetProgressInfo(&progressInfo)
	err := core.Cancel()

	assert.True(t, strings.Contains(err.Error(), "conan error"), err.Error())
	assert.True(t, strings.Contains(err.Error(), "archive error"), err.Error())
	assert.True(t, core.isCancelled.Load())
	assert.True(t, strings.Contains(sb.String(), "Cancel signal recieved, processing it..."), sb.String())
	assert.True(t, strings.Contains(sb.String(), "Stopping engine conan"), sb.String())
	assert.True(t, strings.Contains(sb.String(), "Stopping engine archive"), sb.String())
}

func TestCancelCase2(t *testing.T) {
	intitMockCancel(t)
	core := &Core{
		engineManager: enginesManagerAPIMock,
	}
	enginesAPIMockConan.EXPECT().Cancel(false).Return(nil).Times(1)
	enginesAPIMockArchive.EXPECT().Cancel(false).Return(nil).Times(1)

	err := core.Cancel()

	assert.NoError(t, err)
}

func TestCancelGetEnginesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	enginesManagerAPIMock = mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().Times(1).Return(nil, errors.New("getEngines error"))
	core := &Core{
		engineManager: enginesManagerAPIMock,
	}
	err := core.Cancel()
	assert.EqualError(t, err, "getEngines error")
}

var sb strings.Builder

func logProgressTest(report metadata.ProgressReport) {
	sb.WriteString(report.Label)
}

func TestRestCancelCase1(t *testing.T) {
	intitMockCancel(t)
	core := &Core{
		engineManager: enginesManagerAPIMock,
	}
	enginesAPIMockConan.EXPECT().ResetCancel().Times(1)
	enginesAPIMockArchive.EXPECT().ResetCancel().Times(1)

	core.resetCancel()

	assert.False(t, core.isCancelled.Load())
}
