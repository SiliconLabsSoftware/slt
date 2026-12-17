/*******************************************************************************
 * @file
 * @brief Validation and running-process errors for installation changes.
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

//Package commands implementation
package commands

import (
	"fmt"

	"slt/slt_core/metadata"
)

// InstallationValidationError identifies invalid installation paths or
// catalog selections that callers can correct without changing state.
type InstallationValidationError struct {
	Err error
}

func (err *InstallationValidationError) Error() string {
	if err == nil || err.Err == nil {
		return "invalid installation"
	}
	return err.Err.Error()
}

func (err *InstallationValidationError) Unwrap() error {
	if err == nil {
		return nil
	}
	return err.Err
}

// InstallationProcessesRunningError reports that an installation operation
// cannot continue until the caller authorizes stopping the listed processes.
// It carries only runtime state and leaves the catalog and filesystem
// unchanged, so a CLI or UI can prompt and retry the operation safely.
type InstallationProcessesRunningError struct {
	TargetSltDir string
	Running      []metadata.RunningPackage
}

func (err *InstallationProcessesRunningError) Error() string {
	return fmt.Sprintf("installation %q has running package processes", err.TargetSltDir)
}
