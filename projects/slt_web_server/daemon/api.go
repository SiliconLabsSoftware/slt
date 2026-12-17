/*******************************************************************************
 * @file
 * @brief The local daemon control interface and its constructor.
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

package daemon

import "slt/slt_libs/util"

var utilAPI util.UtilAPI

type Args map[string]interface{}

type DaemonAPI interface {
	Start(args Args) (string, error)
	Run(args Args) error
	Stop(args Args) (string, error)
}

type daemonAPI struct {
}

func NewDaemonAPI() DaemonAPI {
	utilAPI = util.NewUtilAPI()
	return &daemonAPI{}
}
