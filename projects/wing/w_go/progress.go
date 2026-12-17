/*******************************************************************************
 * @file
 * @brief Activity and progress indicator interfaces.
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

package w_go

import "fmt"

// With integer that is monotonically increasing, this function returns a progress indicator
func ActivityIndicator(c int) string {
	indicator := []byte("[....................]")
	pos := c % (2 * (len(indicator) - 3))
	if pos < len(indicator)-2 {
		indicator[1+pos] = 'O'
	} else {
		indicator[len(indicator)-3-(pos-len(indicator)+2)] = 'O'
	}
	return string(indicator)
}

// Given a "done" out of "total", draw a progress indicator
func ProgressIndicator(done int, total int) string {
	dotCount := 20
	indicator := []byte("[....................| %03d%% %d/%d]")
	var doneness int
	var percent int
	if done >= total {
		doneness = dotCount + 1
		percent = 100
	} else {
		doneness = (dotCount * done) / total
		percent = (100 * done) / total
	}
	for i := 0; i < dotCount; i++ {
		if i < doneness {
			indicator[i+1] = '='
		} else if i > doneness {
			indicator[i+1] = '.'
		} else {
			indicator[i+1] = '>'
		}
	}
	return fmt.Sprintf(string(indicator), percent, done, total)
}
