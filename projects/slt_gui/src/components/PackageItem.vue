<!--***************************************************************************
 * @file
 * @brief Show a package version, selection state, release notes, and access restrictions.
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
  <div v-ripple class="package-tile">
    <div class="package-checkbox" v-if="checkbox">
      <q-checkbox
        size="40px"
        dense
        :model-value="isAdvertisedRestricted ? false : pkg.selected"
        @update:model-value="onCheckboxChange"
        :disable="pkg.required || isAdvertisedRestricted"
        :id="`pkg_checkbox_${pkg.id}_${pkg.version}`"
      />
    </div>
    <q-avatar size="30px" class="package-avatar">
      <q-icon
        :name="pkg.icon ? pkg.icon : mdiPackageVariantClosed"
        size="22px"
      />
    </q-avatar>
    <div class="package-content">
      <div class="package-title" :id="`pkg_title_${pkg.id}_${pkg.version}`">
        {{ pkg.label }} {{ pkg.version }}
      </div>
      <div class="package-description">
        {{ pkg.description ? pkg.description : pkg.label }}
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
      <q-icon :name="mdiLockOpenVariantOutline" size="22px" >
        <q-tooltip>Restricted Content</q-tooltip>
      </q-icon>
    </div>
    <div v-if="isAdvertisedRestricted" class="package-tile-actions">
      <RestrictedPackageActions :pkg="pkg" />
    </div>
  </div>
</template>
<script setup lang="ts">
import { Pkg } from 'src/models/models';
import {
  mdiLockOpenVariantOutline,
  mdiPackageVariantClosed
} from '@quasar/extras/mdi-v5';
import { computed } from 'vue';
import RestrictedPackageActions from 'src/components/RestrictedPackageActions.vue';

const props = defineProps({
  checkbox: {
    type: Boolean,
    default: false,
  },
  pkg: {
    type: Object as () => Pkg,
    required: true,
  },
});

const emit = defineEmits(['update:value']);

const isAdvertisedRestricted = computed(
  () => props.pkg.restrictedType === 'advertised-restricted'
);

const onCheckboxChange = (value: boolean) => {
  if (isAdvertisedRestricted.value) return;
  emit('update:value', value);
};
</script>
<style lang="sass" scoped>
.package-tile
    min-height: 60px
    border: 1px solid #d9d9d9
    border-radius: 6px
    background: var(--background-2)
    flex-basis: 100%
    display: flex
    color: var(--text-1-alpha)
    padding: 18px 24px 18px 24px
    position: relative
    .package-checkbox
      padding: 4px 0px 4px 0px
      margin-right: 14px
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
    .package-tile-lock
      margin-left: auto
      flex-shrink: 0
      padding-left: 12px
      display: flex
      align-items: center
      height: 100%
    .package-tile-actions
      margin-left: auto
      flex-shrink: 0
      padding-left: 12px
      display: flex
      align-items: center
      height: 100%
</style>
