<!--***************************************************************************
 * @file
 * @brief Lay out placeholders for the installation review step.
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
  <div style="height: 100%">
    <PackagesStatusSkeleton />
    <q-scroll-area style="height: calc(100% - 90px)">
      <PackagesSkeleton />
    </q-scroll-area>
    <LicenseBarSkeleton />
  </div>
</template>
<script lang="ts" setup>
import PackagesStatusSkeleton from 'src/skeletons/PackagesStatusSkeleton.vue';
import LicenseBarSkeleton from 'src/skeletons/LicenseBarSkeleton.vue';
import PackagesSkeleton from 'src/skeletons/PackagesSkeleton.vue';
</script>
<style lang="sass" scoped></style>
