/*******************************************************************************
 * @file
 * @brief Tests handling of editable package removal in the archive engine.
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

package sltengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

/*
Test Case: confirm no action is performed when unregistering 1+ packages
*/
func TestEditableRemove_EditableRemove_Success(t *testing.T) {
	packageIds := "bt_mesh/1.0.0@silabs;bt_le_host/4.0.0@silabs"

	unregisteredPkg, err := sltEngine.EditableRemove(packageIds)

	assert.NoError(t, err)
	assert.Equal(t, len(unregisteredPkg), 0)
}
