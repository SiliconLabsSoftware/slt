/*******************************************************************************
 * @file
 * @brief Populate the update prompt and gate acceptance on the requested license consent.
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

const TERMS_URL = "https://updates.silabs.com/studio/licenses/Simplicity_Studio_Terms_of_Use_and_Privacy_Statement.html";
const LICENSE_URL = "https://updates.silabs.com/studio/licenses/Master_Software_License_Agreement.html";
const EVB_KIT_DISCLAIMER_URL = "https://updates.silabs.com/studio/licenses/EVB_Kit_Disclaimer.html";

const checkbox = document.getElementById("acceptCheckbox");
const yesBtn = document.getElementById("yesBtn");
const noBtn = document.getElementById("noBtn");
const termsLink = document.getElementById("termsLink");
const licenseLink = document.getElementById("licenseLink");
const disclaimerLink = document.getElementById("disclaimerLink");
const messageEl = document.getElementById("message");
const titleEl = document.getElementById("title");
const licenseSection = document.getElementById("licenseSection");
const checkboxRow = document.getElementById("checkboxRow");

const params = new URLSearchParams(window.location.search);
titleEl.textContent = params.get("title") || "Update Available";
messageEl.textContent = params.get("message") || "";
noBtn.textContent = params.get("noLabel") || "No";
yesBtn.textContent = params.get("yesLabel") || "Yes";

const showLicense = params.get("showLicense") !== "false";
if (showLicense) {
  checkbox.addEventListener("change", () => {
    yesBtn.disabled = !checkbox.checked;
  });
} else {
  licenseSection.style.display = "none";
  checkboxRow.style.display = "none";
  yesBtn.disabled = false;
}

yesBtn.addEventListener("click", () => {
  window.electronUpdateDialog.respond("yes");
});

noBtn.addEventListener("click", () => {
  window.electronUpdateDialog.respond("no");
});

termsLink.addEventListener("click", (e) => {
  e.preventDefault();
  window.electronUpdateDialog.openExternal(TERMS_URL);
});

licenseLink.addEventListener("click", (e) => {
  e.preventDefault();
  window.electronUpdateDialog.openExternal(LICENSE_URL);
});

disclaimerLink.addEventListener("click", (e) => {
  e.preventDefault();
  window.electronUpdateDialog.openExternal(EVB_KIT_DISCLAIMER_URL);
});
