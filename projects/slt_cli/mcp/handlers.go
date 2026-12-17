/*******************************************************************************
 * @file
 * @brief Dispatch of MCP tool requests to SLT core operations.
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

//Package mcp implementation
package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/util"
)

var (
	coreAPI commands.CoreAPI
	utilAPI util.UtilAPI
)

// SetCoreAPI sets the CoreAPI instance for handlers
func SetCoreAPI(api commands.CoreAPI) {
	coreAPI = api
}

// SetUtilAPI sets the UtilAPI instance for handlers
func SetUtilAPI(api util.UtilAPI) {
	utilAPI = api
}

// handleSLT is the unified dispatch handler for all SLT commands
func handleSLT(ctx context.Context, req *mcp.CallToolRequest, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {
	switch input.Command {
	case "list":
		return handleList(ctx, input)
	case "install":
		return handleInstall(ctx, input)
	case "uninstall":
		return handleUninstall(ctx, input)
	case "launch":
		return handleLaunch(ctx, input)
	case "locate":
		return handleLocate(ctx, input)
	case "update":
		return handleUpdate(ctx, input)
	case "download":
		return handleDownload(ctx, input)
	case "running":
		return handleRunning(ctx, input)
	case "register":
		return handleRegister(ctx, input)
	case "unregister":
		return handleUnregister(ctx, input)
	default:
		return nil, SLTOutput{}, fmt.Errorf("unknown command: %s. Valid commands are: list, install, uninstall, launch, locate, update, download, running", input.Command)
	}
}

// handleList handles the list command
func handleList(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {
	args := commands.Args{
		metadata.ArgJsonOutput: true,
	}

	if len(input.IDs) > 0 {
		args["ids"] = input.IDs
	}
	if input.PackageIDs {
		args["packageIds"] = true
	}
	if input.FileName != "" {
		args[metadata.ArgFileName] = input.FileName
	}
	if input.Deps {
		args["deps"] = true
	}
	if input.ListVersions {
		args["listVersions"] = true
	}
	if input.FilterVersion != "" {
		args["filterVersion"] = input.FilterVersion
	}
	if input.Engine != "" {
		args[metadata.ArgEngine] = input.Engine
	}
	if input.Settings != "" {
		settingsMap, err := utilAPI.LoadSettings(input.Settings)
		if err != nil {
			return nil, SLTOutput{}, fmt.Errorf("error loading settings: %w", err)
		}
		args[metadata.ArgSettings] = settingsMap
	}

	result, err := coreAPI.List(args)
	if err != nil {
		return nil, SLTOutput{}, err
	}

	return nil, SLTOutput{Result: result}, nil
}

// handleInstall handles the install command
func handleInstall(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {
	args := commands.Args{
		metadata.ArgJsonOutput: true,
	}

	if len(input.Refs) > 0 {
		args[metadata.ArgRefs] = input.Refs
	}
	if input.FileName != "" {
		args[metadata.ArgFileName] = input.FileName
	}
	if input.Engine != "" {
		args[metadata.ArgEngine] = input.Engine
	}
	if input.NoLock {
		args[metadata.ArgNoLock] = true
	}
	if input.Force {
		args[metadata.ArgForce] = true
	}
	if input.CheckUpdates {
		args[metadata.ArgCheckUpdates] = true
	}
	if input.Settings != "" {
		settingsMap, err := utilAPI.LoadSettings(input.Settings)
		if err != nil {
			return nil, SLTOutput{}, fmt.Errorf("error loading settings: %w", err)
		}
		args[metadata.ArgSettings] = settingsMap
	}

	result, err := coreAPI.Install(args)
	if err != nil {
		return nil, SLTOutput{}, err
	}

	return nil, SLTOutput{Result: result}, nil
}

// handleUninstall handles the uninstall command
func handleUninstall(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {
	if len(input.Refs) == 0 {
		return nil, SLTOutput{}, fmt.Errorf("refs parameter is required for uninstall command")
	}

	args := commands.Args{
		metadata.ArgJsonOutput: true,
		metadata.ArgRefs:       input.Refs,
	}

	if input.Force {
		args[metadata.ArgForce] = true
	}
	if input.SkipRunningCheck {
		args[metadata.ArgSkipRunningCheck] = true
	}

	result, err := coreAPI.Uninstall(args)
	if err != nil {
		return nil, SLTOutput{}, err
	}

	return nil, SLTOutput{Result: result}, nil
}

// handleLaunch handles the launch command
func handleLaunch(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {
	if input.LaunchList {
		args := commands.Args{
			metadata.ArgJsonOutput: true,
			"list":                 true,
		}
		if input.ListMin {
			args["listMin"] = true
		}
		result, err := coreAPI.Launch(args)
		if err != nil {
			return nil, SLTOutput{}, err
		}
		return nil, SLTOutput{Result: result}, nil
	}

	if input.LaunchID == "" {
		return nil, SLTOutput{}, fmt.Errorf("launchId parameter is required for launch command")
	}

	args := commands.Args{
		metadata.ArgJsonOutput: true,
		"launchId":             input.LaunchID,
	}

	if input.PackageID != "" {
		args["packageId"] = input.PackageID
	}
	if len(input.Args) > 0 {
		args["args"] = input.Args
	}

	result, err := coreAPI.Launch(args)
	if err != nil {
		return nil, SLTOutput{}, err
	}

	return nil, SLTOutput{Result: result}, nil
}

// handleLocate handles the locate command
func handleLocate(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {
	args := commands.Args{
		metadata.ArgJsonOutput: true,
	}

	if len(input.IDs) > 0 {
		args["ids"] = input.IDs
	}
	if input.SlconfFile != "" {
		args[metadata.ArgSlconfFile] = input.SlconfFile
	}
	// CLI default opts into context-aware locate and latest version only
	args[metadata.ArgUseSlconf] = !input.IgnoreSlconf
	args[metadata.ArgLimitLatestVersion] = !input.All

	result, err := coreAPI.Locate(args)
	if err != nil {
		return nil, SLTOutput{}, err
	}

	return nil, SLTOutput{Result: result}, nil
}

// handleUpdate handles the update command
func handleUpdate(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {
	args := commands.Args{
		metadata.ArgJsonOutput: true,
	}

	if len(input.IDs) > 0 {
		args["ids"] = input.IDs
	}
	if input.List {
		args["list"] = true
	}
	if input.All {
		args["all"] = true
	}
	if input.Path != "" {
		args["path"] = input.Path
	}
	if input.NoCleanup {
		args["noCleanup"] = true
	}
	if input.SkipRunningCheck {
		args[metadata.ArgSkipRunningCheck] = true
	}

	updatePkgs, err := coreAPI.Update(args)
	if err != nil {
		return nil, SLTOutput{}, err
	}

	// Convert to JSON
	var result string
	if len(updatePkgs) > 0 {
		data, err := json.MarshalIndent(updatePkgs, "", "  ")
		if err != nil {
			return nil, SLTOutput{}, fmt.Errorf("error converting update results to JSON: %w", err)
		}
		result = string(data)
	} else {
		result = "[]"
	}

	return nil, SLTOutput{Result: result}, nil
}

// handleDownload handles the download command
func handleDownload(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {
	refs := make([]string, 0, len(input.Refs)+1)
	refs = append(refs, input.Refs...)
	if input.Package != "" {
		refs = append(refs, input.Package)
	}
	if len(refs) == 0 {
		return nil, SLTOutput{}, fmt.Errorf("package parameter is required for download command")
	}
	if input.FileName == "" {
		return nil, SLTOutput{}, fmt.Errorf("fileName parameter is required for download command")
	}

	args := commands.Args{
		metadata.ArgJsonOutput: true,
		metadata.ArgRefs:       refs,
		metadata.ArgFileName:   input.FileName,
	}

	result, err := coreAPI.DownloadMetadata(args)
	if err != nil {
		return nil, SLTOutput{}, err
	}

	return nil, SLTOutput{Result: result}, nil
}

// handleRunning handles the running command
func handleRunning(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {
	args := commands.Args{
		metadata.ArgJsonOutput: true,
	}

	if len(input.Refs) > 0 {
		args["refs"] = input.Refs
	}

	running, err := coreAPI.Running(args)
	if err != nil {
		return nil, SLTOutput{}, err
	}

	// Convert to JSON
	var result string
	if len(running) > 0 {
		data, err := json.MarshalIndent(running, "", "  ")
		if err != nil {
			return nil, SLTOutput{}, fmt.Errorf("error converting running processes to JSON: %w", err)
		}
		result = string(data)
	} else {
		result = "[]"
	}

	return nil, SLTOutput{Result: result}, nil
}

// handleRunning handles the running command
func handleRegister(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {

	return nil, SLTOutput{Result: "{}"}, nil
}

// handleRunning handles the running command
func handleUnregister(ctx context.Context, input SLTInput) (*mcp.CallToolResult, SLTOutput, error) {

	return nil, SLTOutput{Result: "{}"}, nil
}
