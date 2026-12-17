<!--***************************************************************************
 * @file
 * @brief Offer the package manager and guided installer as alternative starting points.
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
  <div class="fork-page">
    <MainHeader />
    <div class="install-items">
      <div
        @click="setPage('update')"
        id="fork_pm"
        class="install-by"
        style="flex-basis: calc((100% / 2) - (40px / 2))"
      >
        <div v-if="Object.keys(updatePkgs).length > 0" class="badge">
          {{ Object.keys(updatePkgs).length }}
        </div>
        <q-icon :name="mdiPackageVariantClosed" size="36px" color="primary" />
        <span id="pkgMgrTitle" class="title">PACKAGE MANAGER</span>
        <div class="description">
          Install or modify your current installation by updating, installing or
          uninstalling individual packages.
        </div>
      </div>
      <div
        @click="setPage('home')"
        id="fork_wizard"
        class="install-by"
        style="flex-basis: calc((100% / 2) - (40px / 2))"
      >
        <q-icon :name="mdiLightningBolt" size="36px" color="primary" />
        <span id="wizardInstallTitle" class="title">INSTALLATION WIZARD</span>
        <div class="description">
          Step-by-step guidance for installing all required components. Perfect
          for new users.
        </div>
      </div>
    </div>
  </div>
  <div class="nav-wrapper">
    <div class="nav-buttons-left">
      <q-btn
        @click="showUninstallDialog = true"
        color="primary"
        label="Uninstall all"
        outline
        flat
        class="q-ml-sm"
        id="nav_left_btn"
        title=" Uninstall all installed Packages"
      />
    </div>
  </div>

  <UninstallAllDialog v-model="showUninstallDialog" />
</template>

<script setup lang="ts">
import MainHeader from 'src/components/headers/MainHeader.vue';
import {
  mdiLightningBolt,
  mdiPackageVariantClosed,
} from '@quasar/extras/mdi-v7';
import { onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { usePackageStore } from 'src/stores/package';
import { storeToRefs } from 'pinia';
import UninstallAllDialog from 'src/components/dialogs/UninstallAllDialog.vue';

const router = useRouter();
const packageStore = usePackageStore();
const { updatePkgs } = storeToRefs(packageStore);

const showUninstallDialog = ref(false);

packageStore.resetWizard();

function setPage(newPage: string) {
  router.push({ name: newPage });
}

onMounted(async () => {
  await router.isReady();
  if (packageStore.firstTimeInstall) {
    router.push({ name: 'home' });
    return;
  }
  packageStore.getUpdate();
});
</script>

<style lang="sass" scoped>
.fork-page
  height: calc(100vh - 112px)
.install-items
    padding: 40px 24px 40px 24px
    display: flex
    flex-wrap: wrap
    gap: 20px
    max-height: calc(100% - 62px)
    overflow: auto
    .install-by
        position: relative
        display: flex
        align-content: flex-start
        flex-wrap: wrap
        padding: 20px 20px 26px 20px
        border: 1px solid #d9d9d9
        border-radius: 8px
        background-color: var(--background-2)
        user-select: none
        box-shadow: 0px 0px 8px 0px rgba(0, 0, 0, 0.15)
        min-height: 234px
        flex-grow: 1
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
.nav-wrapper
    padding: 0 24px 0 24px
    background-color: var(--background-2)
    height: 60px
    border-top: 1px solid #d9d9d9
    display: flex
    align-items: center
    .nav-buttons-left
        width: fit-content
.badge
  position: absolute
  background: var(--alerts)
  display: flex
  color: var(--bg-1-platform-default)
  border-radius: 20px
  height: 24px
  width: 24px
  font-size: 14px
  font-weight: 500
  z-index: 100
  right: 12px
  top: 12px
  justify-content: center
  line-height: 24px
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
