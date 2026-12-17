/*******************************************************************************
 * @file
 * @brief Notarize the packaged macOS application and retry stapling its ticket.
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

const path = require("path");
const { execFile } = require("child_process");
const { promisify } = require("util");

const execFileAsync = promisify(execFile);
const STAPLE_MAX_ATTEMPTS = 5;
const STAPLE_RETRY_DELAY_MS = 30000;

const sleep = (delayMs) =>
  new Promise((resolve) => {
    setTimeout(resolve, delayMs);
  });

async function passesNotarizationAssessment(appPath, runCommand = execFileAsync) {
  try {
    await runCommand("codesign", [
      "-vvvv",
      "-R=notarized",
      "--check-notarization",
      "--deep",
      "--strict",
      appPath,
    ]);
    return true;
  } catch {
    return false;
  }
}

async function stapleWithRetry(
  appPath,
  runCommand = execFileAsync,
  wait = sleep
) {
  let lastError;

  for (let attempt = 1; attempt <= STAPLE_MAX_ATTEMPTS; attempt += 1) {
    try {
      await runCommand("xcrun", ["stapler", "staple", "-v", appPath]);
      return;
    } catch (error) {
      lastError = error;
      if (attempt === STAPLE_MAX_ATTEMPTS) break;

      const delayMs = STAPLE_RETRY_DELAY_MS * attempt;
      console.warn(
        `Stapling attempt ${attempt} failed; retrying in ${delayMs / 1000}s.`
      );
      await wait(delayMs);
    }
  }

  throw new Error(
    `Failed to staple ${appPath} after ${STAPLE_MAX_ATTEMPTS} attempts.`,
    { cause: lastError }
  );
}

exports.default = async function notarizing(context) {
  if (process.env.REQUIRE_NOTARIZE !== "true" || process.platform !== "darwin")
    return;

  const { notarize } = await import("@electron/notarize");

  const appPath = path.join(
    context.appOutDir,
    `${context.packager.appInfo.productFilename}.app`
  );
  try {
    await notarize({
      appBundleId: "com.silconlabs.simplicityinstaller",
      appPath: appPath,
      appleApiKey: process.env.APPLE_API_KEY_FILE,
      appleApiKeyId: process.env.APPLE_API_KEY__ID,
      appleApiIssuer: process.env.APPLE_API_ISSUER_ID,
    });
  } catch (error) {
    // @electron/notarize submits, waits for acceptance, and then staples. Only
    // recover when Apple confirms that submission/acceptance already succeeded.
    if (!(await passesNotarizationAssessment(appPath))) throw error;

    console.warn(
      "The app is notarized, but the initial staple failed; retrying stapling."
    );
    await stapleWithRetry(appPath);
  }
};

exports.testHelpers = {
  passesNotarizationAssessment,
  stapleWithRetry,
};
