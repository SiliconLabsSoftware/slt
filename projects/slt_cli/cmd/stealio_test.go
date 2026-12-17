/*******************************************************************************
 * @file
 * @brief Tests temporary redirection and restoration of CLI output streams.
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

package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// When calling closeOutputSafetyValve on a nil object, the function should not panic.
func TestCloseOutputSafetyValveNil(t *testing.T) {
	var valve *safetyValve
	valve.closeOutputSafetyValve()
	// no assertions intended -- just ensuring no panic occurs
}

// When calling closeOutputSafetyValve on a non-nil object, but whose data is all nil, that should also not panic
// and not change the state of the object.
func TestCloseOutputSafetyValveContentIsNil(t *testing.T) {
	valve := safetyValve{}
	valve.closeOutputSafetyValve()
	assert.Nil(t, valve.osRestorePoint)
	assert.Nil(t, valve.colourRestorePoint)
	assert.Nil(t, valve.logAllPipeR)
	assert.Nil(t, valve.logAllPipeW)
}
