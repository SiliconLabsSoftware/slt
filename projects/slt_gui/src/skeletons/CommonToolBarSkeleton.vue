<!--***************************************************************************
 * @file
 * @brief Reserve space for filter and expansion controls while package data loads.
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
  <div class="q-pt-xs toolbar">
    <q-skeleton
      type="rect"
      style="height: 17.5px; width: 20px; margin-left: 10px"
    />
    <q-skeleton
      type="rect"
      style="height: 17.5px; width: 20px; margin-left: 10px"
    />
    <q-skeleton
      type="rect"
      style="margin-left: auto; height: 18px; width: 18px; margin-right: 12px"
    />
  </div>
</template>

<script setup lang="ts"></script>

<style lang="sass" scoped>
.body--light .toolbar
  border-bottom: solid 1px var(--alto)
.toolbar
  height: 42px
  display: flex
  align-items: center
</style>
