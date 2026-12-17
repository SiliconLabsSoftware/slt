/*******************************************************************************
 * @file
 * @brief Finalization of package results and formatting of progress errors.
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
	"slt/slt_web_server/api/presenter"
	"strings"
)

func finalizeInstalled(pkgs []presenter.Pkg) {
	for idx := range pkgs {
		finalizeInstalled(pkgs[idx].Dependencies)

		dependenciesInstalled := true
		for _, dependency := range pkgs[idx].Dependencies {
			if !dependency.Installed {
				dependenciesInstalled = false
				break
			}
		}

		ownInstalled := pkgs[idx].Path != "" || len(pkgs[idx].Installations) > 0
		if pkgs[idx].Virtual && len(pkgs[idx].Dependencies) > 0 {
			pkgs[idx].Installed = dependenciesInstalled
		} else {
			pkgs[idx].Installed = ownInstalled
		}
	}
}

func finalizeSiSDKInstalled(siSDKs []presenter.SiSDK) {
	for idx := range siSDKs {
		finalizeInstalled(siSDKs[idx].Extensions)
	}
}

func setProgressError(progress *presenter.Progress, summary string, err error) {
	if err == nil {
		return
	}

	progress.Error = err.Error()
	progress.ErrorSummary = summary
	progress.ErrorDetails = splitErrorDetails(err.Error())
}

func splitErrorDetails(errText string) []string {
	var details []string
	normalized := strings.ReplaceAll(errText, "\r\n", "\n")
	for _, line := range strings.Split(normalized, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			details = append(details, line)
		}
	}
	if len(details) == 0 && strings.TrimSpace(errText) != "" {
		details = append(details, strings.TrimSpace(errText))
	}
	return details
}
