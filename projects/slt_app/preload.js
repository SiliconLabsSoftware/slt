/*******************************************************************************
 * @file
 * @brief Expose desktop version, exit, external link, and folder picker actions to the GUI.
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

const { contextBridge, ipcRenderer } = require("electron");

contextBridge.exposeInMainWorld("electronAPI", {
  getAppVersion: () => ipcRenderer.invoke("get-app-version"),
  quitApp: () => ipcRenderer.send("quit-app"),
  openExternalUrl: (url) => ipcRenderer.invoke("open-external-url", url),
  chooseInstallationDirectory: () =>
    ipcRenderer.invoke("choose-installation-directory"),
});
