/*******************************************************************************
 * @file
 * @brief Manage the Electron windows, SLT daemon lifecycle, and desktop update flow.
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

const {
  app,
  BrowserWindow,
  dialog,
  session,
  net,
  ipcMain,
  shell,
} = require("electron");
const { autoUpdater } = require("electron-updater");
const { registerNativeDirectoryDialog } = require("./native-directory-dialog");

const { spawn } = require("child_process");
const path = require("path");
const fs = require("fs");
const os = require("os");
const log = require("electron-log");
const settings = require("electron-settings");

const SLT_DIR = process.env.APP_DEV ? "../slt_cli" : process.resourcesPath;
const SLT_EXT =
  process.platform === "win32" || process.platform === "cygwin" ? ".exe" : "";
const SLT_NAME = process.env.APP_DEV ? `slt_cli${SLT_EXT}` : `slt${SLT_EXT}`;

const SLT_EXEC = path.join(SLT_DIR, SLT_NAME);
let win;
let url;

log.transports.file.resolvePathFn = () =>
  path.join(os.homedir(), ".silabs", "logs", "slt", "app_main.log");
console.log = log.log;
autoUpdater.logger = log;
autoUpdater.logger.transports.file.level = "debug";
autoUpdater.autoDownload = false;
autoUpdater.allowPrerelease = false;

const DEFAULT_INI = "slt_default.ini";

const userData = app.getPath("userData");
const DEFAULT_INI_PATH = path.join(userData, DEFAULT_INI);
const DEST_INI_PATH = path.join(process.resourcesPath, DEFAULT_INI);

const gotTheLock = app.requestSingleInstanceLock();
if (!gotTheLock) {
  app.quit();
} else {
  app.on("second-instance", () => {
    if (win && !win.isDestroyed()) {
      if (win.isMinimized()) win.restore();
      win.focus();
    } else {
      createWindow();
    }
  });
}

ipcMain.on("quit-app", () => {
  app.quit();
});

ipcMain.handle("get-app-version", () => app.getVersion());
registerNativeDirectoryDialog(ipcMain, dialog, BrowserWindow);

app.on("browser-window-created", (e, win) => {
  win.removeMenu();
});

ipcMain.handle("open-external-url", async (event, url) => {
  try {
    const urlObj = new URL(url);
    if (urlObj.protocol !== "https:") {
      return { success: false, error: "Only HTTPS URLs are allowed" };
    }
    if (!urlObj.hostname || urlObj.hostname.trim() === "") {
      return { success: false, error: "Invalid hostname" };
    }
    await shell.openExternal(url);
    return { success: true };
  } catch (error) {
    return { success: false, error: "Invalid URL" };
  }
});

const createWindow = () => {
  win = new BrowserWindow({
    width: 1040,
    height: 800,
    autoHideMenuBar: true,
    webPreferences: {
      contextIsolation: true,
      enableRemoteModule: false,
      nodeIntegration: false,
      preload: path.join(__dirname, "preload.js"),
    },
  });
  win.setMenuBarVisibility(false);

  win.webContents.setWindowOpenHandler(({ url: targetUrl }) => {
    if (targetUrl.startsWith("https://")) {
      shell.openExternal(targetUrl);
    }
    return { action: "deny" };
  });

  if (url) {
    loadURL(url);
  }
};

const fetchSync = async () => {
  const response = await net.fetch(`${url}/api/sync`, {
    method: "POST",
    body: JSON.stringify({
      id: "simplicity-installer",
      version: app.getVersion(),
      label: app.getName(),
      path: process.execPath,
      packageType: "tools",
      Overwrite: true,
    }),
    headers: {
      "Content-Type": "application/json",
    },
  });

  if (response.ok) {
    const body = await response.json();
    console.log(body.error ? body.error : body.data);
  } else {
    console.error(
      `error syncing Simplicity Installer to tools.json: ${response.status} ${response.statusText}`
    );
  }
};

const checkForUpdates = async (url) => {
  const channel =
    process.platform === "darwin" ? `latest-${process.arch}` : "latest";

  autoUpdater.setFeedURL({
    provider: "generic",
    url: `${url}/api/simplicityinstaller/updates`,
    channel,
  });

  autoUpdater.checkForUpdates();
};

const fetchLocate = async () => {
  if (!settings.has("neverAskMeAgain")) {
    settings.set("neverAskMeAgain", {
      state: false,
    });
  }

  try {
    const response = await net.fetch(`${url}/api/locate/simplicity-installer`);
    if (!response.ok) {
      const body = await response.text().catch(() => "");
      console.error(
        `error locating Simplicity Installer: ${response.status} ${response.statusText}${body ? `: ${body}` : ""}`
      );
      return;
    }

    const body = await response.json();

    // if there is no entry in tools.json or if the entry no longer exist, sync this tool without prompt to user
    if (
      !body?.data ||
      body.data.length === 0 ||
      !fs.existsSync(body.data[0].path)
    ) {
      fetchSync();
      return;
    }

    let neverAskMeAgain = true;
    if (body.data[0].path !== process.execPath) {
      neverAskMeAgain = settings.getSync(["neverAskMeAgain", process.execPath]);
    }

    if (!neverAskMeAgain) {
      dialog
        .showMessageBox(win, {
          title: "Simplicity Installer",
          type: "question",
          buttons: ["Yes", "No"],
          message:
            "Do you want to set this as your default Simplicity Installer?",
          checkboxLabel: "Don't ask me again",
          checkboxChecked: false,
        })
        .then((resp) => {
          settings.set(
            ["neverAskMeAgain", process.execPath],
            resp.checkboxChecked
          );
          if (resp.response !== 1) {
            fetchSync();
          }
        });
    }
  } catch (error) {
    console.error("error locating Simplicity Installer:", error);
  }
};

const loadURLWithTimeout = async (url, timeOut, callback) => {
  try {
    console.log(`Loading URL: ${url}`);
    await win.loadURL(String(url));
    if (typeof callback === "function") {
      callback();
    }
  } catch (error) {
    console.error(
      `Failed to load URL :${url}, trying one more time in ${timeOut}ms`
    );
    setTimeout(() => {
      loadURLWithTimeout(url, timeOut * 1.5, callback);
    }, timeOut);
  }
};

const loadURL = (url, callback) => {
  loadURLWithTimeout(url, 250, callback);
};

app.whenReady().then(async () => {
  if (
    (process.platform === "win32" || process.platform === "cygwin") &&
    fs.existsSync(DEFAULT_INI_PATH)
  ) {
    try {
      fs.renameSync(DEFAULT_INI_PATH, DEST_INI_PATH);
      console.log(`Moved ${DEFAULT_INI_PATH} to ${DEST_INI_PATH}`);
    } catch (err) {
      console.error(
        `Failed to move ${DEFAULT_INI_PATH} to ${DEST_INI_PATH}:`,
        err
      );
    }
  }

  session.defaultSession.webRequest.onBeforeSendHeaders(
    { urls: ["http://127.0.0.1/*"] },
    (details, callback) => {
      details.requestHeaders["X-Tool-Id"] = "simplicity-installer";
      details.requestHeaders["X-Tool-Exec"] = process.execPath;
      details.requestHeaders["X-Tool-Label"] = app.getName();
      details.requestHeaders["X-Tool-Version"] = app.getVersion();
      callback({ requestHeaders: details.requestHeaders });
    }
  );

  // Classify the installation before fetchLocate can self-register this app,
  // so only a completely new installation shows the directory prompt.
  const daemonStarter = spawn(
    SLT_EXEC,
    ["daemon", "--start", "--json", "--initialize-installation-location"],
    {
      cwd: SLT_DIR,
    }
  );

  daemonStarter.stdout.on("data", (data) => {
    console.log(`${data}`);
    try {
      const result = JSON.parse(data);
      if (!result.error && result?.data?.url) {
        url = result.data.url;
        loadURL(url, () => {
          fetchLocate();
          checkForUpdates(url);
        });
      } else {
        dialog.showErrorBox(
          result.status,
          "Error:: " + result.error + "\nTry restarting the application"
        );
        console.error(`error starting SLT: ${result.error}`);
      }
    } catch (e) {
      dialog.showErrorBox(
        "Enountered a problem starting SLT",
        "Error:: " + e + "\nTry restarting the application"
      );
      console.error("Enountered a problem starting SLT", e);
    }
  });

  daemonStarter.stderr.on("data", (data) => {
    console.error(`SLT stderr: ${data}`);
  });

  daemonStarter.on("close", (code) => {
    console.log(`SLT Daemon Starter exited with code ${code}`);
  });

  createWindow();

  app.on("activate", () => {
    if (BrowserWindow.getAllWindows().length === 0) {
      createWindow();
    }
  });
});

const showUpdateLicenseDialog = (query, onAccept) => {
  const height = query.showLicense === "false" ? 205 : 320;
  const updateDialogWindow = new BrowserWindow({
    width: 500,
    height,
    resizable: false,
    minimizable: false,
    maximizable: false,
    fullscreenable: false,
    parent: win,
    modal: true,
    show: false,
    autoHideMenuBar: true,
    webPreferences: {
      contextIsolation: true,
      nodeIntegration: false,
      preload: path.join(__dirname, "update-dialog", "preload.js"),
    },
  });
  updateDialogWindow.setMenuBarVisibility(false);

  const dialogPath = path.join(__dirname, "update-dialog", "update-dialog.html");
  updateDialogWindow.loadFile(dialogPath, { query });

  updateDialogWindow.once("ready-to-show", () => {
    updateDialogWindow.show();
  });

  updateDialogWindow.webContents.ipc.once("update-dialog-response", (event, action) => {
    if (action === "yes") {
      onAccept();
    }
    updateDialogWindow.close();
  });
};

autoUpdater.on("update-available", (info) => {
  const version = info?.version || "";
  const versionText = version ? ` (${version})` : "";
  showUpdateLicenseDialog(
    {
      title: "Update Available",
      message: `A new version${versionText} of Simplicity Installer is available. Do you want to download it now?`,
      noLabel: "No",
      yesLabel: "Yes",
    },
    () => {
      autoUpdater.downloadUpdate();
    }
  );
});

autoUpdater.on("update-downloaded", (info) => {
  if (
    (process.platform === "win32" || process.platform === "cygwin") &&
    fs.existsSync(DEST_INI_PATH)
  ) {
    try {
      fs.copyFileSync(DEST_INI_PATH, DEFAULT_INI_PATH);
      console.log(
        `Copied ${DEST_INI_PATH} to ${DEFAULT_INI_PATH} before update`
      );
    } catch (err) {
      console.error(
        `Failed to copy ${DEST_INI_PATH} to ${DEFAULT_INI_PATH} before update:`,
        err
      );
    }
  }
  const version = info?.version || "";
  const versionText = version ? ` (${version})` : "";
  showUpdateLicenseDialog(
    {
      title: "Update Ready",
      message: `A new version${versionText} of Simplicity Installer has been downloaded. Restart now to install?`,
      noLabel: "Later",
      yesLabel: "Restart",
      showLicense: "false",
    },
    () => {
      setImmediate(() => autoUpdater.quitAndInstall());
    }
  );
});

autoUpdater.on("error", (error) => {
  console.log(
    "Error in autoUpdater:",
    error == null ? "unknown" : (error.stack || error).toString()
  );
});

app.on("window-all-closed", () => {
  if (process.platform !== "darwin") {
    app.quit();
  }
});

app.on("before-quit", (event) => {
  event.preventDefault();
  const daemonStopper = spawn(SLT_EXEC, ["daemon", "--stop", "--json"], {
    cwd: SLT_DIR,
  });

  daemonStopper.stdout.on("data", (data) => {
    console.log(`${data}`);
  });

  daemonStopper.on("close", (code) => {
    console.log(`SLT Daemon Stopper exited with code ${code}`);
    app.exit();
  });
});
