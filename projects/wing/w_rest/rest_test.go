/*******************************************************************************
 * @file
 * @brief Tests construction of the REST service base URL.
 *******************************************************************************
 * # License
 * <b>Copyright 2023 Silicon Laboratories Inc. www.silabs.com</b>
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

package w_rest

import (
	"slt/wing/w_api"
	"strconv"
	"testing"
)

func TestBaseURL(t *testing.T) {
	u := GetBaseURL()
	expected := "http://localhost:" + strconv.Itoa(w_api.Port)
	if u != expected {
		t.Errorf("Expected %v, got %v", u, expected)
	}
	SetBaseURL("wing.silabs.com", 1234)
	u = GetBaseURL()
	expected = "http://wing.silabs.com:1234"
	if u != expected {
		t.Errorf("Expected %v, got %v", u, expected)
	}
}
