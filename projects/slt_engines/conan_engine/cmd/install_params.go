/*******************************************************************************
 * @file
 * @brief Collection and logging of Conan install parameters.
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

package cmd

import "strings"

type installParams struct {
	ids                 string
	refs                string
	deps                string
	idFile              string
	extraArgs           []string
	useGenerator        string
	useSlconfPath       string
	remotes             string
	remoteFiles         []string
	isPrettyPrint       bool
	isShowProgress      bool
	outputFile          string
	isInitialize        bool
	isUpdate            bool
	isUpdateSet         bool
	isInsecure          bool
	isOffline           bool
	useTargetOs         string
	useTargetArch       string
	useReleaseStream    string
	isCheckUpdates      bool
	useCompilerSettings []string
}

func (context *installParams) log() {
	ConanLog(`Arguments:
	ids: '%s'
	refs: '%s'
	deps: '%s'
	idFile: '%s'
	extraArgs: [%v]
	generator: '%s'
	slconfPath: '%s'
	remotes: '%s'
	remoteFiles: '%v'
	isPrettyPrint: '%t'
	isShowProgress: '%t'
	outputFile: '%s'
	isInitialize: '%t'
	isCheckUpdates: '%t'
	isUpdate: '%t'
	isUpdateSet: '%t'
	isInsecure: '%t'
	isOffline: '%t'
	useTargetOs: '%s'
	useTargetArch: '%s'
	useReleaseStream: '%s'
	useCompilerSettings: [%v]\n`,
		context.ids, context.refs, context.deps, context.idFile, context.extraArgs, context.useGenerator, context.useSlconfPath, context.remotes, context.remoteFiles,
		context.isPrettyPrint, context.isShowProgress, context.outputFile, context.isInitialize, context.isCheckUpdates, context.isUpdate, context.isUpdateSet,
		context.isInsecure, context.isOffline, context.useTargetOs, context.useTargetArch, context.useReleaseStream, strings.Join(context.useCompilerSettings, ", "))
}
