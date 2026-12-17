<!--***************************************************************************
 * @file
 * @brief Show a loading placeholder for the package license acceptance bar.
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
  <div class="license-bar">
    <q-skeleton class="skeleton-checkbox"></q-skeleton>
    <q-skeleton class="skeleton-license-text"></q-skeleton>
  </div>
</template>

<style lang="sass" scoped>
.license-bar
    height: 40px
    max-height:40px
    border-top: 1px solid #CCC
    padding: 0 30px 0 30px
    display: flex
    align-items: center
    .skeleton-checkbox
        width: 20px
        height: 20px
        margin-right: 14px
    .skeleton-license-text
        width: 613px
        height:16px
</style>
