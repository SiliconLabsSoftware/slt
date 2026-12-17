/*******************************************************************************
 * @file
 * @brief Ask the requesting Electron window to choose an installation directory.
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

// Electron supplies the native folder dialog on Windows, macOS, and Linux.
// Only a selected path crosses the bridge; cancellation returns null.
function registerNativeDirectoryDialog(ipcMain, dialog, BrowserWindow) {
  ipcMain.handle("choose-installation-directory", async (event) => {
    const parent = BrowserWindow.fromWebContents(event.sender);
    if (!parent || parent.isDestroyed()) return null;
    const result = await dialog.showOpenDialog(parent, {
      title: "Choose Installation Directory",
      properties: ["openDirectory"],
    });
    return result.canceled ? null : result.filePaths[0] || null;
  });
}

module.exports = { registerNativeDirectoryDialog };
