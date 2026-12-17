<!--***************************************************************************
 * @file
 * @brief Reserve the package status label's space while loading.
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
  <div class="packages-status">
    <div>
      <q-skeleton class="skeleton-status"></q-skeleton>
    </div>
  </div>
</template>

<style lang="sass" scoped>
.packages-status
    display: flex
    flex-wrap: wrap
    align-items: center
    height: 50px
    padding: 14px 24px 4px 24px
.skeleton-status
    width: 212px
    height: 21px
</style>
