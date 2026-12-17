<!--***************************************************************************
 * @file
 * @brief Choose SDK versions to add to an installation.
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
  <q-btn
    label="Add new SDK"
    no-caps
    size="12px"
    color="primary"
    :disabled="isSiSDKBlocked"
    @click="if (!loadingSiSDKs && siSDKs.length === 0) getSiSDKs();"
    id="add_sisdk_btn"
  >
    <q-tooltip v-if="isSiSDKBlocked">
      Cannot add SDK while Simplicity SDK operation in progress</q-tooltip
    >
    <q-tooltip v-else> Add new SDK </q-tooltip>

    <q-menu class="package-menu" style="width: 500px" :offset="[0, 0]">
      <div class="header-wrapper">
        <div class="header-title">Add Simplicity SDK</div>
        <q-btn
          flat
          dense
          :icon="mdiWindowClose"
          v-close-popup
          style="margin-left: auto"
        />
      </div>
      <SDKSelectorSkeleton v-if="loadingSiSDKs" />
      <div v-else class="selector-content">
        <div class="selector-label">Versions</div>
        <q-select
          outlined
          v-model="model"
          :options="siSDKs"
          option-value="id"
          option-label="label"
          class="selector-dropdown"
          dense
        />
        <div class="selector-label">
          Select Extensions ({{ model?.extensions.length }})
        </div>
        <q-scroll-area class="selector-pkgs">
          <div
            class="package-tile"
            v-for="pkg in model?.extensions"
            :key="pkg.compositeId"
          >
            <div class="package-checkbox">
              <q-checkbox
                size="40px"
                dense
                :model-value="
                  pkg.restrictedType === 'advertised-restricted'
                    ? false
                    : pkg.selected
                "
                @update:model-value="
                  (value) => {
                    if (pkg.restrictedType !== 'advertised-restricted')
                      pkg.selected = value;
                  }
                "
                :disable="
                  pkg.installed ||
                  pkg.restrictedType === 'advertised-restricted'
                "
              />
            </div>
            <q-avatar size="30px" class="package-avatar">
              <q-icon
                :name="pkg.icon ? pkg.icon : mdiPackageVariantClosed"
                size="22px"
              />
            </q-avatar>
            <div class="package-content">
              <div class="package-title">{{ pkg.label }} {{ pkg.version }}</div>
              <div class="package-description">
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
                class="click-link package-release-notes"
                :id="`releaseNotesLink_${pkg.id}_${pkg.version}`"
              >
                Release Notes
              </a>
            </div>
            <div
              v-if="pkg.restrictedType === 'hidden-restricted'"
              class="package-tile-lock"
            >
              <q-icon :name="mdiLockOpenVariantOutline" size="22px">
                <q-tooltip>Restricted Content</q-tooltip>
              </q-icon>
            </div>
            <div
              v-if="pkg.restrictedType === 'advertised-restricted'"
              class="package-tile-actions"
            >
              <RestrictedPackageActions :pkg="pkg" />
            </div>
          </div>
        </q-scroll-area>
      </div>
      <div class="nav-wrapper">
        <div class="nav-buttons-left">
          <q-btn
            label="Cancel"
            class="q-ml-sm"
            color="primary"
            v-close-popup
            flat
          />
        </div>
        <div class="nav-buttons-right">
          <q-btn
            label="Install"
            class="q-ml-sm"
            color="primary"
            :disable="toInstall.length === 0 || loadingSiSDKs"
            @click="postInstall(toInstall)"
            v-close-popup
          />
        </div>
      </div>
    </q-menu>
  </q-btn>
</template>
<script setup lang="ts">
import { onMounted, ref, computed } from 'vue';
import SDKSelectorSkeleton from 'src/skeletons/SDKSelectorSkeleton.vue';
import { usePackageStore } from 'src/stores/package';
import {
  mdiLockOpenVariantOutline,
  mdiPackageVariantClosed,
  mdiWindowClose,
} from '@quasar/extras/mdi-v5';
import { storeToRefs } from 'pinia';
import { SiSDK, Pkg } from 'src/models/models';
import { uid } from 'quasar';
import RestrictedPackageActions from 'src/components/RestrictedPackageActions.vue';

const packageStore = usePackageStore();

const { siSDKs, isSiSDKBlocked } = storeToRefs(packageStore);

const model = ref<SiSDK | null>(null);
const loadingSiSDKs = ref(false);

const toInstall = computed(() => {
  if (!model.value) return [];
  return model.value.extensions.filter(
    (pkg: Pkg) => pkg.selected && !pkg.installed
  );
});

const postInstall = (pkgs: Pkg[]) => {
  packageStore.postInstall(uid(), pkgs);
};

const getSiSDKs = async () => {
  loadingSiSDKs.value = true;
  await packageStore.getListSiSDK().then(() => {
    if (siSDKs.value.length !== 0) {
      model.value = siSDKs.value[0];
    }
  });
  loadingSiSDKs.value = false;
};

onMounted(async () => {
  getSiSDKs();
});
</script>
<style lang="sass"></style>
<style lang="sass" scoped>
.header-wrapper
    padding: 0 24px 0 24px
    background-color: var(--background-2)
    height: 50px
    display: flex
    align-items: center
    border-bottom: 1px solid #d9d9d9
    color: var(--h1-headers)
    .header-title
        font-size: 20px
        font-weight: 500

.nav-wrapper
    padding: 0 24px 0 24px
    background-color: var(--background-2)
    height: 60px
    border-top: 1px solid #d9d9d9
    display: flex
    align-items: center
    .nav-buttons-left
        width: fit-content
    .nav-buttons-right
        width: fit-content
        margin-left: auto
        button
            margin-left: 18px

.package-menu
    .selector-label
        font-size: 12px
        line-height: 12px
        font-weight: 700
        color: var(--h1-headers)
        margin-bottom: 14px
        margin-top: 14px
        width: 100%
    .selector-content
        display: flex
        padding: 0px 24px 0px 24px
        flex-wrap: wrap
        .selector-dropdown
            width: 100%
            margin-bottom: 14px
        .selector-pkgs
          height: calc(65vh - 250px)
          width: 100%
.package-tile
    min-height: 60px
    border-top: 1px solid #F2F2F2
    border-bottom: 1px solid #F2F2F2
    background: var(--background-2)
    flex-basis: 100%
    display: flex
    color: var(--text-1-alpha)
    padding: 14px 0 14px 0px
    position: relative
    .package-checkbox
      padding: 4px 0px 4px 0px
      margin-right: 14px
    .package-tile-actions
      margin-left: auto
      flex-shrink: 0
      padding-left: 12px
      padding-right: 18px
      display: flex
      align-items: center
      height: 100%
    .package-tile-lock
      margin-left: auto
      flex-shrink: 0
      padding-left: 12px
      padding-right: 18px
      display: flex
      align-items: center
      height: 100%
    .package-avatar
      border: 1px solid var(--dove-gray)
      display: flex
      margin-right: 14px
    .package-content
      display: flex
      flex-direction: column
      .package-title
          font-size: 16px
          font-weight: 500
          line-height: 16px
          text-transform: capitalize
      .package-description
          font-size: 14px
          line-height: 14px
          margin-top: 12px
          text-transform: capitalize
      .package-release-notes
          font-size: 14px
          line-height: 14px
          margin-top: 18px
.package-tile:last-of-type
    margin-bottom: 14px
</style>
