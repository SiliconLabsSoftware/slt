/*******************************************************************************
 * @file
 * @brief Verify directory selection and cancellation through the native dialog IPC handler.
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

const assert = require("node:assert/strict");
const { test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const { registerNativeDirectoryDialog } = require("../native-directory-dialog");

function setup(result, parentState = "valid") {
  let handler;
  const calls = [];
  const sender = {};
  const parent = { isDestroyed: () => parentState === "destroyed" };
  registerNativeDirectoryDialog(
    {
      handle: (channel, callback) => {
        assert.equal(channel, "choose-installation-directory");
        handler = callback;
      },
    },
    {
      showOpenDialog: async (window, options) => {
        calls.push({ window, options });
        if (result instanceof Error) throw result;
        return result;
      },
    },
    {
      fromWebContents: (webContents) => {
        assert.equal(webContents, sender);
        return parentState === "missing" ? null : parent;
      },
    }
  );
  return { choose: () => handler({ sender }), calls, parent };
}

for (const selected of [
  "C:\\work\\selected folder",
  "/home/user/selected",
  "/Users/user/selected",
]) {
  test(`returns the native path unchanged: ${selected}`, async () => {
    const { choose, calls, parent } = setup({
      canceled: false,
      filePaths: [selected],
    });
    assert.equal(await choose(), selected);
    assert.deepEqual(calls, [
      {
        window: parent,
        options: {
          title: "Choose Installation Directory",
          properties: ["openDirectory"],
        },
      },
    ]);
  });
}

test("returns null when cancelled even if the dialog returns a path", async () => {
  const { choose } = setup({ canceled: true, filePaths: ["/ignored"] });
  assert.equal(await choose(), null);
});

test("returns null for an empty selection", async () => {
  const { choose } = setup({ canceled: false, filePaths: [] });
  assert.equal(await choose(), null);
});

test("propagates native picker failures to the renderer", async () => {
  const failure = new Error("Native dialog unavailable");
  const { choose, calls } = setup(failure);
  await assert.rejects(choose(), failure);
  assert.equal(calls.length, 1);
});

for (const state of ["missing", "destroyed"]) {
  test(`does not open a dialog for a ${state} sender window`, async () => {
    const { choose, calls } = setup({}, state);
    assert.equal(await choose(), null);
    assert.deepEqual(calls, []);
  });
}

test("preload invokes the same narrow IPC channel without filesystem arguments", async () => {
  let api;
  const calls = [];
  vm.runInNewContext(
    fs.readFileSync(path.join(__dirname, "../preload.js"), "utf8"),
    {
      require: (module) => {
        assert.equal(module, "electron");
        return {
          contextBridge: {
            exposeInMainWorld: (name, exposed) => {
              assert.equal(name, "electronAPI");
              api = exposed;
            },
          },
          ipcRenderer: {
            invoke: async (...args) => {
              calls.push(args);
              return "/selected";
            },
          },
        };
      },
    }
  );
  assert.equal(await api.chooseInstallationDirectory(), "/selected");
  assert.deepEqual(calls, [["choose-installation-directory"]]);
});
