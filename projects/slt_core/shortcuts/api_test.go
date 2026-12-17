/*******************************************************************************
 * @file
 * @brief Tests the shortcut manager interface and constructor.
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

//Package shortcuts unit tests
package shortcuts

import (
	"testing"
	mockUtil "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewShortcutsManagerAPI(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSystem := mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)

	tests := []struct {
		name   string
		system *mockUtil.MockSystemAPI
		util   *mockUtil.MockUtilAPI
	}{
		{
			name:   "wires system and util into ShortcutsManager",
			system: mockSystem,
			util:   mockUtilAPI,
		},
		{
			name:   "accepts nil system and util",
			system: nil,
			util:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := NewShortcutsManagerAPI(tt.system, tt.util)
			require.NotNil(t, api)

			mgr, ok := api.(*ShortcutsManager)
			require.True(t, ok, "expected *ShortcutsManager")
			assert.Equal(t, tt.system, mgr.system)
			assert.Equal(t, tt.util, mgr.util)
		})
	}
}
