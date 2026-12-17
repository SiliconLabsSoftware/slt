/*******************************************************************************
 * @file
 * @brief Isolates filesystem fixtures for the web installation service test suite.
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
	"os"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestMain(m *testing.M) {
	os.Exit(slttestlib.RunTests(m))
}
