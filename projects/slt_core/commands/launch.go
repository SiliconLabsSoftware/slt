/*******************************************************************************
 * @file
 * @brief Discovery, formatting, and execution of launchable package applications.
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
	"encoding/json"
	"fmt"
	"slt/slt_core/metadata"
	"slt/slt_libs/util"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// Launch function
func (i *Core) Launch(args Args) (string, error) {
	list := false
	if v, ok := args["list"]; ok {
		list, _ = v.(bool)
	}
	if list {
		return i.doLaunchList(args)
	}

	var launchId = ""
	var pkgId = ""
	var isJSON = false
	appArgs := []string{}

	if _, ok := args["launchId"]; ok {
		launchId = args["launchId"].(string)
	}
	if _, ok := args["packageId"]; ok {
		pkgId = args["packageId"].(string)
	}
	if _, ok := args["args"]; ok {
		appArgs = args["args"].([]string)
	}
	if _, ok := args[metadata.ArgJsonOutput]; ok {
		isJSON = args[metadata.ArgJsonOutput].(bool)
	}

	if launchId == "" {
		return "", fmt.Errorf("Launch Id is not provided")
	}
	return i.doLaunch(launchId, pkgId, appArgs, isJSON)
}

func (i *Core) doLaunchList(args Args) (string, error) {
	items, err := i.apack.ListLaunchItems()
	if err != nil {
		return "", err
	}
	isJSON := false
	if _, ok := args[metadata.ArgJsonOutput]; ok {
		isJSON = args[metadata.ArgJsonOutput].(bool)
	}
	listMin := false
	if v, ok := args["listMin"]; ok {
		listMin, _ = v.(bool)
	}
	if listMin {
		seen := make(map[string]struct{})
		ids := make([]string, 0)
		for _, it := range items {
			if it.LaunchId == "" {
				continue
			}
			if _, dup := seen[it.LaunchId]; dup {
				continue
			}
			seen[it.LaunchId] = struct{}{}
			ids = append(ids, it.LaunchId)
		}
		if isJSON {
			b, err := json.MarshalIndent(ids, "", "  ")
			if err != nil {
				return "", err
			}
			return string(b), nil
		}
		return strings.Join(ids, ","), nil
	}
	if isJSON {
		b, err := json.MarshalIndent(items, "", "  ")
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	if len(items) == 0 {
		return "No launch items found in installed packages.", nil
	}
	return formatLaunchList(items), nil
}

// launchListHeaders are the text columns for `slt launch --list`, in order.
var launchListHeaders = []string{"Launch ID", "Package ID", "Package Version", "Label", "Package Path"}

// formatLaunchList prints header and rows with one shared column width per field.
func formatLaunchList(items []metadata.LaunchListItem) string {
	cols := make([][]string, len(launchListHeaders))
	for i, header := range launchListHeaders {
		cols[i] = []string{header}
	}
	rows := make([][]string, 0, len(items)+1)
	rows = append(rows, launchListHeaders)
	for _, it := range items {
		row := []string{it.LaunchId, it.PackageId, it.PackageVersion, it.Label, it.PackagePath}
		rows = append(rows, row)
		for i, cell := range row {
			cols[i] = append(cols[i], cell)
		}
	}
	return util.FormatTable(rows, util.NewTableFormat(listColumnSpaceBuffer, cols...))
}

func (i *Core) doLaunch(launchId string, pkgId string, args []string, isJSON bool) (string, error) {
	var pkgs []metadata.LocalPackage
	var err error
	if pkgId != "" {
		pkgs, err = i.doLocate([]string{pkgId})
	} else {
		pkgs, err = i.doLocate([]string{launchId})
	}
	var pkgToStart metadata.LocalPackage

	if err == nil && len(pkgs) > 0 {
		if len(pkgs) == 1 {
			pkgToStart = pkgs[0]
		} else {
			checkVer, _ := semver.NewVersion("0.0.0")
			for idx := range pkgs {
				pkgVer, err := metadata.PkgSemVer(pkgs[idx].Version, pkgs[idx].InstallerType)
				if err == nil && checkVer.Compare(pkgVer) <= 0 {
					pkgToStart = pkgs[idx]
					checkVer = pkgVer
				}
			}
		}
	}
	res, err := i.apack.LaunchUI(pkgToStart.Path, launchId, &metadata.ApackParams{
		ArgsString: args,
	})
	if err != nil {
		return res, err
	}
	if isJSON {
		return fmt.Sprintf(`{"pid": "%s"}`, res), nil
	}
	return res, nil
}
