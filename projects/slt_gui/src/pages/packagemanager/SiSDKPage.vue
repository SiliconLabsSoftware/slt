<!--***************************************************************************
 * @file
 * @brief Manage installed Simplicity SDK packages and their updates or removal.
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
  <div class="pm-container">
    <div class="pm-header text-h5">
      <span>Simplicity SDKs</span>
      <div class="pm-header-buttons">
        <SDKSelector />
        <q-btn
          class="close"
          :icon="mdiClose"
          flat
          dense
          @click="emit('close')"
        />
      </div>
    </div>
    <q-scroll-area class="pm-body-scroll" v-if="locateSiSDKsMerged?.length > 0">
      <div class="pm-body">
        <div class="pm-card" v-for="siSDK in locateSiSDKsMerged" :key="siSDK.id">
          <div class="pm-card-header-wrapper">
            <div class="pm-card-rectangle"></div>
            <div class="pm-card-header">{{ siSDK.label }}</div>
            <div class="pm-card-header-buttons">
              <q-btn
                v-if="siSDK.hasUpdate"
                label="Update"
                no-caps
                size="12px"
                color="primary"
                :disabled="isSiSDKBlocked"
                @click="postUpdate(siSDK.extensions)"
              >
                <q-tooltip v-if="isSiSDKBlocked">
                  Cannot Update SDK while Simplicity SDK operation in progress
                </q-tooltip>
                <q-tooltip v-else>Update Simplicity SDK</q-tooltip>
              </q-btn>
              <q-btn
                label="Uninstall"
                color="primary"
                no-caps
                outline
                size="12px"
                :disabled="isSiSDKBlocked"
                @click="postUninstall(siSDK.extensions)"
              >
                <q-tooltip v-if="isSiSDKBlocked">
                  Cannot Uninstall SDK while Simplicity SDK operation in
                  progress</q-tooltip
                >
                <q-tooltip v-else>Uninstall Simplicity SDK</q-tooltip></q-btn
              >
            </div>
          </div>

          <div class="pm-card-content">
            <div class="package-description">{{ siSDK.label }}</div>

            <div class="extensions-label">Extensions</div>
            <div
              class="exstension"
              v-for="pkg in siSDK.extensions"
              :key="pkg.id"
            >
              <div class="extension-header">
                <span
                  class="extension-title"
                  :id="`pkg_title_${pkg.id}_${pkg.version}`"
                >
                  {{ pkg.label }} - {{ pkg.version }}</span
                >
                <q-btn
                  :icon="mdiTrashCanOutline"
                  v-if="!pkg.userAdded"
                  flat
                  size="sm"
                  round
                  style="margin-left: auto"
                  color="dove-gray"
                  :disabled="isSiSDKBlocked"
                  @click="postUninstall([pkg])"
                >
                  <q-tooltip v-if="isSiSDKBlocked">
                    Cannot Uninstall extension while Simplicity SDK operation in
                    progress</q-tooltip
                  >
                  <q-tooltip v-else>Uninstall extension</q-tooltip></q-btn
                >
              </div>
              <div class="extension-description">
                {{
                  pkg.description
                    ? pkg.description
                    : pkg.label
                    ? pkg.label
                    : pkg.id
                }}
              </div>
              <a
                target="_blank"
                v-if="pkg.sltPropertyMap?.releaseNotesUrl"
                :href="pkg.sltPropertyMap.releaseNotesUrl"
                rel="noopener noreferrer"
                class="click-link extension-release-notes"
                :id="`releaseNotesLink_${pkg.id}_${pkg.version}`"
              >
                Release Notes
              </a>
            </div>
          </div>
        </div>
      </div>
    </q-scroll-area>
  </div>
</template>
<script setup lang="ts">
import { mdiClose, mdiTrashCanOutline } from '@quasar/extras/mdi-v5';
import { uid } from 'quasar';
const emit = defineEmits(['close']);
import SDKSelector from 'src/components/SDKSelector.vue';
import { usePackageStore } from 'src/stores/package';
import { Pkg } from 'src/models/models';
import { storeToRefs } from 'pinia';

const packageStore = usePackageStore();

const { locateSiSDKsMerged, isSiSDKBlocked } = storeToRefs(packageStore);

const postUpdate = (pkgs: Pkg[]) => {
  const toBeUpdated = pkgs.filter((pkg) => pkg.update);
  if (toBeUpdated.length !== 0) packageStore.postUpdate(toBeUpdated);
};
const postUninstall = (pkgs: Pkg[]) => {
  packageStore.postUninstall(uid(), pkgs);
};
</script>
<style lang="sass" scoped>
.package-description
  color: var(--sub-headers)
  font-size: 12px
  font-weight: 400
  line-height: 12px
  margin-top: 18px

.extensions-label
  font-weight: 700
  margin-top: 24px
  font-size: 12px
  line-height: 12px
.exstension
    border: 1px solid #D5D5D5
    border-radius: 4px
    padding: 14px
    margin-top: 10px
    text-transform: capitalize
    display: flex
    flex-wrap: wrap
    .extension-header
      display: flex
      width: 100%
      height: 14px
    .extension-title
      color: var(--h1-headers)
      font-size: 14px
      line-height: 14px
      font-weight: 500
      width: 100%
    .extension-description
      color: var(--sub-headers)
      font-size: 12px
      line-height: 12px
      font-weight: 400
      width: 100%
      margin-top: 18px
    .extension-release-notes
      font-size: 12px
      line-height: 12px
      margin-top: 14px
.release-note
  padding-left: 16px
  padding-right: 16px
</style>
