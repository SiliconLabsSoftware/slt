<!--***************************************************************************
 * @file
 * @brief Fill the navigation panel while its entries are loading.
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
  <div class="side-panel">
    <CommonToolBarSkeleton />
    <q-scroll-area class="expandables">
      <div class="expandable">
        <q-skeleton type="rect" style="height: 8px; width: 10px" />
        <q-skeleton
          type="text"
          style="margin-left: 9px; width: 50px; height: 15px"
        />
      </div>
      <div class="item" v-for="n in 3" :key="n">
        <q-skeleton type="circle" style="height: 20px; width: 20px" />
        <q-skeleton
          type="text"
          :style="`margin-left: 18px; width: ${80 + n * 5}px`"
        />
      </div>
      <div class="expandable">
        <q-skeleton type="rect" style="height: 8px; width: 10px" />
        <q-skeleton
          type="text"
          style="margin-left: 9px; width: 80px; height: 15px"
        />
      </div>
      <div class="item" v-for="n in 2" :key="n">
        <q-skeleton type="circle" style="height: 20px; width: 20px" />
        <q-skeleton
          type="text"
          :style="`margin-left: 18px; width: ${80 - n * 5}px`"
        />
      </div>
    </q-scroll-area>
  </div>
</template>
<script setup lang="ts">
import CommonToolBarSkeleton from 'src/skeletons/CommonToolBarSkeleton.vue';
</script>

<style lang="sass" scoped>
.side-panel
    height: 100%
    width: 100%
    min-width: 150px
    background: var(--background-1)
.expandables
    max-height: calc(100% - 42px)
    height: calc(100% - 42px)
    width: 100%
    .expandable
        height: 24px
        width: 100%
        background-color: rgba(113, 113, 113, 0.1)
        display: flex
        align-items: center
        padding-left: 9px
    .item
        height: 68px
        width: 100%
        display: flex
        border-bottom: solid 1px var(--alto)
        background-color: var(--bg-3-cards-and-tiles)
        align-items: center
        padding-left: 18px
</style>
