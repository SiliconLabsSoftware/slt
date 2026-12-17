/*******************************************************************************
 * @file
 * @brief Lookup and execution of CLI functions declared by apacks.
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

//Package apack implementation
package apack

import (
	"fmt"
	"slices"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strings"
)

var (
	sltCliApacksExecutables = []string{
		"python",
		"java",
	}
	getApackCommandLineArgsFunc     = getApackCommandLineArgs
	parseFunctionFunc               = parseFunction
	argsToMapFunc                   = argsToMap
	findAndPrepareExecutableFunc    = findAndPrepareExecutable
	executeProgramUntilFinishedFunc = (*Apack).executeProgramUntilFinished
	executeProgramInheritedFunc     = (*Apack).executeProgramInherited
)

// RunCliFunc func - used by CLI extensions
func (context *Apack) RunCliFunc(cliFuncName string, apack *metadata.ApackStruct, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
	var (
		envVars  []string
		consumer metadata.LineConsumer
	)

	logger.Log("running cli function %s for apack %s", cliFuncName, apack.ApackFileName)
	logger.Log("   package: %s/%s", apack.PackageId, apack.PackageVersion)
	logger.Log("   args: %s", params.ArgsString)

	if params != nil {
		envVars = params.EnvVars
		consumer = params.Consumer
	}

	cliContribution, ok := apack.CliContribution[cliFuncName]
	if !ok {
		return nil, fmt.Errorf("Cli function %s not found", cliFuncName)
	}

	cmdLine, err := getApackCommandLineArgsFunc(apack, cliContribution.Function)
	if err != nil {
		return nil, err
	}

	argsMap, err := argsToMapFunc(cmdLine, params.ArgsString, params.SlConf, params.SltExe)
	if err != nil {
		return nil, fmt.Errorf("error parsing arguments %s for %s: %v", cmdLine, params.ArgsString, err)
	}

	//adding SLT specific args
	//e.g "cmd": "$(commander) flash [ --slt ${slt} ] ${...args}"
	if strings.Contains(cmdLine, "--slt") && params.SltExe != "" {
		argsMap["slt"] = params.SltExe
	}
	if strings.Contains(cmdLine, "--slconf") && params.SlConf != "" {
		argsMap["slconf"] = params.SlConf
	}

	out, err := parseFunctionFunc(cmdLine, argsMap)
	if err != nil {
		return nil, fmt.Errorf("error parsing function %s: %v", cmdLine, err)
	}

	if err := context.substitutePredefinedApackExecutables(out.args); err != nil {
		return nil, fmt.Errorf("error substitute predefined apack executables for %s: %v", cmdLine, err)
	}

	// Capture contributing package dir before any runtime apack switch.
	// python/java CLI cmds often reference package-relative scripts (e.g. hw.py);
	// other tools (slc, commander) need the caller's CWD for user relative paths.
	contributorDir := apack.ApackDirectory
	useContributorCwd := false
	if slices.Contains(sltCliApacksExecutables, out.executable) {
		if cliApack := context.findApack(out.executable); cliApack != nil {
			useContributorCwd = true
			apack = cliApack // runtime apack for executable lookup only
		} else {
			return nil, fmt.Errorf("Apack not found for %s; function %s", out.executable, cmdLine)
		}
	}

	pe, err := findAndPrepareExecutableFunc(out.executable, out.args, envVars, *apack)
	if err != nil {
		return nil, fmt.Errorf("error prepare executable for %s: %v", out.executable, err)
	}
	// prepareExecutable sets Cwd to the package/exe directory. Override for CLI:
	// - python/java → contributing apack directory (package-relative scripts)
	// - everything else → empty (inherit SLT/caller CWD)
	if useContributorCwd {
		pe.Cwd = contributorDir
	} else {
		pe.Cwd = ""
	}

	if params != nil && params.InheritStdio {
		return executeProgramInheritedFunc(context, pe)
	}
	return executeProgramUntilFinishedFunc(context, pe, consumer)
}
