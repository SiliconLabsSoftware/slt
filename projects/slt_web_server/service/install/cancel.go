/*******************************************************************************
 * @file
 * @brief Forwarding cancellation of web-requested package operations.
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

import "fmt"

func (s *service) Cancel(operationId string) error {
	coreApiInstance, ok := coreApiInstances[operationId]

	if !ok {
		return fmt.Errorf("could not find cancel operation with operation id: [%v]", operationId)
	}

	return coreApiInstance.Cancel()
}
