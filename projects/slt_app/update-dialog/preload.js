/*******************************************************************************
 * @file
 * @brief Bridge update prompt replies and external links to the Electron main process.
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

contextBridge.exposeInMainWorld("electronUpdateDialog", {
  respond: (action) => ipcRenderer.send("update-dialog-response", action),
  openExternal: (url) => ipcRenderer.invoke("open-external-url", url),
});
