<!--***************************************************************************
 * @file
 * @brief Record package license acceptance alongside the linked agreements.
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
 ***************************************************************************-->

<template>
  <div class="license">
    <q-checkbox
      v-model="packageStore.licenseAccepted"
      dense
      style="margin-right: 14px"
      id="license_checkbox"
    />
    By selecting the checkbox and installing the following packages; you agree
    to our&nbsp;
    <a
      target="_blank"
      rel="noopener noreferrer"
      :href="TERMS_OF_SERVICE_URL"
      class="click-link"
      id="termsServicesLink"
    >
      Terms Of Service
    </a>
    &nbsp;and&nbsp;
    <a
      target="_blank"
      rel="noopener noreferrer"
      :href="LICENSE_AGREEMENT_URL"
      class="click-link"
      id="licenseAgreementLink"
    >
      License Agreement
    </a>
    &nbsp;and&nbsp;
    <a
      target="_blank"
      rel="noopener noreferrer"
      :href="EVB_KIT_DISCLAIMER_URL"
      class="click-link"
      id="evbKitDisclaimerLink"
    >
      EVB/Kit Disclaimer
    </a>
  </div>
</template>
<script setup lang="ts">
import { usePackageStore } from 'src/stores/package';
import { TERMS_OF_SERVICE_URL, LICENSE_AGREEMENT_URL, EVB_KIT_DISCLAIMER_URL } from 'src/constants/license';

const packageStore = usePackageStore();
</script>

<style lang="sass" scoped>
.license
  height: 40px
  max-height:40px
  border-top: 1px solid #CCC
  padding: 0 30px 0 30px
  display: flex
  align-items: center
</style>
