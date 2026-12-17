<!--***************************************************************************
 * @file
 * @brief Display the installer step title from the current route.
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
    <div id="headerTitle">{{ route?.meta.title }}</div>
  </div>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router';
import type { RouteLocationNormalizedLoaded } from 'vue-router';

const route = useRoute() as RouteLocationNormalizedLoaded & {
  meta: { title: string };
};
</script>

<style lang="sass" scoped>
.installer-stepper-message
    height: 62px
    border-top: 1px solid #d9d9d9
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
</style>
