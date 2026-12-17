<!--***************************************************************************
 * @file
 * @brief Link the review step to its route-defined customization page.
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
  <div class="installer-stepper-message">
    <div id="headerTitle">{{ route.meta.title }}</div>
    <a
      v-if="route.meta.reviewButton?.visible"
      :style="
        route.meta.reviewButton.enabled
          ? ''
          : ' pointer-events: none;cursor: not-allowed;opacity: 0.6;'
      "
      @click="goPage(route.meta.reviewButton.page)"
      class="click-link"
      id="customizeInstallLink"
      >{{ route.meta.reviewButton.label }}</a
    >
  </div>
</template>

<script setup lang="ts">
import { useRouter, useRoute } from 'vue-router';
import { ButtonOption } from 'src/models/models';
import type { RouteLocationNormalizedLoaded } from 'vue-router';

const route = useRoute() as RouteLocationNormalizedLoaded & {
  meta: { title: string; reviewButton: ButtonOption };
};
const router = useRouter();
function goPage(newPage: string) {
  router.push({ name: newPage });
}
</script>

<style lang="sass" scoped>
.installer-stepper-message
    height: 62px
    border-bottom: 1px solid rgba(51, 51, 51, 0.18)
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
</style>
