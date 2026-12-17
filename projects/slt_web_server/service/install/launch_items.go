/*******************************************************************************
 * @file
 * @brief Retrieval and decoding of launchable items for web clients.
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
	"encoding/json"
	"fmt"
	"log"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
)

func (s *service) GetLaunchItems() ([]metadata.LaunchListItem, error) {
	res, err := coreAPI.Launch(commands.Args{"list": true, metadata.ArgJsonOutput: true})
	if err != nil {
		err = fmt.Errorf("could not list launch items: %v", err)
		log.Println(err)
		return nil, err
	}
	var items []metadata.LaunchListItem
	if err := json.Unmarshal([]byte(res), &items); err != nil {
		err = fmt.Errorf("could not unmarshal launch items: %v", err)
		log.Println(err)
		return nil, err
	}
	return items, nil
}
