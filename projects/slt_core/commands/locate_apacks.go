/*******************************************************************************
 * @file
 * @brief Discovery of apacks in installed package locations.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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

//Package commands implementation
package commands

import (
	"fmt"
	"slices"
	"slt/slt_core/metadata"
)

var coreLocateFunc = (*Core).coreLocate

// LocateApacks func -search for the apacks using locate logic
func (context *Core) LocateApacks(apackRegistry *metadata.ApackRegistry, args Args) ([]metadata.ApackStruct, string, error) {
	// var sltCliApacksExecutables = []string{
	// 	"python",
	// 	"java",
	// 	"slt",
	// }
	slConfFilename, err := extractOption(args, metadata.ArgSlconfFile, "")
	if err != nil {
		return nil, "", wrongTypeWarning(args[metadata.ArgSlconfFile], slConfFilename, metadata.ArgSlconfFile)
	}
	id, err := extractOption(args, "id", "")
	if err != nil {
		return nil, "", wrongTypeWarning(args["id"], id, "id")
	}
	skipSlconf, err := extractOption(args, "skipSlconf", false)
	if err != nil {
		return nil, "", wrongTypeWarning(args["skipSlconf"], skipSlconf, "skipSlconf")
	}
	locateAll, err := extractOption(args, "locateAll", false)
	if err != nil {
		return nil, "", wrongTypeWarning(args["locateAll"], locateAll, "locateAll")
	}

	locateParams := locateParams{
		slconfFile:      slConfFilename,
		useSlconf:       !skipSlconf,
		isLimitVersions: !locateAll,
	}
	if id != "" {
		locateParams.ids = []string{id}
	}
	localPkgs, err := coreLocateFunc(context, &locateParams)
	if err != nil {
		return nil, "", fmt.Errorf("error locating packages: %w", err)
	}

	ret := []metadata.ApackStruct{}
	for _, localPkg := range localPkgs {
		if apacks, ok := (*apackRegistry)[localPkg.Id]; ok {
			if len(apacks) == 1 {
				ret = append(ret, apacks[0])
			} else if len(apacks) > 1 {
				i := slices.IndexFunc(apacks, func(p metadata.ApackStruct) bool { return p.PackageVersion == localPkg.Version })
				if i != -1 {
					ret = append(ret, apacks[i])
				}
			}
		}
		// idx := slices.Index(sltCliApacksExecutables, localPkg.Id)
		// if idx != -1 {
		// 	sltCliApacksExecutables = append(sltCliApacksExecutables[:idx], sltCliApacksExecutables[idx+1:]...)
		// }
	}
	// for _, exe := range sltCliApacksExecutables {
	// 	if apacks, ok := (*apackRegistry)[exe]; ok {
	// 		ret = append(ret, apacks...)
	// 		if len(apacks) > 0 {
	// 			//apack are sorted by version, latest goes first
	// 			ret = append(ret, apacks[0])
	// 		}
	// 	}
	// }
	return ret, locateParams.slconfFile, nil
}
