/*******************************************************************************
 * @file
 * @brief Conditional addition of Windows UNC path prefixes.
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

/*
Functions specific to Windows and MacOS platforms.

Background: as of November 2026, Github runners only run unit tests on Linux OS.
As a result, Sonarqube flags blocks of logic specific to Windows and MacOS
(e.g. if conditions that use IsWindowsOS()), as not having code coverage. This
source file should store Win/Mac OS specific functions. This source file has
been excluded from code coverage (see file sonar-project.properties in this project)
to avoid these blocks of logic from being penalized for lack of code coverage.
When Github runners execute unit tests on Windows, MacOS and Linux for sonarqube
code coverage analysis, then the exclusion in sonar-project.properties should be removed.
*/
package cmd

import "strings"

/*
Prepend UNC prefix to path if Windows OS and UNC is enabled.

@param path - path to prepend UNC prefix to
@return path with UNC prefix if Windows OS and UNC is enabled;
original path if Windows OS and UNC is not enabled or path already has UNC prefix
*/
func PrependWinUNCPrefix(path string) string {
	if IsWindowsOS() && IsUseUNC() && !strings.HasPrefix(path, UNC_PATH_PREFIX) {
		path = UNC_PATH_PREFIX + path
	}
	return path
}
