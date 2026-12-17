/*******************************************************************************
 * @file
 * @brief Forwarding installation catalog queries and changes to the core.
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

import "slt/slt_core/metadata"

func (s *service) InstallationList() (metadata.InstallationList, error) {
	return coreAPI.InstallationList()
}

func (s *service) InstallationSet(path string, stopRunning bool) (metadata.InstallationList, error) {
	return coreAPI.InstallationSet(path, stopRunning)
}

func (s *service) InstallationCreate(path string, stopRunning bool) (metadata.InstallationList, error) {
	return coreAPI.InstallationCreate(path, stopRunning)
}

func (s *service) InstallationConfirmLocation(path string) (metadata.InstallationList, error) {
	return coreAPI.InstallationConfirmLocation(path)
}

func (s *service) InstallationDelete(path string, stopRunning bool) (metadata.InstallationList, error) {
	return coreAPI.InstallationDelete(path, stopRunning)
}
