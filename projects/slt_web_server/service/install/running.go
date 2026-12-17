/*******************************************************************************
 * @file
 * @brief Querying and stopping running package processes from the web service.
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
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_web_server/entities"
)

func (s *service) Running(pkgs *[]entities.Pkg) (*[]metadata.RunningPackage, error) {
	var refs []string

	for _, pkg := range *pkgs {
		refs = append(refs, pkg.Id+"/"+pkg.Version)
	}

	argsMap := commands.Args{
		"refs": refs,
		"json": true,
	}
	fmt.Println("coreAPI.Running with args", argsMap)
	res, err := coreAPI.Running(argsMap)

	if err != nil {
		err = fmt.Errorf("could not locate tool with error: %v", err)
		log.Println(err)
	}

	return &res, err
}

func (s *service) StopRunning(pkgs *[]entities.Pkg) error {
	var refs []string
	for _, pkg := range *pkgs {
		refs = append(refs, pkg.Id+"/"+pkg.Version)
	}
	argsMap := commands.Args{
		"refs": refs,
		"json": true,
	}
	return coreAPI.StopRunning(argsMap)
}
