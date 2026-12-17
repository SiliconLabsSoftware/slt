/*******************************************************************************
 * @file
 * @brief Synchronization of registered tools from a web request.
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
	"fmt"
	"log"
	"slt/slt_core/metadata"
)

func (s *service) SyncTool(tool *metadata.LocalPackage) error {
	if _, err := coreAPI.SyncTools([]metadata.LocalPackage{
		*tool,
	}, nil); err != nil {
		err = fmt.Errorf("could not sync %v to tools.json with error: %v", tool.Id, err)
		return err
	}
	log.Println("added tool to tools.json: ", tool)
	return nil
}
