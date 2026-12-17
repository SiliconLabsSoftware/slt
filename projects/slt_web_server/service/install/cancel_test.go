/*******************************************************************************
 * @file
 * @brief Tests forwarding cancellation of web-requested package operations.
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

package install

import (
	"errors"
	mockCore "slt/slt_libs/mocks/core"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestCancel(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	mockCoreAPI.EXPECT().Cancel().Times(1).Return(nil)

	operationId := "operationId"
	coreApiInstances[operationId] = mockCoreAPI
	coreAPI = mockCoreAPI

	err := installService.Cancel(operationId)

	assert.Nil(t, err)
}

func TestCancelCoreError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	inputerr := errors.New("some cancel error")
	mockCoreAPI.EXPECT().Cancel().Times(1).Return(inputerr)

	operationId := "operationId"
	coreApiInstances[operationId] = mockCoreAPI
	coreAPI = mockCoreAPI

	err := installService.Cancel(operationId)

	assert.Equal(t, inputerr, err)
}

func TestCancelOperationNotFoundError(t *testing.T) {
	installService := NewService()
	operationId := "operationId"

	err := installService.Cancel(operationId)

	assert.Equal(t, "could not find cancel operation with operation id: [operationId]", err.Error())
}
