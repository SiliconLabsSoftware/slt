/*******************************************************************************
 * @file
 * @brief Startup of the SLT web server.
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

package main

import (
	"slt/slt_web_server/daemon"
)

func main() {
	// This main is meant for dev purposes only, and is reccomended to be run with "fiber dev" command
	api := daemon.NewDaemonAPI()
	argsMap := daemon.Args{}
	argsMap["port"] = 3000
	argsMap["local"] = true
	argsMap["dev"] = true
	api.Run(argsMap)
}
