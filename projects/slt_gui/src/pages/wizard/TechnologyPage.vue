<!--***************************************************************************
 * @file
 * @brief Choose technology bundles and synchronize optional package selections.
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
  <TechnologyPageSkeleton v-if="packageStore.loadingFlow" />
  <div style="height: 100%; width: 100%" v-else>
    <div class="header">
      <q-checkbox
        v-model="allSelected"
        id="wizardInstallTechPageSelectAllSdks"
        size="md"
        :label="`Select All (${countSelected} of ${
          Object.keys(technologies).length
        })`"
      />
    </div>
    <div class="tech-wrapper">
      <fieldset class="platform" id="wizardInstallTechPageSdksSetRequired">
        <legend>REQUIRED PACKAGES</legend>

        <q-item
          :key="index"
          v-for="(technology, index) in requiredTechnologies"
          tag="label"
          class="technology-tile technology-tile-fluff required"
          :id="`tech_sdk_${technology.id}`"
        >
          <q-checkbox
            :model-value="technology.currentCount === technology.totalCount"
            @update:model-value="(value:boolean)=>updateTechnologyCountByPkgByTechnology(technology.id,value)"
            disable
            size="36px"
            class="technology-checkbox"
          />

          <q-icon
            :name="technology.icon"
            size="30px"
            :style="`color: ${technology.iconColor}`"
            class="technology-icon"
          />

          <div>{{ technology.label }}</div>
        </q-item>
      </fieldset>
      <fieldset class="add-ons" id="wizardInstallTechPageSdksSetOptional">
        <legend>OPTIONAL PACKAGES</legend>
        <q-item
          :key="index"
          v-for="(technology, index) in optionalTechnologies"
          tag="label"
          v-ripple
          class="technology-tile technology-tile-fluff"
          :id="`tech_page_sdk_${technology.id}`"
        >
          <q-checkbox
            :model-value="technology.currentCount === technology.totalCount"
            @update:model-value="(value:boolean)=>updateTechnologyCountByPkgByTechnology(technology.id,value)"
            size="36px"
            class="technology-checkbox"
          />

          <q-icon
            :name="technology.icon"
            size="30px"
            :style="`color: ${technology.iconColor}`"
            class="technology-icon"
          />

          <div>{{ technology.label }}</div>
        </q-item>
      </fieldset>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { usePackageStore } from 'src/stores/package';
import { storeToRefs } from 'pinia';
import TechnologyPageSkeleton from 'src/skeletons/TechnologyPageSkeleton.vue';

const packageStore = usePackageStore();
const { technologies, technologyInstallPkgs } = storeToRefs(packageStore);

const allSelected = computed({
  get() {
    for (const technology of technologies.value) {
      if (technology.currentCount !== technology.totalCount) {
        return false;
      }
    }
    return true;
  },
  set(newValue) {
    for (const technology of technologies.value) {
      if (technology.required) continue;
      technology.currentCount = newValue ? technology.totalCount : 0;
    }

    for (const pkg of technologyInstallPkgs.value) {
      if (pkg.required) continue;
      pkg.selected = newValue;
    }
  },
});

const countSelected = computed(() => {
  let i = 0;
  for (const technology of technologies.value) {
    if (technology.currentCount === technology.totalCount) {
      i++;
    }
  }
  return i;
});

const requiredTechnologies = computed(() => {
  return technologies.value.filter((technology) => technology.required);
});

const optionalTechnologies = computed(() => {
  return technologies.value.filter((technology) => !technology.required);
});

const updateTechnologyCountByPkgByTechnology = (id: string, value: boolean) => {
  packageStore.updateTechnologyCountByPkgByTechnology(id, value);
};
</script>
<style lang="sass" scoped>
.header
    height: 60px
    border-bottom: 1px solid var(--alto)
    font-size: 20px
    color: var(--text-1-alpha)
    display: flex
    align-items: center
    padding-left: 44px
    user-select: none

.tech-wrapper
  display: flex
  gap: 24px
  padding: 24px
  .platform
    flex: 2
    flex-grow: 2
  .add-ons
    flex: 1
    flex-grow: 1
  fieldset
      border-radius: 6px
      border: 1px solid rgba(184, 184, 184, 0.25)
      width: 100%
      padding: 14px
      display: flex
      gap: 18px
      flex-wrap: wrap
      max-height: calc(100% - 60px)
      overflow: auto
      user-select: none
      align-content: flex-start
      legend
        color: #B8B8B8
        leading-trim: both
        font-size: 10px
        font-style: normal
        font-weight: 400
        line-height: normal
      .technology-tile
        min-height: 50px
        max-height: 50px

        border-radius: 8px

        flex: 1
        flex-grow: 1
        display: flex
        align-items: center
        font-size: 20px
        color: var(--text-1-alpha)
        position: relative
        padding: 10px 24px 10px 6px
        white-space: nowrap
        line-height: normal
      .technology-tile-fluff
        border: 1px solid #d9d9d9
        background: var(--background-2)
        .technology-checkbox
          padding-right: 7px
        .technology-icon
          padding-right: 10px

  .add-ons
    .technology-tile
      flex-basis: 100%

.required:hover
  cursor: not-allowed !important

.platform
  .technology-tile
      max-width: calc(50% - 9px)
      min-width: calc(50% - 9px)
  .technology-tile:nth-child(2)
    width: 100%
    min-width: 100%
    max-width: 100%
    .technology-checkbox
      padding-right: 17px
    .technology-icon
      padding-right: 20px

@media only screen and (max-width: 950px)
  .platform
    .technology-tile
      width: 100%
      min-width: 100%
      max-width: 100%
      .technology-checkbox
        padding-right: 17px
      .technology-icon
        padding-right: 20px
</style>
<style lang="sass"></style>
