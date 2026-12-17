<!--***************************************************************************
 * @file
 * @brief Offer installation tracks and start the wizard for the selected track.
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
  <div class="install-items">
    <div
      @click="setInstallTrack('technologyInstall')"
      id="wizard_install_technology"
      class="install-by"
      style="flex-basis: 100%"
    >
      <q-icon :name="mdiSignalVariant" size="36px" color="primary" />
      <span class="title">TECHNOLOGY INSTALL</span>
      <div class="description">
        Install a bundle of Simplicity Studio 6, Tools and SDKs by Selecting
        Technology Types like Matter, Bluetooth, Thread, Zigbee, Z-Wave,
        Proprietary, Wi-FI and Wi-SUN.
      </div>
    </div>
    <div
      @click="setInstallTrack('fullReview')"
      id="wizard_install_full"
      class="install-by"
      style="flex-basis: calc((100% / 3) - (40px / 3))"
    >
      <q-icon :name="mdiApps" size="36px" color="primary" />
      <span class="title">FULL INSTALL</span>
      <div class="description">
        Install a bundle of Simplicity Studio 6, Tools and all SDK technology
        types.
      </div>
    </div>

    <div
      @click="setInstallTrack('demoReview')"
      id="wizard_install_demos_only"
      class="install-by"
      style="flex-basis: calc((100% / 3) - (40px / 3))"
    >
      <q-icon :name="mdiPresentationPlay" size="36px" color="primary" />
      <span class="title">DEMOS ONLY</span>
      <div class="description">
        Install a minimal installation of Simplicity Studio 6 including Demo
        applications.
      </div>
    </div>

    <div
      @click="setInstallTrack('advancedReview')"
      id="wizard_install_advanced"
      class="install-by"
      style="flex-basis: calc((100% / 3) - (40px / 3))"
    >
      <q-icon :name="mdiCog" size="36px" color="primary" />
      <span class="title">ADVANCED</span>
      <div class="description">
        Customize your Simplicity setup with advanced install options tailored
        to your specific development needs.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  mdiApps,
  mdiSignalVariant,
  mdiCog,
  mdiPresentationPlay,
} from '@quasar/extras/mdi-v7';
import { useRouter } from 'vue-router';
const router = useRouter();

const emit = defineEmits(['update:page']);

function setInstallTrack(newPage: string) {
  router.push({ name: newPage });
  emit('update:page', newPage);
}
</script>
<style lang="sass" scoped>
.install-items
    padding: 40px 24px 40px 24px
    display: flex
    flex-wrap: wrap
    gap: 20px
    .install-by
        display: flex
        flex-wrap: wrap
        padding: 20px 20px 26px 20px
        border: 1px solid #d9d9d9
        border-radius: 8px
        background-color: var(--background-2)
        user-select: none
        box-shadow: 0px 0px 8px 0px rgba(0, 0, 0, 0.15)
        .q-icon
            margin-right: 18px
            font-size: 100px
            svg
                display: none

        .title
            font-size: 20px
            line-height: 36px
            font-weight: 700
            color: var(--text-1-alpha)
        .description
            margin-top: 10px
            width: 100%
            font-size: 16px
            color: var(--text-2-alpha)
    .install-by:hover
        background: var(--primary-select)
        cursor: pointer
</style>
<style lang="sass">
.install-items
    .q-icon
        margin-right: 18px
        font-size: 36px
        padding: 0
        svg
            font-size: 36px
            padding: 0
            margin: 0
            height: 100%
            width: 100%
</style>
