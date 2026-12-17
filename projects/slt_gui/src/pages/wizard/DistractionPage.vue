<!--***************************************************************************
 * @file
 * @brief Display installer resource links while the wizard runs.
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
  <q-scroll-area style="height: 100%">
    <div class="distraction-page">
      <DistractionItems />
    </div>
  </q-scroll-area>
</template>

<script setup lang="ts">
import DistractionItems from 'src/components/DistractionItems.vue';
</script>

<style lang="sass" scoped>
.distraction-page
  display: flex
  height: 100%
  flex-direction: column
  padding: 24px
  gap: 24px
</style>
