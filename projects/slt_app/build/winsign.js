/*******************************************************************************
 * @file
 * @brief Invoke the configured Windows signing command for a packaged artifact.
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

exports.default = async function winsign(context) {
  const { path } = context;
  if (
    process.env.REQUIRE_SIGN_WINDOWS !== "true" ||
    !(process.platform === "win32" || process.platform === "cygwin")
  )
    return;
  require("child_process").execSync(
    `${process.env.SIGN_CMD} "${String(path)}"`,
    { stdio: "inherit" }
  );
};
