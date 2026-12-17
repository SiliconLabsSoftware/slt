<!--***************************************************************************
 * @file
 * @brief Display the active wizard operation's progress and status message.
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
  <div id="wizardProgressBar" class="installer-install-bar">
    <div id="wizardProgressBarMainTitle">{{ progress?.label }}</div>
    <q-linear-progress
      size="20px"
      indeterminate
      :value="progress.progress / 100"
      color="primary"
      rounded
    />
    <div id="wizardProgressBarSubTitle">{{ progress?.subLabel }}</div>
  </div>
  <div class="installer-stepper-message">
    <div id="headerTitle">{{ route?.meta.title }}</div>
  </div>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router';
import type { RouteLocationNormalizedLoaded } from 'vue-router';
import { computed } from 'vue';
import { usePackageStore } from 'src/stores/package';

const packageStore = usePackageStore();

const progress = computed(() => {
  return packageStore.getProgress(packageStore.wizardOperationId);
});

const route = useRoute() as RouteLocationNormalizedLoaded & {
  meta: { title: string };
};
</script>

<style lang="sass" scoped>
.installer-stepper-message
    height: 62px
    border-bottom: 1px solid #d9d9d9
    display: flex
    align-items: center
    padding-left: 24px
    padding-right: 24px
    div
        font-size: 20px
        color: var(--text-1)
    a
        margin-left: auto
        font-size: 14px

.click-link
  text-decoration: underline
  color: var(--q-primary)
  cursor: pointer

.installer-install-bar
  background-color: var(--bg-1-platform-default)
  display: flex
  flex-wrap: wrap
  height: 74px
  align-items: center
  align-content: center
  padding: 0 44px 0 44px
  color: var(--text-2)
  div:first-of-type
    font-size: 12px
    line-height: 12px
    padding-bottom: 4px
    height: 16px
    min-width: 10px
  div:last-of-type
    font-size: 10px
    line-height: 10px
    padding-top: 7px
    height: 17px
    min-width: 10px
</style>
