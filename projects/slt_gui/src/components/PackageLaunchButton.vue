<!--***************************************************************************
 * @file
 * @brief Launch a single package command or offer a choice of launch targets.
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
    v-if="launchItems.length === 1"
    label="Launch"
    :disabled="disabled"
    no-caps
    size="12px"
    color="primary"
    @click="emit('launch', launchItems[0])"
  >
    <q-tooltip v-if="disabled">
      {{ operationInProgressLabel }}
    </q-tooltip>
    <q-tooltip v-else>
      {{ launchTooltip(launchItems[0]) }}
    </q-tooltip>
  </q-btn>
  <q-btn-dropdown
    v-else-if="launchItems.length > 1"
    label="Launch"
    :disable="disabled"
    no-caps
    size="12px"
    color="primary"
    content-class="package-launch-menu"
  >
    <q-list class="launch-menu-list">
      <q-item
        v-for="launchItem in launchItems"
        :key="
          launchItem.uiKey ||
          `${launchItem.launchId}-${launchItem.packageId}-${launchItem.packageVersion}`
        "
        clickable
        class="launch-menu-item"
        v-close-popup
        @click="emit('launch', launchItem)"
      >
        <q-item-section class="launch-item-section">
          <q-item-label class="launch-item-label" lines="1">
            {{ launchItemLabel(launchItem) }}
            <q-tooltip>
              {{ launchItemLabel(launchItem) }}
            </q-tooltip>
          </q-item-label>
          <q-item-label
            v-if="launchItem.toolTip"
            class="launch-item-caption"
            caption
            lines="1"
          >
            {{ launchItem.toolTip }}
            <q-tooltip>
              {{ launchItem.toolTip }}
            </q-tooltip>
          </q-item-label>
        </q-item-section>
      </q-item>
    </q-list>
    <q-tooltip v-if="disabled">
      {{ operationInProgressLabel }}
    </q-tooltip>
  </q-btn-dropdown>
</template>

<script setup lang="ts">
import { LaunchListItem, Pkg } from 'src/models/models';

const props = defineProps<{
  pkg: Pkg;
  launchItems: LaunchListItem[];
  disabled?: boolean;
  operationInProgressLabel: string;
}>();

const emit = defineEmits<{
  launch: [launchItem: LaunchListItem];
}>();

const launchItemLabel = (launchItem: LaunchListItem) => {
  return launchItem.label || launchItem.launchId;
};

const launchTooltip = (launchItem: LaunchListItem) => {
  return launchItem.toolTip || `Launch ${launchItemLabel(launchItem) || props.pkg.label}`;
};
</script>
<style lang="sass" scoped>
.launch-menu-list
  max-width: 80vw
  width: 260px

.launch-menu-item
  max-width: 260px

.launch-item-section
  min-width: 0

.launch-item-label
  max-width: 100%

.launch-item-caption
  max-width: 100%

:deep(.package-launch-menu)
  max-width: 280px
</style>
