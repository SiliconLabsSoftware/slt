<!--***************************************************************************
 * @file
 * @brief Reserve a row for a package update whose details have not loaded.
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
  <div class="tile">
    <q-skeleton
      type="circle"
      class="tile-icon"
      style="height: 20px; width: 20px"
    />

    <div class="tile-text">
      <q-skeleton type="text" class="title" style="width: 100px" />

      <q-skeleton type="text" class="description" />
    </div>
    <q-skeleton
      type="rect"
      class="button-wrapper"
      style="height: 17.5px; width: 20px"
    />
    <q-skeleton
      type="rect"
      class="button-wrapper"
      style="height: 16px; width: 8px"
    />
  </div>
</template>

<script setup lang="ts"></script>

<style lang="sass" scoped>
.tile
    display: grid
    grid-template-columns: 63px minmax(100px, 2.6fr) 32px 32px
    border-bottom: solid 1px rgba(113, 113, 113, 0.15)
    align-items: center
    padding-top: 10px
    padding-bottom: 7px
    width: 100%
    .tile-icon
        font-size: 20px
        margin-left: 13px
    .tile-text
        display: flex
        flex-direction: column
        justify-content: center
        margin-right: 15px
        .title
            font-size: 14px
            line-height: 16px
            font-weight: 500
            letter-spacing: 0.34px
            margin-bottom: 4px
    .button-wrapper
        justify-self: center
</style>
