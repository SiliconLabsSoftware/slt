<!--***************************************************************************
 * @file
 * @brief Represent pending package entries before their details arrive.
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
  <div class="packages-wrapper">
    <div id="package-expansion-skeleton-1" style="width: 100%">
      <q-skeleton class="skeleton-expansion"></q-skeleton>
      <div class="packages-list">
        <q-skeleton class="skeleton-tile" type="rect" />
        <q-skeleton class="skeleton-tile" type="rect" />
        <q-skeleton class="skeleton-tile" type="rect" />
      </div>
    </div>
    <div id="package-expansion-skeleton-2" style="width: 100%">
      <q-skeleton class="skeleton-expansion"></q-skeleton>
      <div class="packages-list">
        <q-skeleton class="skeleton-tile" type="rect" />
        <q-skeleton class="skeleton-tile" type="rect" />
      </div>
    </div>
  </div>
</template>

<style lang="sass" scoped>
.skeleton-expansion
    border-radius: 6px
    max-height: 40px
    min-height: 40px
.skeleton-tile
    min-height: 60px
    height: 60px
    flex-basis: 100%
    display: flex
    border-radius: 6px
</style>
